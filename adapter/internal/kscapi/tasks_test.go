package kscapi

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestW2TaskMethodPoliciesCompleteness(t *testing.T) {
	policies := taskMethodPolicies()

	want := map[string]methodPolicy{
		// GroupTaskControlApi (7)
		"/api/v1.0/GroupTaskControlApi.ResetTasksIteratorForCluster": {replayUnsafe: true},
		"/api/v1.0/GroupTaskControlApi.RequestStatistics":            {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/GroupTaskControlApi.GetTaskByRevision":            {},
		"/api/v1.0/GroupTaskControlApi.RestoreTaskFromRevision":      {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/GroupTaskControlApi.ExportTask":                   {},
		"/api/v1.0/GroupTaskControlApi.ImportTask":                   {replayUnsafe: true, rawDecode: true},
		"/api/v1.0/GroupTaskControlApi.CommitImportedTask":           {replayUnsafe: true},

		// HostTasks (8)
		"/api/v1.0/HostTasks.ResetTasksIterator": {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/HostTasks.GetNextTask":        {replayUnsafe: true, rawDecode: true, allowNull: true},
		"/api/v1.0/HostTasks.GetTaskData":        {},
		"/api/v1.0/HostTasks.AddTask":            {replayUnsafe: true},
		"/api/v1.0/HostTasks.UpdateTask":         {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/HostTasks.DeleteTask":         {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/HostTasks.SetTaskStartEvent":  {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/HostTasks.GetTaskStartEvent":  {},

		// Tasks (30)
		"/api/v1.0/Tasks.GetTask":                          {},
		"/api/v1.0/Tasks.RunTask":                          {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/Tasks.SuspendTask":                      {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/Tasks.ResumeTask":                       {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/Tasks.CancelTask":                       {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/Tasks.GetTaskStatistics":                {},
		"/api/v1.0/Tasks.GetTaskStatistics2":               {},
		"/api/v1.0/Tasks.GetTaskHistory":                   {replayUnsafe: true, rawDecode: true},
		"/api/v1.0/Tasks.DeleteTask":                       {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/Tasks.GetTaskData":                      {},
		"/api/v1.0/Tasks.AddTask":                          {replayUnsafe: true},
		"/api/v1.0/Tasks.UpdateTask":                       {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/Tasks.AddHostToTask":                    {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/Tasks.ProtectPassword":                  {replayUnsafe: true},
		"/api/v1.0/Tasks.SetTaskStartEvent":                {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/Tasks.GetTaskStartEvent":                {},
		"/api/v1.0/Tasks.ResetHostIteratorForTaskStatus":   {replayUnsafe: true, rawDecode: true},
		"/api/v1.0/Tasks.GetNextHostStatus":                {replayUnsafe: true, rawDecode: true},
		"/api/v1.0/Tasks.ResetHostIteratorForTaskStatusEx": {replayUnsafe: true, rawDecode: true},
		"/api/v1.0/Tasks.GetHostStatusRecordsCount":        {},
		"/api/v1.0/Tasks.GetHostStatusRecordRange":         {rawDecode: true, allowNull: true},
		"/api/v1.0/Tasks.ReleaseHostStatusIterator":        {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/Tasks.GetAllTasksOfHost":                {},
		"/api/v1.0/Tasks.GetTaskGroup":                     {},
		"/api/v1.0/Tasks.ResolveTaskId":                    {},
		"/api/v1.0/Tasks.ResetTasksIterator":               {replayUnsafe: true, rawDecode: true},
		"/api/v1.0/Tasks.GetNextTask":                      {replayUnsafe: true, rawDecode: true, allowNull: true},
		"/api/v1.0/Tasks.ReleaseTasksIterator":             {replayUnsafe: true, ackOnly: true},
		"/api/v1.0/Tasks.UpdateCredPasswords":              {replayUnsafe: true},
		"/api/v1.0/Tasks.CancelUpdateCredPasswords":        {replayUnsafe: true, ackOnly: true},
	}

	if len(policies) != 45 || len(want) != 45 {
		t.Fatalf("policy count = %d, want 45", len(policies))
	}
	var rawCount, ackCount int
	for m, wp := range want {
		gp, ok := policies[m]
		if !ok {
			t.Errorf("missing policy for %s", m)
			continue
		}
		if gp != wp {
			t.Errorf("policy[%s] = %+v, want %+v", m, gp, wp)
		}
		if gp.rawDecode {
			rawCount++
		}
		if gp.ackOnly {
			ackCount++
		}
	}
	if rawCount != 9 {
		t.Errorf("rawDecode count = %d, want 9", rawCount)
	}
	if ackCount != 17 {
		t.Errorf("ackOnly count = %d, want 17", ackCount)
	}
	// Ensure every W2 method is registered with its exact policy.
	for m, want := range policies {
		got, exists := lookupMethodPolicy(m)
		if !exists {
			t.Errorf("W2 method %s missing from registry", m)
		} else if got != want {
			t.Errorf("W2 method %s policy = %+v, want %+v", m, got, want)
		}
	}
}

func TestW2ErrorClassifiers(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		notFound bool
		denied   bool
	}{
		{"nil", nil, false, false},
		{"plain", errors.New("boom"), false, false},
		{"KLSTD 1186", &TransportError{PxgError: &PxgError{Module: "KLSTD", Code: 1186}}, true, false},
		{"KLTSK 3702", &TransportError{PxgError: &PxgError{Module: "KLTSK", Code: 3702}}, true, false},
		{"KLSTD 1184", &TransportError{PxgError: &PxgError{Module: "KLSTD", Code: 1184}}, false, true},
		{"KLSTD 1187", &TransportError{PxgError: &PxgError{Module: "KLSTD", Code: 1187}}, false, false},
		{"KLTSK 9999", &TransportError{PxgError: &PxgError{Module: "KLTSK", Code: 9999}}, false, false},
		{"wrapped KLTSK 3702", fmt.Errorf("wrap: %w", &TransportError{PxgError: &PxgError{Module: "KLTSK", Code: 3702}}), true, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsTaskNotFound(tc.err); got != tc.notFound {
				t.Errorf("IsTaskNotFound = %v, want %v", got, tc.notFound)
			}
			if got := IsHostAccessDenied(tc.err); got != tc.denied {
				t.Errorf("IsHostAccessDenied = %v, want %v", got, tc.denied)
			}
		})
	}
}

func TestW2GroupTaskControlBuilders(t *testing.T) {
	t.Run("ResetClusterIterator", func(t *testing.T) {
		if _, err := BuildGroupTaskResetClusterIteratorRequest(ClusterTasksIteratorFilter{}); err == nil {
			t.Fatal("expected error for empty ClusterID")
		}
		got, err := BuildGroupTaskResetClusterIteratorRequest(ClusterTasksIteratorFilter{
			ClusterID: "c1", ProductName: "1093", Version: "1.0.0.0", ComponentName: "Updater", InstanceID: "i1", TaskName: "DoUpdate",
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got["szwClusterId"] != "c1" || got["szwTaskName"] != "DoUpdate" {
			t.Fatalf("unexpected payload: %#v", got)
		}
	})

	t.Run("RequestStatistics", func(t *testing.T) {
		if _, err := BuildGroupTaskRequestStatisticsRequest(nil); err == nil {
			t.Fatal("expected error for nil taskIDs")
		}
		if _, err := BuildGroupTaskRequestStatisticsRequest([]string{"100", " "}); err == nil {
			t.Fatal("expected error for blank taskID")
		}
		got, err := BuildGroupTaskRequestStatisticsRequest([]string{"100"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		ids, _ := got["pTasksIds"].([]string)
		if len(ids) != 1 || ids[0] != "100" {
			t.Fatalf("unexpected pTasksIds: %#v", got)
		}
	})

	t.Run("GetByRevision and RestoreFromRevision", func(t *testing.T) {
		if _, err := BuildGroupTaskGetByRevisionRequest(-1, 0); err == nil {
			t.Fatal("expected error for negative objID")
		}
		if _, err := BuildGroupTaskGetByRevisionRequest(100, -1); err == nil {
			t.Fatal("expected error for negative revision")
		}
		got, err := BuildGroupTaskGetByRevisionRequest(100, 0)
		if err != nil || got["nObjId"] != int64(100) || got["nRevision"] != 0 {
			t.Fatalf("unexpected GetByRevision: %#v err=%v", got, err)
		}
		if _, err := BuildGroupTaskRestoreFromRevisionRequest(100, 0); err == nil {
			t.Fatal("expected error for revision 0 on restore")
		}
		if _, err := BuildGroupTaskRestoreFromRevisionRequest(0, 1); err == nil {
			t.Fatal("expected error for objID 0 on restore")
		}
		got, err = BuildGroupTaskRestoreFromRevisionRequest(100, 2)
		if err != nil || got["nObjId"] != int64(100) || got["nRevision"] != 2 {
			t.Fatalf("unexpected RestoreFromRevision: %#v err=%v", got, err)
		}
	})

	t.Run("Export Import Commit", func(t *testing.T) {
		if _, err := BuildGroupTaskExportRequest(""); err == nil {
			t.Fatal("expected error for empty taskID")
		}
		if p, err := BuildGroupTaskExportRequest("100"); err != nil || p["wstrTaskId"] != "100" {
			t.Fatalf("unexpected export payload: %#v err=%v", p, err)
		}
		if _, err := BuildGroupTaskImportRequest(nil, nil); err == nil {
			t.Fatal("expected error for empty blob")
		}
		p, err := BuildGroupTaskImportRequest([]byte("<xml/>"), nil)
		if err != nil || p["pBlob"] != base64.StdEncoding.EncodeToString([]byte("<xml/>")) {
			t.Fatalf("unexpected import payload: %#v err=%v", p, err)
		}
		if _, err := BuildGroupTaskCommitImportRequest("", true); err == nil {
			t.Fatal("expected error for empty importID")
		}
		p, err = BuildGroupTaskCommitImportRequest("imp-1", false)
		if err != nil || p["wstrId"] != "imp-1" || p["bCommit"] != false {
			t.Fatalf("unexpected commit payload: %#v err=%v", p, err)
		}
	})
}

func TestW2HostTasksBuilders(t *testing.T) {
	if _, err := BuildHostTasksResetIteratorRequest(HostTasksIteratorFilter{}); err == nil {
		t.Fatal("expected error for missing strSrvObjId")
	}
	p, err := BuildHostTasksResetIteratorRequest(HostTasksIteratorFilter{ServerObjID: "srv1", TaskName: "scan"})
	if err != nil || p["strSrvObjId"] != "srv1" || p["strTaskName"] != "scan" {
		t.Fatalf("unexpected payload: %#v err=%v", p, err)
	}
	if _, err := BuildHostTasksGetNextRequest(""); err == nil {
		t.Fatal("expected error")
	}
	if p, err := BuildHostTasksGetNextRequest("srv1"); err != nil || p["strSrvObjId"] != "srv1" {
		t.Fatalf("unexpected payload: %#v err=%v", p, err)
	}
	if _, err := BuildHostTasksGetDataRequest("srv1", ""); err == nil {
		t.Fatal("expected error")
	}
	if _, err := BuildHostTasksAddRequest("srv1", nil); err == nil {
		t.Fatal("expected error")
	}
	if _, err := BuildHostTasksUpdateRequest("srv1", "t1", nil); err == nil {
		t.Fatal("expected error")
	}
	if _, err := BuildHostTasksSetStartEventRequest("srv1", "t1", nil); err == nil {
		t.Fatal("expected error")
	}
	data := map[string]any{"TASK_NAME": "scan"}
	for _, tc := range []struct {
		name string
		fn   func() (map[string]any, error)
		want string
	}{
		{"GetData", func() (map[string]any, error) { return BuildHostTasksGetDataRequest("srv1", "t1") }, "t1"},
		{"Add", func() (map[string]any, error) { return BuildHostTasksAddRequest("srv1", data) }, ""},
		{"Update", func() (map[string]any, error) { return BuildHostTasksUpdateRequest("srv1", "t1", data) }, "t1"},
		{"Delete", func() (map[string]any, error) { return BuildHostTasksDeleteRequest("srv1", "t1") }, "t1"},
		{"SetStartEvent", func() (map[string]any, error) { return BuildHostTasksSetStartEventRequest("srv1", "t1", data) }, "t1"},
		{"GetStartEvent", func() (map[string]any, error) { return BuildHostTasksGetStartEventRequest("srv1", "t1") }, "t1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.fn()
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got["strSrvObjId"] != "srv1" {
				t.Fatalf("strSrvObjId = %#v", got["strSrvObjId"])
			}
			if tc.want != "" && got["strTask"] != tc.want {
				t.Fatalf("strTask = %#v, want %q", got["strTask"], tc.want)
			}
		})
	}
}

func TestW2TasksBuilders(t *testing.T) {
	// Simple strTask builders.
	for _, tc := range []struct {
		name string
		fn   func(string) (map[string]any, error)
	}{
		{"Get", BuildTasksGetRequest},
		{"Run", BuildTasksRunRequest},
		{"Suspend", BuildTasksSuspendRequest},
		{"Resume", BuildTasksResumeRequest},
		{"Cancel", BuildTasksCancelRequest},
		{"GetStatistics", BuildTasksGetStatisticsRequest},
		{"GetStatistics2", BuildTasksGetStatistics2Request},
		{"Delete", BuildTasksDeleteRequest},
		{"GetData", BuildTasksGetDataRequest},
		{"GetStartEvent", BuildTasksGetStartEventRequest},
	} {
		if _, err := tc.fn(""); err == nil {
			t.Errorf("%s: expected error for empty id", tc.name)
		}
		if p, err := tc.fn("100"); err != nil || p["strTask"] != "100" {
			t.Errorf("%s: got %#v err=%v", tc.name, p, err)
		}
	}

	// GetTaskGroup must use strTaskId (verified live).
	if _, err := BuildTasksGetGroupRequest(""); err == nil {
		t.Fatal("expected error for empty GetGroup id")
	}
	if p, err := BuildTasksGetGroupRequest("100"); err != nil || p["strTaskId"] != "100" || p["strTask"] != nil {
		t.Fatalf("GetGroup payload = %#v err=%v", p, err)
	}

	// ResolveTaskId.
	if _, err := BuildTasksResolveIDRequest(""); err == nil {
		t.Fatal("expected error")
	}
	if p, err := BuildTasksResolveIDRequest("prts-1"); err != nil || p["strPrtsTaskId"] != "prts-1" {
		t.Fatalf("ResolveID payload = %#v err=%v", p, err)
	}

	// GetHistory.
	if _, err := BuildTasksGetHistoryRequest(TaskHistoryRequest{}); err == nil {
		t.Fatal("expected error for empty taskID")
	}
	if _, err := BuildTasksGetHistoryRequest(TaskHistoryRequest{TaskID: "100", SortFields: []TaskHistorySort{{Name: ""}}}); err == nil {
		t.Fatal("expected error for empty sort field name")
	}
	hp, err := BuildTasksGetHistoryRequest(TaskHistoryRequest{
		TaskID:         "100",
		FieldsToReturn: []string{"event_id"},
		SortFields:     []TaskHistorySort{{Name: "rise_time", Asc: false}},
	})
	if err != nil {
		t.Fatalf("GetHistory: %v", err)
	}
	sf, _ := hp["pSortFields"].([]map[string]any)
	if len(sf) != 1 || sf[0]["type"] != "params" {
		t.Fatalf("unexpected pSortFields: %#v", hp["pSortFields"])
	}

	// Add/Update/AddHost/SetStartEvent.
	if _, err := BuildTasksAddRequest(nil); err == nil {
		t.Fatal("expected error")
	}
	if p, err := BuildTasksAddRequest(map[string]any{"TASK_NAME": "x"}); err != nil || p["pData"] == nil {
		t.Fatalf("Add payload = %#v err=%v", p, err)
	}
	if _, err := BuildTasksUpdateRequest("100", nil); err == nil {
		t.Fatal("expected error")
	}
	if p, err := BuildTasksUpdateRequest("100", map[string]any{"a": 1}); err != nil || p["strTask"] != "100" {
		t.Fatalf("Update payload = %#v err=%v", p, err)
	}
	if _, err := BuildTasksAddHostRequest("100", ""); err == nil {
		t.Fatal("expected error")
	}
	if p, err := BuildTasksAddHostRequest("100", "host-1"); err != nil || p["strHostName"] != "host-1" {
		t.Fatalf("AddHost payload = %#v err=%v", p, err)
	}
	if _, err := BuildTasksSetStartEventRequest("100", nil); err == nil {
		t.Fatal("expected error")
	}
	if p, err := BuildTasksSetStartEventRequest("100", map[string]any{"EVENT_TYPE": "PRTS_EVENT_NONE"}); err != nil || p["strTask"] != "100" {
		t.Fatalf("SetStartEvent payload = %#v err=%v", p, err)
	}

	// Host status iterators.
	if _, err := BuildTasksResetHostStatusIteratorRequest(HostStatusIteratorRequest{TaskID: "100", Lifetime: 0}); err == nil {
		t.Fatal("expected error for zero lifetime")
	}
	ip, err := BuildTasksResetHostStatusIteratorExRequest(HostStatusIteratorRequest{TaskID: "100", Lifetime: 30, FieldsToReturn: []string{"KLHST_WKS_HOSTNAME"}})
	if err != nil || ip["pFields2Order"] == nil {
		t.Fatalf("ResetHostStatusIteratorEx = %#v err=%v", ip, err)
	}
	if _, err := BuildTasksGetNextHostStatusRequest("it", 0); err == nil {
		t.Fatal("expected error for zero count")
	}
	if p, err := BuildTasksGetNextHostStatusRequest("it", 5); err != nil || p["nCount"] != 5 {
		t.Fatalf("GetNextHostStatus = %#v err=%v", p, err)
	}
	if _, err := BuildTasksGetHostStatusRecordsCountRequest(""); err == nil {
		t.Fatal("expected error")
	}
	if _, err := BuildTasksGetHostStatusRecordRangeRequest("it", 5, 2); err == nil {
		t.Fatal("expected error for inverted range")
	}
	if p, err := BuildTasksGetHostStatusRecordRangeRequest("it", 0, 10); err != nil || p["nEnd"] != 10 {
		t.Fatalf("GetHostStatusRecordRange = %#v err=%v", p, err)
	}
	if _, err := BuildTasksReleaseHostStatusIteratorRequest(""); err == nil {
		t.Fatal("expected error")
	}

	// GetAllOfHost + tasks iterator.
	if _, err := BuildTasksGetAllOfHostRequest("dom", ""); err == nil {
		t.Fatal("expected error")
	}
	if p, err := BuildTasksGetAllOfHostRequest("dom", "host-1"); err != nil || p["strDomainName"] != "dom" {
		t.Fatalf("GetAllOfHost = %#v err=%v", p, err)
	}
	tp := BuildTasksResetIteratorRequest(TasksIteratorFilter{GroupID: 0, IncludeSupergroups: true})
	if tp["bIncludeSupergroups"] != true || tp["nGroupId"] != 0 {
		t.Fatalf("ResetIterator = %#v", tp)
	}
	if _, err := BuildTasksGetNextRequest(""); err == nil {
		t.Fatal("expected error")
	}
	if _, err := BuildTasksReleaseIteratorRequest(""); err == nil {
		t.Fatal("expected error")
	}

	// ProtectPassword + UpdateCredPasswords + CancelUpdateCredPasswords.
	if _, err := BuildTasksProtectPasswordRequest(ProtectPasswordRequest{}); err == nil {
		t.Fatal("expected error")
	}
	if p, err := BuildTasksProtectPasswordRequest(ProtectPasswordRequest{Password: "s3cr3t"}); err != nil || p["strPassword"] != "s3cr3t" {
		t.Fatalf("ProtectPassword = %#v err=%v", p, err)
	}
	if _, err := BuildTasksUpdateCredPasswordsRequest(UpdateCredPasswordsRequest{User: "u"}); err == nil {
		t.Fatal("expected error for empty password")
	}
	if _, err := BuildTasksUpdateCredPasswordsRequest(UpdateCredPasswordsRequest{
		User: "u", NewPassword: "p", Actions: []CredUpdateAction{{TaskID: "100", Action: 9}},
	}); err == nil {
		t.Fatal("expected error for invalid PRTS_TASK_ACTION")
	}
	up, err := BuildTasksUpdateCredPasswordsRequest(UpdateCredPasswordsRequest{
		User: "svc", NewPassword: "new", OldPassword: "old",
		Actions: []CredUpdateAction{{TaskID: "101", Action: 1}},
	})
	if err != nil || up["wstrUser"] != "svc" || up["pActions"] == nil {
		t.Fatalf("UpdateCredPasswords = %#v err=%v", up, err)
	}
	if _, err := BuildTasksCancelUpdateCredPasswordsRequest(""); err == nil {
		t.Fatal("expected error")
	}
	if p, err := BuildTasksCancelUpdateCredPasswordsRequest("req-1"); err != nil || p["wstrRequestId"] != "req-1" {
		t.Fatalf("CancelUpdateCredPasswords = %#v err=%v", p, err)
	}
}

func TestW2SecretRedaction(t *testing.T) {
	const sentinel = "SUPER_SECRET_SENTINEL_VALUE"
	for _, tc := range []struct {
		name string
		val  any
	}{
		{"ProtectPasswordRequest", ProtectPasswordRequest{Password: sentinel}},
		{"ProtectedPassword", ProtectedPassword{Blob: []byte(sentinel)}},
		{"UpdateCredPasswordsRequest", UpdateCredPasswordsRequest{User: "admin", NewPassword: sentinel, OldPassword: sentinel}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if strings.Contains(fmt.Sprint(tc.val), sentinel) {
				t.Errorf("fmt.Sprint leaked secret")
			}
			if strings.Contains(fmt.Sprintf("%#v", tc.val), sentinel) {
				t.Errorf("GoString leaked secret")
			}
			b, err := json.Marshal(tc.val)
			if err != nil {
				t.Fatalf("json.Marshal: %v", err)
			}
			if strings.Contains(string(b), sentinel) {
				t.Errorf("json.Marshal leaked secret: %s", b)
			}
		})
	}
}

func TestW2ResponseDecoders(t *testing.T) {
	t.Run("GetTask live sample", func(t *testing.T) {
		body := []byte(`{"PxgRetVal":{"DisplayName":"Download updates to the Administration Server repository","PRTS_TASK_CREATION_DATE":{"type":"datetime","value":"2026-12-18T07:39:29Z"},"TASKID_PRODUCT_NAME":"1093","TASKID_VERSION":"1.0.0.0","TASK_NAME":"DoUpdate","TASK_UNIQUE_ID":"100"}}`)
		env, err := DecodeEnvelope(body)
		if err != nil {
			t.Fatalf("DecodeEnvelope: %v", err)
		}
		got, err := DecodeTaskSummaryEnvelope(env)
		if err != nil {
			t.Fatalf("DecodeTaskSummaryEnvelope: %v", err)
		}
		if got.ID != "100" || got.Name != "DoUpdate" || got.ProductName != "1093" || got.CreationDate == nil {
			t.Fatalf("unexpected summary: %+v", got)
		}
	})

	t.Run("GetTaskStatistics2 live sample and optionals", func(t *testing.T) {
		body := []byte(`{"PxgRetVal":{"1":0,"16":0,"2":0,"32":0,"4":1,"64":0,"8":0,"GNRL_COMPLETED_PERCENT":100,"KLTSK_NEED_RBT_CNT":0,"KLTSK_VIRT_PRGS":true,"KLTSK_ERR_REASONS_CNT":{"5":2}}}`)
		env, err := DecodeEnvelope(body)
		if err != nil {
			t.Fatalf("DecodeEnvelope: %v", err)
		}
		got, err := DecodeTaskStatisticsEnvelope(env)
		if err != nil {
			t.Fatalf("DecodeTaskStatisticsEnvelope: %v", err)
		}
		if got.Succeeded != 1 || got.CompletedPercent != 100 || got.VirtualProgress == nil || !*got.VirtualProgress || got.ErrorReasons["5"] != 2 {
			t.Fatalf("unexpected stats: %+v", got)
		}
	})

	t.Run("GetTaskStartEvent live sample", func(t *testing.T) {
		body := []byte(`{"PxgRetVal":{"EVENT_TYPE":"PRTS_EVENT_NONE","FILTER_EVENTS_COMPONENT_NAME":"","FILTER_EVENTS_INSTANCE_ID":"","FILTER_EVENTS_PRODUCT_NAME":"","FILTER_EVENTS_VERSION":""}}`)
		env, err := DecodeEnvelope(body)
		if err != nil {
			t.Fatalf("DecodeEnvelope: %v", err)
		}
		got, err := DecodeTaskStartEventEnvelope(env)
		if err != nil || got.EventType != "PRTS_EVENT_NONE" {
			t.Fatalf("unexpected start event: %+v err=%v", got, err)
		}
	})

	t.Run("Scalar and slice decoders", func(t *testing.T) {
		env, _ := DecodeEnvelope([]byte(`{"PxgRetVal":-1}`))
		if n, err := DecodeInt64RetValEnvelope(env); err != nil || n != -1 {
			t.Fatalf("int64 got %d err=%v", n, err)
		}
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal":"abc"}`))
		if s, err := DecodeNonEmptyStringRetValEnvelope(env); err != nil || s != "abc" {
			t.Fatalf("string got %q err=%v", s, err)
		}
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal":""}`))
		if _, err := DecodeNonEmptyStringRetValEnvelope(env); err == nil {
			t.Fatal("expected error for empty required string")
		}
		if s, err := DecodeStringRetValEnvelope(env); err != nil || s != "" {
			t.Fatalf("empty string allowed for CommitImportedTask cancel: %q err=%v", s, err)
		}
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal":["100","102"]}`))
		if arr, err := DecodeStringSliceRetValEnvelope(env); err != nil || len(arr) != 2 {
			t.Fatalf("slice got %#v err=%v", arr, err)
		}
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal":{"k":"v"}}`))
		if m, err := DecodeParamsRetValEnvelope(env); err != nil || len(m) != 1 {
			t.Fatalf("params got %#v err=%v", m, err)
		}
		encoded := base64.StdEncoding.EncodeToString([]byte("task-xml"))
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal":"` + encoded + `"}`))
		if b, err := DecodeExportTaskEnvelope(env); err != nil || string(b) != "task-xml" {
			t.Fatalf("export got %q err=%v", b, err)
		}
		if p, err := DecodeProtectedPasswordEnvelope(env); err != nil || string(p.Blob) != "task-xml" {
			t.Fatalf("protected password got err=%v", err)
		}
		env, _ = DecodeEnvelope([]byte(`{"PxgRetVal":"not-base64!!!"}`))
		if _, err := DecodeExportTaskEnvelope(env); err == nil {
			t.Fatal("expected base64 decode error")
		}
	})

	t.Run("Raw iterator decoders", func(t *testing.T) {
		if id, err := DecodeTasksIteratorRaw([]byte(`{"strTaskIteratorId":"D471"}`)); err != nil || id != "D471" {
			t.Fatalf("tasks iter got %q err=%v", id, err)
		}
		if _, err := DecodeTasksIteratorRaw([]byte(`{"strTaskIteratorId":"D471","extra":1}`)); err == nil {
			t.Fatal("expected error for extra field")
		}
		if id, err := DecodeHostStatusIteratorRaw([]byte(`{"strHostIteratorId":"H123"}`)); err != nil || id != "H123" {
			t.Fatalf("host status iter got %q err=%v", id, err)
		}
		if id, err := DecodeTaskHistoryIteratorRaw([]byte(`{"strIteratorId":"E999"}`)); err != nil || id != "E999" {
			t.Fatalf("history iter got %q err=%v", id, err)
		}
	})

	t.Run("GetNextTask raw", func(t *testing.T) {
		m, ok, err := DecodeNextTaskRaw([]byte(`{"pTaskData":{"TASK_UNIQUE_ID":"100"}}`))
		if err != nil || !ok || string(m["TASK_UNIQUE_ID"]) != `"100"` {
			t.Fatalf("got %#v ok=%v err=%v", m, ok, err)
		}
		m, ok, err = DecodeNextTaskRaw([]byte(`{"pTaskData":null}`))
		if err != nil || ok || m != nil {
			t.Fatalf("end got %#v ok=%v err=%v", m, ok, err)
		}
		if _, _, err := DecodeNextTaskRaw([]byte(`{"unexpected":1}`)); err == nil {
			t.Fatal("expected error for unknown member")
		}
	})

	t.Run("GetNextHostStatus and GetHostStatusRecordRange raw", func(t *testing.T) {
		b, err := DecodeNextHostStatusRaw([]byte(`{"nActual":0,"pHostStatus":{"statuses":[]},"PxgRetVal":false}`))
		if err != nil || b.HasMore || b.Actual != 0 || len(b.Statuses) != 0 {
			t.Fatalf("empty next host status: %+v err=%v", b, err)
		}
		b, err = DecodeNextHostStatusRaw([]byte(`{"nActual":1,"pHostStatus":{"statuses":[{"type":"params","value":{"KLHST_WKS_HOSTNAME":"h1"}}]},"PxgRetVal":true}`))
		if err != nil || !b.HasMore || b.Actual != 1 || len(b.Statuses) != 1 || string(b.Statuses[0]["KLHST_WKS_HOSTNAME"]) != `"h1"` {
			t.Fatalf("populated next host status: %+v err=%v", b, err)
		}
		r, err := DecodeHostStatusRecordRangeRaw([]byte(`{"pParHostStatus":null,"PxgRetVal":0}`))
		if err != nil || r.Total != 0 || len(r.Statuses) != 0 {
			t.Fatalf("null range: %+v err=%v", r, err)
		}
		r, err = DecodeHostStatusRecordRangeRaw([]byte(`{"pParHostStatus":{"statuses":[{"KLHST_WKS_HOSTNAME":"h2"}]},"PxgRetVal":1}`))
		if err != nil || r.Total != 1 || len(r.Statuses) != 1 || string(r.Statuses[0]["KLHST_WKS_HOSTNAME"]) != `"h2"` {
			t.Fatalf("populated range: %+v err=%v", r, err)
		}
		if _, err := DecodeNextHostStatusRaw([]byte(`{"nActual":-1,"pHostStatus":{"statuses":[]},"PxgRetVal":false}`)); err == nil {
			t.Fatal("expected error for negative nActual")
		}
	})

	t.Run("ImportTask raw", func(t *testing.T) {
		got, err := DecodeImportTaskRaw([]byte(`{"PxgRetVal":"imp-1","pCommitInfo":{"TASK_NAME":"DoUpdate"}}`))
		if err != nil || got.ImportID != "imp-1" || string(got.CommitInfo["TASK_NAME"]) != `"DoUpdate"` {
			t.Fatalf("import got %+v err=%v", got, err)
		}
		if _, err := DecodeImportTaskRaw([]byte(`{"PxgRetVal":"","pCommitInfo":{}}`)); err == nil {
			t.Fatal("expected error for empty import ID")
		}
		if _, err := DecodeImportTaskRaw([]byte(`{"PxgRetVal":"imp-1"}`)); err == nil {
			t.Fatal("expected error for missing pCommitInfo")
		}
	})

	t.Run("CredUpdate CheckActionState pStateData", func(t *testing.T) {
		raw := jsontext.Value(`{"PRTS_TASK_RESULTS":[{"type":"params","value":{"TASK_UNIQUE_ID":"101","DisplayName":"TestTask","PRTS_TASK_GROUPNAME":"Managed devices","PRTS_TASK_RESULT":1,"PRTS_TASK_VSERVERNAME":""}}]}`)
		res, err := DecodeCredUpdateStateData(raw)
		if err != nil || len(res) != 1 || res[0].TaskID != "101" || res[0].Result != 1 || res[0].DisplayName != "TestTask" {
			t.Fatalf("cred update state got %+v err=%v", res, err)
		}
		empty, err := DecodeCredUpdateStateData(jsontext.Value(`{}`))
		if err != nil || len(empty) != 0 {
			t.Fatalf("empty cred update state got %+v err=%v", empty, err)
		}
	})
}
