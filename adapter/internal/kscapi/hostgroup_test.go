package kscapi

import (
	"bytes"
	"context"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func TestHostGroupFindHostsRequestAndPreAcquisitionReserve(t *testing.T) {
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "sess-1"),
		"HostGroup.FindHosts": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			var payload map[string]any
			if err := json.Unmarshal(call.Body, &payload); err != nil {
				t.Errorf("decode FindHosts request: %v", err)
				return
			}
			if got := payload["wstrFilter"]; got != "(KLHST_WKS_GROUPID = 42)" {
				t.Errorf("wstrFilter = %v, want exact group predicate", got)
			}
			if got := payload["lMaxLifeTime"]; got != float64(60) {
				t.Errorf("lMaxLifeTime = %v, want 60", got)
			}
			params, ok := payload["pParams"].(map[string]any)
			if !ok || params[ParamCurVSOnly] != true || params[ParamRowsLimit] != float64(3) {
				t.Errorf("pParams = %v, want current VS and row cap 3", payload["pParams"])
			}
			fields, ok := payload["vecFieldsToReturn"].([]any)
			if !ok || len(fields) != 5 {
				t.Errorf("vecFieldsToReturn = %T, want array", payload["vecFieldsToReturn"])
			}
			for _, required := range []string{AttrDisplayName, AttrHostName, AttrInstanceID, AttrGroupID, AttrVServerID} {
				if !containsJSONValue(fields, required) {
					t.Errorf("vecFieldsToReturn %v missing identity field %q", fields, required)
				}
			}
			writeFindHostsResult(t, w, 2, "accessor-1")
		},
	}, time.Now)
	defer closeTransport(t, c)

	result, err := c.findHosts(context.Background(), newBudget(), trace(), FindHostsRequest{
		GroupID: 42, Fields: []string{AttrDisplayName}, RowsLimit: 3, AccessorLifetimeSec: 60,
	})
	if err != nil || result.Accessor != "accessor-1" || result.Count != 2 {
		t.Fatalf("FindHosts = %+v, err=%v", result, err)
	}
	if got := countMethod(peer, "/HostGroup.FindHosts"); got != 1 {
		t.Fatalf("FindHosts RPC count = %d, want 1", got)
	}

	reserved := &Budget{MaxRPCs: 1, MaxBytes: 1024, ReserveRPCs: 1, ReserveBytes: 128}
	if _, err := c.findHosts(context.Background(), reserved, trace(), FindHostsRequest{
		GroupID: 42, RowsLimit: 3, AccessorLifetimeSec: 60,
	}); !errors.Is(err, ErrBudgetExceeded) {
		t.Fatalf("FindHosts without acquisition capacity error = %v, want ErrBudgetExceeded", err)
	}
	if got := len(peer.Calls()); got != 2 {
		t.Fatalf("RPC count after locally refused acquisition = %d, want unchanged at 2", got)
	}
}

func TestHostGroupGetItemsChunkReturnsActualCountAndOptionalFieldPresence(t *testing.T) {
	var starts []int
	c, _ := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "sess-1"),
		"ChunkAccessor.GetItemsChunk": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			var payload struct {
				Start int `json:"nStart"`
				Count int `json:"nCount"`
			}
			if err := json.Unmarshal(call.Body, &payload); err != nil {
				t.Errorf("decode chunk request: %v", err)
				return
			}
			starts = append(starts, payload.Start)
			if payload.Count != 2 {
				t.Errorf("chunk count = %d, want 2", payload.Count)
			}
			if payload.Start == 0 {
				writeChunk(t, w, 1, `{"KLHST_WKS_HOSTNAME":"host-a","KLHST_WKS_DN":"","KLHST_WKS_GROUPID":0,"KLHST_INSTANCEID":"id-a","KLVSRV_ID":0}`)
				return
			}
			writeChunk(t, w, 1, `{"KLHST_WKS_HOSTNAME":"host-b"}`)
		},
	}, time.Now)
	defer closeTransport(t, c)

	budget := newBudget()
	if err := c.ensureSession(t.Context(), budget, trace()); err != nil {
		t.Fatal(err)
	}
	first, err := c.getItemsChunk(context.Background(), budget, trace(), "accessor", 0, 2)
	if err != nil || len(first) != 1 {
		t.Fatalf("first chunk = %+v, err=%v", first, err)
	}
	row := first[0]
	if row.HostName != "host-a" || row.DisplayName == nil || *row.DisplayName != "" ||
		row.GroupID == nil || *row.GroupID != 0 || row.InstanceID == nil || *row.InstanceID != "id-a" ||
		row.VServerID == nil || *row.VServerID != 0 {
		t.Fatalf("first row lost present zero/empty values: %+v", row)
	}
	second, err := c.getItemsChunk(context.Background(), budget, trace(), "accessor", len(first), 2)
	if err != nil || len(second) != 1 {
		t.Fatalf("second chunk = %+v, err=%v", second, err)
	}
	if second[0].DisplayName != nil || second[0].GroupID != nil ||
		second[0].InstanceID != nil || second[0].VServerID != nil {
		t.Fatalf("missing fields must remain absent, row=%+v", second[0])
	}
	if len(starts) != 2 || starts[0] != 0 || starts[1] != 1 {
		t.Fatalf("chunk starts = %v, want [0 1] using ActualCount", starts)
	}
}

