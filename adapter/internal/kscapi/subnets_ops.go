package kscapi

import (
	"context"
)

func (c *Client) CreateSubnet(ctx context.Context, budget *Budget, s SubnetSettings) (string, error) {
	req, err := BuildSubnetCreateRequest(s)
	if err != nil {
		return "", err
	}
	var name string
	err = c.CallEnvelope(ctx, budget, MethodSubnetCreate, req, func(env Envelope) error {
		var derr error
		name, derr = DecodeSubnetName(env)
		return derr
	})
	return name, err
}

func (c *Client) ModifySubnet(ctx context.Context, budget *Budget, ipLE, maskLE uint32, s SubnetSettings) (string, error) {
	req, err := BuildSubnetModifyRequest(ipLE, maskLE, s)
	if err != nil {
		return "", err
	}
	var name string
	err = c.CallEnvelope(ctx, budget, MethodSubnetModify, req, func(env Envelope) error {
		var derr error
		name, derr = DecodeSubnetName(env)
		return derr
	})
	return name, err
}

func (c *Client) DeleteSubnet(ctx context.Context, budget *Budget, ipLE, maskLE uint32) error {
	req, err := BuildSubnetDeleteRequest(ipLE, maskLE)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSubnetDelete, req)
}
