package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetUsers(ctx context.Context, budget *Budget, userID, vserverID int) ([]UserInfo, error) {
	req, err := BuildGetUsers(userID, vserverID)
	if err != nil {
		return nil, err
	}
	var out []UserInfo
	err = c.CallEnvelope(ctx, budget, MethodSecPolicyGetUsers, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeUsers(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) GetCurrentUser(ctx context.Context, budget *Budget) (CurrentUser, error) {
	var out CurrentUser
	err := c.CallRaw(ctx, budget, MethodSecPolicyGetCurrentUserId, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeCurrentUser(body)
		return derr
	})
	return out, err
}

func (c *Client) GetCurrentUserDetails(ctx context.Context, budget *Budget) (CurrentUserDetails, error) {
	var out CurrentUserDetails
	err := c.CallRaw(ctx, budget, MethodSecPolicyGetCurrentUserId2, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeCurrentUserDetails(body)
		return derr
	})
	return out, err
}

func (c *Client) GetCurrentUserTrusteeID(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, MethodSecPolicyGetCurrentUserTrusteeId, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) IsCurrentUserPasswordExpiring(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodSecPolicyIsCurrentUserPassExpiration, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) DeleteUser(ctx context.Context, budget *Budget, userID int) error {
	req, err := BuildDeleteUser(userID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicyDeleteUser, req)
}

func (c *Client) AddUser(ctx context.Context, budget *Budget, user UserCredentials) (int, error) {
	req, err := BuildAddUser(user)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, MethodSecPolicyAddUser, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateUser(ctx context.Context, budget *Budget, userID int, user map[string]any) error {
	req, err := BuildUpdateUser(userID, user)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicyUpdateUser, req)
}

func (c *Client) ChangeUserPassword(ctx context.Context, budget *Budget, req PasswordChangeRequest) error {
	payload, err := BuildChangeUserPassword(req)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicyChangeUserPassword, payload)
}

func (c *Client) UpdateTrustee(ctx context.Context, budget *Budget, trusteeID int64, userData map[string]any) error {
	req, err := BuildUpdateTrustee(trusteeID, userData)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicyUpdateTrustee, req)
}

func (c *Client) SavePerUserData(ctx context.Context, budget *Budget, userData map[string]any) error {
	req, err := BuildSavePerUserData(userData)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicySavePerUserData, req)
}

func (c *Client) LoadPerUserData(ctx context.Context, budget *Budget) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodSecPolicyLoadPerUserData, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) SavePerUserData2(ctx context.Context, budget *Budget, userID int, binUserID string, vserverID int, userData map[string]any) error {
	req, err := BuildSavePerUserData2(userID, binUserID, vserverID, userData)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodSecPolicySavePerUserData2, req)
}

func (c *Client) LoadPerUserData2(ctx context.Context, budget *Budget, userID int, binUserID string, vserverID int) (map[string]jsontext.Value, error) {
	req, err := BuildLoadPerUserData2(userID, binUserID, vserverID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodSecPolicyLoadPerUserData2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}
