package kscapi

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestW4EventMethodPoliciesCompleteness(t *testing.T) {
	allMethods := []struct {
		method       string
		replayUnsafe bool
		ackOnly      bool
		rawDecode    bool
	}{
		// ConEvents (5)
		{MethodConEventsSubscribe, true, false, true},
		{MethodConEventsUnSubscribe, true, true, false},
		{MethodConEventsRetrieve, true, false, true},
		{MethodConEventsIsServiceConsoleAvailable, false, false, false},
		{MethodConEventsIsAnyServiceConsoleAvail, false, false, false},

		// EventNotificationProperties (5)
		{MethodEventNotifGetDefaultSettings, false, false, false},
		{MethodEventNotifSetDefaultSettings, true, true, false},
		{MethodEventNotifTestNotification, true, true, false},
		{MethodEventNotifGetNotificationLimits, false, false, false},
		{MethodEventNotifSetNotificationLimits, true, true, false},

		// EventProcessing (5)
		{MethodEventProcGetRecordCount, false, false, false},
		{MethodEventProcGetRecordRange, false, false, true},
		{MethodEventProcInitiateDelete, true, true, false},
		{MethodEventProcCancelDelete, true, true, false},
		{MethodEventProcReleaseIterator, true, true, false},

		// EventProcessingFactory (4)
		{MethodEventProcCreate, true, false, true},
		{MethodEventProcCreate2, true, false, true},
		{MethodEventProcCreateForHost, true, false, true},
		{MethodEventProcCreateForHost2, true, false, true},

		// KillChain (2)
		{MethodKillChainGetByIDs, false, false, true},
		{MethodKillChainGetByIDs2, false, false, true},

		// SiemExport (3)
		{MethodSiemExportSetSettings, true, true, false},
		{MethodSiemExportGetSettings, false, false, false},
		{MethodSiemExportTestSettings, true, true, false},

		// SmsSenders (2)
		{MethodSmsSendersAllow, true, true, false},
		{MethodSmsSendersHasAllowed, false, false, false},

		// SpamEvents (4)
		{MethodSpamEventsGetList, false, false, false},
		{MethodSpamEventsRemove, true, true, false},
		{MethodSpamEventsAddExclusion, true, true, false},
		{MethodSpamEventsRemoveExclusion, true, true, false},

		// HostGroup incidents (4)
		{MethodHostGroupFindIncidents, true, false, true},
		{MethodHostGroupAddIncident, true, false, false},
		{MethodHostGroupUpdateIncident, true, true, false},
		{MethodHostGroupDeleteIncident, true, true, false},

		// QueriesStorage (8)
		{MethodQueriesGetIds, false, false, false},
		{MethodQueriesGetList, false, false, false},
		{MethodQueriesGet, false, false, false},
		{MethodQueriesAdd, true, false, false},
		{MethodQueriesUpdate, true, true, false},
		{MethodQueriesDelete, true, true, false},
		{MethodQueriesExport, false, false, false},
		{MethodQueriesImport, true, false, false},

		// ReportManager (25)
		{MethodReportEnumTypes, false, false, false},
		{MethodReportGetTypeDetailedInfo, false, false, false},
		{MethodReportEnumReports, false, false, false},
		{MethodReportGetInfo, false, false, false},
		{MethodReportGetDefaultInfo, false, false, false},
		{MethodReportAdd, true, false, false},
		{MethodReportUpdate, true, true, false},
		{MethodReportRemove, true, true, false},
		{MethodReportExecuteAsync, true, false, true},
		{MethodReportExecuteAsyncGetData, true, false, true},
		{MethodReportExecuteAsyncCancel, true, true, false},
		{MethodReportCreateChartPNG, false, false, true},
		{MethodReportGetIds, false, false, false},
		{MethodReportGetCommonData, false, false, false},
		{MethodReportGetConstantOutput, false, false, false},
		{MethodReportRequestStats, true, false, true},
		{MethodReportCancelStatsRequest, true, true, false},
		{MethodReportGetStatsData, true, false, true},
		{MethodReportCollectStatsAsync, true, false, true},
		{MethodReportCollectStatsCancel, true, true, false},
		{MethodReportCollectStatsGetData, true, false, true},
		{MethodReportGetFilterSettings, false, false, false},
		{MethodReportCancelWaitSlaves, true, true, false},
		{MethodReportResetStatsData, true, true, false},
		{MethodReportGetAvailableDash, false, false, false},
	}

	policies := w4EventMethodPolicies()
	if len(allMethods) != 67 {
		t.Fatalf("expected 67 W4 methods, got %d", len(allMethods))
	}
	if len(policies) != 67 {
		t.Fatalf("w4EventMethodPolicies() has %d entries, want 67", len(policies))
	}

	safeCount, unsafeCount := 0, 0
	seen := map[string]bool{}
	for _, tc := range allMethods {
		if !strings.HasPrefix(tc.method, "/api/v1.0/") {
			t.Errorf("method %q missing /api/v1.0/ prefix", tc.method)
		}
		if seen[tc.method] {
			t.Errorf("duplicate method constant %q", tc.method)
		}
		seen[tc.method] = true

		got, ok := policies[tc.method]
		if !ok {
			t.Errorf("method %q missing from w4EventMethodPolicies()", tc.method)
			continue
		}
		if got.replayUnsafe != tc.replayUnsafe || got.ackOnly != tc.ackOnly || got.rawDecode != tc.rawDecode {
			t.Errorf("policy[%q] = %+v, want replayUnsafe=%v ackOnly=%v rawDecode=%v",
				tc.method, got, tc.replayUnsafe, tc.ackOnly, tc.rawDecode)
		}
		if got.replayUnsafe {
			unsafeCount++
		} else {
			safeCount++
		}
	}
	if safeCount != 26 || unsafeCount != 41 {
		t.Errorf("safe/unsafe split = %d/%d, want 26/41", safeCount, unsafeCount)
	}

	for m := range policies {
		if _, exists := baseMethodPolicies()[m]; exists {
			t.Errorf("collision with baseMethodPolicies: %q", m)
		}
		if _, exists := w1ExtMethodPolicies()[m]; exists {
			t.Errorf("collision with w1ExtMethodPolicies: %q", m)
		}
	}
}

