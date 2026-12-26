package kscapi

import (
	"context"
	"encoding/json/jsontext"
)

func (c *Client) GetUsers(ctx context.Context, budget *Budget, userID, vserverID int) ([]W6UserInfo, error) {
	req, err := W6BuildGetUsers(userID, vserverID)
	if err != nil {
		return nil, err
	}
	var out []W6UserInfo
	err = c.CallEnvelope(ctx, budget, W6MethodSecPolicyGetUsers, req, func(env Envelope) error {
		var derr error
		out, derr = W6DecodeUsers(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) GetCurrentUser(ctx context.Context, budget *Budget) (W6CurrentUser, error) {
	var out W6CurrentUser
	err := c.CallRaw(ctx, budget, W6MethodSecPolicyGetCurrentUserId, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = W6DecodeCurrentUser(body)
		return derr
	})
	return out, err
}

func (c *Client) GetCurrentUserDetails(ctx context.Context, budget *Budget) (W6CurrentUserDetails, error) {
	var out W6CurrentUserDetails
	err := c.CallRaw(ctx, budget, W6MethodSecPolicyGetCurrentUserId2, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = W6DecodeCurrentUserDetails(body)
		return derr
	})
	return out, err
}

func (c *Client) GetCurrentUserTrusteeID(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, W6MethodSecPolicyGetCurrentUserTrusteeId, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) IsCurrentUserPasswordExpiring(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W6MethodSecPolicyIsCurrentUserPassExpiration, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) DeleteUser(ctx context.Context, budget *Budget, userID int) error {
	req, err := W6BuildDeleteUser(userID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicyDeleteUser, req)
}

func (c *Client) DeleteSecurityGroup(ctx context.Context, budget *Budget, grpID int, checkCurrentUserAce bool) error {
	req, err := W6BuildDeleteSecurityGroup(grpID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicy3DeleteSecurityGroup, req)
}

func (c *Client) GetRole(ctx context.Context, budget *Budget, roleID int, fields []string) (jsontext.Value, error) {
	req, err := W6BuildGetRole(roleID, fields)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, W6MethodHstAccessGetRole, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) DeleteRole(ctx context.Context, budget *Budget, roleID int, protection bool) error {
	req, err := W6BuildDeleteRole(roleID, protection)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodHstAccessDeleteRole, req)
}

func (c *Client) GetObjectAcl(ctx context.Context, budget *Budget, objID, objType int) (W6ObjectAcl, error) {
	req, err := W6BuildGetScObjectAcl(objID, objType)
	if err != nil {
		return W6ObjectAcl{}, err
	}
	var out W6ObjectAcl
	err = c.CallRaw(ctx, budget, W6MethodHstAccessGetScObjectAcl, req, func(body []byte) error {
		var derr error
		out, derr = W6DecodeObjectAcl(body)
		return derr
	})
	return out, err
}

func (c *Client) GetAccessibleFuncAreas(ctx context.Context, budget *Budget, groupID int, accessMask uint32, product, version string, invert bool) ([]string, error) {
	req, err := W6BuildGetAccessibleFuncAreas(groupID, accessMask, product, version, invert)
	if err != nil {
		return nil, err
	}
	var out []string
	err = c.CallRaw(ctx, budget, W6MethodHstAccessGetAccessibleFuncAreas, req, func(body []byte) error {
		var derr error
		out, derr = W6DecodeAccessibleFuncAreas(body)
		return derr
	})
	return out, err
}

func (c *Client) GetTotpRequiredForAll(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W6MethodTotpGlobalGet2FaRequiredForAll, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetTotpGlobalSettings(ctx context.Context, budget *Budget) (W6TotpGlobalConfig, error) {
	var out W6TotpGlobalConfig
	err := c.CallRaw(ctx, budget, W6MethodTotpGlobalGetSettings, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = W6DecodeTotpGlobalConfig(body)
		return derr
	})
	return out, err
}

func (c *Client) CanConfigure2Fa(ctx context.Context, budget *Budget) (W6TotpCapability, error) {
	var out W6TotpCapability
	err := c.CallRaw(ctx, budget, W6MethodTotpGlobalIfCanConfigure2Fa, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = W6DecodeTotpCapability(body)
		return derr
	})
	return out, err
}

func (c *Client) GetChildServers(ctx context.Context, budget *Budget, groupID int) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W6MethodSrvHierGetChildServers, W6BuildGetChildServers(groupID), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetServerInfo(ctx context.Context, budget *Budget, serverID int, fields []string) (jsontext.Value, error) {
	req, err := W6BuildGetServerInfo(serverID, fields)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, W6MethodSrvHierGetServerInfo, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) DeleteServer(ctx context.Context, budget *Budget, serverID int) error {
	req, err := W6BuildDelServer(serverID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSrvHierDelServer, req)
}

func (c *Client) GetVServers(ctx context.Context, budget *Budget, parentGroup int) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W6MethodVServersGetVServers, W6BuildGetVServers(parentGroup), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetVServerInfo(ctx context.Context, budget *Budget, vserverID int, fields []string) (jsontext.Value, error) {
	req, err := W6BuildGetVServerInfo(vserverID, fields)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, W6MethodVServersGetVServerInfo, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetVServerStatistic2(ctx context.Context, budget *Budget, vserverID, maxAgentInactivityDays int) (W6VServerStatistic, error) {
	req, err := W6BuildGetVServerStatistic2(vserverID, maxAgentInactivityDays)
	if err != nil {
		return W6VServerStatistic{}, err
	}
	var out W6VServerStatistic
	err = c.CallEnvelope(ctx, budget, W6MethodVServers2GetStatistic2, req, func(env Envelope) error {
		var derr error
		out, derr = W6DecodeVServerStatistic(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) DeleteVServer(ctx context.Context, budget *Budget, vserverID int) error {
	req, err := W6BuildDelVServer(vserverID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodVServersDelVServer, req)
}
