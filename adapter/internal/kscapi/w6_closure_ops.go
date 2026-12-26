package kscapi

import (
	"context"
	"encoding/json/jsontext"
)

// --- HstAccessControl ACL ---

func (c *Client) ModifyScObjectAcl(ctx context.Context, budget *Budget, objID, objType int, aclParams map[string]any, checkCurrentUserAce bool) error {
	req, err := W6BuildModifyOrSetScObjectAcl(objID, objType, aclParams, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodHstAccessModifyScObjectAcl, req)
}

func (c *Client) ModifyScVServerAcl(ctx context.Context, budget *Budget, vserverID int, aclParams map[string]any, checkCurrentUserAce bool) error {
	req, err := W6BuildModifyOrSetScVServerAcl(vserverID, aclParams, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodHstAccessModifyScVServerAcl, req)
}

func (c *Client) SetScObjectAcl(ctx context.Context, budget *Budget, objID, objType int, aclParams map[string]any, checkCurrentUserAce bool) error {
	req, err := W6BuildModifyOrSetScObjectAcl(objID, objType, aclParams, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodHstAccessSetScObjectAcl, req)
}

func (c *Client) SetScVServerAcl(ctx context.Context, budget *Budget, vserverID int, aclParams map[string]any, checkCurrentUserAce bool) error {
	req, err := W6BuildModifyOrSetScVServerAcl(vserverID, aclParams, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodHstAccessSetScVServerAcl, req)
}

func (c *Client) GetScVServerAcl(ctx context.Context, budget *Budget, vserverID int) (W6ObjectAcl, error) {
	req, err := W6BuildGetScVServerAcl(vserverID)
	if err != nil {
		return W6ObjectAcl{}, err
	}
	var out W6ObjectAcl
	err = c.CallRaw(ctx, budget, W6MethodHstAccessGetScVServerAcl, req, func(body []byte) error {
		var derr error
		out, derr = W6DecodeObjectAcl(body)
		return derr
	})
	return out, err
}

func (c *Client) DeleteScObjectAcl(ctx context.Context, budget *Budget, objID, objType int, checkCurrentUserAce bool) error {
	req, err := W6BuildDeleteScObjectAcl(objID, objType, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodHstAccessDeleteScObjectAcl, req)
}

func (c *Client) DeleteScVServerAcl(ctx context.Context, budget *Budget, vserverID int, checkCurrentUserAce bool) error {
	req, err := W6BuildDeleteScVServerAcl(vserverID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodHstAccessDeleteScVServerAcl, req)
}

func (c *Client) GetVisualViewForAccessRights(ctx context.Context, budget *Budget, langCode string, objID, objType int) (jsontext.Value, error) {
	req, err := W6BuildGetVisualViewForAccessRights(langCode, objID, objType)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallRaw(ctx, budget, W6MethodHstAccessGetVisualView, req, func(body []byte) error {
		var derr error
		out, derr = W6DecodeVisualView(body)
		return derr
	})
	return out, err
}

