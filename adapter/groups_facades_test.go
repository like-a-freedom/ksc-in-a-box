package kscapiadapter

import (
	"context"
	"testing"
)

func TestGroupsDescriptorsValidityUniquenessAndReadOnlyPolicy(t *testing.T) {
	baseline := BaselineDescriptors()
	w1 := CoreDescriptors()
	if len(w1) != 9 {
		t.Fatalf("expected 9 core descriptors, got %d", len(w1))
	}
	seenID := make(map[Operation]bool, len(baseline)+len(w1))
	seenOAPI := make(map[string]bool, len(baseline)+len(w1))
	for _, d := range append(baseline, w1...) {
		if err := d.Validate(); err != nil {
			t.Fatalf("descriptor %s invalid: %v", d.ID, err)
		}
		if seenID[d.ID] {
			t.Fatalf("duplicate descriptor ID %q", d.ID)
		}
		if seenOAPI[d.OpenAPIOperationID] {
			t.Fatalf("duplicate OpenAPI operationId %q", d.OpenAPIOperationID)
		}
		seenID[d.ID] = true
		seenOAPI[d.OpenAPIOperationID] = true
	}

	// Default read-only policy denies every core mutating operation.
	policy, err := NewCapabilityPolicy(CapabilityPolicyConfig{TargetGeneration: "gen-1"})
	if err != nil {
		t.Fatalf("NewCapabilityPolicy: %v", err)
	}
	for _, d := range w1 {
		intent := Intent{Operation: d.ID, Impact: d.Impact, TargetGeneration: "gen-1", TargetCount: 1}
		err := policy.Authorize(context.Background(), intent)
		if d.Impact == ImpactRead && err != nil {
			t.Fatalf("read-only policy unexpectedly denied read %s: %v", d.ID, err)
		}
		if d.Impact != ImpactRead && err == nil {
			t.Fatalf("read-only policy unexpectedly allowed write %s", d.ID)
		}
	}

	// Mutating returned slice must not mutate registry.
	w1[0].NativeMethods[0] = "MUTATED"
	if CoreDescriptors()[0].NativeMethods[0] == "MUTATED" {
		t.Fatal("CoreDescriptors did not deep-copy NativeMethods")
	}
}

func TestGroupsFingerprintETagsDeterministicAndSensitive(t *testing.T) {
	g1, err := GroupFingerprintETag(0, "Servers")
	if err != nil {
		t.Fatalf("GroupFingerprintETag: %v", err)
	}
	g2, err := GroupFingerprintETag(0, "Servers")
	if err != nil || !g1.Equal(g2) {
		t.Fatalf("expected deterministic group ETag: %v vs %v (err=%v)", g1, g2, err)
	}
	g3, err := GroupFingerprintETag(0, "Servers-2")
	if err != nil || g1.Equal(g3) {
		t.Fatalf("expected distinct ETag on rename: %v vs %v (err=%v)", g1, g3, err)
	}
	if g1.Mode() != PreconditionFingerprint {
		t.Fatalf("expected fingerprint mode, got %q", g1.Mode())
	}

	d1, err := DeviceFingerprintETag(1, "agent-1")
	if err != nil {
		t.Fatalf("DeviceFingerprintETag: %v", err)
	}
	d2, err := DeviceFingerprintETag(2, "agent-1")
	if err != nil || d1.Equal(d2) {
		t.Fatalf("expected distinct device ETag on group change: %v vs %v (err=%v)", d1, d2, err)
	}
}
