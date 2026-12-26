package kscapiadapter

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestResourceRefRoundTripAndKindIsolation(t *testing.T) {
	key, err := NewReferenceKey([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	c := &Client{key: key, generation: "gen-test"}

	ref, err := c.EncodeResourceRef(RefKindTask, "task-guid-1")
	if err != nil {
		t.Fatalf("EncodeResourceRef: %v", err)
	}
	if !strings.HasPrefix(ref.String(), "tsk_1_") {
		t.Fatalf("unexpected prefix: %s", ref.String())
	}
	if id, ok := c.VerifyResourceRef(ref.String(), RefKindTask); !ok || id != "task-guid-1" {
		t.Fatalf("VerifyResourceRef(task) = (%q, %v)", id, ok)
	}
	if _, ok := c.VerifyResourceRef(ref.String(), RefKindPolicy); ok {
		t.Fatal("task ref must not verify as policy ref")
	}

	raw, err := json.Marshal(ref)
	if err != nil {
		t.Fatal(err)
	}
	var decoded ResourceRef
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatal(err)
	}
	if decoded != ref {
		t.Fatalf("decoded = %+v, want %+v", decoded, ref)
	}

	intRef, err := c.EncodeIntResourceRef(RefKindMoveRule, 42)
	if err != nil {
		t.Fatal(err)
	}
	if id, ok := c.VerifyIntResourceRef(intRef.String(), RefKindMoveRule); !ok || id != 42 {
		t.Fatalf("VerifyIntResourceRef = (%d, %v)", id, ok)
	}
	other := &Client{key: key, generation: "gen-other"}
	if _, ok := other.VerifyIntResourceRef(intRef.String(), RefKindMoveRule); ok {
		t.Fatal("ref signed under different generation must not verify")
	}
}
