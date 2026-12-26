package kscapi

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// KSC OpenAPI v1.0 method paths for W2 Tasks (GroupTaskControlApi, HostTasks, Tasks).
// All 45 methods were verified present via Limits.IsMethodPresent on KSC Linux 17.0.0.3992.
// Prefixed with W2Method to avoid collisions with other waves until root integration.
const (
	// GroupTaskControlApi (7 methods).
	W2MethodGroupTaskResetClusterIterator = "/api/v1.0/GroupTaskControlApi.ResetTasksIteratorForCluster"
	W2MethodGroupTaskRequestStatistics    = "/api/v1.0/GroupTaskControlApi.RequestStatistics"
	W2MethodGroupTaskGetByRevision        = "/api/v1.0/GroupTaskControlApi.GetTaskByRevision"
	W2MethodGroupTaskRestoreFromRevision  = "/api/v1.0/GroupTaskControlApi.RestoreTaskFromRevision"
	W2MethodGroupTaskExport               = "/api/v1.0/GroupTaskControlApi.ExportTask"
	W2MethodGroupTaskImport               = "/api/v1.0/GroupTaskControlApi.ImportTask"
	W2MethodGroupTaskCommitImport         = "/api/v1.0/GroupTaskControlApi.CommitImportedTask"

	// HostTasks (8 methods).
	W2MethodHostTasksResetIterator = "/api/v1.0/HostTasks.ResetTasksIterator"
	W2MethodHostTasksGetNext       = "/api/v1.0/HostTasks.GetNextTask"
	W2MethodHostTasksGetData       = "/api/v1.0/HostTasks.GetTaskData"
	W2MethodHostTasksAdd           = "/api/v1.0/HostTasks.AddTask"
	W2MethodHostTasksUpdate        = "/api/v1.0/HostTasks.UpdateTask"
	W2MethodHostTasksDelete        = "/api/v1.0/HostTasks.DeleteTask"
	W2MethodHostTasksSetStartEvent = "/api/v1.0/HostTasks.SetTaskStartEvent"
	W2MethodHostTasksGetStartEvent = "/api/v1.0/HostTasks.GetTaskStartEvent"

	// Tasks (30 methods).
	W2MethodTasksGet                     = "/api/v1.0/Tasks.GetTask"
	W2MethodTasksRun                     = "/api/v1.0/Tasks.RunTask"
	W2MethodTasksSuspend                 = "/api/v1.0/Tasks.SuspendTask"
	W2MethodTasksResume                  = "/api/v1.0/Tasks.ResumeTask"
	W2MethodTasksCancel                  = "/api/v1.0/Tasks.CancelTask"
	W2MethodTasksGetStatistics           = "/api/v1.0/Tasks.GetTaskStatistics"
	W2MethodTasksGetStatistics2          = "/api/v1.0/Tasks.GetTaskStatistics2"
	W2MethodTasksGetHistory              = "/api/v1.0/Tasks.GetTaskHistory"
	W2MethodTasksDelete                  = "/api/v1.0/Tasks.DeleteTask"
	W2MethodTasksGetData                 = "/api/v1.0/Tasks.GetTaskData"
	W2MethodTasksAdd                     = "/api/v1.0/Tasks.AddTask"
	W2MethodTasksUpdate                  = "/api/v1.0/Tasks.UpdateTask"
	W2MethodTasksAddHost                 = "/api/v1.0/Tasks.AddHostToTask"
	W2MethodTasksProtectPassword         = "/api/v1.0/Tasks.ProtectPassword"
	W2MethodTasksSetStartEvent           = "/api/v1.0/Tasks.SetTaskStartEvent"
	W2MethodTasksGetStartEvent           = "/api/v1.0/Tasks.GetTaskStartEvent"
	W2MethodTasksResetHostStatusIterator = "/api/v1.0/Tasks.ResetHostIteratorForTaskStatus"
	W2MethodTasksGetNextHostStatus       = "/api/v1.0/Tasks.GetNextHostStatus"
	W2MethodTasksResetHostStatusIterEx   = "/api/v1.0/Tasks.ResetHostIteratorForTaskStatusEx"
	W2MethodTasksGetHostStatusCount      = "/api/v1.0/Tasks.GetHostStatusRecordsCount"
	W2MethodTasksGetHostStatusRange      = "/api/v1.0/Tasks.GetHostStatusRecordRange"
	W2MethodTasksReleaseHostStatusIter   = "/api/v1.0/Tasks.ReleaseHostStatusIterator"
	W2MethodTasksGetAllOfHost            = "/api/v1.0/Tasks.GetAllTasksOfHost"
	W2MethodTasksGetGroup                = "/api/v1.0/Tasks.GetTaskGroup"
	W2MethodTasksResolveID               = "/api/v1.0/Tasks.ResolveTaskId"
	W2MethodTasksResetIterator           = "/api/v1.0/Tasks.ResetTasksIterator"
	W2MethodTasksGetNext                 = "/api/v1.0/Tasks.GetNextTask"
	W2MethodTasksReleaseIterator         = "/api/v1.0/Tasks.ReleaseTasksIterator"
	W2MethodTasksUpdateCredPasswords     = "/api/v1.0/Tasks.UpdateCredPasswords"
	W2MethodTasksCancelUpdateCredPwds    = "/api/v1.0/Tasks.CancelUpdateCredPasswords"
)

// Native KSC error module/code constants observed on W2 Tasks methods.
const (
	W2ErrModuleKLTSK         = "KLTSK"
	W2ErrCodeGroupTaskAbsent = 3702
)

