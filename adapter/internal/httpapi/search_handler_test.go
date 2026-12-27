package httpapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestSearchDevicesHTTPValidationAndAuthorization(t *testing.T) {
	var denied bool
	fixture := httpSearchFixture{count: 1, rows: []httpSearchRow{httpSearchDevice("host-a", "agent-a", 1)}}
	client, peer, group := newSearchHTTPTestClient(t, fixture, func(_ context.Context, intent adapter.Intent) error {
		if denied && intent.Operation == adapter.OpSearchDevices {
			return errors.New("policy denied")
		}
		return nil
	})
	defer closeHTTPTestClient(t, client)
	handler := newSearchHTTPTestHandler(t, client, 1<<20)
	validBody := fmt.Sprintf(`{"group":%q,"fields":["display_name"],"limit":1}`, group.String())
	for _, tc := range []struct {
		name        string
		contentType string
		body        string
		status      int
	}{
		{name: "content type", contentType: "text/plain", body: validBody, status: http.StatusUnsupportedMediaType},
		{name: "unsupported field", contentType: "application/json", body: fmt.Sprintf(`{"group":%q,"fields":["disabled"]}`, group.String()), status: http.StatusUnprocessableEntity},
		{name: "duplicate field", contentType: "application/json", body: fmt.Sprintf(`{"group":%q,"fields":["display_name","display_name"]}`, group.String()), status: http.StatusUnprocessableEntity},
		{name: "empty projection", contentType: "application/json", body: fmt.Sprintf(`{"group":%q,"fields":[]}`, group.String()), status: http.StatusUnprocessableEntity},
		{name: "zero limit", contentType: "application/json", body: fmt.Sprintf(`{"group":%q,"fields":["display_name"],"limit":0}`, group.String()), status: http.StatusUnprocessableEntity},
		{name: "null limit", contentType: "application/json", body: fmt.Sprintf(`{"group":%q,"limit":null}`, group.String()), status: http.StatusUnprocessableEntity},
		{name: "unknown field", contentType: "application/json", body: fmt.Sprintf(`{"group":%q,"fields":["display_name"],"extra":true}`, group.String()), status: http.StatusUnprocessableEntity},
		{name: "escaped duplicate key", contentType: "application/json", body: fmt.Sprintf(`{"group":%q,"gr\u006fup":%q}`, group.String(), group.String()), status: http.StatusUnprocessableEntity},
	} {
		t.Run(tc.name, func(t *testing.T) {
			response := performSearch(handler, tc.contentType, tc.body)
			assertProblem(t, response, tc.status)
		})
	}
	wrongMethod := httptest.NewRecorder()
	wrongMethodRequest := httptest.NewRequest(http.MethodGet, "/v1/devices/search", nil)
	wrongMethodRequest.Header.Set("Authorization", "Bearer "+bearerCanary)
	handler.ServeHTTP(wrongMethod, wrongMethodRequest)
	assertProblem(t, wrongMethod, http.StatusMethodNotAllowed)
	if got := wrongMethod.Header().Get("Allow"); got != http.MethodPost {
		t.Fatalf("search Allow header=%q, want POST", got)
	}
	limited, err := NewHandler(HandlerConfig{Client: client, BearerToken: bearerCanary, MaxInFlight: 1, MaxBodyBytes: 128})
	if err != nil {
		t.Fatalf("NewHandler with body limit: %v", err)
	}
	large := performSearch(limited, "application/json", strings.Repeat(" ", 129))
	assertProblem(t, large, http.StatusRequestEntityTooLarge)
	if got := countHTTPCalls(peer.Calls(), "/api/v1.0/HostGroup.FindHosts"); got != 0 {
		t.Fatalf("invalid requests dispatched %d searches", got)
	}
	defaultProjection := performSearch(handler, "application/json", fmt.Sprintf(`{"group":%q,"limit":1}`, group.String()))
	if defaultProjection.Code != http.StatusOK {
		t.Fatalf("default field projection returned HTTP %d: %s", defaultProjection.Code, defaultProjection.Body.String())
	}

	var page devicePage
	if err := json.Unmarshal(defaultProjection.Body.Bytes(), &page); err != nil || len(page.Items) != 1 {
		t.Fatalf("default search: %v", err)
	}
	item := page.Items[0]
	if item.Status == nil || item.Status.State != adapter.StatusWarning || item.Status.RawCode != nil || item.LastSeen == nil || item.LastSeen.Format("2006-01-02T15:04:05Z07:00") != "2026-12-18T07:45:23Z" || item.DisplayName == nil || len(item.Issues) != 1 || item.Issues[0].Field != adapter.FQDN {
		t.Fatalf("default projection: %+v", item)
	}
	narrow := performSearch(handler, "application/json", validBody)
	if narrow.Code != 200 || strings.Contains(narrow.Body.String(), `"status"`) || strings.Contains(narrow.Body.String(), `"last_seen"`) {
		t.Fatal("unrequested health fields in response")
	}
	denied = true
	before := len(peer.Calls())
	validResponse := performSearch(handler, "application/json", validBody)
	forged := forgeHTTPGroupRef(t, group.String())
	forgedBody := fmt.Sprintf(`{"group":%q,"fields":["display_name"],"limit":1}`, forged)
	forgedResponse := performSearch(handler, "application/json", forgedBody)
	assertProblem(t, validResponse, http.StatusForbidden)
	assertProblem(t, forgedResponse, http.StatusForbidden)
	if normalizeProblemID(validResponse.Body.Bytes()) != normalizeProblemID(forgedResponse.Body.Bytes()) {
		t.Fatalf("valid and forged denied responses differ:\nvalid %s\nforged %s", validResponse.Body.String(), forgedResponse.Body.String())
	}
	if got := len(peer.Calls()); got != before {
		t.Fatalf("denied searches made %d KSC calls", got-before)
	}
	denied = false
	before = len(peer.Calls())
	assertProblem(t, performSearch(handler, "application/json", forgedBody), http.StatusNotFound)
	if got := len(peer.Calls()); got != before {
		t.Fatalf("forged reference reached KSC: calls before=%d after=%d", before, got)
	}
}

