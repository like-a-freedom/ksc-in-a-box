package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetPatchTemplate(ctx context.Context, budget *Budget, patchID int64, locID int) (map[string]jsontext.Value, error) {
	req, err := BuildPatchParametersKeyRequest(patchID, locID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPatchParametersGetTemplate, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) SetPatchParameterValues(ctx context.Context, budget *Budget, patchID int64, locID int, values map[string]any) error {
	req, err := BuildPatchParametersSetValuesRequest(patchID, locID, values)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPatchParametersSetValues, req)
}

func (c *Client) GetPatchParameterValues(ctx context.Context, budget *Budget, patchID int64, locID int) (map[string]jsontext.Value, error) {
	req, err := BuildPatchParametersKeyRequest(patchID, locID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPatchParametersGetValues, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) SetPatchParameterValuesByPkg(ctx context.Context, budget *Budget, packageID int64, values map[string]any) error {
	req, err := BuildPatchParametersSetValuesByPkgRequest(packageID, values)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPatchParametersSetValuesByPkg, req)
}

func (c *Client) GetPatchParameterValuesByPkg(ctx context.Context, budget *Budget, packageID int64) (map[string]jsontext.Value, error) {
	req, err := BuildPatchParametersByPkgRequest(packageID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPatchParametersGetValuesByPkg, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}
