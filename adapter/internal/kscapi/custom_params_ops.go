package kscapi

import (
	"context"
)

func (c *Client) GetCustomParamsSettings(ctx context.Context, budget *Budget, osType CustomParamOSType) (CustomParamsConfig, error) {
	req, err := BuildCustomParamsGetSettingsRequest(osType)
	if err != nil {
		return CustomParamsConfig{}, err
	}
	var out CustomParamsConfig
	err = c.CallRaw(ctx, budget, MethodCustomParamsGetSettings, req, func(body []byte) error {
		var derr error
		out, derr = DecodeCustomParamsSettingsAndParams(body)
		return derr
	})
	return out, err
}

func (c *Client) GetCustomParamValues(ctx context.Context, budget *Budget, deviceID int) ([]CustomParamValue, error) {
	req, err := BuildCustomParamsGetValuesRequest(deviceID)
	if err != nil {
		return nil, err
	}
	var out []CustomParamValue
	err = c.CallEnvelope(ctx, budget, MethodCustomParamsGetValues, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeCustomParamValues(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) SetCustomParamsSettings(ctx context.Context, budget *Budget, osType CustomParamOSType, settings CustomParamsSettings, params []CustomParamDef) error {
	req, err := BuildCustomParamsSetSettingsRequest(osType, settings, params)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodCustomParamsSetSettings, req)
}

func (c *Client) SetCustomParamValues(ctx context.Context, budget *Budget, deviceID int, values []CustomParamValue) error {
	req, err := BuildCustomParamsSetValuesRequest(deviceID, values)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodCustomParamsSetValues, req)
}
