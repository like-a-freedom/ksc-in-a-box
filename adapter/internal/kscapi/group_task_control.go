package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"strings"
)

const (
	MethodGroupTaskResetClusterIterator = "/api/v1.0/GroupTaskControlApi.ResetTasksIteratorForCluster"
	MethodGroupTaskRequestStatistics    = "/api/v1.0/GroupTaskControlApi.RequestStatistics"
	MethodGroupTaskGetByRevision        = "/api/v1.0/GroupTaskControlApi.GetTaskByRevision"
	MethodGroupTaskRestoreFromRevision  = "/api/v1.0/GroupTaskControlApi.RestoreTaskFromRevision"
	MethodGroupTaskExport               = "/api/v1.0/GroupTaskControlApi.ExportTask"
	MethodGroupTaskImport               = "/api/v1.0/GroupTaskControlApi.ImportTask"
	MethodGroupTaskCommitImport         = "/api/v1.0/GroupTaskControlApi.CommitImportedTask"
)

// ClusterTasksIteratorFilter configures GroupTaskControlApi.ResetTasksIteratorForCluster.
type ClusterTasksIteratorFilter struct {
	ClusterID     string
	ProductName   string
	Version       string
	ComponentName string
	InstanceID    string
	TaskName      string
}

// TaskImportResult holds output from GroupTaskControlApi.ImportTask.
type TaskImportResult struct {
	ImportID   string
	CommitInfo map[string]jsontext.Value
}

// --- GroupTaskControlApi request builders ---

func BuildGroupTaskResetClusterIteratorRequest(f ClusterTasksIteratorFilter) (map[string]any, error) {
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

func BuildGroupTaskRequestStatisticsRequest(taskIDs []string) (map[string]any, error) {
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

func BuildGroupTaskGetByRevisionRequest(objID int64, revision int) (map[string]any, error) {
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

func BuildGroupTaskRestoreFromRevisionRequest(objID int64, revision int) (map[string]any, error) {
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

func BuildGroupTaskExportRequest(taskID string) (map[string]any, error) {
	if strings.TrimSpace(taskID) == "" {
		return nil, fmt.Errorf("kscapi: wstrTaskId is required")
	}
	return map[string]any{"wstrTaskId": taskID}, nil
}

func BuildGroupTaskImportRequest(blob []byte, extraData map[string]any) (map[string]any, error) {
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

func BuildGroupTaskCommitImportRequest(importID string, commit bool) (map[string]any, error) {
	if strings.TrimSpace(importID) == "" {
		return nil, fmt.Errorf("kscapi: wstrId is required")
	}
	return map[string]any{
		"wstrId":  importID,
		"bCommit": commit,
	}, nil
}

// DecodeImportTaskRaw decodes GroupTaskControlApi.ImportTask raw envelope
// containing PxgRetVal (import ID) and pCommitInfo (params object).
func DecodeImportTaskRaw(body []byte) (TaskImportResult, error) {
	var raw struct {
		RetVal     jsontext.Value `json:"PxgRetVal"`
		CommitInfo jsontext.Value `json:"pCommitInfo"`
	}
	if err := json.Unmarshal(body, &raw, json.RejectUnknownMembers(true)); err != nil {
		return TaskImportResult{}, ErrMalformedResponse
	}
	id, ok, _, err := decodeAttribute[string](raw.RetVal)
	if err != nil || !ok || id == "" {
		return TaskImportResult{}, ErrMalformedResponse
	}
	info, err := taskDecodeObject(raw.CommitInfo)
	if err != nil {
		return TaskImportResult{}, ErrMalformedResponse
	}
	return TaskImportResult{ImportID: id, CommitInfo: info}, nil
}
