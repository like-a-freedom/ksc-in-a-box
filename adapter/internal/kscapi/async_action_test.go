package kscapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestAsyncActionRunnerPollsUntilFinalizedOnSameConnection(t *testing.T) {
	var polls atomic.Int32
	var remoteAddrs [2]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != MethodCheckActionState {
			t.Errorf("unexpected path %q", r.URL.Path)
			http.Error(w, "bad path", http.StatusNotFound)
			return
		}
		var reqBody map[string]string
		if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
			t.Errorf("decode CheckActionState request: %v", err)
			http.Error(w, "bad json", http.StatusBadRequest)
			return
		}
		if reqBody["wstrActionGuid"] != "act-123" {
			t.Errorf("expected wstrActionGuid=%q, got %+v", "act-123", reqBody)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"PxgError": map[string]any{"module": "KLSTD", "code": 1187, "subcode": 0, "message": `Bad parameter "wstrActionGuid"`},
			})
			return
		}
		n := polls.Add(1)
		if n <= 2 {
			remoteAddrs[n-1] = r.RemoteAddr
		}
		w.Header().Set("Content-Type", "application/json")
		if n == 1 {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"bFinalized":         false,
				"bSuccededFinalized": false,
				"lStateCode":         0,
				"pStateData":         nil,
				"lNextCheckDelay":    10,
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"bFinalized":         true,
			"bSuccededFinalized": true,
			"lStateCode":         1,
			"pStateData":         map[string]any{"KLEXTAUD_OBJ_REVISION": 42},
			"lNextCheckDelay":    0,
		})
	}))
	defer srv.Close()

	runner := NewAsyncActionRunner(AsyncActionConfig{
		Endpoint:       srv.URL,
		HTTPClient:     srv.Client(),
		CleanupTimeout: 500 * time.Millisecond,
	})
	defer runner.Close()

	res, err := runner.Poll(context.Background(), "session-1", "act-123", nil)
	if err != nil {
		t.Fatalf("Poll: %v", err)
	}
	if res.Outcome != ActionSucceeded {
		t.Fatalf("Outcome = %q, want succeeded", res.Outcome)
	}
	if polls.Load() != 2 {
		t.Fatalf("polls = %d, want 2", polls.Load())
	}
	if remoteAddrs[0] == "" || remoteAddrs[0] != remoteAddrs[1] {
		t.Fatalf("expected same TCP connection across polls, got %q vs %q", remoteAddrs[0], remoteAddrs[1])
	}
	if len(res.StateData) == 0 {
		t.Fatal("expected finalized pStateData")
	}
}

func TestAsyncActionRunnerHandlesEarlyPollNoAccessAndCancelOnDeadline(t *testing.T) {
	t.Run("no access stops immediately", func(t *testing.T) {
		var polls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			polls.Add(1)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"PxgError": map[string]any{"module": "KLSTD", "code": 1184, "subcode": 0},
			})
		}))
		defer srv.Close()

		runner := NewAsyncActionRunner(AsyncActionConfig{Endpoint: srv.URL, HTTPClient: srv.Client(), CleanupTimeout: 200 * time.Millisecond})
		defer runner.Close()
		res, err := runner.Poll(context.Background(), "s1", "a1", nil)
		if err == nil || res.Outcome != ActionUnknown {
			t.Fatalf("got res=%+v err=%v, want unknown + error", res, err)
		}
		if polls.Load() != 1 {
			t.Fatalf("polls = %d, want 1", polls.Load())
		}
	})

	t.Run("deadline triggers cancel and reports confirmed_cancelled", func(t *testing.T) {
		var canceled atomic.Bool
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"bFinalized":      false,
				"lNextCheckDelay": 200,
			})
		}))
		defer srv.Close()

		runner := NewAsyncActionRunner(AsyncActionConfig{Endpoint: srv.URL, HTTPClient: srv.Client(), CleanupTimeout: 200 * time.Millisecond})
		defer runner.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
		defer cancel()
		res, err := runner.Poll(ctx, "s1", "a2", func(context.Context) (bool, error) {
			canceled.Store(true)
			return true, nil
		})
		if err != nil {
			t.Fatalf("unexpected error on confirmed cancel: %v", err)
		}
		if !canceled.Load() || res.Outcome != ActionConfirmedCancelled {
			t.Fatalf("got canceled=%v outcome=%q, want true + confirmed_cancelled", canceled.Load(), res.Outcome)
		}
	})

	t.Run("deadline without cancel callback reports unknown and retires runner", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"bFinalized":      false,
				"lNextCheckDelay": 200,
			})
		}))
		defer srv.Close()

		runner := NewAsyncActionRunner(AsyncActionConfig{Endpoint: srv.URL, HTTPClient: srv.Client(), CleanupTimeout: 100 * time.Millisecond})
		defer runner.Close()
		ctx, cancel := context.WithTimeout(context.Background(), 25*time.Millisecond)
		defer cancel()
		res, err := runner.Poll(ctx, "s1", "a3", nil)
		if err == nil || res.Outcome != ActionUnknown {
			t.Fatalf("got res=%+v err=%v, want unknown + error", res, err)
		}
		if !runner.Retired() {
			t.Fatal("expected runner connection to be retired after uncertain deadline")
		}
	})

	t.Run("finalized failure preserves pStateData", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"bFinalized":         true,
				"bSuccededFinalized": false,
				"lStateCode":         0,
				"pStateData": map[string]any{
					"GNRL_EA_DESCRIPTION": "Directory not empty",
				},
				"lNextCheckDelay": 0,
			})
		}))
		defer srv.Close()

		runner := NewAsyncActionRunner(AsyncActionConfig{Endpoint: srv.URL, HTTPClient: srv.Client(), CleanupTimeout: 100 * time.Millisecond})
		defer runner.Close()
		res, err := runner.Poll(context.Background(), "s1", "a4", nil)
		if err != nil {
			t.Fatalf("unexpected error on finalized failure: %v", err)
		}
		if res.Outcome != ActionFailed {
			t.Fatalf("Outcome = %q, want failed", res.Outcome)
		}
		if len(res.StateData) == 0 {
			t.Fatal("expected pStateData on finalized failure")
		}
	})
}
