package kscapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// KSC OpenAPI v1.0 method paths for W4: Events, notifications, SIEM, SMS,
// spam events, incidents, queries, and reports (67 methods total).
// Verified present via Limits.IsMethodPresent on KSC Linux 17.0.0.3992.
const (
	// ConEvents (5)
	MethodConEventsSubscribe                 = "/api/v1.0/ConEvents.Subscribe"
	MethodConEventsUnSubscribe               = "/api/v1.0/ConEvents.UnSubscribe"
	MethodConEventsRetrieve                  = "/api/v1.0/ConEvents.Retrieve"
	MethodConEventsIsServiceConsoleAvailable = "/api/v1.0/ConEvents.IsServiceConsoleAvailable"
	MethodConEventsIsAnyServiceConsoleAvail  = "/api/v1.0/ConEvents.IsAnyServiceConsoleAvailable"

	// EventNotificationProperties (5)
	MethodEventNotifGetDefaultSettings    = "/api/v1.0/EventNotificationProperties.GetDefaultSettings"
	MethodEventNotifSetDefaultSettings    = "/api/v1.0/EventNotificationProperties.SetDefaultSettings"
	MethodEventNotifTestNotification      = "/api/v1.0/EventNotificationProperties.TestNotification"
	MethodEventNotifGetNotificationLimits = "/api/v1.0/EventNotificationProperties.GetNotificationLimits"
	MethodEventNotifSetNotificationLimits = "/api/v1.0/EventNotificationProperties.SetNotificationLimits"

	// EventProcessing (5)
	MethodEventProcGetRecordCount  = "/api/v1.0/EventProcessing.GetRecordCount"
	MethodEventProcGetRecordRange  = "/api/v1.0/EventProcessing.GetRecordRange"
	MethodEventProcInitiateDelete  = "/api/v1.0/EventProcessing.InitiateDelete"
	MethodEventProcCancelDelete    = "/api/v1.0/EventProcessing.CancelDelete"
	MethodEventProcReleaseIterator = "/api/v1.0/EventProcessing.ReleaseIterator"

	// EventProcessingFactory (4)
	MethodEventProcCreate         = "/api/v1.0/EventProcessingFactory.CreateEventProcessing"
	MethodEventProcCreate2        = "/api/v1.0/EventProcessingFactory.CreateEventProcessing2"
	MethodEventProcCreateForHost  = "/api/v1.0/EventProcessingFactory.CreateEventProcessingForHost"
	MethodEventProcCreateForHost2 = "/api/v1.0/EventProcessingFactory.CreateEventProcessingForHost2"

	// KillChain (2)
	MethodKillChainGetByIDs  = "/api/v1.0/KillChain.GetByIDs"
	MethodKillChainGetByIDs2 = "/api/v1.0/KillChain.GetByIDs2"

	// SiemExport (3)
	MethodSiemExportSetSettings  = "/api/v1.0/SiemExport.SetSiemSettings"
	MethodSiemExportGetSettings  = "/api/v1.0/SiemExport.GetSiemSettings"
	MethodSiemExportTestSettings = "/api/v1.0/SiemExport.TestSiemSettings"

	// SmsSenders (2)
	MethodSmsSendersAllow      = "/api/v1.0/SmsSenders.AllowSenders"
	MethodSmsSendersHasAllowed = "/api/v1.0/SmsSenders.HasAllowedSenders"

	// SpamEvents (4)
	MethodSpamEventsGetList         = "/api/v1.0/SpamEvents.GetSpamList"
	MethodSpamEventsRemove          = "/api/v1.0/SpamEvents.RemoveFromSpamList"
	MethodSpamEventsAddExclusion    = "/api/v1.0/SpamEvents.AddToExclusion"
	MethodSpamEventsRemoveExclusion = "/api/v1.0/SpamEvents.RemoveFromExclusion"

	// HostGroup incidents (4)
	MethodHostGroupFindIncidents  = "/api/v1.0/HostGroup.FindIncidents"
	MethodHostGroupAddIncident    = "/api/v1.0/HostGroup.AddIncident"
	MethodHostGroupUpdateIncident = "/api/v1.0/HostGroup.UpdateIncident"
	MethodHostGroupDeleteIncident = "/api/v1.0/HostGroup.DeleteIncident"

	// QueriesStorage (8)
	MethodQueriesGetIds  = "/api/v1.0/QueriesStorage.GetQueryIds"
	MethodQueriesGetList = "/api/v1.0/QueriesStorage.GetQueries"
	MethodQueriesGet     = "/api/v1.0/QueriesStorage.GetQuery"
	MethodQueriesAdd     = "/api/v1.0/QueriesStorage.AddQuery"
	MethodQueriesUpdate  = "/api/v1.0/QueriesStorage.UpdateQuery"
	MethodQueriesDelete  = "/api/v1.0/QueriesStorage.DeleteQuery"
	MethodQueriesExport  = "/api/v1.0/QueriesStorage.ExportQuery"
	MethodQueriesImport  = "/api/v1.0/QueriesStorage.ImportQuery"

	// ReportManager (25)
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
)

