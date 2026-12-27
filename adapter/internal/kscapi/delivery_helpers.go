package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// --- Live error classification helpers ---

// IsPackageNotFound reports whether err represents a missing installation
// package (custom module KLPKG 1342 or KLSTD 1186 on GetPackageInfo/2).
func IsPackageNotFound(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	if te.PxgError.Module == "KLPKG" && te.PxgError.Code == 1342 {
		return true
	}
	if te.PxgError.Module == "KLSTD" && te.PxgError.Code == 1186 {
		switch te.Method {
		case MethodPackagesGetPackageInfo, MethodPackagesGetPackageInfo2:
			return true
		}
	}
	return false
}

// IsPatchNotFound reports whether err is the live VAPM 2653 patch-not-found error.
func IsPatchNotFound(err error) bool {
	var te *TransportError
	return errors.As(err, &te) && te.PxgError != nil && te.PxgError.Module == "VAPM" && te.PxgError.Code == 2653
}

// IsUpdateAgentBadParams reports whether err is the live FT 1682 error returned
// by UaControl.GetUpdateAgentInfo for an unknown host ID.
func IsUpdateAgentBadParams(err error) bool {
	var te *TransportError
	return errors.As(err, &te) && te.PxgError != nil && te.PxgError.Module == "FT" && te.PxgError.Code == 1682
}

// IsPackageInfo3Unimplemented reports the live KSC 17.0.0.3992 behavior where
// PackagesApi.GetPackageInfo3 passes Limits.IsMethodPresent yet returns KLSTD 1194.
func IsPackageInfo3Unimplemented(err error) bool {
	var te *TransportError
	return errors.As(err, &te) && te.Method == MethodPackagesGetPackageInfo3 && te.IsUnsupportedMethod()
}

// --- Shared internal helpers ---

func deliveryRequireNonEmpty(field, v string) error {
	if strings.TrimSpace(v) == "" {
		return fmt.Errorf("kscapi: delivery %s must not be empty", field)
	}
	return nil
}

func deliveryRequirePositive(field string, v int64) error {
	if v <= 0 {
		return fmt.Errorf("kscapi: delivery %s must be positive", field)
	}
	return nil
}

func deliveryDecodeRawObject(body []byte) (map[string]jsontext.Value, error) {
	var obj map[string]jsontext.Value
	if err := json.Unmarshal(body, &obj); err != nil || obj == nil {
		return nil, ErrMalformedResponse
	}
	if rawErr, hasErr := obj["PxgError"]; hasErr && len(rawErr) != 0 && rawErr.Kind() != 'n' {
		var native *PxgError
		if err := json.Unmarshal(rawErr, &native); err != nil || native == nil {
			return nil, ErrMalformedResponse
		}
		return nil, &TransportError{Phase: "native", PxgError: native}
	}
	return obj, nil
}

func deliveryDecodeParamsMap(raw jsontext.Value) (map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, ErrMalformedResponse
	}
	// Unwrap {"type":"params","value":{...}} when present.
	if tRaw, hasType := m["type"]; hasType {
		if vRaw, hasVal := m["value"]; hasVal && len(m) == 2 {
			var typ string
			if err := json.Unmarshal(tRaw, &typ); err == nil && typ == "params" {
				if vRaw.Kind() != '{' {
					return nil, ErrMalformedResponse
				}
				var inner map[string]jsontext.Value
				if err := json.Unmarshal(vRaw, &inner); err != nil {
					return nil, ErrMalformedResponse
				}
				return inner, nil
			}
		}
	}
	return m, nil
}

func deliveryDecodeParamsSlice(raw jsontext.Value) ([]map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var items []jsontext.Value
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]map[string]jsontext.Value, 0, len(items))
	for _, it := range items {
		m, err := deliveryDecodeParamsMap(it)
		if err != nil {
			return nil, err
		}
		if m == nil {
			return nil, ErrMalformedResponse
		}
		out = append(out, m)
	}
	return out, nil
}

func deliveryOptString(raw jsontext.Value) (string, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return "", false, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", false, ErrMalformedResponse
	}
	return s, true, nil
}

func deliveryOptBool(raw jsontext.Value) (bool, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return false, false, nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return false, false, ErrMalformedResponse
	}
	return b, true, nil
}

func deliveryOptInt64(raw jsontext.Value) (int64, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return 0, false, nil
	}
	v, present, _, err := DecodePxgInt64(raw)
	return v, present, err
}

func deliveryOptUint32(raw jsontext.Value) (uint32, bool, error) {
	v, ok, err := deliveryOptInt64(raw)
	if err != nil || !ok {
		return 0, ok, err
	}
	if v < 0 || v > math.MaxUint32 {
		return 0, false, ErrMalformedResponse
	}
	return uint32(v), true, nil
}

func deliveryOptStringSlice(raw jsontext.Value) ([]string, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

func deliveryOptInt64Slice(raw jsontext.Value) ([]int64, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var items []jsontext.Value
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]int64, 0, len(items))
	for _, it := range items {
		v, ok, err := deliveryOptInt64(it)
		if err != nil || !ok {
			return nil, ErrMalformedResponse
		}
		out = append(out, v)
	}
	return out, nil
}

func deliveryOptDateTime(raw jsontext.Value) (time.Time, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return time.Time{}, false, nil
	}
	if raw.Kind() == '{' {
		var wrapped struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "datetime" {
			return time.Time{}, false, ErrMalformedResponse
		}
		t, err := time.Parse(time.RFC3339, wrapped.Value)
		if err != nil {
			return time.Time{}, false, ErrMalformedResponse
		}
		return t, true, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return time.Time{}, false, ErrMalformedResponse
	}
	if s == "" {
		return time.Time{}, false, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, false, ErrMalformedResponse
	}
	return t, true, nil
}

func deliveryEncodeBinary(data []byte) map[string]string {
	return map[string]string{
		"type":  "binary",
		"value": base64.StdEncoding.EncodeToString(data),
	}
}

func deliveryDecodeBinary(raw jsontext.Value) ([]byte, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	var encoded string
	if raw.Kind() == '{' {
		var wrapped struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "binary" {
			return nil, ErrMalformedResponse
		}
		encoded = wrapped.Value
	} else {
		if err := json.Unmarshal(raw, &encoded); err != nil {
			return nil, ErrMalformedResponse
		}
	}
	if encoded == "" {
		return []byte{}, nil
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, ErrMalformedResponse
	}
	return decoded, nil
}

func deliveryEnsureMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func deliveryEnsureStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func deliveryEnsureInt64s(in []int64) []int64 {
	if in == nil {
		return []int64{}
	}
	return in
}

// deliveryRedactSensitive removes known secret/certificate fields from a decoded
// params map before returning it to callers or logs.
func deliveryRedactSensitive(m map[string]jsontext.Value) map[string]jsontext.Value {
	if m == nil {
		return nil
	}
	out := make(map[string]jsontext.Value, len(m))
	for k, v := range m {
		kl := strings.ToLower(k)
		if strings.Contains(kl, "password") || strings.Contains(kl, "secret") ||
			strings.Contains(kl, "token") || strings.Contains(kl, "cert") ||
			strings.Contains(kl, "activationcode") {
			continue
		}
		out[k] = v
	}
	return out
}
