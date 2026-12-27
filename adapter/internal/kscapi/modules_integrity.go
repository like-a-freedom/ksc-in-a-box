package kscapi

import (
	jsontext "encoding/json/jsontext"
)

const (
	MethodModulesIntegrityGetInfo = "/api/v1.0/ModulesIntegrityCheck.GetIntegrityCheckInfo"
)

// ModulesIntegrityInfo holds ModulesIntegrityCheck.GetIntegrityCheckInfo output.
type ModulesIntegrityInfo struct {
	IsInvoked bool                      `json:"is_invoked"`
	Extra     map[string]jsontext.Value `json:"extra,omitempty"`
}

// DecodeModulesIntegrityInfo decodes ModulesIntegrityCheck.GetIntegrityCheckInfo.
func DecodeModulesIntegrityInfo(env Envelope) (ModulesIntegrityInfo, error) {
	m, err := serverUnwrapParams(env.PxgRetVal)
	if err != nil || m == nil {
		return ModulesIntegrityInfo{}, ErrMalformedResponse
	}
	invoked, err := serverDecodeBoolField(m["IsInvoked"])
	if err != nil {
		return ModulesIntegrityInfo{}, err
	}
	delete(m, "IsInvoked")
	var extra map[string]jsontext.Value
	if len(m) > 0 {
		extra = m
	}
	return ModulesIntegrityInfo{IsInvoked: invoked, Extra: extra}, nil
}
