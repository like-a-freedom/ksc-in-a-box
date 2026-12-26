package kscapiadapter_test

import (
	"context"
	"errors"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestCapabilityPolicyDefaultIsReadOnly(t *testing.T) {
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration: "gen-1",
	})
	if err != nil {
		t.Fatalf("NewCapabilityPolicy: %v", err)
	}
	ctx := context.Background()
	if err := policy.Authorize(ctx, adapter.Intent{Operation: adapter.OpListGroupRoots, TargetGeneration: "gen-1", Impact: adapter.ImpactRead}); err != nil {
		t.Fatalf("read should be allowed by default: %v", err)
	}
	if err := policy.Authorize(ctx, adapter.Intent{Operation: "devices.move", TargetGeneration: "gen-1", Impact: adapter.ImpactUpdate}); !errors.Is(err, adapter.ErrPolicyDenied) {
		t.Fatalf("update should be denied by default, got %v", err)
	}
	if err := policy.Authorize(ctx, adapter.Intent{Operation: "groups.delete", TargetGeneration: "gen-1", Impact: adapter.ImpactDestructive}); !errors.Is(err, adapter.ErrPolicyDenied) {
		t.Fatalf("destructive should be denied by default, got %v", err)
	}
	if err := policy.Authorize(ctx, adapter.Intent{Operation: adapter.OpListGroupRoots, TargetGeneration: "gen-2", Impact: adapter.ImpactRead}); !errors.Is(err, adapter.ErrPolicyDenied) {
		t.Fatalf("wrong generation should be denied, got %v", err)
	}
}

func TestCapabilityPolicySwitchesAndWildcards(t *testing.T) {
	policy, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration:  "gen-1",
		AllowedImpacts:    []adapter.Impact{adapter.ImpactRead, adapter.ImpactUpdate},
		AllowOperations:   []string{"tasks.run"},
		DenyOperations:    []string{"groups.*", "devices.delete_unassigned"},
		RequireIfMatchFor: []adapter.Impact{adapter.ImpactUpdate, adapter.ImpactDestructive},
	})
	if err != nil {
		t.Fatalf("NewCapabilityPolicy: %v", err)
	}
	ctx := context.Background()
	cases := []struct {
		name    string
		intent  adapter.Intent
		allowed bool
	}{
		{"allowed read", adapter.Intent{Operation: adapter.OpGetDevice, TargetGeneration: "gen-1", Impact: adapter.ImpactRead}, true},
		{"allowed update", adapter.Intent{Operation: "devices.move", TargetGeneration: "gen-1", Impact: adapter.ImpactUpdate}, true},
		{"explicit allow overrides impact", adapter.Intent{Operation: "tasks.run", TargetGeneration: "gen-1", Impact: adapter.ImpactExecute}, true},
		{"explicit deny beats allowed impact", adapter.Intent{Operation: "groups.update", TargetGeneration: "gen-1", Impact: adapter.ImpactUpdate}, false},
		{"unlisted execute denied", adapter.Intent{Operation: "tasks.cancel", TargetGeneration: "gen-1", Impact: adapter.ImpactExecute}, false},
		{"destructive denied", adapter.Intent{Operation: "devices.delete_unassigned", TargetGeneration: "gen-1", Impact: adapter.ImpactDestructive}, false},
		{"empty impact defaults to denied for unknown op", adapter.Intent{Operation: "tasks.unknown", TargetGeneration: "gen-1"}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := policy.Authorize(ctx, tc.intent)
			if tc.allowed && err != nil {
				t.Fatalf("expected allowed, got %v", err)
			}
			if !tc.allowed && err == nil {
				t.Fatal("expected denied, got nil")
			}
		})
	}

	if !policy.RequiresIfMatch(adapter.OperationDescriptor{Impact: adapter.ImpactUpdate, Precondition: adapter.PreconditionFingerprint}) {
		t.Fatal("expected update with fingerprint to require If-Match")
	}
	if policy.RequiresIfMatch(adapter.OperationDescriptor{Impact: adapter.ImpactUpdate, Precondition: adapter.PreconditionNone}) {
		t.Fatal("precondition=none must never require If-Match")
	}
	if policy.RequiresIfMatch(adapter.OperationDescriptor{Impact: adapter.ImpactRead, Precondition: adapter.PreconditionFingerprint}) {
		t.Fatal("read must never require If-Match")
	}
}

func TestCapabilityPolicyValidation(t *testing.T) {
	if _, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{}); err == nil {
		t.Fatal("expected error for missing target generation")
	}
	if _, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration: "gen-1",
		AllowedImpacts:   []adapter.Impact{"bogus"},
	}); err == nil {
		t.Fatal("expected error for invalid impact")
	}
	if _, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
		TargetGeneration: "gen-1",
		AllowOperations:  []string{"*"},
	}); err == nil {
		t.Fatal("expected error for bare wildcard allow pattern")
	}
}