// Attribute names verified on KSC Linux 17.0.0.3992.
const (
	// Live KSC typo in EventNotificationProperties.GetDefaultSettings response.
	AttrNotifEventTypeLive = "KLEVP_ND_EVETN_TYPE"

	AttrNotifMaxEventsPerPeriod = "KLEVP_MAX_EVENTS_TO_SEND_PER_PERIOD"
	AttrNotifTestPeriod         = "KLEVP_TEST_PERIOD_TO_SEND_EVENTS"

	AttrEventRangeArray = "KLEVP_EVENT_RANGE_ARRAY"

	AttrQueryID   = "KLQRS_QUERY_ID"
	AttrQueryGUID = "KLQRS_QUERY_GUID"
	AttrQueryType = "KLQRS_QUERY_TYPE"
	AttrQueryData = "KLQRS_QUERY_DATA"

	AttrReportID           = "RPT_ID"
	AttrReportType         = "RPT_TYPE"
	AttrReportDN           = "RPT_DN"
	AttrReportGroupID      = "RPT_GROUP_ID"
	AttrReportCreated      = "RPT_CREATED"
	AttrReportModified     = "RPT_MODIFIED"
	AttrReportExtraData    = "RPT_EXTRA_DATA"
	AttrReportDescr        = "RPT_DESCR"
	AttrReportFields       = "RPT_FIELDS"
	AttrReportSummFields   = "RPT_SUMM_FIELDS"
	AttrReportTotals       = "RPT_TOTALS"
	AttrReportAcceptComps  = "RPT_ACCEPT_COMPS_LIST"
	AttrReportAcceptTime   = "RPT_ACCEPT_TIME_INTERVAL"
	AttrReportDaysBefore   = "RPT_DAYS_BEFORE_CREATION"
	AttrReportMaxRecords   = "RPT_MAX_RECORDS"
	AttrReportPictureType  = "RPT_PICTURE_TYPE"
	AttrReportTimeInterval = "RPT_TIME_INTERVAL_TYPE"
	AttrReportHosts        = "RPT_HOSTS"
	AttrReportOrder        = "RPT_ORDER"
	AttrReportSummOrder    = "RPT_SUMM_ORDER"
)

// QueryType identifies QueriesStorage query categories verified live.
type QueryType int

const (
	QueryTypeUnknown  QueryType = 0
	QueryTypeComputer QueryType = 1
	QueryTypeEvent    QueryType = 2
)

// ReportXMLTarget selects the XSLT target format for GetConstantOutputForReportType.
type ReportXMLTarget int

const (
	ReportXMLTargetHTML     ReportXMLTarget = 0
	ReportXMLTargetExcelXML ReportXMLTarget = 1
)