func TestHostGroupGetItemsChunkDoesNotReplayAfterConnectionReset(t *testing.T) {
	var chunkCalls atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case MethodStartSession:
			writeSession(t, w, "sess-1")
		case MethodEndSession:
			writeOK(t, w)
		case MethodGetItemsChunk:
			chunkCalls.Add(1)
			hijacker, ok := w.(http.Hijacker)
			if !ok {
				t.Error("TLS server response writer cannot hijack connection")
				return
			}
			conn, _, err := hijacker.Hijack()
			if err != nil {
				t.Errorf("hijack chunk connection: %v", err)
				return
			}
			if err := conn.Close(); err != nil {
				t.Errorf("reset chunk connection: %v", err)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	server.StartTLS()
	defer server.Close()

	roots := x509.NewCertPool()
	if cert := server.Certificate(); cert == nil {
		t.Fatal("test TLS certificate missing")
	} else {
		roots.AddCert(cert)
	}
	c, err := NewClient(testTransportConfig(server.URL, roots, time.Now))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	defer closeTransport(t, c)

	if err := c.ensureSession(t.Context(), newBudget(), trace()); err != nil {
		t.Fatal(err)
	}
	_, err = c.getItemsChunk(context.Background(), newBudget(), trace(), "accessor", 0, 1)
	if err == nil {
		t.Fatal("GetItemsChunk unexpectedly succeeded after connection reset")
	}
	if got := chunkCalls.Load(); got != 1 {
		t.Fatalf("GetItemsChunk attempts = %d, want exactly 1", got)
	}
}

func TestHostGroupReleaseAccessorUsesCleanupReserveAfterCancellation(t *testing.T) {
	var released atomic.Int32
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "sess-1"),
		"HostGroup.GetGroupInfoEx": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			ktest.WriteGroupInfo(t, w, call, "Managed devices")
		},
		"ChunkAccessor.Release": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			if call.Session != "sess-1" {
				t.Errorf("release session = %q, want sess-1", call.Session)
			}
			released.Add(1)
			writeOK(t, w)
		},
	}, time.Now)
	defer closeTransport(t, c)

	budget := &Budget{MaxRPCs: 3, MaxBytes: 4096, ReserveRPCs: 1, ReserveBytes: 512}
	if _, err := c.GetGroupInfo(context.Background(), budget, trace(), 1); err != nil {
		t.Fatalf("establish session: %v", err)
	}
	if budget.CanAcquire() {
		t.Fatal("test setup did not exhaust ordinary RPC allowance")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := c.releaseAccessor(ctx, budget, trace(), "accessor"); err != nil {
		t.Fatalf("ReleaseAccessor: %v", err)
	}
	if got := released.Load(); got != 1 {
		t.Fatalf("release calls = %d, want 1", got)
	}
	if got := countMethod(peer, "/ChunkAccessor.Release"); got != 1 {
		t.Fatalf("recorded release calls = %d, want 1", got)
	}
}

func containsJSONValue(values []any, expected string) bool {
	for _, value := range values {
		if value == expected {
			return true
		}
	}
	return false
}

func writeFindHostsResult(t *testing.T, w http.ResponseWriter, count int, accessor string) {
	t.Helper()
	_, err := fmt.Fprintf(w, `{"PxgRetVal":%d,"strAccessor":%q}`, count, accessor)
	if err != nil {
		t.Errorf("write FindHosts result: %v", err)
	}
}

