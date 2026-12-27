package kscapi

import "context"

func (c *Client) AdSecManagerApproveDetect(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodAdSecApproveDetect, serverEnsureMap(params))
}

func (c *Client) AdSecManagerDisproveDetect(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodAdSecDisproveDetect, serverEnsureMap(params))
}