func TestW4ErrorHelpers(t *testing.T) {
	tests := []struct {
		name      string
		err       error
		isQuery   bool
		isRptType bool
		isPeriod  bool
	}{
		{"nil", nil, false, false, false},
		{"other error", errors.New("boom"), false, false, false},
		{"KLQRS 2401", &TransportError{PxgError: &PxgError{Module: "KLQRS", Code: 2401}}, true, false, false},
		{"KLSTD 2401", &TransportError{PxgError: &PxgError{Module: "KLSTD", Code: 2401}}, false, false, false},
		{"KLRPT 1521", &TransportError{PxgError: &PxgError{Module: "KLRPT", Code: 1521}}, false, true, false},
		{"KLSTD 1521", &TransportError{PxgError: &PxgError{Module: "KLSTD", Code: 1521}}, false, false, false},
		{"KLSTD 1195", &TransportError{PxgError: &PxgError{Module: "KLSTD", Code: 1195}}, false, false, true},
		{"KLSTD 1186", &TransportError{PxgError: &PxgError{Module: "KLSTD", Code: 1186}}, false, false, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsQueryNotFound(tc.err); got != tc.isQuery {
				t.Errorf("IsQueryNotFound = %v, want %v", got, tc.isQuery)
			}
			if got := IsReportTypeNotFound(tc.err); got != tc.isRptType {
				t.Errorf("IsReportTypeNotFound = %v, want %v", got, tc.isRptType)
			}
			if got := IsRetrievePeriodTooSmall(tc.err); got != tc.isPeriod {
				t.Errorf("IsRetrievePeriodTooSmall = %v, want %v", got, tc.isPeriod)
			}
		})
	}
}

func TestW4Redaction(t *testing.T) {
	ns := NotificationSettings{Raw: map[string]jsontext.Value{"secret": jsontext.Value(`"hunter2"`)}}
	if s := fmt.Sprint(ns); strings.Contains(s, "hunter2") || !strings.Contains(s, "REDACTED") {
		t.Errorf("NotificationSettings.String() leaked or failed to redact: %q", s)
	}
	ss := SiemSettings{Raw: map[string]jsontext.Value{"token": jsontext.Value(`"tok-123"`)}}
	if s := fmt.Sprint(ss); strings.Contains(s, "tok-123") || !strings.Contains(s, "REDACTED") {
		t.Errorf("SiemSettings.String() leaked or failed to redact: %q", s)
	}
	kc := KillChainResult{Data: []byte("raw-payload"), Status: 0}
	if s := fmt.Sprint(kc); strings.Contains(s, "raw-payload") || !strings.Contains(s, "bytes:11") {
		t.Errorf("KillChainResult.String() unexpected: %q", s)
	}
}

