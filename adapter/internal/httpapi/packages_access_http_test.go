package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestPackagesAccessHTTPRoutesReadOnlyPolicyAndMAC(t *testing.T) {
	peer := ktest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
		switch call.Method {
		case "/api/v1.0/Session.StartSession":
			ktest.WriteSession(t, w, "s1")
		case "/api/v1.0/Session.EndSession":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/PackagesApi.GetExecutablePackages":
			_, _ = w.Write([]byte(`{"PxgRetVal":{}}`))
		case "/api/v1.0/InvLicenseProducts.GetLicenseProducts":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"KLINVLIC_LIC_PRODUCTS_ARRAY":[]}}}`))
		case "/api/v1.0/PackagesApi.GetPackages",
			"/api/v1.0/PackagesApi.GetPackages2",
			"/api/v1.0/Updates.GetUpdatesInfo",
			"/api/v1.0/SecurityPolicy.GetUsers",
			"/api/v1.0/ServerHierarchy.GetChildServers",
			"/api/v1.0/VServers.GetVServers":
			_, _ = w.Write([]byte(`{"PxgRetVal":[]}`))
		case "/api/v1.0/TrafficManager.GetRestrictions":
			_, _ = w.Write([]byte(`{"pRestrictions":[]}`))
		case "/api/v1.0/UaControl.GetUpdateAgentsList":
			_, _ = w.Write([]byte(`{"pUaList":[]}`))
		case "/api/v1.0/UaControl.GetAssignUasAutomatically",
			"/api/v1.0/VapmControlApi.IsVapmBaseReady",
			"/api/v1.0/LicensePolicy.IsLimitedMode",
			"/api/v1.0/SecurityPolicy.IsCurrentUserPassExpiration",
			"/api/v1.0/TotpGlobalSettings.Get2FaRequiredForAll":
			_, _ = w.Write([]byte(`{"PxgRetVal":false}`))
		case "/api/v1.0/Updates.GetAvailableUpdatesInfo":
			_, _ = w.Write([]byte(`{"pUpdates":[]}`))
		case "/api/v1.0/VapmControlApi.GetAttributesSetVersionNum",
			"/api/v1.0/LicensePolicy.GetTotalLicenseCount",
			"/api/v1.0/LicensePolicy.GetFreeLicenseCount",
			"/api/v1.0/SecurityPolicy.GetCurrentUserTrusteeId":
			_, _ = w.Write([]byte(`{"PxgRetVal":1}`))
		case "/api/v1.0/SecurityPolicy.GetCurrentUserId":
			_, _ = w.Write([]byte(`{"lUserId":1,"lVsId":0}`))
		case "/api/v1.0/SecurityPolicy.GetCurrentUserId2":
			_, _ = w.Write([]byte(`{"lUserId":1,"lVsId":0,"strUserName":"kscadmin","bIsInternal":true}`))
		case "/api/v1.0/TotpGlobalSettings.GetTotpGlobalSettings":
			_, _ = w.Write([]byte(`{"pSettings":{"type":"params","value":{"TotpIssuer":"KSC"}}}`))
		case "/api/v1.0/TotpGlobalSettings.IfCanConfigure2FaSettings":
			_, _ = w.Write([]byte(`{"bCanConfigure":true,"strReason":""}`))
		default:
			t.Errorf("unexpected KSC call %s", call.Method)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	key, err := adapter.NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{TargetGeneration: "gen-w56"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint: peer.Endpoint(), TargetGeneration: "gen-w56", ReferenceKey: key,
		RootCAs: peer.CertPool(), Authorize: policy.Authorize,
		Credentials: func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	h, err := NewHandler(HandlerConfig{Client: client, BearerToken: "tok-w56-123456", MaxInFlight: 2, MaxQueue: 2, Policy: policy})
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Authorization", "Bearer tok-w56-123456")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	for _, path := range []string{
		"/v1/packages", "/v1/packages/v2", "/v1/packages/executables",
		"/v1/traffic/restrictions", "/v1/update-agents", "/v1/update-agents/auto-assign",
		"/v1/updates", "/v1/updates/available", "/v1/vapm/base-ready", "/v1/vapm/attributes-version",
		"/v1/licenses/products", "/v1/licenses/limited-mode", "/v1/licenses/total-count", "/v1/licenses/free-count",
		"/v1/access/users", "/v1/access/current-user", "/v1/access/current-user/details",
		"/v1/access/current-user/trustee-id", "/v1/access/current-user/password-expiring",
		"/v1/access/totp/required-all", "/v1/access/totp/settings", "/v1/access/totp/can-configure",
		"/v1/topology/servers", "/v1/topology/vservers",
	} {
		if w := do(http.MethodGet, path); w.Code != http.StatusOK {
			t.Errorf("GET %s = %d: %s", path, w.Code, w.Body.String())
		}
	}
	for _, tc := range []struct{ method, path string }{
		{http.MethodDelete, "/v1/packages/pkg_1_bad"},
		{http.MethodDelete, "/v1/packages/executables/pkg_1_bad"},
		{http.MethodDelete, "/v1/traffic/restrictions/1"},
		{http.MethodPatch, "/v1/update-agents/auto-assign"},
		{http.MethodDelete, "/v1/licenses/products/key_1_bad"},
		{http.MethodDelete, "/v1/access/users/usr_1_bad"},
		{http.MethodDelete, "/v1/access/security-groups/sgr_1_bad"},
		{http.MethodDelete, "/v1/access/roles/rol_1_bad"},
		{http.MethodDelete, "/v1/topology/servers/srv_1_bad"},
		{http.MethodDelete, "/v1/topology/vservers/vsr_1_bad"},
	} {
		if w := do(tc.method, tc.path); w.Code != http.StatusForbidden {
			t.Errorf("%s %s under read-only = %d, want 403", tc.method, tc.path, w.Code)
		}
	}
}
