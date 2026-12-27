package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (a *Access) ListUsers(ctx context.Context, userID, vserverID int) ([]kscapi.UserInfo, error) {
	var out []kscapi.UserInfo
	err := a.client.runExtOp(ctx, OpListUsers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetUsers(ctx, b, userID, vserverID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list users", err)
	}
	return out, nil
}

func (a *Access) CurrentUser(ctx context.Context) (kscapi.CurrentUser, error) {
	var out kscapi.CurrentUser
	err := a.client.runExtOp(ctx, OpGetCurrentUser, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetCurrentUser(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.CurrentUser{}, upstreamError("could not get current user", err)
	}
	return out, nil
}

func (a *Access) CurrentUserDetails(ctx context.Context) (kscapi.CurrentUserDetails, error) {
	var out kscapi.CurrentUserDetails
	err := a.client.runExtOp(ctx, OpGetCurrentUserDetails, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetCurrentUserDetails(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.CurrentUserDetails{}, upstreamError("could not get current user details", err)
	}
	return out, nil
}

func (a *Access) CurrentUserTrusteeID(ctx context.Context) (int64, error) {
	var out int64
	err := a.client.runExtOp(ctx, OpGetCurrentUserTrusteeID, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetCurrentUserTrusteeID(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get current user trustee ID", err)
	}
	return out, nil
}

func (a *Access) IsCurrentUserPasswordExpiring(ctx context.Context) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpIsCurrentUserPwdExpire, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.IsCurrentUserPasswordExpiring(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check current user password expiration", err)
	}
	return out, nil
}

func (a *Access) DeleteUser(ctx context.Context, userID int) error {
	return a.client.runExtOp(ctx, OpDeleteUser, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteUser(ctx, b, userID)
	})
}

func (a *Access) DeleteSecurityGroup(ctx context.Context, grpID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpDeleteSecurityGroup, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteSecurityGroup(ctx, b, grpID, checkCurrentUserAce)
	})
}

func (a *Access) GetRole(ctx context.Context, roleID int, fields []string) (any, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpGetRole, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetRole(ctx, b, roleID, fields)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get role", err)
	}
	return decodeRawValue(out)
}

func (a *Access) DeleteRole(ctx context.Context, roleID int, protection bool) error {
	return a.client.runExtOp(ctx, OpDeleteRole, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteRole(ctx, b, roleID, protection)
	})
}

func (a *Access) GetObjectAcl(ctx context.Context, objID, objType int) (kscapi.ObjectAcl, error) {
	var out kscapi.ObjectAcl
	err := a.client.runExtOp(ctx, OpGetObjectAcl, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetObjectAcl(ctx, b, objID, objType)
		return rerr
	})
	if err != nil {
		return kscapi.ObjectAcl{}, upstreamError("could not get object ACL", err)
	}
	return out, nil
}

func (a *Access) AccessibleFuncAreas(ctx context.Context, groupID int, accessMask uint32, product, version string, invert bool) ([]string, error) {
	var out []string
	err := a.client.runExtOp(ctx, OpGetAccessibleFuncAreas, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetAccessibleFuncAreas(ctx, b, groupID, accessMask, product, version, invert)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list accessible functional areas", err)
	}
	return out, nil
}

func (a *Access) TotpRequiredForAll(ctx context.Context) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpGetTotpRequiredForAll, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetTotpRequiredForAll(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not get global TOTP requirement", err)
	}
	return out, nil
}

func (a *Access) TotpGlobalSettings(ctx context.Context) (kscapi.TotpGlobalConfig, error) {
	var out kscapi.TotpGlobalConfig
	err := a.client.runExtOp(ctx, OpGetTotpGlobalSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetTotpGlobalSettings(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.TotpGlobalConfig{}, upstreamError("could not get TOTP global settings", err)
	}
	return out, nil
}

func (a *Access) CanConfigure2Fa(ctx context.Context) (kscapi.TotpCapability, error) {
	var out kscapi.TotpCapability
	err := a.client.runExtOp(ctx, OpCanConfigure2Fa, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.CanConfigure2Fa(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.TotpCapability{}, upstreamError("could not check 2FA configuration capability", err)
	}
	return out, nil
}

// --- W6 Topology ---

func (a *Access) ModifyScObjectAcl(ctx context.Context, objID, objType int, aclParams map[string]any, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpHstAccessControlModifyScObjectAcl, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.ModifyScObjectAcl(ctx, b, objID, objType, aclParams, checkCurrentUserAce)
	})
}

func (a *Access) ModifyScVServerAcl(ctx context.Context, vserverID int, aclParams map[string]any, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpHstAccessControlModifyScVServerAcl, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.ModifyScVServerAcl(ctx, b, vserverID, aclParams, checkCurrentUserAce)
	})
}

