package kscapiadapter_test

import (
	"slices"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestBaselineDescriptors(t *testing.T) {
	descs := adapter.BaselineDescriptors()
	if len(descs) != 4 {
		t.Fatalf("len(BaselineDescriptors()) = %d, want 4", len(descs))
	}
	want := map[adapter.Operation]string{
		adapter.OpListGroupRoots:   "listGroupRoots",
		adapter.OpListDeviceFields: "listDeviceFields",
		adapter.OpGetDevice:        "getDevice",
		adapter.OpSearchDevices:    "searchDevices",
	}
	for _, d := range descs {
		t.Run(string(d.ID), func(t *testing.T) {
			if err := d.Validate(); err != nil {
				t.Fatalf("Validate() unexpected error: %v", err)
			}
			gotOpenAPI, ok := want[d.ID]
			if !ok {
				t.Fatalf("unexpected descriptor ID %q", d.ID)
			}
			if d.OpenAPIOperationID != gotOpenAPI {
				t.Fatalf("OpenAPIOperationID = %q, want %q", d.OpenAPIOperationID, gotOpenAPI)
			}
			if d.Impact != adapter.ImpactRead {
				t.Fatalf("Impact = %q, want read", d.Impact)
			}
			delete(want, d.ID)
		})
	}
	if len(want) != 0 {
		t.Fatalf("missing baseline descriptors: %v", want)
	}

	// Mutating returned slices must not affect the registry.
	descs[0].NativeMethods[0] = "MUTATED"
	descs[0].OpenAPIOperationID = "MUTATED"
	fresh := adapter.BaselineDescriptors()
	if fresh[0].OpenAPIOperationID == "MUTATED" || slices.Contains(fresh[0].NativeMethods, "MUTATED") {
		t.Fatal("BaselineDescriptors returned aliased mutable state")
	}
}

func TestOperationConstantsUseDottedIDs(t *testing.T) {
	cases := []struct {
		op   adapter.Operation
		want string
	}{
		{adapter.OpListGroupRoots, "groups.roots.list"},
		{adapter.OpListDeviceFields, "devices.fields.list"},
		{adapter.OpGetDevice, "devices.get"},
		{adapter.OpSearchDevices, "devices.search"},
	}
	for _, tc := range cases {
		if string(tc.op) != tc.want {
			t.Errorf("operation = %q, want %q", tc.op, tc.want)
		}
	}
}

func TestOperationDescriptorValidate(t *testing.T) {
	validWrite := func() adapter.OperationDescriptor {
		return adapter.OperationDescriptor{
			ID:                 "tasks.run",
			OpenAPIOperationID: "runTask",
			Impact:             adapter.ImpactExecute,
			Replay:             adapter.ReplayNonIdempotent,
			BlastRadius:        adapter.BlastRadiusGroupSubtree,
			Precondition:       adapter.PreconditionNativeRevision,
			Guarantee:          adapter.GuaranteeAccepted,
			Duration:           adapter.DurationKSCTask,
			Secrets:            adapter.SecretsNone,
			Evidence:           adapter.EvidenceObserved,
			NativeMethods:      []string{"Tasks.RunTask"},
		}
	}
	cases := []struct {
		name    string
		mutate  func(*adapter.OperationDescriptor)
		wantErr bool
	}{
		{"valid task launch", func(*adapter.OperationDescriptor) {}, false},
		{"missing dotted id", func(d *adapter.OperationDescriptor) { d.ID = "runtask" }, true},
		{"empty openapi id", func(d *adapter.OperationDescriptor) { d.OpenAPIOperationID = "" }, true},
		{"invalid impact", func(d *adapter.OperationDescriptor) { d.Impact = "nuke" }, true},
		{"invalid replay", func(d *adapter.OperationDescriptor) { d.Replay = "maybe" }, true},
		{"invalid blast radius", func(d *adapter.OperationDescriptor) { d.BlastRadius = "planet" }, true},
		{"invalid precondition", func(d *adapter.OperationDescriptor) { d.Precondition = "etag" }, true},
		{"invalid guarantee", func(d *adapter.OperationDescriptor) { d.Guarantee = "probably" }, true},
		{"invalid duration", func(d *adapter.OperationDescriptor) { d.Duration = "forever" }, true},
		{"async action requires max wait", func(d *adapter.OperationDescriptor) { d.Duration = adapter.DurationAsyncAction; d.MaxWait = 0 }, true},
		{"async action with max wait", func(d *adapter.OperationDescriptor) {
			d.Duration = adapter.DurationAsyncAction
			d.MaxWait = 60 * time.Second
		}, false},
		{"bounded rejects max wait", func(d *adapter.OperationDescriptor) {
			d.Duration = adapter.DurationBounded
			d.MaxWait = 10 * time.Second
		}, true},
		{"negative max targets", func(d *adapter.OperationDescriptor) { d.MaxTargets = -1 }, true},
		{"invalid secrets", func(d *adapter.OperationDescriptor) { d.Secrets = "plain" }, true},
		{"invalid evidence", func(d *adapter.OperationDescriptor) { d.Evidence = "rumor" }, true},
		{"read cannot have write-only secrets", func(d *adapter.OperationDescriptor) {
			d.Impact = adapter.ImpactRead
			d.Secrets = adapter.SecretsWriteOnly
		}, true},
		{"read cannot be non-idempotent", func(d *adapter.OperationDescriptor) {
			d.Impact = adapter.ImpactRead
			d.Replay = adapter.ReplayNonIdempotent
		}, true},
		{"clone safety empty methods ok for local discovery", func(d *adapter.OperationDescriptor) {
			d.Impact = adapter.ImpactRead
			d.Replay = adapter.ReplayIdempotent
			d.NativeMethods = nil
		}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := validWrite()
			tc.mutate(&d)
			err := d.Validate()
			if (err != nil) != tc.wantErr {
				t.Fatalf("Validate() err = %v, wantErr = %v", err, tc.wantErr)
			}
		})
	}
}
