package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/config"
)

func TestLoadServiceRejectsUnsafeRotation(t *testing.T) {
	for _, tc := range []struct{ name, dest, source, value string }{
		{name: "short token", dest: "operator.token", value: "short"},
		{name: "zero token", dest: "operator.token", value: strings.Repeat("A", 43)},
		{name: "zero reference key", dest: "reference.key", value: strings.Repeat("A", 43)},
		{name: "token reused as reference key", dest: "reference.key", source: "operator.token"},
		{name: "token reused as password", dest: "ksc-password", source: "operator.token"},
		{name: "reference key reused as password", dest: "ksc-password", source: "reference.key"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			password := filepath.Join(dir, "input")
			if err := os.WriteFile(password, []byte("reader-password"), 0600); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(dir, "adapter")
			if err := runInit(t.Context(), []string{"--dir", target, "--endpoint", "https://localhost:13299", "--account", "reader", "--password-file", password}, io.Discard); err != nil {
				t.Fatal(err)
			}
			cfg, err := config.Load(t.Context(), filepath.Join(target, "config.json"))
			if err != nil {
				t.Fatal(err)
			}
			value := []byte(tc.value)
			if tc.source != "" {
				value, err = os.ReadFile(filepath.Join(target, tc.source))
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(target, tc.dest), append(value, '\n'), 0600); err != nil {
				t.Fatal(err)
			}
			client, token, _, err := loadService(t.Context(), cfg, cfg.Limits.Effective().Client)
			if client != nil {
				if closeErr := client.Close(t.Context()); closeErr != nil {
					t.Error(closeErr)
				}
			}
			if err == nil || client != nil || token != "" {
				t.Fatal("unsafe credentials accepted")
			}
		})
	}
}

func TestAuthorizeServiceIntentValidatesSortOrder(t *testing.T) {
	ref, err := adapter.ParseGroupRef("grp_1_WyJtYW5hZ2VkIl0AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name  string
		order string
		want  bool
	}{
		{name: "asc", order: "asc", want: true},
		{name: "desc", order: "desc", want: true},
		{name: "empty", order: "", want: false},
		{name: "invalid", order: "sideways", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := authorizeServiceIntent("gen-1", adapter.Intent{
				Operation:        adapter.OpSearchDevices,
				TargetGeneration: "gen-1",
				RequestedGroup:   &ref,
				Fields:           []adapter.DeviceField{adapter.DisplayName},
				Sort:             []adapter.DeviceSort{{Field: adapter.DisplayName, Order: tc.order}},
			})
			if (err == nil) != tc.want {
				t.Fatalf("authorizeServiceIntent(order=%q) err=%v, wantOK=%v", tc.order, err, tc.want)
			}
		})
	}
}

func TestAuthorizeServiceIntentAllowsRegisteredReadsAndBlocksWrites(t *testing.T) {
	for _, op := range []adapter.Operation{adapter.OpListPackages, adapter.OpGetAssignUasAutomatically, adapter.OpGetDBSize} {
		if err := authorizeServiceIntent("gen-1", adapter.Intent{Operation: op, Impact: adapter.ImpactRead, TargetGeneration: "gen-1"}); err != nil {
			t.Errorf("read op %s rejected: %v", op, err)
		}
	}
	for _, tc := range []struct {
		op     adapter.Operation
		impact adapter.Impact
	}{
		{adapter.OpSetAssignUasAutomatically, adapter.ImpactUpdate},
		{adapter.OpDeletePolicy, adapter.ImpactDestructive},
		{adapter.OpRunTask, adapter.ImpactExecute},
	} {
		if err := authorizeServiceIntent("gen-1", adapter.Intent{Operation: tc.op, Impact: tc.impact, TargetGeneration: "gen-1"}); err == nil {
			t.Errorf("mutating op %s allowed under read-only service policy", tc.op)
		}
	}
}