func (a *Access) SetScObjectAcl(ctx context.Context, objID, objType int, aclParams map[string]any, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpHstAccessControlSetScObjectAcl, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.SetScObjectAcl(ctx, b, objID, objType, aclParams, checkCurrentUserAce)
	})
}

func (a *Access) SetScVServerAcl(ctx context.Context, vserverID int, aclParams map[string]any, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpHstAccessControlSetScVServerAcl, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.SetScVServerAcl(ctx, b, vserverID, aclParams, checkCurrentUserAce)
	})
}

func (a *Access) GetScVServerAcl(ctx context.Context, vserverID int) (ObjectAcl, error) {
	var out ObjectAcl
	err := a.client.runExtOp(ctx, OpHstAccessControlGetScVServerAcl, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetScVServerAcl(ctx, b, vserverID)
		return rerr
	})
	if err != nil {
		return ObjectAcl{}, upstreamError("could not complete GetScVServerAcl", err)
	}
	return out, nil
}

func (a *Access) DeleteScObjectAcl(ctx context.Context, objID, objType int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpHstAccessControlDeleteScObjectAcl, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteScObjectAcl(ctx, b, objID, objType, checkCurrentUserAce)
	})
}

func (a *Access) DeleteScVServerAcl(ctx context.Context, vserverID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpHstAccessControlDeleteScVServerAcl, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteScVServerAcl(ctx, b, vserverID, checkCurrentUserAce)
	})
}

func (a *Access) GetVisualViewForAccessRights(ctx context.Context, langCode string, objID, objType int) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpHstAccessControlGetVisualViewForAccessRights, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetVisualViewForAccessRights(ctx, b, langCode, objID, objType)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetVisualViewForAccessRights", err)
	}
	return out, nil
}

func (a *Access) AccessCheckToAdmGroup(ctx context.Context, groupID int, accessMask uint32, funcArea, product, version string) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpHstAccessControlAccessCheckToAdmGroup, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.AccessCheckToAdmGroup(ctx, b, groupID, accessMask, funcArea, product, version)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete AccessCheckToAdmGroup", err)
	}
	return out, nil
}

func (a *Access) AddRole(ctx context.Context, roleData map[string]any) (int, error) {
	var out int
	err := a.client.runExtOp(ctx, OpHstAccessControlAddRole, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.AddRole(ctx, b, roleData)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete AddRole", err)
	}
	return out, nil
}

func (a *Access) UpdateRole(ctx context.Context, roleID int, roleData map[string]any, protection bool) error {
	return a.client.runExtOp(ctx, OpHstAccessControlUpdateRole, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.UpdateRole(ctx, b, roleID, roleData, protection)
	})
}

func (a *Access) FindRoles(ctx context.Context, filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (AccessorHandle, error) {
	var out AccessorHandle
	err := a.client.runExtOp(ctx, OpHstAccessControlFindRoles, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FindRoles(ctx, b, filter, fieldsToReturn, fieldsToOrder, maxLifeTime)
		return rerr
	})
	if err != nil {
		return AccessorHandle{}, upstreamError("could not complete FindRoles", err)
	}
	return out, nil
}

func (a *Access) GetTrustee(ctx context.Context, trusteeID int, fields []string) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpHstAccessControlGetTrustee, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetTrustee(ctx, b, trusteeID, fields)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetTrustee", err)
	}
	return out, nil
}

func (a *Access) FindTrustees(ctx context.Context, filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (AccessorHandle, error) {
	var out AccessorHandle
	err := a.client.runExtOp(ctx, OpHstAccessControlFindTrustees, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FindTrustees(ctx, b, filter, fieldsToReturn, fieldsToOrder, maxLifeTime)
		return rerr
	})
	if err != nil {
		return AccessorHandle{}, upstreamError("could not complete FindTrustees", err)
	}
	return out, nil
}

func (a *Access) GetPolicyReadonlyNodes(ctx context.Context, groupID int, product, version, sectionName string, policySection map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpHstAccessControlGetPolicyReadonlyNodes, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetPolicyReadonlyNodes(ctx, b, groupID, product, version, sectionName, policySection)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetPolicyReadonlyNodes", err)
	}
	return out, nil
}

func (a *Access) GetSettingsReadonlyNodes(ctx context.Context, groupID int, product, version, sectionName string, settingsSection map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpHstAccessControlGetSettingsReadonlyNodes, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetSettingsReadonlyNodes(ctx, b, groupID, product, version, sectionName, settingsSection)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetSettingsReadonlyNodes", err)
	}
	return out, nil
}

