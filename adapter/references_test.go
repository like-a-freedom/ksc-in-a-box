package kscapiadapter

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestReferenceCodecDeterminismAndTamperRejection(t *testing.T) {
	raw := bytes.Repeat([]byte{0x42}, 32)
	key, err := NewReferenceKey(raw)
	if err != nil {
		t.Fatalf("NewReferenceKey: %v", err)
	}
	raw[0] = 0x00 // mutating caller slice must not affect key

	ref1, err := encodeGroupRootRef(key, "gen-1", RoleUnassigned)
	if err != nil {
		t.Fatalf("encodeGroupRootRef: %v", err)
	}
	ref2, err := encodeGroupRootRef(key, "gen-1", RoleUnassigned)
	if err != nil || ref1.String() != ref2.String() {
		t.Fatalf("expected deterministic ref, got %q vs %q (%v)", ref1, ref2, err)
	}
	if !strings.HasPrefix(ref1.String(), "grp_1_") {
		t.Fatalf("missing grp_1_ prefix: %q", ref1)
	}
	if _, err := ParseDeviceRef(ref1.String()); err == nil {
		t.Fatal("expected ParseDeviceRef to reject grp_1_ ref")
	}
	if _, err := ParseGroupRef("grp_1_" + strings.Repeat("A", 1020)); err == nil {
		t.Fatal("expected >1024 char ref rejection")
	}
	if _, err := decodeGroupRootRef(key, "gen-2", ref1); err == nil {
		t.Fatal("expected target generation mismatch to fail MAC verification")
	}
	if _, err := encodeDeviceRef(key, "gen-1", strings.Repeat("x", 1024), "agent"); err == nil {
		t.Fatal("expected >1024 char device ref encoding rejection")
	}
	if got := fmt.Sprintf("%v %+v %#v", key, key, key); got != "[REDACTED] [REDACTED] [REDACTED]" {
		t.Fatal("ReferenceKey must redact raw bytes in normal and Go formats")
	}
	if !(DeviceRef{}).IsZero() || !(GroupRef{}).IsZero() {
		t.Fatal("an unset reference must report zero")
	}
}

func TestClientFormattingProtectsReferenceKey(t *testing.T) {
	key, err := NewReferenceKey(bytes.Repeat([]byte{0xab}, 32))
	if err != nil {
		t.Fatal(err)
	}
	client := &Client{key: key}
	out := fmt.Sprintf("%v %+v %#v", client, client, client)
	if strings.Contains(out, "171 171 171") || strings.Contains(out, "0xab, 0xab, 0xab") {
		t.Error("formatting the client exposed the reference key")
	}
}

func FuzzReferenceDecode(f *testing.F) {
	f.Add("grp_1_invalid")
	f.Add("dev_1_invalid")
	f.Add("")
	key, err := NewReferenceKey(bytes.Repeat([]byte{0x11}, 32))
	if err != nil {
		f.Fatal(err)
	}
	group, err := encodeGroupRootRef(key, "gen-1", RoleManaged)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(group.String())
	device, err := encodeDeviceRef(key, "gen-1", "host", "agent")
	if err != nil {
		f.Fatal(err)
	}
	f.Add(device.String())
	f.Fuzz(func(t *testing.T, in string) {
		if r, err := ParseGroupRef(in); err == nil {
			if role, err := decodeGroupRootRef(key, "gen-1", r); err == nil && (!role.valid() || r.String() != in) {
				t.Fatal("verified noncanonical group reference")
			}
		}
		if r, err := ParseDeviceRef(in); err == nil {
			if r.IsZero() || r.String() != in {
				t.Fatal("accepted noncanonical device reference")
			}
		}
	})
}

func TestReferenceFormatIsCanonicalAndScoped(t *testing.T) {
	key, err := NewReferenceKey(bytes.Repeat([]byte{9}, 32))
	if err != nil {
		t.Fatal(err)
	}
	group, err := encodeGroupRootRef(key, "generation", RoleUnassigned)
	if err != nil {
		t.Fatal(err)
	}
	device, err := encodeDeviceRef(key, "generation", "host", "agent")
	if err != nil {
		t.Fatal(err)
	}
	wrongShape := func(prefix, selector string) string {
		return prefix + base64.RawURLEncoding.EncodeToString(append([]byte(selector), make([]byte, 32)...))
	}
	// A zero tag and 11 selector bytes leave four unused base64 bits.
	nonCanonical := wrongShape("grp_1_", `["managed"]`)
	nonCanonical = nonCanonical[:len(nonCanonical)-1] + "B"
	for _, tc := range []struct {
		name, input string
		device      bool
	}{
		{name: "group newline", input: group.String() + "\n"},
		{name: "device newline", input: device.String() + "\r\n", device: true},
		{name: "unused bits", input: nonCanonical},
		{name: "no role", input: wrongShape("grp_1_", "[]")},
		{name: "unknown role", input: wrongShape("grp_1_", `["invalid"]`)},
		{name: "child", input: wrongShape("grp_1_", `["child","1"]`)},
		{name: "extra device selector", input: wrongShape("dev_1_", `["host","agent","extra"]`), device: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var err error
			if tc.device {
				_, err = ParseDeviceRef(tc.input)
			} else {
				_, err = ParseGroupRef(tc.input)
			}
			var typed *Error
			if !errors.As(err, &typed) || typed.Code != ErrInvalidReference {
				t.Errorf("want syntax rejection, got %v", err)
			}
		})
	}
}

func TestReferenceErrorsAreIndependent(t *testing.T) {
	_, first := ParseGroupRef("bad")
	_, second := ParseGroupRef("bad")
	if first == nil || first == second {
		t.Error("parse errors must not return shared mutable error instances")
	}
}
