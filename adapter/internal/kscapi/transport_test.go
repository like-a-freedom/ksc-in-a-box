package kscapi

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestTransportSessionReuseAndRequestIDFormat(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession":    sessionStartHandler(t, "sess-1"),
		"HostGroup.GroupIdGroups": groupIDHandler(t),
	}, func() time.Time { return now })
	defer closeTransport(t, c)

	traceID := [16]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}
	for i := 0; i < 2; i++ {
		if _, err := c.GroupIdGroups(t.Context(), newBudget(), traceID); err != nil {
			t.Fatalf("Call #%d: %v", i, err)
		}
	}

	starts, hosts := 0, 0
	var requestIDs []string
	for _, call := range peer.Calls() {
		switch {
		case strings.HasSuffix(call.Method, "/Session.StartSession"):
			starts++
			if call.Auth != `KSCBasic user="YWRtaW4=", pass="czNjcmV0", internal="1"` {
				t.Error("StartSession must send the internal account and password in separate base64 parameters")
			}
		case strings.HasSuffix(call.Method, "/HostGroup.GroupIdGroups"):
			hosts++
			if call.Session != "sess-1" {
				t.Errorf("GroupIdGroups X-KSC-Session = %q, want sess-1", call.Session)
			}
			requestIDs = append(requestIDs, call.RequestID)
		}
	}
	if starts != 1 || hosts != 2 {
		t.Fatalf("StartSession=%d GroupIdGroups=%d, want 1 and 2", starts, hosts)
	}
	if len(requestIDs) != 2 {
		t.Fatalf("request IDs = %d, want 2", len(requestIDs))
	}
	for _, id := range requestIDs {
		if len(id) != 33 || id[16] != '_' || id != strings.ToUpper(id) {
			t.Errorf("request ID %q is not uppercase 16HEX_16HEX", id)
		}
	}
	if requestIDs[0][:16] != requestIDs[1][:16] {
		t.Errorf("trace prefixes differ: %q and %q", requestIDs[0], requestIDs[1])
	}
	if requestIDs[0][17:] == requestIDs[1][17:] {
		t.Errorf("span IDs unexpectedly match: %q", requestIDs[0][17:])
	}
}

func TestTransportPasswordRejectionLatches(t *testing.T) {
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			w.Header().Set("WWW-Authenticate", `KSCBasic realm="KSC"`)
			w.WriteHeader(http.StatusUnauthorized)
			if _, err := w.Write([]byte(`{"PxgError":{"module":"SPL","code":2011,"subcode":0,"message":"bad creds"}}`)); err != nil {
				t.Errorf("write login failure: %v", err)
			}
		},
		"HostGroup.GroupIdGroups": groupIDHandler(t),
	}, time.Now)
	defer closeTransport(t, c)

	for i := 0; i < 4; i++ {
		_, err := c.GroupIdGroups(t.Context(), newBudget(), trace())
		if got := authKind(err); got != AuthPasswordRejected {
			t.Fatalf("Call #%d auth kind = %v, err=%v; want password rejected", i, got, err)
		}
	}
	if got := countStartSessions(peer); got != 1 {
		t.Errorf("StartSession calls = %d, want 1 after rejection latch", got)
	}
}

func TestTransportMFACleansProvisionalSession(t *testing.T) {
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			w.Header().Set("WWW-Authenticate", `KSCMFA type="totpreg"`)
			w.Header().Set("X-KSC-Session", "prov-1")
			w.WriteHeader(http.StatusUnauthorized)
			if _, err := w.Write([]byte(`{"PxgError":{"module":"KLSTD","code":2,"subcode":0,"message":"mfa"}}`)); err != nil {
				t.Errorf("write login failure: %v", err)
			}
		},
		"Session.EndSession": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			if call.Session != "prov-1" {
				t.Errorf("EndSession X-KSC-Session = %q, want prov-1", call.Session)
			}
			writeOK(t, w)
		},
		"HostGroup.GroupIdGroups": groupIDHandler(t),
	}, time.Now)
	defer closeTransport(t, c)

	_, err := c.GroupIdGroups(t.Context(), newBudget(), trace())
	if got := authKind(err); got != AuthEnrollmentRequired {
		t.Fatalf("Call auth kind = %v, err=%v; want enrollment required", got, err)
	}
	if countStartSessions(peer) != 1 || countEndSessions(peer) != 1 {
		t.Fatalf("StartSession=%d EndSession=%d, want 1 each", countStartSessions(peer), countEndSessions(peer))
	}
}

