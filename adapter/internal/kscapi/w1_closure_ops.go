package kscapi

import (
	"context"
	"errors"
)

// readFullAccessor runs an iterator-creating call whose accessor handle is
// returned in PxgRetVal (ScanDiapasons.GetDiapasons, AdHosts.GetChildOUs,
// AdHosts.GetChildComputers), drains its ChunkAccessor result in bounded
// chunks and always releases the accessor. If creation was attempted but the
// handle cannot be proven, the session is retired instead of leaking an
// unconfirmed accessor.
func readFullAccessor[T any](c *Client, ctx context.Context, budget *Budget, traceID [16]byte, method string, payload any, rowsLimit int, decodeChunk func(Envelope, int) ([]T, error)) (result []T, cleanupErr error, err error) {
	if rowsLimit <= 0 {
		rowsLimit = 1000
	}
	defer func() {
		if transportAuthKind(err) == AuthSessionExpired {
			c.discardSession()
		}
	}()
	var accessor string
	var unconfirmed bool
	rpc, callErr := c.call(ctx, budget, traceID, rpcRequest{method: method, payload: payload, decode: func(env Envelope) error {
		acc, present, isNull, derr := decodeAttribute[string](env.PxgRetVal)
		if derr != nil || isNull || (present && acc == "") {
			return ErrMalformedResponse
		}
		accessor = acc
		return nil
	}})
	if callErr != nil {
		if acc, ok, _, decodeErr := decodeAttribute[string](rpc.envelope.PxgRetVal); decodeErr == nil && ok && acc != "" {
			accessor = acc
		}
		var failure *TransportError
		if rpc.attempted && accessor == "" && errors.As(callErr, &failure) && failure.PxgError == nil &&
			(failure.HTTPStatus == 0 || failure.HTTPStatus == 200 || failure.HTTPStatus >= 500) {
			unconfirmed = true
		}
	}
	if accessor != "" {
		defer func() { cleanupErr = c.releaseAccessor(ctx, budget, traceID, accessor) }()
	} else if unconfirmed {
		cleanupCtx, cancel := c.cleanupContext(ctx)
		defer cancel()
		closeErr := c.endSession(cleanupCtx, budget, traceID, c.sessionID, true)
		c.discardSession()
		cleanupErr = errors.Join(ErrUnconfirmedAccessor, closeErr)
	}
	if callErr != nil {
		return nil, cleanupErr, callErr
	}
	if accessor == "" {
		return []T{}, cleanupErr, nil
	}
	count := 0
	_, countErr := c.doRPC(ctx, budget, traceID, rpcRequest{
		method: MethodGetItemsCount, sessionID: c.sessionID, phase: "request", replayUnsafe: true,
		payload: map[string]any{"strAccessor": accessor},
		decode: func(env Envelope) error {
			v, present, _, derr := DecodePxgInt64(env.PxgRetVal)
			if derr != nil || !present || v < 0 || v > 2147483647 {
				return ErrMalformedResponse
			}
			count = int(v)
			return nil
		},
	})
	if countErr != nil {
		return nil, cleanupErr, countErr
	}
	limit := min(count, rowsLimit)
	result = make([]T, 0, limit)
	for len(result) < limit {
		want := min(limit-len(result), 100)
		var rows []T
		_, chunkErr := c.doRPC(ctx, budget, traceID, rpcRequest{
			method: MethodGetItemsChunk, sessionID: c.sessionID, phase: "request", replayUnsafe: true,
			payload: map[string]any{"strAccessor": accessor, "nStart": len(result), "nCount": want},
			decode: func(env Envelope) error {
				var derr error
				rows, derr = decodeChunk(env, want)
				return derr
			},
		})
		if chunkErr != nil {
			return result, cleanupErr, chunkErr
		}
		if len(rows) == 0 {
			break
		}
		result = append(result, rows...)
	}
	return result, cleanupErr, nil
}

// --- HostMoveRules mutations ---

func (c *Client) UpdateHostMoveRule(ctx context.Context, budget *Budget, ruleID int, in HostMoveRuleInput) error {
	req, err := BuildHostMoveUpdateRuleRequest(ruleID, in)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostMoveUpdateRule, req)
}

func (c *Client) UpdateHostMoveRules(ctx context.Context, budget *Budget, rules []HostMoveRuleInput) error {
	req, err := BuildHostMoveUpdateRulesRequest(rules)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostMoveUpdateRules, req)
}

func (c *Client) SetHostMoveRulesOrder(ctx context.Context, budget *Budget, ruleIDs []int) error {
	req, err := BuildHostMoveSetRulesOrderRequest(ruleIDs)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodHostMoveSetRulesOrder, req)
}

// --- ScanDiapasons ---

func (c *Client) ListScanDiapasons(ctx context.Context, budget *Budget, traceID [16]byte, fields []string) ([]ScanDiapason, error) {
	if len(fields) == 0 {
		fields = DefaultDiapasonFields
	}
	req, err := BuildScanGetDiapasonsRequest(fields, 60)
	if err != nil {
		return nil, err
	}
	rows, _, err := readFullAccessor(c, ctx, budget, traceID, MethodScanGetDiapasons, req, 1000, DecodeScanDiapasonChunk)
	return rows, err
}

func (c *Client) UpdateScanDiapason(ctx context.Context, budget *Budget, id int, in ScanDiapasonInput) (ScanDiapasonWriteResult, error) {
	req, err := BuildScanUpdateDiapasonRequest(id, in)
	if err != nil {
		return ScanDiapasonWriteResult{}, err
	}
	var out ScanDiapasonWriteResult
	err = c.CallRaw(ctx, budget, MethodScanUpdateDiapason, req, func(body []byte) error {
		var derr error
		out, derr = DecodeUpdateDiapasonResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) NotifyDpnsTask(ctx context.Context, budget *Budget) error {
	return c.CallAck(ctx, budget, MethodScanNotifyDpnsTask, BuildScanNotifyDpnsTaskRequest())
}

// --- NlaDefinedNetworks mutations ---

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

// --- SubnetMasks ---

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

// --- AdHosts iterator reads and OU mutations ---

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

// --- W1 closure batch B: tag rules, custom params mutations ---

func (c *Client) CancelTagRuleAction(ctx context.Context, budget *Budget, actionGUID string) error {
	req, err := BuildTagRuleCancelActionRequest(actionGUID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTagRuleCancelAction, req)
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
