package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestPreviewsETagAndOracleSafety(t *testing.T) {
	var runCalls, setUACalls, delPolicyCalls, delRoleCalls, delRestrCalls atomic.Int32
	peer := ktest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
		switch call.Method {
		case "/api/v1.0/Session.StartSession":
			ktest.WriteSession(t, w, "s1")
		case "/api/v1.0/Session.EndSession":
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/Tasks.GetTask":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"TASK_UNIQUE_ID":"task-1","DisplayName":"Scan","PRTS_TASK_TYPE_ID":"scan"}}}`))
		case "/api/v1.0/Tasks.RunTask":
			runCalls.Add(1)
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/Policy.GetPolicyData":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"KLPOL_ID":42,"KLPOL_DN":"Main Policy","KLPOL_ACTIVE":true}}}`))
		case "/api/v1.0/Policy.DeletePolicy":
			delPolicyCalls.Add(1)
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/UaControl.GetAssignUasAutomatically":
			_, _ = w.Write([]byte(`{"PxgRetVal":true}`))
		case "/api/v1.0/UaControl.SetAssignUasAutomatically":
			setUACalls.Add(1)
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/TrafficManager.GetRestrictions":
			_, _ = w.Write([]byte(`{"pRestrictions":[{"type":"params","value":{"id":1}}]}`))
		case "/api/v1.0/TrafficManager.DeleteRestriction":
			delRestrCalls.Add(1)
			_, _ = w.Write([]byte(`{}`))
		case "/api/v1.0/HstAccessControl.GetRole":
			_, _ = w.Write([]byte(`{"PxgRetVal":{"type":"params","value":{"id":7,"name":"Auditor"}}}`))
		case "/api/v1.0/HstAccessControl.DeleteRole":
			delRoleCalls.Add(1)
			_, _ = w.Write([]byte(`{}`))
		default:
			t.Errorf("unexpected KSC call %s", call.Method)
			w.WriteHeader(http.StatusNotFound)
		}
	})

	key, err := adapter.NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration: "gen-safety",
		AllowedImpacts: []adapter.Impact{
			adapter.ImpactRead, adapter.ImpactUpdate, adapter.ImpactExecute, adapter.ImpactDestructive,
		},
		RequireIfMatchFor: []adapter.Impact{adapter.ImpactDestructive},
	})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint: peer.Endpoint(), TargetGeneration: "gen-safety", ReferenceKey: key,
		RootCAs: peer.CertPool(), Authorize: policy.Authorize,
		Credentials: func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()

	authVal := "tok-safety-123456"
	h, err := NewHandler(HandlerConfig{
		Client: client, BearerToken: authVal, MaxInFlight: 2, MaxQueue: 2, Policy: policy,
	})
	if err != nil {
		t.Fatal(err)
	}
	do := func(method, path, body string, hdrs map[string]string) *httptest.ResponseRecorder {
		var r *http.Request
		if body != "" {
			r = httptest.NewRequest(method, path, bytes.NewBufferString(body))
			r.Header.Set("Content-Type", "application/json")
		} else {
			r = httptest.NewRequest(method, path, nil)
		}
		r.Header.Set("Authorization", "Bearer tok-safety-123456")
		for k, v := range hdrs {
			r.Header.Set(k, v)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}

	taskRefObj, err := client.EncodeResourceRef(adapter.RefKindTask, "task-1")
	if err != nil {
		t.Fatal(err)
	}
	polRefObj, err := client.EncodeIntResourceRef(adapter.RefKindPolicy, 42)
	if err != nil {
		t.Fatal(err)
	}
	roleRefObj, err := client.EncodeIntResourceRef(adapter.RefKindRole, 7)
	if err != nil {
		t.Fatal(err)
	}
	taskRef := taskRefObj.String()
	polRef := polRefObj.String()
	roleRef := roleRefObj.String()

	// 1. GET emits strong quoted ETag header and matching json field.
	getTask := do(http.MethodGet, "/v1/tasks/"+taskRef, "", nil)
	if getTask.Code != http.StatusOK {
		t.Fatalf("GET task = %d: %s", getTask.Code, getTask.Body.String())
	}
	taskETag := getTask.Header().Get("ETag")
	if !strings.HasPrefix(taskETag, `"fp1:`) {
		t.Fatalf("expected strong fp1 ETag header on task, got %q", taskETag)
	}
	var taskObj map[string]any
	if err := json.Unmarshal(getTask.Body.Bytes(), &taskObj); err != nil {
		t.Fatal(err)
	}
	if taskObj["etag"] != taskETag {
		t.Fatalf("task body etag %v != header %q", taskObj["etag"], taskETag)
	}

	// 2. Real task preview returns current, proposed, etag, would_be_allowed.
	pvTask := do(http.MethodPost, "/v1/tasks/"+taskRef+"/run/preview", "", nil)
	if pvTask.Code != http.StatusOK {
		t.Fatalf("preview runTask = %d: %s", pvTask.Code, pvTask.Body.String())
	}
	var pv map[string]any
	if err := json.Unmarshal(pvTask.Body.Bytes(), &pv); err != nil {
		t.Fatal(err)
	}
	if pv["etag"] != taskETag || pv["current"] == nil || pv["would_be_allowed"] != true {
		t.Fatalf("unexpected task preview: %+v", pv)
	}
	if runCalls.Load() != 0 {
		t.Fatal("preview must not call Tasks.RunTask")
	}

	// 3. Invalid MAC on preview returns 404.
	if w := do(http.MethodPost, "/v1/tasks/tsk_1_bad/run/preview", "", nil); w.Code != http.StatusNotFound {
		t.Fatalf("forged task preview = %d, want 404", w.Code)
	}

	// 4. Stale If-Match on task run returns 412 with zero mutations.
	stale := `"fp1:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"`
	if w := do(http.MethodPost, "/v1/tasks/"+taskRef+"/run", "", map[string]string{"If-Match": stale}); w.Code != http.StatusPreconditionFailed {
		t.Fatalf("stale If-Match runTask = %d, want 412 (%s)", w.Code, w.Body.String())
	}
	if runCalls.Load() != 0 {
		t.Fatal("runTask must not execute on 412")
	}

	// 5. Matching If-Match runs task -> 202 Accepted.
	if w := do(http.MethodPost, "/v1/tasks/"+taskRef+"/run", "", map[string]string{"If-Match": taskETag}); w.Code != http.StatusAccepted {
		t.Fatalf("valid If-Match runTask = %d, want 202 (%s)", w.Code, w.Body.String())
	}
	if runCalls.Load() != 1 {
		t.Fatalf("expected 1 runTask call, got %d", runCalls.Load())
	}

	// 6. Destructive policy delete: 428 without If-Match, 404 on forged MAC even with stale If-Match, 200 with valid ETag.
	getPol := do(http.MethodGet, "/v1/policies/"+polRef, "", nil)
	polETag := getPol.Header().Get("ETag")
	if w := do(http.MethodDelete, "/v1/policies/"+polRef, "", nil); w.Code != http.StatusPreconditionRequired {
		t.Fatalf("delete policy without If-Match = %d, want 428", w.Code)
	}
	if w := do(http.MethodDelete, "/v1/policies/pol_1_bad", "", map[string]string{"If-Match": stale}); w.Code != http.StatusNotFound {
		t.Fatalf("delete forged policy with stale If-Match = %d, want 404", w.Code)
	}
	if w := do(http.MethodDelete, "/v1/policies/"+polRef, "", map[string]string{"If-Match": polETag}); w.Code != http.StatusOK || delPolicyCalls.Load() != 1 {
		t.Fatalf("delete policy valid ETag = %d calls=%d body=%s", w.Code, delPolicyCalls.Load(), w.Body.String())
	}

	// 7. PATCH /v1/update-agents/auto-assign GET ETag -> preview -> stale 412 -> valid 200.
	getUA := do(http.MethodGet, "/v1/update-agents/auto-assign", "", nil)
	uaETag := getUA.Header().Get("ETag")
	if !strings.HasPrefix(uaETag, `"fp1:`) {
		t.Fatalf("expected fp1 ETag on auto-assign, got %q", uaETag)
	}
	pvUA := do(http.MethodPatch, "/v1/update-agents/auto-assign/preview", `{"enabled":false}`, nil)
	if pvUA.Code != http.StatusOK || !strings.Contains(pvUA.Body.String(), `"server_wide_setting"`) {
		t.Fatalf("preview auto-assign = %d: %s", pvUA.Code, pvUA.Body.String())
	}
	if w := do(http.MethodPatch, "/v1/update-agents/auto-assign", `{"enabled":false}`, map[string]string{"If-Match": stale}); w.Code != http.StatusPreconditionFailed {
		t.Fatalf("stale auto-assign = %d, want 412", w.Code)
	}
	if w := do(http.MethodPatch, "/v1/update-agents/auto-assign", `{"enabled":false}`, map[string]string{"If-Match": uaETag}); w.Code != http.StatusOK || setUACalls.Load() != 1 {
		t.Fatalf("valid auto-assign = %d calls=%d body=%s", w.Code, setUACalls.Load(), w.Body.String())
	}

	// 8. {id} routing works on traffic restriction preview & delete (PreconditionNone because native API has no single-item GET).
	pvRestr := do(http.MethodDelete, "/v1/traffic/restrictions/1/preview", "", nil)
	if pvRestr.Code != http.StatusOK || !strings.Contains(pvRestr.Body.String(), `"restriction_count":1`) {
		t.Fatalf("preview traffic restriction = %d: %s", pvRestr.Code, pvRestr.Body.String())
	}
	if w := do(http.MethodDelete, "/v1/traffic/restrictions/1", "", nil); w.Code != http.StatusOK || delRestrCalls.Load() != 1 {
		t.Fatalf("delete traffic restriction = %d calls=%d body=%s", w.Code, delRestrCalls.Load(), w.Body.String())
	}

	// 9. Role GET ETag -> preview -> delete.
	getRole := do(http.MethodGet, "/v1/access/roles/"+roleRef, "", nil)
	roleETag := getRole.Header().Get("ETag")
	pvRole := do(http.MethodDelete, "/v1/access/roles/"+roleRef+"/preview", "", nil)
	if pvRole.Code != http.StatusOK {
		t.Fatalf("preview role = %d: %s", pvRole.Code, pvRole.Body.String())
	}
	var pvRoleObj map[string]any
	if err := json.Unmarshal(pvRole.Body.Bytes(), &pvRoleObj); err != nil {
		t.Fatal(err)
	}
	if pvRoleObj["etag"] != roleETag {
		t.Fatalf("preview role etag %v != header %q", pvRoleObj["etag"], roleETag)
	}
	if w := do(http.MethodDelete, "/v1/access/roles/"+roleRef, "", map[string]string{"If-Match": roleETag}); w.Code != http.StatusOK || delRoleCalls.Load() != 1 {
		t.Fatalf("delete role = %d calls=%d body=%s", w.Code, delRoleCalls.Load(), w.Body.String())
	}
}