func TestTransportCompletesRecognizedTOTPChallenge(t *testing.T) {
	var totpCalls int
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			if strings.HasPrefix(call.Auth, "KSCBasic ") {
				w.Header().Set("WWW-Authenticate", `KSCMFA type="totp", lengthHint="6"`)
				w.Header().Set("X-KSC-Session", "prov-1")
				w.WriteHeader(http.StatusUnauthorized)
				if _, err := w.Write([]byte(`{"PxgError":{"module":"KLSTD","code":2,"subcode":0,"message":"mfa"}}`)); err != nil {
					t.Errorf("write login failure: %v", err)
				}
				return
			}
			if call.Auth != `KSCMFA totp="000123"` || call.Session != "prov-1" {
				t.Errorf("MFA request auth=%q session=%q", call.Auth, call.Session)
			}
			writeSession(t, w, "sess-1")
		},
		"Session.EndSession":      func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) { writeOK(t, w) },
		"HostGroup.GroupIdGroups": groupIDHandler(t),
	}, time.Now)
	c.cfg.TOTP = func(context.Context) (string, error) {
		totpCalls++
		return "000123", nil
	}
	defer closeTransport(t, c)
	if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); err != nil {
		t.Fatalf("Call with TOTP: %v", err)
	}
	if totpCalls != 1 || countStartSessions(peer) != 2 || countMethod(peer, "/HostGroup.GroupIdGroups") != 1 {
		t.Fatalf("TOTP calls=%d StartSession=%d GroupIdGroups=%d, want 1, 2 and 1", totpCalls, countStartSessions(peer), countMethod(peer, "/HostGroup.GroupIdGroups"))
	}
}

func TestTransportProactiveIdleAndAgeRotation(t *testing.T) {
	for _, tc := range []struct {
		name string
		age  time.Duration
	}{
		{name: "idle", age: 16 * time.Minute},
		{name: "absolute age", age: 4 * time.Hour},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
			cur := base
			var session int32
			c, peer := routesClient(t, map[string]ktest.HandlerFunc{
				"Session.StartSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
					writeSession(t, w, fmt.Sprintf("sess-%d", atomic.AddInt32(&session, 1)))
				},
				"Session.EndSession":      func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) { writeOK(t, w) },
				"HostGroup.GroupIdGroups": groupIDHandler(t),
			}, func() time.Time { return cur })
			defer closeTransport(t, c)

			for i := 0; i < 2; i++ {
				if i == 1 {
					cur = base.Add(tc.age)
				}
				if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); err != nil {
					t.Fatalf("Call #%d: %v", i, err)
				}
			}
			if countStartSessions(peer) != 2 || countEndSessions(peer) != 1 {
				t.Fatalf("StartSession=%d EndSession=%d, want 2 and 1", countStartSessions(peer), countEndSessions(peer))
			}
			var hostSessions []string
			for _, call := range peer.Calls() {
				if strings.HasSuffix(call.Method, "/HostGroup.GroupIdGroups") {
					hostSessions = append(hostSessions, call.Session)
				}
			}
			if len(hostSessions) != 2 || hostSessions[0] != "sess-1" || hostSessions[1] != "sess-2" {
				t.Fatalf("GroupIdGroups sessions = %v, want [sess-1 sess-2]", hostSessions)
			}
		})
	}
}

