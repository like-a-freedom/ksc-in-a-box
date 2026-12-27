package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) CheckGcmSettingsPresent(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodGcmCheckSettingsPresent, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetGcmPropagation2VS(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallRaw(ctx, budget, MethodGcmGetPropagation2VS, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeGcmPropagation2VSRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) GetGcmServerSettings(ctx context.Context, budget *Budget) (GcmServerSettings, error) {
	var out GcmServerSettings
	err := c.CallRaw(ctx, budget, MethodGcmGetServerSettings, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeGcmServerSettingsRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) GcmGetGcmServerSettingsEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodGcmGetServerSettingsEx, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) GcmUpdateGcmServerSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodGcmUpdateServerSettings, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GcmUpdateGcmServerSettingsEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodGcmUpdateServerSettingsEx, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GcmDeleteGcmServerSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodGcmDeleteServerSettings, serverEnsureMap(params))
}

func (c *Client) GcmSetGcmPropagation2VS(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodGcmSetPropagation2VS, serverEnsureMap(params))
}

func (c *Client) GcmCheckIfGcmServerSettingsShouldBeSet(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodGcmCheckSettingsShouldSet, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}
