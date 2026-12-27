//go:build live

package httpapi

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestLiveNetworkRulesHTTP(t *testing.T) {
	if os.Getenv("KSC_LIVE_TEST") != "1" {
		t.Skip("set KSC_LIVE_TEST=1")
	}
	endpoint := strings.TrimRight(os.Getenv("KSC_LIVE_ENDPOINT"), "/")
	account := os.Getenv("KSC_LIVE_ACCOUNT")
	pwBytes, err := os.ReadFile(os.Getenv("KSC_LIVE_PASSWORD_FILE"))
	if err != nil {
		t.Fatal(err)
	}
	pass := strings.TrimRight(string(pwBytes), "\r\n")
	caPEM, err := os.ReadFile(os.Getenv("KSC_LIVE_CA_FILE"))
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		t.Fatal("bad ca")
	}
	key, err := adapter.NewReferenceKey([]byte("live-w1-closure-key-32-bytes-001"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration: "live-closure-1",
		AllowedImpacts:   []adapter.Impact{adapter.ImpactRead, adapter.ImpactUpdate, adapter.ImpactExecute, adapter.ImpactDestructive},
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint:         endpoint,
		TargetGeneration: "live-closure-1",
		ReferenceKey:     key,
		RootCAs:          roots,
		Authorize:        policy.Authorize,
		Limits:           adapter.Limits{Timeout: 15 * time.Second, CleanupTimeout: 3 * time.Second},
		Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials(account, pass), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()
	h, err := NewHandler(HandlerConfig{
		Client:      client,
		BearerToken: "live-closure-token-123456",
		MaxInFlight: 2,
		MaxQueue:    2,
		Policy:      policy,
	})
	if err != nil {
		t.Fatal(err)
	}
	call := func(method, path string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		r := httptest.NewRequest(method, path, &buf)
		r.Header.Set("Authorization", "Bearer live-closure-token-123456")
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		t.Logf("%s %s -> %d %s", method, path, w.Code, strings.TrimSpace(w.Body.String()))
		return w
	}

	// Move rule lifecycle.
	w := call(http.MethodPost, "/v1/move-rules", map[string]any{"name": "live-closure-rule", "group_id": 1, "options": 0, "query": "(&(KLHST_WKS_FROM_UNASSIGNED <> 0)(KLHST_WKS_WINHOSTNAME=\"TEST*\"))"})
	if w.Code != http.StatusCreated {
		t.Fatalf("createMoveRule = %d", w.Code)
	}
	var created struct {
		ID  int    `json:"id"`
		Ref string `json:"ref"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &created); err != nil || created.Ref == "" {
		t.Fatalf("decode createMoveRule: %v body=%s", err, w.Body.String())
	}
	defer call(http.MethodDelete, "/v1/move-rules/"+created.Ref, nil)
	w = call(http.MethodPatch, "/v1/move-rules/"+created.Ref, map[string]any{"name": "live-closure-renamed"})
	if w.Code != http.StatusOK {
		t.Fatalf("updateMoveRule = %d", w.Code)
	}

	// Scan range list (read).
	w = call(http.MethodGet, "/v1/scan-ranges", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listScanRanges = %d", w.Code)
	}

	// NLA network lifecycle.
	w = call(http.MethodPost, "/v1/networks", map[string]any{"name": "live-closure-net"})
	if w.Code != http.StatusCreated {
		t.Fatalf("createNetwork = %d", w.Code)
	}
	var netRes struct {
		Ref string `json:"ref"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &netRes); err != nil || netRes.Ref == "" {
		t.Fatalf("decode createNetwork: %v body=%s", err, w.Body.String())
	}
	defer call(http.MethodDelete, "/v1/networks/"+netRes.Ref, nil)

	// AD child OUs/computers list under root (our refs cannot encode 0; use literal 0 path handled by handler).
	w = call(http.MethodGet, "/v1/ad/ous/0/children", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listAdChildOUs = %d", w.Code)
	}
	w = call(http.MethodGet, "/v1/ad/groups", nil)
	if w.Code != http.StatusOK {
		t.Fatalf("listAdGroups = %d", w.Code)
	}

	cidr := "172.31.0.0/24"
	w = call(http.MethodPost, "/v1/subnets", map[string]any{"cidr": cidr, "name": "live-closure-subnet"})
	if w.Code != http.StatusCreated {
		t.Fatalf("createSubnet = %d body=%s", w.Code, w.Body.String())
	}
	defer call(http.MethodDelete, "/v1/subnets", map[string]any{"cidr": cidr})
}