func TestTransportSinglePreHandle401Reauth(t *testing.T) {
	var fails int32
	expire := func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
		w.Header().Set("WWW-Authenticate", `KSCBasic realm="KSC"`)
		w.WriteHeader(http.StatusUnauthorized)
	}
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession":        sessionStartHandler(t, "sess-1"),
		"HostGroup.GroupIdUnassigned": expire,
		"HostGroup.GroupIdGroups": func(w http.ResponseWriter, r *http.Request, call ktest.Call) {
			if atomic.AddInt32(&fails, 1) == 1 {
				expire(w, r, call)
				return
			}
			groupIDHandler(t)(w, r, call)
		},
	}, time.Now)
	defer closeTransport(t, c)

	budget := newBudget()
	if _, err := c.GroupIdGroups(t.Context(), budget, trace()); err != nil {
		t.Fatalf("replay-safe Call: %v", err)
	}
	if got := countStartSessions(peer); got != 2 {
		t.Errorf("StartSession calls = %d, want 2 after one reauth", got)
	}
	if got := countMethod(peer, "/HostGroup.GroupIdGroups"); got != 2 {
		t.Errorf("GroupIdGroups calls = %d, want 2", got)
	}

	if _, err := c.GroupIdUnassigned(t.Context(), budget, trace()); authKind(err) != AuthSessionExpired {
		t.Fatalf("second expiry in the same operation must be terminal: %v", err)
	}
	if countStartSessions(peer) != 2 || countMethod(peer, "/HostGroup.GroupIdUnassigned") != 1 {
		t.Errorf("second expiry retried within one budget, logins = %d", countStartSessions(peer))
	}
	if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); err != nil || countStartSessions(peer) != 3 {
		t.Errorf("a new operation must establish its own session: logins=%d err=%v", countStartSessions(peer), err)
	}

	var attempts int32
	c2, peer2 := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "sess-2"),
		"HostGroup.FindHosts": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			atomic.AddInt32(&attempts, 1)
			w.Header().Set("WWW-Authenticate", `KSCBasic realm="KSC"`)
			w.WriteHeader(http.StatusUnauthorized)
		},
	}, time.Now)
	defer closeTransport(t, c2)
	_, err := c2.SearchHosts(t.Context(), newBudget(), trace(), FindHostsRequest{GroupID: 1, RowsLimit: 2, AccessorLifetimeSec: 60})
	if err == nil || atomic.LoadInt32(&attempts) != 1 || countHostCalls(peer2) != 1 {
		t.Fatalf("non-replay-safe call err=%v attempts=%d peer calls=%d, want error and one attempt", err, attempts, countHostCalls(peer2))
	}
}

func TestTransportNoSilentReplayOnKeepAliveReset(t *testing.T) {
	var posts int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case MethodStartSession:
			writeSession(t, w, "sess-1")
		case MethodEndSession:
			writeOK(t, w)
		case MethodFindHosts:
			atomic.AddInt32(&posts, 1)
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				t.Error("TLS server response writer does not support hijacking")
				return
			}
			conn, _, err := hijacker.Hijack()
			if err != nil {
				t.Errorf("hijack reused keep-alive connection: %v", err)
				return
			}
			if err := conn.Close(); err != nil {
				t.Errorf("close hijacked connection: %v", err)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	server.EnableHTTP2 = false
	server.StartTLS()
	defer server.Close()
	roots := x509.NewCertPool()
	roots.AddCert(server.Certificate())
	c, err := NewClient(testTransportConfig(server.URL, roots, time.Now))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	baseTransport := c.httpClient.Transport
	c.httpClient.Transport = roundTripperFunc(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == MethodFindHosts && req.GetBody != nil {
			t.Error("non-replayable POST has a GetBody callback")
		}
		return baseTransport.RoundTrip(req)
	})
	defer closeTransport(t, c)

	_, err = c.SearchHosts(t.Context(), newBudget(), trace(), FindHostsRequest{GroupID: 1, RowsLimit: 2, AccessorLifetimeSec: 60})
	if err == nil {
		t.Fatal("Call over reset keep-alive socket unexpectedly succeeded")
	}
	if got := atomic.LoadInt32(&posts); got != 1 {
		t.Errorf("FindHosts POSTs = %d, want exactly 1 after reset", got)
	}
	var transportErr *TransportError
	if !errors.As(err, &transportErr) || !transportErr.ReplayUnsafe {
		t.Errorf("Call error = %T %v, want ReplayUnsafe TransportError", err, err)
	}
}

