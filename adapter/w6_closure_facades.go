package kscapiadapter

import (
	"context"
	"encoding/json/jsontext"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (a *Access) ModifyScObjectAcl(ctx context.Context, objID, objType int, aclParams map[string]any, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6HstAccessControlModifyScObjectAcl, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.ModifyScObjectAcl(ctx, b, objID, objType, aclParams, checkCurrentUserAce)
	})
}

func (a *Access) ModifyScVServerAcl(ctx context.Context, vserverID int, aclParams map[string]any, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6HstAccessControlModifyScVServerAcl, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.ModifyScVServerAcl(ctx, b, vserverID, aclParams, checkCurrentUserAce)
	})
}

func (a *Access) SetScObjectAcl(ctx context.Context, objID, objType int, aclParams map[string]any, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6HstAccessControlSetScObjectAcl, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.SetScObjectAcl(ctx, b, objID, objType, aclParams, checkCurrentUserAce)
	})
}

func (a *Access) SetScVServerAcl(ctx context.Context, vserverID int, aclParams map[string]any, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6HstAccessControlSetScVServerAcl, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.SetScVServerAcl(ctx, b, vserverID, aclParams, checkCurrentUserAce)
	})
}

func (a *Access) GetScVServerAcl(ctx context.Context, vserverID int) (W6ObjectAcl, error) {
	var out W6ObjectAcl
	err := a.client.runExtOp(ctx, OpW6HstAccessControlGetScVServerAcl, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetScVServerAcl(ctx, b, vserverID)
		return rerr
	})
	if err != nil {
		return W6ObjectAcl{}, upstreamError("could not complete GetScVServerAcl", err)
	}
	return out, nil
}

func (a *Access) DeleteScObjectAcl(ctx context.Context, objID, objType int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6HstAccessControlDeleteScObjectAcl, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteScObjectAcl(ctx, b, objID, objType, checkCurrentUserAce)
	})
}

func (a *Access) DeleteScVServerAcl(ctx context.Context, vserverID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6HstAccessControlDeleteScVServerAcl, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteScVServerAcl(ctx, b, vserverID, checkCurrentUserAce)
	})
}

func (a *Access) GetVisualViewForAccessRights(ctx context.Context, langCode string, objID, objType int) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW6HstAccessControlGetVisualViewForAccessRights, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := a.client.runExtOp(ctx, OpW6HstAccessControlAccessCheckToAdmGroup, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := a.client.runExtOp(ctx, OpW6HstAccessControlAddRole, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return a.client.runExtOp(ctx, OpW6HstAccessControlUpdateRole, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.UpdateRole(ctx, b, roleID, roleData, protection)
	})
}

func (a *Access) FindRoles(ctx context.Context, filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (W6AccessorHandle, error) {
	var out W6AccessorHandle
	err := a.client.runExtOp(ctx, OpW6HstAccessControlFindRoles, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FindRoles(ctx, b, filter, fieldsToReturn, fieldsToOrder, maxLifeTime)
		return rerr
	})
	if err != nil {
		return W6AccessorHandle{}, upstreamError("could not complete FindRoles", err)
	}
	return out, nil
}

func (a *Access) GetTrustee(ctx context.Context, trusteeID int, fields []string) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW6HstAccessControlGetTrustee, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetTrustee(ctx, b, trusteeID, fields)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetTrustee", err)
	}
	return out, nil
}

func (a *Access) FindTrustees(ctx context.Context, filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (W6AccessorHandle, error) {
	var out W6AccessorHandle
	err := a.client.runExtOp(ctx, OpW6HstAccessControlFindTrustees, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FindTrustees(ctx, b, filter, fieldsToReturn, fieldsToOrder, maxLifeTime)
		return rerr
	})
	if err != nil {
		return W6AccessorHandle{}, upstreamError("could not complete FindTrustees", err)
	}
	return out, nil
}

