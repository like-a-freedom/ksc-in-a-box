package kscapi

import (
	"encoding/json/jsontext"
	"errors"
	"strings"
	"testing"
)

func TestDecodeEnvelopePxgErrorOnHTTP200AndZeroValues(t *testing.T) {
	env, err := DecodeEnvelope([]byte(`{"PxgError":{"module":"KLSTD","code":1186,"subcode":0,"message":"invalid accessor"}}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope: %v", err)
	}
	if env.PxgError == nil || env.PxgError.Module != "KLSTD" || env.PxgError.Code != 1186 {
		t.Fatalf("unexpected PxgError: %+v", env.PxgError)
	}

	// Present zero integer must remain distinguishable from absent/null
	v, ok, isNull, err := DecodePxgInt64([]byte(`0`))
	if err != nil || !ok || isNull || v != 0 {
		t.Fatalf("zero int64 lost: v=%d ok=%v null=%v err=%v", v, ok, isNull, err)
	}

}

func FuzzKSCEnvelopeDecode(f *testing.F) {
	f.Add([]byte(`{"PxgRetVal":0}`))
	f.Add([]byte(`{"PxgError":{"module":"KLSTD","code":1186,"subcode":0}}`))
	f.Add([]byte(`{"PxgRetVal":{"id":1,"name":"Managed devices"}}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		if _, err := DecodeEnvelope(data); err == nil && jsontext.Value(data).Kind() != '{' {
			t.Fatal("successful envelope has no object")
		}
	})
}

func TestRejectMalformedNativeValues(t *testing.T) {
	for _, raw := range []string{`"1"`, `1.25`, `{"type":"long","value":null}`, `{"type":"long","value":{"type":"long","value":1}}`} {
		t.Run(raw, func(t *testing.T) {
			if _, _, _, err := DecodePxgInt64([]byte(raw)); err == nil {
				t.Error("accepted malformed native integer")
			}
		})
	}
	for name, raw := range map[string]string{"null": "null", "bad utf8": "{\"name\":\"\xff\"}", "ambiguous result": `{"PxgRetVal":1,"PxgRetVal":2}`, "invalid error": `{"PxgError":null}`} {
		t.Run(name, func(t *testing.T) {
			if _, err := DecodeEnvelope([]byte(raw)); err == nil {
				t.Error("accepted malformed envelope")
			}
		})
	}
}

func TestNativeChunkStopsDecodingAtRequestedCount(t *testing.T) {
	const row = `{"type":"params","value":{}},`
	raw := []byte(`[` + strings.Repeat(row, 1024) + `{"type":"params","value":{}}]`)
	// Measure only projection, after envelope framing and uniqueness checks.
	allocs := testing.AllocsPerRun(3, func() {
		if _, err := decodeHostRows(raw, 1); !errors.Is(err, ErrMalformedResponse) {
			t.Fatal("accepted additional rows")
		}
	})
	if allocs > 512 {
		t.Errorf("decoded rows beyond the one requested (%.0f allocations)", allocs)
	}
}

func TestMalformedErrorPreservesAccessorOnly(t *testing.T) {
	env, err := DecodeEnvelope([]byte(`{"strAccessor":"owned","PxgError":{"module":"SPL","code":2011,"subcode":"bad"}}`))
	if !errors.Is(err, ErrMalformedResponse) || env.PxgError != nil || string(env.Accessor) != `"owned"` {
		t.Errorf("partial error must not classify a failure and must keep the owned accessor, got %v", err)
	}
}
