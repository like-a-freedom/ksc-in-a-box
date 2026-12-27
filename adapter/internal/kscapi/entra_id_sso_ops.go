package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetEntraIdEnabled(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodEntraIdGetEnabled, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetEntraIdSettings(ctx context.Context, budget *Budget, extended bool) (EntraIdSettings, error) {
	var out EntraIdSettings
	err := c.CallEnvelope(ctx, budget, MethodEntraIdGetSettings, BuildSsoGetSettings(extended), func(env Envelope) error {
		var derr error
		out, derr = DecodeEntraIdSettings(env)
		return derr
	})
	return out, err
}

func (c *Client) GetEntraIdScanningEnabled(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodEntraIdGetScanningEnabled, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) EntraIdSsoGetJwks(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodEntraIdGetJwks, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) EntraIdSsoSetSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodEntraIdSetSettings, serverEnsureMap(params))
}

func (c *Client) EntraIdSsoSetEntraIdEnabled(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodEntraIdSetEnabled, serverEnsureMap(params))
}

func (c *Client) EntraIdSsoCreateNonceAndStateForUserSession(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodEntraIdCreateNonceAndState, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) EntraIdSsoValidateSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodEntraIdValidateSettings, serverEnsureMap(params))
}

func (c *Client) EntraIdSsoStartScanAsync(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodEntraIdStartScanAsync, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) EntraIdSsoSetScanningSchedule(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodEntraIdSetScanningSchedule, serverEnsureMap(params))
}

func (c *Client) EntraIdSsoGetScanningSchedule(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodEntraIdGetScanningSchedule, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) EntraIdSsoSetScanningEnabledFlag(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodEntraIdSetScanningEnabled, serverEnsureMap(params))
}
