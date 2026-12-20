package httpapi

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
)

func TestDeviceFieldDiscovery(t *testing.T) {
	client, peer := newHTTPTestClient(t, nil)
	defer closeHTTPTestClient(t, client)
	h := newHTTPTestHandler(t, client, nil, 1, 0)
	const path = "/v1/devices/fields"
	for _, tc := range []struct {
		query         string
		status, count int
	}{
		{query: "", status: 200, count: 4},
		{query: "?name=display_name&use=select", status: 200, count: 1},
		{query: "?use=filter", status: 200, count: 1},
		{query: "?use=sort", status: 200, count: 1},
		{query: "?name=display_name&include=constraints", status: 200, count: 1},
		{query: "?include=constraints", status: 422},
		{query: "?name=display_name&include=bad", status: 422},
		{query: "?name=status", status: 200, count: 1},
		{query: "?name=unknown", status: 200},
		{query: "?name=", status: 422},
		{query: "?name=%ff", status: 422},
		{query: "?name=a&na%6de=b", status: 422},
		{query: "?use=other", status: 422},
		{query: "?use=", status: 422},
		{query: "?limit=1", status: 422},
	} {
		t.Run(tc.query, func(t *testing.T) {
			r := perform(h, http.MethodGet, path+tc.query, bearerCanary)
			if r.Code != tc.status {
				t.Fatalf("got %d want %d", r.Code, tc.status)
			}
			if r.Code != 200 {
				return
			}
			var page struct {
				Items []struct {
					ID, Type    string
					Operators   []string
					Constraints *struct {
						MinLength, MaxLength int
						Pattern              string
					}
					Sortable bool
				}
				Returned int
				Coverage string
				HasMore  *bool `json:"has_more"`
			}
			if err := json.Unmarshal(r.Body.Bytes(), &page); err != nil {
				t.Fatal(err)
			}
			if page.Items == nil || len(page.Items) != tc.count || page.Returned != tc.count || page.Coverage != "complete" || page.HasMore == nil || *page.HasMore {
				t.Fatalf("page %+v", page)
			}
			for _, item := range page.Items {
				if (tc.query == "?name=display_name&include=constraints") != (item.Constraints != nil) {
					t.Fatal("unexpected constraint disclosure")
				}
				if c := item.Constraints; c != nil && (c.MinLength != 1 || c.MaxLength != 256 || c.Pattern == "") {
					t.Fatal("invalid literal constraints")
				}
				want, ok := map[string][]string{"display_name": {"eq"}, "fqdn": {}, "status": {}, "last_seen": {}}[item.ID]
				typ := map[string]string{"display_name": "string", "fqdn": "string", "status": "status", "last_seen": "date-time"}[item.ID]
				if !ok || item.Type != typ || item.Operators == nil || !slices.Equal(item.Operators, want) || item.Sortable != (item.ID == "display_name") {
					t.Fatalf("field %+v", item)
				}
			}
		})
	}
	if len(peer.Calls()) != 0 {
		t.Fatal("discovery contacted KSC")
	}
}