func (a *Access) IsTaskTypeReadonly(ctx context.Context, groupID int, product, version, taskTypeName string) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpHstAccessControlIsTaskTypeReadonly, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.IsTaskTypeReadonly(ctx, b, groupID, product, version, taskTypeName)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete IsTaskTypeReadonly", err)
	}
	return out, nil
}

func (a *Access) CheckEffectiveRights(ctx context.Context, vserverID int, trusteeID int64, product, version string, accessRights map[string]any) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpHstAccessControlCheckEffectiveRights, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.CheckEffectiveRights(ctx, b, vserverID, trusteeID, product, version, accessRights)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete CheckEffectiveRights", err)
	}
	return out, nil
}

func (a *Access) AddUser(ctx context.Context, user UserCredentials) (int, error) {
	var out int
	err := a.client.runExtOp(ctx, OpSecurityPolicyAddUser, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.AddUser(ctx, b, user)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete AddUser", err)
	}
	return out, nil
}

func (a *Access) UpdateUser(ctx context.Context, userID int, user map[string]any) error {
	return a.client.runExtOp(ctx, OpSecurityPolicyUpdateUser, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.UpdateUser(ctx, b, userID, user)
	})
}

func (a *Access) ChangeUserPassword(ctx context.Context, req PasswordChangeRequest) error {
	return a.client.runExtOp(ctx, OpSecurityPolicyChangeUserPassword, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.ChangeUserPassword(ctx, b, req)
	})
}

func (a *Access) UpdateTrustee(ctx context.Context, trusteeID int64, userData map[string]any) error {
	return a.client.runExtOp(ctx, OpSecurityPolicyUpdateTrustee, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.UpdateTrustee(ctx, b, trusteeID, userData)
	})
}

func (a *Access) SavePerUserData(ctx context.Context, userData map[string]any) error {
	return a.client.runExtOp(ctx, OpSecurityPolicySavePerUserData, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.SavePerUserData(ctx, b, userData)
	})
}

func (a *Access) LoadPerUserData(ctx context.Context) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := a.client.runExtOp(ctx, OpSecurityPolicyLoadPerUserData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.LoadPerUserData(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete LoadPerUserData", err)
	}
	return out, nil
}

func (a *Access) SavePerUserData2(ctx context.Context, userID int, binUserID string, vserverID int, userData map[string]any) error {
	return a.client.runExtOp(ctx, OpSecurityPolicySavePerUserData2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.SavePerUserData2(ctx, b, userID, binUserID, vserverID, userData)
	})
}

func (a *Access) LoadPerUserData2(ctx context.Context, userID int, binUserID string, vserverID int) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := a.client.runExtOp(ctx, OpSecurityPolicyLoadPerUserData2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.LoadPerUserData2(ctx, b, userID, binUserID, vserverID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete LoadPerUserData2", err)
	}
	return out, nil
}

func (a *Access) AddSecurityGroup(ctx context.Context, grpParams map[string]any, vserverID int) (int, error) {
	var out int
	err := a.client.runExtOp(ctx, OpSecurityPolicy3AddSecurityGroup, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.AddSecurityGroup(ctx, b, grpParams, vserverID)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete AddSecurityGroup", err)
	}
	return out, nil
}

func (a *Access) UpdateSecurityGroup(ctx context.Context, grpID int, grpParams map[string]any) error {
	return a.client.runExtOp(ctx, OpSecurityPolicy3UpdateSecurityGroup, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.UpdateSecurityGroup(ctx, b, grpID, grpParams)
	})
}

func (a *Access) AddUserIntoSecurityGroup(ctx context.Context, userID, grpID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpSecurityPolicy3AddUserIntoSecurityGroup, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AddUserIntoSecurityGroup(ctx, b, userID, grpID, checkCurrentUserAce)
	})
}

func (a *Access) DeleteUserFromSecurityGroup(ctx context.Context, userID, grpID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpSecurityPolicy3DeleteUserFromSecurityGroup, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteUserFromSecurityGroup(ctx, b, userID, grpID, checkCurrentUserAce)
	})
}

func (a *Access) MoveUserIntoOtherSecurityGroup(ctx context.Context, userID, grpFrom, grpTo int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpSecurityPolicy3MoveUserIntoOtherSecurityGroup, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.MoveUserIntoOtherSecurityGroup(ctx, b, userID, grpFrom, grpTo, checkCurrentUserAce)
	})
}

func (a *Access) AddTrusteeIntoSecurityGroup(ctx context.Context, trusteeID int64, grpID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpSecurityPolicy3AddTrusteeIntoSecurityGroup, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AddTrusteeIntoSecurityGroup(ctx, b, trusteeID, grpID, checkCurrentUserAce)
	})
}

