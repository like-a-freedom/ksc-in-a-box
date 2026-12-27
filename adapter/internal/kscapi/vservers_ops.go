package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetVServers(ctx context.Context, budget *Budget, parentGroup int) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodVServersGetVServers, BuildGetVServers(parentGroup), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetVServerInfo(ctx context.Context, budget *Budget, vserverID int, fields []string) (jsontext.Value, error) {
	req, err := BuildGetVServerInfo(vserverID, fields)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodVServersGetVServerInfo, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetVServerStatistic2(ctx context.Context, budget *Budget, vserverID, maxAgentInactivityDays int) (VServerStatistic, error) {
	req, err := BuildGetVServerStatistic2(vserverID, maxAgentInactivityDays)
	if err != nil {
		return VServerStatistic{}, err
	}
	var out VServerStatistic
	err = c.CallEnvelope(ctx, budget, MethodVServers2GetStatistic2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeVServerStatistic(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) DeleteVServer(ctx context.Context, budget *Budget, vserverID int) error {
	req, err := BuildDelVServer(vserverID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVServersDelVServer, req)
}

func (c *Client) AddVServerInfo(ctx context.Context, budget *Budget, displayName string, parentGroup int) (int, error) {
	req, err := BuildAddVServerInfo(displayName, parentGroup)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodVServersAddVServerInfo, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateVServerInfo(ctx context.Context, budget *Budget, vserverID int, info map[string]any) error {
	req, err := BuildUpdateVServerInfo(vserverID, info)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVServersUpdateVServerInfo, req)
}

func (c *Client) MoveVServer(ctx context.Context, budget *Budget, vserverID, newParentGroup int) error {
	req, err := BuildMoveVServer(vserverID, newParentGroup)
	if err != nil {
		return err
	}
	// MoveVServer policy is rawDecode; use CallRaw with no-op decoder via envelope check.
	return c.CallRaw(ctx, budget, MethodVServersMoveVServer, req, func(body []byte) error {
		_, derr := DecodeEnvelope(body)
		return derr
	})
}

func (c *Client) SetVServerPermissions(ctx context.Context, budget *Budget, vserverID int, permissions map[string]any, protection bool) error {
	req, err := BuildSetVServerPermissions(vserverID, permissions, protection)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVServersSetPermissions, req)
}

func (c *Client) GetVServerPermissions(ctx context.Context, budget *Budget, vserverID int) (map[string]jsontext.Value, error) {
	req, err := BuildGetVServerPermissions(vserverID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodVServersGetPermissions, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) RecallCertAndCloseConnections(ctx context.Context, budget *Budget, vserverID int) error {
	req, err := BuildRecallCertAndCloseConnections(vserverID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVServersRecallCertAndClose, req)
}

func (c *Client) GetVServerStatistic(ctx context.Context, budget *Budget, vserverID int) (VServerStatistic, error) {
	req, err := BuildGetVServerStatistic(vserverID)
	if err != nil {
		return VServerStatistic{}, err
	}
	var out VServerStatistic
	err = c.CallEnvelope(ctx, budget, MethodVServers2GetStatistic, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeVServerStatistic(env.PxgRetVal)
		return derr
	})
	return out, err
}