func (c *Client) AccessCheckToAdmGroup(ctx context.Context, budget *Budget, groupID int, accessMask uint32, funcArea, product, version string) (bool, error) {
	req, err := W6BuildAccessCheckToAdmGroup(groupID, accessMask, funcArea, product, version)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, W6MethodHstAccessCheckToAdmGroup, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetFuncAreaMapping(ctx context.Context, budget *Budget, method string, product, version string) (jsontext.Value, error) {
	req, err := W6BuildFuncAreaMapping(product, version)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, method, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) AddRole(ctx context.Context, budget *Budget, roleData map[string]any) (int, error) {
	req, err := W6BuildAddRole(roleData)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, W6MethodHstAccessAddRole, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateRole(ctx context.Context, budget *Budget, roleID int, roleData map[string]any, protection bool) error {
	req, err := W6BuildUpdateRole(roleID, roleData, protection)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodHstAccessUpdateRole, req)
}

func (c *Client) FindRoles(ctx context.Context, budget *Budget, filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (W6AccessorHandle, error) {
	req, err := W6BuildFindRoles(filter, fieldsToReturn, fieldsToOrder, maxLifeTime)
	if err != nil {
		return W6AccessorHandle{}, err
	}
	var out W6AccessorHandle
	err = c.CallRaw(ctx, budget, W6MethodHstAccessFindRoles, req, func(body []byte) error {
		var derr error
		out, derr = W6DecodeAccessorHandle(body)
		return derr
	})
	return out, err
}

func (c *Client) GetTrustee(ctx context.Context, budget *Budget, trusteeID int, fields []string) (jsontext.Value, error) {
	req, err := W6BuildGetTrustee(trusteeID, fields)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, W6MethodHstAccessGetTrustee, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) FindTrustees(ctx context.Context, budget *Budget, filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (W6AccessorHandle, error) {
	req, err := W6BuildFindTrustees(filter, fieldsToReturn, fieldsToOrder, maxLifeTime)
	if err != nil {
		return W6AccessorHandle{}, err
	}
	var out W6AccessorHandle
	err = c.CallRaw(ctx, budget, W6MethodHstAccessFindTrustees, req, func(body []byte) error {
		var derr error
		out, derr = W6DecodeAccessorHandle(body)
		return derr
	})
	return out, err
}

func (c *Client) GetPolicyReadonlyNodes(ctx context.Context, budget *Budget, groupID int, product, version, sectionName string, policySection map[string]any) (jsontext.Value, error) {
	req, err := W6BuildGetPolicyReadonlyNodes(groupID, product, version, sectionName, policySection)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, W6MethodHstAccessGetPolicyReadonlyNodes, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetSettingsReadonlyNodes(ctx context.Context, budget *Budget, groupID int, product, version, sectionName string, settingsSection map[string]any) (jsontext.Value, error) {
	req, err := W6BuildGetSettingsReadonlyNodes(groupID, product, version, sectionName, settingsSection)
	if err != nil {
		return nil, err
	}
	var out jsontext.Value
	err = c.CallEnvelope(ctx, budget, W6MethodHstAccessGetSettingsReadonlyNodes, req, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) IsTaskTypeReadonly(ctx context.Context, budget *Budget, groupID int, product, version, taskTypeName string) (bool, error) {
	req, err := W6BuildIsTaskTypeReadonly(groupID, product, version, taskTypeName)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, W6MethodHstAccessIsTaskTypeReadonly, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) CheckEffectiveRights(ctx context.Context, budget *Budget, vserverID int, trusteeID int64, product, version string, accessRights map[string]any) (bool, error) {
	req, err := W6BuildCheckEffectiveRights(vserverID, trusteeID, product, version, accessRights)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, W6MethodHstAccessCheckEffectiveRights, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

// --- SecurityPolicy ---

func (c *Client) AddUser(ctx context.Context, budget *Budget, user W6UserCredentials) (int, error) {
	req, err := W6BuildAddUser(user)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, W6MethodSecPolicyAddUser, req, func(env Envelope) error {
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
	req, err := W6BuildUpdateUser(userID, user)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicyUpdateUser, req)
}

func (c *Client) ChangeUserPassword(ctx context.Context, budget *Budget, req W6PasswordChangeRequest) error {
	payload, err := W6BuildChangeUserPassword(req)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicyChangeUserPassword, payload)
}

func (c *Client) UpdateTrustee(ctx context.Context, budget *Budget, trusteeID int64, userData map[string]any) error {
	req, err := W6BuildUpdateTrustee(trusteeID, userData)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicyUpdateTrustee, req)
}

func (c *Client) SavePerUserData(ctx context.Context, budget *Budget, userData map[string]any) error {
	req, err := W6BuildSavePerUserData(userData)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicySavePerUserData, req)
}

func (c *Client) LoadPerUserData(ctx context.Context, budget *Budget) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, W6MethodSecPolicyLoadPerUserData, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) SavePerUserData2(ctx context.Context, budget *Budget, userID int, binUserID string, vserverID int, userData map[string]any) error {
	req, err := W6BuildSavePerUserData2(userID, binUserID, vserverID, userData)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicySavePerUserData2, req)
}

func (c *Client) LoadPerUserData2(ctx context.Context, budget *Budget, userID int, binUserID string, vserverID int) (map[string]jsontext.Value, error) {
	req, err := W6BuildLoadPerUserData2(userID, binUserID, vserverID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W6MethodSecPolicyLoadPerUserData2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

// --- SecurityPolicy3 ---

func (c *Client) AddSecurityGroup(ctx context.Context, budget *Budget, grpParams map[string]any, vserverID int) (int, error) {
	req, err := W6BuildAddSecurityGroup(grpParams, vserverID)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, W6MethodSecPolicy3AddSecurityGroup, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateSecurityGroup(ctx context.Context, budget *Budget, grpID int, grpParams map[string]any) error {
	req, err := W6BuildUpdateSecurityGroup(grpID, grpParams)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicy3UpdateSecurityGroup, req)
}

func (c *Client) AddUserIntoSecurityGroup(ctx context.Context, budget *Budget, userID, grpID int, checkCurrentUserAce bool) error {
	req, err := W6BuildUserSecurityGroupOp(userID, grpID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicy3AddUserIntoSecurityGroup, req)
}

func (c *Client) DeleteUserFromSecurityGroup(ctx context.Context, budget *Budget, userID, grpID int, checkCurrentUserAce bool) error {
	req, err := W6BuildUserSecurityGroupOp(userID, grpID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicy3DeleteUserFromSecurityGroup, req)
}

func (c *Client) MoveUserIntoOtherSecurityGroup(ctx context.Context, budget *Budget, userID, grpFrom, grpTo int, checkCurrentUserAce bool) error {
	req, err := W6BuildMoveUserSecurityGroup(userID, grpFrom, grpTo, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicy3MoveUserIntoOtherSecurityGroup, req)
}

func (c *Client) AddTrusteeIntoSecurityGroup(ctx context.Context, budget *Budget, trusteeID int64, grpID int, checkCurrentUserAce bool) error {
	req, err := W6BuildTrusteeSecurityGroupOp(trusteeID, grpID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicy3AddTrusteeIntoSecurityGroup, req)
}

func (c *Client) DeleteTrusteeFromSecurityGroup(ctx context.Context, budget *Budget, trusteeID int64, grpID int, checkCurrentUserAce bool) error {
	req, err := W6BuildTrusteeSecurityGroupOp(trusteeID, grpID, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicy3DeleteTrusteeFromSecurityGroup, req)
}

func (c *Client) MoveTrusteeIntoOtherSecurityGroup(ctx context.Context, budget *Budget, trusteeID int64, grpFrom, grpTo int, checkCurrentUserAce bool) error {
	req, err := W6BuildMoveTrusteeSecurityGroup(trusteeID, grpFrom, grpTo, checkCurrentUserAce)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicy3MoveTrusteeIntoOtherSecGroup, req)
}

func (c *Client) CloseUserConnections(ctx context.Context, budget *Budget, userID int) error {
	req, err := W6BuildCloseUserConnections(userID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSecPolicy3CloseUserConnections, req)
}

// --- TOTP ---

func (c *Client) Set2FaRequiredForAll(ctx context.Context, budget *Budget, required bool) error {
	return c.CallAck(ctx, budget, W6MethodTotpGlobalSet2FaRequiredForAll, W6BuildSet2FaRequiredForAll(required))
}

func (c *Client) SetTotpGlobalSettings(ctx context.Context, budget *Budget, cfg W6TotpGlobalConfig) error {
	return c.CallAck(ctx, budget, W6MethodTotpGlobalSetSettings, W6BuildSetTotpGlobalSettings(cfg))
}

func (c *Client) ClearUserSecret(ctx context.Context, budget *Budget, trusteeID int64) error {
	req, err := W6BuildTrusteeIDRequest(trusteeID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodTotpUserClearSecret, req)
}

func (c *Client) IfCanClearUser2FaSecret(ctx context.Context, budget *Budget, trusteeID int64) (bool, error) {
	req, err := W6BuildTrusteeIDRequest(trusteeID)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallRaw(ctx, budget, W6MethodTotpUserIfCanClear2FaSecret, req, func(body []byte) error {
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
	req, err := W6BuildAddUserToTotpRequrementExceptions(trusteeID, inExceptions)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodTotpUserAddToTotpRequrementExcep, req)
}

func (c *Client) IfEnabled2FaForUser(ctx context.Context, budget *Budget, trusteeID int64) (bool, error) {
	req, err := W6BuildTrusteeIDRequest(trusteeID)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, W6MethodTotpUserIfEnabled2FaForUser, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) Check2FaForUser(ctx context.Context, budget *Budget, req W6TotpCheckRequest) (bool, error) {
	payload, err := W6BuildCheck2FaForUser(req)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, W6MethodTotpUserCheck2FaForUser, payload, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) AddUserToSetupAllowedList(ctx context.Context, budget *Budget, trusteeID int64, add bool) error {
	req, err := W6BuildAddUserToSetupAllowedList(trusteeID, add)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodTotpUserAddToSetupAllowedList, req)
}

func (c *Client) ClearUserSecret2(ctx context.Context, budget *Budget, trusteeID int64, addToSetupAllowed bool) error {
	req, err := W6BuildClearUserSecret2(trusteeID, addToSetupAllowed)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodTotpUserClearSecret2, req)
}

// --- GroupSync ---

func (c *Client) GetGroupSyncInfo(ctx context.Context, budget *Budget, syncID int, fields []string) (map[string]jsontext.Value, error) {
	req, err := W6BuildGetSyncInfo(syncID, fields)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W6MethodGroupSyncGetInfo, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetGroupSyncHostsInfo(ctx context.Context, budget *Budget, syncID int, fieldsToReturn, fieldsToOrder []string, lifeTime int) (W6AccessorHandle, error) {
	req, err := W6BuildGetSyncHostsInfo(syncID, fieldsToReturn, fieldsToOrder, lifeTime)
	if err != nil {
		return W6AccessorHandle{}, err
	}
	var out W6AccessorHandle
	err = c.CallEnvelope(ctx, budget, W6MethodGroupSyncGetHostsInfo, req, func(env Envelope) error {
		acc, derr := DecodeW2StringRetValEnvelope(env)
		if derr != nil {
			return derr
		}
		out = W6AccessorHandle{Accessor: acc}
		return nil
	})
	return out, err
}

func (c *Client) GetGroupSyncDeliveryTime(ctx context.Context, budget *Budget, syncID int, hostID string) (int64, error) {
	req, err := W6BuildGetSyncDeliveryTime(syncID, hostID)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, W6MethodGroupSyncGetDeliveryTime, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64Envelope(env)
		return derr
	})
	return out, err
}

