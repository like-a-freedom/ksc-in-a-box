package kscapi

import "context"

func (c *Client) GetSiemSettings(ctx context.Context, budget *Budget) (SiemSettings, error) {
	var out SiemSettings
	err := c.CallEnvelope(ctx, budget, MethodSiemExportGetSettings, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeSiemSettingsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) SetSiemSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	req, err := BuildSiemSettingsRequest(params)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSiemExportSetSettings, req)
}

func (c *Client) TestSiemSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	req, err := BuildSiemSettingsRequest(params)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSiemExportTestSettings, req)
}
