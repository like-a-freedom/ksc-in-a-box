package kscapi

import (
	"fmt"
	"strings"
)

const (
	MethodHostTasksResetIterator = "/api/v1.0/HostTasks.ResetTasksIterator"
	MethodHostTasksGetNext       = "/api/v1.0/HostTasks.GetNextTask"
	MethodHostTasksGetData       = "/api/v1.0/HostTasks.GetTaskData"
	MethodHostTasksAdd           = "/api/v1.0/HostTasks.AddTask"
	MethodHostTasksUpdate        = "/api/v1.0/HostTasks.UpdateTask"
	MethodHostTasksDelete        = "/api/v1.0/HostTasks.DeleteTask"
	MethodHostTasksSetStartEvent = "/api/v1.0/HostTasks.SetTaskStartEvent"
	MethodHostTasksGetStartEvent = "/api/v1.0/HostTasks.GetTaskStartEvent"
)

// HostTasksIteratorFilter configures HostTasks.ResetTasksIterator.
type HostTasksIteratorFilter struct {
	ServerObjID   string
	ProductName   string
	Version       string
	ComponentName string
	InstanceID    string
	TaskName      string
}

// --- HostTasks request builders ---

func BuildHostTasksResetIteratorRequest(f HostTasksIteratorFilter) (map[string]any, error) {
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

func BuildHostTasksGetNextRequest(serverObjID string) (map[string]any, error) {
	return taskSrvObjIDPayload(serverObjID)
}

func BuildHostTasksGetDataRequest(serverObjID, taskID string) (map[string]any, error) {
	return taskSrvObjAndTaskPayload(serverObjID, taskID)
}

func BuildHostTasksAddRequest(serverObjID string, data map[string]any) (map[string]any, error) {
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

func BuildHostTasksUpdateRequest(serverObjID, taskID string, data map[string]any) (map[string]any, error) {
	payload, err := taskSrvObjAndTaskPayload(serverObjID, taskID)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	payload["pData"] = data
	return payload, nil
}

func BuildHostTasksDeleteRequest(serverObjID, taskID string) (map[string]any, error) {
	return taskSrvObjAndTaskPayload(serverObjID, taskID)
}

func BuildHostTasksSetStartEventRequest(serverObjID, taskID string, data map[string]any) (map[string]any, error) {
	payload, err := taskSrvObjAndTaskPayload(serverObjID, taskID)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("kscapi: pData is required")
	}
	payload["pData"] = data
	return payload, nil
}

func BuildHostTasksGetStartEventRequest(serverObjID, taskID string) (map[string]any, error) {
	return taskSrvObjAndTaskPayload(serverObjID, taskID)
}