func TestChildNavigationIsUnavailableBeforeKSCDispatch(t *testing.T) {
	client, peer, root := newSearchHTTPTestClient(t, httpSearchFixture{}, allowHTTPIntent)
	defer closeHTTPTestClient(t, client)
	handler := newSearchHTTPTestHandler(t, client, 1<<20)
	before := len(peer.Calls())
	path := "/v1/groups/" + root.String() + "/children"
	// Groups-devices exposes child navigation; forged references must still fail before KSC dispatch.
	forged := "grp_c_1_" + base64.RawURLEncoding.EncodeToString(append([]byte(`["42"]`), make([]byte, 32)...))
	assertProblem(t, perform(handler, http.MethodGet, "/v1/groups/"+forged+"/children", bearerCanary), http.StatusNotFound)
	_ = path
	for _, tc := range []struct {
		name, selector string
	}{
		{name: "native_id", selector: `["child","42"]`},
		{name: "id_and_creation_date", selector: `["child","42","2026-01-01T00:00:00Z"]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A full-length tag isolates unsupported selector syntax (422)
			// from a valid root selector with the wrong tag (404).
			ref := "grp_1_" + base64.RawURLEncoding.EncodeToString(append([]byte(tc.selector), make([]byte, 32)...))
			response := performSearch(handler, "application/json", fmt.Sprintf(`{"group":%q}`, ref))
			assertProblem(t, response, http.StatusUnprocessableEntity)
		})
	}
	if got := len(peer.Calls()) - before; got != 0 {
		t.Errorf("unsupported child navigation caused %d native calls", got)
	}
}

type searchCase struct {
	name    string
	fixture httpSearchFixture
}

func searchCoverageCases() []searchCase {
	return []searchCase{
		{name: "truncated", fixture: httpSearchFixture{count: 2, rows: []httpSearchRow{httpSearchDevice("host-a", "agent-a", 1), httpSearchDevice("host-b", "agent-b", 1)}}},
		{name: "complete", fixture: httpSearchFixture{count: 1, rows: []httpSearchRow{httpSearchDevice("host-a", "agent-a", 1)}}},
		{name: "unknown", fixture: httpSearchFixture{count: 2, rows: []httpSearchRow{httpSearchDevice("host-a", "agent-a", 1)}}},
		{name: "partial", fixture: httpSearchFixture{count: 3, failAtStart: 1, rows: []httpSearchRow{httpSearchDevice("host-a", "agent-a", 1)}}},
		{name: "unresolved", fixture: httpSearchFixture{count: 1, rows: []httpSearchRow{{host: "host-no-agent", display: "Readable", groupID: 1}}}},
		{name: "cleanup warning", fixture: httpSearchFixture{count: 0, releaseFails: true}},
	}
}

func TestSearchDevicesHTTPMatchesDirectClientCoverage(t *testing.T) {
	for _, tc := range searchCoverageCases() {
		t.Run(tc.name, func(t *testing.T) {
			client, _, group := newSearchHTTPTestClient(t, tc.fixture, allowHTTPIntent)
			defer closeHTTPTestClient(t, client)
			handler := newSearchHTTPTestHandler(t, client, 1<<20)
			direct, directErr := client.Devices().Search(context.Background(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}, Limit: 1})
			if tc.name == "partial" {
				if directErr == nil || direct.Coverage != adapter.CoveragePartial {
					t.Fatalf("direct partial page=%+v err=%v", direct, directErr)
				}
			} else if directErr != nil {
				t.Fatalf("direct Search: %v", directErr)
			}
			body := fmt.Sprintf(`{"group":%q,"fields":["display_name"],"limit":1}`, group.String())
			response := performSearch(handler, "application/json", body)
			if response.Code != http.StatusOK || response.Header().Get("X-Request-ID") == "" || response.Header().Get("Cache-Control") != "no-store" {
				t.Fatalf("search response status=%d headers=%v body=%s", response.Code, response.Header(), response.Body.String())
			}
			var got struct {
				Items []struct {
					Ref         *string `json:"ref"`
					Unresolved  string  `json:"unresolved"`
					DisplayName *string `json:"display_name"`
				} `json:"items"`
				Returned int              `json:"returned"`
				Coverage adapter.Coverage `json:"coverage"`
				HasMore  *bool            `json:"has_more"`
				Error    map[string]any   `json:"error"`
				Warnings []map[string]any `json:"warnings"`
			}
			if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
				t.Fatalf("decode search page: %v", err)
			}
			if got.Returned != len(direct.Items) || got.Returned != len(got.Items) || got.Coverage != direct.Coverage || !equalHTTPBool(got.HasMore, direct.HasMore) {
				t.Fatalf("HTTP page=%+v; direct page=%+v", got, direct)
			}
			for i, item := range direct.Items {
				if (item.Ref == nil) != (got.Items[i].Ref == nil) || item.Unresolved != got.Items[i].Unresolved || !equalHTTPString(item.DisplayName, got.Items[i].DisplayName) {
					t.Fatalf("HTTP item %d=%+v; direct item=%+v", i, got.Items[i], item)
				}
				if item.Ref != nil && *got.Items[i].Ref != item.Ref.String() {
					t.Fatalf("HTTP ref=%q, want %q", *got.Items[i].Ref, item.Ref.String())
				}
			}
			if tc.name == "partial" {
				if got.Error == nil || got.Error["status"] != nil || got.Error["code"] != "upstream_unavailable" {
					t.Fatalf("partial embedded error=%v", got.Error)
				}
			}
			if tc.name == "cleanup warning" {
				if len(got.Warnings) != 1 || got.Warnings[0]["status"] != nil {
					t.Fatalf("cleanup warnings=%v", got.Warnings)
				}
				if strings.Contains(response.Body.String(), "private upstream release detail") {
					t.Fatal("cleanup response exposed raw upstream error text")
				}
			}
		})
	}
}

func TestSearchProblemRetainsCleanupWarnings(t *testing.T) {
	fixture := httpSearchFixture{count: 1, failAtStart: 0, failAllChunks: true, releaseFails: true}
	client, _, group := newSearchHTTPTestClient(t, fixture, allowHTTPIntent)
	defer closeHTTPTestClient(t, client)
	handler := newSearchHTTPTestHandler(t, client, 1<<20)
	body := fmt.Sprintf(`{"group":%q,"fields":["display_name"],"limit":1}`, group.String())
	response := performSearch(handler, "application/json", body)
	assertProblem(t, response, http.StatusServiceUnavailable)
	if !strings.Contains(response.Body.String(), `"cleanup_failed"`) {
		t.Fatalf("error problem dropped cleanup warning: %s", response.Body.String())
	}
	if strings.Contains(response.Body.String(), "private upstream release detail") {
		t.Fatal("problem warnings leaked raw upstream error text")
	}
}

type httpSearchFixture struct {
	override      testOverride
	count         int
	rows          []httpSearchRow
	failAtStart   int
	failAllChunks bool
	releaseFails  bool
}

type httpSearchRow struct {
	host     string
	instance string
	display  string
	groupID  int
}

func httpSearchDevice(host, instance string, groupID int) httpSearchRow {
	return httpSearchRow{host: host, instance: instance, display: host, groupID: groupID}
}

func newSearchHTTPTestClient(t *testing.T, fixture httpSearchFixture, authorize adapter.Authorizer) (*adapter.Client, *kscapitest.Peer, adapter.GroupRef) {
	t.Helper()
	peer := kscapitest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, r *http.Request, call kscapitest.Call) {
		if fixture.override != nil && fixture.override(w, r, call) {
			return
		}
		switch call.Method {
		case "/api/v1.0/Session.StartSession":
			kscapitest.WriteSession(t, w, "http-search-session")
		case "/api/v1.0/Session.EndSession", "/api/v1.0/ChunkAccessor.Release":
			if fixture.releaseFails && call.Method == "/api/v1.0/ChunkAccessor.Release" {
				writeHTTPResponse(t, w, `{"PxgError":{"module":"TEST","code":7,"subcode":0,"message":"private upstream release detail"}}`)
				return
			}
			writeHTTPResponse(t, w, `{}`)
		case "/api/v1.0/HostGroup.GetHostInfo":
			writeHTTPResponse(t, w, `{"PxgRetVal":{"KLHST_WKS_HOSTNAME":"host-a","KLHST_INSTANCEID":"agent-a","KLHST_WKS_GROUPID":1,"KLVSRV_ID":0,"KLHST_WKS_DN":"current"}}`)
		case "/api/v1.0/HostGroup.GroupIdGroups":
			writeHTTPResponse(t, w, `{"PxgRetVal":0}`)
		case "/api/v1.0/HostGroup.GroupIdUnassigned":
			writeHTTPResponse(t, w, `{"PxgRetVal":1}`)
		case "/api/v1.0/HostGroup.GetGroupInfoEx":
			kscapitest.WriteGroupInfo(t, w, call, "root")
		case "/api/v1.0/HostGroup.FindHosts":
			writeHTTPResponse(t, w, fmt.Sprintf(`{"PxgRetVal":%d,"strAccessor":"http-search-accessor"}`, fixture.count))
		case "/api/v1.0/ChunkAccessor.GetItemsChunk":
			var input struct {
				Start int `json:"nStart"`
				Count int `json:"nCount"`
			}
			if err := json.Unmarshal(call.Body, &input); err != nil {
				t.Errorf("decode chunk request: %v", err)
				return
			}
			if (fixture.failAllChunks) || (fixture.failAtStart > 0 && input.Start >= fixture.failAtStart) {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			start := input.Start
			if start > len(fixture.rows) {
				start = len(fixture.rows)
			}
			end := input.Start + input.Count
			if end > len(fixture.rows) {
				end = len(fixture.rows)
			}
			if end < start {
				end = start
			}
			rows := make([]map[string]any, 0, end-start)
			for _, row := range fixture.rows[start:end] {
				attrs := map[string]any{
					"KLHST_WKS_HOSTNAME": row.host, "KLHST_WKS_GROUPID": row.groupID, "KLVSRV_ID": 0,
					"KLHST_WKS_DN":           row.display,
					"KLHST_WKS_STATUS_ID":    2,
					"KLHST_WKS_LAST_VISIBLE": map[string]string{"type": "datetime", "value": "2026-12-18T07:45:23Z"},
				}
				if row.instance != "" {
					attrs["KLHST_INSTANCEID"] = row.instance
				}
				rows = append(rows, attrs)
			}
			kscapitest.WriteChunk(t, w, rows)
		default:
			t.Errorf("unexpected KSC method %q", call.Method)
			w.WriteHeader(http.StatusNotFound)
		}
	})
	key, err := adapter.NewReferenceKey(bytes.Repeat([]byte{0x61}, 32))
	if err != nil {
		t.Fatalf("NewReferenceKey: %v", err)
	}
	client, err := adapter.NewClient(adapter.Config{
		Endpoint: peer.Endpoint(), TargetGeneration: "http-search-generation", ReferenceKey: key,
		RootCAs: peer.CertPool(), Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials("http-reader", "http-password-private"), nil
		}, Authorize: authorize,
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	page, err := client.Groups().Roots(context.Background())
	if err != nil {
		closeHTTPTestClient(t, client)
		t.Fatalf("Roots for group ref: %v", err)
	}
	return client, peer, page.Items[1].Ref
}

func newSearchHTTPTestHandler(t *testing.T, client *adapter.Client, maxBodyBytes int64) *Handler {
	t.Helper()
	handler, err := NewHandler(HandlerConfig{Client: client, BearerToken: bearerCanary, MaxInFlight: 1, MaxQueue: 1, MaxBodyBytes: maxBodyBytes})
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	return handler
}

func performSearch(handler http.Handler, contentType, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, "/v1/devices/search", strings.NewReader(body))
	request.Header.Set("Authorization", "Bearer "+bearerCanary)
	if contentType != "" {
		request.Header.Set("Content-Type", contentType)
	}
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, request)
	return response
}

func forgeHTTPGroupRef(t *testing.T, value string) string {
	t.Helper()
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(value, "grp_1_"))
	if err != nil {
		t.Fatalf("decode GroupRef: %v", err)
	}
	raw[len(raw)-1] ^= 1
	return "grp_1_" + base64.RawURLEncoding.EncodeToString(raw)
}

func normalizeProblemID(raw []byte) string {
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		return string(raw)
	}
	delete(body, "request_id")
	normalized, err := json.Marshal(body)
	if err != nil {
		return string(raw)
	}
	return string(normalized)
}

func countHTTPCalls(calls []kscapitest.Call, method string) int {
	count := 0
	for _, call := range calls {
		if call.Method == method {
			count++
		}
	}
	return count
}

func equalHTTPBool(left, right *bool) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func equalHTTPString(left, right *string) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func allowHTTPIntent(context.Context, adapter.Intent) error { return nil }

func TestDeviceRendererPreservesUnknownStatus(t *testing.T) {
	response := httptest.NewRecorder()
	page := adapter.DevicePage{Items: []adapter.Device{{
		Origin: adapter.OriginStandalone, Unresolved: "identity_unresolved", DisplayName: new("name"),
		Status: &adapter.DeviceStatus{State: adapter.StatusUnknown, RawCode: new(99)},
	}}}
	if err := renderDevicePage(response, page, "req_test"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(response.Body.String(), `"status":{"state":"unknown","raw_code":99}`) {
		t.Fatal("lost unknown status")
	}
}

// Replays the three KSC visibility outcomes observed under one active session.
// A valid reference and previous results never authorize a later request.
func TestSearchRechecksVisibilityWithinActiveSession(t *testing.T) {
	const (
		visible int32 = iota
		hidden
		revoked
	)
	var access atomic.Int32
	fixture := httpSearchFixture{
		count: 2,
		rows:  []httpSearchRow{httpSearchDevice("host-a", "agent-a", 1), httpSearchDevice("host-b", "agent-b", 1)},
		override: func(w http.ResponseWriter, _ *http.Request, call kscapitest.Call) bool {
			switch {
			case access.Load() == hidden && strings.HasSuffix(call.Method, "/HostGroup.FindHosts"):
				writeHTTPResponse(t, w, `{"PxgRetVal":0,"strAccessor":"empty-visible-rows"}`)
			case access.Load() == revoked && strings.HasSuffix(call.Method, "/HostGroup.GroupIdUnassigned"):
				writeHTTPResponse(t, w, `{"PxgError":{"module":"KLSTD","code":1184,"subcode":0}}`)
			default:
				return false
			}
			return true
		},
	}
	client, peer, group := newSearchHTTPTestClient(t, fixture, allowHTTPIntent)
	defer closeHTTPTestClient(t, client)
	h := newSearchHTTPTestHandler(t, client, 1024)
	query := fmt.Sprintf(`{"group":%q,"limit":1}`, group.String())
	for _, tc := range []struct {
		name     string
		access   int32
		coverage adapter.Coverage
		rows     int
	}{
		{name: "both visible", access: visible, coverage: adapter.CoverageTruncated, rows: 1},
		{name: "group still resolves but no visible hosts", access: hidden, coverage: adapter.CoverageComplete},
		{name: "root no longer resolves", access: revoked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			access.Store(tc.access)
			resp := performSearch(h, "application/json", query)
			if tc.access == revoked {
				assertProblem(t, resp, http.StatusNotFound)
				for _, key := range []string{`"items"`, `"returned"`, `"has_more"`, `"coverage"`, "host-a"} {
					if strings.Contains(resp.Body.String(), key) {
						t.Errorf("revoked query returned %s", key)
					}
				}
				return
			}
			var page devicePage
			if err := json.Unmarshal(resp.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if resp.Code != http.StatusOK || page.Coverage != tc.coverage || page.Returned != tc.rows || page.Items == nil || len(page.Items) != tc.rows || page.HasMore == nil || *page.HasMore != (tc.access == visible) || page.Error != nil || len(page.Warnings) != 0 {
				t.Fatalf("unexpected visibility status=%d, coverage=%s, count=%d", resp.Code, page.Coverage, page.Returned)
			}
		})
	}
	calls := peer.Calls()
	for method, want := range map[string]int{"Session.StartSession": 1, "HostGroup.GroupIdUnassigned": 4, "HostGroup.FindHosts": 2, "ChunkAccessor.Release": 2, "ChunkAccessor.GetItemsChunk": 1} {
		if got := countHTTPCalls(calls, "/api/v1.0/"+method); got != want {
			t.Errorf("%s calls=%d, want %d", method, got, want)
		}
	}
}

func TestSaturatedSearchSkipsBodyDecode(t *testing.T) {
	client, peer := newHTTPTestClient(t, nil)
	defer closeHTTPTestClient(t, client)
	handler := newHTTPTestHandler(t, client, nil, 1, 0)
	handler.inFlight <- struct{}{}
	defer func() { <-handler.inFlight }()
	body := strings.NewReader(`{"group":"untrusted"}`)
	size := body.Len()
	req := httptest.NewRequest(http.MethodPost, "/v1/devices/search", body)
	req.Header.Set("Authorization", "Bearer "+bearerCanary)
	req.Header.Set("Content-Type", "application/json")
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, req)
	if response.Code != http.StatusServiceUnavailable || response.Header().Get("Retry-After") == "" || body.Len() != size || len(peer.Calls()) != 0 {
		t.Fatalf("status=%d body bytes read=%d calls=%d", response.Code, size-body.Len(), len(peer.Calls()))
	}
}

func TestDeviceLookupRejectsMalformedAndPercentEncodedRefBeforeAdmission(t *testing.T) {
	fixture := httpSearchFixture{count: 1, rows: []httpSearchRow{httpSearchDevice("host-a", "agent-a", 1)}}
	client, peer, group := newSearchHTTPTestClient(t, fixture, allowHTTPIntent)
	defer closeHTTPTestClient(t, client)
	handler := newHTTPTestHandler(t, client, nil, 1, 0)
	search := performSearch(handler, "application/json", fmt.Sprintf(`{"group":%q,"limit":1}`, group.String()))
	var page devicePage
	if err := json.Unmarshal(search.Body.Bytes(), &page); err != nil || len(page.Items) != 1 || page.Items[0].Ref == nil {
		t.Fatalf("search failed: status=%d err=%v", search.Code, err)
	}
	rawRef := *page.Items[0].Ref
	encoded := rawRef[:len("dev_1_")] + fmt.Sprintf("%%%02X", rawRef[len("dev_1_")]) + rawRef[len("dev_1_")+1:]
	before := len(peer.Calls())
	handler.inFlight <- struct{}{}
	defer func() { <-handler.inFlight }()
	for _, tc := range []struct{ name, path string }{
		{name: "malformed while saturated", path: "/v1/devices/not-a-ref"},
		{name: "percent-encoded while saturated", path: "/v1/devices/" + encoded},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp := perform(handler, http.MethodGet, tc.path, bearerCanary)
			assertProblem(t, resp, http.StatusUnprocessableEntity)
		})
	}
	if len(peer.Calls()) != before {
		t.Fatalf("invalid device lookup reached KSC: before=%d after=%d", before, len(peer.Calls()))
	}
}

func TestDeviceLookupSurfacesCleanupWarningOnFailure(t *testing.T) {
	var failMFA atomic.Bool
	switchFixture := httpSearchFixture{
		count: 1,
		rows:  []httpSearchRow{httpSearchDevice("host-a", "agent-a", 1)},
		override: func(w http.ResponseWriter, _ *http.Request, call kscapitest.Call) bool {
			if !failMFA.Load() {
				return false
			}
			switch {
			case strings.HasSuffix(call.Method, "/Session.StartSession"):
				w.Header().Set("WWW-Authenticate", `KSCMFA type="totp"`)
				w.Header().Set("X-KSC-Session", "provisional-mfa")
				w.WriteHeader(http.StatusUnauthorized)
				return true
			case strings.HasSuffix(call.Method, "/Session.EndSession"):
				w.WriteHeader(http.StatusInternalServerError)
				return true
			case strings.HasSuffix(call.Method, "/HostGroup.GetHostInfo"):
				w.Header().Set("WWW-Authenticate", `KSCBasic`)
				w.WriteHeader(http.StatusUnauthorized)
				return true
			default:
				return false
			}
		},
	}
	client, _, group := newSearchHTTPTestClient(t, switchFixture, allowHTTPIntent)
	defer closeHTTPTestClient(t, client)
	h := newSearchHTTPTestHandler(t, client, 1024)
	search := performSearch(h, "application/json", fmt.Sprintf(`{"group":%q,"limit":1}`, group.String()))
	var page devicePage
	if err := json.Unmarshal(search.Body.Bytes(), &page); err != nil || len(page.Items) != 1 || page.Items[0].Ref == nil {
		t.Fatalf("search failed: status=%d err=%v", search.Code, err)
	}
	failMFA.Store(true)
	resp := perform(h, http.MethodGet, "/v1/devices/"+*page.Items[0].Ref, bearerCanary)
	assertProblem(t, resp, http.StatusBadGateway)
	var body problem
	if err := json.Unmarshal(resp.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Warnings) != 1 || body.Warnings[0].Code != adapter.ErrCleanupFailed {
		t.Fatalf("expected cleanup_failed warning on failed device lookup, got %+v", body.Warnings)
	}
}
