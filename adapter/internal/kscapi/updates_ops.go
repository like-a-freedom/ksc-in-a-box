package kscapi

import "context"

func (c *Client) GetUpdatesInfo(ctx context.Context, budget *Budget, filter []any) ([]UpdateBundleInfo, error) {
	var out []UpdateBundleInfo
	err := c.CallEnvelope(ctx, budget, MethodUpdatesGetInfo, BuildGetUpdatesInfoRequest(filter), func(env Envelope) error {
		var derr error
		out, derr = DecodeUpdatesInfo(env)
		return derr
	})
	return out, err
}

func (c *Client) GetAvailableUpdatesInfo(ctx context.Context, budget *Budget, localization string) ([]AvailableUpdateComponent, error) {
	req, err := BuildGetAvailableUpdatesInfoRequest(localization)
	if err != nil {
		return nil, err
	}
	var out []AvailableUpdateComponent
	err = c.CallRaw(ctx, budget, MethodUpdatesGetAvailableInfo, req, func(body []byte) error {
		var derr error
		out, derr = DecodeAvailableUpdatesInfo(body)
		return derr
	})
	return out, err
}

func (c *Client) RemoveUpdates(ctx context.Context, budget *Budget, bundleIDs []string) error {
	return c.CallAck(ctx, budget, MethodUpdatesRemove, map[string]any{"vecBundleIDs": bundleIDs})
}

func (c *Client) CancelRemoveUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildRemoveUpdatesCancelRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodUpdatesRemoveCancel, req)
}
