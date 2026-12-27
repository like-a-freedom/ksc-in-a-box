package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) RetrFilesGetInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodRetrFilesGetInfo, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) RetrFilesGetInfoAsync(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodRetrFilesGetInfoAsync, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) RetrFilesGetInfoAsync2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodRetrFilesGetInfoAsync2, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) RetrFilesAddConsoleRetrRequest(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodRetrFilesAddConsoleRetrReq, serverEnsureMap(params))
}
