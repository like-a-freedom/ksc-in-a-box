package kscapi

import (
	"context"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// CallEnvelope invokes an allowlisted KSC OpenAPI v1.0 method and decodes its
// Envelope (supporting standard PxgRetVal and allowNull policies).
func (c *Client) CallEnvelope(ctx context.Context, budget *Budget, method string, payload any, decode func(Envelope) error) error {
	ctx, trace := telemetry.Operation(ctx)
	_, err := c.call(ctx, budget, trace.ID, rpcRequest{
		method:  method,
		payload: payload,
		decode:  decode,
	})
	return err
}

// CallRaw invokes an allowlisted KSC OpenAPI v1.0 method whose response carries
// top-level out-parameters instead of (or in addition to) PxgRetVal.
func (c *Client) CallRaw(ctx context.Context, budget *Budget, method string, payload any, decodeRaw func([]byte) error) error {
	ctx, trace := telemetry.Operation(ctx)
	_, err := c.call(ctx, budget, trace.ID, rpcRequest{
		method:    method,
		payload:   payload,
		decodeRaw: decodeRaw,
	})
	return err
}

// CallAck invokes an allowlisted KSC OpenAPI v1.0 method that returns an empty
// acknowledgement object ({}).
func (c *Client) CallAck(ctx context.Context, budget *Budget, method string, payload any) error {
	ctx, trace := telemetry.Operation(ctx)
	_, err := c.call(ctx, budget, trace.ID, rpcRequest{
		method:  method,
		payload: payload,
	})
	return err
}