// Task statistics and attribute keys observed live on KSC Linux 17.0.0.3992 or
// documented in the KSC 17 Open API reference.
const (
	W2AttrTaskUniqueID       = "TASK_UNIQUE_ID"
	W2AttrTaskName           = "TASK_NAME"
	W2AttrTaskDisplayName    = "DisplayName"
	W2AttrTaskCreationDate   = "PRTS_TASK_CREATION_DATE"
	W2AttrTaskProductName    = "TASKID_PRODUCT_NAME"
	W2AttrTaskVersion        = "TASKID_VERSION"
	W2AttrTaskComponentName  = "TASKID_COMPONENT_NAME"
	W2AttrTaskInstanceID     = "TASKID_INSTANCE_ID"
	W2AttrTaskEventType      = "EVENT_TYPE"
	W2AttrTaskCompletedPct   = "GNRL_COMPLETED_PERCENT"
	W2AttrTaskNeedRebootCnt  = "KLTSK_NEED_RBT_CNT"
	W2AttrTaskVirtualProg    = "KLTSK_VIRT_PRGS"
	W2AttrTaskErrReasonsCnt  = "KLTSK_ERR_REASONS_CNT"
	W2AttrTaskStatuses       = "statuses"
	W2AttrCredTaskResults    = "PRTS_TASK_RESULTS"
	W2AttrCredTaskAction     = "PRTS_TASK_ACTION"
	W2AttrCredTaskResult     = "PRTS_TASK_RESULT"
	W2AttrCredTaskGroupName  = "PRTS_TASK_GROUPNAME"
	W2AttrCredTaskVServer    = "PRTS_TASK_VSERVERNAME"
	W2AttrTaskImportGroupID  = "PRTS_TASK_GROUPID"
	W2AttrTaskImportHostList = "HostList"
	W2AttrTaskImportQueryID  = ".HstQueryId"
)

// w2TaskMethodPolicies returns the complete transport allowlist definitions
// for all 45 W2 Tasks methods, ready for registerMethodPolicies() in registry.go.
func w2TaskMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// GroupTaskControlApi (7).
		W2MethodGroupTaskResetClusterIterator: {replayUnsafe: true},
		W2MethodGroupTaskRequestStatistics:    {replayUnsafe: true, ackOnly: true},
		W2MethodGroupTaskGetByRevision:        {},
		W2MethodGroupTaskRestoreFromRevision:  {replayUnsafe: true, ackOnly: true},
		W2MethodGroupTaskExport:               {},
		W2MethodGroupTaskImport:               {replayUnsafe: true, rawDecode: true},
		W2MethodGroupTaskCommitImport:         {replayUnsafe: true},

		// HostTasks (8).
		W2MethodHostTasksResetIterator: {replayUnsafe: true, ackOnly: true},
		W2MethodHostTasksGetNext:       {replayUnsafe: true, rawDecode: true, allowNull: true},
		W2MethodHostTasksGetData:       {},
		W2MethodHostTasksAdd:           {replayUnsafe: true},
		W2MethodHostTasksUpdate:        {replayUnsafe: true, ackOnly: true},
		W2MethodHostTasksDelete:        {replayUnsafe: true, ackOnly: true},
		W2MethodHostTasksSetStartEvent: {replayUnsafe: true, ackOnly: true},
		W2MethodHostTasksGetStartEvent: {},

		// Tasks (30).
		W2MethodTasksGet:                     {},
		W2MethodTasksRun:                     {replayUnsafe: true, ackOnly: true},
		W2MethodTasksSuspend:                 {replayUnsafe: true, ackOnly: true},
		W2MethodTasksResume:                  {replayUnsafe: true, ackOnly: true},
		W2MethodTasksCancel:                  {replayUnsafe: true, ackOnly: true},
		W2MethodTasksGetStatistics:           {},
		W2MethodTasksGetStatistics2:          {},
		W2MethodTasksGetHistory:              {replayUnsafe: true, rawDecode: true},
		W2MethodTasksDelete:                  {replayUnsafe: true, ackOnly: true},
		W2MethodTasksGetData:                 {},
		W2MethodTasksAdd:                     {replayUnsafe: true},
		W2MethodTasksUpdate:                  {replayUnsafe: true, ackOnly: true},
		W2MethodTasksAddHost:                 {replayUnsafe: true, ackOnly: true},
		W2MethodTasksProtectPassword:         {replayUnsafe: true},
		W2MethodTasksSetStartEvent:           {replayUnsafe: true, ackOnly: true},
		W2MethodTasksGetStartEvent:           {},
		W2MethodTasksResetHostStatusIterator: {replayUnsafe: true, rawDecode: true},
		W2MethodTasksGetNextHostStatus:       {replayUnsafe: true, rawDecode: true},
		W2MethodTasksResetHostStatusIterEx:   {replayUnsafe: true, rawDecode: true},
		W2MethodTasksGetHostStatusCount:      {},
		W2MethodTasksGetHostStatusRange:      {rawDecode: true, allowNull: true},
		W2MethodTasksReleaseHostStatusIter:   {replayUnsafe: true, ackOnly: true},
		W2MethodTasksGetAllOfHost:            {},
		W2MethodTasksGetGroup:                {},
		W2MethodTasksResolveID:               {},
		W2MethodTasksResetIterator:           {replayUnsafe: true, rawDecode: true},
		W2MethodTasksGetNext:                 {replayUnsafe: true, rawDecode: true, allowNull: true},
		W2MethodTasksReleaseIterator:         {replayUnsafe: true, ackOnly: true},
		W2MethodTasksUpdateCredPasswords:     {replayUnsafe: true},
		W2MethodTasksCancelUpdateCredPwds:    {replayUnsafe: true, ackOnly: true},
	}
}

