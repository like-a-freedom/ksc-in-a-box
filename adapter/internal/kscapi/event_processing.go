package kscapi

import (
	jsontext "encoding/json/jsontext"
	"strings"
	"time"
)

const (
	MethodEventProcGetRecordCount  = "/api/v1.0/EventProcessing.GetRecordCount"
	MethodEventProcGetRecordRange  = "/api/v1.0/EventProcessing.GetRecordRange"
	MethodEventProcInitiateDelete  = "/api/v1.0/EventProcessing.InitiateDelete"
	MethodEventProcCancelDelete    = "/api/v1.0/EventProcessing.CancelDelete"
	MethodEventProcReleaseIterator = "/api/v1.0/EventProcessing.ReleaseIterator"
	MethodEventProcCreate          = "/api/v1.0/EventProcessingFactory.CreateEventProcessing"
	MethodEventProcCreate2         = "/api/v1.0/EventProcessingFactory.CreateEventProcessing2"
	MethodEventProcCreateForHost   = "/api/v1.0/EventProcessingFactory.CreateEventProcessingForHost"
	MethodEventProcCreateForHost2  = "/api/v1.0/EventProcessingFactory.CreateEventProcessingForHost2"
	AttrEventRangeArray            = "KLEVP_EVENT_RANGE_ARRAY"
)

// EventOrderField encodes one typed vecFieldsToOrder entry.
type EventOrderField struct {
	Name string
	Asc  bool
}

// EventRecord captures verified fields returned by EventProcessing.GetRecordRange.
type EventRecord struct {
	EventDBID     *int64
	EventID       *int64
	EventType     *string
	EventTypeName *string
	RiseTime      *time.Time
	RegisteredAt  *time.Time
	HostDN        *string
	HostName      *string
	GroupID       *int64
	GroupName     *string
	ProductName   *string
	ProductVer    *string
	TaskDisplay   *string
	Severity      *int64
	Description   *string
	Param1        *string
	Param2        *string
	Raw           map[string]jsontext.Value
}

func BuildEventProcessingCreateRequest(fields []string, order []EventOrderField, lifetimeSec int, params map[string]any) (map[string]any, error) {
	normFields, err := eventValidateEventFields(fields)
	if err != nil {
		return nil, err
	}
	if !eventValidLifetime(lifetimeSec) {
		return nil, ErrInvalidTransportCfg
	}
	req := map[string]any{
		"vecFieldsToReturn": normFields,
		"vecFieldsToOrder":  eventEncodeOrderFields(order),
		"lifetimeSec":       lifetimeSec,
	}
	if params != nil {
		req["pParams"] = params
	}
	return req, nil
}

func BuildEventProcessingCreate2Request(filter map[string]any, fields []string, order []EventOrderField, lifetimeSec int, params map[string]any) (map[string]any, error) {
	req, err := BuildEventProcessingCreateRequest(fields, order, lifetimeSec, params)
	if err != nil {
		return nil, err
	}
	if filter == nil {
		filter = map[string]any{}
	}
	req["pFilter"] = filter
	return req, nil
}

func BuildEventProcessingForHostRequest(hostName, product, version string, fields []string, order []EventOrderField, lifetimeSec int) (map[string]any, error) {
	if strings.TrimSpace(hostName) == "" {
		return nil, ErrInvalidTransportCfg
	}
	req, err := BuildEventProcessingCreateRequest(fields, order, lifetimeSec, nil)
	if err != nil {
		return nil, err
	}
	req["strHostName"] = hostName
	req["strProduct"] = product
	req["strVersion"] = version
	return req, nil
}

func BuildEventProcessingForHost2Request(hostName, product, version string, filter map[string]any, fields []string, order []EventOrderField, lifetimeSec int) (map[string]any, error) {
	req, err := BuildEventProcessingForHostRequest(hostName, product, version, fields, order, lifetimeSec)
	if err != nil {
		return nil, err
	}
	if filter == nil {
		filter = map[string]any{}
	}
	req["pFilter"] = filter
	return req, nil
}

func BuildEventProcessingIteratorRequest(iteratorID string) (map[string]any, error) {
	if strings.TrimSpace(iteratorID) == "" {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"strIteratorId": iteratorID}, nil
}

// BuildEventProcessingRangeRequest constructs EventProcessing.GetRecordRange.
// On KSC Linux 17.0.0.3992, nStart and nEnd are 0-based inclusive bounds.
func BuildEventProcessingRangeRequest(iteratorID string, start, end int) (map[string]any, error) {
	if strings.TrimSpace(iteratorID) == "" || start < 0 || end < start {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"strIteratorId": iteratorID, "nStart": start, "nEnd": end}, nil
}

func BuildEventProcessingDeleteRequest(iteratorID string, settings map[string]any) (map[string]any, error) {
	if strings.TrimSpace(iteratorID) == "" {
		return nil, ErrInvalidTransportCfg
	}
	if settings == nil {
		settings = map[string]any{}
	}
	return map[string]any{"strIteratorId": iteratorID, "pSettings": settings}, nil
}

func DecodeEventIteratorResponse(body []byte) (string, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return "", err
	}
	return eventReqNonEmptyString(m, "strIteratorId")
}

func DecodeEventRangeResponse(body []byte) ([]EventRecord, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return nil, err
	}
	rawParams, ok := m["pParamsEvents"]
	if !ok {
		return nil, ErrMalformedResponse
	}
	inner, err := eventUnwrapParams(rawParams)
	if err != nil {
		return nil, err
	}
	rawArr, ok := inner[AttrEventRangeArray]
	if !ok || rawArr.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	rows, err := eventDecodeParamsArray(rawArr)
	if err != nil {
		return nil, err
	}
	out := make([]EventRecord, 0, len(rows))
	for _, row := range rows {
		rec, err := eventDecodeEventRecord(row)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

// eventAllowedFields lists event field names verified live on KSC Linux
// 17.0.0.3992 to return rows in EventProcessing.GetRecordRange. Passing any
// unknown field name causes KSC to return an empty array with HTTP 200.
var eventAllowedFields = map[string]struct{}{
	"event_db_id":             {},
	"event_id":                {},
	"event_type":              {},
	"event_type_display_name": {},
	"rise_time":               {},
	"registration_time":       {},
	"hostdn":                  {},
	"hostname":                {},
	"group_id":                {},
	"group_name":              {},
	"product_name":            {},
	"product_version":         {},
	"task_display_name":       {},
	"GNRL_EA_SEVERITY":        {},
	"GNRL_EA_DESCRIPTION":     {},
	"GNRL_EA_PARAM_1":         {},
	"GNRL_EA_PARAM_2":         {},
}