// w4EventAllowedFields lists event field names verified live on KSC Linux
// 17.0.0.3992 to return rows in EventProcessing.GetRecordRange. Passing any
// unknown field name causes KSC to return an empty array with HTTP 200.
var w4EventAllowedFields = map[string]struct{}{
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

// W4 error classification helpers.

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

// W4 method registry helper returning policies for all 67 methods.
func w4EventMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// ConEvents (5)
		MethodConEventsSubscribe:                 {replayUnsafe: true, rawDecode: true},
		MethodConEventsUnSubscribe:               {replayUnsafe: true, ackOnly: true},
		MethodConEventsRetrieve:                  {replayUnsafe: true, rawDecode: true},
		MethodConEventsIsServiceConsoleAvailable: {},
		MethodConEventsIsAnyServiceConsoleAvail:  {},

		// EventNotificationProperties (5)
		MethodEventNotifGetDefaultSettings:    {},
		MethodEventNotifSetDefaultSettings:    {replayUnsafe: true, ackOnly: true},
		MethodEventNotifTestNotification:      {replayUnsafe: true, ackOnly: true},
		MethodEventNotifGetNotificationLimits: {},
		MethodEventNotifSetNotificationLimits: {replayUnsafe: true, ackOnly: true},

		// EventProcessing (5)
		MethodEventProcGetRecordCount:  {},
		MethodEventProcGetRecordRange:  {rawDecode: true},
		MethodEventProcInitiateDelete:  {replayUnsafe: true, ackOnly: true},
		MethodEventProcCancelDelete:    {replayUnsafe: true, ackOnly: true},
		MethodEventProcReleaseIterator: {replayUnsafe: true, ackOnly: true},

		// EventProcessingFactory (4)
		MethodEventProcCreate:         {replayUnsafe: true, rawDecode: true},
		MethodEventProcCreate2:        {replayUnsafe: true, rawDecode: true},
		MethodEventProcCreateForHost:  {replayUnsafe: true, rawDecode: true},
		MethodEventProcCreateForHost2: {replayUnsafe: true, rawDecode: true},

		// KillChain (2)
		MethodKillChainGetByIDs:  {rawDecode: true},
		MethodKillChainGetByIDs2: {rawDecode: true},

		// SiemExport (3)
		MethodSiemExportSetSettings:  {replayUnsafe: true, ackOnly: true},
		MethodSiemExportGetSettings:  {},
		MethodSiemExportTestSettings: {replayUnsafe: true, ackOnly: true},

		// SmsSenders (2)
		MethodSmsSendersAllow:      {replayUnsafe: true, ackOnly: true},
		MethodSmsSendersHasAllowed: {},

		// SpamEvents (4)
		MethodSpamEventsGetList:         {},
		MethodSpamEventsRemove:          {replayUnsafe: true, ackOnly: true},
		MethodSpamEventsAddExclusion:    {replayUnsafe: true, ackOnly: true},
		MethodSpamEventsRemoveExclusion: {replayUnsafe: true, ackOnly: true},

		// HostGroup incidents (4)
		MethodHostGroupFindIncidents:  {replayUnsafe: true, rawDecode: true},
		MethodHostGroupAddIncident:    {replayUnsafe: true},
		MethodHostGroupUpdateIncident: {replayUnsafe: true, ackOnly: true},
		MethodHostGroupDeleteIncident: {replayUnsafe: true, ackOnly: true},

		// QueriesStorage (8)
		MethodQueriesGetIds:  {},
		MethodQueriesGetList: {},
		MethodQueriesGet:     {},
		MethodQueriesAdd:     {replayUnsafe: true},
		MethodQueriesUpdate:  {replayUnsafe: true, ackOnly: true},
		MethodQueriesDelete:  {replayUnsafe: true, ackOnly: true},
		MethodQueriesExport:  {},
		MethodQueriesImport:  {replayUnsafe: true},

		// ReportManager (25)
		MethodReportEnumTypes:           {},
		MethodReportGetTypeDetailedInfo: {},
		MethodReportEnumReports:         {},
		MethodReportGetInfo:             {},
		MethodReportGetDefaultInfo:      {},
		MethodReportAdd:                 {replayUnsafe: true},
		MethodReportUpdate:              {replayUnsafe: true, ackOnly: true},
		MethodReportRemove:              {replayUnsafe: true, ackOnly: true},
		MethodReportExecuteAsync:        {replayUnsafe: true, rawDecode: true},
		MethodReportExecuteAsyncGetData: {replayUnsafe: true, rawDecode: true},
		MethodReportExecuteAsyncCancel:  {replayUnsafe: true, ackOnly: true},
		MethodReportCreateChartPNG:      {rawDecode: true},
		MethodReportGetIds:              {},
		MethodReportGetCommonData:       {},
		MethodReportGetConstantOutput:   {},
		MethodReportRequestStats:        {replayUnsafe: true, rawDecode: true},
		MethodReportCancelStatsRequest:  {replayUnsafe: true, ackOnly: true},
		MethodReportGetStatsData:        {replayUnsafe: true, rawDecode: true},
		MethodReportCollectStatsAsync:   {replayUnsafe: true, rawDecode: true},
		MethodReportCollectStatsCancel:  {replayUnsafe: true, ackOnly: true},
		MethodReportCollectStatsGetData: {replayUnsafe: true, rawDecode: true},
		MethodReportGetFilterSettings:   {},
		MethodReportCancelWaitSlaves:    {replayUnsafe: true, ackOnly: true},
		MethodReportResetStatsData:      {replayUnsafe: true, ackOnly: true},
		MethodReportGetAvailableDash:    {},
	}
}

// --- Typed domain structs ---

// ConEventSubscription is the result of ConEvents.Subscribe.
type ConEventSubscription struct {
	SubscriptionID int
	PeriodMillis   int
}

// ConEventBatch is the result of ConEvents.Retrieve.
type ConEventBatch struct {
	HasMore      bool
	PeriodMillis int
	Events       []map[string]jsontext.Value
}

// NotificationSettings wraps EventNotificationProperties.GetDefaultSettings.
// Raw settings may carry SMTP or SMS gateway credentials and are redacted on format.
type NotificationSettings struct {
	Raw map[string]jsontext.Value `json:"-"`
}

func (NotificationSettings) String() string     { return "kscapi.NotificationSettings{[REDACTED]}" }
func (s NotificationSettings) GoString() string { return s.String() }

// NotificationLimits holds EventNotificationProperties.GetNotificationLimits values.
type NotificationLimits struct {
	MaxEventsPerPeriod int64
	TestPeriod         int64
}

