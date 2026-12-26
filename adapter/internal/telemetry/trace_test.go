package telemetry

import (
	"context"
	"testing"
)

func TestOperationOwnsTraceThroughDetachedCleanup(t *testing.T) {
	ctx, parent := Start(t.Context(), nil)
	operation, owner := Operation(ctx)
	if owner != parent || From(context.WithoutCancel(operation)) != owner {
		t.Fatal("lost the original request trace")
	}
	if _, next := Operation(ctx); next == owner || next.RequestID == owner.RequestID || next.TraceID() == owner.TraceID() {
		t.Fatal("another operation adopted an in-use request trace")
	}
	owner.Record(operation, Attempt{Cleanup: true, Failed: true})
	owner.Record(operation, Attempt{Cleanup: true})
	if owner.RPCs != 2 || owner.Cleanup != "unconfirmed" {
		t.Error("later cleanup erased an earlier unconfirmed result")
	}
}

func TestTraceWriteMetadataStoresOnlyNonInventoryFields(t *testing.T) {
	_, trace := Start(t.Context(), nil)
	trace.SetWriteMeta("update", "persisted", "fingerprint", "succeeded", 3)
	if trace.Impact != "update" || trace.Guarantee != "persisted" || trace.PreconditionMode != "fingerprint" || trace.Outcome != "succeeded" || trace.TargetCount != 3 {
		t.Fatalf("unexpected write metadata: %+v", trace)
	}
}
