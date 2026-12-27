package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"strings"
	"time"
)

const (
	MethodReportEnumTypes           = "/api/v1.0/ReportManager.EnumReportTypes"
	MethodReportGetTypeDetailedInfo = "/api/v1.0/ReportManager.GetReportTypeDetailedInfo"
	MethodReportEnumReports         = "/api/v1.0/ReportManager.EnumReports"
	MethodReportGetInfo             = "/api/v1.0/ReportManager.GetReportInfo"
	MethodReportGetDefaultInfo      = "/api/v1.0/ReportManager.GetDefaultReportInfo"
	MethodReportAdd                 = "/api/v1.0/ReportManager.AddReport"
	MethodReportUpdate              = "/api/v1.0/ReportManager.UpdateReport"
	MethodReportRemove              = "/api/v1.0/ReportManager.RemoveReport"
	MethodReportExecuteAsync        = "/api/v1.0/ReportManager.ExecuteReportAsync"
	MethodReportExecuteAsyncGetData = "/api/v1.0/ReportManager.ExecuteReportAsyncGetData"
	MethodReportExecuteAsyncCancel  = "/api/v1.0/ReportManager.ExecuteReportAsyncCancel"
	MethodReportCreateChartPNG      = "/api/v1.0/ReportManager.CreateChartPNG"
	MethodReportGetIds              = "/api/v1.0/ReportManager.GetReportIds"
	MethodReportGetCommonData       = "/api/v1.0/ReportManager.GetReportCommonData"
	MethodReportGetConstantOutput   = "/api/v1.0/ReportManager.GetConstantOutputForReportType"
	MethodReportRequestStats        = "/api/v1.0/ReportManager.RequestStatisticsData"
	MethodReportCancelStatsRequest  = "/api/v1.0/ReportManager.CancelStatisticsRequest"
	MethodReportGetStatsData        = "/api/v1.0/ReportManager.GetStatisticsData"
	MethodReportCollectStatsAsync   = "/api/v1.0/ReportManager.CollectStatisticsAsync"
	MethodReportCollectStatsCancel  = "/api/v1.0/ReportManager.CollectStatisticsAsyncCancel"
	MethodReportCollectStatsGetData = "/api/v1.0/ReportManager.CollectStatisticsAsyncGetData"
	MethodReportGetFilterSettings   = "/api/v1.0/ReportManager.GetFilterSettings"
	MethodReportCancelWaitSlaves    = "/api/v1.0/ReportManager.ExecuteReportAsyncCancelWaitingForSlaves"
	MethodReportResetStatsData      = "/api/v1.0/ReportManager.ResetStatisticsData"
	MethodReportGetAvailableDash    = "/api/v1.0/ReportManager.GetAvailableDashboards"
	AttrReportID                    = "RPT_ID"
	AttrReportType                  = "RPT_TYPE"
	AttrReportDN                    = "RPT_DN"
	AttrReportGroupID               = "RPT_GROUP_ID"
	AttrReportCreated               = "RPT_CREATED"
	AttrReportModified              = "RPT_MODIFIED"
	AttrReportExtraData             = "RPT_EXTRA_DATA"
	AttrReportDescr                 = "RPT_DESCR"
	AttrReportFields                = "RPT_FIELDS"
	AttrReportSummFields            = "RPT_SUMM_FIELDS"
	AttrReportTotals                = "RPT_TOTALS"
	AttrReportAcceptComps           = "RPT_ACCEPT_COMPS_LIST"
	AttrReportAcceptTime            = "RPT_ACCEPT_TIME_INTERVAL"
	AttrReportDaysBefore            = "RPT_DAYS_BEFORE_CREATION"
	AttrReportMaxRecords            = "RPT_MAX_RECORDS"
	AttrReportPictureType           = "RPT_PICTURE_TYPE"
	AttrReportTimeInterval          = "RPT_TIME_INTERVAL_TYPE"
	AttrReportHosts                 = "RPT_HOSTS"
	AttrReportOrder                 = "RPT_ORDER"
	AttrReportSummOrder             = "RPT_SUMM_ORDER"
)

// ReportTypeSummary represents an item from ReportManager.EnumReportTypes.
type ReportTypeSummary struct {
	Type        int64
	DisplayName string
}

// ReportTypeDetails represents ReportManager.GetReportTypeDetailedInfo.
type ReportTypeDetails struct {
	AcceptComputersList bool
	AcceptTimeInterval  bool
	Description         string
	Fields              []string
	SummaryFields       []string
	Totals              []string
	ExtraData           map[string]jsontext.Value
}

// ReportSummary represents common fields from EnumReports / GetReportCommonData / GetReportInfo.
type ReportSummary struct {
	ID          int64
	Type        int64
	DisplayName string
	GroupID     int64
	Created     *time.Time
	Modified    *time.Time
	ExtraData   map[string]jsontext.Value
}

