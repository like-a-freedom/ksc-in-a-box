package kscapiadapter_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func count(calls []kscapitest.Call, suffix string) int {
	n := 0
	for _, call := range calls {
		if strings.HasSuffix(call.Method, suffix) {
			n++
		}
	}
	return n
}

func writeResponse(t *testing.T, w http.ResponseWriter, value string) {
	t.Helper()
	if _, err := io.WriteString(w, value); err != nil {
		t.Errorf("write response: %v", err)
	}
}

type searchFixture struct {
	detail         string
	wantDescending bool
	wantFilter     string
	beforeRelease  func()
	findReply      string
	dropFindReply  bool
	count          int
	rows           []searchFixtureRow
	failAtStart    int
	cancelAtStart  int
	cancelSearch   context.CancelFunc
	releaseFails   bool
}

type searchFixtureRow struct {
	hostName    string
	instanceID  string
	displayName *string
	fqdn        *string
	lastSeen    json.RawMessage
	status      json.RawMessage
	displayNull bool
	groupID     int
	vserverID   int
}

func newSearchFixture(t *testing.T, fixture searchFixture, authorize adapter.Authorizer, limits adapter.Limits) (*adapter.Client, *kscapitest.Peer, adapter.GroupRef) {
	t.Helper()
	key, err := adapter.NewReferenceKey(bytes.Repeat([]byte{0x51}, 32))
	if err != nil {
		t.Fatalf("NewReferenceKey: %v", err)
	}
	generation := "search-test-generation"
	group := createSearchGroupRef(t, key, generation, authorize)
	peer := kscapitest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, r *http.Request, call kscapitest.Call) {
		switch r.URL.Path {
		case "/api/v1.0/Session.StartSession":
			kscapitest.WriteSession(t, w, "sess-search")
		case "/api/v1.0/Session.EndSession":
			writeResponse(t, w, `{}`)
		case "/api/v1.0/HostGroup.GroupIdGroups":
			writeResponse(t, w, `{"PxgRetVal":1}`)
		case "/api/v1.0/HostGroup.GroupIdUnassigned":
			writeResponse(t, w, `{"PxgRetVal":55}`)
		case "/api/v1.0/HostGroup.GetGroupInfoEx":
			kscapitest.WriteGroupInfo(t, w, call, "root")
		case "/api/v1.0/HostGroup.GetHostInfo":
			if fixture.detail == "" {
				writeResponse(t, w, `{"PxgError":{"module":"KLSTD","code":1184,"subcode":0}}`)
				return
			}
			writeResponse(t, w, `{"PxgRetVal":`+fixture.detail+"}")
		case "/api/v1.0/HostGroup.FindHosts":
			var request struct {
				Filter string `json:"wstrFilter"`
				Order  []struct {
					Type  string
					Value struct {
						Name string
						Asc  *bool
					}
				} `json:"vecFieldsToOrder"`
			}
			if err := json.Unmarshal(call.Body, &request); err != nil {
				t.Errorf("decode FindHosts request: %v", err)
			}
			if fixture.wantDescending && (len(request.Order) != 1 || request.Order[0].Type != "params" || request.Order[0].Value.Name != "KLHST_WKS_DN" || request.Order[0].Value.Asc == nil || *request.Order[0].Value.Asc) {
				t.Error("expected descending native display name order")
			}
			want := fixture.wantFilter
			if want == "" {
				want = "(KLHST_WKS_GROUPID = 55)"
			}
			if request.Filter != want {
				t.Errorf("FindHosts filter=%q, want direct membership of group 55", request.Filter)
			}
			if fixture.dropFindReply {
				w.Header().Set("Content-Length", "128")
				writeResponse(t, w, `{"strAccessor":`)
				return
			}
			if fixture.findReply != "" {
				writeResponse(t, w, fixture.findReply)
				return
			}
			writeResponse(t, w, fmt.Sprintf(`{"PxgRetVal":%d,"strAccessor":"accessor-search"}`, fixture.count))
		case "/api/v1.0/ChunkAccessor.GetItemsChunk":
			var request struct {
				Start int `json:"nStart"`
				Count int `json:"nCount"`
			}
			if err := json.Unmarshal(call.Body, &request); err != nil {
				t.Errorf("decode GetItemsChunk request: %v", err)
				return
			}
			if fixture.failAtStart > 0 && request.Start >= fixture.failAtStart {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			if fixture.cancelAtStart > 0 && request.Start >= fixture.cancelAtStart {
				if fixture.cancelSearch != nil {
					fixture.cancelSearch()
				}
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			end := request.Start + request.Count
			if end > len(fixture.rows) {
				end = len(fixture.rows)
			}
			rows := make([]map[string]any, 0, end-request.Start)
			if request.Start < end {
				for _, row := range fixture.rows[request.Start:end] {
					attrs := map[string]any{"KLHST_WKS_HOSTNAME": row.hostName}
					if row.instanceID != "" {
						attrs["KLHST_INSTANCEID"] = row.instanceID
					}
					if row.status != nil {
						attrs["KLHST_WKS_STATUS_ID"] = row.status
					}
					if row.lastSeen != nil {
						attrs["KLHST_WKS_LAST_VISIBLE"] = row.lastSeen
					}
					if row.fqdn != nil {
						attrs["KLHST_WKS_FQDN"] = *row.fqdn
					}
					if row.displayName != nil {
						attrs["KLHST_WKS_DN"] = *row.displayName
					} else if row.displayNull {
						attrs["KLHST_WKS_DN"] = nil
					}
					attrs["KLHST_WKS_GROUPID"] = row.groupID
					attrs["KLVSRV_ID"] = row.vserverID
					rows = append(rows, attrs)
				}
			}
			kscapitest.WriteChunk(t, w, rows)
		case "/api/v1.0/ChunkAccessor.Release":
			if fixture.beforeRelease != nil {
				fixture.beforeRelease()
			}
			if fixture.releaseFails {
				writeResponse(t, w, `{"PxgError":{"module":"TEST","code":7,"subcode":0,"message":"release failed"}}`)
				return
			}
			writeResponse(t, w, `{}`)
		default:
			http.NotFound(w, r)
		}
	})
	c, err := adapter.NewClient(adapter.Config{
		Endpoint: peer.Endpoint(), TargetGeneration: generation, ReferenceKey: key,
		RootCAs: peer.CertPool(), ServiceMode: true, Authorize: authorize, Limits: limits,
		Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials("reader", "pw"), nil
		},
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	return c, peer, group
}

func createSearchGroupRef(t *testing.T, key adapter.ReferenceKey, generation string, authorize adapter.Authorizer) adapter.GroupRef {
	t.Helper()
	peer := kscapitest.NewPeer(t)
	peer.On(http.MethodPost, func(w http.ResponseWriter, r *http.Request, call kscapitest.Call) {
		switch r.URL.Path {
		case "/api/v1.0/Session.StartSession":
			kscapitest.WriteSession(t, w, "sess-bootstrap")
		case "/api/v1.0/Session.EndSession":
			writeResponse(t, w, `{}`)
		case "/api/v1.0/HostGroup.GroupIdGroups":
			writeResponse(t, w, `{"PxgRetVal":1}`)
		case "/api/v1.0/HostGroup.GroupIdUnassigned":
			writeResponse(t, w, `{"PxgRetVal":55}`)
		case "/api/v1.0/HostGroup.GetGroupInfoEx":
			kscapitest.WriteGroupInfo(t, w, call, "root")
		default:
			http.NotFound(w, r)
		}
	})
	c, err := adapter.NewClient(adapter.Config{
		Endpoint: peer.Endpoint(), TargetGeneration: generation, ReferenceKey: key,
		RootCAs: peer.CertPool(), ServiceMode: true, Authorize: authorize,
		Credentials: func(context.Context) (adapter.Credentials, error) {
			return adapter.PasswordCredentials("reader", "pw"), nil
		},
	})
	if err != nil {
		t.Fatalf("NewClient for reference: %v", err)
	}
	defer closeAdapterClient(t, c)
	page, err := c.Groups().Roots(context.Background())
	if err != nil {
		t.Fatalf("Roots for reference: %v", err)
	}
	return page.Items[1].Ref
}

func searchRow(host, instance string, groupID, vserverID int) searchFixtureRow {
	return searchFixtureRow{hostName: host, instanceID: instance, displayName: stringPointer(host), groupID: groupID, vserverID: vserverID}
}

func stringPointer(value string) *string { return &value }
func boolPointer(value bool) *bool       { return &value }

func issuePointer(value adapter.IssueReason) *adapter.IssueReason { return &value }

func allowAllIntents(context.Context, adapter.Intent) error { return nil }

func containsString(values []string, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func searchError(t *testing.T, c *adapter.Client, group adapter.GroupRef) error {
	t.Helper()
	_, err := c.Devices().Search(context.Background(), adapter.DeviceQuery{Group: group, Fields: []adapter.DeviceField{adapter.DisplayName}, Limit: 1})
	return err
}

func forgeGroupRef(t *testing.T, value string) adapter.GroupRef {
	t.Helper()
	forged, err := adapter.ParseGroupRef(flipTag(t, value, "grp_1_"))
	if err != nil {
		t.Fatal(err)
	}
	return forged
}
func flipTag(t *testing.T, value, prefix string) string {
	t.Helper()
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(value, prefix))
	if err != nil {
		t.Fatalf("decode group reference: %v", err)
	}
	raw[len(raw)-1] ^= 1
	return prefix + base64.RawURLEncoding.EncodeToString(raw)
}

func closeAdapterClient(t *testing.T, c *adapter.Client) {
	t.Helper()
	if err := c.Close(context.Background()); err != nil {
		t.Errorf("Close: %v", err)
	}
}

func equalBoolPointer(left, right *bool) bool {
	if left == nil || right == nil {
		return left == right
	}
	return *left == *right
}

func pageError(page adapter.DevicePage) error {
	if page.Error == nil {
		return nil
	}
	return page.Error
}