func TestTransportRejectsCredentialAccountChange(t *testing.T) {
	account := "admin"
	now := time.Now()
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession":    sessionStartHandler(t, "sess-1"),
		"HostGroup.GroupIdGroups": groupIDHandler(t),
	}, func() time.Time { return now })
	c.cfg.IdleLimit = time.Second
	c.cfg.Credentials = func(context.Context) (string, string, error) {
		return account, "s3cret", nil
	}
	defer closeTransport(t, c)
	if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); err != nil {
		t.Fatalf("first Call: %v", err)
	}
	now = now.Add(2 * time.Second)
	account = "other"
	if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); !errors.Is(err, ErrAccountChanged) {
		t.Fatalf("second Call error = %v, want ErrAccountChanged", err)
	}
	if countStartSessions(peer) != 1 || countMethod(peer, "/HostGroup.GroupIdGroups") != 1 {
		t.Fatalf("StartSession=%d GroupIdGroups=%d, want one each", countStartSessions(peer), countMethod(peer, "/HostGroup.GroupIdGroups"))
	}
}

func TestTransportUntrustedTLSSendsNoCredentials(t *testing.T) {
	peer := ktest.NewPeer(t)
	c, err := NewClient(testTransportConfig(peer.Endpoint(), x509.NewCertPool(), time.Now))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer closeTransport(t, c)

	_, err = c.GroupIdGroups(t.Context(), newBudget(), trace())
	if err == nil {
		t.Fatal("Call with an untrusted server certificate unexpectedly succeeded")
	}
	if got := len(peer.Calls()); got != 0 {
		t.Errorf("peer calls = %d, want 0 before TLS trust is established", got)
	}
}

func TestBudgetPreservesCleanupReserve(t *testing.T) {
	b := &Budget{MaxRPCs: 3, MaxBytes: 100, ReserveRPCs: 1, ReserveBytes: 20}
	if err := b.acquireRPC(false); err != nil {
		t.Fatalf("acquireRPC first RPC: %v", err)
	}
	if err := b.consumeBytes(0, false); err != nil {
		t.Fatalf("consumeBytes first RPC: %v", err)
	}
	if err := b.acquireRPC(false); err != nil {
		t.Fatalf("acquireRPC second RPC: %v", err)
	}
	if err := b.consumeBytes(80, false); err != nil {
		t.Fatalf("consumeBytes second RPC: %v", err)
	}
	if b.CanAcquire() {
		t.Fatal("CanAcquire = true after exhausting ordinary RPC reserve")
	}
	if err := b.acquireRPC(false); err == nil {
		t.Fatal("acquireRPC spent reserved capacity")
	}
	if err := b.acquireRPC(true); err != nil {
		t.Fatalf("acquireRPC cleanup reserve: %v", err)
	}
	if err := b.consumeBytes(20, true); err != nil {
		t.Fatalf("consumeBytes cleanup reserve: %v", err)
	}
	if err := b.acquireRPC(true); err == nil {
		t.Fatal("acquireRPC exceeded cleanup reserve")
	}
}

func routesClient(t *testing.T, routes map[string]ktest.HandlerFunc, now Clock) (*Client, *ktest.Peer) {
	t.Helper()
	if routes["Session.EndSession"] == nil {
		routes["Session.EndSession"] = func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			writeOK(t, w)
		}
	}
	peer := ktest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, r *http.Request, call ktest.Call) {
		method := strings.TrimPrefix(r.URL.Path, "/api/v1.0/")
		handler := routes[method]
		if handler == nil {
			http.Error(w, "no route for "+method, http.StatusNotFound)
			return
		}
		handler(w, r, call)
	})
	c, err := NewClient(testTransportConfig(peer.Endpoint(), peer.CertPool(), now))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c, peer
}

func testTransportConfig(endpoint string, roots *x509.CertPool, now Clock) TransportConfig {
	return TransportConfig{
		Endpoint:       endpoint,
		RootCAs:        roots,
		IdleLimit:      15 * time.Minute,
		MaxSessionAge:  3 * time.Hour,
		CleanupTimeout: 10 * time.Second,
		Now:            now,
		Credentials: func(context.Context) (string, string, error) {
			return "admin", "s3cret", nil
		},
	}
}

func newBudget() *Budget {
	return &Budget{MaxRPCs: 100, MaxBytes: 1 << 20, ReserveRPCs: 5, ReserveBytes: 1 << 16}
}

func trace() [16]byte { return [16]byte{9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9, 9} }

