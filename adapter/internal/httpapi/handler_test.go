package httpapi

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

const (
	bearerCanary   = "bearer-canary-74a1"
	passwordCanary = "password-canary-5f2d"
	upstreamCanary = "upstream-canary-8c11"
	refCanary      = "grp_1_reference-canary"
)

func TestHandlerConfigProtectsToken(t *testing.T) {
	cfg := HandlerConfig{BearerToken: bearerCanary}
	encoded, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fmt.Sprintf("%v %+v %#v %s", cfg, cfg, cfg, encoded), bearerCanary) {
		t.Error("configuration diagnostics exposed the operator token")
	}
}

func TestHandlerAuthRoutingQueriesAndProbes(t *testing.T) {
	client, peer := newHTTPTestClient(t, nil)
	defer closeHTTPTestClient(t, client)
	handler := newHTTPTestHandler(t, client, nil, 2, 2)

	for _, target := range []struct{ method, path string }{
		{http.MethodGet, "/v1/groups/roots"},
		{http.MethodGet, "/v1/unknown"},
		{http.MethodPost, "/v1/groups/roots"},
	} {
		response := perform(handler, target.method, target.path, "")
		assertProblem(t, response, http.StatusUnauthorized)
		if got := response.Header().Get("WWW-Authenticate"); got != `Bearer realm="ksc-api-adapter"` {
			t.Errorf("WWW-Authenticate = %q", got)
		}
		if response.Header().Get("X-Request-ID") == "" || response.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("missing request/no-store headers: %v", response.Header())
		}
	}
	if got := len(peer.Calls()); got != 0 {
		t.Fatalf("unauthenticated KSC calls = %d, want 0", got)
	}

	assertProblem(t, perform(handler, http.MethodGet, "/v1/unknown", bearerCanary), http.StatusNotFound)
	methodResponse := perform(handler, http.MethodPost, "/v1/groups/roots", bearerCanary)
	assertProblem(t, methodResponse, http.StatusMethodNotAllowed)
	if methodResponse.Header().Get("Allow") != http.MethodGet {
		t.Errorf("Allow = %q, want GET", methodResponse.Header().Get("Allow"))
	}
	for _, target := range []string{"/v1/groups/roots?foo=bar", "/v1/groups/roots?%zz"} {
		assertProblem(t, perform(handler, http.MethodGet, target, bearerCanary), http.StatusUnprocessableEntity)
	}
	if got := len(peer.Calls()); got != 0 {
		t.Fatalf("invalid routes/queries produced %d KSC calls, want 0", got)
	}

	live := perform(handler, http.MethodGet, "/livez", "")
	if live.Code != http.StatusOK || live.Body.Len() != 0 || live.Header().Get("Cache-Control") != "no-store" {
		t.Errorf("/livez = status %d body %q headers %v", live.Code, live.Body.String(), live.Header())
	}
	ready := perform(handler, http.MethodGet, "/readyz", "")
	if ready.Code != http.StatusOK || ready.Body.Len() != 0 {
		t.Errorf("/readyz before drain = status %d body %q", ready.Code, ready.Body.String())
	}
	handler.SetReady(false)
	ready = perform(handler, http.MethodGet, "/readyz", "")
	if ready.Code != http.StatusServiceUnavailable || ready.Body.Len() != 0 {
		t.Errorf("/readyz during drain = status %d body %q", ready.Code, ready.Body.String())
	}
	draining := perform(handler, http.MethodGet, "/v1/groups/roots", bearerCanary)
	assertProblem(t, draining, http.StatusServiceUnavailable)
	if draining.Header().Get("Retry-After") == "" {
		t.Errorf("draining /v1 response missing Retry-After")
	}
	canceledReq := httptest.NewRequest(http.MethodGet, "/v1/groups/roots", nil)
	canceledReq.Header.Set("Authorization", "Bearer "+bearerCanary)
	reqCtx, cancelReq := context.WithCancel(context.Background())
	cancelReq()
	canceledReq = canceledReq.WithContext(reqCtx)
	handler.SetReady(true)
	canceledResp := httptest.NewRecorder()
	handler.ServeHTTP(canceledResp, canceledReq)
	assertProblem(t, canceledResp, http.StatusServiceUnavailable)
	if got := canceledResp.Header().Get("Retry-After"); got != "" {
		t.Errorf("canceled request Retry-After = %q, want empty", got)
	}
	if !strings.Contains(canceledResp.Body.String(), `"request_canceled"`) {
		t.Errorf("canceled request body = %s, want request_canceled", canceledResp.Body.String())
	}
	if got := len(peer.Calls()); got != 0 {
		t.Errorf("probes/draining/canceled produced %d KSC calls, want 0", got)
	}
}

