package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) ServerTransportSettingsIsFeatureActive(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspIsFeatureActive, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) ServerTransportSettingsIsFeatureActiveEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspIsFeatureActiveEx, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) ServerTransportSettingsSetFeatureActive(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSrvTrspSetFeatureActive, serverEnsureMap(params))
}

func (c *Client) ServerTransportSettingsSetFeatureActiveEx(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSrvTrspSetFeatureActiveEx, serverEnsureMap(params))
}

func (c *Client) ServerTransportSettingsSetFeatureSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSrvTrspSetFeatureSettings, serverEnsureMap(params))
}

func (c *Client) ServerTransportSettingsSetFeatureSettingsEx(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSrvTrspSetFeatureSettingsEx, serverEnsureMap(params))
}

func (c *Client) ServerTransportSettingsGetFeatureSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspGetFeatureSettings, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) ServerTransportSettingsGetFeatureSettingsEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspGetFeatureSettingsEx, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) ServerTransportSettingsGetCustomSrvCertificateInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspGetCustomSrvCertInfo, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) ServerTransportSettingsGetCustomSrvCertificateInfoEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspGetCustomSrvCertInfoEx, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) ServerTransportSettingsSetCustomSrvCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSrvTrspSetCustomSrvCert, serverEnsureMap(params))
}

func (c *Client) ServerTransportSettingsSetCustomSrvCertificateEx(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSrvTrspSetCustomSrvCertEx, serverEnsureMap(params))
}

func (c *Client) ServerTransportSettingsCheckDefaultCertificateExists(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspCheckDefaultCertExists, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) ServerTransportSettingsSetOrCreateDefaultCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSrvTrspSetOrCreateDefaultCert, serverEnsureMap(params))
}

func (c *Client) ServerTransportSettingsGetDefaultConnectionSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspGetDefaultConnectionSettings, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) ServerTransportSettingsGetCurrentConnectionSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspGetCurrentConnectionSettings, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) ServerTransportSettingsGetCurrentConnectionSettingsEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspGetCurrentConnectionSettingsEx, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) ServerTransportSettingsResetDefaultReserveCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSrvTrspResetDefaultReserveCert, serverEnsureMap(params))
}

func (c *Client) ServerTransportSettingsResetCstmReserveCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSrvTrspResetCustomReserveCert, serverEnsureMap(params))
}

func (c *Client) ServerTransportSettingsResetCstmReserveCertificateEx(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodSrvTrspResetCustomReserveCertEx, serverEnsureMap(params))
}