func writeChunk(t *testing.T, w http.ResponseWriter, count int, rowJSON string) {
	t.Helper()
	_, err := fmt.Fprintf(w, `{"PxgRetVal":%d,"pChunk":{"KLCSP_ITERATOR_ARRAY":[{"type":"params","value":%s}]}}`, count, rowJSON)
	if err != nil {
		t.Errorf("write chunk result: %v", err)
	}
}

func TestAccessorRemainsBoundAcrossSessionAgeLimit(t *testing.T) {
	base := time.Now()
	now := base
	c, peer := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "original"),
		"HostGroup.FindHosts":  func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) { writeFindHostsResult(t, w, 1, "handle") },
		"ChunkAccessor.GetItemsChunk": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			writeChunk(t, w, 1, `{"KLHST_WKS_HOSTNAME":"host"}`)
		},
		"ChunkAccessor.Release": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) { writeOK(t, w) },
	}, func() time.Time { return now })
	defer closeTransport(t, c)
	b := newBudget()
	result, err := c.findHosts(t.Context(), b, trace(), FindHostsRequest{GroupID: 1, RowsLimit: 2, AccessorLifetimeSec: 60})
	if err != nil {
		t.Fatal(err)
	}
	now = base.Add(c.cfg.MaxSessionAge)
	if _, err := c.getItemsChunk(t.Context(), b, trace(), result.Accessor, 0, 1); err != nil {
		t.Fatal(err)
	}
	if err := c.releaseAccessor(t.Context(), b, trace(), result.Accessor); err != nil {
		t.Fatal(err)
	}
	if countStartSessions(peer) != 1 || countEndSessions(peer) != 0 {
		t.Error("session rotated while an accessor was active")
	}
}

func TestGroupIdentityMustMatchRequest(t *testing.T) {
	c, _ := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "session"),
		"HostGroup.GetGroupInfoEx": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			if _, err := w.Write([]byte(`{"PxgRetVal":{"id":7,"name":"Other"}}`)); err != nil {
				t.Errorf("write group info: %v", err)
			}
		},
	}, time.Now)
	defer closeTransport(t, c)
	if _, err := c.GetGroupInfo(t.Context(), newBudget(), trace(), 3); !errors.Is(err, ErrMalformedResponse) {
		t.Errorf("mismatched group returned %v", err)
	}
}

func TestChunkCountAndStructure(t *testing.T) {
	const row = `{"type":"params","value":{"KLHST_WKS_DN":"example"}}`
	for _, tc := range []struct {
		name, raw string
		count     int
		ok        bool
	}{
		{name: "empty", raw: `[]`, ok: true},
		{name: "short", raw: `[` + row + `]`, count: 1, ok: true},
		{name: "null", raw: `null`},
		{name: "missing", raw: `[]`, count: 1},
		{name: "extra", raw: `[` + row + `,` + row + `]`, count: 1},
		{name: "unexpected wrapper", raw: `[{"type":"params","value":null}]`, count: 1},
		{name: "bare", raw: `[{"KLHST_WKS_DN":"name"}]`, count: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := routesClient(t, map[string]ktest.HandlerFunc{
				"ChunkAccessor.GetItemsChunk": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
					if _, err := fmt.Fprintf(w, `{"PxgRetVal":%d,"pChunk":{"KLCSP_ITERATOR_ARRAY":%s}}`, tc.count, tc.raw); err != nil {
						t.Errorf("respond: %v", err)
					}
				},
			}, time.Now)
			defer closeTransport(t, c)
			rows, err := c.getItemsChunk(t.Context(), newBudget(), trace(), "accessor", 0, 2)
			if tc.ok && (err != nil || len(rows) != tc.count) || !tc.ok && !errors.Is(err, ErrMalformedResponse) {
				t.Errorf("rows=%d err=%v", len(rows), err)
			}
		})
	}
}