// SiemSettings wraps SiemExport.GetSiemSettings. Raw fields may carry credentials or keys.
type SiemSettings struct {
	Raw map[string]jsontext.Value `json:"-"`
}

func (SiemSettings) String() string     { return "kscapi.SiemSettings{[REDACTED]}" }
func (s SiemSettings) GoString() string { return s.String() }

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

// KillChainResult holds KillChain.GetByIDs / GetByIDs2 output.
type KillChainResult struct {
	Data   []byte `json:"-"`
	Status int
}

func (k KillChainResult) String() string {
	return fmt.Sprintf("kscapi.KillChainResult{status:%d,bytes:%d}", k.Status, len(k.Data))
}
func (k KillChainResult) GoString() string { return k.String() }

// IncidentSearchResult holds HostGroup.FindIncidents output.
type IncidentSearchResult struct {
	Count    int64
	Accessor string
}

// QueryRecord represents one QueriesStorage entry.
// Note: GetQueries populates ID (omitting Type); GetQuery populates Type (omitting ID).
type QueryRecord struct {
	ID   *int64
	Type *QueryType
	GUID string
	Data map[string]jsontext.Value
}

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

// --- Request builders ---

func BuildConEventsSubscribeRequest(eventName string, filter map[string]any) (map[string]any, error) {
	if strings.TrimSpace(eventName) == "" {
		return nil, ErrInvalidTransportCfg
	}
	if filter == nil {
		filter = map[string]any{}
	}
	return map[string]any{"wstrEvent": eventName, "pFilter": filter}, nil
}

func BuildConEventsUnSubscribeRequest(subscriptionID int) (map[string]any, error) {
	if subscriptionID <= 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"nSubsId": subscriptionID}, nil
}

func BuildConEventsIsServiceConsoleAvailableRequest(prodName, prodVersion string) (map[string]any, error) {
	if strings.TrimSpace(prodName) == "" || strings.TrimSpace(prodVersion) == "" {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"wstrProdName": prodName, "wstrProdVersion": prodVersion}, nil
}

func BuildEventNotificationSetSettingsRequest(settings map[string]any) (map[string]any, error) {
	if settings == nil {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"pSettings": settings}, nil
}

func BuildEventNotificationTestRequest(notifType int, settings map[string]any) (map[string]any, error) {
	if settings == nil {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"eType": notifType, "pSettings": settings}, nil
}

func BuildEventProcessingCreateRequest(fields []string, order []EventOrderField, lifetimeSec int, params map[string]any) (map[string]any, error) {
	normFields, err := w4ValidateEventFields(fields)
	if err != nil {
		return nil, err
	}
	if !w4ValidLifetime(lifetimeSec) {
		return nil, ErrInvalidTransportCfg
	}
	req := map[string]any{
		"vecFieldsToReturn": normFields,
		"vecFieldsToOrder":  w4EncodeOrderFields(order),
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

func BuildKillChainGetByIDsRequest(hostID, elementID string) (map[string]any, error) {
	if strings.TrimSpace(hostID) == "" || strings.TrimSpace(elementID) == "" {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"wstrHostID": hostID, "wstrElementID": elementID}, nil
}

func BuildKillChainGetByIDs2Request(hostID, productName, productVersion, elementID string) (map[string]any, error) {
	req, err := BuildKillChainGetByIDsRequest(hostID, elementID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(productName) == "" || strings.TrimSpace(productVersion) == "" {
		return nil, ErrInvalidTransportCfg
	}
	req["wstrProductName"] = productName
	req["wstrProductVersion"] = productVersion
	return req, nil
}

func BuildSiemSettingsRequest(params map[string]any) (map[string]any, error) {
	if params == nil {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"pParams": params}, nil
}

func BuildSmsSendersAllowRequest(statuses map[string]any) (map[string]any, error) {
	if statuses == nil {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"pNewStatuses": statuses}, nil
}

func BuildSpamEventIDsRequest(ids []int64) (map[string]any, error) {
	if len(ids) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	cp := make([]int64, len(ids))
	copy(cp, ids)
	return map[string]any{"pArraySpamEventIds": cp}, nil
}

// BuildFindIncidentsRequest constructs HostGroup.FindIncidents.
// Uses pFieldsToReturn / pFieldsToOrder (not vecFieldsToReturn).
func BuildFindIncidentsRequest(filter string, fields []string, order []EventOrderField, lifetimeSec int) (map[string]any, error) {
	if len(fields) == 0 || !w4ValidLifetime(lifetimeSec) {
		return nil, ErrInvalidTransportCfg
	}
	outFields := make([]string, len(fields))
	for i, f := range fields {
		if strings.TrimSpace(f) == "" {
			return nil, ErrInvalidTransportCfg
		}
		outFields[i] = f
	}
	return map[string]any{
		"strFilter":       filter,
		"pFieldsToReturn": outFields,
		"pFieldsToOrder":  w4EncodeOrderFields(order),
		"lMaxLifeTime":    lifetimeSec,
	}, nil
}

func BuildAddIncidentRequest(data map[string]any) (map[string]any, error) {
	if len(data) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"pData": data}, nil
}

func BuildUpdateIncidentRequest(id int, data map[string]any) (map[string]any, error) {
	if id <= 0 || len(data) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"nId": id, "pData": data}, nil
}

func BuildDeleteIncidentRequest(id int) (map[string]any, error) {
	if id <= 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"nId": id}, nil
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

// BuildReportTypeDetailedInfoRequest uses lReportTypeId (required by KSC 17;
// wrong key names silently default to report type 0).
func BuildReportTypeDetailedInfoRequest(reportTypeID int) (map[string]any, error) {
	if reportTypeID < 0 {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"lReportTypeId": reportTypeID}, nil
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

// --- Response decoders ---

func DecodeConEventsSubscribeResponse(body []byte) (ConEventSubscription, error) {
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return ConEventSubscription{}, err
	}
	id, err := w4ReqInt(m, "PxgRetVal")
	if err != nil {
		return ConEventSubscription{}, err
	}
	period, err := w4ReqInt(m, "nPeriod")
	if err != nil {
		return ConEventSubscription{}, err
	}
	return ConEventSubscription{SubscriptionID: id, PeriodMillis: period}, nil
}

func DecodeConEventsRetrieveResponse(body []byte) (ConEventBatch, error) {
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return ConEventBatch{}, err
	}
	hasMore, err := w4ReqBool(m, "PxgRetVal")
	if err != nil {
		return ConEventBatch{}, err
	}
	period, err := w4ReqInt(m, "nPeriod")
	if err != nil {
		return ConEventBatch{}, err
	}
	rawEvents, ok := m["pEvents"]
	if !ok || rawEvents.Kind() != '[' {
		return ConEventBatch{}, ErrMalformedResponse
	}
	events, err := w4DecodeParamsArray(rawEvents)
	if err != nil {
		return ConEventBatch{}, err
	}
	return ConEventBatch{HasMore: hasMore, PeriodMillis: period, Events: events}, nil
}

