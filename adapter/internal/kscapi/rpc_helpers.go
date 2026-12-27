package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

import ()

func ensureMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func (c *Client) callEnvelopeParams(ctx context.Context, budget *Budget, method string, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, method, ensureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) callRawParams(ctx context.Context, budget *Budget, method string, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, method, ensureMap(params), func(body []byte) error {
		if len(body) == 0 {
			return ErrMalformedResponse
		}
		out = jsontext.Value(body)
		return nil
	})
	return out, err
}

// HostGroup remainder ops (generic params maps; wire keys verified/documented).
