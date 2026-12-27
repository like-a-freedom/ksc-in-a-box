package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetKsnSettings(ctx context.Context, budget *Budget) (KsnProxySettings, error) {
	var out KsnProxySettings
	err := c.CallRaw(ctx, budget, MethodKsnGetSettings, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeKsnSettingsRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) CheckKsnConnection(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodKsnCheckConnection, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) NeedToSendKsnStatistics(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodKsnNeedToSendStatistics, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) KsnInternalVerifyNKsnSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodKsnVerifyNKsnSettings, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) KsnInternalGetNKsnEula(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodKsnGetNKsnEula, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) KsnInternalGetNKsnEulas(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodKsnGetNKsnEulas, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) KsnInternalSendKsnStatistics(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodKsnSendStatistics, serverEnsureMap(params))
}

func (c *Client) KsnInternalVerifyKpsnConfigLoc(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodKsnVerifyKpsnConfigLoc, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}