func (a *Access) DeleteTrusteeFromSecurityGroup(ctx context.Context, trusteeID int64, grpID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpSecurityPolicy3DeleteTrusteeFromSecurityGroup, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteTrusteeFromSecurityGroup(ctx, b, trusteeID, grpID, checkCurrentUserAce)
	})
}

func (a *Access) MoveTrusteeIntoOtherSecurityGroup(ctx context.Context, trusteeID int64, grpFrom, grpTo int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpSecurityPolicy3MoveTrusteeIntoOtherSecurityGroup, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.MoveTrusteeIntoOtherSecurityGroup(ctx, b, trusteeID, grpFrom, grpTo, checkCurrentUserAce)
	})
}

func (a *Access) CloseUserConnections(ctx context.Context, userID int) error {
	return a.client.runExtOp(ctx, OpSecurityPolicy3CloseUserConnections, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.CloseUserConnections(ctx, b, userID)
	})
}

func (a *Access) Set2FaRequiredForAll(ctx context.Context, required bool) error {
	return a.client.runExtOp(ctx, OpTotpGlobalSettingsSet2FaRequiredForAll, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.Set2FaRequiredForAll(ctx, b, required)
	})
}

func (a *Access) SetTotpGlobalSettings(ctx context.Context, cfg TotpGlobalConfig) error {
	return a.client.runExtOp(ctx, OpTotpGlobalSettingsSetTotpGlobalSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.SetTotpGlobalSettings(ctx, b, cfg)
	})
}

func (a *Access) ClearUserSecret(ctx context.Context, trusteeID int64) error {
	return a.client.runExtOp(ctx, OpTotpUserSettingsClearUserSecret, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.ClearUserSecret(ctx, b, trusteeID)
	})
}

func (a *Access) IfCanClearUser2FaSecret(ctx context.Context, trusteeID int64) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpTotpUserSettingsIfCanClearUser2FaSecret, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.IfCanClearUser2FaSecret(ctx, b, trusteeID)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete IfCanClearUser2FaSecret", err)
	}
	return out, nil
}

func (a *Access) AddUserToTotpRequrementExceptions(ctx context.Context, trusteeID int64, inExceptions bool) error {
	return a.client.runExtOp(ctx, OpTotpUserSettingsAddUserToTotpRequrementExceptions, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AddUserToTotpRequrementExceptions(ctx, b, trusteeID, inExceptions)
	})
}

func (a *Access) IfEnabled2FaForUser(ctx context.Context, trusteeID int64) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpTotpUserSettingsIfEnabled2FaForUser, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.IfEnabled2FaForUser(ctx, b, trusteeID)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete IfEnabled2FaForUser", err)
	}
	return out, nil
}

func (a *Access) Check2FaForUser(ctx context.Context, req TotpCheckRequest) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpTotpUserSettingsCheck2FaForUser, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.Check2FaForUser(ctx, b, req)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete Check2FaForUser", err)
	}
	return out, nil
}

func (a *Access) AddUserToSetupAllowedList(ctx context.Context, trusteeID int64, add bool) error {
	return a.client.runExtOp(ctx, OpTotpUserSettingsAddUserToSetupAllowedList, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AddUserToSetupAllowedList(ctx, b, trusteeID, add)
	})
}

func (a *Access) ClearUserSecret2(ctx context.Context, trusteeID int64, addToSetupAllowed bool) error {
	return a.client.runExtOp(ctx, OpTotpUserSettingsClearUserSecret2, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.ClearUserSecret2(ctx, b, trusteeID, addToSetupAllowed)
	})
}

func (a *Access) GetFuncAreaMappingToPolicies(ctx context.Context, product, version string) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpHstAccessControlGetMappingFuncAreaToPolicies, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetFuncAreaMappingToPolicies(ctx, b, product, version)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read functional area mapping", err)
	}
	return out, nil
}

func (a *Access) GetFuncAreaMappingToSettings(ctx context.Context, product, version string) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpHstAccessControlGetMappingFuncAreaToSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetFuncAreaMappingToSettings(ctx, b, product, version)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read functional area mapping", err)
	}
	return out, nil
}

func (a *Access) GetFuncAreaMappingToTasks(ctx context.Context, product, version string) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpHstAccessControlGetMappingFuncAreaToTasks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetFuncAreaMappingToTasks(ctx, b, product, version)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read functional area mapping", err)
	}
	return out, nil
}

func (a *Access) GetFuncAreaMappingToReports(ctx context.Context, product, version string) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpHstAccessControlGetMappingFuncAreaToReports, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetFuncAreaMappingToReports(ctx, b, product, version)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read functional area mapping", err)
	}
	return out, nil
}
