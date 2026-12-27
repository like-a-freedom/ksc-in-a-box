package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetAdmSharedFolder(ctx context.Context, budget *Budget) (string, error) {
	var out string
	err := c.CallEnvelope(ctx, budget, MethodAdmServerGetSharedFolder, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) AdmServerSettingsChangeSharedFolder(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodAdmServerChangeSharedFolder, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}