func authKind(err error) AuthErrorKind {
	var transportErr *TransportError
	if errors.As(err, &transportErr) {
		return transportErr.AuthKind
	}
	return AuthNone
}

func sessionStartHandler(t *testing.T, sessionID string) ktest.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) { writeSession(t, w, sessionID) }
}

func groupIDHandler(t *testing.T) ktest.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
		w.Header().Set("Content-Type", "application/json")
		_, err := w.Write([]byte(`{"PxgRetVal":1}`))
		if err != nil {
			t.Errorf("write group response: %v", err)
		}
	}
}

func writeSession(t *testing.T, w http.ResponseWriter, sessionID string) {
	t.Helper()
	ktest.WriteSession(t, w, sessionID)
}

func writeOK(t *testing.T, w http.ResponseWriter) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	if _, err := w.Write([]byte(`{}`)); err != nil {
		t.Errorf("write success response: %v", err)
	}
}

func closeTransport(t *testing.T, c *Client) {
	t.Helper()
	if err := c.Close(context.Background()); err != nil {
		t.Errorf("close KSC transport: %v", err)
	}
}

func countStartSessions(peer *ktest.Peer) int { return countMethod(peer, "/Session.StartSession") }
func countEndSessions(peer *ktest.Peer) int   { return countMethod(peer, "/Session.EndSession") }
func countHostCalls(peer *ktest.Peer) int     { return countMethod(peer, "/HostGroup.FindHosts") }

func countMethod(peer *ktest.Peer, suffix string) int {
	n := 0
	for _, call := range peer.Calls() {
		if strings.HasSuffix(call.Method, suffix) {
			n++
		}
	}
	return n
}

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (fn roundTripperFunc) RoundTrip(req *http.Request) (*http.Response, error) { return fn(req) }

func TestTransportOnlyLatchesDefinitiveFirstFactorFailures(t *testing.T) {
	for _, tc := range []struct {
		name, module, code string
		wantStarts         int
	}{
		{name: "ambiguous", wantStarts: 2},
		{name: "access denied", module: "KLSTD", code: "1184", wantStarts: 2},
		{name: "bad credentials", module: "SPL", code: "2011", wantStarts: 1},
		{name: "blocked", module: "SPL", code: "2013", wantStarts: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, peer := routesClient(t, map[string]ktest.HandlerFunc{
				"Session.StartSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
					w.Header().Set("WWW-Authenticate", "KSCBasic")
					if tc.module != "" {
						w.Header().Set("X-KSC-ErrorModule", tc.module)
						w.Header().Set("X-KSC-ErrorId", tc.code)
					}
					http.Error(w, "Authentication failure", http.StatusUnauthorized)
				},
			}, time.Now)
			defer closeTransport(t, c)
			for range 2 {
				if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); err == nil {
					t.Fatal("authentication failure accepted")
				}
			}
			if got := countStartSessions(peer); got != tc.wantStarts {
				t.Fatalf("StartSession count = %d, want %d", got, tc.wantStarts)
			}
		})
	}
}

