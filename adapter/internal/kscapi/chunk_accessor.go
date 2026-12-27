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