// --- ServerHierarchy ---

func (c *Client) RegisterServer(ctx context.Context, budget *Budget, req W6ServerRegistration) (int, error) {
	payload, err := W6BuildRegisterServer(req)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, W6MethodSrvHierRegisterServer, payload, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateServer(ctx context.Context, budget *Budget, serverID int, info map[string]any) error {
	req, err := W6BuildUpdateServer(serverID, info)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodSrvHierUpdateServer, req)
}

func (c *Client) FindSlaveServers(ctx context.Context, budget *Budget, filter string, fieldsToReturn, fieldsToOrder []string, params map[string]any, maxLifeTime int) (W6AccessorHandle, error) {
	req, err := W6BuildFindSlaveServers(filter, fieldsToReturn, fieldsToOrder, params, maxLifeTime)
	if err != nil {
		return W6AccessorHandle{}, err
	}
	var out W6AccessorHandle
	err = c.CallRaw(ctx, budget, W6MethodSrvHierFindSlaveServers, req, func(body []byte) error {
		var derr error
		out, derr = W6DecodeSlaveServersHandle(body)
		return derr
	})
	return out, err
}

// --- VServers ---

func (c *Client) AddVServerInfo(ctx context.Context, budget *Budget, displayName string, parentGroup int) (int, error) {
	req, err := W6BuildAddVServerInfo(displayName, parentGroup)
	if err != nil {
		return 0, err
	}
	var out int
	err = c.CallEnvelope(ctx, budget, W6MethodVServersAddVServerInfo, req, func(env Envelope) error {
		v, derr := DecodeInt64Envelope(env)
		if derr != nil {
			return derr
		}
		out = int(v)
		return nil
	})
	return out, err
}