// IsW2TaskNotFound reports whether err represents a missing task or group task
// (KLSTD 1186 or KLTSK 3702).
func IsW2TaskNotFound(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	return (te.PxgError.Module == "KLSTD" && te.PxgError.Code == 1186) ||
		(te.PxgError.Module == W2ErrModuleKLTSK && te.PxgError.Code == W2ErrCodeGroupTaskAbsent)
}

// IsW2HostAccessDenied reports whether err is KLSTD 1184 (returned by
// Tasks.GetAllTasksOfHost for unknown or unauthorized hosts).
func IsW2HostAccessDenied(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	return te.PxgError.Module == "KLSTD" && te.PxgError.Code == 1184
}

// W2TaskSummary holds attributes returned by Tasks.GetTask.
type W2TaskSummary struct {
	ID           string
	Name         string
	DisplayName  string
	ProductName  string
	Version      string
	CreationDate *time.Time
	Raw          map[string]jsontext.Value
}

// W2TaskStatistics holds decoded counters from Tasks.GetTaskStatistics / GetTaskStatistics2.
type W2TaskStatistics struct {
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

// W2TaskStartEvent holds attributes returned by Tasks.GetTaskStartEvent or HostTasks.GetTaskStartEvent.
type W2TaskStartEvent struct {
	EventType           string
	FilterProductName   string
	FilterVersion       string
	FilterComponentName string
	FilterInstanceID    string
	Raw                 map[string]jsontext.Value
}

// W2TaskHistorySort orders results from Tasks.GetTaskHistory.
type W2TaskHistorySort struct {
	Name string
	Asc  bool
}

// W2TaskHistoryRequest configures Tasks.GetTaskHistory.
type W2TaskHistoryRequest struct {
	TaskID         string
	FieldsToReturn []string
	SortFields     []W2TaskHistorySort
	HostName       string
	Filter         map[string]any
}

// W2TasksIteratorFilter configures Tasks.ResetTasksIterator.
type W2TasksIteratorFilter struct {
	GroupID            int
	GroupIDSignificant bool
	ProductName        string
	Version            string
	ComponentName      string
	InstanceID         string
	TaskName           string
	IncludeSupergroups bool
}

// W2ClusterTasksIteratorFilter configures GroupTaskControlApi.ResetTasksIteratorForCluster.
type W2ClusterTasksIteratorFilter struct {
	ClusterID     string
	ProductName   string
	Version       string
	ComponentName string
	InstanceID    string
	TaskName      string
}

// W2HostTasksIteratorFilter configures HostTasks.ResetTasksIterator.
type W2HostTasksIteratorFilter struct {
	ServerObjID   string
	ProductName   string
	Version       string
	ComponentName string
	InstanceID    string
	TaskName      string
}

// W2HostStatusIteratorRequest configures Tasks.ResetHostIteratorForTaskStatus
// and Tasks.ResetHostIteratorForTaskStatusEx.
type W2HostStatusIteratorRequest struct {
	TaskID         string
	FieldsToReturn []string
	FieldsToOrder  []string
	HostStateMask  int
	Lifetime       int
}

// W2HostStatusBatch holds output from Tasks.GetNextHostStatus.
type W2HostStatusBatch struct {
	HasMore  bool
	Actual   int64
	Statuses []map[string]jsontext.Value
}

// W2HostStatusRange holds output from Tasks.GetHostStatusRecordRange.
type W2HostStatusRange struct {
	Total    int64
	Statuses []map[string]jsontext.Value
}

// W2TaskImportResult holds output from GroupTaskControlApi.ImportTask.
type W2TaskImportResult struct {
	ImportID   string
	CommitInfo map[string]jsontext.Value
}

// W2ProtectPasswordRequest wraps a plaintext password for Tasks.ProtectPassword.
// Fields are excluded from JSON marshaling and redacted on formatting.
type W2ProtectPasswordRequest struct {
	Password string `json:"-"`
}

func (W2ProtectPasswordRequest) String() string     { return "kscapi.W2ProtectPasswordRequest{[REDACTED]}" }
func (r W2ProtectPasswordRequest) GoString() string { return r.String() }

// W2ProtectedPassword wraps an encrypted password returned by Tasks.ProtectPassword.
type W2ProtectedPassword struct {
	Blob []byte `json:"-"`
}

func (W2ProtectedPassword) String() string     { return "kscapi.W2ProtectedPassword{[REDACTED]}" }
func (p W2ProtectedPassword) GoString() string { return p.String() }

// W2CredUpdateAction specifies one per-task credential update action.
type W2CredUpdateAction struct {
	TaskID string
	Action int // 0: delete credentials, 1: forced password change
}

// W2UpdateCredPasswordsRequest configures Tasks.UpdateCredPasswords.
// Password fields are excluded from JSON marshaling and redacted on formatting.
type W2UpdateCredPasswordsRequest struct {
	User        string               `json:"-"`
	NewPassword string               `json:"-"`
	OldPassword string               `json:"-"`
	Actions     []W2CredUpdateAction `json:"-"`
}

func (W2UpdateCredPasswordsRequest) String() string {
	return "kscapi.W2UpdateCredPasswordsRequest{[REDACTED]}"
}
func (r W2UpdateCredPasswordsRequest) GoString() string { return r.String() }

// W2CredUpdateTaskResult represents one entry in CheckActionState pStateData.PRTS_TASK_RESULTS
// for Tasks.UpdateCredPasswords.
type W2CredUpdateTaskResult struct {
	TaskID      string
	DisplayName string
	GroupName   string
	VServerName string
	Result      int64 // -1: error, 0: unchanged, 1: changed, 2: needs approval
}

// --- GroupTaskControlApi request builders ---

func BuildW2GroupTaskResetClusterIteratorRequest(f W2ClusterTasksIteratorFilter) (map[string]any, error) {
	if strings.TrimSpace(f.ClusterID) == "" {
		return nil, fmt.Errorf("kscapi: szwClusterId is required")
	}
	return map[string]any{
		"szwClusterId":     f.ClusterID,
		"szwProductName":   f.ProductName,
		"szwVersion":       f.Version,
		"szwComponentName": f.ComponentName,
		"szwInstanceId":    f.InstanceID,
		"szwTaskName":      f.TaskName,
	}, nil
}

func BuildW2GroupTaskRequestStatisticsRequest(taskIDs []string) (map[string]any, error) {
	if taskIDs == nil {
		return nil, fmt.Errorf("kscapi: pTasksIds must not be nil")
	}
	out := make([]string, len(taskIDs))
	for i, id := range taskIDs {
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("kscapi: pTasksIds[%d] must not be empty", i)
		}
		out[i] = id
	}
	return map[string]any{"pTasksIds": out}, nil
}

