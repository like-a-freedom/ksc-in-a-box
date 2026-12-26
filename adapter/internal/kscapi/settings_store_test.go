package kscapi

import (
	"context"
	"errors"
	"testing"
)

func TestParseJSONPointerRFC6901(t *testing.T) {
	tokens, err := ParseJSONPointer("/EnableAntivirus")
	if err != nil || len(tokens) != 1 || tokens[0] != "EnableAntivirus" {
		t.Fatalf("got %v, %v", tokens, err)
	}
	tokens, err = ParseJSONPointer("/a~1b/c~0d")
	if err != nil || len(tokens) != 2 || tokens[0] != "a/b" || tokens[1] != "c~d" {
		t.Fatalf("unescape failed: %v, %v", tokens, err)
	}
	for _, bad := range []string{"", "no-leading-slash", "/bad~2escape", "/trailing~"} {
		if _, err := ParseJSONPointer(bad); err == nil {
			t.Fatalf("ParseJSONPointer(%q) succeeded, want error", bad)
		}
	}
}

func TestApplySectionEditsPreservesSiblingsLocksSecretsAndValidatesTypes(t *testing.T) {
	initial := map[string]any{
		"EnableAntivirus": false,
		"UnknownSibling":  "keep-me",
		"SecretBlob":      map[string]any{"type": "binary", "value": "enc-keep-me"},
		"LockedByParent":  true,
		"Exclusions": map[string]any{
			AttrConcatArray: true,
			"items": []any{
				map[string]any{AttrConcatItemName: "old-rule", "path": "/old"},
				map[string]any{AttrConcatItemName: "keep-rule", "path": "/keep"},
			},
		},
	}
	parentLocks := map[string]bool{"/LockedByParent": true}

	t.Run("edits preserve siblings secrets and concat arrays", func(t *testing.T) {
		edits := []SettingEdit{
			{Section: "KLWFAPolicy", Path: "/EnableAntivirus", Op: EditSet, Value: true, Lock: LockLocked},
			{Section: "KLWFAPolicy", Path: "/Exclusions", Op: EditAppend, Value: map[string]any{AttrConcatItemName: "lab-rule", "path": "/opt/lab"}},
			{Section: "KLWFAPolicy", Path: "/Exclusions", Op: EditRemoveItem, ItemKey: "old-rule"},
		}
		plan, err := ApplySectionEdits("KLWFAPolicy", initial, parentLocks, edits, nil)
		if err != nil {
			t.Fatalf("ApplySectionEdits: %v", err)
		}
		if plan.Updated["UnknownSibling"] != "keep-me" {
			t.Fatalf("unknown sibling lost: %+v", plan.Updated)
		}
		if plan.Updated["EnableAntivirus"] != true {
			t.Fatalf("EnableAntivirus not updated: %+v", plan.Updated)
		}
		if blob, ok := plan.Updated["SecretBlob"].(map[string]any); !ok || blob["value"] != "enc-keep-me" {
			t.Fatalf("protected secret blob altered: %+v", plan.Updated["SecretBlob"])
		}
		excl := plan.Updated["Exclusions"].(map[string]any)
		if excl[AttrConcatArray] != true {
			t.Fatal("concat array metadata lost")
		}
		items := excl["items"].([]any)
		if len(items) != 2 {
			t.Fatalf("got %d exclusion items, want 2: %+v", len(items), items)
		}
		if items[0].(map[string]any)[AttrConcatItemName] != "keep-rule" || items[1].(map[string]any)[AttrConcatItemName] != "lab-rule" {
			t.Fatalf("unexpected exclusion items: %+v", items)
		}
		if plan.RecommendedMethod != MethodSsUpdate {
			t.Fatalf("RecommendedMethod = %q, want Ss_Update", plan.RecommendedMethod)
		}
	})

	t.Run("refuses type mismatch", func(t *testing.T) {
		_, err := ApplySectionEdits("KLWFAPolicy", initial, parentLocks, []SettingEdit{
			{Section: "KLWFAPolicy", Path: "/EnableAntivirus", Op: EditSet, Value: "yes"},
		}, nil)
		if err == nil {
			t.Fatal("expected error on bool->string type mismatch")
		}
	})

	t.Run("refuses absent uncatalogued path", func(t *testing.T) {
		_, err := ApplySectionEdits("KLWFAPolicy", initial, parentLocks, []SettingEdit{
			{Section: "KLWFAPolicy", Path: "/DoesNotExist", Op: EditSet, Value: true},
		}, nil)
		if err == nil {
			t.Fatal("expected error for absent uncatalogued path")
		}
	})

	t.Run("allows absent catalogued path with Ss_Replace", func(t *testing.T) {
		plan, err := ApplySectionEdits("KLWFAPolicy", initial, parentLocks, []SettingEdit{
			{Section: "KLWFAPolicy", Path: "/NewFlag", Op: EditSet, Value: true},
		}, map[string]bool{"/NewFlag": true})
		if err != nil {
			t.Fatalf("unexpected error for catalogued new path: %v", err)
		}
		if plan.RecommendedMethod != MethodSsReplace {
			t.Fatalf("RecommendedMethod = %q, want Ss_Replace", plan.RecommendedMethod)
		}
	})

	t.Run("refuses parent-locked path", func(t *testing.T) {
		_, err := ApplySectionEdits("KLWFAPolicy", initial, parentLocks, []SettingEdit{
			{Section: "KLWFAPolicy", Path: "/LockedByParent", Op: EditSet, Value: false},
		}, nil)
		if !errors.Is(err, ErrParentLocked) {
			t.Fatalf("got err=%v, want ErrParentLocked", err)
		}
	})

	t.Run("refuses contradictory inherit with lock", func(t *testing.T) {
		_, err := ApplySectionEdits("KLWFAPolicy", initial, parentLocks, []SettingEdit{
			{Section: "KLWFAPolicy", Path: "/EnableAntivirus", Op: EditInherit, Lock: LockLocked},
		}, nil)
		if err == nil {
			t.Fatal("expected error for contradictory inherit + locked")
		}
	})
}