func DecodeNotificationSettingsEnvelope(env Envelope) (NotificationSettings, error) {
	m, err := w4UnwrapRetValParams(env)
	if err != nil {
		return NotificationSettings{}, err
	}
	return NotificationSettings{Raw: m}, nil
}

func DecodeNotificationLimitsEnvelope(env Envelope) (NotificationLimits, error) {
	m, err := w4UnwrapRetValParams(env)
	if err != nil {
		return NotificationLimits{}, err
	}
	maxEvents, err := w4OptInt64(m[AttrNotifMaxEventsPerPeriod])
	if err != nil || maxEvents == nil {
		return NotificationLimits{}, ErrMalformedResponse
	}
	period, err := w4OptInt64(m[AttrNotifTestPeriod])
	if err != nil || period == nil {
		return NotificationLimits{}, ErrMalformedResponse
	}
	return NotificationLimits{MaxEventsPerPeriod: *maxEvents, TestPeriod: *period}, nil
}

func DecodeSiemSettingsEnvelope(env Envelope) (SiemSettings, error) {
	m, err := w4UnwrapRetValParams(env)
	if err != nil {
		return SiemSettings{}, err
	}
	return SiemSettings{Raw: m}, nil
}

func DecodeBoolEnvelope(env Envelope) (bool, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 {
		return false, ErrMalformedResponse
	}
	var v bool
	if err := json.Unmarshal(env.PxgRetVal, &v); err != nil {
		return false, ErrMalformedResponse
	}
	return v, nil
}

func DecodeInt64Envelope(env Envelope) (int64, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 {
		return 0, ErrMalformedResponse
	}
	v, ok, _, err := DecodePxgInt64(env.PxgRetVal)
	if err != nil || !ok {
		return 0, ErrMalformedResponse
	}
	return v, nil
}

func DecodeInt64SliceEnvelope(env Envelope) ([]int64, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var out []int64
	if err := json.Unmarshal(env.PxgRetVal, &out); err != nil {
		return nil, ErrMalformedResponse
	}
	if out == nil {
		out = []int64{}
	}
	return out, nil
}

func DecodeStringEnvelope(env Envelope) (string, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 {
		return "", ErrMalformedResponse
	}
	v, ok, _, err := decodeAttribute[string](env.PxgRetVal)
	if err != nil || !ok {
		return "", ErrMalformedResponse
	}
	return v, nil
}

