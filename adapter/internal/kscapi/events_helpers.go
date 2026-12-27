package kscapi

import (
	"bytes"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// --- Private event-prefixed helpers ---

func eventValidLifetime(sec int) bool {
	return sec > 0 && sec <= 86400
}

func eventValidateEventFields(fields []string) ([]string, error) {
	if len(fields) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	out := make([]string, len(fields))
	for i, f := range fields {
		if _, ok := eventAllowedFields[f]; !ok {
			return nil, fmt.Errorf("kscapi: unsupported event field %q (causes silent empty result on KSC 17)", f)
		}
		out[i] = f
	}
	return out, nil
}

func eventEncodeOrderFields(order []EventOrderField) []map[string]any {
	out := make([]map[string]any, 0, len(order))
	for _, o := range order {
		if strings.TrimSpace(o.Name) == "" {
			continue
		}
		out = append(out, map[string]any{
			"type":  "params",
			"value": map[string]any{"Name": o.Name, "Asc": o.Asc},
		})
	}
	return out
}

func eventDecodeTopObject(body []byte) (map[string]jsontext.Value, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil || m == nil {
		return nil, ErrMalformedResponse
	}
	if _, hasErr := m["PxgError"]; hasErr {
		return nil, ErrMalformedResponse
	}
	return m, nil
}

func eventUnwrapRetValParams(env Envelope) (map[string]jsontext.Value, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 {
		return nil, ErrMalformedResponse
	}
	return eventUnwrapParams(env.PxgRetVal)
}

func eventUnwrapParams(raw jsontext.Value) (map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, ErrMalformedResponse
	}
	if len(m) == 2 {
		if tRaw, okT := m["type"]; okT {
			if vRaw, okV := m["value"]; okV {
				var t string
				if err := json.Unmarshal(tRaw, &t); err == nil && t == "params" {
					var inner map[string]jsontext.Value
					if err := json.Unmarshal(vRaw, &inner); err != nil || inner == nil {
						return nil, ErrMalformedResponse
					}
					return inner, nil
				}
			}
		}
	}
	return m, nil
}

func eventDecodeParamsArray(raw jsontext.Value) ([]map[string]jsontext.Value, error) {
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.ReadToken(); err != nil || tok.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	out := make([]map[string]jsontext.Value, 0)
	for dec.PeekKind() != ']' {
		val, err := dec.ReadValue()
		if err != nil {
			return nil, ErrMalformedResponse
		}
		m, err := eventUnwrapParams(val)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	if tok, err := dec.ReadToken(); err != nil || tok.Kind() != ']' {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

func eventReqInt(m map[string]jsontext.Value, key string) (int, error) {
	raw, ok := m[key]
	if !ok {
		return 0, ErrMalformedResponse
	}
	v, present, _, err := DecodePxgInt64(raw)
	if err != nil || !present || v < math.MinInt || v > math.MaxInt {
		return 0, ErrMalformedResponse
	}
	return int(v), nil
}

func eventReqBool(m map[string]jsontext.Value, key string) (bool, error) {
	raw, ok := m[key]
	if !ok {
		return false, ErrMalformedResponse
	}
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return false, ErrMalformedResponse
	}
	return v, nil
}

func eventReqNonEmptyString(m map[string]jsontext.Value, key string) (string, error) {
	raw, ok := m[key]
	if !ok {
		return "", ErrMalformedResponse
	}
	v, present, _, err := decodeAttribute[string](raw)
	if err != nil || !present || v == "" {
		return "", ErrMalformedResponse
	}
	return v, nil
}

func eventOptInt64(raw jsontext.Value) (*int64, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	v, ok, _, err := DecodePxgInt64(raw)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, nil
	}
	return &v, nil
}

func eventOptString(raw jsontext.Value) (*string, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, false, nil
	}
	v, ok, _, err := decodeAttribute[string](raw)
	if err != nil {
		return nil, false, err
	}
	if !ok {
		return nil, false, nil
	}
	return &v, true, nil
}

func eventOptBool(raw jsontext.Value) (*bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, ErrMalformedResponse
	}
	return &v, nil
}

func eventOptDateTime(raw jsontext.Value) (*time.Time, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() == '{' {
		var wrapped struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "datetime" {
			return nil, ErrMalformedResponse
		}
		t, err := time.Parse(time.RFC3339, wrapped.Value)
		if err != nil {
			return nil, ErrMalformedResponse
		}
		return &t, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return nil, ErrMalformedResponse
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, ErrMalformedResponse
	}
	return &t, nil
}

