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

func TestLiveEventsReportsHTTP(t *testing.T) {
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
	key, err := adapter.NewReferenceKey([]byte("live-w4-closure-key-32-bytes-001"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration: "live-w4-closure-1",
		AllowedImpacts:   []adapter.Impact{adapter.ImpactRead, adapter.ImpactUpdate, adapter.ImpactExecute, adapter.ImpactDestructive},
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint:         endpoint,
		TargetGeneration: "live-w4-closure-1",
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
		BearerToken: "live-w4-closure-token-123",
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
		r.Header.Set("Authorization", "Bearer live-w4-closure-token-123")
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		t.Logf("%s %s -> %d %s", method, path, w.Code, strings.TrimSpace(w.Body.String()))
		return w
	}

	for _, tc := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, "/v1/reports/ids", nil},
		{http.MethodGet, "/v1/queries/ids?type=0", nil},
		{http.MethodGet, "/v1/incidents?filter=", nil},
		{http.MethodGet, "/v1/events/killchain?host_id=x&element_id=y", nil},
	} {
		w := call(tc.method, tc.path, tc.body)
		if w.Code >= 500 && w.Code != http.StatusBadGateway {
			t.Fatalf("%s %s = %d body=%s", tc.method, tc.path, w.Code, w.Body.String())
		}
	}
}
