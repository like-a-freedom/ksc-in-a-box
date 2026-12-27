package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetGroupSyncInfo(ctx context.Context, budget *Budget, syncID int, fields []string) (map[string]jsontext.Value, error) {
	req, err := BuildGetSyncInfo(syncID, fields)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodGroupSyncGetInfo, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetGroupSyncHostsInfo(ctx context.Context, budget *Budget, syncID int, fieldsToReturn, fieldsToOrder []string, lifeTime int) (AccessorHandle, error) {
	req, err := BuildGetSyncHostsInfo(syncID, fieldsToReturn, fieldsToOrder, lifeTime)
	if err != nil {
		return AccessorHandle{}, err
	}
	var out AccessorHandle
	err = c.CallEnvelope(ctx, budget, MethodGroupSyncGetHostsInfo, req, func(env Envelope) error {
		acc, derr := DecodeStringRetValEnvelope(env)
		if derr != nil {
			return derr
		}
		out = AccessorHandle{Accessor: acc}
		return nil
	})
	return out, err
}

func (c *Client) GetGroupSyncDeliveryTime(ctx context.Context, budget *Budget, syncID int, hostID string) (int64, error) {
	req, err := BuildGetSyncDeliveryTime(syncID, hostID)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodGroupSyncGetDeliveryTime, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64Envelope(env)
		return derr
	})
	return out, err
}
