package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	MethodTasksGet                     = "/api/v1.0/Tasks.GetTask"
	MethodTasksRun                     = "/api/v1.0/Tasks.RunTask"
	MethodTasksSuspend                 = "/api/v1.0/Tasks.SuspendTask"
	MethodTasksResume                  = "/api/v1.0/Tasks.ResumeTask"
	MethodTasksCancel                  = "/api/v1.0/Tasks.CancelTask"
	MethodTasksGetStatistics           = "/api/v1.0/Tasks.GetTaskStatistics"
	MethodTasksGetStatistics2          = "/api/v1.0/Tasks.GetTaskStatistics2"
	MethodTasksGetHistory              = "/api/v1.0/Tasks.GetTaskHistory"
	MethodTasksDelete                  = "/api/v1.0/Tasks.DeleteTask"
	MethodTasksGetData                 = "/api/v1.0/Tasks.GetTaskData"
	MethodTasksAdd                     = "/api/v1.0/Tasks.AddTask"
	MethodTasksUpdate                  = "/api/v1.0/Tasks.UpdateTask"
	MethodTasksAddHost                 = "/api/v1.0/Tasks.AddHostToTask"
	MethodTasksProtectPassword         = "/api/v1.0/Tasks.ProtectPassword"
	MethodTasksSetStartEvent           = "/api/v1.0/Tasks.SetTaskStartEvent"
	MethodTasksGetStartEvent           = "/api/v1.0/Tasks.GetTaskStartEvent"
	MethodTasksResetHostStatusIterator = "/api/v1.0/Tasks.ResetHostIteratorForTaskStatus"
	MethodTasksGetNextHostStatus       = "/api/v1.0/Tasks.GetNextHostStatus"
	MethodTasksResetHostStatusIterEx   = "/api/v1.0/Tasks.ResetHostIteratorForTaskStatusEx"
	MethodTasksGetHostStatusCount      = "/api/v1.0/Tasks.GetHostStatusRecordsCount"
	MethodTasksGetHostStatusRange      = "/api/v1.0/Tasks.GetHostStatusRecordRange"
	MethodTasksReleaseHostStatusIter   = "/api/v1.0/Tasks.ReleaseHostStatusIterator"
	MethodTasksGetAllOfHost            = "/api/v1.0/Tasks.GetAllTasksOfHost"
	MethodTasksGetGroup                = "/api/v1.0/Tasks.GetTaskGroup"
	MethodTasksResolveID               = "/api/v1.0/Tasks.ResolveTaskId"
	MethodTasksResetIterator           = "/api/v1.0/Tasks.ResetTasksIterator"
	MethodTasksGetNext                 = "/api/v1.0/Tasks.GetNextTask"
	MethodTasksReleaseIterator         = "/api/v1.0/Tasks.ReleaseTasksIterator"
	MethodTasksUpdateCredPasswords     = "/api/v1.0/Tasks.UpdateCredPasswords"
	MethodTasksCancelUpdateCredPwds    = "/api/v1.0/Tasks.CancelUpdateCredPasswords"
)

// Native KSC error module/code constants observed on W2 Tasks methods.
const (
	ErrModuleKLTSK         = "KLTSK"
	ErrCodeGroupTaskAbsent = 3702
)

// Task statistics and attribute keys observed live on KSC Linux 17.0.0.3992 or
// documented in the KSC 17 Open API reference.
const (
	AttrTaskUniqueID       = "TASK_UNIQUE_ID"
	AttrTaskName           = "TASK_NAME"
	AttrTaskDisplayName    = "DisplayName"
	AttrTaskCreationDate   = "PRTS_TASK_CREATION_DATE"
	AttrTaskProductName    = "TASKID_PRODUCT_NAME"
	AttrTaskVersion        = "TASKID_VERSION"
	AttrTaskComponentName  = "TASKID_COMPONENT_NAME"
	AttrTaskInstanceID     = "TASKID_INSTANCE_ID"
	AttrTaskEventType      = "EVENT_TYPE"
	AttrTaskCompletedPct   = "GNRL_COMPLETED_PERCENT"
	AttrTaskNeedRebootCnt  = "KLTSK_NEED_RBT_CNT"
	AttrTaskVirtualProg    = "KLTSK_VIRT_PRGS"
	AttrTaskErrReasonsCnt  = "KLTSK_ERR_REASONS_CNT"
	AttrTaskStatuses       = "statuses"
	AttrCredTaskResults    = "PRTS_TASK_RESULTS"
	AttrCredTaskAction     = "PRTS_TASK_ACTION"
	AttrCredTaskResult     = "PRTS_TASK_RESULT"
	AttrCredTaskGroupName  = "PRTS_TASK_GROUPNAME"
	AttrCredTaskVServer    = "PRTS_TASK_VSERVERNAME"
	AttrTaskImportGroupID  = "PRTS_TASK_GROUPID"
	AttrTaskImportHostList = "HostList"
	AttrTaskImportQueryID  = ".HstQueryId"
)

