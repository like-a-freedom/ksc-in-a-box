package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) AdfsSsoGetSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodAdfsSsoGetSettings, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) AdfsSsoGetJwks(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodAdfsSsoGetJwks, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) AdfsSsoSetSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodAdfsSsoSetSettings, serverEnsureMap(params))
}

func (c *Client) AdfsSsoSetAdfsEnabled(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodAdfsSsoSetEnabled, serverEnsureMap(params))
}

func (c *Client) AdfsSsoGetAdfsEnabled(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodAdfsSsoGetEnabled, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) AdfsSsoCreateNonceAndStateForUserSession(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodAdfsSsoCreateNonceAndState, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}