func TestW4RequestBuilders(t *testing.T) {
	t.Run("ConEvents", func(t *testing.T) {
		req, err := BuildConEventsSubscribeRequest("GNRL_EV_VIRUS_FOUND", nil)
		if err != nil || req["wstrEvent"] != "GNRL_EV_VIRUS_FOUND" {
			t.Fatalf("Subscribe req=%v err=%v", req, err)
		}
		if _, err := BuildConEventsSubscribeRequest("", nil); err == nil {
			t.Error("expected error for empty eventName")
		}
		if _, err := BuildConEventsUnSubscribeRequest(0); err == nil {
			t.Error("expected error for non-positive nSubsId")
		}
		req, err = BuildConEventsUnSubscribeRequest(446)
		if err != nil || req["nSubsId"] != 446 {
			t.Fatalf("UnSubscribe req=%v err=%v", req, err)
		}
		req, err = BuildConEventsIsServiceConsoleAvailableRequest("1093", "1.0.0.0")
		if err != nil || req["wstrProdName"] != "1093" || req["wstrProdVersion"] != "1.0.0.0" {
			t.Fatalf("IsServiceConsoleAvailable req=%v err=%v", req, err)
		}
		if _, err := BuildConEventsIsServiceConsoleAvailableRequest("1093", ""); err == nil {
			t.Error("expected error for empty version")
		}
	})

	t.Run("EventProcessing", func(t *testing.T) {
		// Unknown field must be rejected to prevent KSC silent empty array.
		for _, bad := range []string{"severity", "descr", "host_name", "task_name", "par1"} {
			if _, err := BuildEventProcessingCreateRequest([]string{"event_db_id", bad}, nil, 60, nil); err == nil {
				t.Errorf("expected error for unsupported field %q", bad)
			}
		}
		if _, err := BuildEventProcessingCreateRequest(nil, nil, 60, nil); err == nil {
			t.Error("expected error for empty fields")
		}
		if _, err := BuildEventProcessingCreateRequest([]string{"event_db_id"}, nil, 0, nil); err == nil {
			t.Error("expected error for lifetime=0")
		}
		req, err := BuildEventProcessingCreate2Request(nil, []string{"event_db_id", "GNRL_EA_SEVERITY"}, []EventOrderField{{Name: "event_db_id", Asc: true}}, 60, map[string]any{"EVP_INCLUDE_VS": false})
		if err != nil {
			t.Fatalf("Create2 err=%v", err)
		}
		if req["lifetimeSec"] != 60 || req["pFilter"] == nil {
			t.Errorf("Create2 unexpected req=%v", req)
		}
		orders, ok := req["vecFieldsToOrder"].([]map[string]any)
		if !ok || len(orders) != 1 || orders[0]["type"] != "params" {
			t.Errorf("Create2 order not typed params: %#v", req["vecFieldsToOrder"])
		}
		if _, err := BuildEventProcessingForHostRequest("", "1093", "1.0", []string{"event_db_id"}, nil, 60); err == nil {
			t.Error("expected error for empty hostName")
		}
		if _, err := BuildEventProcessingForHost2Request("h1", "1093", "1.0", nil, []string{"event_db_id"}, nil, 60); err != nil {
			t.Errorf("ForHost2 unexpected err=%v", err)
		}
		if _, err := BuildEventProcessingIteratorRequest(" "); err == nil {
			t.Error("expected error for empty iteratorId")
		}
		if _, err := BuildEventProcessingRangeRequest("it", 5, 4); err == nil {
			t.Error("expected error for end < start")
		}
		r, err := BuildEventProcessingRangeRequest("it", 0, 2)
		if err != nil || r["nStart"] != 0 || r["nEnd"] != 2 {
			t.Errorf("Range req=%v err=%v", r, err)
		}
		if _, err := BuildEventProcessingDeleteRequest("it", nil); err != nil {
			t.Errorf("Delete req err=%v", err)
		}
	})

	t.Run("KillChain_Siem_Sms_Spam_Incidents", func(t *testing.T) {
		if _, err := BuildKillChainGetByIDsRequest("", "e1"); err == nil {
			t.Error("expected error for empty hostID")
		}
		if _, err := BuildKillChainGetByIDs2Request("h1", "", "1.0", "e1"); err == nil {
			t.Error("expected error for empty productName")
		}
		if _, err := BuildSiemSettingsRequest(nil); err == nil {
			t.Error("expected error for nil siem params")
		}
		if _, err := BuildSmsSendersAllowRequest(nil); err == nil {
			t.Error("expected error for nil sms statuses")
		}
		if _, err := BuildSpamEventIDsRequest(nil); err == nil {
			t.Error("expected error for empty spam IDs")
		}
		incReq, err := BuildFindIncidentsRequest("", []string{"KLEVP_INCIDENT_ID"}, nil, 60)
		if err != nil {
			t.Fatalf("FindIncidents err=%v", err)
		}
		if _, ok := incReq["pFieldsToReturn"]; !ok {
			t.Error("FindIncidents must use pFieldsToReturn")
		}
		if _, err := BuildAddIncidentRequest(nil); err == nil {
			t.Error("expected error for empty incident data")
		}
		if _, err := BuildUpdateIncidentRequest(0, map[string]any{"a": 1}); err == nil {
			t.Error("expected error for id=0")
		}
		if _, err := BuildDeleteIncidentRequest(-1); err == nil {
			t.Error("expected error for id=-1")
		}
	})

	t.Run("Queries_Reports", func(t *testing.T) {
		if _, err := BuildQueriesByTypeRequest(QueryType(9)); err == nil {
			t.Error("expected error for invalid QueryType")
		}
		if _, err := BuildQueryByIDRequest(0); err == nil {
			t.Error("expected error for nId=0")
		}
		if _, err := BuildAddQueryRequest(QueryTypeUnknown, map[string]any{"a": 1}); err == nil {
			t.Error("expected error for unknown query type")
		}
		if _, err := BuildImportQueryRequest(QueryTypeComputer, nil); err == nil {
			t.Error("expected error for empty import blob")
		}
		imp, err := BuildImportQueryRequest(QueryTypeEvent, []byte("abc"))
		if err != nil || imp["pData"] != base64.StdEncoding.EncodeToString([]byte("abc")) {
			t.Errorf("ImportQuery req=%v err=%v", imp, err)
		}
		rtd, err := BuildReportTypeDetailedInfoRequest(1)
		if err != nil || rtd["lReportTypeId"] != 1 {
			t.Errorf("GetReportTypeDetailedInfo must use lReportTypeId, got %v err=%v", rtd, err)
		}
		if _, err := BuildReportTypeDetailedInfoRequest(-1); err == nil {
			t.Error("expected error for negative lReportTypeId")
		}
		if _, err := BuildReportByIDRequest(0); err == nil {
			t.Error("expected error for lReportId=0")
		}
		if _, err := BuildReportConstantOutputRequest(1, ReportXMLTarget(9)); err == nil {
			t.Error("expected error for invalid XML target")
		}
		cs, err := BuildReportCollectStatsRequestIDRequest("req-1")
		if err != nil || cs["wstrRequestId"] != "req-1" {
			t.Errorf("CollectStats must use wstrRequestId, got %v err=%v", cs, err)
		}
		sr, err := BuildReportRequestIDRequest("req-2")
		if err != nil || sr["strRequestId"] != "req-2" {
			t.Errorf("ExecuteReportAsync must use strRequestId, got %v err=%v", sr, err)
		}
		if _, err := BuildReportExecuteAsyncGetDataRequest("req-1", 0); err == nil {
			t.Error("expected error for chunkSize=0")
		}
		if _, err := BuildReportCreateChartPNGRequest(nil, nil); err == nil {
			t.Error("expected error for empty chartData")
		}
	})
}

