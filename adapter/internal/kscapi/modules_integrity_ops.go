package kscapi

import "context"

func (c *Client) GetModulesIntegrityInfo(ctx context.Context, budget *Budget) (ModulesIntegrityInfo, error) {
	var out ModulesIntegrityInfo
	err := c.CallEnvelope(ctx, budget, MethodModulesIntegrityGetInfo, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeModulesIntegrityInfo(env)
		return derr
	})
	return out, err
}
