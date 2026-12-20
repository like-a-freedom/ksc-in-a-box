package strictjson

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"testing"
)

func TestStrictJSONRejectionsAndExactIntegers(t *testing.T) {
	type req struct {
		Group  string   `json:"group"`
		Limit  *int     `json:"limit"`
		Fields []string `json:"fields"`
	}
	reject := []struct {
		name string
		body string
	}{
		{"case variant", `{"Group":"grp_1_a"}`},
		{"escaped duplicate key", `{"group":"grp_1_a","gr\u006fup":"grp_1_b"}`},
		{"null array item", `{"fields":[null]}`},
		{"array object", `{"fields":[{}]}`},
		{"unpaired low surrogate in property", `{"gr\udc00oup":"x"}`},
		{"array overflow", `{"fields":[1e90]}`},
		{"leading zero", `{"limit":01}`},
		{"exponent overflow", `{"limit":1e9223372036854775807}`},
		{"exponent underflow", `{"limit":1e-9223372036854775808}`},
		{"explicit null", `{"group":"grp_1_a","limit":null}`},
		{"unknown field", `{"group":"grp_1_a","extra":1}`},
		{"trailing token", `{"group":"grp_1_a"} {}`},
		{"near-integer float64 rounding trap", `{"group":"grp_1_a","limit":1.00000000000000001}`},
		{"integer overflow", `{"group":"grp_1_a","limit":9223372036854775808}`},
		{"invalid utf8", "{\"group\":\"\xff\"}"},
		{"unpaired unicode surrogate", `{"group":"\ud800"}`},
		{"top-level null", `null`},
	}
	for _, tc := range reject {
		t.Run(tc.name, func(t *testing.T) {
			var dst req
			if err := Decode(t.Context(), strings.NewReader(tc.body), 4096, &dst); err == nil {
				t.Errorf("expected error for %s", tc.name)
			}
		})
	}
	for _, okBody := range []string{`{"group":"grp_1_a","limit":1}`, `{"group":"grp_1_a","limit":1.0}`, `{"group":"grp_1_a","limit":1e0}`, `{"group":"grp_1_a","limit":10e-1}`} {
		var dst req
		if err := Decode(t.Context(), strings.NewReader(okBody), 4096, &dst); err != nil || dst.Limit == nil || *dst.Limit != 1 {
			t.Errorf("%s: expected limit=1, got %v err=%v", okBody, dst.Limit, err)
		}
	}
	var zeroReq req
	if err := Decode(t.Context(), strings.NewReader(`{"group":"grp_1_a","limit":0e99999999999999999999}`), 4096, &zeroReq); err != nil || zeroReq.Limit == nil || *zeroReq.Limit != 0 {
		t.Errorf("zero with large exponent was not preserved: limit=%v err=%v", zeroReq.Limit, err)
	}
	var unicodeReq req
	if err := Decode(t.Context(), strings.NewReader(`{"group":"\ud83d\ude03"}`), 4096, &unicodeReq); err != nil {
		t.Errorf("valid surrogate pair rejected: %v", err)
	}
}

func TestStrictJSONByteLimitAndNestedExactKeys(t *testing.T) {
	type nested struct {
		Name string `json:"name"`
	}
	type request struct {
		Nested nested `json:"nested"`
	}
	var dst request
	if err := Decode(t.Context(), strings.NewReader(`{"nested":{"Name":"x"}}`), 128, &dst); err == nil {
		t.Fatal("case variant at nested depth was accepted")
	}
	if err := Decode(t.Context(), strings.NewReader(`{"nested":{"name":"x"}}`), 8, &dst); !errors.Is(err, ErrBodyTooLarge) {
		t.Fatalf("oversized body error = %v, want ErrBodyTooLarge", err)
	}
}

func FuzzStrictJSON(f *testing.F) {
	f.Add(`{"group":"grp_1_a","limit":1}`)
	f.Add(`{"group":"grp_1_a","gr\u006fup":"b"}`)
	f.Add(`{"limit":1e309}`)
	f.Fuzz(func(t *testing.T, value string) {
		var dst struct {
			Group string `json:"group"`
			Limit *int   `json:"limit"`
		}
		if err := Decode(t.Context(), strings.NewReader(value), 4096, &dst); err != nil && (dst.Group != "" || dst.Limit != nil) {
			t.Fatal("failed decode mutated target")
		}
	})
}

func TestStrictJSONDecodesAtomically(t *testing.T) {
	type request struct {
		Group  string   `json:"group"`
		Limit  *int     `json:"limit"`
		Fields []string `json:"fields"`
	}
	dst := request{Group: "original"}
	if err := Decode(t.Context(), strings.NewReader(`{"group":"changed","limit":0.2}`), 128, &dst); err == nil || dst.Group != "original" {
		t.Fatalf("invalid input mutated destination, err=%v", err)
	}
	if err := Decode(t.Context(), strings.NewReader(`{"fields":[], "limit":1000.0000e-3}`), 128, &dst); err != nil || dst.Group != "" || dst.Limit == nil || *dst.Limit != 1 || dst.Fields == nil {
		t.Fatalf("expected a fresh result and an explicit empty array, err=%v", err)
	}
}

func TestIntegerBoundsAndSafeDiagnostics(t *testing.T) {
	var dst struct {
		Limit int `json:"limit"`
	}
	for _, n := range []int{math.MinInt, math.MaxInt} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			if err := Unmarshal([]byte(`{"limit":`+strconv.Itoa(n)+`.00e0}`), &dst); err != nil || dst.Limit != n {
				t.Fatalf("limit = %d, err = %v", dst.Limit, err)
			}
		})
	}
	for _, body := range []string{`{"private-name":true}`, `{"limit":"private-value"}`, `{"limit":0,"limit":"private-value"}`} {
		var validation *ValidationError
		err := Unmarshal([]byte(body), &dst)
		if !errors.As(err, &validation) || strings.Contains(err.Error(), "private") {
			t.Fatalf("expected sanitized validation error, got %v", err)
		}
	}
}
