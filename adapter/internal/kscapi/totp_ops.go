package kscapi

import "context"

func (c *Client) GetTotpRequiredForAll(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodTotpGlobalGet2FaRequiredForAll, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetTotpGlobalSettings(ctx context.Context, budget *Budget) (TotpGlobalConfig, error) {
	var out TotpGlobalConfig
	err := c.CallRaw(ctx, budget, MethodTotpGlobalGetSettings, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeTotpGlobalConfig(body)
		return derr
	})
	return out, err
}

func (c *Client) CanConfigure2Fa(ctx context.Context, budget *Budget) (TotpCapability, error) {
	var out TotpCapability
	err := c.CallRaw(ctx, budget, MethodTotpGlobalIfCanConfigure2Fa, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeTotpCapability(body)
		return derr
	})
	return out, err
}

func (c *Client) Set2FaRequiredForAll(ctx context.Context, budget *Budget, required bool) error {
	return c.CallAck(ctx, budget, MethodTotpGlobalSet2FaRequiredForAll, BuildSet2FaRequiredForAll(required))
}

func (c *Client) SetTotpGlobalSettings(ctx context.Context, budget *Budget, cfg TotpGlobalConfig) error {
	return c.CallAck(ctx, budget, MethodTotpGlobalSetSettings, BuildSetTotpGlobalSettings(cfg))
}

func (c *Client) ClearUserSecret(ctx context.Context, budget *Budget, trusteeID int64) error {
	req, err := BuildTrusteeIDRequest(trusteeID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTotpUserClearSecret, req)
}

func (c *Client) IfCanClearUser2FaSecret(ctx context.Context, budget *Budget, trusteeID int64) (bool, error) {
	req, err := BuildTrusteeIDRequest(trusteeID)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallRaw(ctx, budget, MethodTotpUserIfCanClear2FaSecret, req, func(body []byte) error {
		env, derr := DecodeEnvelope(body)
		if derr != nil {
			return derr
		}
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddUserToTotpRequrementExceptions(ctx context.Context, budget *Budget, trusteeID int64, inExceptions bool) error {
	req, err := BuildAddUserToTotpRequrementExceptions(trusteeID, inExceptions)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTotpUserAddToTotpRequrementExcep, req)
}

func (c *Client) IfEnabled2FaForUser(ctx context.Context, budget *Budget, trusteeID int64) (bool, error) {
	req, err := BuildTrusteeIDRequest(trusteeID)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, MethodTotpUserIfEnabled2FaForUser, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) Check2FaForUser(ctx context.Context, budget *Budget, req TotpCheckRequest) (bool, error) {
	payload, err := BuildCheck2FaForUser(req)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, MethodTotpUserCheck2FaForUser, payload, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddUserToSetupAllowedList(ctx context.Context, budget *Budget, trusteeID int64, add bool) error {
	req, err := BuildAddUserToSetupAllowedList(trusteeID, add)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTotpUserAddToSetupAllowedList, req)
}

func (c *Client) ClearUserSecret2(ctx context.Context, budget *Budget, trusteeID int64, addToSetupAllowed bool) error {
	req, err := BuildClearUserSecret2(trusteeID, addToSetupAllowed)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodTotpUserClearSecret2, req)
}
