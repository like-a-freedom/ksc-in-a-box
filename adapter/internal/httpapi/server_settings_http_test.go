package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestServerSettingsHTTPRoutesReadOnlyPolicyAndMAC(t *testing.T) {
	peer := ktest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
		switch call.Method {
		case "/api/v1.0/Session.StartSession":
			ktest.WriteSession(t, w, "s1")
		case "/api/v1.0/Session.EndSession":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/AdmServerSettings.GetSharedFolder":
			_, _ = w.Write([]byte(`{"PxgRetVal":"/var/opt/kaspersky/share"}`))
		case "/api/v1.0/DatabaseInfo.GetDBSize",
			"/api/v1.0/DatabaseInfo.GetDBDataSize",
			"/api/v1.0/DatabaseInfo.GetDBEventsCount",
			"/api/v1.0/ServerTransportSettings.GetNumberOfManagedDevicesKSM",
			"/api/v1.0/ServerTransportSettings.GetNumberOfManagedDevicesAgentless",
			"/api/v1.0/FileCategorizer2.GetCategoriesModificationCounter",
			"/api/v1.0/FileCategorizer2.GetSyncId":
			_, _ = w.Write([]byte(`{"PxgRetVal":10}`))
		case "/api/v1.0/DatabaseInfo.IsCloudSQL",
			"/api/v1.0/DatabaseInfo.IsLinuxSQL",
			"/api/v1.0/EntraIdSso.GetEntraIdEnabled",
			"/api/v1.0/EntraIdSso.GetScanningEnabledFlag",
			"/api/v1.0/Gcm.CheckIfGcmServerSettingsPresent",
			"/api/v1.0/KsnInternal.CheckKsnConnection",
			"/api/v1.0/KsnInternal.NeedToSendStatistics",
			"/api/v1.0/MdmCertCtrlApi.CheckPkiEnabled",
			"/api/v1.0/UserDevicesApi.GetSafeBrowserAutoinstallFlag":
			_, _ = w.Write([]byte(`{"PxgRetVal":false}`))
		case "/api/v1.0/EntraIdSso.GetSettings":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{}}}`))
		case "/api/v1.0/Gcm.GetGcmPropagation2VS":
			_, _ = w.Write([]byte(`{"bPropagate2VS":true}`))
		case "/api/v1.0/Gcm.GetGcmServerSettings":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/IWebSrvSettings.GetCustomPkgHttpFqdn":
			_, _ = w.Write([]byte(`{"PxgRetVal":""}`))
		case "/api/v1.0/IWebSrvRemoteSettings.GetRemoteWebServerHosts",
			"/api/v1.0/MigrationData.AcquireKnownProducts",
			"/api/v1.0/OAuth2.GetClients",
			"/api/v1.0/OAuth2.GetResServers",
			"/api/v1.0/MdmCertCtrlApi.GetIssuanceSettings",
			"/api/v1.0/UserDevicesApi.GetCommandsLibrary",
			"/api/v1.0/UserDevicesApi.GetNotAcceptedEulaIds",
			"/api/v1.0/UserDevicesApi.GetDevices":
			_, _ = w.Write([]byte(`{"PxgRetVal":[]}`))
		case "/api/v1.0/KsnInternal.GetSettings":
			_, _ = w.Write([]byte(`{"pSettings":{"type":"params","value":{"KSNPROXY_ENABLE":true}}}`))
		case "/api/v1.0/ModulesIntegrityCheck.GetIntegrityCheckInfo":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"IsInvoked":false}}}`))
		default:
			t.Errorf("unexpected KSC call %s", call.Method)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	key, err := adapter.NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{TargetGeneration: "gen-server"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint: peer.Endpoint(), TargetGeneration: "gen-server", ReferenceKey: key,
		RootCAs: peer.CertPool(), Authorize: policy.Authorize,
		Credentials: func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	h, err := NewHandler(HandlerConfig{Client: client, BearerToken: "tok-server-123456", MaxInFlight: 2, MaxQueue: 2, Policy: policy})
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Authorization", "Bearer tok-server-123456")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	for _, path := range []string{
		"/v1/server/shared-folder", "/v1/server/database/size", "/v1/server/database/data-size",
		"/v1/server/database/events-count", "/v1/server/database/is-cloud-sql", "/v1/server/database/is-linux-sql",
		"/v1/server/sso/entra-id/enabled", "/v1/server/sso/entra-id/settings", "/v1/server/sso/entra-id/scanning-enabled",
		"/v1/server/gcm/present", "/v1/server/gcm/propagation-2vs", "/v1/server/gcm/settings",
		"/v1/server/web/custom-pkg-fqdn", "/v1/server/web/remote-hosts",
		"/v1/server/ksn/settings", "/v1/server/ksn/connection", "/v1/server/ksn/stats-needed",
		"/v1/server/migration/products", "/v1/server/integrity",
		"/v1/server/oauth2/clients", "/v1/server/oauth2/resource-servers",
		"/v1/server/transport/managed-ksm", "/v1/server/transport/managed-agentless",
		"/v1/app-control/categories/mod-counter", "/v1/app-control/categories/sync-id",
		"/v1/mobile/pki/enabled", "/v1/mobile/pki/issuance-settings",
		"/v1/mobile/commands/library", "/v1/mobile/safe-browser-autoinstall",
		"/v1/mobile/eulas/unaccepted", "/v1/mobile/devices",
	} {
		if w := do(http.MethodGet, path); w.Code != http.StatusOK {
			t.Errorf("GET %s = %d: %s", path, w.Code, w.Body.String())
		}
	}
	for _, tc := range []struct{ method, path string }{
		{http.MethodDelete, "/v1/app-control/categories/cat_1_bad"},
		{http.MethodDelete, "/v1/mobile/devices/mdev_1_bad"},
	} {
		if w := do(tc.method, tc.path); w.Code != http.StatusForbidden {
			t.Errorf("%s %s under read-only = %d, want 403", tc.method, tc.path, w.Code)
		}
	}
}