func (c *Client) UpdateVServerInfo(ctx context.Context, budget *Budget, vserverID int, info map[string]any) error {
	req, err := W6BuildUpdateVServerInfo(vserverID, info)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodVServersUpdateVServerInfo, req)
}

func (c *Client) MoveVServer(ctx context.Context, budget *Budget, vserverID, newParentGroup int) error {
	req, err := W6BuildMoveVServer(vserverID, newParentGroup)
	if err != nil {
		return err
	}
	// MoveVServer policy is rawDecode; use CallRaw with no-op decoder via envelope check.
	return c.CallRaw(ctx, budget, W6MethodVServersMoveVServer, req, func(body []byte) error {
		_, derr := DecodeEnvelope(body)
		return derr
	})
}

func (c *Client) SetVServerPermissions(ctx context.Context, budget *Budget, vserverID int, permissions map[string]any, protection bool) error {
	req, err := W6BuildSetVServerPermissions(vserverID, permissions, protection)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodVServersSetPermissions, req)
}

func (c *Client) GetVServerPermissions(ctx context.Context, budget *Budget, vserverID int) (map[string]jsontext.Value, error) {
	req, err := W6BuildGetVServerPermissions(vserverID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W6MethodVServersGetPermissions, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) RecallCertAndCloseConnections(ctx context.Context, budget *Budget, vserverID int) error {
	req, err := W6BuildRecallCertAndCloseConnections(vserverID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W6MethodVServersRecallCertAndClose, req)
}

func (c *Client) GetVServerStatistic(ctx context.Context, budget *Budget, vserverID int) (W6VServerStatistic, error) {
	req, err := W6BuildGetVServerStatistic(vserverID)
	if err != nil {
		return W6VServerStatistic{}, err
	}
	var out W6VServerStatistic
	err = c.CallEnvelope(ctx, budget, W6MethodVServers2GetStatistic, req, func(env Envelope) error {
		var derr error
		out, derr = W6DecodeVServerStatistic(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) GetFuncAreaMappingToPolicies(ctx context.Context, budget *Budget, product, version string) (jsontext.Value, error) {
	return c.GetFuncAreaMapping(ctx, budget, W6MethodHstAccessGetMapFuncAreaToPolicies, product, version)
}

func (c *Client) GetFuncAreaMappingToSettings(ctx context.Context, budget *Budget, product, version string) (jsontext.Value, error) {
	return c.GetFuncAreaMapping(ctx, budget, W6MethodHstAccessGetMapFuncAreaToSettings, product, version)
}

func (c *Client) GetFuncAreaMappingToTasks(ctx context.Context, budget *Budget, product, version string) (jsontext.Value, error) {
	return c.GetFuncAreaMapping(ctx, budget, W6MethodHstAccessGetMapFuncAreaToTasks, product, version)
}

func (c *Client) GetFuncAreaMappingToReports(ctx context.Context, budget *Budget, product, version string) (jsontext.Value, error) {
	return c.GetFuncAreaMapping(ctx, budget, W6MethodHstAccessGetMapFuncAreaToReports, product, version)
}