func (a *Access) GetPolicyReadonlyNodes(ctx context.Context, groupID int, product, version, sectionName string, policySection map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW6HstAccessControlGetPolicyReadonlyNodes, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := a.client.runExtOp(ctx, OpW6HstAccessControlGetSettingsReadonlyNodes, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := a.client.runExtOp(ctx, OpW6HstAccessControlIsTaskTypeReadonly, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := a.client.runExtOp(ctx, OpW6HstAccessControlCheckEffectiveRights, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.CheckEffectiveRights(ctx, b, vserverID, trusteeID, product, version, accessRights)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete CheckEffectiveRights", err)
	}
	return out, nil
}

func (a *Access) AddUser(ctx context.Context, user W6UserCredentials) (int, error) {
	var out int
	err := a.client.runExtOp(ctx, OpW6SecurityPolicyAddUser, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return a.client.runExtOp(ctx, OpW6SecurityPolicyUpdateUser, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.UpdateUser(ctx, b, userID, user)
	})
}

func (a *Access) ChangeUserPassword(ctx context.Context, req W6PasswordChangeRequest) error {
	return a.client.runExtOp(ctx, OpW6SecurityPolicyChangeUserPassword, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.ChangeUserPassword(ctx, b, req)
	})
}

func (a *Access) UpdateTrustee(ctx context.Context, trusteeID int64, userData map[string]any) error {
	return a.client.runExtOp(ctx, OpW6SecurityPolicyUpdateTrustee, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.UpdateTrustee(ctx, b, trusteeID, userData)
	})
}

func (a *Access) SavePerUserData(ctx context.Context, userData map[string]any) error {
	return a.client.runExtOp(ctx, OpW6SecurityPolicySavePerUserData, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.SavePerUserData(ctx, b, userData)
	})
}

func (a *Access) LoadPerUserData(ctx context.Context) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := a.client.runExtOp(ctx, OpW6SecurityPolicyLoadPerUserData, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return a.client.runExtOp(ctx, OpW6SecurityPolicySavePerUserData2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.SavePerUserData2(ctx, b, userID, binUserID, vserverID, userData)
	})
}

func (a *Access) LoadPerUserData2(ctx context.Context, userID int, binUserID string, vserverID int) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := a.client.runExtOp(ctx, OpW6SecurityPolicyLoadPerUserData2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := a.client.runExtOp(ctx, OpW6SecurityPolicy3AddSecurityGroup, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return a.client.runExtOp(ctx, OpW6SecurityPolicy3UpdateSecurityGroup, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.UpdateSecurityGroup(ctx, b, grpID, grpParams)
	})
}

func (a *Access) AddUserIntoSecurityGroup(ctx context.Context, userID, grpID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6SecurityPolicy3AddUserIntoSecurityGroup, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AddUserIntoSecurityGroup(ctx, b, userID, grpID, checkCurrentUserAce)
	})
}

func (a *Access) DeleteUserFromSecurityGroup(ctx context.Context, userID, grpID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6SecurityPolicy3DeleteUserFromSecurityGroup, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteUserFromSecurityGroup(ctx, b, userID, grpID, checkCurrentUserAce)
	})
}

func (a *Access) MoveUserIntoOtherSecurityGroup(ctx context.Context, userID, grpFrom, grpTo int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6SecurityPolicy3MoveUserIntoOtherSecurityGroup, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.MoveUserIntoOtherSecurityGroup(ctx, b, userID, grpFrom, grpTo, checkCurrentUserAce)
	})
}

func (a *Access) AddTrusteeIntoSecurityGroup(ctx context.Context, trusteeID int64, grpID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6SecurityPolicy3AddTrusteeIntoSecurityGroup, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AddTrusteeIntoSecurityGroup(ctx, b, trusteeID, grpID, checkCurrentUserAce)
	})
}

func (a *Access) DeleteTrusteeFromSecurityGroup(ctx context.Context, trusteeID int64, grpID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6SecurityPolicy3DeleteTrusteeFromSecurityGroup, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteTrusteeFromSecurityGroup(ctx, b, trusteeID, grpID, checkCurrentUserAce)
	})
}

