package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetOAuth2Clients(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodOAuth2GetClients, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetOAuth2ResServers(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodOAuth2GetResServers, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) OAuth2UpdateClients(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2UpdateClients, serverEnsureMap(params))
}

func (c *Client) OAuth2DeleteClients(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2DeleteClients, serverEnsureMap(params))
}

func (c *Client) OAuth2GetNewClients(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodOAuth2GetNewClients, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) OAuth2ApproveNewClients(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2ApproveNewClients, serverEnsureMap(params))
}

func (c *Client) OAuth2DeclineNewClients(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2DeclineNewClients, serverEnsureMap(params))
}

func (c *Client) OAuth2GetClientsToRegistration(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodOAuth2GetClientsToRegistration, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) OAuth2ConfirmClientsRegistration(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2ConfirmClientsRegistration, serverEnsureMap(params))
}

func (c *Client) OAuth2DeclineClientsRegistration(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2DeclineClientsRegistration, serverEnsureMap(params))
}

func (c *Client) OAuth2UpdateResServers(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2UpdateResServers, serverEnsureMap(params))
}

func (c *Client) OAuth2DeleteResServers(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2DeleteResServers, serverEnsureMap(params))
}

func (c *Client) OAuth2GetNewResServers(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodOAuth2GetNewResServers, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) OAuth2ApproveNewResServers(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2ApproveNewResServers, serverEnsureMap(params))
}

func (c *Client) OAuth2DeclineNewResServers(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2DeclineNewResServers, serverEnsureMap(params))
}

func (c *Client) OAuth2GetResServersToRegistration(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodOAuth2GetResServersToRegistration, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) OAuth2ConfirmResServersRegistration(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2ConfirmResServersRegistration, serverEnsureMap(params))
}

func (c *Client) OAuth2DeclineResServersRegistration(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodOAuth2DeclineResServersRegistration, serverEnsureMap(params))
}
