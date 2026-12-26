package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestWriteOutcomeRenderAndUnknownProblem(t *testing.T) {
	t.Run("201 created sets Location and ETag with no nulls", func(t *testing.T) {
		rec := httptest.NewRecorder()
		payload := adapter.WriteOutcome[map[string]string]{
			Operation: "groups.create",
			Outcome:   adapter.OutcomeSucceeded,
			Guarantee: adapter.GuaranteePersisted,
			ETag:      `"rev:grp:7"`,
		}
		if err := renderWriteOutcome(rec, http.StatusCreated, `"rev:grp:7"`, "/v1/groups/grp_1_x", payload); err != nil {
			t.Fatalf("renderWriteOutcome: %v", err)
		}
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201", rec.Code)
		}
		if rec.Header().Get("Location") != "/v1/groups/grp_1_x" || rec.Header().Get("ETag") != `"rev:grp:7"` {
			t.Fatalf("unexpected headers: %+v", rec.Header())
		}
		if strings.Contains(rec.Body.String(), ":null") {
			t.Fatalf("response contained JSON null: %s", rec.Body.String())
		}
	})

	t.Run("202 accepted sets Location and Retry-After", func(t *testing.T) {
		rec := httptest.NewRecorder()
		acc := adapter.AcceptedOperation{
			Operation:  "tasks.run",
			Outcome:    adapter.OutcomeAccepted,
			Guarantee:  adapter.GuaranteeAccepted,
			Location:   "/v1/tasks/tsk_1_abc",
			RetryAfter: 5 * time.Second,
		}
		if err := renderAccepted(rec, acc); err != nil {
			t.Fatalf("renderAccepted: %v", err)
		}
		if rec.Code != http.StatusAccepted || rec.Header().Get("Location") != acc.Location || rec.Header().Get("Retry-After") != "5" {
			t.Fatalf("unexpected 202 response: code=%d headers=%+v", rec.Code, rec.Header())
		}
	})

	t.Run("unknown write outcome renders 504 problem never 200", func(t *testing.T) {
		rec := httptest.NewRecorder()
		hint := &adapter.ReconcileHint{Method: "GET", Href: "/v1/devices/dev_1_a"}
		WriteOutcomeProblem(rec, http.StatusGatewayTimeout, "outcome_unknown", "Write outcome is unknown", "req_1", adapter.OutcomeUnknown, "reconcile", hint, nil)
		if rec.Code != http.StatusGatewayTimeout {
			t.Fatalf("status = %d, want 504", rec.Code)
		}
		if rec.Header().Get("Content-Type") != "application/problem+json" {
			t.Fatalf("Content-Type = %q, want application/problem+json", rec.Header().Get("Content-Type"))
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("invalid JSON: %v", err)
		}
		if body["outcome"] != "unknown" || body["recovery"] != "reconcile" {
			t.Fatalf("unexpected problem body: %+v", body)
		}
	})
}
