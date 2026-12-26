package httpapi

import (
	"net/http"
	"testing"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestCheckControlHeaders(t *testing.T) {
	writeDesc := adapter.OperationDescriptor{
		ID:           "groups.update",
		Impact:       adapter.ImpactUpdate,
		Precondition: adapter.PreconditionFingerprint,
		Duration:     adapter.DurationAsyncAction,
		MaxWait:      90 * time.Second,
	}

	t.Run("rejects Idempotency-Key", func(t *testing.T) {
		h := http.Header{"Idempotency-Key": {"abc"}}
		_, _, _, err := checkControlHeaders(h, writeDesc, false)
		if err == nil || err.Code != adapter.ErrUnsupportedHeader {
			t.Fatalf("got %+v, want ErrUnsupportedHeader", err)
		}
	})

	t.Run("rejects If-None-Match on write", func(t *testing.T) {
		h := http.Header{"If-None-Match": {"*"}}
		_, _, _, err := checkControlHeaders(h, writeDesc, false)
		if err == nil || err.Code != adapter.ErrInvalidHeader {
			t.Fatalf("got %+v, want ErrInvalidHeader", err)
		}
	})

	t.Run("rejects If-Match on bulk write", func(t *testing.T) {
		h := http.Header{"If-Match": {`"rev:pol:1"`}}
		_, _, _, err := checkControlHeaders(h, writeDesc, true)
		if err == nil || err.Code != adapter.ErrInvalidHeader {
			t.Fatalf("got %+v, want ErrInvalidHeader", err)
		}
	})

	t.Run("rejects weak, wildcard and list If-Match", func(t *testing.T) {
		for _, bad := range []string{"*", `W/"rev:pol:1"`, `"rev:pol:1", "rev:pol:2"`, "rev:pol:1"} {
			h := http.Header{"If-Match": {bad}}
			if _, _, _, err := checkControlHeaders(h, writeDesc, false); err == nil || err.Code != adapter.ErrInvalidHeader {
				t.Fatalf("If-Match=%q: got %+v, want ErrInvalidHeader", bad, err)
			}
		}
	})

	t.Run("accepts single strong If-Match and Prefer wait", func(t *testing.T) {
		h := http.Header{
			"If-Match": {`"rev:pol:42"`},
			"Prefer":   {"wait=45"},
		}
		tag, hasTag, wait, err := checkControlHeaders(h, writeDesc, false)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !hasTag || tag.HeaderValue() != `"rev:pol:42"` {
			t.Fatalf("unexpected tag: has=%v val=%q", hasTag, tag.HeaderValue())
		}
		if wait != 45*time.Second {
			t.Fatalf("wait = %v, want 45s", wait)
		}
	})

	t.Run("rejects invalid Prefer wait", func(t *testing.T) {
		for _, bad := range []string{"wait=0", "wait=-5", "wait=abc", "wait=1.5"} {
			h := http.Header{"Prefer": {bad}}
			if _, _, _, err := checkControlHeaders(h, writeDesc, false); err == nil || err.Code != adapter.ErrInvalidHeader {
				t.Fatalf("Prefer=%q: got %+v, want ErrInvalidHeader", bad, err)
			}
		}
	})

	t.Run("caps effective async wait by descriptor and operator ceiling", func(t *testing.T) {
		if got := effectiveAsyncWait(300*time.Second, 90*time.Second, 120*time.Second); got != 90*time.Second {
			t.Fatalf("got %v, want 90s", got)
		}
		if got := effectiveAsyncWait(300*time.Second, 180*time.Second, 120*time.Second); got != 120*time.Second {
			t.Fatalf("got %v, want 120s", got)
		}
		if got := effectiveAsyncWait(0, 90*time.Second, 120*time.Second); got != 90*time.Second {
			t.Fatalf("got %v, want 90s", got)
		}
	})
}
