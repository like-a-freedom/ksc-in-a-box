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

func TestLiveW2ClosureHTTP(t *testing.T) {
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
	key, err := adapter.NewReferenceKey([]byte("live-w2-closure-key-32-bytes-001"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration: "live-w2-closure-1",
		AllowedImpacts:   []adapter.Impact{adapter.ImpactRead, adapter.ImpactUpdate, adapter.ImpactExecute, adapter.ImpactDestructive},
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint:         endpoint,
		TargetGeneration: "live-w2-closure-1",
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
		BearerToken: "live-w2-closure-token-123",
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
		r.Header.Set("Authorization", "Bearer live-w2-closure-token-123")
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		t.Logf("%s %s -> %d %s", method, path, w.Code, strings.TrimSpace(w.Body.String()))
		return w
	}

	// Resolve bogus ID should be a clean upstream/not-found error, not 500.
	w := call(http.MethodPost, "/v1/tasks/resolve", map[string]any{"prts_task_id": "nonexistent-probe"})
	if w.Code >= 500 && w.Code != http.StatusBadGateway {
		t.Fatalf("resolve bogus = %d", w.Code)
	}
	// Statistics request on bogus ID is accepted by KSC ({} ack) — pipeline should return 202.
	w = call(http.MethodPost, "/v1/tasks/statistics/request", map[string]any{"task_ids": []string{"nonexistent-probe"}})
	if w.Code != http.StatusAccepted {
		t.Fatalf("requestTaskStatistics = %d body=%s", w.Code, w.Body.String())
	}
	// Revision read on missing object returns KLTSK 3702 -> mapped upstream error, not panic/500.
	w = call(http.MethodGet, "/v1/tasks/revisions/0_0", nil)
	if w.Code == http.StatusInternalServerError {
		t.Fatalf("getTaskByRevision = 500 body=%s", w.Body.String())
	}
}