func IsTaskNotFound(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	return (te.PxgError.Module == "KLSTD" && te.PxgError.Code == 1186) ||
		(te.PxgError.Module == ErrModuleKLTSK && te.PxgError.Code == ErrCodeGroupTaskAbsent)
}

// IsHostAccessDenied reports whether err is KLSTD 1184 (returned by
// Tasks.GetAllTasksOfHost for unknown or unauthorized hosts).
func IsHostAccessDenied(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	return te.PxgError.Module == "KLSTD" && te.PxgError.Code == 1184
}

// TaskSummary holds attributes returned by Tasks.GetTask.

type TaskSummary struct {
	ID           string
	Name         string
	DisplayName  string
	ProductName  string
	Version      string
	CreationDate *time.Time
	Raw          map[string]jsontext.Value
}

// TaskStatistics holds decoded counters from Tasks.GetTaskStatistics / GetTaskStatistics2.
type TaskStatistics struct {
	NotDistributed   int64
	Running          int64
	Succeeded        int64
	Warning          int64
	Failed           int64
	Scheduled        int64
	Paused           int64
	NeedReboot       int64
	CompletedPercent int64
	VirtualProgress  *bool
	ErrorReasons     map[string]int64
}

// TaskStartEvent holds attributes returned by Tasks.GetTaskStartEvent or HostTasks.GetTaskStartEvent.
type TaskStartEvent struct {
	EventType           string
	FilterProductName   string
	FilterVersion       string
	FilterComponentName string
	FilterInstanceID    string
	Raw                 map[string]jsontext.Value
}

// TaskHistorySort orders results from Tasks.GetTaskHistory.
type TaskHistorySort struct {
	Name string
	Asc  bool
}

// TaskHistoryRequest configures Tasks.GetTaskHistory.
type TaskHistoryRequest struct {
	TaskID         string
	FieldsToReturn []string
	SortFields     []TaskHistorySort
	HostName       string
	Filter         map[string]any
}

// TasksIteratorFilter configures Tasks.ResetTasksIterator.
type TasksIteratorFilter struct {
	GroupID            int
	GroupIDSignificant bool
	ProductName        string
	Version            string
	ComponentName      string
	InstanceID         string
	TaskName           string
	IncludeSupergroups bool
}

// HostStatusIteratorRequest configures Tasks.ResetHostIteratorForTaskStatus
// and Tasks.ResetHostIteratorForTaskStatusEx.
type HostStatusIteratorRequest struct {
	TaskID         string
	FieldsToReturn []string
	FieldsToOrder  []string
	HostStateMask  int
	Lifetime       int
}

// HostStatusBatch holds output from Tasks.GetNextHostStatus.
type HostStatusBatch struct {
	HasMore  bool
	Actual   int64
	Statuses []map[string]jsontext.Value
}

// HostStatusRange holds output from Tasks.GetHostStatusRecordRange.
type HostStatusRange struct {
	Total    int64
	Statuses []map[string]jsontext.Value
}

// ProtectPasswordRequest wraps a plaintext password for Tasks.ProtectPassword.
// Fields are excluded from JSON marshaling and redacted on formatting.
type ProtectPasswordRequest struct {
	Password string `json:"-"`
}

func (ProtectPasswordRequest) String() string     { return "kscapi.ProtectPasswordRequest{[REDACTED]}" }
func (r ProtectPasswordRequest) GoString() string { return r.String() }

// ProtectedPassword wraps an encrypted password returned by Tasks.ProtectPassword.
type ProtectedPassword struct {
	Blob []byte `json:"-"`
}

func (ProtectedPassword) String() string     { return "kscapi.ProtectedPassword{[REDACTED]}" }
func (p ProtectedPassword) GoString() string { return p.String() }