func BuildW2GroupTaskGetByRevisionRequest(objID int64, revision int) (map[string]any, error) {
	if objID < 0 {
		return nil, fmt.Errorf("kscapi: nObjId must be >= 0")
	}
	if revision < 0 {
		return nil, fmt.Errorf("kscapi: nRevision must be >= 0")
	}
	return map[string]any{
		"nObjId":    objID,
		"nRevision": revision,
	}, nil
}

func BuildW2GroupTaskRestoreFromRevisionRequest(objID int64, revision int) (map[string]any, error) {
	if objID <= 0 {
		return nil, fmt.Errorf("kscapi: nObjId must be > 0")
	}
	if revision == 0 || revision < 0 {
		return nil, fmt.Errorf("kscapi: nRevision must be > 0")
	}
	return map[string]any{
		"nObjId":    objID,
		"nRevision": revision,
	}, nil
}

func BuildW2GroupTaskExportRequest(taskID string) (map[string]any, error) {
	if strings.TrimSpace(taskID) == "" {
		return nil, fmt.Errorf("kscapi: wstrTaskId is required")
	}
	return map[string]any{"wstrTaskId": taskID}, nil
}

func BuildW2GroupTaskImportRequest(blob []byte, extraData map[string]any) (map[string]any, error) {
	if len(blob) == 0 {
		return nil, fmt.Errorf("kscapi: pBlob is required")
	}
	if extraData == nil {
		extraData = map[string]any{}
	}
	return map[string]any{
		"pBlob":      base64.StdEncoding.EncodeToString(blob),
		"pExtraData": extraData,
	}, nil
}

func BuildW2GroupTaskCommitImportRequest(importID string, commit bool) (map[string]any, error) {
	if strings.TrimSpace(importID) == "" {
		return nil, fmt.Errorf("kscapi: wstrId is required")
	}
	return map[string]any{
		"wstrId":  importID,
		"bCommit": commit,
	}, nil
}

// --- HostTasks request builders ---

func BuildW2HostTasksResetIteratorRequest(f W2HostTasksIteratorFilter) (map[string]any, error) {
	if strings.TrimSpace(f.ServerObjID) == "" {
		return nil, fmt.Errorf("kscapi: strSrvObjId is required")
	}
	return map[string]any{
		"strSrvObjId":      f.ServerObjID,
		"strProductName":   f.ProductName,
		"strVersion":       f.Version,
		"strComponentName": f.ComponentName,
		"strInstanceId":    f.InstanceID,
		"strTaskName":      f.TaskName,
	}, nil
}

func BuildW2HostTasksGetNextRequest(serverObjID string) (map[string]any, error) {
	return w2SrvObjIDPayload(serverObjID)
}

func BuildW2HostTasksGetDataRequest(serverObjID, taskID string) (map[string]any, error) {
	return w2SrvObjAndTaskPayload(serverObjID, taskID)
}

