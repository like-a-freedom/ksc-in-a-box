package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetSpamEventsList(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSpamEventsGetList, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeSpamListEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) RemoveSpamEvents(ctx context.Context, budget *Budget, ids []int64) error {
	req, err := BuildSpamEventIDsRequest(ids)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSpamEventsRemove, req)
}

func (c *Client) AddSpamExclusion(ctx context.Context, budget *Budget, ids []int64) error {
	req, err := BuildSpamEventIDsRequest(ids)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSpamEventsAddExclusion, req)
}

func (c *Client) RemoveSpamExclusion(ctx context.Context, budget *Budget, ids []int64) error {
	req, err := BuildSpamEventIDsRequest(ids)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSpamEventsRemoveExclusion, req)
}