// CredUpdateAction specifies one per-task credential update action.
type CredUpdateAction struct {
	TaskID string
	Action int // 0: delete credentials, 1: forced password change
}

// UpdateCredPasswordsRequest configures Tasks.UpdateCredPasswords.
// Password fields are excluded from JSON marshaling and redacted on formatting.
type UpdateCredPasswordsRequest struct {
	User        string             `json:"-"`
	NewPassword string             `json:"-"`
	OldPassword string             `json:"-"`
	Actions     []CredUpdateAction `json:"-"`
}

func (UpdateCredPasswordsRequest) String() string {
	return "kscapi.UpdateCredPasswordsRequest{[REDACTED]}"
}
func (r UpdateCredPasswordsRequest) GoString() string { return r.String() }

// CredUpdateTaskResult represents one entry in CheckActionState pStateData.PRTS_TASK_RESULTS
// for Tasks.UpdateCredPasswords.
type CredUpdateTaskResult struct {
	TaskID      string
	DisplayName string
	GroupName   string
	VServerName string
	Result      int64 // -1: error, 0: unchanged, 1: changed, 2: needs approval
}

// --- GroupTaskControlApi request builders ---

// --- Tasks request builders ---

func BuildTasksGetRequest(taskID string) (map[string]any, error) {
	return taskStrTaskPayload(taskID)
}

func BuildTasksRunRequest(taskID string) (map[string]any, error) {
	return taskStrTaskPayload(taskID)
}

func BuildTasksSuspendRequest(taskID string) (map[string]any, error) {
	return taskStrTaskPayload(taskID)
}

func BuildTasksResumeRequest(taskID string) (map[string]any, error) {
	return taskStrTaskPayload(taskID)
}

func BuildTasksCancelRequest(taskID string) (map[string]any, error) {
	return taskStrTaskPayload(taskID)
}

func BuildTasksGetStatisticsRequest(taskID string) (map[string]any, error) {
	return taskStrTaskPayload(taskID)
}

func BuildTasksGetStatistics2Request(taskID string) (map[string]any, error) {
	return taskStrTaskPayload(taskID)
}

func BuildTasksGetHistoryRequest(req TaskHistoryRequest) (map[string]any, error) {
	if strings.TrimSpace(req.TaskID) == "" {
		return nil, fmt.Errorf("kscapi: strTask is required")
	}
	fields := req.FieldsToReturn
	if fields == nil {
		fields = []string{}
	}
	sortFields := make([]map[string]any, 0, len(req.SortFields))
	for i, s := range req.SortFields {
		if strings.TrimSpace(s.Name) == "" {
			return nil, fmt.Errorf("kscapi: pSortFields[%d].Name is required", i)
		}
		sortFields = append(sortFields, map[string]any{
			"type": "params",
			"value": map[string]any{
				"Name": s.Name,
				"Asc":  s.Asc,
			},
		})
	}
	filter := req.Filter
	if filter == nil {
		filter = map[string]any{}
	}
	return map[string]any{
		"strTask":        req.TaskID,
		"pFields2Return": fields,
		"pSortFields":    sortFields,
		"strHostName":    req.HostName,
		"pFilter":        filter,
	}, nil
}

func BuildTasksDeleteRequest(taskID string) (map[string]any, error) {
	return taskStrTaskPayload(taskID)
}

func BuildTasksGetDataRequest(taskID string) (map[string]any, error) {
	return taskStrTaskPayload(taskID)
}

func BuildTasksAddRequest(data map[string]any) (map[string]any, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	return map[string]any{"pData": data}, nil
}

func BuildTasksUpdateRequest(taskID string, data map[string]any) (map[string]any, error) {
	payload, err := taskStrTaskPayload(taskID)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	payload["pData"] = data
	return payload, nil
}