func DecodeBase64Envelope(env Envelope) ([]byte, error) {
	s, err := DecodeStringEnvelope(env)
	if err != nil {
		return nil, err
	}
	if s == "" {
		return []byte{}, nil
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, ErrMalformedResponse
	}
	return b, nil
}

func DecodeEventIteratorResponse(body []byte) (string, error) {
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return "", err
	}
	return w4ReqNonEmptyString(m, "strIteratorId")
}

func DecodeEventRangeResponse(body []byte) ([]EventRecord, error) {
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return nil, err
	}
	rawParams, ok := m["pParamsEvents"]
	if !ok {
		return nil, ErrMalformedResponse
	}
	inner, err := w4UnwrapParams(rawParams)
	if err != nil {
		return nil, err
	}
	rawArr, ok := inner[AttrEventRangeArray]
	if !ok || rawArr.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	rows, err := w4DecodeParamsArray(rawArr)
	if err != nil {
		return nil, err
	}
	out := make([]EventRecord, 0, len(rows))
	for _, row := range rows {
		rec, err := w4DecodeEventRecord(row)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

func DecodeKillChainResponse(body []byte) (KillChainResult, error) {
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return KillChainResult{}, err
	}
	status, err := w4ReqInt(m, "nResStatus")
	if err != nil {
		return KillChainResult{}, err
	}
	rawData, ok := m["PxgRetVal"]
	if !ok {
		return KillChainResult{}, ErrMalformedResponse
	}
	var b64 string
	if rawData.Kind() != 'n' {
		if err := json.Unmarshal(rawData, &b64); err != nil {
			return KillChainResult{}, ErrMalformedResponse
		}
	}
	var decoded []byte
	if b64 != "" {
		decoded, err = base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return KillChainResult{}, ErrMalformedResponse
		}
	}
	return KillChainResult{Data: decoded, Status: status}, nil
}

func DecodeSpamListEnvelope(env Envelope) ([]map[string]jsontext.Value, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	return w4DecodeParamsArray(env.PxgRetVal)
}

func DecodeFindIncidentsResponse(body []byte) (IncidentSearchResult, error) {
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return IncidentSearchResult{}, err
	}
	cnt, err := w4OptInt64(m["PxgRetVal"])
	if err != nil || cnt == nil || *cnt < 0 {
		return IncidentSearchResult{}, ErrMalformedResponse
	}
	acc, err := w4ReqNonEmptyString(m, "strAccessor")
	if err != nil {
		return IncidentSearchResult{}, err
	}
	return IncidentSearchResult{Count: *cnt, Accessor: acc}, nil
}

func DecodeQueriesListEnvelope(env Envelope) ([]QueryRecord, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := w4DecodeParamsArray(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]QueryRecord, 0, len(items))
	for _, item := range items {
		rec, err := w4DecodeQueryRecord(item)
		if err != nil {
			return nil, err
		}
		out = append(out, rec)
	}
	return out, nil
}

func DecodeQueryEnvelope(env Envelope) (QueryRecord, error) {
	m, err := w4UnwrapRetValParams(env)
	if err != nil {
		return QueryRecord{}, err
	}
	return w4DecodeQueryRecord(m)
}

