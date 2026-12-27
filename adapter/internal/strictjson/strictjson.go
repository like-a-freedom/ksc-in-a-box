// Package strictjson decodes the closed, case-sensitive objects used by the
// configuration file and request bodies. Diagnostics never echo input values.
package strictjson

import (
	"context"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"
)

var ErrBodyTooLarge = errors.New("strictjson: body exceeds limit")

// ValidationError contains only stable codes and known fields.
type ValidationError struct {
	Code string
	Path string
}

func (e *ValidationError) Error() string {
	if e.Path == "" {
		return e.Code
	}
	return e.Code + " at " + e.Path
}

// Decode reads at most maxBytes plus one byte to detect overflow.
func Decode(ctx context.Context, r io.Reader, maxBytes int64, dst any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r == nil || maxBytes < 0 {
		return &ValidationError{Code: "invalid_input"}
	}
	limit := maxBytes
	if limit < math.MaxInt64 {
		limit++
	}
	raw, err := io.ReadAll(io.LimitReader(r, limit))
	if err != nil {
		return err
	}
	if int64(len(raw)) > maxBytes {
		return ErrBodyTooLarge
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return Unmarshal(raw, dst)
}

// DecodeMap reads a bounded single JSON object into *dst, rejecting oversized
// payloads, duplicate keys, trailing data, and non-object JSON values.
func DecodeMap(ctx context.Context, r io.Reader, maxBytes int64, dst *map[string]any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r == nil || maxBytes < 0 || dst == nil {
		return &ValidationError{Code: "invalid_input"}
	}
	limit := maxBytes
	if limit < math.MaxInt64 {
		limit++
	}
	raw, err := io.ReadAll(io.LimitReader(r, limit))
	if err != nil {
		return err
	}
	if int64(len(raw)) > maxBytes {
		return ErrBodyTooLarge
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	val := jsontext.Value(raw)
	if val.Kind() != '{' {
		return &ValidationError{Code: "invalid_json"}
	}
	var out map[string]any
	if err := json.Unmarshal(raw, &out); err != nil {
		if errors.Is(err, jsontext.ErrDuplicateName) {
			return &ValidationError{Code: "duplicate_key"}
		}
		return &ValidationError{Code: "invalid_json"}
	}
	*dst = out
	return nil
}

// Unmarshal accepts a single validated object from a previously bounded input.
// Decode into a fresh value so failed and repeated calls cannot merge fields.
func Unmarshal(raw []byte, dst any) error {
	target := reflect.ValueOf(dst)
	if target.Kind() != reflect.Pointer || target.IsNil() || target.Elem().Kind() != reflect.Struct {
		return &ValidationError{Code: "invalid_destination"}
	}
	value := reflect.New(target.Elem().Type())
	if err := json.Unmarshal(raw, value.Interface(), json.RejectUnknownMembers(true), json.WithUnmarshalers(json.UnmarshalFromFunc(checkValue))); err != nil {
		var validation *ValidationError
		var semantic *json.SemanticError
		switch {
		case errors.As(err, &validation):
			return validation
		case errors.Is(err, json.ErrUnknownName):
			return &ValidationError{Code: "unknown_field"}
		case errors.Is(err, jsontext.ErrDuplicateName):
			return &ValidationError{Code: "duplicate_key"}
		case errors.As(err, &semantic):
			return &ValidationError{Code: "invalid_type", Path: fieldPath(semantic.JSONPointer)}
		default:
			return &ValidationError{Code: "invalid_json"}
		}
	}
	target.Elem().Set(value.Elem())
	return nil
}

// json/v2 handles uniqueness, UTF-8, surrogate pairs, exact field names and
// types. Override only explicit nulls and our exact decimal spelling of int.
func checkValue(dec *jsontext.Decoder, dst any) error {
	switch dec.PeekKind() {
	case 'n':
		return &ValidationError{Code: "null_not_allowed", Path: fieldPath(dec.StackPointer())}
	case '0':
		out, ok := dst.(*int)
		if ok {
			path := fieldPath(dec.StackPointer())
			raw, err := dec.ReadValue()
			if err != nil {
				return err
			}
			n, err := exactInteger(string(raw), path)
			if err != nil {
				return err
			}
			*out = n
			return nil
		}
	}
	return errors.ErrUnsupported
}

func fieldPath(ptr jsontext.Pointer) string {
	var path strings.Builder
	for part := range ptr.Tokens() {
		if _, err := strconv.ParseUint(part, 10, 64); err == nil {
			path.WriteString("[" + part + "]")
		} else {
			if path.Len() != 0 {
				path.WriteByte('.')
			}
			path.WriteString(part)
		}
	}
	return path.String()
}

// exactInteger scales validated decimal digits without conversion to float or
// allocation proportional to the exponent. Only a native int can be returned.
func exactInteger(number, path string) (int, error) {
	negative := strings.HasPrefix(number, "-")
	unsigned := strings.TrimPrefix(number, "-")
	mantissa, exponentText := unsigned, "0"
	if i := strings.IndexAny(unsigned, "eE"); i >= 0 {
		mantissa, exponentText = unsigned[:i], unsigned[i+1:]
	}
	whole, fraction, _ := strings.Cut(mantissa, ".")
	digits := strings.TrimLeft(whole+fraction, "0")
	if digits == "" {
		return 0, nil
	}
	exponent, err := strconv.ParseInt(exponentText, 10, 64)
	if err != nil || exponent > int64(len(fraction))+19 {
		return 0, &ValidationError{Code: "integer_out_of_range", Path: path}
	}
	if exponent < -int64(len(digits)) {
		return 0, &ValidationError{Code: "invalid_integer", Path: path}
	}
	scale := int64(len(fraction)) - exponent
	if scale > 0 {
		if scale > int64(len(digits)-len(strings.TrimRight(digits, "0"))) {
			return 0, &ValidationError{Code: "invalid_integer", Path: path}
		}
		digits = digits[:len(digits)-int(scale)]
	} else if scale < 0 {
		digits += strings.Repeat("0", int(-scale))
	}
	if negative {
		digits = "-" + digits
	}
	n, err := strconv.Atoi(digits)
	if err != nil {
		return 0, &ValidationError{Code: "integer_out_of_range", Path: path}
	}
	return n, nil
}
