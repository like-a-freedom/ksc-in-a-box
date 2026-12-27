package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) KeyService2ExportDpeKeys(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, MethodKeyService2ExportDpeKeys, serverEnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = serverDecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) KeyService2ImportDpeKeys(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodKeyService2ImportDpeKeys, serverEnsureMap(params))
}
