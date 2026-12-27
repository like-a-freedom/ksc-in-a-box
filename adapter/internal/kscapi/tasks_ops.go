package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetTask(ctx context.Context, budget *Budget, taskID string) (TaskSummary, error) {
	req, err := BuildTasksGetRequest(taskID)
	if err != nil {
		return TaskSummary{}, err
	}
	var out TaskSummary
	err = c.CallEnvelope(ctx, budget, MethodTasksGet, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeTaskSummaryEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetTaskStatistics(ctx context.Context, budget *Budget, taskID string) (TaskStatistics, error) {
	req, err := BuildTasksGetStatisticsRequest(taskID)
	if err != nil {
		return TaskStatistics{}, err
	}
	var out TaskStatistics
	err = c.CallEnvelope(ctx, budget, MethodTasksGetStatistics, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeTaskStatisticsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) RunTask(ctx context.Context, budget *Budget, taskID string) error {
	req, err := BuildTasksRunRequest(taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTasksRun, req)
}

func (c *Client) SuspendTask(ctx context.Context, budget *Budget, taskID string) error {
	req, err := BuildTasksSuspendRequest(taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTasksSuspend, req)
}

func (c *Client) ResumeTask(ctx context.Context, budget *Budget, taskID string) error {
	req, err := BuildTasksResumeRequest(taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTasksResume, req)
}

func (c *Client) CancelTask(ctx context.Context, budget *Budget, taskID string) error {
	req, err := BuildTasksCancelRequest(taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTasksCancel, req)
}

func (c *Client) DeleteTask(ctx context.Context, budget *Budget, taskID string) error {
	req, err := BuildTasksDeleteRequest(taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTasksDelete, req)
}

func (c *Client) GetTaskGroup(ctx context.Context, budget *Budget, taskID string) (int64, error) {
	req, err := BuildTasksGetGroupRequest(taskID)
	if err != nil {
		return 0, err
	}
	var id int64
	err = c.CallEnvelope(ctx, budget, MethodTasksGetGroup, req, func(env Envelope) error {
		var derr error
		id, derr = DecodeInt64RetValEnvelope(env)
		return derr
	})
	return id, err
}

func (c *Client) ResolveTaskID(ctx context.Context, budget *Budget, prtsTaskID string) (string, error) {
	req, err := BuildTasksResolveIDRequest(prtsTaskID)
	if err != nil {
		return "", err
	}
	var id string
	err = c.CallEnvelope(ctx, budget, MethodTasksResolveID, req, func(env Envelope) error {
		var derr error
		id, derr = DecodeNonEmptyStringRetValEnvelope(env)
		return derr
	})
	return id, err
}

func (c *Client) GetTaskStatistics2(ctx context.Context, budget *Budget, taskID string) (TaskStatistics, error) {
	req, err := BuildTasksGetStatistics2Request(taskID)
	if err != nil {
		return TaskStatistics{}, err
	}
	var out TaskStatistics
	err = c.CallEnvelope(ctx, budget, MethodTasksGetStatistics2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeTaskStatisticsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetTaskHistoryIterator(ctx context.Context, budget *Budget, req TaskHistoryRequest) (string, error) {
	payload, err := BuildTasksGetHistoryRequest(req)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodTasksGetHistory, payload, func(body []byte) error {
		var derr error
		out, derr = DecodeTaskHistoryIteratorRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) GetTaskData(ctx context.Context, budget *Budget, taskID string) (map[string]jsontext.Value, error) {
	req, err := BuildTasksGetDataRequest(taskID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodTasksGetData, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddTask(ctx context.Context, budget *Budget, data map[string]any) (string, error) {
	req, err := BuildTasksAddRequest(data)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodTasksAdd, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateTask(ctx context.Context, budget *Budget, taskID string, data map[string]any) error {
	req, err := BuildTasksUpdateRequest(taskID, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTasksUpdate, req)
}

func (c *Client) AddHostToTask(ctx context.Context, budget *Budget, taskID, hostName string) error {
	req, err := BuildTasksAddHostRequest(taskID, hostName)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTasksAddHost, req)
}

func (c *Client) SetTaskStartEvent(ctx context.Context, budget *Budget, taskID string, data map[string]any) error {
	req, err := BuildTasksSetStartEventRequest(taskID, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTasksSetStartEvent, req)
}

func (c *Client) GetTaskStartEvent(ctx context.Context, budget *Budget, taskID string) (TaskStartEvent, error) {
	req, err := BuildTasksGetStartEventRequest(taskID)
	if err != nil {
		return TaskStartEvent{}, err
	}
	var out TaskStartEvent
	err = c.CallEnvelope(ctx, budget, MethodTasksGetStartEvent, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeTaskStartEventEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetAllTasksOfHost(ctx context.Context, budget *Budget, domainName, hostName string) ([]string, error) {
	req, err := BuildTasksGetAllOfHostRequest(domainName, hostName)
	if err != nil {
		return nil, err
	}
	var out []string
	err = c.CallEnvelope(ctx, budget, MethodTasksGetAllOfHost, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringSliceRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateCredPasswords(ctx context.Context, budget *Budget, req UpdateCredPasswordsRequest) (string, error) {
	payload, err := BuildTasksUpdateCredPasswordsRequest(req)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodTasksUpdateCredPasswords, payload, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelUpdateCredPasswords(ctx context.Context, budget *Budget, requestID string) error {
	payload, err := BuildTasksCancelUpdateCredPasswordsRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTasksCancelUpdateCredPwds, payload)
}
