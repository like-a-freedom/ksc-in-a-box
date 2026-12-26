package kscapiadapter_test

import (
	"encoding/json"
	"strings"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestWriteOutcomeJSONOmitsAbsentFieldsAndNeverEmitsNull(t *testing.T) {
	outcome := adapter.BulkWriteOutcome{
		Operation: "devices.move",
		Outcome:   adapter.OutcomePartiallySucceeded,
		Guarantee: adapter.GuaranteePersisted,
		Race:      "possible",
		Targets: []adapter.TargetOutcome{
			{Ref: "dev_1_a", Outcome: adapter.OutcomeSucceeded, ETag: `"fp1:abc"`},
			{
				Ref:       "dev_1_b",
				Outcome:   adapter.OutcomeUnknown,
				Recovery:  "reconcile",
				Reconcile: &adapter.ReconcileHint{Method: "GET", Href: "/v1/devices/dev_1_b"},
			},
		},
		Counts: adapter.OutcomeCounts{Succeeded: 1, Failed: 0, Unknown: 1},
	}
	raw, err := json.Marshal(outcome)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	text := string(raw)
	if strings.Contains(text, ":null") {
		t.Fatalf("write outcome emitted JSON null: %s", text)
	}
	if !strings.Contains(text, `"outcome":"partially_succeeded"`) {
		t.Fatalf("missing outcome in %s", text)
	}
}

func TestAuditEventCloneCopiesTargetRefs(t *testing.T) {
	ev := adapter.AuditEvent{
		RequestID:      "req_0123456789abcdef",
		TraceID:        "0123456789abcdef0123456789abcdef",
		OperationID:    "devices.move",
		Impact:         adapter.ImpactUpdate,
		KSCAccount:     "lab-writer",
		CallerIdentity: "mcp-agent",
		TargetRefs:     []string{"dev_1_secret_target"},
		Outcome:        adapter.OutcomeSucceeded,
		Guarantee:      adapter.GuaranteePersisted,
		HTTPStatus:     200,
	}
	cloned := ev.Clone()
	ev.TargetRefs[0] = "MUTATED"
	if cloned.TargetRefs[0] != "dev_1_secret_target" {
		t.Fatal("AuditEvent.Clone did not copy TargetRefs")
	}
}
