package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) AppCtrlGetExeFileInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodAppCtrlGetExeFileInfo, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}
