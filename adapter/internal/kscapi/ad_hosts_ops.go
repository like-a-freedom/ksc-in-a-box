package kscapi

import (
	"context"
)

func (c *Client) GetAdOU(ctx context.Context, budget *Budget, idOU int, fields []string) (AdOU, error) {
	req, err := BuildAdHostsGetOURequest(idOU, fields)
	if err != nil {
		return AdOU{}, err
	}
	var out AdOU
	err = c.CallEnvelope(ctx, budget, MethodAdHostsGetOU, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeAdOU(env)
		return derr
	})
	return out, err
}

func (c *Client) GetAdChildComputer(ctx context.Context, budget *Budget, idAdHost int, fields []string) (AdComputer, error) {
	req, err := BuildAdHostsGetChildComputerRequest(idAdHost, fields)
	if err != nil {
		return AdComputer{}, err
	}
	var out AdComputer
	err = c.CallEnvelope(ctx, budget, MethodAdHostsGetChildComputer, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeAdComputer(env)
		return derr
	})
	return out, err
}

func (c *Client) ListAdChildOUs(ctx context.Context, budget *Budget, traceID [16]byte, idOU int, fields []string) ([]AdOU, error) {
	if len(fields) == 0 {
		fields = DefaultAdChildOUFields
	}
	req, err := BuildAdHostsGetChildOUsRequest(idOU, fields, 60)
	if err != nil {
		return nil, err
	}
	rows, _, err := readFullAccessor(c, ctx, budget, traceID, MethodAdHostsGetChildOUs, req, 1000, DecodeAdOUChunk)
	return rows, err
}

func (c *Client) ListAdChildComputers(ctx context.Context, budget *Budget, traceID [16]byte, idOU int, fields []string) ([]AdComputer, error) {
	if len(fields) == 0 {
		fields = DefaultAdChildOUFields
	}
	req, err := BuildAdHostsGetChildComputersRequest(idOU, fields, 60)
	if err != nil {
		return nil, err
	}
	rows, _, err := readFullAccessor(c, ctx, budget, traceID, MethodAdHostsGetChildComputers, req, 1000, DecodeAdComputerChunk)
	return rows, err
}

func (c *Client) FindAdGroups(ctx context.Context, budget *Budget, traceID [16]byte, fields []string, order []AdGroupOrderField, adHostID *int) ([]AdGroup, error) {
	if len(fields) == 0 {
		fields = DefaultAdGroupFields
	}
	req, err := BuildAdHostsFindAdGroupsRequest(fields, order, adHostID, 60)
	if err != nil {
		return nil, err
	}
	var accessor string
	var count int
	err = c.CallRaw(ctx, budget, MethodAdHostsFindAdGroups, req, func(body []byte) error {
		it, derr := DecodeAdGroupIterator(body)
		if derr != nil {
			return derr
		}
		accessor = it.Accessor
		count = it.Count
		return nil
	})
	if err != nil {
		return nil, err
	}
	defer func() { _ = c.releaseAccessor(ctx, budget, traceID, accessor) }()
	limit := min(count, 1000)
	out := make([]AdGroup, 0, limit)
	for len(out) < limit {
		want := min(limit-len(out), 100)
		var rows []AdGroup
		_, chunkErr := c.doRPC(ctx, budget, traceID, rpcRequest{
			method: MethodGetItemsChunk, sessionID: c.sessionID, phase: "request", replayUnsafe: true,
			payload: map[string]any{"strAccessor": accessor, "nStart": len(out), "nCount": want},
			decode: func(env Envelope) error {
				var derr error
				rows, derr = DecodeAdGroupChunk(env, want)
				return derr
			},
		})
		if chunkErr != nil {
			return out, chunkErr
		}
		if len(rows) == 0 {
			break
		}
		out = append(out, rows...)
	}
	return out, nil
}

func (c *Client) UpdateAdOU(ctx context.Context, budget *Budget, idOU int, enableAdScan int) error {
	req, err := BuildAdHostsUpdateOURequest(idOU, enableAdScan)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodAdHostsUpdateOU, req)
}

func (c *Client) AddAdOU(ctx context.Context, budget *Budget, objectGUID, parentGUID string) error {
	req, err := BuildAdHostsAddOURequest(objectGUID, parentGUID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodAdHostsAddOU, req)
}

func (c *Client) RemoveAdOU(ctx context.Context, budget *Budget, objectGUID string) error {
	req, err := BuildAdHostsRemoveOURequest(objectGUID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodAdHostsRemoveOU, req)
}

// GetAdChildComputerNative reads one AD computer by host ID (AdHosts.GetChildComputer).
func (c *Client) GetAdChildComputerNative(ctx context.Context, budget *Budget, idAdHost int, fields []string) (AdComputer, error) {
	if len(fields) == 0 {
		fields = DefaultAdChildOUFields
	}
	req, err := BuildAdHostsGetChildComputerRequest(idAdHost, fields)
	if err != nil {
		return AdComputer{}, err
	}
	var out AdComputer
	err = c.CallEnvelope(ctx, budget, MethodAdHostsGetChildComputer, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeAdComputer(env)
		return derr
	})
	return out, err
}