func TestExecuteSettingsEditAlwaysReleasesOnSuccessAndFailure(t *testing.T) {
	t.Run("success uses apply async and releases", func(t *testing.T) {
		var calls []string
		ops := SettingsOps{
			Read: func(context.Context, string) (map[string]any, map[string]bool, error) {
				calls = append(calls, "read")
				return map[string]any{"Enabled": false}, nil, nil
			},
			Write: func(_ context.Context, method, _ string, _ map[string]any, _ map[string]LockState) error {
				calls = append(calls, "write:"+method)
				return nil
			},
			ApplyAsync: func(context.Context) (string, error) {
				calls = append(calls, "apply_async")
				return "42", nil
			},
			Release: func(context.Context) error {
				calls = append(calls, "release")
				return nil
			},
		}
		rev, err := ExecuteSectionEdit(context.Background(), ops, "KLWFAPolicy", []SettingEdit{
			{Section: "KLWFAPolicy", Path: "/Enabled", Op: EditSet, Value: true},
		}, nil)
		if err != nil {
			t.Fatalf("ExecuteSectionEdit: %v", err)
		}
		if rev != "42" {
			t.Fatalf("revision = %q, want 42", rev)
		}
		if len(calls) != 4 || calls[3] != "release" {
			t.Fatalf("unexpected call sequence: %v", calls)
		}
	})

	t.Run("failure still calls release", func(t *testing.T) {
		var released bool
		ops := SettingsOps{
			Read: func(context.Context, string) (map[string]any, map[string]bool, error) {
				return map[string]any{"Enabled": false}, nil, nil
			},
			Write: func(context.Context, string, string, map[string]any, map[string]LockState) error {
				return errors.New("boom")
			},
			Release: func(context.Context) error {
				released = true
				return nil
			},
		}
		if _, err := ExecuteSectionEdit(context.Background(), ops, "KLWFAPolicy", []SettingEdit{
			{Section: "KLWFAPolicy", Path: "/Enabled", Op: EditSet, Value: true},
		}, nil); err == nil {
			t.Fatal("expected error")
		}
		if !released {
			t.Fatal("Ss_Release was not called after write failure")
		}
	})
}
