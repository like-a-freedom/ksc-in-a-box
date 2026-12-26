package kscapi

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
)

// PxgError preserves the native classification. Server-supplied descriptions
// may contain credentials or object identifiers and are deliberately dropped.
type PxgError struct {
	Module  string `json:"module"`
	Code    int    `json:"code"`
	Subcode int    `json:"subcode"`
}

type Envelope struct {
	PxgError   *PxgError
	PxgRetVal  jsontext.Value
	Accessor   jsontext.Value
	Chunk      jsontext.Value
	ActionGUID jsontext.Value
	RequestID  jsontext.Value
}

var ErrMissingPxgRetVal = errors.New("kscapi: missing method result")

// DecodeEnvelope requires a single object with unique names, valid UTF-8 and
// exact key spelling. A void method legitimately returns an empty object.
func DecodeEnvelope(body []byte) (Envelope, error) {
	var wire *struct {
		Error      jsontext.Value `json:"PxgError"`
		Result     jsontext.Value `json:"PxgRetVal"`
		Accessor   jsontext.Value `json:"strAccessor"`
		Chunk      jsontext.Value `json:"pChunk"`
		ActionGUID jsontext.Value `json:"strActionGuid"`
		RequestID  jsontext.Value `json:"strRequestId"`
	}
	if err := json.Unmarshal(body, &wire); err != nil || wire == nil {
		return Envelope{}, ErrMalformedResponse
	}
	env := Envelope{
		PxgRetVal:  wire.Result,
		Accessor:   wire.Accessor,
		Chunk:      wire.Chunk,
		ActionGUID: wire.ActionGUID,
		RequestID:  wire.RequestID,
	}
	if len(wire.Error) != 0 {
		var native *PxgError
		if err := json.Unmarshal(wire.Error, &native); err != nil || native == nil {
			return env, ErrMalformedResponse
		}
		env.PxgError = native
	}
	return env, nil
}

// decodeAttribute distinguishes missing values and explicit nulls from zero.
func decodeAttribute[T string | int64](raw jsontext.Value) (value T, present, isNull bool, err error) {
	if len(raw) == 0 {
		return value, false, false, nil
	}
	if raw.Kind() == 'n' {
		return value, false, true, nil
	}
	if err := json.Unmarshal(raw, &value); err != nil {
		return value, false, false, ErrMalformedResponse
	}
	return value, true, false, nil
}

func DecodePxgInt64(raw jsontext.Value) (int64, bool, bool, error) {
	if raw.Kind() == '{' {
		var wrapped struct {
			Type  string         `json:"type"`
			Value jsontext.Value `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "long" || wrapped.Value.Kind() != '0' {
			return 0, false, false, ErrMalformedResponse
		}
		raw = wrapped.Value
	}
	return decodeAttribute[int64](raw)
}

// Release and EndSession have no output parameters. An unexpected object,
// including a misspelled native error, cannot confirm remote cleanup.
func emptyAcknowledgement(raw []byte) bool {
	return json.Unmarshal(raw, &struct{}{}, json.RejectUnknownMembers(true)) == nil
}
