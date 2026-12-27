package kscapiadapter

// Access closure canonical dotted Operation IDs.
const (
	OpHstAccessControlModifyScObjectAcl                 Operation = "access.modify_sc_object_acl"
	OpHstAccessControlModifyScVServerAcl                Operation = "access.modify_sc_v_server_acl"
	OpHstAccessControlSetScObjectAcl                    Operation = "access.set_sc_object_acl"
	OpHstAccessControlSetScVServerAcl                   Operation = "access.set_sc_v_server_acl"
	OpHstAccessControlGetScVServerAcl                   Operation = "access.get_sc_v_server_acl"
	OpHstAccessControlDeleteScObjectAcl                 Operation = "access.delete_sc_object_acl"
	OpHstAccessControlDeleteScVServerAcl                Operation = "access.delete_sc_v_server_acl"
	OpHstAccessControlGetVisualViewForAccessRights      Operation = "access.get_visual_view_for_access_rights"
	OpHstAccessControlAccessCheckToAdmGroup             Operation = "access.access_check_to_adm_group"
	OpHstAccessControlGetMappingFuncAreaToPolicies      Operation = "access.get_mapping_func_area_to_policies"
	OpHstAccessControlGetMappingFuncAreaToSettings      Operation = "access.get_mapping_func_area_to_settings"
	OpHstAccessControlGetMappingFuncAreaToTasks         Operation = "access.get_mapping_func_area_to_tasks"
	OpHstAccessControlGetMappingFuncAreaToReports       Operation = "access.get_mapping_func_area_to_reports"
	OpHstAccessControlAddRole                           Operation = "access.add_role"
	OpHstAccessControlUpdateRole                        Operation = "access.update_role"
	OpHstAccessControlFindRoles                         Operation = "access.find_roles"
	OpHstAccessControlGetTrustee                        Operation = "access.get_trustee"
	OpHstAccessControlFindTrustees                      Operation = "access.find_trustees"
	OpHstAccessControlGetPolicyReadonlyNodes            Operation = "access.get_policy_readonly_nodes"
	OpHstAccessControlGetSettingsReadonlyNodes          Operation = "access.get_settings_readonly_nodes"
	OpHstAccessControlIsTaskTypeReadonly                Operation = "access.is_task_type_readonly"
	OpHstAccessControlCheckEffectiveRights              Operation = "access.check_effective_rights"
	OpSecurityPolicyAddUser                             Operation = "users.add_user"
	OpSecurityPolicyUpdateUser                          Operation = "users.update_user"
	OpSecurityPolicyChangeUserPassword                  Operation = "users.change_user_password"
	OpSecurityPolicyUpdateTrustee                       Operation = "users.update_trustee"
	OpSecurityPolicySavePerUserData                     Operation = "users.save_per_user_data"
	OpSecurityPolicyLoadPerUserData                     Operation = "users.load_per_user_data"
	OpSecurityPolicySavePerUserData2                    Operation = "users.save_per_user_data2"
	OpSecurityPolicyLoadPerUserData2                    Operation = "users.load_per_user_data2"
	OpSecurityPolicy3AddSecurityGroup                   Operation = "security_groups.add_security_group"
	OpSecurityPolicy3UpdateSecurityGroup                Operation = "security_groups.update_security_group"
	OpSecurityPolicy3AddUserIntoSecurityGroup           Operation = "security_groups.add_user_into_security_group"
	OpSecurityPolicy3DeleteUserFromSecurityGroup        Operation = "security_groups.delete_user_from_security_group"
	OpSecurityPolicy3MoveUserIntoOtherSecurityGroup     Operation = "security_groups.move_user_into_other_security_group"
	OpSecurityPolicy3AddTrusteeIntoSecurityGroup        Operation = "security_groups.add_trustee_into_security_group"
	OpSecurityPolicy3DeleteTrusteeFromSecurityGroup     Operation = "security_groups.delete_trustee_from_security_group"
	OpSecurityPolicy3MoveTrusteeIntoOtherSecurityGroup  Operation = "security_groups.move_trustee_into_other_security_group"
	OpSecurityPolicy3CloseUserConnections               Operation = "security_groups.close_user_connections"
	OpTotpGlobalSettingsSet2FaRequiredForAll            Operation = "totp_global.set2_fa_required_for_all"
	OpTotpGlobalSettingsSetTotpGlobalSettings           Operation = "totp_global.set_totp_global_settings"
	OpTotpUserSettingsClearUserSecret                   Operation = "totp_users.clear_user_secret"
	OpTotpUserSettingsIfCanClearUser2FaSecret           Operation = "totp_users.if_can_clear_user2_fa_secret"
	OpTotpUserSettingsAddUserToTotpRequrementExceptions Operation = "totp_users.add_user_to_totp_requrement_exceptions"
	OpTotpUserSettingsIfEnabled2FaForUser               Operation = "totp_users.if_enabled2_fa_for_user"
	OpTotpUserSettingsCheck2FaForUser                   Operation = "totp_users.check2_fa_for_user"
	OpTotpUserSettingsAddUserToSetupAllowedList         Operation = "totp_users.add_user_to_setup_allowed_list"
	OpTotpUserSettingsClearUserSecret2                  Operation = "totp_users.clear_user_secret2"
	OpGroupSyncGetSyncInfo                              Operation = "group_sync.get_sync_info"
	OpGroupSyncGetSyncHostsInfo                         Operation = "group_sync.get_sync_hosts_info"
	OpGroupSyncGetSyncDeliveryTime                      Operation = "group_sync.get_sync_delivery_time"
	OpServerHierarchyRegisterServer                     Operation = "servers.register_server"
	OpServerHierarchyUpdateServer                       Operation = "servers.update_server"
	OpServerHierarchyFindSlaveServers                   Operation = "servers.find_slave_servers"
	OpVServersAddVServerInfo                            Operation = "vservers.add_v_server_info"
	OpVServersUpdateVServerInfo                         Operation = "vservers.update_v_server_info"
	OpVServersMoveVServer                               Operation = "vservers.move_v_server"
	OpVServersSetPermissions                            Operation = "vservers.set_permissions"
	OpVServersGetPermissions                            Operation = "vservers.get_permissions"
	OpVServersRecallCertAndCloseConnections             Operation = "vservers.recall_cert_and_close_connections"
	OpVServers2GetVServerStatistic                      Operation = "vservers.get_v_server_statistic"
)

