//go:build contract

package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

// TestOpenAPIContract uses the real dispatcher and the same TLS peer as the
// Go/HTTP parity suite. Only synthetic requests and public replies enter the
// schema validator. The shipped adapter has no validator dependency.
func TestOpenAPIContract(t *testing.T) {
	type example struct {
		Path    string
		Status  int
		Headers http.Header
		Body    json.RawMessage
		Request json.RawMessage `json:",omitempty"`
	}
	var suite struct {
		Operations map[string]string
		Examples   []example
	}
	suite.Operations = make(map[string]string)
	for _, r := range businessRoutes() {
		key := r.method + " " + r.path
		if _, ok := suite.Operations[key]; ok || r.serve == nil {
			t.Fatalf("invalid route %s", key)
		}
		suite.Operations[key] = r.operationID
	}
	add := func(t *testing.T, path string, want int, resp *httptest.ResponseRecorder, request string) {
		t.Helper()
		if resp.Code != want {
			t.Fatalf("%s: HTTP %d want %d", path, resp.Code, want)
		}
		suite.Examples = append(suite.Examples, example{
			Path: path, Status: resp.Code, Headers: resp.Header(), Body: resp.Body.Bytes(), Request: json.RawMessage(request),
		})
	}
	const (
		fields = "/v1/devices/fields"
		roots  = "/v1/groups/roots"
		search = "/v1/devices/search"
	)
	for _, tc := range searchCoverageCases() {
		t.Run(tc.name, func(t *testing.T) {
			denied := false
			client, _, group := newSearchHTTPTestClient(t, tc.fixture, func(context.Context, adapter.Intent) error {
				if denied {
					return errors.New("operation denied")
				}
				return nil
			})
			defer closeHTTPTestClient(t, client)
			h := newSearchHTTPTestHandler(t, client, 1024)
			body := fmt.Sprintf(`{"group":%q,"fields":["display_name"],"limit":1}`, group.String())
			add(t, search, 200, performSearch(h, "application/json", body), body)
			if tc.name != "complete" {
				return
			}
			add(t, roots, 200, perform(h, "GET", roots, bearerCanary), "")
			add(t, fields, 200, perform(h, "GET", fields+"?name=display_name&include=constraints", bearerCanary), "")
			add(t, fields, 200, perform(h, "GET", fields+"?use=filter", bearerCanary), "")
			add(t, fields, 422, perform(h, "GET", fields+"?use=bad", bearerCanary), "")
			for _, path := range []string{roots, search, fields} {
				add(t, path, 401, perform(h, "DELETE", path, ""), "")
				add(t, path, 405, perform(h, "DELETE", path, bearerCanary), "")
			}
			add(t, roots, 422, perform(h, "GET", roots+"?unsupported", bearerCanary), "")
			add(t, search, 413, performSearch(h, "application/json", strings.Repeat(" ", 1025)), "")
			add(t, search, 415, performSearch(h, "text/plain", body), "")
			forged := fmt.Sprintf(`{"group":%q}`, forgeHTTPGroupRef(t, group.String()))
			add(t, search, 404, performSearch(h, "application/json", forged), forged)
			for _, extra := range []string{`"fields":[]`, `"fields":["disabled"]`, `"limit":0`, `"limit":101`, `"filter":{"field":"display_name","op":"eq","value":"demo*"}`,
				`"filter":{"field":"display_name","op":"eq","value":""}`,
				`"filter":{"field":"display_name","op":"eq","value":"\u0000"}`,
				`"filter":{"field":"display_name","op":"eq","value":"` + strings.Repeat("a", 257) + `"}`,
				`"filter":{"field":"fqdn","op":"eq","value":"demo"}`,
				`"filter":{"field":"display_name","op":"ne","value":"demo"}`,
				`"filter":{"field":"display_name","op":"eq","value":"demo","extra":false}`, `"sort":[{"field":"display_name","order":"bad"}]`, `"sort":[]`, `"sort":[{"field":"status","order":"asc"}]`} {
				invalid := fmt.Sprintf(`{"group":%q,%s}`, group.String(), extra)
				add(t, search, 422, performSearch(h, "application/json", invalid), invalid)
			}
			filtered := fmt.Sprintf(`{"group":%q,"fields":["display_name","fqdn","status","last_seen"],"filter":{"field":"display_name","op":"eq","value":"demo"}}`, group.String())
			add(t, search, 200, performSearch(h, "application/json", filtered), filtered)
			sorted := fmt.Sprintf(`{"group":%q,"sort":[{"field":"display_name","order":"asc"}]}`, group.String())
			sortedResult := performSearch(h, "application/json", sorted)
			add(t, search, 200, sortedResult, sorted)
			var page devicePage
			if err := json.Unmarshal(sortedResult.Body.Bytes(), &page); err != nil || len(page.Items) != 1 || page.Items[0].Ref == nil {
				t.Fatal("missing device ref")
			}
			const detail = "/v1/devices/{ref}"
			path := "/v1/devices/" + *page.Items[0].Ref
			add(t, detail, 200, perform(h, "GET", path, bearerCanary), "")
			add(t, detail, 422, perform(h, "GET", path+"?fields=status", bearerCanary), "")
			minimal := fmt.Sprintf(`{"group":%q}`, group.String())
			add(t, search, 200, performSearch(h, "application/json", minimal), minimal)
			denied = true
			add(t, detail, 403, perform(h, "GET", path, bearerCanary), "")
			add(t, fields, 403, perform(h, "GET", fields, bearerCanary), "")
			add(t, roots, 403, perform(h, "GET", roots, bearerCanary), "")
			add(t, search, 403, performSearch(h, "application/json", body), body)
			h.SetReady(false)
			add(t, fields, 503, perform(h, "GET", fields, bearerCanary), "")
			add(t, roots, 503, perform(h, "GET", roots, bearerCanary), "")
			add(t, search, 503, performSearch(h, "application/json", body), body)
		})
	}
	t.Run("budget", func(t *testing.T) {
		client, _ := newHTTPTestClientWithLimits(t, nil, adapter.Limits{MaxRPCs: 2})
		defer closeHTTPTestClient(t, client)
		add(t, roots, 429, perform(newHTTPTestHandler(t, client, nil, 1, 1), "GET", roots, bearerCanary), "")
	})
	t.Run("gateway and internal failures", func(t *testing.T) {
		client, _ := newHTTPTestClient(t, func(w http.ResponseWriter, _ *http.Request, _ kscapitest.Call) bool {
			w.WriteHeader(http.StatusUnauthorized)
			return true
		})
		defer closeHTTPTestClient(t, client)
		h := newHTTPTestHandler(t, client, nil, 1, 0)
		add(t, roots, 502, perform(h, "GET", roots, bearerCanary), "")

		ctx, cancel := context.WithDeadline(t.Context(), time.Now().Add(-time.Second))
		defer cancel()
		r := httptest.NewRequestWithContext(ctx, http.MethodGet, roots, nil)
		r.Header.Set("Authorization", "Bearer "+bearerCanary)
		timeout := httptest.NewRecorder()
		h.ServeHTTP(timeout, r)
		add(t, roots, 504, timeout, "")

		// Internal invariant failures cannot be selected by a public request.
		// Exercise the exact same error renderer with an injected classification.
		internal := httptest.NewRecorder()
		h.writeOperationError(internal, "req_test", &adapter.Error{Code: adapter.ErrInternalError})
		add(t, roots, 500, internal, "")
	})
	input, err := json.Marshal(suite)
	if err != nil {
		t.Fatalf("invalid handler JSON: %v", err)
	}
	cmd := exec.CommandContext(t.Context(), "python3", "testdata/check_openapi.py", "../../docs/openapi.yaml")
	cmd.Stdin = bytes.NewReader(input)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("OpenAPI validation: %v\n%s", err, output)
	}
}
