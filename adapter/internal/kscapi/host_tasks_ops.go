package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetHostTaskData(ctx context.Context, budget *Budget, serverObjID, taskID string) (map[string]jsontext.Value, error) {
	req, err := BuildHostTasksGetDataRequest(serverObjID, taskID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodHostTasksGetData, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddHostTask(ctx context.Context, budget *Budget, serverObjID string, data map[string]any) (string, error) {
	req, err := BuildHostTasksAddRequest(serverObjID, data)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodHostTasksAdd, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateHostTask(ctx context.Context, budget *Budget, serverObjID, taskID string, data map[string]any) error {
	req, err := BuildHostTasksUpdateRequest(serverObjID, taskID, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostTasksUpdate, req)
}

func (c *Client) DeleteHostTask(ctx context.Context, budget *Budget, serverObjID, taskID string) error {
	req, err := BuildHostTasksDeleteRequest(serverObjID, taskID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostTasksDelete, req)
}

func (c *Client) SetHostTaskStartEvent(ctx context.Context, budget *Budget, serverObjID, taskID string, data map[string]any) error {
	req, err := BuildHostTasksSetStartEventRequest(serverObjID, taskID, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostTasksSetStartEvent, req)
}

func (c *Client) GetHostTaskStartEvent(ctx context.Context, budget *Budget, serverObjID, taskID string) (TaskStartEvent, error) {
	req, err := BuildHostTasksGetStartEventRequest(serverObjID, taskID)
	if err != nil {
		return TaskStartEvent{}, err
	}
	var out TaskStartEvent
	err = c.CallEnvelope(ctx, budget, MethodHostTasksGetStartEvent, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeTaskStartEventEnvelope(env)
		return derr
	})
	return out, err
}
