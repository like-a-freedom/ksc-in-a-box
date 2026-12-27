package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"math"
	"strings"
)

// --- Private task-prefixed helpers ---

func taskStrTaskPayload(taskID string) (map[string]any, error) {
	if strings.TrimSpace(taskID) == "" {
		return nil, fmt.Errorf("kscapi: strTask is required")
	}
	return map[string]any{"strTask": taskID}, nil
}

func taskSrvObjIDPayload(serverObjID string) (map[string]any, error) {
	if strings.TrimSpace(serverObjID) == "" {
		return nil, fmt.Errorf("kscapi: strSrvObjId is required")
	}
	return map[string]any{"strSrvObjId": serverObjID}, nil
}

func taskSrvObjAndTaskPayload(serverObjID, taskID string) (map[string]any, error) {
	if strings.TrimSpace(serverObjID) == "" {
		return nil, fmt.Errorf("kscapi: strSrvObjId is required")
	}
	if strings.TrimSpace(taskID) == "" {
		return nil, fmt.Errorf("kscapi: strTask is required")
	}
	return map[string]any{
		"strSrvObjId": serverObjID,
		"strTask":     taskID,
	}, nil
}

func taskHostIterPayload(hostIteratorID string) (map[string]any, error) {
	if strings.TrimSpace(hostIteratorID) == "" {
		return nil, fmt.Errorf("kscapi: strHostIteratorId is required")
	}
	return map[string]any{"strHostIteratorId": hostIteratorID}, nil
}

func taskTaskIterPayload(taskIteratorID string) (map[string]any, error) {
	if strings.TrimSpace(taskIteratorID) == "" {
		return nil, fmt.Errorf("kscapi: strTaskIteratorId is required")
	}
	return map[string]any{"strTaskIteratorId": taskIteratorID}, nil
}

func taskDecodeObject(raw jsontext.Value) (map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, ErrMalformedResponse
	}
	return m, nil
}

func taskUnwrapParamsOrObject(raw jsontext.Value) (map[string]jsontext.Value, error) {
	m, err := taskDecodeObject(raw)
	if err != nil {
		return nil, err
	}
	if tRaw, ok := m["type"]; ok && len(m) == 2 {
		if vRaw, hasVal := m["value"]; hasVal {
			var typ string
			if json.Unmarshal(tRaw, &typ) == nil && typ == "params" {
				return taskDecodeObject(vRaw)
			}
		}
	}
	return m, nil
}

func taskDecodeTopLevelString(body []byte, key string) (string, error) {
	m, err := taskDecodeObject(body)
	if err != nil || len(m) != 1 {
		return "", ErrMalformedResponse
	}
	raw, ok := m[key]
	if !ok {
		return "", ErrMalformedResponse
	}
	val, present, _, err := decodeAttribute[string](raw)
	if err != nil || !present || val == "" {
		return "", ErrMalformedResponse
	}
	return val, nil
}

func taskDecodeBase64String(raw jsontext.Value) ([]byte, error) {
	s, ok, _, err := decodeAttribute[string](raw)
	if err != nil || !ok {
		return nil, ErrMalformedResponse
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, ErrMalformedResponse
	}
	return b, nil
}

func taskDecodeStatusesContainer(raw jsontext.Value) ([]map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return []map[string]jsontext.Value{}, nil
	}
	m, err := taskDecodeObject(raw)
	if err != nil {
		return nil, err
	}
	arrRaw, ok := m[AttrTaskStatuses]
	if !ok || arrRaw.Kind() == 'n' {
		return []map[string]jsontext.Value{}, nil
	}
	if arrRaw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var items []jsontext.Value
	if err := json.Unmarshal(arrRaw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	if len(items) > math.MaxInt32 {
		return nil, ErrMalformedResponse
	}
	out := make([]map[string]jsontext.Value, 0, len(items))
	for _, it := range items {
		row, err := taskUnwrapParamsOrObject(it)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

func taskOptString(m map[string]jsontext.Value, key string) (string, bool, error) {
	raw, ok := m[key]
	if !ok {
		return "", false, nil
	}
	val, present, isNull, err := decodeAttribute[string](raw)
	if err != nil || (!present && !isNull) {
		return "", false, ErrMalformedResponse
	}
	return val, present, nil
}
