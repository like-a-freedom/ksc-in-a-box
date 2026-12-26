package kscapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"sync/atomic"
	"testing"
	"time"

	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func writeRPCJSON(w http.ResponseWriter, body any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(body)
}

func TestGroupCRUDAndConflictWireFormat(t *testing.T) {
	var updateSawNGroup atomic.Bool
	var removeSawFlags atomic.Int32
	var released atomic.Bool
	var polls atomic.Int32

	c, _ := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "sess-1"),
		"Session.EndSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			writeRPCJSON(w, map[string]any{})
		},
		"HostGroup.AddGroup": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			var body map[string]any
			_ = json.Unmarshal(call.Body, &body)
			pInfo, _ := body["pInfo"].(map[string]any)
			if pInfo["name"] == "" || pInfo["parentId"] == nil {
				writeRPCJSON(w, map[string]any{"PxgError": map[string]any{"module": "KLSTD", "code": 1187}})
				return
			}
			writeRPCJSON(w, map[string]any{"PxgRetVal": 42})
		},
		"HostGroup.GetGroupInfoEx": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			writeRPCJSON(w, map[string]any{
				"PxgRetVal": map[string]any{
					"id":                42,
					"parentId":          0,
					"name":              "grp-a",
					"creationDate":      map[string]any{"type": "datetime", "value": "2026-12-26T05:00:00Z"},
					"lastUpdate":        map[string]any{"type": "datetime", "value": "2026-12-26T05:01:00Z"},
					"KLGRP_CHLDGRP_CNT": 1,
					"KLGRP_CHLDHST_CNT": 2,
				},
			})
		},
		"HostGroup.UpdateGroup": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			var body map[string]any
			_ = json.Unmarshal(call.Body, &body)
			if v, ok := body["nGroup"].(float64); ok && int(v) == 42 {
				updateSawNGroup.Store(true)
				writeRPCJSON(w, map[string]any{})
				return
			}
			writeRPCJSON(w, map[string]any{"PxgError": map[string]any{"module": "KLSTD", "code": 1193}})
		},
		"HostGroup.FindGroups": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			writeRPCJSON(w, map[string]any{"PxgRetVal": 1, "strAccessor": "acc-g1"})
		},
		"ChunkAccessor.GetItemsChunk": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			writeRPCJSON(w, map[string]any{
				"PxgRetVal": 1,
				"pChunk": map[string]any{
					"KLCSP_ITERATOR_ARRAY": []any{
						map[string]any{
							"type": "params",
							"value": map[string]any{
								"id":                42,
								"parentId":          0,
								"name":              "grp-a",
								"creationDate":      map[string]any{"type": "datetime", "value": "2026-12-26T05:00:00Z"},
								"lastUpdate":        map[string]any{"type": "datetime", "value": "2026-12-26T05:01:00Z"},
								"KLGRP_CHLDGRP_CNT": 0,
								"KLGRP_CHLDHST_CNT": 0,
							},
						},
					},
				},
			})
		},
		"ChunkAccessor.Release": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			released.Store(true)
			writeRPCJSON(w, map[string]any{})
		},
		"HostGroup.RemoveGroup": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			var body map[string]any
			_ = json.Unmarshal(call.Body, &body)
			if _, ok := body["nGroup"]; !ok {
				writeRPCJSON(w, map[string]any{"PxgError": map[string]any{"module": "KLSTD", "code": 1187}})
				return
			}
			if fl, ok := body["nFlags"].(float64); ok {
				removeSawFlags.Store(int32(fl))
			}
			writeRPCJSON(w, map[string]any{"strActionGuid": "ag-rm-1"})
		},
		"AsyncActionStateChecker.CheckActionState": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			var body map[string]any
			_ = json.Unmarshal(call.Body, &body)
			if body["wstrActionGuid"] != "ag-rm-1" {
				writeRPCJSON(w, map[string]any{"PxgError": map[string]any{"module": "KLSTD", "code": 1187}})
				return
			}
			if polls.Add(1) == 1 {
				writeRPCJSON(w, map[string]any{
					"bFinalized":         true,
					"bSuccededFinalized": false,
					"lStateCode":         0,
					"pStateData": map[string]any{
						"KLBLAG_ERROR_INFO": map[string]any{
							"type": "params",
							"value": map[string]any{
								"KLBLAG_ERROR_MODULE": "KLSTD",
								"KLBLAG_ERROR_CODE":   1219,
							},
						},
					},
				})
				return
			}
			writeRPCJSON(w, map[string]any{
				"bFinalized":         true,
				"bSuccededFinalized": true,
				"lStateCode":         1,
				"pStateData":         nil,
			})
		},
	}, time.Now)
	defer func() { _ = c.Close(context.Background()) }()

	budget := &Budget{MaxRPCs: 20, MaxBytes: 1 << 20, ReserveRPCs: 2, ReserveBytes: 4096}
	trace := [16]byte{1, 2, 3}
	if err := c.ensureSession(t.Context(), budget, trace); err != nil {
		t.Fatalf("ensureSession: %v", err)
	}
	id, err := c.AddGroup(t.Context(), budget, trace, 0, "grp-a")
	if err != nil || id != 42 {
		t.Fatalf("AddGroup got id=%d err=%v, want 42, nil", id, err)
	}
	det, err := c.GetGroupDetails(t.Context(), budget, trace, 42)
	if err != nil || det.ID != 42 || det.ParentID != 0 || det.Name != "grp-a" || det.ChildGroupCount == nil || *det.ChildGroupCount != 1 || det.ChildHostCount == nil || *det.ChildHostCount != 2 {
		t.Fatalf("GetGroupDetails got %+v err=%v", det, err)
	}
	if err := c.UpdateGroup(t.Context(), budget, trace, 42, "grp-a-ren"); err != nil || !updateSawNGroup.Load() {
		t.Fatalf("UpdateGroup err=%v sawNGroup=%v", err, updateSawNGroup.Load())
	}
	children, err := c.FindChildGroups(t.Context(), budget, trace, 0, 10, 60)
	if err != nil || len(children.Rows) != 1 || !children.Exhausted || !released.Load() {
		t.Fatalf("FindChildGroups got %+v err=%v released=%v", children, err, released.Load())
	}

	runner := NewAsyncActionRunner(AsyncActionConfig{
		Endpoint:       c.endpoint,
		HTTPClient:     c.httpClient,
		CleanupTimeout: time.Second,
	})
	defer runner.Close()
	err = c.RemoveGroup(t.Context(), budget, trace, runner, 42)
	if !errors.Is(err, ErrGroupNotEmpty) || removeSawFlags.Load() != 1 {
		t.Fatalf("RemoveGroup non-empty got err=%v flags=%d, want ErrGroupNotEmpty and flags=1", err, removeSawFlags.Load())
	}
	if err := c.RemoveGroup(t.Context(), budget, trace, runner, 42); err != nil {
		t.Fatalf("RemoveGroup empty got err=%v, want nil", err)
	}
}