func eventOptStringSlice(raw jsontext.Value) ([]string, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

func eventDecodeEventRecord(m map[string]jsontext.Value) (EventRecord, error) {
	rec := EventRecord{Raw: m}
	var err error
	if rec.EventDBID, err = eventOptInt64(m["event_db_id"]); err != nil {
		return EventRecord{}, err
	}
	if rec.EventID, err = eventOptInt64(m["event_id"]); err != nil {
		return EventRecord{}, err
	}
	if rec.EventType, _, err = eventOptString(m["event_type"]); err != nil {
		return EventRecord{}, err
	}
	if rec.EventTypeName, _, err = eventOptString(m["event_type_display_name"]); err != nil {
		return EventRecord{}, err
	}
	if rec.RiseTime, err = eventOptDateTime(m["rise_time"]); err != nil {
		return EventRecord{}, err
	}
	if rec.RegisteredAt, err = eventOptDateTime(m["registration_time"]); err != nil {
		return EventRecord{}, err
	}
	if rec.HostDN, _, err = eventOptString(m["hostdn"]); err != nil {
		return EventRecord{}, err
	}
	if rec.HostName, _, err = eventOptString(m["hostname"]); err != nil {
		return EventRecord{}, err
	}
	if rec.GroupID, err = eventOptInt64(m["group_id"]); err != nil {
		return EventRecord{}, err
	}
	if rec.GroupName, _, err = eventOptString(m["group_name"]); err != nil {
		return EventRecord{}, err
	}
	if rec.ProductName, _, err = eventOptString(m["product_name"]); err != nil {
		return EventRecord{}, err
	}
	if rec.ProductVer, _, err = eventOptString(m["product_version"]); err != nil {
		return EventRecord{}, err
	}
	if rec.TaskDisplay, _, err = eventOptString(m["task_display_name"]); err != nil {
		return EventRecord{}, err
	}
	if rec.Severity, err = eventOptInt64(m["GNRL_EA_SEVERITY"]); err != nil {
		return EventRecord{}, err
	}
	if rec.Description, _, err = eventOptString(m["GNRL_EA_DESCRIPTION"]); err != nil {
		return EventRecord{}, err
	}
	if rec.Param1, _, err = eventOptString(m["GNRL_EA_PARAM_1"]); err != nil {
		return EventRecord{}, err
	}
	if rec.Param2, _, err = eventOptString(m["GNRL_EA_PARAM_2"]); err != nil {
		return EventRecord{}, err
	}
	return rec, nil
}

func eventDecodeQueryRecord(m map[string]jsontext.Value) (QueryRecord, error) {
	id, err := eventOptInt64(m[AttrQueryID])
	if err != nil {
		return QueryRecord{}, err
	}
	rawType, err := eventOptInt64(m[AttrQueryType])
	if err != nil {
		return QueryRecord{}, err
	}
	guid, _, err := eventOptString(m[AttrQueryGUID])
	if err != nil {
		return QueryRecord{}, err
	}
	var data map[string]jsontext.Value
	if rawData, ok := m[AttrQueryData]; ok && rawData.Kind() != 'n' {
		data, err = eventUnwrapParams(rawData)
		if err != nil {
			return QueryRecord{}, err
		}
	}
	rec := QueryRecord{ID: id, Data: data}
	if rawType != nil {
		qt := QueryType(*rawType)
		rec.Type = &qt
	}
	if guid != nil {
		rec.GUID = *guid
	}
	return rec, nil
}

func eventDecodeReportSummary(m map[string]jsontext.Value) (ReportSummary, error) {
	id, err := eventOptInt64(m[AttrReportID])
	if err != nil || id == nil {
		return ReportSummary{}, ErrMalformedResponse
	}
	rtype, err := eventOptInt64(m[AttrReportType])
	if err != nil || rtype == nil {
		return ReportSummary{}, ErrMalformedResponse
	}
	dn, _, err := eventOptString(m[AttrReportDN])
	if err != nil {
		return ReportSummary{}, err
	}
	gid, err := eventOptInt64(m[AttrReportGroupID])
	if err != nil {
		return ReportSummary{}, err
	}
	created, err := eventOptDateTime(m[AttrReportCreated])
	if err != nil {
		return ReportSummary{}, err
	}
	modified, err := eventOptDateTime(m[AttrReportModified])
	if err != nil {
		return ReportSummary{}, err
	}
	var extra map[string]jsontext.Value
	if raw, ok := m[AttrReportExtraData]; ok && raw.Kind() != 'n' {
		extra, err = eventUnwrapParams(raw)
		if err != nil {
			return ReportSummary{}, err
		}
	}
	s := ReportSummary{
		ID:        *id,
		Type:      *rtype,
		Created:   created,
		Modified:  modified,
		ExtraData: extra,
	}
	if dn != nil {
		s.DisplayName = *dn
	}
	if gid != nil {
		s.GroupID = *gid
	}
	return s, nil
}

func eventDecodeOrderArray(raw jsontext.Value) ([]EventOrderField, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := eventDecodeParamsArray(raw)
	if err != nil {
		return nil, err
	}
	out := make([]EventOrderField, 0, len(items))
	for _, item := range items {
		name, _, err := eventOptString(item["Name"])
		if err != nil || name == nil {
			return nil, ErrMalformedResponse
		}
		asc, err := eventOptBool(item["Asc"])
		if err != nil {
			return nil, ErrMalformedResponse
		}
		field := EventOrderField{Name: *name}
		if asc != nil {
			field.Asc = *asc
		}
		out = append(out, field)
	}
	return out, nil
}

// IsQueryNotFound reports whether err is KLQRS 2401 (query not found).
func IsQueryNotFound(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	return te.PxgError.Module == "KLQRS" && te.PxgError.Code == 2401
}

// IsReportTypeNotFound reports whether err is KLRPT 1521 (report type not found).
func IsReportTypeNotFound(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	return te.PxgError.Module == "KLRPT" && te.PxgError.Code == 1521
}

// IsRetrievePeriodTooSmall reports whether ConEvents.Retrieve returned KLSTD 1195.
func IsRetrievePeriodTooSmall(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	return te.PxgError.Module == "KLSTD" && te.PxgError.Code == 1195
}
