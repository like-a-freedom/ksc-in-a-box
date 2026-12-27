package kscapi

import "context"

func (c *Client) ApprovePatch(ctx context.Context, budget *Budget, patchID string, options map[string]any) error {
	req, err := BuildAKPatchDecisionRequest(patchID, options)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodAKPatchesApprovePatch, req)
}

func (c *Client) ForbidPatch(ctx context.Context, budget *Budget, patchID string, options map[string]any) error {
	req, err := BuildAKPatchDecisionRequest(patchID, options)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodAKPatchesForbidPatch, req)
}