func (a *Access) MoveTrusteeIntoOtherSecurityGroup(ctx context.Context, trusteeID int64, grpFrom, grpTo int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpW6SecurityPolicy3MoveTrusteeIntoOtherSecurityGroup, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.MoveTrusteeIntoOtherSecurityGroup(ctx, b, trusteeID, grpFrom, grpTo, checkCurrentUserAce)
	})
}

func (a *Access) CloseUserConnections(ctx context.Context, userID int) error {
	return a.client.runExtOp(ctx, OpW6SecurityPolicy3CloseUserConnections, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.CloseUserConnections(ctx, b, userID)
	})
}

func (a *Access) Set2FaRequiredForAll(ctx context.Context, required bool) error {
	return a.client.runExtOp(ctx, OpW6TotpGlobalSettingsSet2FaRequiredForAll, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.Set2FaRequiredForAll(ctx, b, required)
	})
}

func (a *Access) SetTotpGlobalSettings(ctx context.Context, cfg W6TotpGlobalConfig) error {
	return a.client.runExtOp(ctx, OpW6TotpGlobalSettingsSetTotpGlobalSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.SetTotpGlobalSettings(ctx, b, cfg)
	})
}

func (a *Access) ClearUserSecret(ctx context.Context, trusteeID int64) error {
	return a.client.runExtOp(ctx, OpW6TotpUserSettingsClearUserSecret, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.ClearUserSecret(ctx, b, trusteeID)
	})
}

func (a *Access) IfCanClearUser2FaSecret(ctx context.Context, trusteeID int64) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpW6TotpUserSettingsIfCanClearUser2FaSecret, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return a.client.runExtOp(ctx, OpW6TotpUserSettingsAddUserToTotpRequrementExceptions, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AddUserToTotpRequrementExceptions(ctx, b, trusteeID, inExceptions)
	})
}

func (a *Access) IfEnabled2FaForUser(ctx context.Context, trusteeID int64) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpW6TotpUserSettingsIfEnabled2FaForUser, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.IfEnabled2FaForUser(ctx, b, trusteeID)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete IfEnabled2FaForUser", err)
	}
	return out, nil
}

func (a *Access) Check2FaForUser(ctx context.Context, req W6TotpCheckRequest) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpW6TotpUserSettingsCheck2FaForUser, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return a.client.runExtOp(ctx, OpW6TotpUserSettingsAddUserToSetupAllowedList, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AddUserToSetupAllowedList(ctx, b, trusteeID, add)
	})
}

func (a *Access) ClearUserSecret2(ctx context.Context, trusteeID int64, addToSetupAllowed bool) error {
	return a.client.runExtOp(ctx, OpW6TotpUserSettingsClearUserSecret2, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.ClearUserSecret2(ctx, b, trusteeID, addToSetupAllowed)
	})
}

func (t *Topology) GetGroupSyncInfo(ctx context.Context, syncID int, fields []string) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := t.client.runExtOp(ctx, OpW6GroupSyncGetSyncInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetGroupSyncInfo(ctx, b, syncID, fields)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetGroupSyncInfo", err)
	}
	return out, nil
}

func (t *Topology) GetGroupSyncHostsInfo(ctx context.Context, syncID int, fieldsToReturn, fieldsToOrder []string, lifeTime int) (W6AccessorHandle, error) {
	var out W6AccessorHandle
	err := t.client.runExtOp(ctx, OpW6GroupSyncGetSyncHostsInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetGroupSyncHostsInfo(ctx, b, syncID, fieldsToReturn, fieldsToOrder, lifeTime)
		return rerr
	})
	if err != nil {
		return W6AccessorHandle{}, upstreamError("could not complete GetGroupSyncHostsInfo", err)
	}
	return out, nil
}

func (t *Topology) GetGroupSyncDeliveryTime(ctx context.Context, syncID int, hostID string) (int64, error) {
	var out int64
	err := t.client.runExtOp(ctx, OpW6GroupSyncGetSyncDeliveryTime, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetGroupSyncDeliveryTime(ctx, b, syncID, hostID)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete GetGroupSyncDeliveryTime", err)
	}
	return out, nil
}