func DecodeReportTypesEnvelope(env Envelope) ([]ReportTypeSummary, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := w4DecodeParamsArray(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]ReportTypeSummary, 0, len(items))
	for _, item := range items {
		t, err := w4OptInt64(item[AttrReportType])
		if err != nil || t == nil {
			return nil, ErrMalformedResponse
		}
		dn, _, err := w4OptString(item[AttrReportDN])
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
	m, err := w4UnwrapRetValParams(env)
	if err != nil {
		return ReportTypeDetails{}, err
	}
	comps, err := w4OptBool(m[AttrReportAcceptComps])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	interval, err := w4OptBool(m[AttrReportAcceptTime])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	descr, _, err := w4OptString(m[AttrReportDescr])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	fields, err := w4OptStringSlice(m[AttrReportFields])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	summ, err := w4OptStringSlice(m[AttrReportSummFields])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	totals, err := w4OptStringSlice(m[AttrReportTotals])
	if err != nil {
		return ReportTypeDetails{}, err
	}
	var extra map[string]jsontext.Value
	if raw, ok := m[AttrReportExtraData]; ok && raw.Kind() != 'n' {
		extra, err = w4UnwrapParams(raw)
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
	items, err := w4DecodeParamsArray(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]ReportSummary, 0, len(items))
	for _, item := range items {
		s, err := w4DecodeReportSummary(item)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

func DecodeReportCommonDataEnvelope(env Envelope) (ReportSummary, error) {
	m, err := w4UnwrapRetValParams(env)
	if err != nil {
		return ReportSummary{}, err
	}
	return w4DecodeReportSummary(m)
}

func DecodeReportInfoEnvelope(env Envelope) (ReportInfo, error) {
	m, err := w4UnwrapRetValParams(env)
	if err != nil {
		return ReportInfo{}, err
	}
	summary, err := w4DecodeReportSummary(m)
	if err != nil {
		return ReportInfo{}, err
	}
	days, err := w4OptInt64(m[AttrReportDaysBefore])
	if err != nil {
		return ReportInfo{}, err
	}
	maxRec, err := w4OptInt64(m[AttrReportMaxRecords])
	if err != nil {
		return ReportInfo{}, err
	}
	picType, err := w4OptInt64(m[AttrReportPictureType])
	if err != nil {
		return ReportInfo{}, err
	}
	intervalType, err := w4OptInt64(m[AttrReportTimeInterval])
	if err != nil {
		return ReportInfo{}, err
	}
	fields, err := w4OptStringSlice(m[AttrReportFields])
	if err != nil {
		return ReportInfo{}, err
	}
	summ, err := w4OptStringSlice(m[AttrReportSummFields])
	if err != nil {
		return ReportInfo{}, err
	}
	totals, err := w4OptStringSlice(m[AttrReportTotals])
	if err != nil {
		return ReportInfo{}, err
	}
	hosts, err := w4OptStringSlice(m[AttrReportHosts])
	if err != nil {
		return ReportInfo{}, err
	}
	order, err := w4DecodeOrderArray(m[AttrReportOrder])
	if err != nil {
		return ReportInfo{}, err
	}
	summOrder, err := w4DecodeOrderArray(m[AttrReportSummOrder])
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
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return "", err
	}
	return w4ReqNonEmptyString(m, "strRequestId")
}

func DecodeReportCollectStatsRequestIDResponse(body []byte) (string, error) {
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return "", err
	}
	return w4ReqNonEmptyString(m, "wstrRequestId")
}

func DecodeReportExecuteAsyncGetDataResponse(body []byte) (ReportChunk, error) {
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return ReportChunk{}, err
	}
	rest, err := w4OptInt64(m["nDataSizeRest"])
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
		chart, err = w4UnwrapParams(rawChart)
		if err != nil {
			return ReportChunk{}, err
		}
	}
	return ReportChunk{XMLData: xmlBytes, DataSizeRest: *rest, ChartData: chart}, nil
}

func DecodeReportCreateChartPNGResponse(body []byte) ([]byte, error) {
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return nil, err
	}
	b64, err := w4ReqNonEmptyString(m, "pPngData")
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
	m, err := w4DecodeTopObject(body)
	if err != nil {
		return nil, err
	}
	raw, ok := m["pResultData"]
	if !ok {
		return nil, ErrMalformedResponse
	}
	return w4UnwrapParams(raw)
}

// --- Private w4-prefixed helpers ---

func w4ValidLifetime(sec int) bool {
	return sec > 0 && sec <= 86400
}

func w4ValidateEventFields(fields []string) ([]string, error) {
	if len(fields) == 0 {
		return nil, ErrInvalidTransportCfg
	}
	out := make([]string, len(fields))
	for i, f := range fields {
		if _, ok := w4EventAllowedFields[f]; !ok {
			return nil, fmt.Errorf("kscapi: unsupported event field %q (causes silent empty result on KSC 17)", f)
		}
		out[i] = f
	}
	return out, nil
}

