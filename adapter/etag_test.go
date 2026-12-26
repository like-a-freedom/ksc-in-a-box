package kscapiadapter_test

import (
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestETagNativeRevisionAndFingerprint(t *testing.T) {
	rev, err := adapter.NewNativeRevisionETag("pol", "42")
	if err != nil {
		t.Fatalf("NewNativeRevisionETag: %v", err)
	}
	if rev.HeaderValue() != `"rev:pol:42"` {
		t.Fatalf("HeaderValue() = %q, want %q", rev.HeaderValue(), `"rev:pol:42"`)
	}
	if rev.Mode() != adapter.PreconditionNativeRevision {
		t.Fatalf("Mode() = %q, want native_revision", rev.Mode())
	}
	if rev.IsZero() {
		t.Fatal("expected non-zero ETag")
	}

	parsed, err := adapter.ParseStrongETag(`"rev:pol:42"`)
	if err != nil {
		t.Fatalf("ParseStrongETag: %v", err)
	}
	if !rev.Equal(parsed) {
		t.Fatalf("expected equal ETags: %q vs %q", rev.HeaderValue(), parsed.HeaderValue())
	}

	fp1, err := adapter.NewFingerprintETag(map[string]any{"b": 2, "a": 1})
	if err != nil {
		t.Fatalf("NewFingerprintETag: %v", err)
	}
	fp2, err := adapter.NewFingerprintETag(map[string]any{"a": 1, "b": 2})
	if err != nil {
		t.Fatalf("NewFingerprintETag: %v", err)
	}
	if !fp1.Equal(fp2) {
		t.Fatalf("canonical fingerprint mismatch: %q vs %q", fp1.HeaderValue(), fp2.HeaderValue())
	}
	if fp1.Mode() != adapter.PreconditionFingerprint {
		t.Fatalf("Mode() = %q, want fingerprint", fp1.Mode())
	}
	if rev.Equal(fp1) {
		t.Fatal("native revision and fingerprint must not be equal")
	}
}

func TestParseStrongETagRejectsInvalidForms(t *testing.T) {
	invalid := []string{
		"",
		"*",
		`W/"rev:pol:42"`,
		`w/"rev:pol:42"`,
		`rev:pol:42`,
		`"rev:pol:42", "rev:pol:43"`,
		`""`,
		`"rev:pol:42" `,
		` "rev:pol:42"`,
		`"rev:pol"`,
		`"rev::42"`,
		`"rev:pol:"`,
		`"fp1:not!valid"`,
		`"unknown:abc"`,
		`"rev:pol:42` + "\n" + `"`,
		`"rev:pol:42\"x"`,
	}
	for _, raw := range invalid {
		t.Run(raw, func(t *testing.T) {
			if _, err := adapter.ParseStrongETag(raw); err == nil {
				t.Fatalf("ParseStrongETag(%q) succeeded, want error", raw)
			}
		})
	}
}

func TestNewNativeRevisionETagRejectsBadInputs(t *testing.T) {
	if _, err := adapter.NewNativeRevisionETag("", "1"); err == nil {
		t.Fatal("expected error for empty kind")
	}
	if _, err := adapter.NewNativeRevisionETag("pol", ""); err == nil {
		t.Fatal("expected error for empty revision")
	}
	if _, err := adapter.NewNativeRevisionETag("pol:x", "1"); err == nil {
		t.Fatal("expected error for colon in kind")
	}
	if _, err := adapter.NewNativeRevisionETag("pol", "1 2"); err == nil {
		t.Fatal("expected error for whitespace in revision")
	}
}
