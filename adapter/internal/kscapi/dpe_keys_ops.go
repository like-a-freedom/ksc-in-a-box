package kscapi

import (
	"context"
)

func (c *Client) GetDeviceKeys3(ctx context.Context, budget *Budget, deviceID string) ([]FDEHostDeviceKey, error) {
	req, err := BuildGetDeviceKeys3Request(deviceID)
	if err != nil {
		return nil, err
	}
	var out []FDEHostDeviceKey
	err = c.CallRaw(ctx, budget, MethodGetDeviceKeys3, req, func(body []byte) error {
		var derr error
		out, derr = DecodeGetDeviceKeys3Response(body)
		return derr
	})
	return out, err
}

func (c *Client) GetDevicesInfoForRemovedHosts(ctx context.Context, budget *Budget) ([]FDERemovedHostDevice, error) {
	var out []FDERemovedHostDevice
	err := c.CallRaw(ctx, budget, MethodGetDevicesInfoForRemovedHosts, BuildGetDevicesInfoForRemovedHostsRequest(), func(body []byte) error {
		var derr error
		out, derr = DecodeGetDevicesInfoForRemovedHostsResponse(body)
		return derr
	})
	return out, err
}