func (t *Topology) RegisterServer(ctx context.Context, req W6ServerRegistration) (int, error) {
	var out int
	err := t.client.runExtOp(ctx, OpW6ServerHierarchyRegisterServer, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.RegisterServer(ctx, b, req)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete RegisterServer", err)
	}
	return out, nil
}

func (t *Topology) UpdateServer(ctx context.Context, serverID int, info map[string]any) error {
	return t.client.runExtOp(ctx, OpW6ServerHierarchyUpdateServer, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.UpdateServer(ctx, b, serverID, info)
	})
}

func (t *Topology) FindSlaveServers(ctx context.Context, filter string, fieldsToReturn, fieldsToOrder []string, params map[string]any, maxLifeTime int) (W6AccessorHandle, error) {
	var out W6AccessorHandle
	err := t.client.runExtOp(ctx, OpW6ServerHierarchyFindSlaveServers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.FindSlaveServers(ctx, b, filter, fieldsToReturn, fieldsToOrder, params, maxLifeTime)
		return rerr
	})
	if err != nil {
		return W6AccessorHandle{}, upstreamError("could not complete FindSlaveServers", err)
	}
	return out, nil
}

func (t *Topology) AddVServerInfo(ctx context.Context, displayName string, parentGroup int) (int, error) {
	var out int
	err := t.client.runExtOp(ctx, OpW6VServersAddVServerInfo, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.AddVServerInfo(ctx, b, displayName, parentGroup)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete AddVServerInfo", err)
	}
	return out, nil
}

func (t *Topology) UpdateVServerInfo(ctx context.Context, vserverID int, info map[string]any) error {
	return t.client.runExtOp(ctx, OpW6VServersUpdateVServerInfo, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.UpdateVServerInfo(ctx, b, vserverID, info)
	})
}

func (t *Topology) MoveVServer(ctx context.Context, vserverID, newParentGroup int) error {
	return t.client.runExtOp(ctx, OpW6VServersMoveVServer, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.MoveVServer(ctx, b, vserverID, newParentGroup)
	})
}

func (t *Topology) SetVServerPermissions(ctx context.Context, vserverID int, permissions map[string]any, protection bool) error {
	return t.client.runExtOp(ctx, OpW6VServersSetPermissions, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.SetVServerPermissions(ctx, b, vserverID, permissions, protection)
	})
}

func (t *Topology) GetVServerPermissions(ctx context.Context, vserverID int) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := t.client.runExtOp(ctx, OpW6VServersGetPermissions, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetVServerPermissions(ctx, b, vserverID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetVServerPermissions", err)
	}
	return out, nil
}

func (t *Topology) RecallCertAndCloseConnections(ctx context.Context, vserverID int) error {
	return t.client.runExtOp(ctx, OpW6VServersRecallCertAndCloseConnections, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.RecallCertAndCloseConnections(ctx, b, vserverID)
	})
}

func (t *Topology) GetVServerStatistic(ctx context.Context, vserverID int) (W6VServerStatistic, error) {
	var out W6VServerStatistic
	err := t.client.runExtOp(ctx, OpW6VServers2GetVServerStatistic, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetVServerStatistic(ctx, b, vserverID)
		return rerr
	})
	if err != nil {
		return W6VServerStatistic{}, upstreamError("could not complete GetVServerStatistic", err)
	}
	return out, nil
}

func (a *Access) GetFuncAreaMappingToPolicies(ctx context.Context, product, version string) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW6HstAccessControlGetMappingFuncAreaToPolicies, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := a.client.runExtOp(ctx, OpW6HstAccessControlGetMappingFuncAreaToSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := a.client.runExtOp(ctx, OpW6HstAccessControlGetMappingFuncAreaToTasks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := a.client.runExtOp(ctx, OpW6HstAccessControlGetMappingFuncAreaToReports, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetFuncAreaMappingToReports(ctx, b, product, version)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read functional area mapping", err)
	}
	return out, nil
}