func TestTransportAbandonsProvisionalSessionOnInvalidChallenge(t *testing.T) {
	for _, tc := range []struct {
		name, challenge, extra string
		oversized              bool
	}{
		{name: "oversize", challenge: `KSCMFA type="totp"`, oversized: true},
		{name: "unrecognized parameter", challenge: `KSCMFA subtype="totp"`},
		{name: "unknown scheme", challenge: `OtherKSCMFA type="totp"`},
		{name: "registration", challenge: `KSCMFA type="totpreg"`},
		{name: "ambiguous", challenge: `KSCMFA type="totp", type="other"`},
		{name: "two header lines", challenge: `KSCMFA type="totp"`, extra: `KSCMFA type="totpreg"`},
		{name: "conflicting length hints", challenge: `KSCMFA type="totp", lengthHint="6", lengthHint="8"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, peer := routesClient(t, map[string]ktest.HandlerFunc{
				"Session.StartSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
					w.Header().Set("WWW-Authenticate", tc.challenge)
					if tc.extra != "" {
						w.Header().Add("WWW-Authenticate", tc.extra)
					}
					w.Header().Set("X-KSC-Session", "provisional")
					if tc.oversized {
						w.Header().Set("Content-Length", "1200000")
						w.WriteHeader(http.StatusUnauthorized)
						return
					}
					http.Error(w, "Authentication failure", http.StatusUnauthorized)
				},
				"Session.EndSession": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
					if call.Session != "provisional" {
						t.Error("wrong provisional session")
					}
					writeOK(t, w)
				},
			}, time.Now)
			defer closeTransport(t, c)
			c.cfg.TOTP = func(context.Context) (string, error) {
				t.Error("unexpected TOTP callback")
				return "", ErrInvalidMFAResponse
			}
			if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); err == nil {
				t.Fatal("login succeeded")
			}
			if countStartSessions(peer) != 1 || countEndSessions(peer) != 1 {
				t.Errorf("want one attempt and one provisional EndSession")
			}
		})
	}
}

func TestBudgetRefusesDispatchAfterByteExhaustion(t *testing.T) {
	b := &Budget{MaxRPCs: 4, MaxBytes: 32, ReserveRPCs: 1, ReserveBytes: 8, UsedBytes: 24}
	if b.CanAcquire() || !errors.Is(b.acquireRPC(false), ErrBudgetExceeded) {
		t.Error("ordinary request allowed with no ordinary bytes")
	}
	if err := b.acquireRPC(true); err != nil {
		t.Fatalf("cleanup: %v", err)
	}
}

func TestSessionAcquisitionRequiresCleanupReserve(t *testing.T) {
	for _, tc := range []struct {
		name   string
		budget Budget
	}{
		{name: "missing RPC", budget: Budget{MaxRPCs: 8, MaxBytes: 256, ReserveBytes: 64}},
		{name: "no room for void response", budget: Budget{MaxRPCs: 8, MaxBytes: 256, ReserveRPCs: 1, ReserveBytes: 1}},
		{name: "spent", budget: Budget{MaxRPCs: 8, MaxBytes: 256, ReserveRPCs: 1, ReserveBytes: 64, UsedRPCs: 1, reserveRPCs: 1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, peer := routesClient(t, map[string]ktest.HandlerFunc{
				"Session.StartSession":    sessionStartHandler(t, "session"),
				"HostGroup.GroupIdGroups": groupIDHandler(t),
			}, time.Now)
			defer closeTransport(t, c)
			c.cfg.Credentials = func(context.Context) (string, string, error) {
				t.Error("asked for credentials without cleanup reserve")
				return "test", "test", nil
			}
			if _, err := c.GroupIdGroups(t.Context(), &tc.budget, trace()); !errors.Is(err, ErrBudgetExceeded) || countStartSessions(peer) != 0 {
				t.Errorf("logins=%d, error=%v", countStartSessions(peer), err)
			}
		})
	}
}

func TestSessionRotationReportsUnconfirmedCleanup(t *testing.T) {
	now := time.Now()
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession":    sessionStartHandler(t, "session"),
		"HostGroup.GroupIdGroups": groupIDHandler(t),
		"Session.EndSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			w.WriteHeader(http.StatusBadGateway)
		},
	}, func() time.Time { return now })
	defer closeTransport(t, c)
	if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); err != nil {
		t.Fatal(err)
	}
	now = now.Add(c.cfg.IdleLimit)
	_, err := c.GroupIdGroups(t.Context(), newBudget(), trace())
	var failure *TransportError
	if !errors.As(err, &failure) || failure.Method != MethodEndSession || failure.CleanupErr == nil || countStartSessions(peer) != 1 || countEndSessions(peer) != 1 {
		t.Errorf("failed rotation must report cleanup and stop before another login: %v", err)
	}
}

func TestTransportBindsAccountOnFirstLoginAttempt(t *testing.T) {
	var starts atomic.Int32
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			if starts.Add(1) == 1 {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			ktest.WriteSession(t, w, "recovered")
		},
		"HostGroup.GroupIdGroups": groupIDHandler(t),
	}, time.Now)
	defer closeTransport(t, c)
	account := "reader"
	c.cfg.Credentials = func(context.Context) (string, string, error) {
		return account, "password", nil
	}
	if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); !errors.Is(err, ErrUnexpectedStatus) {
		t.Fatalf("first login should be unavailable, got %v", err)
	}
	account = "another-reader"
	if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); !errors.Is(err, ErrAccountChanged) || countStartSessions(peer) != 1 {
		t.Fatalf("account substitution after unavailable login: starts=%d, err=%v", countStartSessions(peer), err)
	}
	account = "reader"
	if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); err != nil || countStartSessions(peer) != 2 {
		t.Fatalf("original identity could not recover: starts=%d, err=%v", countStartSessions(peer), err)
	}
}

func TestTransportRejectsUnencodableCredentialsBeforeLogin(t *testing.T) {
	for _, tc := range []struct{ name, account, password string }{
		{name: "invalid username", account: "user\xff", password: "pass"},
		{name: "invalid password", account: "user", password: "pass\xff"},
		{name: "blank username", account: "   ", password: "pass"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, peer := routesClient(t, map[string]ktest.HandlerFunc{}, time.Now)
			defer closeTransport(t, c)
			c.cfg.Credentials = func(context.Context) (string, string, error) {
				return tc.account, tc.password, nil
			}
			if _, err := c.GroupIdGroups(t.Context(), newBudget(), trace()); !errors.Is(err, ErrInvalidTransportCfg) || len(peer.Calls()) != 0 {
				t.Fatalf("bad credentials dispatched %d times, err=%v", len(peer.Calls()), err)
			}
		})
	}
}

func TestTransportCannotChooseBetweenConflictingProvisionalSessionIDs(t *testing.T) {
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			w.Header().Set("WWW-Authenticate", `KSCMFA type="totp"`)
			w.Header().Add("X-KSC-Session", "first")
			w.Header().Add("X-KSC-Session", "second")
			w.WriteHeader(http.StatusUnauthorized)
		},
	}, time.Now)
	defer closeTransport(t, c)
	c.cfg.TOTP = func(context.Context) (string, error) {
		t.Error("must not ask for a code without a unique session")
		return "", ErrInvalidMFAResponse
	}
	_, err := c.GroupIdGroups(t.Context(), newBudget(), trace())
	var failure *TransportError
	if !errors.As(err, &failure) || failure.CleanupErr == nil || !errors.Is(err, ErrMalformedResponse) {
		t.Errorf("missing uncertain cleanup evidence, got %v", err)
	}
	if len(peer.Calls()) != 1 || c.sessionID != "" {
		t.Error("ambiguous session was used or retained")
	}
}

func TestMFAMissingProvisionalIDReportsUnconfirmedCleanup(t *testing.T) {
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			w.Header().Set("WWW-Authenticate", `KSCMFA type="totp"`)
			w.WriteHeader(http.StatusUnauthorized)
		},
	}, time.Now)
	defer closeTransport(t, c)
	_, err := c.GroupIdGroups(t.Context(), newBudget(), trace())
	var failure *TransportError
	if !errors.As(err, &failure) || failure.AuthKind != AuthMFARequired || !errors.Is(failure.CleanupErr, ErrMissingSessionID) || len(peer.Calls()) != 1 {
		t.Errorf("missing challenge ownership evidence, got %v", err)
	}
}

func TestClientFormattingProtectsSession(t *testing.T) {
	const canary = "native-session-canary"
	client := &Client{sessionID: canary, account: canary}
	if strings.Contains(fmt.Sprintf("%v %+v %#v", client, client, client), canary) {
		t.Error("formatting the native client exposed its identity or session")
	}
}

func TestTransportErrorOnlyFormatsSafeMetadata(t *testing.T) {
	const canary = "upstream-secret-canary"
	providerError := errors.New(canary)
	failure := &TransportError{
		Method: MethodStartSession, Phase: "credentials", HTTPStatus: 401,
		PxgError:   &PxgError{Module: canary, Code: 1184, Subcode: 5},
		CleanupErr: providerError, Err: providerError,
	}
	if !errors.Is(failure, providerError) || !strings.Contains(failure.Error(), "1184/5") {
		t.Fatal("expected cause identity and sanitized codes")
	}
	for name, value := range map[string]any{"pointer": failure, "value": *failure} {
		t.Run(name, func(t *testing.T) {
			encoded, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(fmt.Sprintf("%+v %#v %s", value, value, encoded), canary) {
				t.Error("transport diagnostic exposed a private cause or server-supplied module")
			}
		})
	}
}