// AccessClosureDescriptors returns descriptors for Access closure methods.
func AccessClosureDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		updateDesc(OpHstAccessControlModifyScObjectAcl, "modifyScObjectAcl", BlastRadiusServer, "HstAccessControl.ModifyScObjectAcl"),
		updateDesc(OpHstAccessControlModifyScVServerAcl, "modifyScVServerAcl", BlastRadiusServer, "HstAccessControl.ModifyScVServerAcl"),
		updateDesc(OpHstAccessControlSetScObjectAcl, "setScObjectAcl", BlastRadiusServer, "HstAccessControl.SetScObjectAcl"),
		updateDesc(OpHstAccessControlSetScVServerAcl, "setScVServerAcl", BlastRadiusServer, "HstAccessControl.SetScVServerAcl"),
		readDesc(OpHstAccessControlGetScVServerAcl, "getScVServerAcl", "HstAccessControl.GetScVServerAcl"),
		deleteDesc(OpHstAccessControlDeleteScObjectAcl, "deleteScObjectAcl", EvidenceDocumented, "HstAccessControl.DeleteScObjectAcl"),
		deleteDesc(OpHstAccessControlDeleteScVServerAcl, "deleteScVServerAcl", EvidenceDocumented, "HstAccessControl.DeleteScVServerAcl"),
		readDesc(OpHstAccessControlGetVisualViewForAccessRights, "getVisualViewForAccessRights", "HstAccessControl.GetVisualViewForAccessRights"),
		updateDesc(OpHstAccessControlAccessCheckToAdmGroup, "accessCheckToAdmGroup", BlastRadiusServer, "HstAccessControl.AccessCheckToAdmGroup"),
		readDesc(OpHstAccessControlGetMappingFuncAreaToPolicies, "getMappingFuncAreaToPolicies", "HstAccessControl.GetMappingFuncAreaToPolicies"),
		readDesc(OpHstAccessControlGetMappingFuncAreaToSettings, "getMappingFuncAreaToSettings", "HstAccessControl.GetMappingFuncAreaToSettings"),
		readDesc(OpHstAccessControlGetMappingFuncAreaToTasks, "getMappingFuncAreaToTasks", "HstAccessControl.GetMappingFuncAreaToTasks"),
		readDesc(OpHstAccessControlGetMappingFuncAreaToReports, "getMappingFuncAreaToReports", "HstAccessControl.GetMappingFuncAreaToReports"),
		updateDesc(OpHstAccessControlAddRole, "addRole", BlastRadiusServer, "HstAccessControl.AddRole"),
		updateDesc(OpHstAccessControlUpdateRole, "updateRole", BlastRadiusServer, "HstAccessControl.UpdateRole"),
		readDesc(OpHstAccessControlFindRoles, "findRoles", "HstAccessControl.FindRoles"),
		readDesc(OpHstAccessControlGetTrustee, "getTrustee", "HstAccessControl.GetTrustee"),
		readDesc(OpHstAccessControlFindTrustees, "findTrustees", "HstAccessControl.FindTrustees"),
		readDesc(OpHstAccessControlGetPolicyReadonlyNodes, "getPolicyReadonlyNodes", "HstAccessControl.GetPolicyReadonlyNodes"),
		readDesc(OpHstAccessControlGetSettingsReadonlyNodes, "getSettingsReadonlyNodes", "HstAccessControl.GetSettingsReadonlyNodes"),
		readDesc(OpHstAccessControlIsTaskTypeReadonly, "isTaskTypeReadonly", "HstAccessControl.IsTaskTypeReadonly"),
		readDesc(OpHstAccessControlCheckEffectiveRights, "checkEffectiveRights", "HstAccessControl.CheckEffectiveRights"),
		updateDesc(OpSecurityPolicyAddUser, "addUser", BlastRadiusServer, "SecurityPolicy.AddUser"),
		updateDesc(OpSecurityPolicyUpdateUser, "updateUser", BlastRadiusServer, "SecurityPolicy.UpdateUser"),
		updateDesc(OpSecurityPolicyChangeUserPassword, "changeUserPassword", BlastRadiusServer, "SecurityPolicy.ChangeUserPassword"),
		updateDesc(OpSecurityPolicyUpdateTrustee, "updateTrustee", BlastRadiusServer, "SecurityPolicy.UpdateTrustee"),
		updateDesc(OpSecurityPolicySavePerUserData, "savePerUserData", BlastRadiusServer, "SecurityPolicy.SavePerUserData"),
		readDesc(OpSecurityPolicyLoadPerUserData, "loadPerUserData", "SecurityPolicy.LoadPerUserData"),
		updateDesc(OpSecurityPolicySavePerUserData2, "savePerUserData2", BlastRadiusServer, "SecurityPolicy.SavePerUserData2"),
		readDesc(OpSecurityPolicyLoadPerUserData2, "loadPerUserData2", "SecurityPolicy.LoadPerUserData2"),
		updateDesc(OpSecurityPolicy3AddSecurityGroup, "addSecurityGroup", BlastRadiusServer, "SecurityPolicy3.AddSecurityGroup"),
		updateDesc(OpSecurityPolicy3UpdateSecurityGroup, "updateSecurityGroup", BlastRadiusServer, "SecurityPolicy3.UpdateSecurityGroup"),
		updateDesc(OpSecurityPolicy3AddUserIntoSecurityGroup, "addUserIntoSecurityGroup", BlastRadiusServer, "SecurityPolicy3.AddUserIntoSecurityGroup"),
		deleteDesc(OpSecurityPolicy3DeleteUserFromSecurityGroup, "deleteUserFromSecurityGroup", EvidenceDocumented, "SecurityPolicy3.DeleteUserFromSecurityGroup"),
		execDesc(OpSecurityPolicy3MoveUserIntoOtherSecurityGroup, "moveUserIntoOtherSecurityGroup", DurationBounded, "SecurityPolicy3.MoveUserIntoOtherSecurityGroup"),
		updateDesc(OpSecurityPolicy3AddTrusteeIntoSecurityGroup, "addTrusteeIntoSecurityGroup", BlastRadiusServer, "SecurityPolicy3.AddTrusteeIntoSecurityGroup"),
		deleteDesc(OpSecurityPolicy3DeleteTrusteeFromSecurityGroup, "deleteTrusteeFromSecurityGroup", EvidenceDocumented, "SecurityPolicy3.DeleteTrusteeFromSecurityGroup"),
		execDesc(OpSecurityPolicy3MoveTrusteeIntoOtherSecurityGroup, "moveTrusteeIntoOtherSecurityGroup", DurationBounded, "SecurityPolicy3.MoveTrusteeIntoOtherSecurityGroup"),
		execDesc(OpSecurityPolicy3CloseUserConnections, "closeUserConnections", DurationBounded, "SecurityPolicy3.CloseUserConnections"),
		updateDesc(OpTotpGlobalSettingsSet2FaRequiredForAll, "set2FaRequiredForAll", BlastRadiusServer, "TotpGlobalSettings.Set2FaRequiredForAll"),
		updateDesc(OpTotpGlobalSettingsSetTotpGlobalSettings, "setTotpGlobalSettings", BlastRadiusServer, "TotpGlobalSettings.SetTotpGlobalSettings"),
		deleteDesc(OpTotpUserSettingsClearUserSecret, "clearUserSecret", EvidenceDocumented, "TotpUserSettings.ClearUserSecret"),
		readDesc(OpTotpUserSettingsIfCanClearUser2FaSecret, "ifCanClearUser2FaSecret", "TotpUserSettings.IfCanClearUser2FaSecret"),
		updateDesc(OpTotpUserSettingsAddUserToTotpRequrementExceptions, "addUserToTotpRequrementExceptions", BlastRadiusServer, "TotpUserSettings.AddUserToTotpRequrementExceptions"),
		readDesc(OpTotpUserSettingsIfEnabled2FaForUser, "ifEnabled2FaForUser", "TotpUserSettings.IfEnabled2FaForUser"),
		readDesc(OpTotpUserSettingsCheck2FaForUser, "check2FaForUser", "TotpUserSettings.Check2FaForUser"),
		updateDesc(OpTotpUserSettingsAddUserToSetupAllowedList, "addUserToSetupAllowedList", BlastRadiusServer, "TotpUserSettings.AddUserToSetupAllowedList"),
		deleteDesc(OpTotpUserSettingsClearUserSecret2, "clearUserSecret2", EvidenceDocumented, "TotpUserSettings.ClearUserSecret2"),
		readDesc(OpGroupSyncGetSyncInfo, "getSyncInfo", "GroupSync.GetSyncInfo"),
		readDesc(OpGroupSyncGetSyncHostsInfo, "getSyncHostsInfo", "GroupSync.GetSyncHostsInfo"),
		readDesc(OpGroupSyncGetSyncDeliveryTime, "getSyncDeliveryTime", "GroupSync.GetSyncDeliveryTime"),
		updateDesc(OpServerHierarchyRegisterServer, "registerServer", BlastRadiusServer, "ServerHierarchy.RegisterServer"),
		updateDesc(OpServerHierarchyUpdateServer, "updateServer", BlastRadiusServer, "ServerHierarchy.UpdateServer"),
		readDesc(OpServerHierarchyFindSlaveServers, "findSlaveServers", "ServerHierarchy.FindSlaveServers"),
		updateDesc(OpVServersAddVServerInfo, "addVServerInfo", BlastRadiusServer, "VServers.AddVServerInfo"),
		updateDesc(OpVServersUpdateVServerInfo, "updateVServerInfo", BlastRadiusServer, "VServers.UpdateVServerInfo"),
		execDesc(OpVServersMoveVServer, "moveVServer", DurationBounded, "VServers.MoveVServer"),
		updateDesc(OpVServersSetPermissions, "setPermissions", BlastRadiusServer, "VServers.SetPermissions"),
		readDesc(OpVServersGetPermissions, "getPermissions", "VServers.GetPermissions"),
		execDesc(OpVServersRecallCertAndCloseConnections, "recallCertAndCloseConnections", DurationBounded, "VServers.RecallCertAndCloseConnections"),
		readDesc(OpVServers2GetVServerStatistic, "getVServerStatistic", "VServers2.GetVServerStatistic"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
