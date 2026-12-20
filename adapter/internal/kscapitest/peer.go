// Package kscapitest provides an in-process TLS test peer for exercising the
// kscapi transport against a controllable KSC-like server. It depends on the
// standard library only and is importable by tests within this module.
package kscapitest

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
)

// Call records one request received by the Peer.
type Call struct {
	Method    string
	RequestID string
	Session   string
	Auth      string
	Body      []byte
}

// HandlerFunc handles a recorded Call and writes a KSC envelope response.
type HandlerFunc func(w http.ResponseWriter, r *http.Request, call Call)

// Peer is a TLS-backed test server that records every request and dispatches to
// a handler registered by method.
type Peer struct {
	t        *testing.T
	mu       sync.Mutex
	handlers map[string]HandlerFunc
	calls    []Call
	server   *httptest.Server
}

// NewPeer starts a TLS peer and closes it at the end of the owning test.
func NewPeer(t *testing.T) *Peer {
	t.Helper()
	peer := &Peer{
		t:        t,
		handlers: map[string]HandlerFunc{},
	}
	peer.server = httptest.NewTLSServer(http.HandlerFunc(peer.serve))
	t.Cleanup(peer.server.Close)
	return peer
}

func (p *Peer) serve(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "cannot read request body", http.StatusBadRequest)
		return
	}
	call := Call{
		Method:    r.URL.Path,
		RequestID: r.Header.Get("X-KSC-RequestId"),
		Session:   r.Header.Get("X-KSC-Session"),
		Auth:      r.Header.Get("Authorization"),
		Body:      body,
	}
	p.mu.Lock()
	recordedCall := call
	recordedCall.Body = append([]byte(nil), call.Body...)
	p.calls = append(p.calls, recordedCall)
	hn := p.handlers[r.Method]
	p.mu.Unlock()
	if hn == nil {
		http.Error(w, "no handler for "+r.Method, http.StatusNotImplemented)
		return
	}
	hn(w, r, call)
}

func (p *Peer) certificate() *x509.Certificate {
	p.t.Helper()
	cert := p.server.Certificate()
	if cert == nil {
		p.t.Fatal("peer server certificate unavailable")
	}
	return cert
}

// CertificatePEM supplies the peer's certificate to file-based clients.
func (p *Peer) CertificatePEM() []byte {
	p.t.Helper()
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: p.certificate().Raw})
}

// CertPool returns a cert pool trusting the Peer's server certificate.
func (p *Peer) CertPool() *x509.CertPool {
	p.t.Helper()
	pool := x509.NewCertPool()
	pool.AddCert(p.certificate())
	return pool
}

// Endpoint returns the Peer's base URL (https://127.0.0.1:<port>).
func (p *Peer) Endpoint() string { return p.server.URL }

// Calls returns a copy of every recorded request, in order.
func (p *Peer) Calls() []Call {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make([]Call, len(p.calls))
	copy(out, p.calls)
	for i := range out {
		out[i].Body = append([]byte(nil), out[i].Body...)
	}
	return out
}

// On registers a handler for a request method.
func (p *Peer) On(method string, fn HandlerFunc) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.handlers[method] = fn
}

// WriteSession returns the authenticated session in the method result. The
// X-KSC-Session response header belongs to the provisional MFA challenge.
func WriteSession(t *testing.T, w http.ResponseWriter, id string) {
	t.Helper()
	writeJSON(t, w, map[string]any{"PxgRetVal": id})
}

// WriteGroupInfo checks the requested projection and returns top-level params.
func WriteGroupInfo(t *testing.T, w http.ResponseWriter, call Call, name string) {
	t.Helper()
	var req struct {
		ID         *int     `json:"nGroupId"`
		Attributes []string `json:"pArrAttributes"`
	}
	if err := json.Unmarshal(call.Body, &req); err != nil || req.ID == nil || !slices.Equal(req.Attributes, []string{"id", "name"}) {
		t.Errorf("invalid GetGroupInfoEx request: %s", call.Body)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	writeJSON(t, w, map[string]any{"PxgRetVal": map[string]any{"id": *req.ID, "name": name}})
}

// WriteChunk wraps each nested params row, leaving pChunk itself unwrapped.
func WriteChunk(t *testing.T, w http.ResponseWriter, rows []map[string]any) {
	t.Helper()
	items := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		items = append(items, map[string]any{"type": "params", "value": row})
	}
	writeJSON(t, w, map[string]any{"PxgRetVal": len(items), "pChunk": map[string]any{"KLCSP_ITERATOR_ARRAY": items}})
}

func writeJSON(t *testing.T, w http.ResponseWriter, value any) {
	t.Helper()
	if err := json.NewEncoder(w).Encode(value); err != nil {
		t.Errorf("write KSC response: %v", err)
	}
}
