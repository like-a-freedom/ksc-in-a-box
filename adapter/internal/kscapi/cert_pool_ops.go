package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) CertPoolCtrlGetCertificateInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodCertPoolGetCertificateInfo, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) CertPoolCtrlSetCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodCertPoolSetCertificate, serverEnsureMap(params))
}

func (c *Client) CertPoolCtrl2GetCertificateInfoDetails(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodCertPool2GetCertificateInfoDetails, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}
