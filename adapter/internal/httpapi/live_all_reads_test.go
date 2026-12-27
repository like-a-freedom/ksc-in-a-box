//go:build live

package httpapi

import (
	"context"
	"crypto/x509"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestLiveReadRoutesGroupsToEvents(t *testing.T) {
	if os.Getenv("KSC_LIVE_TEST") != "1" {
		t.Skip("set KSC_LIVE_TEST=1 to run live read acceptance against kscl17-server-1")
	}
	endpoint := strings.TrimRight(os.Getenv("KSC_LIVE_ENDPOINT"), "/")
	account := os.Getenv("KSC_LIVE_ACCOUNT")
	pwFile := os.Getenv("KSC_LIVE_PASSWORD_FILE")
	caPath := os.Getenv("KSC_LIVE_CA_FILE")
	if endpoint == "" || account == "" || pwFile == "" || caPath == "" {
		t.Fatal("KSC_LIVE_ENDPOINT, KSC_LIVE_ACCOUNT, KSC_LIVE_PASSWORD_FILE, and KSC_LIVE_CA_FILE are required")
	}
	pwBytes, err := os.ReadFile(pwFile)
	if err != nil {
		t.Fatalf("read password file: %v", err)
	}
	user, pass := account, strings.TrimRight(string(pwBytes), "\r\n")
	caPEM, err := os.ReadFile(caPath)
	if err != nil {
		t.Fatalf("read CA cert: %v", err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caPEM) {
		t.Fatal("failed to parse CA cert")
	}
	key, err := adapter.NewReferenceKey([]byte("live-w14-test-key-32-bytes-00001"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{TargetGeneration: "live-ro-1"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint:         endpoint,
		TargetGeneration: "live-ro-1",
		ReferenceKey:     key,
		RootCAs:          roots,
		Authorize:        policy.Authorize,
		Limits:           adapter.Limits{Timeout: 15 * time.Second, CleanupTimeout: 3 * time.Second},
		Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials(user, pass), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	h, err := NewHandler(HandlerConfig{
		Client:      client,
		BearerToken: "live-ro-bearer-token-123456",
		MaxInFlight: 2,
		MaxQueue:    2,
		Policy:      policy,
	})
	if err != nil {
		t.Fatal(err)
	}
	get := func(path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("Authorization", "Bearer live-ro-bearer-token-123456")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	paths := []string{
		"/v1/groups/roots",
		"/v1/tags",
		"/v1/tag-rules",
		"/v1/move-rules",
		"/v1/networks",
		"/v1/inventory/products",
		"/v1/inventory/patches",
		"/v1/inventory/observed-apps",
		"/v1/inventory/competitor-inis",
		"/v1/inventory/hardware/rules",
		"/v1/inventory/hardware/columns",
		"/v1/policies/outbreak",
		"/v1/events/notifications/settings",
		"/v1/events/notifications/limits",
		"/v1/events/siem/settings",
		"/v1/events/sms/allowed",
		"/v1/events/spam",
		"/v1/reports/types",
		"/v1/reports/dashboards",
		"/v1/reports",
	}
	for _, path := range paths {
		w := get(path)
		if w.Code != http.StatusOK {
			t.Errorf("GET %s = %d: %s", path, w.Code, strings.TrimSpace(w.Body.String()))
		} else {
			t.Logf("OK %s (%d bytes)", path, w.Body.Len())
		}
	}
}