func TestExpiredSearchReleasesOnlyInOriginalSession(t *testing.T) {
	for _, expiredMethod := range []string{"HostGroup.FindHosts", "ChunkAccessor.GetItemsChunk"} {
		t.Run(expiredMethod, func(t *testing.T) {
			expire := func(w http.ResponseWriter) {
				w.Header().Set("WWW-Authenticate", `KSCBasic realm="KSC"`)
				w.WriteHeader(http.StatusUnauthorized)
			}
			client, peer := routesClient(t, map[string]ktest.HandlerFunc{
				"Session.StartSession": sessionStartHandler(t, "original"),
				"HostGroup.FindHosts": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
					if expiredMethod == "HostGroup.FindHosts" {
						expire(w)
					}
					writeFindHostsResult(t, w, 1, "owned")
				},
				"ChunkAccessor.GetItemsChunk": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) { expire(w) },
				"ChunkAccessor.Release": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
					if call.Session != "original" {
						t.Error("release did not carry the original session")
					}
					writeOK(t, w)
				},
				"HostGroup.GroupIdGroups": groupIDHandler(t),
			}, time.Now)
			defer closeTransport(t, client)
			_, err := client.SearchHosts(t.Context(), newBudget(), trace(), FindHostsRequest{GroupID: 1, RowsLimit: 2, AccessorLifetimeSec: 60})
			if authKind(err) != AuthSessionExpired || countStartSessions(peer) != 1 || countMethod(peer, "/ChunkAccessor.Release") != 1 {
				t.Fatalf("unexpected expiry recovery: %v", err)
			}
			if _, err := client.GroupIdGroups(t.Context(), newBudget(), trace()); err != nil || countStartSessions(peer) != 2 {
				t.Errorf("next operation reused an expired session: %v", err)
			}
		})
	}
}

func TestMalformedNativeResultsFailTheCorrespondingSpan(t *testing.T) {
	for _, tc := range []struct {
		method, body string
	}{
		{method: "HostGroup.GroupIdGroups", body: `{"PxgRetVal":-1}`},
		{method: "HostGroup.GetGroupInfoEx", body: `{"PxgRetVal":{"id":8,"name":"different"}}`},
		{method: "HostGroup.FindHosts", body: `{"PxgRetVal":1,"strAccessor":""}`},
		{method: "ChunkAccessor.GetItemsChunk", body: `{"PxgRetVal":1,"pChunk":{"KLCSP_ITERATOR_ARRAY":[]}}`},
		{method: "ChunkAccessor.Release", body: `{"pxgerror":{"code":1186}}`},
		{method: "Session.EndSession", body: `{"unexpected":false}`},
	} {
		t.Run(tc.method, func(t *testing.T) {
			routes := map[string]ktest.HandlerFunc{
				"Session.StartSession": sessionStartHandler(t, "session"),
				"HostGroup.FindHosts": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
					writeFindHostsResult(t, w, 1, "handle")
				},
				"ChunkAccessor.GetItemsChunk": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
					writeChunk(t, w, 1, `{}`)
				},
				"ChunkAccessor.Release": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) { writeOK(t, w) },
			}
			routes[tc.method] = func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
				if _, err := io.WriteString(w, tc.body); err != nil {
					t.Errorf("write reply: %v", err)
				}
			}
			c, _ := routesClient(t, routes, time.Now)
			defer closeTransport(t, c)
			var logs bytes.Buffer
			ctx, span := telemetry.Start(t.Context(), slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug})))
			budget := newBudget()
			var err error
			switch tc.method {
			case "HostGroup.GroupIdGroups":
				_, err = c.GroupIdGroups(ctx, budget, span.ID)
			case "HostGroup.GetGroupInfoEx":
				_, err = c.GetGroupInfo(ctx, budget, span.ID, 7)
			case "Session.EndSession":
				if err := c.ensureSession(ctx, budget, span.ID); err != nil {
					t.Fatal(err)
				}
				err = c.Close(ctx)
			default:
				var found HostSearchResult
				found, err = c.SearchHosts(ctx, budget, span.ID, FindHostsRequest{GroupID: 7, RowsLimit: 2, AccessorLifetimeSec: 60})
				if tc.method == "ChunkAccessor.Release" {
					err = found.CleanupErr
				}
			}
			var failure *TransportError
			if !errors.Is(err, ErrMalformedResponse) || !errors.As(err, &failure) || failure.Phase != "decode" || failure.HTTPStatus != 200 {
				t.Errorf("missing native decoding evidence: %v", err)
			}
			seen := 0
			for line := range strings.Lines(logs.String()) {
				var event struct{ Method, Outcome, Phase string }
				if err := json.Unmarshal([]byte(line), &event); err != nil {
					t.Fatal(err)
				}
				if event.Method == tc.method {
					seen++
					if event.Outcome != "failed" || event.Phase != "decode" {
						t.Errorf("malformed result reported as %+v", event)
					}
				}
			}
			if seen != 1 {
				t.Errorf("attempt records=%d", seen)
			}
		})
	}
}
