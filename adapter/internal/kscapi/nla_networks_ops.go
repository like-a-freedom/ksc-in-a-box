package kscapi

import (
	"context"
)

func (c *Client) ListNlaNetworks(ctx context.Context, budget *Budget) ([]NlaNetwork, error) {
	var out []NlaNetwork
	err := c.CallRaw(ctx, budget, MethodNlaGetNetworksList, BuildNlaGetNetworksListRequest(), func(body []byte) error {
		var derr error
		out, derr = DecodeNlaNetworksList(body)
		return derr
	})
	return out, err
}

func (c *Client) GetNlaNetwork(ctx context.Context, budget *Budget, networkID int) (*NlaNetwork, bool, error) {
	req, err := BuildNlaGetNetworkInfoRequest(networkID)
	if err != nil {
		return nil, false, err
	}
	var out *NlaNetwork
	var found bool
	err = c.CallRaw(ctx, budget, MethodNlaGetNetworkInfo, req, func(body []byte) error {
		var derr error
		out, found, derr = DecodeNlaNetworkInfo(body)
		return derr
	})
	return out, found, err
}

func (c *Client) DeleteNlaNetwork(ctx context.Context, budget *Budget, networkID int) error {
	req, err := BuildNlaDeleteNetworkRequest(networkID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodNlaDeleteNetwork, req)
}

func (c *Client) AddNlaNetwork(ctx context.Context, budget *Budget, name string) (int, error) {
	req, err := BuildNlaAddNetworkRequest(name)
	if err != nil {
		return 0, err
	}
	var id int
	err = c.CallEnvelope(ctx, budget, MethodNlaAddNetwork, req, func(env Envelope) error {
		var derr error
		id, derr = DecodeIntRetVal(env)
		return derr
	})
	return id, err
}

func (c *Client) SetNlaNetworkInfo(ctx context.Context, budget *Budget, in NlaNetworkInput) error {
	req, err := BuildNlaSetNetworkInfoRequest(in)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodNlaSetNetworkInfo, req)
}
