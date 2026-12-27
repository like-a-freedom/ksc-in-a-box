package kscapi

import (
	"context"
	"encoding/json/jsontext"
)

func (c *Client) GetChildServers(ctx context.Context, budget *Budget, groupID int) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvHierGetChildServers, BuildGetChildServers(groupID), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetServerInfo(ctx context.Context, budget *Budget, serverID int, fields []string) (jsontext.Value, error) {
	req, err := BuildGetServerInfo(serverID, fields)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodSrvHierGetServerInfo, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) DeleteServer(ctx context.Context, budget *Budget, serverID int) error {
	req, err := BuildDelServer(serverID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSrvHierDelServer, req)
}

func (c *Client) RegisterServer(ctx context.Context, budget *Budget, req ServerRegistration) (int, error) {
	payload, err := BuildRegisterServer(req)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodSrvHierRegisterServer, payload, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateServer(ctx context.Context, budget *Budget, serverID int, info map[string]any) error {
	req, err := BuildUpdateServer(serverID, info)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSrvHierUpdateServer, req)
}

func (c *Client) FindSlaveServers(ctx context.Context, budget *Budget, filter string, fieldsToReturn, fieldsToOrder []string, params map[string]any, maxLifeTime int) (AccessorHandle, error) {
	req, err := BuildFindSlaveServers(filter, fieldsToReturn, fieldsToOrder, params, maxLifeTime)
	if err != nil {
		return AccessorHandle{}, err
	}
	var out AccessorHandle
	err = c.CallRaw(ctx, budget, MethodSrvHierFindSlaveServers, req, func(body []byte) error {
		var derr error
		out, derr = DecodeSlaveServersHandle(body)
		return derr
	})
	return out, err
}
