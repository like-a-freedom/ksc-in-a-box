package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) IOsMdmCertOpenCanInstallCertificate(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodIOsMdmCanInstallCertificate, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) IOsMdmCertOpenGenerateReserveServerCertificate(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodIOsMdmGenerateReserveServerCert, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}