func TestReadOnlyPolicyPrecedesBodyDecodeOnPoliciesAndPackages(t *testing.T) {
	peer := ktest.NewPeer(t)
	key, err := adapter.NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{TargetGeneration: "gen-ro"})
	if err != nil {
		t.Fatal(err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint: peer.Endpoint(), TargetGeneration: "gen-ro", ReferenceKey: key,
		RootCAs: peer.CertPool(), Authorize: policy.Authorize,
		Credentials: func(context.Context) (adapter.Credentials, error) { return adapter.PasswordCredentials("u", "p"), nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = client.Close(context.Background()) }()
	authVal := "tok-ro-123456"
	h, err := NewHandler(HandlerConfig{Client: client, BearerToken: authVal, MaxInFlight: 1, MaxQueue: 1, Policy: policy})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ method, path string }{
		{http.MethodPost, "/v1/policies/pol_1_bad/activate"},
		{http.MethodDelete, "/v1/policies/pol_1_bad/profiles"},
		{http.MethodPatch, "/v1/update-agents/auto-assign"},
	} {
		r := httptest.NewRequest(tc.method, tc.path, bytes.NewBufferString("not-json"))
		r.Header.Set("Authorization", "Bearer tok-ro-123456")
		r.Header.Set("Content-Type", "text/plain")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusForbidden {
			t.Errorf("%s %s with text/plain under read-only = %d, want 403", tc.method, tc.path, w.Code)
		}
	}
}
