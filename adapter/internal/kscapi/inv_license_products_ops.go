package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetLicenseProducts(ctx context.Context, budget *Budget, params map[string]any) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodInvLicGetProducts, BuildInvLicGetProductsRequest(params), func(env Envelope) error {
		var derr error
		out, derr = DecodeInvLicenseProducts(env)
		return derr
	})
	return out, err
}

func (c *Client) DeleteLicenseProduct(ctx context.Context, budget *Budget, id int64) error {
	req, err := BuildInvLicDeleteProductRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodInvLicDeleteProduct, req)
}

func (c *Client) AddInvLicenseProduct(ctx context.Context, budget *Budget, data map[string]any) (int64, error) {
	req, err := BuildInvLicProductRequest(data)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodInvLicAddProduct, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateInvLicenseProduct(ctx context.Context, budget *Budget, id int64, data map[string]any) error {
	req, err := BuildInvLicUpdateProductRequest(id, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodInvLicUpdateProduct, req)
}

func (c *Client) AddInvLicenseKey(ctx context.Context, budget *Budget, data map[string]any) (int64, error) {
	req, err := BuildInvLicProductRequest(data)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodInvLicAddKey, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateInvLicenseKey(ctx context.Context, budget *Budget, id int64, data map[string]any) error {
	req, err := BuildInvLicUpdateProductRequest(id, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodInvLicUpdateKey, req)
}

func (c *Client) DeleteInvLicenseKey(ctx context.Context, budget *Budget, id int64) error {
	req, err := BuildInvLicDeleteKeyRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodInvLicDeleteKey, req)
}