func w4EncodeOrderFields(order []EventOrderField) []map[string]any {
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

func w4DecodeTopObject(body []byte) (map[string]jsontext.Value, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil || m == nil {
		return nil, ErrMalformedResponse
	}
	if _, hasErr := m["PxgError"]; hasErr {
		return nil, ErrMalformedResponse
	}
	return m, nil
}

func w4UnwrapRetValParams(env Envelope) (map[string]jsontext.Value, error) {
	if env.PxgError != nil || len(env.PxgRetVal) == 0 {
		return nil, ErrMalformedResponse
	}
	return w4UnwrapParams(env.PxgRetVal)
}

func w4UnwrapParams(raw jsontext.Value) (map[string]jsontext.Value, error) {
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

func w4DecodeParamsArray(raw jsontext.Value) ([]map[string]jsontext.Value, error) {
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
		m, err := w4UnwrapParams(val)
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

func w4ReqInt(m map[string]jsontext.Value, key string) (int, error) {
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

func w4ReqBool(m map[string]jsontext.Value, key string) (bool, error) {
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

func w4ReqNonEmptyString(m map[string]jsontext.Value, key string) (string, error) {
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

func w4OptInt64(raw jsontext.Value) (*int64, error) {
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

func w4OptString(raw jsontext.Value) (*string, bool, error) {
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

func w4OptBool(raw jsontext.Value) (*bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	var v bool
	if err := json.Unmarshal(raw, &v); err != nil {
		return nil, ErrMalformedResponse
	}
	return &v, nil
}

func w4OptDateTime(raw jsontext.Value) (*time.Time, error) {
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

func w4OptStringSlice(raw jsontext.Value) ([]string, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

func w4DecodeEventRecord(m map[string]jsontext.Value) (EventRecord, error) {
	rec := EventRecord{Raw: m}
	var err error
	if rec.EventDBID, err = w4OptInt64(m["event_db_id"]); err != nil {
		return EventRecord{}, err
	}
	if rec.EventID, err = w4OptInt64(m["event_id"]); err != nil {
		return EventRecord{}, err
	}
	if rec.EventType, _, err = w4OptString(m["event_type"]); err != nil {
		return EventRecord{}, err
	}
	if rec.EventTypeName, _, err = w4OptString(m["event_type_display_name"]); err != nil {
		return EventRecord{}, err
	}
	if rec.RiseTime, err = w4OptDateTime(m["rise_time"]); err != nil {
		return EventRecord{}, err
	}
	if rec.RegisteredAt, err = w4OptDateTime(m["registration_time"]); err != nil {
		return EventRecord{}, err
	}
	if rec.HostDN, _, err = w4OptString(m["hostdn"]); err != nil {
		return EventRecord{}, err
	}
	if rec.HostName, _, err = w4OptString(m["hostname"]); err != nil {
		return EventRecord{}, err
	}
	if rec.GroupID, err = w4OptInt64(m["group_id"]); err != nil {
		return EventRecord{}, err
	}
	if rec.GroupName, _, err = w4OptString(m["group_name"]); err != nil {
		return EventRecord{}, err
	}
	if rec.ProductName, _, err = w4OptString(m["product_name"]); err != nil {
		return EventRecord{}, err
	}
	if rec.ProductVer, _, err = w4OptString(m["product_version"]); err != nil {
		return EventRecord{}, err
	}
	if rec.TaskDisplay, _, err = w4OptString(m["task_display_name"]); err != nil {
		return EventRecord{}, err
	}
	if rec.Severity, err = w4OptInt64(m["GNRL_EA_SEVERITY"]); err != nil {
		return EventRecord{}, err
	}
	if rec.Description, _, err = w4OptString(m["GNRL_EA_DESCRIPTION"]); err != nil {
		return EventRecord{}, err
	}
	if rec.Param1, _, err = w4OptString(m["GNRL_EA_PARAM_1"]); err != nil {
		return EventRecord{}, err
	}
	if rec.Param2, _, err = w4OptString(m["GNRL_EA_PARAM_2"]); err != nil {
		return EventRecord{}, err
	}
	return rec, nil
}

func w4DecodeQueryRecord(m map[string]jsontext.Value) (QueryRecord, error) {
	id, err := w4OptInt64(m[AttrQueryID])
	if err != nil {
		return QueryRecord{}, err
	}
	rawType, err := w4OptInt64(m[AttrQueryType])
	if err != nil {
		return QueryRecord{}, err
	}
	guid, _, err := w4OptString(m[AttrQueryGUID])
	if err != nil {
		return QueryRecord{}, err
	}
	var data map[string]jsontext.Value
	if rawData, ok := m[AttrQueryData]; ok && rawData.Kind() != 'n' {
		data, err = w4UnwrapParams(rawData)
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

func w4DecodeReportSummary(m map[string]jsontext.Value) (ReportSummary, error) {
	id, err := w4OptInt64(m[AttrReportID])
	if err != nil || id == nil {
		return ReportSummary{}, ErrMalformedResponse
	}
	rtype, err := w4OptInt64(m[AttrReportType])
	if err != nil || rtype == nil {
		return ReportSummary{}, ErrMalformedResponse
	}
	dn, _, err := w4OptString(m[AttrReportDN])
	if err != nil {
		return ReportSummary{}, err
	}
	gid, err := w4OptInt64(m[AttrReportGroupID])
	if err != nil {
		return ReportSummary{}, err
	}
	created, err := w4OptDateTime(m[AttrReportCreated])
	if err != nil {
		return ReportSummary{}, err
	}
	modified, err := w4OptDateTime(m[AttrReportModified])
	if err != nil {
		return ReportSummary{}, err
	}
	var extra map[string]jsontext.Value
	if raw, ok := m[AttrReportExtraData]; ok && raw.Kind() != 'n' {
		extra, err = w4UnwrapParams(raw)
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

func w4DecodeOrderArray(raw jsontext.Value) ([]EventOrderField, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	items, err := w4DecodeParamsArray(raw)
	if err != nil {
		return nil, err
	}
	out := make([]EventOrderField, 0, len(items))
	for _, item := range items {
		name, _, err := w4OptString(item["Name"])
		if err != nil || name == nil {
			return nil, ErrMalformedResponse
		}
		asc, err := w4OptBool(item["Asc"])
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
