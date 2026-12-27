package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestGroupsExtHTTPRoutesReadOnlyPolicyAndMAC(t *testing.T) {
	peer := ktest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
		switch call.Method {
		case "/api/v1.0/Session.StartSession":
			ktest.WriteSession(t, w, "s1")
		case "/api/v1.0/Session.EndSession":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/HostsTags.ListTags.GetAllTags":
			_, _ = w.Write([]byte(`{"PxgRetVal":["lab","web"]}`))
		case "/api/v1.0/HostTagsRulesApi.GetRules":
			_, _ = w.Write([]byte(`{"PxgRetVal":null}`))
		case "/api/v1.0/HostMoveRules.GetRules":
			_, _ = w.Write([]byte(`{"PxgRetVal":null}`))
		case "/api/v1.0/NlaDefinedNetworks.GetNetworksList":
			_, _ = w.Write([]byte(`{"pNetworks":null}`))
		case "/api/v1.0/InventoryApi.GetInvProductsList":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"GNRL_EA_PARAM_1":[]}}`))
		case "/api/v1.0/InventoryApi.GetInvPatchesList":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"GNRL_EA_PARAM_1":[]}}`))
		case "/api/v1.0/InventoryApi.GetObservedApps":
			_, _ = w.Write([]byte(`{"PxgRetVal":[]}`))
		case "/api/v1.0/InventoryApi.GetSrvCompetitorIniFileInfoList":
			_, _ = w.Write([]byte(`{"PxgRetVal":[]}`))
		case "/api/v1.0/HWInvStorage.GetProcessingRules":
			_, _ = w.Write([]byte(`{"pRules":{"AutoCorporativeByType":[]}}`))
		case "/api/v1.0/HWInvStorage.EnumDynColumns":
			_, _ = w.Write([]byte(`{"arrDynColumnInfo":[]}`))
		default:
			t.Errorf("unexpected KSC call %s", call.Method)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	key, err := adapter.NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{TargetGeneration: "gen-w1ext-http"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint:         peer.Endpoint(),
		TargetGeneration: "gen-w1ext-http",
		ReferenceKey:     key,
		RootCAs:          peer.CertPool(),
		Authorize:        policy.Authorize,
		Credentials:      func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	h, err := NewHandler(HandlerConfig{
		Client:      client,
		BearerToken: "test-token-value-123456",
		MaxInFlight: 2,
		MaxQueue:    2,
		Policy:      policy,
	})
	if err != nil {
		t.Fatal(err)
	}

	req := func(method, path string, body any) *httptest.ResponseRecorder {
		var buf bytes.Buffer
		if body != nil {
			_ = json.NewEncoder(&buf).Encode(body)
		}
		r := httptest.NewRequest(method, path, &buf)
		r.Header.Set("Authorization", "Bearer test-token-value-123456")
		if body != nil {
			r.Header.Set("Content-Type", "application/json")
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	for _, path := range []string{
		"/v1/tags", "/v1/tag-rules", "/v1/move-rules", "/v1/networks",
		"/v1/inventory/products", "/v1/inventory/patches", "/v1/inventory/observed-apps",
		"/v1/inventory/competitor-inis", "/v1/inventory/hardware/rules", "/v1/inventory/hardware/columns",
	} {
		if w := req(http.MethodGet, path, nil); w.Code != http.StatusOK {
			t.Errorf("GET %s = %d: %s", path, w.Code, w.Body.String())
		}
	}

	// Default read-only policy MUST block mutations with 403 before MAC/KSC dispatch.
	if w := req(http.MethodPost, "/v1/tags", map[string]any{"tag": "prod"}); w.Code != http.StatusForbidden {
		t.Errorf("POST /v1/tags under read-only = %d, want 403", w.Code)
	}
	if w := req(http.MethodDelete, "/v1/move-rules/mvr_1_invalid", nil); w.Code != http.StatusForbidden {
		t.Errorf("DELETE /v1/move-rules/invalid under read-only = %d, want 403", w.Code)
	}

	// Invalid MAC tags on reads return 404.
	for _, path := range []string{"/v1/move-rules/mvr_1_invalid", "/v1/scan-ranges/rng_1_invalid", "/v1/networks/net_1_invalid", "/v1/ad/ous/ou_1_invalid"} {
		if w := req(http.MethodGet, path, nil); w.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, w.Code)
		}
	}
}
