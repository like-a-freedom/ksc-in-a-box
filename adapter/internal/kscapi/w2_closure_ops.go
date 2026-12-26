package kscapi

import (
	"context"
	"encoding/json/jsontext"
)

// --- GroupTaskControlApi ---

func (c *Client) RequestTaskStatistics(ctx context.Context, budget *Budget, taskIDs []string) error {
	req, err := BuildW2GroupTaskRequestStatisticsRequest(taskIDs)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodGroupTaskRequestStatistics, req)
}

func (c *Client) GetTaskByRevision(ctx context.Context, budget *Budget, objID int64, revision int) (map[string]jsontext.Value, error) {
	req, err := BuildW2GroupTaskGetByRevisionRequest(objID, revision)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W2MethodGroupTaskGetByRevision, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) RestoreTaskFromRevision(ctx context.Context, budget *Budget, objID int64, revision int) error {
	req, err := BuildW2GroupTaskRestoreFromRevisionRequest(objID, revision)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodGroupTaskRestoreFromRevision, req)
}

func (c *Client) ImportTask(ctx context.Context, budget *Budget, blob []byte, extraData map[string]any) (W2TaskImportResult, error) {
	req, err := BuildW2GroupTaskImportRequest(blob, extraData)
	if err != nil {
		return W2TaskImportResult{}, err
	}
	var out W2TaskImportResult
	err = c.CallRaw(ctx, budget, W2MethodGroupTaskImport, req, func(body []byte) error {
		var derr error
		out, derr = DecodeW2ImportTaskRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) CommitImportedTask(ctx context.Context, budget *Budget, importID string, commit bool) (string, error) {
	req, err := BuildW2GroupTaskCommitImportRequest(importID, commit)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, W2MethodGroupTaskCommitImport, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2StringRetValEnvelope(env)
		return derr
	})
	return out, err
}

// --- HostTasks ---

func (c *Client) GetHostTaskData(ctx context.Context, budget *Budget, serverObjID, taskID string) (map[string]jsontext.Value, error) {
	req, err := BuildW2HostTasksGetDataRequest(serverObjID, taskID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W2MethodHostTasksGetData, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddHostTask(ctx context.Context, budget *Budget, serverObjID string, data map[string]any) (string, error) {
	req, err := BuildW2HostTasksAddRequest(serverObjID, data)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, W2MethodHostTasksAdd, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2StringRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateHostTask(ctx context.Context, budget *Budget, serverObjID, taskID string, data map[string]any) error {
	req, err := BuildW2HostTasksUpdateRequest(serverObjID, taskID, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodHostTasksUpdate, req)
}

func (c *Client) DeleteHostTask(ctx context.Context, budget *Budget, serverObjID, taskID string) error {
	req, err := BuildW2HostTasksDeleteRequest(serverObjID, taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodHostTasksDelete, req)
}

func (c *Client) SetHostTaskStartEvent(ctx context.Context, budget *Budget, serverObjID, taskID string, data map[string]any) error {
	req, err := BuildW2HostTasksSetStartEventRequest(serverObjID, taskID, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodHostTasksSetStartEvent, req)
}

func (c *Client) GetHostTaskStartEvent(ctx context.Context, budget *Budget, serverObjID, taskID string) (W2TaskStartEvent, error) {
	req, err := BuildW2HostTasksGetStartEventRequest(serverObjID, taskID)
	if err != nil {
		return W2TaskStartEvent{}, err
	}
	var out W2TaskStartEvent
	err = c.CallEnvelope(ctx, budget, W2MethodHostTasksGetStartEvent, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2TaskStartEventEnvelope(env)
		return derr
	})
	return out, err
}

// --- Tasks extras ---

func (c *Client) GetTaskStatistics2(ctx context.Context, budget *Budget, taskID string) (W2TaskStatistics, error) {
	req, err := BuildW2TasksGetStatistics2Request(taskID)
	if err != nil {
		return W2TaskStatistics{}, err
	}
	var out W2TaskStatistics
	err = c.CallEnvelope(ctx, budget, W2MethodTasksGetStatistics2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2TaskStatisticsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetTaskHistoryIterator(ctx context.Context, budget *Budget, req W2TaskHistoryRequest) (string, error) {
	payload, err := BuildW2TasksGetHistoryRequest(req)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, W2MethodTasksGetHistory, payload, func(body []byte) error {
		var derr error
		out, derr = DecodeW2TaskHistoryIteratorRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) GetTaskData(ctx context.Context, budget *Budget, taskID string) (map[string]jsontext.Value, error) {
	req, err := BuildW2TasksGetDataRequest(taskID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W2MethodTasksGetData, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddTask(ctx context.Context, budget *Budget, data map[string]any) (string, error) {
	req, err := BuildW2TasksAddRequest(data)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, W2MethodTasksAdd, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2StringRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateTask(ctx context.Context, budget *Budget, taskID string, data map[string]any) error {
	req, err := BuildW2TasksUpdateRequest(taskID, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodTasksUpdate, req)
}

func (c *Client) AddHostToTask(ctx context.Context, budget *Budget, taskID, hostName string) error {
	req, err := BuildW2TasksAddHostRequest(taskID, hostName)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodTasksAddHost, req)
}

func (c *Client) SetTaskStartEvent(ctx context.Context, budget *Budget, taskID string, data map[string]any) error {
	req, err := BuildW2TasksSetStartEventRequest(taskID, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodTasksSetStartEvent, req)
}

func (c *Client) GetTaskStartEvent(ctx context.Context, budget *Budget, taskID string) (W2TaskStartEvent, error) {
	req, err := BuildW2TasksGetStartEventRequest(taskID)
	if err != nil {
		return W2TaskStartEvent{}, err
	}
	var out W2TaskStartEvent
	err = c.CallEnvelope(ctx, budget, W2MethodTasksGetStartEvent, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2TaskStartEventEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetAllTasksOfHost(ctx context.Context, budget *Budget, domainName, hostName string) ([]string, error) {
	req, err := BuildW2TasksGetAllOfHostRequest(domainName, hostName)
	if err != nil {
		return nil, err
	}
	var out []string
	err = c.CallEnvelope(ctx, budget, W2MethodTasksGetAllOfHost, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2StringSliceRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateCredPasswords(ctx context.Context, budget *Budget, req W2UpdateCredPasswordsRequest) (string, error) {
	payload, err := BuildW2TasksUpdateCredPasswordsRequest(req)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, W2MethodTasksUpdateCredPasswords, payload, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2StringRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelUpdateCredPasswords(ctx context.Context, budget *Budget, requestID string) error {
	payload, err := BuildW2TasksCancelUpdateCredPasswordsRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodTasksCancelUpdateCredPwds, payload)
}
