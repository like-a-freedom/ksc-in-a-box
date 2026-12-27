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

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestLiveReadRoutesDeliveryToServer(t *testing.T) {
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
	key, err := adapter.NewReferenceKey([]byte("live-w57-test-key-32-bytes-00001"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{TargetGeneration: "kscl17"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint:         endpoint,
		TargetGeneration: "kscl17",
		ReferenceKey:     key,
		RootCAs:          roots,
		Authorize:        policy.Authorize,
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
		BearerToken: "live-w57-token-123456",
		MaxInFlight: 2,
		MaxQueue:    2,
		Policy:      policy,
	})
	if err != nil {
		t.Fatal(err)
	}
	paths := []string{
		// W5 Delivery / Updates / Licensing
		"/v1/packages",
		"/v1/packages/v2",
		"/v1/packages/executables",
		"/v1/traffic/restrictions",
		"/v1/update-agents",
		"/v1/update-agents/auto-assign",
		"/v1/updates",
		"/v1/updates/available",
		"/v1/vapm/base-ready",
		"/v1/vapm/attributes-version",
		"/v1/licenses/products",
		"/v1/licenses/limited-mode",
		"/v1/licenses/total-count",
		"/v1/licenses/free-count",
		// W6 Access Control / TOTP / Topology
		"/v1/access/users",
		"/v1/access/current-user",
		"/v1/access/current-user/details",
		"/v1/access/current-user/trustee-id",
		"/v1/access/current-user/password-expiring",
		"/v1/access/totp/required-all",
		"/v1/access/totp/settings",
		"/v1/access/totp/can-configure",
		"/v1/topology/servers",
		"/v1/topology/vservers",
		// W7 Server Settings / App Control / Mobile
		"/v1/server/shared-folder",
		"/v1/server/database/size",
		"/v1/server/database/data-size",
		"/v1/server/database/events-count",
		"/v1/server/database/is-cloud-sql",
		"/v1/server/database/is-linux-sql",
		"/v1/server/sso/entra-id/enabled",
		"/v1/server/sso/entra-id/settings",
		"/v1/server/sso/entra-id/scanning-enabled",
		"/v1/server/gcm/present",
		"/v1/server/gcm/propagation-2vs",
		"/v1/server/gcm/settings",
		"/v1/server/web/custom-pkg-fqdn",
		"/v1/server/web/remote-hosts",
		"/v1/server/ksn/settings",
		"/v1/server/ksn/connection",
		"/v1/server/ksn/stats-needed",
		"/v1/server/migration/products",
		"/v1/server/integrity",
		"/v1/server/oauth2/clients",
		"/v1/server/oauth2/resource-servers",
		"/v1/server/transport/managed-ksm",
		"/v1/server/transport/managed-agentless",
		"/v1/app-control/categories/mod-counter",
		"/v1/app-control/categories/sync-id",
		"/v1/mobile/pki/enabled",
		"/v1/mobile/pki/issuance-settings",
		"/v1/mobile/commands/library",
		"/v1/mobile/safe-browser-autoinstall",
		"/v1/mobile/eulas/unaccepted",
		"/v1/mobile/devices",
	}
	for _, p := range paths {
		req := httptest.NewRequest(http.MethodGet, p, nil)
		req.Header.Set("Authorization", "Bearer live-w57-token-123456")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d: %s", p, rec.Code, rec.Body.String())
			continue
		}
		t.Logf("OK %s (%d bytes)", p, rec.Body.Len())
	}
}
