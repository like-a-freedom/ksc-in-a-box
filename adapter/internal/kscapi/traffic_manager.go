package kscapi

import (
	jsontext "encoding/json/jsontext"
	"errors"
)

const (
	MethodTrafficAddRestriction    = "/api/v1.0/TrafficManager.AddRestriction"
	MethodTrafficUpdateRestriction = "/api/v1.0/TrafficManager.UpdateRestriction"
	MethodTrafficDeleteRestriction = "/api/v1.0/TrafficManager.DeleteRestriction"
	MethodTrafficGetRestrictions   = "/api/v1.0/TrafficManager.GetRestrictions"
)

// --- TrafficManager (4) ---

func BuildTrafficAddRestrictionRequest(restriction map[string]any) (map[string]any, error) {
	if len(restriction) == 0 {
		return nil, errors.New("kscapi: delivery pRestriction must not be empty")
	}
	return map[string]any{"pRestriction": restriction}, nil
}

func BuildTrafficUpdateRestrictionRequest(restrictionID int64, restriction map[string]any) (map[string]any, error) {
	if err := deliveryRequirePositive("nRestrictionId", restrictionID); err != nil {
		return nil, err
	}
	if len(restriction) == 0 {
		return nil, errors.New("kscapi: delivery pRestriction must not be empty")
	}
	return map[string]any{"nRestrictionId": restrictionID, "pRestriction": restriction}, nil
}

func BuildTrafficDeleteRestrictionRequest(restrictionID int64) (map[string]any, error) {
	if err := deliveryRequirePositive("nRestrictionId", restrictionID); err != nil {
		return nil, err
	}
	return map[string]any{"nRestrictionId": restrictionID}, nil
}

func DecodeTrafficRestrictions(body []byte) ([]map[string]jsontext.Value, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	return deliveryDecodeParamsSlice(obj["pRestrictions"])
}
