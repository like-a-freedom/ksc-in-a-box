package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestTasksPoliciesReportsHTTPRoutesReadOnlyPolicyAndMAC(t *testing.T) {
	peer := ktest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
		switch call.Method {
		case "/api/v1.0/Session.StartSession":
			ktest.WriteSession(t, w, "s1")
		case "/api/v1.0/Session.EndSession":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/Policy.GetOutbreakPolicies":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"KLPOL_POL_OUTBREAK":[]}}}`))
		case "/api/v1.0/EventNotificationProperties.GetDefaultSettings":
			_, _ = w.Write([]byte(`{"PxgRetVal":{}}`))
		case "/api/v1.0/EventNotificationProperties.GetNotificationLimits":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"KLEVP_MAX_EVENTS_TO_SEND_PER_PERIOD":100,"KLEVP_TEST_PERIOD_TO_SEND_EVENTS":60}}}`))
		case "/api/v1.0/SiemExport.GetSiemSettings":
			_, _ = w.Write([]byte(`{"PxgRetVal":{}}`))
		case "/api/v1.0/SmsSenders.HasAllowedSenders":
			_, _ = w.Write([]byte(`{"PxgRetVal":false}`))
		case "/api/v1.0/SpamEvents.GetSpamList":
			_, _ = w.Write([]byte(`{"PxgRetVal":[]}`))
		case "/api/v1.0/ReportManager.EnumReportTypes":
			_, _ = w.Write([]byte(`{"PxgRetVal":[]}`))
		case "/api/v1.0/ReportManager.GetAvailableDashboards":
			_, _ = w.Write([]byte(`{"PxgRetVal":[]}`))
		case "/api/v1.0/ReportManager.EnumReports":
			_, _ = w.Write([]byte(`{"PxgRetVal":[]}`))
		default:
			t.Errorf("unexpected KSC call %s", call.Method)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	key, err := adapter.NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{TargetGeneration: "gen-w24"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint: peer.Endpoint(), TargetGeneration: "gen-w24", ReferenceKey: key,
		RootCAs: peer.CertPool(), Authorize: policy.Authorize,
		Credentials: func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	h, err := NewHandler(HandlerConfig{Client: client, BearerToken: "tok-w24-123456", MaxInFlight: 2, MaxQueue: 2, Policy: policy})
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, nil)
		r.Header.Set("Authorization", "Bearer tok-w24-123456")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	for _, path := range []string{
		"/v1/policies/outbreak", "/v1/events/notifications/settings", "/v1/events/notifications/limits",
		"/v1/events/siem/settings", "/v1/events/sms/allowed", "/v1/events/spam",
		"/v1/reports/types", "/v1/reports/dashboards", "/v1/reports",
	} {
		if w := do(http.MethodGet, path); w.Code != http.StatusOK {
			t.Errorf("GET %s = %d: %s", path, w.Code, w.Body.String())
		}
	}
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/v1/tasks/tsk_1_bad/run"},
		{http.MethodDelete, "/v1/tasks/tsk_1_bad"},
		{http.MethodDelete, "/v1/policies/pol_1_bad"},
		{http.MethodDelete, "/v1/incidents/inc_1_bad"},
		{http.MethodDelete, "/v1/queries/qry_1_bad"},
		{http.MethodDelete, "/v1/reports/rpt_1_bad"},
	} {
		if w := do(tc.method, tc.path); w.Code != http.StatusForbidden {
			t.Errorf("%s %s under read-only = %d, want 403", tc.method, tc.path, w.Code)
		}
	}
	for _, path := range []string{"/v1/tasks/tsk_1_bad", "/v1/policies/pol_1_bad", "/v1/queries/qry_1_bad", "/v1/reports/rpt_1_bad"} {
		if w := do(http.MethodGet, path); w.Code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, w.Code)
		}
	}
}
