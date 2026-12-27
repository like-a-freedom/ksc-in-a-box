package kscapi

import "context"

func (c *Client) HasAllowedSmsSenders(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodSmsSendersHasAllowed, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AllowSmsSenders(ctx context.Context, budget *Budget, statuses map[string]any) error {
	req, err := BuildSmsSendersAllowRequest(statuses)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSmsSendersAllow, req)
}
