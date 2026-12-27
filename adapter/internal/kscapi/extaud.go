package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"math"
)

type ExtAudObjectType int

const (
	ExtAudObjectNone          ExtAudObjectType = 0
	ExtAudObjectPolicy        ExtAudObjectType = 1
	ExtAudObjectTask          ExtAudObjectType = 2
	ExtAudObjectPackage       ExtAudObjectType = 3
	ExtAudObjectServer        ExtAudObjectType = 4
	ExtAudObjectVirtualServer ExtAudObjectType = 5
	ExtAudObjectUser          ExtAudObjectType = 6
	ExtAudObjectSecurityGroup ExtAudObjectType = 7
	ExtAudObjectAdminGroup    ExtAudObjectType = 8
)

// Valid reports whether t is a documented non-zero ExtAudit object type (1..8).
func (t ExtAudObjectType) Valid() bool {
	return t >= ExtAudObjectPolicy && t <= ExtAudObjectAdminGroup
}

// Valid reports whether t is a documented non-zero ExtAudit object type (1..8).
type ExtAudObjectRef struct {
	ObjectID   int64
	ObjectType ExtAudObjectType
}

// ExtAudRevision represents the raw pObjParams snapshot returned by ExtAud.GetRevision.
// Raw keys are preserved verbatim (including vendor quirks such as "KLGRP_HlfInherited ").
type ExtAudRevision struct {
	Params map[string]jsontext.Value
}

// OutbreakPolicy represents one KLPOL_POL_OUTBREAK entry.
const (
	MethodExtAudGetRevision        = "/api/v1.0/ExtAud.GetRevision"
	MethodExtAudUpdateRevisionDesc = "/api/v1.0/ExtAud.UpdateRevisionDesc"
	MethodExtAudFinalDelete        = "/api/v1.0/ExtAud.FinalDelete"
)

// --- ExtAud builders & decoders ---

// BuildExtAudGetRevisionRequest builds the payload for ExtAud.GetRevision.
func BuildExtAudGetRevisionRequest(objID int64, objType ExtAudObjectType, revision int64) (map[string]any, error) {
	if objID < 0 {
		return nil, fmt.Errorf("kscapi: ExtAud nObjId must be >= 0, got %d", objID)
	}
	if !objType.Valid() {
		return nil, fmt.Errorf("kscapi: invalid ExtAud nObjType %d", objType)
	}
	if revision < 1 || revision > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: ExtAud nObjRevision must be in [1, MaxInt32], got %d", revision)
	}
	return map[string]any{
		"nObjId":       objID,
		"nObjType":     int(objType),
		"nObjRevision": revision,
	}, nil
}

// BuildExtAudUpdateRevisionDescRequest builds the payload for ExtAud.UpdateRevisionDesc.
func BuildExtAudUpdateRevisionDescRequest(objID int64, objType ExtAudObjectType, revision int64, description string) (map[string]any, error) {
	req, err := BuildExtAudGetRevisionRequest(objID, objType, revision)
	if err != nil {
		return nil, err
	}
	req["wstrNewDescription"] = description
	return req, nil
}

// BuildExtAudFinalDeleteRequest builds the payload for ExtAud.FinalDelete (max 100 items).
func BuildExtAudFinalDeleteRequest(objects []ExtAudObjectRef) (map[string]any, error) {
	if len(objects) == 0 || len(objects) > policyMaxFinalDeleteObjects {
		return nil, fmt.Errorf("kscapi: ExtAud FinalDelete requires 1..%d objects, got %d", policyMaxFinalDeleteObjects, len(objects))
	}
	items := make([]map[string]any, 0, len(objects))
	for i, obj := range objects {
		if obj.ObjectID < 0 {
			return nil, fmt.Errorf("kscapi: ExtAud FinalDelete objects[%d].ObjectID must be >= 0", i)
		}
		if !obj.ObjectType.Valid() {
			return nil, fmt.Errorf("kscapi: ExtAud FinalDelete objects[%d].ObjectType %d is invalid", i, obj.ObjectType)
		}
		items = append(items, map[string]any{
			"type": "params",
			"value": map[string]any{
				"nObjId":   obj.ObjectID,
				"nObjType": int(obj.ObjectType),
			},
		})
	}
	return map[string]any{"arrObjects": items}, nil
}

// DecodeExtAudGetRevisionResponse decodes the raw non-PxgRetVal {"pObjParams": {...}} envelope.
func DecodeExtAudGetRevisionResponse(body []byte) (ExtAudRevision, error) {
	var wire *struct {
		Error  jsontext.Value            `json:"PxgError"`
		Params map[string]jsontext.Value `json:"pObjParams"`
	}
	if err := json.Unmarshal(body, &wire); err != nil || wire == nil {
		return ExtAudRevision{}, ErrMalformedResponse
	}
	if len(wire.Error) != 0 {
		return ExtAudRevision{}, ErrMalformedResponse
	}
	if wire.Params == nil {
		return ExtAudRevision{}, ErrMalformedResponse
	}
	return ExtAudRevision{Params: wire.Params}, nil
}