func BuildTasksAddHostRequest(taskID, hostName string) (map[string]any, error) {
	payload, err := taskStrTaskPayload(taskID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(hostName) == "" {
		return nil, fmt.Errorf("kscapi: strHostName is required")
	}
	payload["strHostName"] = hostName
	return payload, nil
}

func BuildTasksProtectPasswordRequest(req ProtectPasswordRequest) (map[string]any, error) {
	if req.Password == "" {
		return nil, fmt.Errorf("kscapi: strPassword is required")
	}
	return map[string]any{"strPassword": req.Password}, nil
}

func BuildTasksSetStartEventRequest(taskID string, data map[string]any) (map[string]any, error) {
	payload, err := taskStrTaskPayload(taskID)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	payload["pData"] = data
	return payload, nil
}

func BuildTasksGetStartEventRequest(taskID string) (map[string]any, error) {
	return taskStrTaskPayload(taskID)
}

func BuildTasksResetHostStatusIteratorRequest(req HostStatusIteratorRequest) (map[string]any, error) {
	if strings.TrimSpace(req.TaskID) == "" {
		return nil, fmt.Errorf("kscapi: strTask is required")
	}
	if req.Lifetime <= 0 {
		return nil, fmt.Errorf("kscapi: nLifetime must be > 0")
	}
	fields := req.FieldsToReturn
	if fields == nil {
		fields = []string{}
	}
	return map[string]any{
		"strTask":        req.TaskID,
		"pFields2Return": fields,
		"nHostStateMask": req.HostStateMask,
		"nLifetime":      req.Lifetime,
	}, nil
}

func BuildTasksResetHostStatusIteratorExRequest(req HostStatusIteratorRequest) (map[string]any, error) {
	payload, err := BuildTasksResetHostStatusIteratorRequest(req)
	if err != nil {
		return nil, err
	}
	order := req.FieldsToOrder
	if order == nil {
		order = []string{}
	}
	payload["pFields2Order"] = order
	return payload, nil
}

func BuildTasksGetNextHostStatusRequest(hostIteratorID string, count int) (map[string]any, error) {
	if strings.TrimSpace(hostIteratorID) == "" {
		return nil, fmt.Errorf("kscapi: strHostIteratorId is required")
	}
	if count <= 0 {
		return nil, fmt.Errorf("kscapi: nCount must be > 0")
	}
	return map[string]any{
		"strHostIteratorId": hostIteratorID,
		"nCount":            count,
	}, nil
}

func BuildTasksGetHostStatusRecordsCountRequest(hostIteratorID string) (map[string]any, error) {
	return taskHostIterPayload(hostIteratorID)
}

func BuildTasksGetHostStatusRecordRangeRequest(hostIteratorID string, start, end int) (map[string]any, error) {
	payload, err := taskHostIterPayload(hostIteratorID)
	if err != nil {
		return nil, err
	}
	if start < 0 || end < start {
		return nil, fmt.Errorf("kscapi: invalid range [%d, %d]", start, end)
	}
	payload["nStart"] = start
	payload["nEnd"] = end
	return payload, nil
}

func BuildTasksReleaseHostStatusIteratorRequest(hostIteratorID string) (map[string]any, error) {
	return taskHostIterPayload(hostIteratorID)
}

func BuildTasksGetAllOfHostRequest(domainName, hostName string) (map[string]any, error) {
	if strings.TrimSpace(hostName) == "" {
		return nil, fmt.Errorf("kscapi: strHostName is required")
	}
	return map[string]any{
		"strDomainName": domainName,
		"strHostName":   hostName,
	}, nil
}

// BuildTasksGetGroupRequest uses "strTaskId" (verified live: "strTask" returns KLSTD 1187).
func BuildTasksGetGroupRequest(taskID string) (map[string]any, error) {
	if strings.TrimSpace(taskID) == "" {
		return nil, fmt.Errorf("kscapi: strTaskId is required")
	}
	return map[string]any{"strTaskId": taskID}, nil
}

func BuildTasksResolveIDRequest(prtsTaskID string) (map[string]any, error) {
	if strings.TrimSpace(prtsTaskID) == "" {
		return nil, fmt.Errorf("kscapi: strPrtsTaskId is required")
	}
	return map[string]any{"strPrtsTaskId": prtsTaskID}, nil
}

func BuildTasksResetIteratorRequest(f TasksIteratorFilter) map[string]any {
	return map[string]any{
		"nGroupId":            f.GroupID,
		"bGroupIdSignificant": f.GroupIDSignificant,
		"strProductName":      f.ProductName,
		"strVersion":          f.Version,
		"strComponentName":    f.ComponentName,
		"strInstanceId":       f.InstanceID,
		"strTaskName":         f.TaskName,
		"bIncludeSupergroups": f.IncludeSupergroups,
	}
}

func BuildTasksGetNextRequest(taskIteratorID string) (map[string]any, error) {
	return taskTaskIterPayload(taskIteratorID)
}

func BuildTasksReleaseIteratorRequest(taskIteratorID string) (map[string]any, error) {
	return taskTaskIterPayload(taskIteratorID)
}

func BuildTasksUpdateCredPasswordsRequest(req UpdateCredPasswordsRequest) (map[string]any, error) {
	if strings.TrimSpace(req.User) == "" {
		return nil, fmt.Errorf("kscapi: wstrUser is required")
	}
	if req.NewPassword == "" {
		return nil, fmt.Errorf("kscapi: wstrPass is required")
	}
	actions := make([]map[string]any, 0, len(req.Actions))
	for i, a := range req.Actions {
		if strings.TrimSpace(a.TaskID) == "" {
			return nil, fmt.Errorf("kscapi: pActions[%d].TASK_UNIQUE_ID is required", i)
		}
		if a.Action != 0 && a.Action != 1 {
			return nil, fmt.Errorf("kscapi: pActions[%d].PRTS_TASK_ACTION must be 0 or 1", i)
		}
		actions = append(actions, map[string]any{
			"type": "params",
			"value": map[string]any{
				AttrTaskUniqueID:   a.TaskID,
				AttrCredTaskAction: a.Action,
			},
		})
	}
	payload := map[string]any{
		"wstrUser":    req.User,
		"wstrPass":    req.NewPassword,
		"wstrOldPass": req.OldPassword,
	}
	if len(actions) > 0 {
		payload["pActions"] = actions
	}
	return payload, nil
}

func BuildTasksCancelUpdateCredPasswordsRequest(requestID string) (map[string]any, error) {
	if strings.TrimSpace(requestID) == "" {
		return nil, fmt.Errorf("kscapi: wstrRequestId is required")
	}
	return map[string]any{"wstrRequestId": requestID}, nil
}

// DecodeExportTaskEnvelope decodes base64 task bytes from GroupTaskControlApi.ExportTask.
func DecodeExportTaskEnvelope(env Envelope) ([]byte, error) {
	return taskDecodeBase64String(env.PxgRetVal)
}

// DecodeProtectedPasswordEnvelope decodes base64 encrypted password bytes from Tasks.ProtectPassword.
func DecodeProtectedPasswordEnvelope(env Envelope) (ProtectedPassword, error) {
	b, err := taskDecodeBase64String(env.PxgRetVal)
	if err != nil {
		return ProtectedPassword{}, err
	}
	return ProtectedPassword{Blob: b}, nil
}

// DecodeTaskSummaryEnvelope decodes Tasks.GetTask.
func DecodeTaskSummaryEnvelope(env Envelope) (TaskSummary, error) {
	m, err := taskDecodeObject(env.PxgRetVal)
	if err != nil {
		return TaskSummary{}, err
	}
	out := TaskSummary{Raw: m}
	if v, ok, err := taskOptString(m, AttrTaskUniqueID); err != nil {
		return TaskSummary{}, err
	} else if ok {
		out.ID = v
	}
	if v, ok, err := taskOptString(m, AttrTaskName); err != nil {
		return TaskSummary{}, err
	} else if ok {
		out.Name = v
	}
	if v, ok, err := taskOptString(m, AttrTaskDisplayName); err != nil {
		return TaskSummary{}, err
	} else if ok {
		out.DisplayName = v
	}
	if v, ok, err := taskOptString(m, AttrTaskProductName); err != nil {
		return TaskSummary{}, err
	} else if ok {
		out.ProductName = v
	}
	if v, ok, err := taskOptString(m, AttrTaskVersion); err != nil {
		return TaskSummary{}, err
	} else if ok {
		out.Version = v
	}
	if rawDate, exists := m[AttrTaskCreationDate]; exists {
		ts, _, err := optionalDateTime(rawDate)
		if err != nil {
			return TaskSummary{}, ErrMalformedResponse
		}
		out.CreationDate = ts
	}
	return out, nil
}

// DecodeTaskStatisticsEnvelope decodes Tasks.GetTaskStatistics and Tasks.GetTaskStatistics2.
func DecodeTaskStatisticsEnvelope(env Envelope) (TaskStatistics, error) {
	m, err := taskDecodeObject(env.PxgRetVal)
	if err != nil {
		return TaskStatistics{}, err
	}
	var out TaskStatistics
	intFields := []struct {
		key string
		dst *int64
	}{
		{"1", &out.NotDistributed},
		{"2", &out.Running},
		{"4", &out.Succeeded},
		{"8", &out.Warning},
		{"16", &out.Failed},
		{"32", &out.Scheduled},
		{"64", &out.Paused},
		{AttrTaskNeedRebootCnt, &out.NeedReboot},
		{AttrTaskCompletedPct, &out.CompletedPercent},
	}
	for _, f := range intFields {
		if raw, ok := m[f.key]; ok {
			v, present, isNull, err := DecodePxgInt64(raw)
			if err != nil || (!present && !isNull) {
				return TaskStatistics{}, ErrMalformedResponse
			}
			*f.dst = v
		}
	}
	if raw, ok := m[AttrTaskVirtualProg]; ok && raw.Kind() != 'n' {
		var b bool
		if err := json.Unmarshal(raw, &b); err != nil {
			return TaskStatistics{}, ErrMalformedResponse
		}
		out.VirtualProgress = &b
	}
	if raw, ok := m[AttrTaskErrReasonsCnt]; ok && raw.Kind() != 'n' {
		em, err := taskDecodeObject(raw)
		if err != nil {
			return TaskStatistics{}, ErrMalformedResponse
		}
		out.ErrorReasons = make(map[string]int64, len(em))
		for k, v := range em {
			n, present, _, err := DecodePxgInt64(v)
			if err != nil || !present {
				return TaskStatistics{}, ErrMalformedResponse
			}
			out.ErrorReasons[k] = n
		}
	}
	return out, nil
}

// DecodeTaskStartEventEnvelope decodes Tasks.GetTaskStartEvent and HostTasks.GetTaskStartEvent.
func DecodeTaskStartEventEnvelope(env Envelope) (TaskStartEvent, error) {
	m, err := taskDecodeObject(env.PxgRetVal)
	if err != nil {
		return TaskStartEvent{}, err
	}
	out := TaskStartEvent{Raw: m}
	for _, f := range []struct {
		key string
		dst *string
	}{
		{AttrTaskEventType, &out.EventType},
		{"FILTER_EVENTS_PRODUCT_NAME", &out.FilterProductName},
		{"FILTER_EVENTS_VERSION", &out.FilterVersion},
		{"FILTER_EVENTS_COMPONENT_NAME", &out.FilterComponentName},
		{"FILTER_EVENTS_INSTANCE_ID", &out.FilterInstanceID},
	} {
		if v, ok, err := taskOptString(m, f.key); err != nil {
			return TaskStartEvent{}, err
		} else if ok {
			*f.dst = v
		}
	}
	return out, nil
}

// DecodeTaskHistoryIteratorRaw decodes {"strIteratorId": "..."} from Tasks.GetTaskHistory.
func DecodeTaskHistoryIteratorRaw(body []byte) (string, error) {
	return taskDecodeTopLevelString(body, "strIteratorId")
}

// DecodeTasksIteratorRaw decodes {"strTaskIteratorId": "..."} from Tasks.ResetTasksIterator.
func DecodeTasksIteratorRaw(body []byte) (string, error) {
	return taskDecodeTopLevelString(body, "strTaskIteratorId")
}

// DecodeHostStatusIteratorRaw decodes {"strHostIteratorId": "..."} from
// Tasks.ResetHostIteratorForTaskStatus and Tasks.ResetHostIteratorForTaskStatusEx.
func DecodeHostStatusIteratorRaw(body []byte) (string, error) {
	return taskDecodeTopLevelString(body, "strHostIteratorId")
}

// DecodeNextTaskRaw decodes {"pTaskData": {...}} or {"pTaskData": null} from
// Tasks.GetNextTask and HostTasks.GetNextTask. Returns (nil, false, nil) at end of iteration.
func DecodeNextTaskRaw(body []byte) (map[string]jsontext.Value, bool, error) {
	var raw struct {
		TaskData jsontext.Value `json:"pTaskData"`
	}
	if err := json.Unmarshal(body, &raw, json.RejectUnknownMembers(true)); err != nil {
		return nil, false, ErrMalformedResponse
	}
	if len(raw.TaskData) == 0 || raw.TaskData.Kind() == 'n' {
		return nil, false, nil
	}
	m, err := taskDecodeObject(raw.TaskData)
	if err != nil {
		return nil, false, err
	}
	return m, true, nil
}

// DecodeNextHostStatusRaw decodes Tasks.GetNextHostStatus raw envelope:
// {"nActual": 0, "pHostStatus": {"statuses": []}, "PxgRetVal": false}.
func DecodeNextHostStatusRaw(body []byte) (HostStatusBatch, error) {
	var raw struct {
		HasMore    jsontext.Value `json:"PxgRetVal"`
		Actual     jsontext.Value `json:"nActual"`
		HostStatus jsontext.Value `json:"pHostStatus"`
	}
	if err := json.Unmarshal(body, &raw, json.RejectUnknownMembers(true)); err != nil {
		return HostStatusBatch{}, ErrMalformedResponse
	}
	if len(raw.HasMore) == 0 || raw.HasMore.Kind() != 't' && raw.HasMore.Kind() != 'f' {
		return HostStatusBatch{}, ErrMalformedResponse
	}
	var hasMore bool
	if err := json.Unmarshal(raw.HasMore, &hasMore); err != nil {
		return HostStatusBatch{}, ErrMalformedResponse
	}
	actual, ok, _, err := DecodePxgInt64(raw.Actual)
	if err != nil || !ok || actual < 0 {
		return HostStatusBatch{}, ErrMalformedResponse
	}
	statuses, err := taskDecodeStatusesContainer(raw.HostStatus)
	if err != nil {
		return HostStatusBatch{}, err
	}
	return HostStatusBatch{
		HasMore:  hasMore,
		Actual:   actual,
		Statuses: statuses,
	}, nil
}

// DecodeHostStatusRecordRangeRaw decodes Tasks.GetHostStatusRecordRange raw envelope:
// {"pParHostStatus": null | {"statuses": [...]}, "PxgRetVal": 0}.
func DecodeHostStatusRecordRangeRaw(body []byte) (HostStatusRange, error) {
	var raw struct {
		Total      jsontext.Value `json:"PxgRetVal"`
		HostStatus jsontext.Value `json:"pParHostStatus"`
	}
	if err := json.Unmarshal(body, &raw, json.RejectUnknownMembers(true)); err != nil {
		return HostStatusRange{}, ErrMalformedResponse
	}
	total, ok, _, err := DecodePxgInt64(raw.Total)
	if err != nil || !ok || total < 0 {
		return HostStatusRange{}, ErrMalformedResponse
	}
	statuses, err := taskDecodeStatusesContainer(raw.HostStatus)
	if err != nil {
		return HostStatusRange{}, err
	}
	return HostStatusRange{
		Total:    total,
		Statuses: statuses,
	}, nil
}

// DecodeCredUpdateStateData decodes PRTS_TASK_RESULTS from CheckActionState
// pStateData after Tasks.UpdateCredPasswords finalizes.
func DecodeCredUpdateStateData(raw jsontext.Value) ([]CredUpdateTaskResult, error) {
	m, err := taskDecodeObject(raw)
	if err != nil {
		return nil, err
	}
	arrRaw, ok := m[AttrCredTaskResults]
	if !ok || arrRaw.Kind() == 'n' {
		return []CredUpdateTaskResult{}, nil
	}
	if arrRaw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var items []jsontext.Value
	if err := json.Unmarshal(arrRaw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]CredUpdateTaskResult, 0, len(items))
	for _, it := range items {
		im, err := taskUnwrapParamsOrObject(it)
		if err != nil {
			return nil, err
		}
		var r CredUpdateTaskResult
		if v, ok, err := taskOptString(im, AttrTaskUniqueID); err != nil {
			return nil, err
		} else if ok {
			r.TaskID = v
		}
		if v, ok, err := taskOptString(im, AttrTaskDisplayName); err != nil {
			return nil, err
		} else if ok {
			r.DisplayName = v
		}
		if v, ok, err := taskOptString(im, AttrCredTaskGroupName); err != nil {
			return nil, err
		} else if ok {
			r.GroupName = v
		}
		if v, ok, err := taskOptString(im, AttrCredTaskVServer); err != nil {
			return nil, err
		} else if ok {
			r.VServerName = v
		}
		if rv, exists := im[AttrCredTaskResult]; exists {
			n, present, _, err := DecodePxgInt64(rv)
			if err != nil || !present {
				return nil, ErrMalformedResponse
			}
			r.Result = n
		}
		out = append(out, r)
	}
	return out, nil
}