func TestW4Decoders(t *testing.T) {
	t.Run("ConEventsSubscribe", func(t *testing.T) {
		sub, err := DecodeConEventsSubscribeResponse([]byte(`{"nPeriod": 2979, "PxgRetVal": 446}`))
		if err != nil || sub.SubscriptionID != 446 || sub.PeriodMillis != 2979 {
			t.Fatalf("got %+v err=%v", sub, err)
		}
		if _, err := DecodeConEventsSubscribeResponse([]byte(`{"PxgRetVal": 446}`)); err == nil {
			t.Error("expected error when nPeriod missing")
		}
	})

	t.Run("ConEventsRetrieve", func(t *testing.T) {
		batch, err := DecodeConEventsRetrieveResponse([]byte(`{"pEvents": [], "nPeriod": 3026, "PxgRetVal": false}`))
		if err != nil || batch.HasMore || batch.PeriodMillis != 3026 || len(batch.Events) != 0 {
			t.Fatalf("got %+v err=%v", batch, err)
		}
		if _, err := DecodeConEventsRetrieveResponse([]byte(`{"nPeriod": 3026, "PxgRetVal": false}`)); err == nil {
			t.Error("expected error when pEvents missing")
		}
	})

	t.Run("NotificationsAndLimits", func(t *testing.T) {
		env, err := DecodeEnvelope([]byte(`{"PxgRetVal": {"KLEVP_ND_EVETN_TYPE": "", "KLEVP_ND_SMTP_PORT": 25}}`))
		if err != nil {
			t.Fatal(err)
		}
		ns, err := DecodeNotificationSettingsEnvelope(env)
		if err != nil || ns.Raw[AttrNotifEventTypeLive] == nil {
			t.Fatalf("got %+v err=%v", ns.Raw, err)
		}
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal": {"KLEVP_MAX_EVENTS_TO_SEND_PER_PERIOD": 10, "KLEVP_TEST_PERIOD_TO_SEND_EVENTS": 60}}`))
		lim, err := DecodeNotificationLimitsEnvelope(env)
		if err != nil || lim.MaxEventsPerPeriod != 10 || lim.TestPeriod != 60 {
			t.Fatalf("got %+v err=%v", lim, err)
		}
	})

	t.Run("EventIteratorAndRange", func(t *testing.T) {
		it, err := DecodeEventIteratorResponse([]byte(`{"strIteratorId": "27A2CC594C8D24435529057899CE65DA"}`))
		if err != nil || it != "27A2CC594C8D24435529057899CE65DA" {
			t.Fatalf("got %q err=%v", it, err)
		}
		rawRange := []byte(`{"pParamsEvents": {"KLEVP_EVENT_RANGE_ARRAY": [{"type": "params", "value": {"event_db_id": {"type": "long", "value": 2}, "event_id": 2, "event_type": "KLSRV_EV_LICENSE_SRV_LIMITED_MODE", "event_type_display_name": "Limited functionality mode.", "group_id": 0, "group_name": "Managed devices", "hostdn": "<Administration Server>", "hostname": "CA01F23A", "product_name": "1093", "product_version": "1.0.0.0", "registration_time": {"type": "datetime", "value": "2026-12-18T07:40:05Z"}, "rise_time": {"type": "datetime", "value": "2026-12-18T07:39:36Z"}, "GNRL_EA_SEVERITY": 4, "GNRL_EA_DESCRIPTION": "Limited mode", "GNRL_EA_PARAM_1": null}}]}}`)
		recs, err := DecodeEventRangeResponse(rawRange)
		if err != nil || len(recs) != 1 {
			t.Fatalf("got %d recs err=%v", len(recs), err)
		}
		r := recs[0]
		if r.EventDBID == nil || *r.EventDBID != 2 || r.Severity == nil || *r.Severity != 4 || r.Param1 != nil || r.RiseTime == nil {
			t.Fatalf("unexpected event record: %+v", r)
		}
	})

	t.Run("KillChainAndIncidents", func(t *testing.T) {
		b64 := base64.StdEncoding.EncodeToString([]byte("kc-data"))
		kc, err := DecodeKillChainResponse([]byte(`{"PxgRetVal": "` + b64 + `", "nResStatus": 1}`))
		if err != nil || kc.Status != 1 || string(kc.Data) != "kc-data" {
			t.Fatalf("got %+v err=%v", kc, err)
		}
		fi, err := DecodeFindIncidentsResponse([]byte(`{"strAccessor": "ACC-1", "PxgRetVal": 0}`))
		if err != nil || fi.Count != 0 || fi.Accessor != "ACC-1" {
			t.Fatalf("got %+v err=%v", fi, err)
		}
	})

	t.Run("QueriesStorage", func(t *testing.T) {
		env, _ := DecodeEnvelope([]byte(`{"PxgRetVal": [{"type": "params", "value": {"KLQRS_QUERY_ID": 11, "KLQRS_QUERY_GUID": "d3a9", "KLQRS_QUERY_DATA": {"type": "params", "value": {"Name": "Scan late"}}}}]}`))
		qs, err := DecodeQueriesListEnvelope(env)
		if err != nil || len(qs) != 1 || qs[0].ID == nil || *qs[0].ID != 11 || qs[0].Type != nil || qs[0].GUID != "d3a9" {
			t.Fatalf("got %+v err=%v", qs, err)
		}
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal": {"KLQRS_QUERY_TYPE": 2, "KLQRS_QUERY_GUID": "3b9b", "KLQRS_QUERY_DATA": {"type": "params", "value": {"Name": "Recent events"}}}}`))
		q, err := DecodeQueryEnvelope(env)
		if err != nil || q.ID != nil || q.Type == nil || *q.Type != QueryTypeEvent || q.GUID != "3b9b" {
			t.Fatalf("got %+v err=%v", q, err)
		}
		enc := base64.StdEncoding.EncodeToString([]byte("query-xml"))
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal": "` + enc + `"}`))
		raw, err := DecodeBase64Envelope(env)
		if err != nil || string(raw) != "query-xml" {
			t.Fatalf("got %q err=%v", raw, err)
		}
	})

	t.Run("ReportManager", func(t *testing.T) {
		env, _ := DecodeEnvelope([]byte(`{"PxgRetVal": [{"type": "params", "value": {"RPT_DN": "Report on threats", "RPT_TYPE": 1}}]}`))
		types, err := DecodeReportTypesEnvelope(env)
		if err != nil || len(types) != 1 || types[0].Type != 1 || types[0].DisplayName != "Report on threats" {
			t.Fatalf("got %+v err=%v", types, err)
		}
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal": {"RPT_ACCEPT_COMPS_LIST": true, "RPT_ACCEPT_TIME_INTERVAL": true, "RPT_DESCR": "Threats", "RPT_FIELDS": ["Device"], "RPT_SUMM_FIELDS": ["Count"], "RPT_TOTALS": ["Total"], "RPT_EXTRA_DATA": {"type": "params", "value": {"k": "v"}}}}`))
		td, err := DecodeReportTypeDetailedInfoEnvelope(env)
		if err != nil || !td.AcceptComputersList || !td.AcceptTimeInterval || td.Description != "Threats" || len(td.Fields) != 1 {
			t.Fatalf("got %+v err=%v", td, err)
		}
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal": {"RPT_ID": 2, "RPT_TYPE": 1, "RPT_DN": "Report on threats", "RPT_GROUP_ID": 0, "RPT_CREATED": {"type": "datetime", "value": "2026-12-18T07:39:35Z"}, "RPT_MODIFIED": {"type": "datetime", "value": "2026-12-18T07:39:35Z"}, "RPT_DAYS_BEFORE_CREATION": 30, "RPT_MAX_RECORDS": 1000, "RPT_FIELDS": ["Device"], "RPT_ORDER": [{"type": "params", "value": {"Name": "Device", "Asc": true}}]}}`))
		ri, err := DecodeReportInfoEnvelope(env)
		if err != nil || ri.Summary.ID != 2 || ri.MaxRecords == nil || *ri.MaxRecords != 1000 || len(ri.Order) != 1 || !ri.Order[0].Asc {
			t.Fatalf("got %+v err=%v", ri, err)
		}
		// Unknown ExecuteReportAsyncGetData returns null XML and 0 rest with HTTP 200.
		chunk, err := DecodeReportExecuteAsyncGetDataResponse([]byte(`{"pXmlData": null, "nDataSizeRest": 0, "pChartData": null}`))
		if err != nil || chunk.XMLData != nil || chunk.DataSizeRest != 0 || chunk.ChartData != nil {
			t.Fatalf("got %+v err=%v", chunk, err)
		}
		pngB64 := base64.StdEncoding.EncodeToString([]byte("\x89PNG"))
		png, err := DecodeReportCreateChartPNGResponse([]byte(`{"pPngData": "` + pngB64 + `"}`))
		if err != nil || string(png) != "\x89PNG" {
			t.Fatalf("got %q err=%v", png, err)
		}
		rid, err := DecodeReportRequestIDResponse([]byte(`{"strRequestId": "R-1"}`))
		if err != nil || rid != "R-1" {
			t.Fatalf("got %q err=%v", rid, err)
		}
		wrid, err := DecodeReportCollectStatsRequestIDResponse([]byte(`{"wstrRequestId": "W-1"}`))
		if err != nil || wrid != "W-1" {
			t.Fatalf("got %q err=%v", wrid, err)
		}
		stats, err := DecodeReportStatsResultResponse([]byte(`{"pResultData": {"type": "params", "value": {"ok": true}}}`))
		if err != nil || stats["ok"] == nil {
			t.Fatalf("got %v err=%v", stats, err)
		}
	})
}
