package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
)

const (
	MethodQueriesGetIds  = "/api/v1.0/QueriesStorage.GetQueryIds"
	MethodQueriesGetList = "/api/v1.0/QueriesStorage.GetQueries"
	MethodQueriesGet     = "/api/v1.0/QueriesStorage.GetQuery"
	MethodQueriesAdd     = "/api/v1.0/QueriesStorage.AddQuery"
	MethodQueriesUpdate  = "/api/v1.0/QueriesStorage.UpdateQuery"
	MethodQueriesDelete  = "/api/v1.0/QueriesStorage.DeleteQuery"
	MethodQueriesExport  = "/api/v1.0/QueriesStorage.ExportQuery"
	MethodQueriesImport  = "/api/v1.0/QueriesStorage.ImportQuery"
	AttrQueryID          = "KLQRS_QUERY_ID"
	AttrQueryGUID        = "KLQRS_QUERY_GUID"
	AttrQueryType        = "KLQRS_QUERY_TYPE"
	AttrQueryData        = "KLQRS_QUERY_DATA"
)

// QueryRecord represents one QueriesStorage entry.
// Note: GetQueries populates ID (omitting Type); GetQuery populates Type (omitting ID).
type QueryRecord struct {
	ID   *int64
	Type *QueryType
	GUID string
	Data map[string]jsontext.Value
}

func BuildQueriesByTypeRequest(qType QueryType) (map[string]any, error) {
	if qType != QueryTypeUnknown && qType != QueryTypeComputer && qType != QueryTypeEvent {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"eType": int(qType)}, nil
}

func BuildQueryByIDRequest(id int) (map[string]any, error) {
	if id <= 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"nId": id}, nil
}

func BuildAddQueryRequest(qType QueryType, data map[string]any) (map[string]any, error) {
	if (qType != QueryTypeComputer && qType != QueryTypeEvent) || len(data) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"eType": int(qType), "parData": data}, nil
}

func BuildUpdateQueryRequest(id int, data map[string]any) (map[string]any, error) {
	if id <= 0 || len(data) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"nId": id, "parData": data}, nil
}

func BuildImportQueryRequest(requiredType QueryType, data []byte) (map[string]any, error) {
	if (requiredType != QueryTypeComputer && requiredType != QueryTypeEvent) || len(data) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{
		"eRequiredType": int(requiredType),
		"pData":         base64.StdEncoding.EncodeToString(data),
	}, nil
}

func DecodeQueriesListEnvelope(env Envelope) ([]QueryRecord, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := eventDecodeParamsArray(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]QueryRecord, 0, len(items))
	for _, item := range items {
		rec, err := eventDecodeQueryRecord(item)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

func DecodeQueryEnvelope(env Envelope) (QueryRecord, error) {
	m, err := eventUnwrapRetValParams(env)
	if err != nil {
		return QueryRecord{}, err
	}
	return eventDecodeQueryRecord(m)
}

// QueryType identifies QueriesStorage query categories verified live.
type QueryType int

const (
	QueryTypeUnknown  QueryType = 0
	QueryTypeComputer QueryType = 1
	QueryTypeEvent    QueryType = 2
)

// ReportXMLTarget selects the XSLT target format for GetConstantOutputForReportType.
