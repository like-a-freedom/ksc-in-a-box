package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetAssignUasAutomatically(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodUaGetAssignAutomatically, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) SetAssignUasAutomatically(ctx context.Context, budget *Budget, enabled bool) error {
	return c.CallAck(ctx, budget, MethodUaSetAssignAutomatically, BuildSetAssignUasAutomaticallyRequest(enabled))
}

func (c *Client) GetUpdateAgentsList(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallRaw(ctx, budget, MethodUaGetUpdateAgentsList, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeUaList(body)
		return derr
	})
	return out, err
}

func (c *Client) GetDefaultUpdateAgentRegistrationInfo(ctx context.Context, budget *Budget) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := c.CallRaw(ctx, budget, MethodUaGetDefaultRegistrationInfo, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeUaInfoOut(body)
		return derr
	})
	return out, err
}

func (c *Client) RegisterUpdateAgent(ctx context.Context, budget *Budget, info map[string]any) error {
	req, err := BuildRegisterUpdateAgentRequest(info)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodUaRegisterUpdateAgent, req)
}

func (c *Client) ModifyUpdateAgent(ctx context.Context, budget *Budget, uaHostID string, info map[string]any) error {
	req, err := BuildUaHostIDRequest(uaHostID)
	if err != nil {
		return err
	}
	if len(info) == 0 {
		return deliveryRequireNonEmpty("pUaInfo", "")
	}
	req["pUaInfo"] = info
	return c.CallAck(ctx, budget, MethodUaModifyUpdateAgent, req)
}

func (c *Client) UnregisterUpdateAgent(ctx context.Context, budget *Budget, uaHostID string) error {
	req, err := BuildUaHostIDRequest(uaHostID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodUaUnregisterUpdateAgent, req)
}

func (c *Client) GetUpdateAgentInfoNative(ctx context.Context, budget *Budget, uaHostID string) (map[string]jsontext.Value, error) {
	req, err := BuildUaHostIDRequest(uaHostID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallRaw(ctx, budget, MethodUaGetUpdateAgentInfo, req, func(body []byte) error {
		var derr error
		out, derr = DecodeUaInfoOut(body)
		return derr
	})
	return out, err
}

func (c *Client) GetUpdateAgentsDisplayInfoForHost(ctx context.Context, budget *Budget, hostID string) ([]map[string]jsontext.Value, error) {
	req, err := BuildUaDisplayInfoForHostRequest(hostID)
	if err != nil {
		return nil, err
	}
	var out []map[string]jsontext.Value
	err = c.CallRaw(ctx, budget, MethodUaGetDisplayInfoForHost, req, func(body []byte) error {
		var derr error
		out, derr = DecodeUaDisplayInfoForHost(body)
		return derr
	})
	return out, err
}

func (c *Client) RegisterDmzGateway(ctx context.Context, budget *Budget, info map[string]any) error {
	req, err := BuildRegisterDmzGatewayRequest(info)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodUaRegisterDmzGateway, req)
}
