package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetWebSrvCustomPkgHttpFqdn(ctx context.Context, budget *Budget) (string, error) {
	var out string
	err := c.CallEnvelope(ctx, budget, MethodWebSrvGetCustomPkgHttpFqdn, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetRemoteWebServerHosts(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodWebSrvRemoteGetRemoteWebServerHosts, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) IWebSrvRemoteSettingsGetCertificateInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodWebSrvRemoteGetCertificateInfo, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) IWebSrvRemoteSettingsSetCustomCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodWebSrvRemoteSetCustomCertificate, serverEnsureMap(params))
}

func (c *Client) IWebSrvRemoteSettingsGetCustomPkgHttpFqdn(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodWebSrvRemoteGetCustomPkgHttpFqdn, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) IWebSrvRemoteSettingsSetCustomPkgHttpFqdn(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodWebSrvRemoteSetCustomPkgHttpFqdn, serverEnsureMap(params))
}

func (c *Client) IWebSrvRemoteSettingsIsHostWebServer(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodWebSrvRemoteIsHostWebServer, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) IWebSrvRemoteSettingsSetRemoteWebServerHosts(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodWebSrvRemoteSetRemoteWebServerHosts, serverEnsureMap(params))
}

func (c *Client) IWebSrvRemoteSettingsSetWebSrvRemoteSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodWebSrvRemoteSetSettings, serverEnsureMap(params))
}

func (c *Client) IWebSrvRemoteSettingsGetWebSrvRemoteSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodWebSrvRemoteGetSettings, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) IWebSrvSettingsGetCertificateInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodWebSrvGetCertificateInfo, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) IWebSrvSettingsSetCustomCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodWebSrvSetCustomCertificate, serverEnsureMap(params))
}

func (c *Client) IWebSrvSettingsSetCustomPkgHttpFqdn(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodWebSrvSetCustomPkgHttpFqdn, serverEnsureMap(params))
}
