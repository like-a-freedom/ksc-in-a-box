package kscapi

import (
	"context"
)

func (c *Client) GetHWInvObject(ctx context.Context, budget *Budget, objID int) (HWInvObject, error) {
	req, err := BuildGetHWInvObjectRequest(objID)
	if err != nil {
		return HWInvObject{}, err
	}
	var out HWInvObject
	err = c.CallRaw(ctx, budget, MethodGetHWInvObject, req, func(body []byte) error {
		var derr error
		out, derr = DecodeGetHWInvObjectResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) GetHWInvProcessingRules(ctx context.Context, budget *Budget) (HWInvProcessingRules, error) {
	var out HWInvProcessingRules
	err := c.CallRaw(ctx, budget, MethodGetProcessingRules, BuildGetProcessingRulesRequest(), func(body []byte) error {
		var derr error
		out, derr = DecodeGetProcessingRulesResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) EnumHWInvDynColumns(ctx context.Context, budget *Budget) ([]HWInvDynColumn, error) {
	var out []HWInvDynColumn
	err := c.CallRaw(ctx, budget, MethodEnumDynColumns, BuildEnumDynColumnsRequest(), func(body []byte) error {
		var derr error
		out, derr = DecodeEnumDynColumnsResponse(body)
		return derr
	})
	return out, err
}
