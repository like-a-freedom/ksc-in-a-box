package kscapi

import (
	"context"
)

func (c *Client) ListInvProducts(ctx context.Context, budget *Budget) ([]InvProduct, error) {
	var out []InvProduct
	err := c.CallEnvelope(ctx, budget, MethodGetInvProductsList, BuildGetInvProductsListRequest(), func(env Envelope) error {
		var derr error
		out, derr = DecodeInvProductsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ListInvPatches(ctx context.Context, budget *Budget) ([]InvPatch, error) {
	var out []InvPatch
	err := c.CallEnvelope(ctx, budget, MethodGetInvPatchesList, BuildGetInvPatchesListRequest(), func(env Envelope) error {
		var derr error
		out, derr = DecodeInvPatchesEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ListObservedApps(ctx context.Context, budget *Budget) ([]string, error) {
	var out []string
	err := c.CallEnvelope(ctx, budget, MethodGetObservedApps, BuildGetObservedAppsRequest(), func(env Envelope) error {
		var derr error
		out, derr = DecodeObservedAppsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ListCompetitorIniFiles(ctx context.Context, budget *Budget, filter CompetitorIniFilter) ([]CompetitorIniFileInfo, error) {
	req, err := BuildGetSrvCompetitorIniFileInfoListRequest(filter)
	if err != nil {
		return nil, err
	}
	var out []CompetitorIniFileInfo
	err = c.CallEnvelope(ctx, budget, MethodGetSrvCompetitorIniFileInfoList, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeSrvCompetitorIniFileInfoListEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetHostInvProducts(ctx context.Context, budget *Budget, hostID string) ([]InvProduct, error) {
	req, err := BuildGetHostInvProductsRequest(hostID)
	if err != nil {
		return nil, err
	}
	var out []InvProduct
	err = c.CallEnvelope(ctx, budget, MethodGetHostInvProducts, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInvProductsEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetHostInvPatches(ctx context.Context, budget *Budget, hostID string) ([]InvPatch, error) {
	req, err := BuildGetHostInvPatchesRequest(hostID)
	if err != nil {
		return nil, err
	}
	var out []InvPatch
	err = c.CallEnvelope(ctx, budget, MethodGetHostInvPatches, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInvPatchesEnvelope(env)
		return derr
	})
	return out, err
}
