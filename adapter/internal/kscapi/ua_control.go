package kscapi

import (
	jsontext "encoding/json/jsontext"
	"errors"
)

const (
	MethodUaGetAssignAutomatically     = "/api/v1.0/UaControl.GetAssignUasAutomatically"
	MethodUaSetAssignAutomatically     = "/api/v1.0/UaControl.SetAssignUasAutomatically"
	MethodUaGetDefaultRegistrationInfo = "/api/v1.0/UaControl.GetDefaultUpdateAgentRegistrationInfo"
	MethodUaRegisterUpdateAgent        = "/api/v1.0/UaControl.RegisterUpdateAgent"
	MethodUaModifyUpdateAgent          = "/api/v1.0/UaControl.ModifyUpdateAgent"
	MethodUaUnregisterUpdateAgent      = "/api/v1.0/UaControl.UnregisterUpdateAgent"
	MethodUaGetUpdateAgentInfo         = "/api/v1.0/UaControl.GetUpdateAgentInfo"
	MethodUaGetDisplayInfoForHost      = "/api/v1.0/UaControl.GetUpdateAgentsDisplayInfoForHost"
	MethodUaGetUpdateAgentsList        = "/api/v1.0/UaControl.GetUpdateAgentsList"
	MethodUaRegisterDmzGateway         = "/api/v1.0/UaControl.RegisterDmzGateway"
	AttrUaMobileAuthCert               = "CgMobileAuthCert"
)

// --- UaControl (10) ---

// BuildSetAssignUasAutomaticallyRequest always emits explicit bEnabled.
// Live KSC 17.0.0.3992 silently coerces an omitted bEnabled to false!
func BuildSetAssignUasAutomaticallyRequest(enabled bool) map[string]any {
	return map[string]any{"bEnabled": enabled}
}

func BuildUaHostIDRequest(uaHostID string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrUaHostId", uaHostID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrUaHostId": uaHostID}, nil
}

func BuildUaDisplayInfoForHostRequest(hostID string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrHostId", hostID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrHostId": hostID}, nil
}

func BuildRegisterUpdateAgentRequest(info map[string]any) (map[string]any, error) {
	if len(info) == 0 {
		return nil, errors.New("kscapi: delivery pUaInfo must not be empty")
	}
	return map[string]any{"pUaInfo": info}, nil
}

func BuildRegisterDmzGatewayRequest(info map[string]any) (map[string]any, error) {
	if len(info) == 0 {
		return nil, errors.New("kscapi: delivery pCgInfo must not be empty")
	}
	return map[string]any{"pCgInfo": info}, nil
}

// DecodeUaInfoOut decodes pUaInfo from GetDefaultUpdateAgentRegistrationInfo or
// GetUpdateAgentInfo and strips CgMobileAuthCert / secret fields.
func DecodeUaInfoOut(body []byte) (map[string]jsontext.Value, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	info, err := deliveryDecodeParamsMap(obj["pUaInfo"])
	if err != nil {
		return nil, err
	}
	return deliveryRedactSensitive(info), nil
}

func DecodeUaDisplayInfoForHost(body []byte) ([]map[string]jsontext.Value, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	return deliveryDecodeParamsSlice(obj["pUaInfo"])
}

func DecodeUaList(body []byte) ([]map[string]jsontext.Value, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	items, err := deliveryDecodeParamsSlice(obj["pUasArr"])
	if err != nil {
		return nil, err
	}
	out := make([]map[string]jsontext.Value, 0, len(items))
	for _, it := range items {
		out = append(out, deliveryRedactSensitive(it))
	}
	return out, nil
}