// ReportInfo represents full report configuration from GetReportInfo / GetDefaultReportInfo.
type ReportInfo struct {
	Summary          ReportSummary
	DaysBeforeCreate *int64
	MaxRecords       *int64
	PictureType      *int64
	TimeIntervalType *int64
	Fields           []string
	SummaryFields    []string
	Totals           []string
	Hosts            []string
	Order            []EventOrderField
	SummaryOrder     []EventOrderField
}

// ReportChunk holds ReportManager.ExecuteReportAsyncGetData output.
type ReportChunk struct {
	XMLData      []byte
	DataSizeRest int64
	ChartData    map[string]jsontext.Value
}

func BuildReportByTypeRequest(reportType int) (map[string]any, error) {
	if reportType < 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"lReportType": reportType}, nil
}

func BuildReportByIDRequest(reportID int) (map[string]any, error) {
	if reportID <= 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"lReportId": reportID}, nil
}

func BuildReportAddRequest(info map[string]any) (map[string]any, error) {
	if len(info) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"pReportInfo": info}, nil
}

func BuildReportUpdateRequest(reportID int, info map[string]any) (map[string]any, error) {
	if reportID <= 0 || len(info) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"lReportId": reportID, "pReportInfo": info}, nil
}

func BuildReportExecuteAsyncRequest(reportID int, options map[string]any) (map[string]any, error) {
	if reportID <= 0 {
		return nil, ErrInvalidTransportCfg
	}
	if options == nil {
		options = map[string]any{}
	}
	return map[string]any{"lReportId": reportID, "pOptions": options}, nil
}

func BuildReportExecuteAsyncGetDataRequest(requestID string, chunkSize int) (map[string]any, error) {
	if strings.TrimSpace(requestID) == "" || chunkSize <= 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"strRequestId": requestID, "nChunkSize": chunkSize}, nil
}

func BuildReportRequestIDRequest(requestID string) (map[string]any, error) {
	if strings.TrimSpace(requestID) == "" {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"strRequestId": requestID}, nil
}

// BuildReportCollectStatsRequestIDRequest uses wstrRequestId (required by
// CollectStatisticsAsyncGetData / CollectStatisticsAsyncCancel).
func BuildReportCollectStatsRequestIDRequest(requestID string) (map[string]any, error) {
	if strings.TrimSpace(requestID) == "" {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"wstrRequestId": requestID}, nil
}

func BuildReportConstantOutputRequest(reportType int, target ReportXMLTarget) (map[string]any, error) {
	if reportType < 0 || (target != ReportXMLTargetHTML && target != ReportXMLTargetExcelXML) {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"lReportType": reportType, "lXmlTargetType": int(target)}, nil
}

func BuildReportCreateChartPNGRequest(chartData, options map[string]any) (map[string]any, error) {
	if len(chartData) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	if options == nil {
		options = map[string]any{}
	}
	return map[string]any{"pChartData": chartData, "pOptions": options}, nil
}

func BuildReportStatsParamsRequest(params map[string]any) (map[string]any, error) {
	if params == nil {
		params = map[string]any{}
	}
	return map[string]any{"pRequestParams": params}, nil
}

func DecodeReportTypesEnvelope(env Envelope) ([]ReportTypeSummary, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := eventDecodeParamsArray(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]ReportTypeSummary, 0, len(items))
	for _, item := range items {
		t, err := eventOptInt64(item[AttrReportType])
		if err != nil || t == nil {
			return nil, ErrMalformedResponse
		}
		dn, _, err := eventOptString(item[AttrReportDN])
		if err != nil {
			return nil, err
		}
		name := ""
		if dn != nil {
			name = *dn
		}
		out = append(out, ReportTypeSummary{Type: *t, DisplayName: name})
	}
	return out, nil
}

func DecodeReportTypeDetailedInfoEnvelope(env Envelope) (ReportTypeDetails, error) {
	m, err := eventUnwrapRetValParams(env)
	if err != nil {
		return ReportTypeDetails{}, err
	}
	comps, err := eventOptBool(m[AttrReportAcceptComps])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	interval, err := eventOptBool(m[AttrReportAcceptTime])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	descr, _, err := eventOptString(m[AttrReportDescr])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	fields, err := eventOptStringSlice(m[AttrReportFields])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	summ, err := eventOptStringSlice(m[AttrReportSummFields])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	totals, err := eventOptStringSlice(m[AttrReportTotals])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	var extra map[string]jsontext.Value
	if raw, ok := m[AttrReportExtraData]; ok && raw.Kind() != 'n' {
		extra, err = eventUnwrapParams(raw)
		if err != nil {
			return ReportTypeDetails{}, err
		}
	}
	out := ReportTypeDetails{
		Fields:        fields,
		SummaryFields: summ,
		Totals:        totals,
		ExtraData:     extra,
	}
	if comps != nil {
		out.AcceptComputersList = *comps
	}
	if interval != nil {
		out.AcceptTimeInterval = *interval
	}
	if descr != nil {
		out.Description = *descr
	}
	return out, nil
}