func BuildW2HostTasksAddRequest(serverObjID string, data map[string]any) (map[string]any, error) {
	if strings.TrimSpace(serverObjID) == "" {
		return nil, fmt.Errorf("kscapi: strSrvObjId is required")
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	return map[string]any{
		"strSrvObjId": serverObjID,
		"pData":       data,
	}, nil
}

func BuildW2HostTasksUpdateRequest(serverObjID, taskID string, data map[string]any) (map[string]any, error) {
	payload, err := w2SrvObjAndTaskPayload(serverObjID, taskID)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	payload["pData"] = data
	return payload, nil
}

func BuildW2HostTasksDeleteRequest(serverObjID, taskID string) (map[string]any, error) {
	return w2SrvObjAndTaskPayload(serverObjID, taskID)
}

func BuildW2HostTasksSetStartEventRequest(serverObjID, taskID string, data map[string]any) (map[string]any, error) {
	payload, err := w2SrvObjAndTaskPayload(serverObjID, taskID)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	payload["pData"] = data
	return payload, nil
}

func BuildW2HostTasksGetStartEventRequest(serverObjID, taskID string) (map[string]any, error) {
	return w2SrvObjAndTaskPayload(serverObjID, taskID)
}

// --- Tasks request builders ---

func BuildW2TasksGetRequest(taskID string) (map[string]any, error) {
	return w2StrTaskPayload(taskID)
}

func BuildW2TasksRunRequest(taskID string) (map[string]any, error) {
	return w2StrTaskPayload(taskID)
}

func BuildW2TasksSuspendRequest(taskID string) (map[string]any, error) {
	return w2StrTaskPayload(taskID)
}

func BuildW2TasksResumeRequest(taskID string) (map[string]any, error) {
	return w2StrTaskPayload(taskID)
}

func BuildW2TasksCancelRequest(taskID string) (map[string]any, error) {
	return w2StrTaskPayload(taskID)
}

func BuildW2TasksGetStatisticsRequest(taskID string) (map[string]any, error) {
	return w2StrTaskPayload(taskID)
}

func BuildW2TasksGetStatistics2Request(taskID string) (map[string]any, error) {
	return w2StrTaskPayload(taskID)
}

func BuildW2TasksGetHistoryRequest(req W2TaskHistoryRequest) (map[string]any, error) {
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

func BuildW2TasksDeleteRequest(taskID string) (map[string]any, error) {
	return w2StrTaskPayload(taskID)
}

func BuildW2TasksGetDataRequest(taskID string) (map[string]any, error) {
	return w2StrTaskPayload(taskID)
}

func BuildW2TasksAddRequest(data map[string]any) (map[string]any, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	return map[string]any{"pData": data}, nil
}

func BuildW2TasksUpdateRequest(taskID string, data map[string]any) (map[string]any, error) {
	payload, err := w2StrTaskPayload(taskID)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	payload["pData"] = data
	return payload, nil
}

func BuildW2TasksAddHostRequest(taskID, hostName string) (map[string]any, error) {
	payload, err := w2StrTaskPayload(taskID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(hostName) == "" {
		return nil, fmt.Errorf("kscapi: strHostName is required")
	}
	payload["strHostName"] = hostName
	return payload, nil
}

func BuildW2TasksProtectPasswordRequest(req W2ProtectPasswordRequest) (map[string]any, error) {
	if req.Password == "" {
		return nil, fmt.Errorf("kscapi: strPassword is required")
	}
	return map[string]any{"strPassword": req.Password}, nil
}

func BuildW2TasksSetStartEventRequest(taskID string, data map[string]any) (map[string]any, error) {
	payload, err := w2StrTaskPayload(taskID)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	payload["pData"] = data
	return payload, nil
}

func BuildW2TasksGetStartEventRequest(taskID string) (map[string]any, error) {
	return w2StrTaskPayload(taskID)
}

func BuildW2TasksResetHostStatusIteratorRequest(req W2HostStatusIteratorRequest) (map[string]any, error) {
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

func BuildW2TasksResetHostStatusIteratorExRequest(req W2HostStatusIteratorRequest) (map[string]any, error) {
	payload, err := BuildW2TasksResetHostStatusIteratorRequest(req)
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

func BuildW2TasksGetNextHostStatusRequest(hostIteratorID string, count int) (map[string]any, error) {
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

func BuildW2TasksGetHostStatusRecordsCountRequest(hostIteratorID string) (map[string]any, error) {
	return w2HostIterPayload(hostIteratorID)
}

func BuildW2TasksGetHostStatusRecordRangeRequest(hostIteratorID string, start, end int) (map[string]any, error) {
	payload, err := w2HostIterPayload(hostIteratorID)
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

func BuildW2TasksReleaseHostStatusIteratorRequest(hostIteratorID string) (map[string]any, error) {
	return w2HostIterPayload(hostIteratorID)
}

func BuildW2TasksGetAllOfHostRequest(domainName, hostName string) (map[string]any, error) {
	if strings.TrimSpace(hostName) == "" {
		return nil, fmt.Errorf("kscapi: strHostName is required")
	}
	return map[string]any{
		"strDomainName": domainName,
		"strHostName":   hostName,
	}, nil
}

// BuildW2TasksGetGroupRequest uses "strTaskId" (verified live: "strTask" returns KLSTD 1187).
func BuildW2TasksGetGroupRequest(taskID string) (map[string]any, error) {
	if strings.TrimSpace(taskID) == "" {
		return nil, fmt.Errorf("kscapi: strTaskId is required")
	}
	return map[string]any{"strTaskId": taskID}, nil
}

func BuildW2TasksResolveIDRequest(prtsTaskID string) (map[string]any, error) {
	if strings.TrimSpace(prtsTaskID) == "" {
		return nil, fmt.Errorf("kscapi: strPrtsTaskId is required")
	}
	return map[string]any{"strPrtsTaskId": prtsTaskID}, nil
}

func BuildW2TasksResetIteratorRequest(f W2TasksIteratorFilter) map[string]any {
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

func BuildW2TasksGetNextRequest(taskIteratorID string) (map[string]any, error) {
	return w2TaskIterPayload(taskIteratorID)
}

func BuildW2TasksReleaseIteratorRequest(taskIteratorID string) (map[string]any, error) {
	return w2TaskIterPayload(taskIteratorID)
}

func BuildW2TasksUpdateCredPasswordsRequest(req W2UpdateCredPasswordsRequest) (map[string]any, error) {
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
				W2AttrTaskUniqueID:   a.TaskID,
				W2AttrCredTaskAction: a.Action,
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

func BuildW2TasksCancelUpdateCredPasswordsRequest(requestID string) (map[string]any, error) {
	if strings.TrimSpace(requestID) == "" {
		return nil, fmt.Errorf("kscapi: wstrRequestId is required")
	}
	return map[string]any{"wstrRequestId": requestID}, nil
}

// --- Response decoders ---

// DecodeW2StringRetValEnvelope decodes any PxgRetVal string response
// (ResetTasksIteratorForCluster, CommitImportedTask, AddTask, ResolveTaskId, UpdateCredPasswords).
func DecodeW2StringRetValEnvelope(env Envelope) (string, error) {
	val, ok, _, err := decodeAttribute[string](env.PxgRetVal)
	if err != nil || !ok {
		return "", ErrMalformedResponse
	}
	return val, nil
}

// DecodeW2NonEmptyStringRetValEnvelope decodes a required non-empty PxgRetVal string.
func DecodeW2NonEmptyStringRetValEnvelope(env Envelope) (string, error) {
	val, err := DecodeW2StringRetValEnvelope(env)
	if err != nil || val == "" {
		return "", ErrMalformedResponse
	}
	return val, nil
}

// DecodeW2Int64RetValEnvelope decodes a PxgRetVal integer response
// (Tasks.GetTaskGroup, Tasks.GetHostStatusRecordsCount).
func DecodeW2Int64RetValEnvelope(env Envelope) (int64, error) {
	val, ok, _, err := DecodePxgInt64(env.PxgRetVal)
	if err != nil || !ok {
		return 0, ErrMalformedResponse
	}
	return val, nil
}

// DecodeW2StringSliceRetValEnvelope decodes Tasks.GetAllTasksOfHost PxgRetVal array.
func DecodeW2StringSliceRetValEnvelope(env Envelope) ([]string, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var out []string
	if err := json.Unmarshal(env.PxgRetVal, &out); err != nil {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

// DecodeW2ParamsRetValEnvelope decodes generic task params objects
// (GetTaskData, GetTaskByRevision, HostTasks.GetTaskData).
func DecodeW2ParamsRetValEnvelope(env Envelope) (map[string]jsontext.Value, error) {
	return w2DecodeObject(env.PxgRetVal)
}

// DecodeW2ExportTaskEnvelope decodes base64 task bytes from GroupTaskControlApi.ExportTask.
func DecodeW2ExportTaskEnvelope(env Envelope) ([]byte, error) {
	return w2DecodeBase64String(env.PxgRetVal)
}

// DecodeW2ProtectedPasswordEnvelope decodes base64 encrypted password bytes from Tasks.ProtectPassword.
func DecodeW2ProtectedPasswordEnvelope(env Envelope) (W2ProtectedPassword, error) {
	b, err := w2DecodeBase64String(env.PxgRetVal)
	if err != nil {
		return W2ProtectedPassword{}, err
	}
	return W2ProtectedPassword{Blob: b}, nil
}

// DecodeW2ImportTaskRaw decodes GroupTaskControlApi.ImportTask raw envelope
// containing PxgRetVal (import ID) and pCommitInfo (params object).
func DecodeW2ImportTaskRaw(body []byte) (W2TaskImportResult, error) {
	var raw struct {
		RetVal     jsontext.Value `json:"PxgRetVal"`
		CommitInfo jsontext.Value `json:"pCommitInfo"`
	}
	if err := json.Unmarshal(body, &raw, json.RejectUnknownMembers(true)); err != nil {
		return W2TaskImportResult{}, ErrMalformedResponse
	}
	id, ok, _, err := decodeAttribute[string](raw.RetVal)
	if err != nil || !ok || id == "" {
		return W2TaskImportResult{}, ErrMalformedResponse
	}
	info, err := w2DecodeObject(raw.CommitInfo)
	if err != nil {
		return W2TaskImportResult{}, ErrMalformedResponse
	}
	return W2TaskImportResult{ImportID: id, CommitInfo: info}, nil
}

// DecodeW2TaskSummaryEnvelope decodes Tasks.GetTask.
func DecodeW2TaskSummaryEnvelope(env Envelope) (W2TaskSummary, error) {
	m, err := w2DecodeObject(env.PxgRetVal)
	if err != nil {
		return W2TaskSummary{}, err
	}
	out := W2TaskSummary{Raw: m}
	if v, ok, err := w2OptString(m, W2AttrTaskUniqueID); err != nil {
		return W2TaskSummary{}, err
	} else if ok {
		out.ID = v
	}
	if v, ok, err := w2OptString(m, W2AttrTaskName); err != nil {
		return W2TaskSummary{}, err
	} else if ok {
		out.Name = v
	}
	if v, ok, err := w2OptString(m, W2AttrTaskDisplayName); err != nil {
		return W2TaskSummary{}, err
	} else if ok {
		out.DisplayName = v
	}
	if v, ok, err := w2OptString(m, W2AttrTaskProductName); err != nil {
		return W2TaskSummary{}, err
	} else if ok {
		out.ProductName = v
	}
	if v, ok, err := w2OptString(m, W2AttrTaskVersion); err != nil {
		return W2TaskSummary{}, err
	} else if ok {
		out.Version = v
	}
	if rawDate, exists := m[W2AttrTaskCreationDate]; exists {
		ts, _, err := optionalDateTime(rawDate)
		if err != nil {
			return W2TaskSummary{}, ErrMalformedResponse
		}
		out.CreationDate = ts
	}
	return out, nil
}

// DecodeW2TaskStatisticsEnvelope decodes Tasks.GetTaskStatistics and Tasks.GetTaskStatistics2.
func DecodeW2TaskStatisticsEnvelope(env Envelope) (W2TaskStatistics, error) {
	m, err := w2DecodeObject(env.PxgRetVal)
	if err != nil {
		return W2TaskStatistics{}, err
	}
	var out W2TaskStatistics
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
		{W2AttrTaskNeedRebootCnt, &out.NeedReboot},
		{W2AttrTaskCompletedPct, &out.CompletedPercent},
	}
	for _, f := range intFields {
		if raw, ok := m[f.key]; ok {
			v, present, isNull, err := DecodePxgInt64(raw)
			if err != nil || (!present && !isNull) {
				return W2TaskStatistics{}, ErrMalformedResponse
			}
			*f.dst = v
		}
	}
	if raw, ok := m[W2AttrTaskVirtualProg]; ok && raw.Kind() != 'n' {
		var b bool
		if err := json.Unmarshal(raw, &b); err != nil {
			return W2TaskStatistics{}, ErrMalformedResponse
		}
		out.VirtualProgress = &b
	}
	if raw, ok := m[W2AttrTaskErrReasonsCnt]; ok && raw.Kind() != 'n' {
		em, err := w2DecodeObject(raw)
		if err != nil {
			return W2TaskStatistics{}, ErrMalformedResponse
		}
		out.ErrorReasons = make(map[string]int64, len(em))
		for k, v := range em {
			n, present, _, err := DecodePxgInt64(v)
			if err != nil || !present {
				return W2TaskStatistics{}, ErrMalformedResponse
			}
			out.ErrorReasons[k] = n
		}
	}
	return out, nil
}

// DecodeW2TaskStartEventEnvelope decodes Tasks.GetTaskStartEvent and HostTasks.GetTaskStartEvent.
func DecodeW2TaskStartEventEnvelope(env Envelope) (W2TaskStartEvent, error) {
	m, err := w2DecodeObject(env.PxgRetVal)
	if err != nil {
		return W2TaskStartEvent{}, err
	}
	out := W2TaskStartEvent{Raw: m}
	for _, f := range []struct {
		key string
		dst *string
	}{
		{W2AttrTaskEventType, &out.EventType},
		{"FILTER_EVENTS_PRODUCT_NAME", &out.FilterProductName},
		{"FILTER_EVENTS_VERSION", &out.FilterVersion},
		{"FILTER_EVENTS_COMPONENT_NAME", &out.FilterComponentName},
		{"FILTER_EVENTS_INSTANCE_ID", &out.FilterInstanceID},
	} {
		if v, ok, err := w2OptString(m, f.key); err != nil {
			return W2TaskStartEvent{}, err
		} else if ok {
			*f.dst = v
		}
	}
	return out, nil
}

// DecodeW2TaskHistoryIteratorRaw decodes {"strIteratorId": "..."} from Tasks.GetTaskHistory.
func DecodeW2TaskHistoryIteratorRaw(body []byte) (string, error) {
	return w2DecodeTopLevelString(body, "strIteratorId")
}

// DecodeW2TasksIteratorRaw decodes {"strTaskIteratorId": "..."} from Tasks.ResetTasksIterator.
func DecodeW2TasksIteratorRaw(body []byte) (string, error) {
	return w2DecodeTopLevelString(body, "strTaskIteratorId")
}

// DecodeW2HostStatusIteratorRaw decodes {"strHostIteratorId": "..."} from
// Tasks.ResetHostIteratorForTaskStatus and Tasks.ResetHostIteratorForTaskStatusEx.
func DecodeW2HostStatusIteratorRaw(body []byte) (string, error) {
	return w2DecodeTopLevelString(body, "strHostIteratorId")
}

// DecodeW2NextTaskRaw decodes {"pTaskData": {...}} or {"pTaskData": null} from
// Tasks.GetNextTask and HostTasks.GetNextTask. Returns (nil, false, nil) at end of iteration.
func DecodeW2NextTaskRaw(body []byte) (map[string]jsontext.Value, bool, error) {
	var raw struct {
		TaskData jsontext.Value `json:"pTaskData"`
	}
	if err := json.Unmarshal(body, &raw, json.RejectUnknownMembers(true)); err != nil {
		return nil, false, ErrMalformedResponse
	}
	if len(raw.TaskData) == 0 || raw.TaskData.Kind() == 'n' {
		return nil, false, nil
	}
	m, err := w2DecodeObject(raw.TaskData)
	if err != nil {
		return nil, false, err
	}
	return m, true, nil
}

// DecodeW2NextHostStatusRaw decodes Tasks.GetNextHostStatus raw envelope:
// {"nActual": 0, "pHostStatus": {"statuses": []}, "PxgRetVal": false}.
func DecodeW2NextHostStatusRaw(body []byte) (W2HostStatusBatch, error) {
	var raw struct {
		HasMore    jsontext.Value `json:"PxgRetVal"`
		Actual     jsontext.Value `json:"nActual"`
		HostStatus jsontext.Value `json:"pHostStatus"`
	}
	if err := json.Unmarshal(body, &raw, json.RejectUnknownMembers(true)); err != nil {
		return W2HostStatusBatch{}, ErrMalformedResponse
	}
	if len(raw.HasMore) == 0 || raw.HasMore.Kind() != 't' && raw.HasMore.Kind() != 'f' {
		return W2HostStatusBatch{}, ErrMalformedResponse
	}
	var hasMore bool
	if err := json.Unmarshal(raw.HasMore, &hasMore); err != nil {
		return W2HostStatusBatch{}, ErrMalformedResponse
	}
	actual, ok, _, err := DecodePxgInt64(raw.Actual)
	if err != nil || !ok || actual < 0 {
		return W2HostStatusBatch{}, ErrMalformedResponse
	}
	statuses, err := w2DecodeStatusesContainer(raw.HostStatus)
	if err != nil {
		return W2HostStatusBatch{}, err
	}
	return W2HostStatusBatch{
		HasMore:  hasMore,
		Actual:   actual,
		Statuses: statuses,
	}, nil
}

// DecodeW2HostStatusRecordRangeRaw decodes Tasks.GetHostStatusRecordRange raw envelope:
// {"pParHostStatus": null | {"statuses": [...]}, "PxgRetVal": 0}.
func DecodeW2HostStatusRecordRangeRaw(body []byte) (W2HostStatusRange, error) {
	var raw struct {
		Total      jsontext.Value `json:"PxgRetVal"`
		HostStatus jsontext.Value `json:"pParHostStatus"`
	}
	if err := json.Unmarshal(body, &raw, json.RejectUnknownMembers(true)); err != nil {
		return W2HostStatusRange{}, ErrMalformedResponse
	}
	total, ok, _, err := DecodePxgInt64(raw.Total)
	if err != nil || !ok || total < 0 {
		return W2HostStatusRange{}, ErrMalformedResponse
	}
	statuses, err := w2DecodeStatusesContainer(raw.HostStatus)
	if err != nil {
		return W2HostStatusRange{}, err
	}
	return W2HostStatusRange{
		Total:    total,
		Statuses: statuses,
	}, nil
}

// DecodeW2CredUpdateStateData decodes PRTS_TASK_RESULTS from CheckActionState
// pStateData after Tasks.UpdateCredPasswords finalizes.
func DecodeW2CredUpdateStateData(raw jsontext.Value) ([]W2CredUpdateTaskResult, error) {
	m, err := w2DecodeObject(raw)
	if err != nil {
		return nil, err
	}
	arrRaw, ok := m[W2AttrCredTaskResults]
	if !ok || arrRaw.Kind() == 'n' {
		return []W2CredUpdateTaskResult{}, nil
	}
	if arrRaw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var items []jsontext.Value
	if err := json.Unmarshal(arrRaw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]W2CredUpdateTaskResult, 0, len(items))
	for _, it := range items {
		im, err := w2UnwrapParamsOrObject(it)
		if err != nil {
			return nil, err
		}
		var r W2CredUpdateTaskResult
		if v, ok, err := w2OptString(im, W2AttrTaskUniqueID); err != nil {
			return nil, err
		} else if ok {
			r.TaskID = v
		}
		if v, ok, err := w2OptString(im, W2AttrTaskDisplayName); err != nil {
			return nil, err
		} else if ok {
			r.DisplayName = v
		}
		if v, ok, err := w2OptString(im, W2AttrCredTaskGroupName); err != nil {
			return nil, err
		} else if ok {
			r.GroupName = v
		}
		if v, ok, err := w2OptString(im, W2AttrCredTaskVServer); err != nil {
			return nil, err
		} else if ok {
			r.VServerName = v
		}
		if rv, exists := im[W2AttrCredTaskResult]; exists {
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

// --- Private w2-prefixed helpers ---

func w2StrTaskPayload(taskID string) (map[string]any, error) {
	if strings.TrimSpace(taskID) == "" {
		return nil, fmt.Errorf("kscapi: strTask is required")
	}
	return map[string]any{"strTask": taskID}, nil
}

func w2SrvObjIDPayload(serverObjID string) (map[string]any, error) {
	if strings.TrimSpace(serverObjID) == "" {
		return nil, fmt.Errorf("kscapi: strSrvObjId is required")
	}
	return map[string]any{"strSrvObjId": serverObjID}, nil
}

func w2SrvObjAndTaskPayload(serverObjID, taskID string) (map[string]any, error) {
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

func w2HostIterPayload(hostIteratorID string) (map[string]any, error) {
	if strings.TrimSpace(hostIteratorID) == "" {
		return nil, fmt.Errorf("kscapi: strHostIteratorId is required")
	}
	return map[string]any{"strHostIteratorId": hostIteratorID}, nil
}

func w2TaskIterPayload(taskIteratorID string) (map[string]any, error) {
	if strings.TrimSpace(taskIteratorID) == "" {
		return nil, fmt.Errorf("kscapi: strTaskIteratorId is required")
	}
	return map[string]any{"strTaskIteratorId": taskIteratorID}, nil
}

func w2DecodeObject(raw jsontext.Value) (map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, ErrMalformedResponse
	}
	return m, nil
}

func w2UnwrapParamsOrObject(raw jsontext.Value) (map[string]jsontext.Value, error) {
	m, err := w2DecodeObject(raw)
	if err != nil {
		return nil, err
	}
	if tRaw, ok := m["type"]; ok && len(m) == 2 {
		if vRaw, hasVal := m["value"]; hasVal {
			var typ string
			if json.Unmarshal(tRaw, &typ) == nil && typ == "params" {
				return w2DecodeObject(vRaw)
			}
		}
	}
	return m, nil
}

func w2DecodeTopLevelString(body []byte, key string) (string, error) {
	m, err := w2DecodeObject(body)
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

func w2DecodeBase64String(raw jsontext.Value) ([]byte, error) {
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

func w2DecodeStatusesContainer(raw jsontext.Value) ([]map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return []map[string]jsontext.Value{}, nil
	}
	m, err := w2DecodeObject(raw)
	if err != nil {
		return nil, err
	}
	arrRaw, ok := m[W2AttrTaskStatuses]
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
		row, err := w2UnwrapParamsOrObject(it)
		if err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, nil
}

func w2OptString(m map[string]jsontext.Value, key string) (string, bool, error) {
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
