package kscapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
	"time"

	ktest "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapitest"
)

func TestDeviceWriteOperationsWireFormat(t *testing.T) {
	var seenMove, seenUpdate, seenRemove, seenWol bool
	c, _ := routesClient(t, map[string]ktest.HandlerFunc{
		"Session.StartSession": sessionStartHandler(t, "sess-1"),
		"Session.EndSession": func(w http.ResponseWriter, _ *http.Request, _ ktest.Call) {
			writeRPCJSON(w, map[string]any{})
		},
		"HostGroup.MoveHostsToGroup": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			var body map[string]any
			_ = json.Unmarshal(call.Body, &body)
			if hosts, ok := body["pHostNames"].([]any); ok && len(hosts) == 2 && body["nGroup"] != nil {
				seenMove = true
				writeRPCJSON(w, map[string]any{})
				return
			}
			writeRPCJSON(w, map[string]any{"PxgError": map[string]any{"module": "KLSTD", "code": 1187}})
		},
		"HostGroup.UpdateHost": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			var body map[string]any
			_ = json.Unmarshal(call.Body, &body)
			if body["strHostName"] == "h1" && body["pInfo"] != nil {
				seenUpdate = true
				writeRPCJSON(w, map[string]any{})
				return
			}
			writeRPCJSON(w, map[string]any{"PxgError": map[string]any{"module": "KLSTD", "code": 1187}})
		},
		"HostGroup.RemoveHosts": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			var body map[string]any
			_ = json.Unmarshal(call.Body, &body)
			if hosts, ok := body["pHostNames"].([]any); ok && len(hosts) == 1 {
				seenRemove = true
				writeRPCJSON(w, map[string]any{})
				return
			}
			writeRPCJSON(w, map[string]any{"PxgError": map[string]any{"module": "KLSTD", "code": 1187}})
		},
		"WolSender.SendWolSignal": func(w http.ResponseWriter, _ *http.Request, call ktest.Call) {
			var body map[string]any
			_ = json.Unmarshal(call.Body, &body)
			if hosts, ok := body["vecHostNames"].([]any); ok && len(hosts) == 1 {
				seenWol = true
				writeRPCJSON(w, map[string]any{})
				return
			}
			writeRPCJSON(w, map[string]any{"PxgError": map[string]any{"module": "KLSTD", "code": 1186}})
		},
	}, time.Now)
	defer func() { _ = c.Close(context.Background()) }()

	budget := newBudget()
	trace := [16]byte{4, 5, 6}
	if err := c.ensureSession(t.Context(), budget, trace); err != nil {
		t.Fatalf("ensureSession: %v", err)
	}
	if err := c.MoveHostsToGroup(t.Context(), budget, trace, 42, []string{"h1", "h2"}); err != nil || !seenMove {
		t.Fatalf("MoveHostsToGroup err=%v seen=%v", err, seenMove)
	}
	if err := c.UpdateHost(t.Context(), budget, trace, "h1", map[string]any{AttrDisplayName: "Web-01"}); err != nil || !seenUpdate {
		t.Fatalf("UpdateHost err=%v seen=%v", err, seenUpdate)
	}
	if err := c.RemoveUnassignedHosts(t.Context(), budget, trace, []string{"h1"}, false); !errors.Is(err, ErrHostNotUnassigned) {
		t.Fatalf("expected ErrHostNotUnassigned when not unassigned, got %v", err)
	}
	if err := c.RemoveUnassignedHosts(t.Context(), budget, trace, []string{"h1"}, true); err != nil || !seenRemove {
		t.Fatalf("RemoveUnassignedHosts err=%v seen=%v", err, seenRemove)
	}
	if err := c.SendWolSignal(t.Context(), budget, trace, []string{"h1"}); err != nil || !seenWol {
		t.Fatalf("SendWolSignal err=%v seen=%v", err, seenWol)
	}
	if err := c.SendWolSignal(t.Context(), budget, trace, nil); err == nil {
		t.Fatal("expected error for empty WOL host list")
	}
}