func DecodeReportsListEnvelope(env Envelope) ([]ReportSummary, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := eventDecodeParamsArray(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]ReportSummary, 0, len(items))
	for _, item := range items {
		s, err := eventDecodeReportSummary(item)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func DecodeReportCommonDataEnvelope(env Envelope) (ReportSummary, error) {
	m, err := eventUnwrapRetValParams(env)
	if err != nil {
		return ReportSummary{}, err
	}
	return eventDecodeReportSummary(m)
}

func DecodeReportInfoEnvelope(env Envelope) (ReportInfo, error) {
	m, err := eventUnwrapRetValParams(env)
	if err != nil {
		return ReportInfo{}, err
	}
	summary, err := eventDecodeReportSummary(m)
	if err != nil {
		return ReportInfo{}, err
	}
	days, err := eventOptInt64(m[AttrReportDaysBefore])
	if err != nil {
		return ReportInfo{}, err
	}
	maxRec, err := eventOptInt64(m[AttrReportMaxRecords])
	if err != nil {
		return ReportInfo{}, err
	}
	picType, err := eventOptInt64(m[AttrReportPictureType])
	if err != nil {
		return ReportInfo{}, err
	}
	intervalType, err := eventOptInt64(m[AttrReportTimeInterval])
	if err != nil {
		return ReportInfo{}, err
	}
	fields, err := eventOptStringSlice(m[AttrReportFields])
	if err != nil {
		return ReportInfo{}, err
	}
	summ, err := eventOptStringSlice(m[AttrReportSummFields])
	if err != nil {
		return ReportInfo{}, err
	}
	totals, err := eventOptStringSlice(m[AttrReportTotals])
	if err != nil {
		return ReportInfo{}, err
	}
	hosts, err := eventOptStringSlice(m[AttrReportHosts])
	if err != nil {
		return ReportInfo{}, err
	}
	order, err := eventDecodeOrderArray(m[AttrReportOrder])
	if err != nil {
		return ReportInfo{}, err
	}
	summOrder, err := eventDecodeOrderArray(m[AttrReportSummOrder])
	if err != nil {
		return ReportInfo{}, err
	}
	return ReportInfo{
		Summary:          summary,
		DaysBeforeCreate: days,
		MaxRecords:       maxRec,
		PictureType:      picType,
		TimeIntervalType: intervalType,
		Fields:           fields,
		SummaryFields:    summ,
		Totals:           totals,
		Hosts:            hosts,
		Order:            order,
		SummaryOrder:     summOrder,
	}, nil
}

func DecodeReportRequestIDResponse(body []byte) (string, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return "", err
	}
	return eventReqNonEmptyString(m, "strRequestId")
}

func DecodeReportCollectStatsRequestIDResponse(body []byte) (string, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return "", err
	}
	return eventReqNonEmptyString(m, "wstrRequestId")
}

func DecodeReportExecuteAsyncGetDataResponse(body []byte) (ReportChunk, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return ReportChunk{}, err
	}
	rest, err := eventOptInt64(m["nDataSizeRest"])
	if err != nil || rest == nil || *rest < 0 {
		return ReportChunk{}, ErrMalformedResponse
	}
	var xmlBytes []byte
	if rawXML, ok := m["pXmlData"]; ok && rawXML.Kind() != 'n' {
		var s string
		if err := json.Unmarshal(rawXML, &s); err != nil {
			return ReportChunk{}, ErrMalformedResponse
		}
		if s != "" {
			xmlBytes, err = base64.StdEncoding.DecodeString(s)
			if err != nil {
				return ReportChunk{}, ErrMalformedResponse
			}
		}
	}
	var chart map[string]jsontext.Value
	if rawChart, ok := m["pChartData"]; ok && rawChart.Kind() != 'n' {
		chart, err = eventUnwrapParams(rawChart)
		if err != nil {
			return ReportChunk{}, err
		}
	}
	return ReportChunk{XMLData: xmlBytes, DataSizeRest: *rest, ChartData: chart}, nil
}

func DecodeReportCreateChartPNGResponse(body []byte) ([]byte, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return nil, err
	}
	b64, err := eventReqNonEmptyString(m, "pPngData")
	if err != nil {
		return nil, err
	}
	b, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return nil, ErrMalformedResponse
	}
	return b, nil
}

func DecodeReportStatsResultResponse(body []byte) (map[string]jsontext.Value, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return nil, err
	}
	raw, ok := m["pResultData"]
	if !ok {
		return nil, ErrMalformedResponse
	}
	return eventUnwrapParams(raw)
}

// BuildReportTypeDetailedInfoRequest uses lReportTypeId (required by KSC 17;
// wrong key names silently default to report type 0).
func BuildReportTypeDetailedInfoRequest(reportTypeID int) (map[string]any, error) {
	if reportTypeID < 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"lReportTypeId": reportTypeID}, nil
}

// ReportXMLTarget selects the XSLT target format for GetConstantOutputForReportType.
type ReportXMLTarget int

const (
	ReportXMLTargetHTML     ReportXMLTarget = 0
	ReportXMLTargetExcelXML ReportXMLTarget = 1
)