func TestHandlerRootsMatchDirectClientAndRedactsLogs(t *testing.T) {
	var fail atomic.Bool
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	client, _ := newHTTPTestClient(t, func(w http.ResponseWriter, r *http.Request, _ kscapitest.Call) bool {
		if fail.Load() && r.URL.Path == "/api/v1.0/HostGroup.GroupIdGroups" {
			w.WriteHeader(http.StatusBadGateway)
			writeHTTPResponse(t, w, `{"PxgError":{"module":"TEST","code":7,"subcode":9,"message":"`+upstreamCanary+`"}}`)
			return true
		}
		return false
	})
	defer closeHTTPTestClient(t, client)
	handler := newHTTPTestHandler(t, client, logger, 2, 2)
	page, err := client.Groups().Roots(context.Background())
	if err != nil {
		t.Fatalf("direct Roots: %v", err)
	}
	response := perform(handler, http.MethodGet, "/v1/groups/roots", bearerCanary)
	if response.Code != http.StatusOK {
		t.Fatalf("Roots response status=%d body=%s", response.Code, response.Body.String())
	}
	var got struct {
		Items []struct {
			Ref         string `json:"ref"`
			Origin      string `json:"origin"`
			Role        string `json:"role"`
			DisplayName string `json:"display_name"`
		} `json:"items"`
		Returned int    `json:"returned"`
		Coverage string `json:"coverage"`
		HasMore  bool   `json:"has_more"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode roots response: %v", err)
	}
	if got.Returned != len(page.Items) || got.Returned != len(got.Items) || got.Coverage != "complete" || got.HasMore || len(got.Items) != 2 {
		t.Fatalf("roots view = %+v, direct page = %+v", got, page)
	}
	for i, item := range page.Items {
		if got.Items[i].Ref != item.Ref.String() || got.Items[i].Origin != string(item.Origin) || got.Items[i].Role != string(item.Role) || got.Items[i].DisplayName != item.DisplayName {
			t.Errorf("root item %d = %+v, want %+v", i, got.Items[i], item)
		}
	}
	if !strings.Contains(logs.String(), "/v1/groups/roots") || strings.Contains(logs.String(), bearerCanary) || strings.Contains(logs.String(), passwordCanary) || strings.Contains(logs.String(), got.Items[0].Ref) {
		t.Errorf("completion logs contain missing operation or sensitive value: %s", logs.String())
	}

	fail.Store(true)
	assertProblem(t, perform(handler, http.MethodGet, "/v1/groups/roots", bearerCanary), http.StatusBadGateway)
	if strings.Contains(logs.String(), upstreamCanary) || strings.Contains(logs.String(), passwordCanary) || strings.Contains(logs.String(), bearerCanary) {
		t.Errorf("logs contain sensitive canary: %s", logs.String())
	}
	assertProblem(t, perform(handler, http.MethodGet, "/v1/devices/"+refCanary, bearerCanary), http.StatusUnprocessableEntity)
	if strings.Contains(logs.String(), refCanary) {
		t.Errorf("logs contain reference canary: %s", logs.String())
	}
}

func TestHandlerRejectsInvalidConstructionAndBearerHeaders(t *testing.T) {
	client, peer := newHTTPTestClient(t, nil)
	defer closeHTTPTestClient(t, client)
	for _, token := range []string{"", " ", "two words", "t\u00a0ok", "has,comma", "=", "a=b", "tab\t"} {
		if _, err := NewHandler(HandlerConfig{Client: client, BearerToken: token, MaxInFlight: 1}); err == nil {
			t.Errorf("accepted unusable operator credential %q", token)
		}
	}
	handler := newHTTPTestHandler(t, client, nil, 1, 1)
	for _, header := range []string{
		"Basic " + bearerCanary,
		"Bearer\t" + bearerCanary,
		"Bearer\u00a0" + bearerCanary,
		"Bearer",
		"Bearer ",
		"Bearer " + bearerCanary + " extra",
	} {
		request := httptest.NewRequest(http.MethodGet, "/v1/groups/roots", nil)
		request.Header.Set("Authorization", header)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		assertProblem(t, response, http.StatusUnauthorized)
	}
	request := httptest.NewRequest(http.MethodGet, "/v1/groups/roots", nil)
	request.Header.Add("Authorization", "Bearer "+bearerCanary)
	request.Header.Add("Authorization", "Bearer "+bearerCanary)
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	assertProblem(t, response, http.StatusUnauthorized)
	if got := len(peer.Calls()); got != 0 {
		t.Fatalf("invalid bearer attempts produced %d KSC calls", got)
	}
}

func TestHandlerQueueSaturationReturnsRetryableProblem(t *testing.T) {
	entered := make(chan struct{})
	release := make(chan struct{})
	var blocked atomic.Bool
	client, _ := newHTTPTestClient(t, func(w http.ResponseWriter, r *http.Request, _ kscapitest.Call) bool {
		if r.URL.Path == "/api/v1.0/HostGroup.GroupIdGroups" && blocked.Load() {
			select {
			case <-entered:
			default:
				close(entered)
			}
			select {
			case <-release:
				writeHTTPResponse(t, w, `{"PxgRetVal":0}`)
			case <-r.Context().Done():
			}
			return true
		}
		return false
	})
	defer closeHTTPTestClient(t, client)
	handler := newHTTPTestHandler(t, client, nil, 1, 0)
	if response := perform(handler, http.MethodGet, "/v1/groups/roots", bearerCanary); response.Code != http.StatusOK {
		t.Fatalf("prime roots response = %d %s", response.Code, response.Body.String())
	}
	blocked.Store(true)
	first := httptest.NewRecorder()
	firstDone := make(chan struct{})
	go func() {
		defer close(firstDone)
		request := httptest.NewRequest(http.MethodGet, "/v1/groups/roots", nil)
		request.Header.Set("Authorization", "Bearer "+bearerCanary)
		handler.ServeHTTP(first, request)
	}()
	select {
	case <-entered:
	case <-time.After(2 * time.Second):
		t.Fatal("first request did not reach blocked KSC call")
	}
	response := perform(handler, http.MethodGet, "/v1/groups/roots", bearerCanary)
	assertProblem(t, response, http.StatusServiceUnavailable)
	if response.Header().Get("Retry-After") == "" {
		t.Fatal("saturated response has no Retry-After")
	}
	close(release)
	select {
	case <-firstDone:
	case <-time.After(2 * time.Second):
		t.Fatal("first request did not complete after release")
	}
}

type testOverride func(http.ResponseWriter, *http.Request, kscapitest.Call) bool

func newHTTPTestClient(t *testing.T, override testOverride) (*adapter.Client, *kscapitest.Peer) {
	t.Helper()
	return newHTTPTestClientWithLimits(t, override, adapter.Limits{Timeout: 5 * time.Second, CleanupTimeout: time.Second})
}

func newHTTPTestClientWithLimits(t *testing.T, override testOverride, limits adapter.Limits) (*adapter.Client, *kscapitest.Peer) {
	t.Helper()
	peer := kscapitest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, r *http.Request, call kscapitest.Call) {
		if override != nil && override(w, r, call) {
			return
		}
		switch r.URL.Path {
		case "/api/v1.0/Session.StartSession":
			kscapitest.WriteSession(t, w, "http-test-session")
		case "/api/v1.0/Session.EndSession":
			writeHTTPResponse(t, w, `{}`)
		case "/api/v1.0/HostGroup.GroupIdGroups":
			writeHTTPResponse(t, w, `{"PxgRetVal":0}`)
		case "/api/v1.0/HostGroup.GroupIdUnassigned":
			writeHTTPResponse(t, w, `{"PxgRetVal":1}`)
		case "/api/v1.0/HostGroup.GetGroupInfoEx":
			name := "Managed"
			if bytes.Contains(call.Body, []byte(`"nGroupId":1`)) {
				name = "Unassigned"
			}
			kscapitest.WriteGroupInfo(t, w, call, name)
		default:
			http.NotFound(w, r)
		}
	})
	key, err := adapter.NewReferenceKey(bytes.Repeat([]byte{0x42}, 32))
	if err != nil {
		t.Fatalf("NewReferenceKey: %v", err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint:         peer.Endpoint(),
		TargetGeneration: "http-test-generation",
		ReferenceKey:     key,
		RootCAs:          peer.CertPool(),
		Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials("http-test-user", passwordCanary), nil
		},
		Limits: limits,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return client, peer
}

func newHTTPTestHandler(t *testing.T, client *adapter.Client, logger *slog.Logger, maxInFlight, maxQueue int) *Handler {
	t.Helper()
	handler, err := NewHandler(HandlerConfig{Client: client, BearerToken: bearerCanary, MaxInFlight: maxInFlight, MaxQueue: maxQueue, Logger: logger})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	return handler
}

func closeHTTPTestClient(t *testing.T, client *adapter.Client) {
	t.Helper()
	if err := client.Close(context.Background()); err != nil {
		t.Errorf("Client.Close: %v", err)
	}
}

func perform(handler http.Handler, method, target, token string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, target, nil)
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func assertProblem(t *testing.T, response *httptest.ResponseRecorder, status int) {
	t.Helper()
	if response.Code != status || !strings.HasPrefix(response.Header().Get("Content-Type"), "application/problem+json") || response.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("problem response status=%d content-type=%q cache-control=%q body=%s", response.Code, response.Header().Get("Content-Type"), response.Header().Get("Cache-Control"), response.Body.String())
	}
	var body struct {
		Status    int    `json:"status"`
		Code      string `json:"code"`
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode problem: %v", err)
	}
	if body.Status != status || body.Code == "" || body.RequestID == "" || response.Header().Get("X-Request-ID") != body.RequestID {
		t.Fatalf("problem body/header mismatch: %+v headers=%v", body, response.Header())
	}
}

func writeHTTPResponse(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	if _, err := io.WriteString(w, body); err != nil {
		t.Errorf("write HTTP test response: %v", err)
	}
}

type slowProblemWriter struct {
	*httptest.ResponseRecorder
	onHeader func()
}

func (w slowProblemWriter) WriteHeader(status int) {
	w.onHeader()
	time.Sleep(time.Second) // Virtual time spent writing to a slow caller.
	w.ResponseRecorder.WriteHeader(status)
}

func TestHTTPQueueDeadlineAndDrain(t *testing.T) {
	for _, tc := range []struct {
		name       string
		queue      int
		drain      bool
		wantWaitMS int
		wantStatus int
		wantCode   string
	}{
		{name: "saturated", wantStatus: http.StatusServiceUnavailable, wantCode: "service_saturated"},
		{name: "deadline", queue: 1, wantWaitMS: 50, wantStatus: http.StatusGatewayTimeout, wantCode: "upstream_timeout"},
		{name: "drain", queue: 1, drain: true, wantWaitMS: 10, wantStatus: http.StatusServiceUnavailable, wantCode: "service_draining"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, peer := newHTTPTestClientWithLimits(t, nil, adapter.Limits{Timeout: 50 * time.Millisecond})
			defer closeHTTPTestClient(t, client)
			synctest.Test(t, func(t *testing.T) {
				var logs bytes.Buffer
				logger := slog.New(slog.NewJSONHandler(&logs, nil))
				h := newHTTPTestHandler(t, client, logger, 1, tc.queue)
				h.inFlight <- struct{}{}
				request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/groups/roots", nil)
				request.Header.Set("Authorization", "Bearer "+bearerCanary)
				writer := slowProblemWriter{ResponseRecorder: httptest.NewRecorder(), onHeader: func() {
					if len(h.queue) != 0 {
						t.Error("rejected request still owns a queue slot while writing the error")
					}
				}}
				var wg sync.WaitGroup
				wg.Go(func() { h.ServeHTTP(writer, request) })
				synctest.Wait()
				if len(h.queue) != tc.queue {
					t.Error("unexpected number of waiting requests")
				}
				if tc.drain {
					time.Sleep(10 * time.Millisecond)
					h.SetReady(false)
				}
				wg.Wait()
				assertProblem(t, writer.ResponseRecorder, tc.wantStatus)
				var completed struct {
					WaitMS int    `json:"queue_ms"`
					Code   string `json:"error_code"`
				}
				if err := json.Unmarshal(logs.Bytes(), &completed); err != nil {
					t.Fatal(err)
				}
				if completed.WaitMS != tc.wantWaitMS || completed.Code != tc.wantCode {
					t.Errorf("completion = %+v, want %d ms and %s", completed, tc.wantWaitMS, tc.wantCode)
				}
				if len(peer.Calls()) != 0 || len(h.queue) != 0 || len(h.inFlight) != 1 {
					t.Error("rejection dispatched or changed permit ownership")
				}
			})
		})
	}
}

func TestHTTPMapsNativeFailuresByPhase(t *testing.T) {
	for _, tc := range []struct {
		name, method, reply string
		upstream, status    int
		limits              adapter.Limits
	}{
		{name: "RPC budget", status: 429, limits: adapter.Limits{MaxRPCs: 2}},
		{name: "unavailable", method: "HostGroup.GroupIdGroups", upstream: 503, status: 503},
		{name: "server rate limit", method: "HostGroup.GroupIdGroups", upstream: 429, status: 503},
		{name: "method unavailable", method: "HostGroup.GroupIdGroups", upstream: 404, status: 502},
		{name: "native overload", method: "HostGroup.GroupIdGroups", upstream: 200, reply: `{"PxgError":{"module":"KLSTD","code":1195}}`, status: 503},
		{name: "failed login", method: "Session.StartSession", upstream: 401, status: 502},
		{name: "login after revocation", method: "Session.StartSession", upstream: 403, reply: `{"PxgError":{"module":"KLSTD","code":1184}}`, status: 502},
		{name: "group missing", method: "HostGroup.GetGroupInfoEx", upstream: 200, reply: `{"PxgError":{"module":"KLSTD","code":1186}}`, status: 404},
		{name: "group denied", method: "HostGroup.GetGroupInfoEx", upstream: 200, reply: `{"PxgError":{"module":"KLSTD","code":1184}}`, status: 404},
		{name: "duplicate roles", method: "HostGroup.GroupIdUnassigned", upstream: 200, reply: `{"PxgRetVal":0}`, status: 502},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, _ := newHTTPTestClientWithLimits(t, func(w http.ResponseWriter, r *http.Request, _ kscapitest.Call) bool {
				if r.URL.Path != "/api/v1.0/"+tc.method {
					return false
				}
				w.WriteHeader(tc.upstream)
				writeHTTPResponse(t, w, tc.reply)
				return true
			}, tc.limits)
			defer closeHTTPTestClient(t, client)
			response := perform(newHTTPTestHandler(t, client, nil, 1, 0), "GET", "/v1/groups/roots", bearerCanary)
			assertProblem(t, response, tc.status)
			if (tc.status == 429 || tc.status == 503) && response.Header().Get("Retry-After") == "" {
				t.Error("missing Retry-After")
			}
		})
	}
}

func TestHTTPHonorsOuterOperationClassification(t *testing.T) {
	for _, tc := range []struct {
		code adapter.ErrorCode
		want int
	}{
		{code: adapter.ErrForbidden, want: 403}, {code: adapter.ErrNotFound, want: 404}, {code: adapter.ErrInternalError, want: 500},
	} {
		t.Run(string(tc.code), func(t *testing.T) {
			got, _, _ := operationProblem(&adapter.Error{Code: tc.code, Err: context.DeadlineExceeded})
			if got != tc.want {
				t.Errorf("status=%d, want %d", got, tc.want)
			}
		})
	}
}

func TestPartialSearchCorrelatesEveryRPCAndCleanup(t *testing.T) {
	fixture := httpSearchFixture{count: 3, failAtStart: 1, releaseFails: true, rows: []httpSearchRow{httpSearchDevice("private-device", "private-agent", 1)}}
	client, peer, group := newSearchHTTPTestClient(t, fixture, allowHTTPIntent)
	defer closeHTTPTestClient(t, client)
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	h := newHTTPTestHandler(t, client, logger, 1, 1)
	before := len(peer.Calls())
	r := httptest.NewRequest(http.MethodPost, "/v1/devices/search", strings.NewReader(`{"group":"`+group.String()+`","limit":1}`))
	r.Header.Set("Authorization", "Bearer "+bearerCanary)
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-Request-ID", "external-request-id")
	r.Header.Set("Traceparent", "external-trace")
	response := httptest.NewRecorder()
	h.ServeHTTP(response, r)
	if response.Code != http.StatusOK {
		t.Fatalf("HTTP status %d", response.Code)
	}
	for _, secret := range []string{"private-device", "private-agent", "http-search-session", "http-search-accessor", "private upstream release detail", group.String(), "external-request-id", "external-trace", bearerCanary} {
		if strings.Contains(logs.String(), secret) {
			t.Error("telemetry disclosed sensitive input")
		}
	}
	calls := peer.Calls()[before:]
	id := response.Header().Get("X-Request-ID")
	var completion map[string]any
	spans := map[string]map[string]any{}
	for line := range strings.Lines(logs.String()) {
		var entry map[string]any
		if err := json.Unmarshal([]byte(line), &entry); err != nil {
			t.Fatalf("log JSON: %v", err)
		}
		if entry["request_id"] != id {
			t.Fatal("request ID mismatch")
		}
		switch entry["msg"] {
		case "http_request_completed":
			if completion != nil {
				t.Fatal("multiple completion records")
			}
			completion = entry
		case "ksc_rpc":
			nativeID, ok := entry["ksc_request_id"].(string)
			if !ok || spans[nativeID] != nil {
				t.Fatal("missing or reused native request ID")
			}
			spans[nativeID] = entry
		}
	}
	traceID, ok := completion["trace_id"].(string)
	if !ok || len(traceID) != 32 || completion["rpc_count"] != float64(len(calls)) || completion["coverage"] != "partial" ||
		completion["outcome"] != "partial" || completion["cleanup"] != "unconfirmed" || completion["returned"] != float64(1) ||
		completion["queue_ms"] == nil || completion["operation"] != "searchDevices" || completion["error_code"] != "upstream_unavailable" {
		t.Fatalf("completion lacks search evidence: %v", completion)
	}
	for i, call := range calls {
		span := spans[call.RequestID]
		if span["trace_id"] != traceID || !strings.HasPrefix(call.RequestID, strings.ToUpper(traceID[16:])+"_") || span["duration_ms"] == nil || span["phase"] == nil {
			t.Errorf("missing or uncorrelated native span for %s", call.Method)
		}
		if strings.HasSuffix(call.Method, "/HostGroup.FindHosts") && span["accessor_acquired"] != true {
			t.Error("missing accessor ownership evidence")
		}
		if i >= len(calls)-2 && span["outcome"] != "failed" {
			t.Errorf("failed read or cleanup reported as successful")
		}
	}
}

func TestMFAAbortReportsUnconfirmedClose(t *testing.T) {
	client, _ := newHTTPTestClient(t, func(w http.ResponseWriter, _ *http.Request, call kscapitest.Call) bool {
		if strings.HasSuffix(call.Method, "/Session.StartSession") {
			w.Header().Set("X-KSC-Session", "private-session")
			w.Header().Set("WWW-Authenticate", `KSCMFA type="totp"`)
		}
		w.WriteHeader(http.StatusUnauthorized)
		return true
	})
	defer closeHTTPTestClient(t, client)
	var logs bytes.Buffer
	h := newHTTPTestHandler(t, client, slog.New(slog.NewJSONHandler(&logs, nil)), 1, 0)
	response := perform(h, "GET", "/v1/groups/roots", bearerCanary)
	assertProblem(t, response, http.StatusBadGateway)
	if !strings.Contains(response.Body.String(), "cleanup_failed") || !strings.Contains(logs.String(), `"cleanup":"unconfirmed"`) {
		t.Error("unconfirmed provisional cleanup must accompany the authentication failure")
	}
	if strings.Contains(logs.String()+response.Body.String(), "private-session") {
		t.Error("leaked provisional session ID")
	}
}

func TestRetryAfterUsesOperationHint(t *testing.T) {
	w := httptest.NewRecorder()
	h := new(Handler)
	h.writeOperationError(w, "req_sample", &adapter.Error{Code: adapter.ErrUnavailable, RetryAfter: 2300 * time.Millisecond})
	if w.Code != http.StatusServiceUnavailable || w.Header().Get("Retry-After") != "3" {
		t.Fatalf("status=%d Retry-After=%q", w.Code, w.Header().Get("Retry-After"))
	}
}

func TestBearerAllowsToken68WithASCIISpaces(t *testing.T) {
	client, _ := newHTTPTestClient(t, nil)
	defer closeHTTPTestClient(t, client)
	const token = "test+/-._~012=="
	handler, err := NewHandler(HandlerConfig{Client: client, BearerToken: token, MaxInFlight: 1})
	if err != nil {
		t.Fatal(err)
	}
	r := httptest.NewRequest(http.MethodGet, "/v1/groups/roots", nil)
	r.Header.Set("Authorization", "bEaReR   "+token)
	if !handler.authorized(r) {
		t.Error("rejected permitted HTTP bearer syntax")
	}
}

func TestUndeclaredPayloadsNeverReachKSC(t *testing.T) {
	client, peer := newHTTPTestClient(t, nil)
	defer closeHTTPTestClient(t, client)
	handler := newHTTPTestHandler(t, client, nil, 1, 1)
	for _, tc := range []struct {
		name, method, path, encoding string
		want                         int
	}{
		{name: "roots with body", method: "GET", path: "/v1/groups/roots", want: 422},
		{name: "search with unsupported encoding", method: "POST", path: "/v1/devices/search", encoding: "gzip", want: 415},
	} {
		t.Run(tc.name, func(t *testing.T) {
			request := httptest.NewRequest(tc.method, tc.path, strings.NewReader("{}"))
			request.Header.Set("Authorization", "Bearer "+bearerCanary)
			request.Header.Set("Content-Type", "application/json")
			if tc.encoding != "" {
				request.Header.Set("Content-Encoding", tc.encoding)
			}
			response := httptest.NewRecorder()
			handler.ServeHTTP(response, request)
			assertProblem(t, response, tc.want)
		})
	}
	if len(peer.Calls()) != 0 {
		t.Error("undeclared HTTP payload caused KSC requests")
	}
}

func TestSearchDeadlineInterruptsBlockedBodyRead(t *testing.T) {
	client, peer := newHTTPTestClientWithLimits(t, nil, adapter.Limits{Timeout: 75 * time.Millisecond})
	defer closeHTTPTestClient(t, client)
	server := httptest.NewServer(newHTTPTestHandler(t, client, nil, 1, 0))
	defer server.Close()

	var dialer net.Dialer
	conn, err := dialer.DialContext(t.Context(), "tcp", server.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	}()
	if err := conn.SetDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	// Deliberately leave the entity unfinished. Only the operation deadline
	// can interrupt this read, the test server has no global ReadTimeout.
	const partial = "POST /v1/devices/search HTTP/1.1\r\nHost: test.invalid\r\n" +
		"Authorization: Bearer " + bearerCanary + "\r\nContent-Type: application/json\r\nContent-Length: 99\r\n\r\n{"
	if _, err := io.WriteString(conn, partial); err != nil {
		t.Fatal(err)
	}
	res, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("no response while waiting for the rest of the body: %v", err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	var problem problem
	if err := json.NewDecoder(res.Body).Decode(&problem); err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != http.StatusGatewayTimeout || problem.Code != "upstream_timeout" || len(peer.Calls()) != 0 {
		t.Fatalf("HTTP %d, code %q, native calls %d", res.StatusCode, problem.Code, len(peer.Calls()))
	}
}
