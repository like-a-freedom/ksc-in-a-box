package kscapi

import "context"

func (c *Client) GetTask(ctx context.Context, budget *Budget, taskID string) (W2TaskSummary, error) {
	req, err := BuildW2TasksGetRequest(taskID)
	if err != nil {
		return W2TaskSummary{}, err
	}
	var out W2TaskSummary
	err = c.CallEnvelope(ctx, budget, W2MethodTasksGet, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2TaskSummaryEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetTaskStatistics(ctx context.Context, budget *Budget, taskID string) (W2TaskStatistics, error) {
	req, err := BuildW2TasksGetStatisticsRequest(taskID)
	if err != nil {
		return W2TaskStatistics{}, err
	}
	var out W2TaskStatistics
	err = c.CallEnvelope(ctx, budget, W2MethodTasksGetStatistics, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2TaskStatisticsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) RunTask(ctx context.Context, budget *Budget, taskID string) error {
	req, err := BuildW2TasksRunRequest(taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodTasksRun, req)
}

func (c *Client) SuspendTask(ctx context.Context, budget *Budget, taskID string) error {
	req, err := BuildW2TasksSuspendRequest(taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodTasksSuspend, req)
}

func (c *Client) ResumeTask(ctx context.Context, budget *Budget, taskID string) error {
	req, err := BuildW2TasksResumeRequest(taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodTasksResume, req)
}

func (c *Client) CancelTask(ctx context.Context, budget *Budget, taskID string) error {
	req, err := BuildW2TasksCancelRequest(taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodTasksCancel, req)
}

func (c *Client) DeleteTask(ctx context.Context, budget *Budget, taskID string) error {
	req, err := BuildW2TasksDeleteRequest(taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W2MethodTasksDelete, req)
}

func (c *Client) GetTaskGroup(ctx context.Context, budget *Budget, taskID string) (int64, error) {
	req, err := BuildW2TasksGetGroupRequest(taskID)
	if err != nil {
		return 0, err
	}
	var id int64
	err = c.CallEnvelope(ctx, budget, W2MethodTasksGetGroup, req, func(env Envelope) error {
		var derr error
		id, derr = DecodeW2Int64RetValEnvelope(env)
		return derr
	})
	return id, err
}

func (c *Client) ResolveTaskID(ctx context.Context, budget *Budget, prtsTaskID string) (string, error) {
	req, err := BuildW2TasksResolveIDRequest(prtsTaskID)
	if err != nil {
		return "", err
	}
	var id string
	err = c.CallEnvelope(ctx, budget, W2MethodTasksResolveID, req, func(env Envelope) error {
		var derr error
		id, derr = DecodeW2NonEmptyStringRetValEnvelope(env)
		return derr
	})
	return id, err
}

func (c *Client) ExportTask(ctx context.Context, budget *Budget, taskID string) ([]byte, error) {
	req, err := BuildW2GroupTaskExportRequest(taskID)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallEnvelope(ctx, budget, W2MethodGroupTaskExport, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ExportTaskEnvelope(env)
		return derr
	})
	return out, err
}
