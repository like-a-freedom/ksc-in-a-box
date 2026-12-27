package kscapi

import "context"

func (c *Client) SetProductAutoUpdateState(ctx context.Context, budget *Budget, product map[string]any) error {
	req, err := BuildSetProductAutoUpdateStateRequest(product)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodIVapmSetProductAutoUpdateState, req)
}
