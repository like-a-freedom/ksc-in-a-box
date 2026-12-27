package kscapi

import "context"

func (c *Client) UpdateComponentsAsync(ctx context.Context, budget *Budget, params map[string]any, requestID string) error {
	req, err := BuildUpdCompsUpdateAsyncRequest(params, requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodUpdCompsUpdateAsync, req)
}

func (c *Client) AsyncUpdateComponents(ctx context.Context, budget *Budget, params map[string]any) (string, error) {
	var out string
	err := c.CallEnvelope(ctx, budget, MethodUpdCompsAsyncUpdate, BuildUpdCompsAsyncUpdateRequest(params), func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) StopComponentUpdates(ctx context.Context, budget *Budget, requestID string, wait bool) error {
	req, err := BuildUpdCompsStopRequest(requestID, wait)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodUpdCompsStop, req)
}
