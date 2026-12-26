package kscapiadapter

// W6 closure canonical dotted Operation IDs.
const (
	OpW6HstAccessControlModifyScObjectAcl                 Operation = "access.modify_sc_object_acl"
	OpW6HstAccessControlModifyScVServerAcl                Operation = "access.modify_sc_v_server_acl"
	OpW6HstAccessControlSetScObjectAcl                    Operation = "access.set_sc_object_acl"
	OpW6HstAccessControlSetScVServerAcl                   Operation = "access.set_sc_v_server_acl"
	OpW6HstAccessControlGetScVServerAcl                   Operation = "access.get_sc_v_server_acl"
	OpW6HstAccessControlDeleteScObjectAcl                 Operation = "access.delete_sc_object_acl"
	OpW6HstAccessControlDeleteScVServerAcl                Operation = "access.delete_sc_v_server_acl"
	OpW6HstAccessControlGetVisualViewForAccessRights      Operation = "access.get_visual_view_for_access_rights"
	OpW6HstAccessControlAccessCheckToAdmGroup             Operation = "access.access_check_to_adm_group"
	OpW6HstAccessControlGetMappingFuncAreaToPolicies      Operation = "access.get_mapping_func_area_to_policies"
	OpW6HstAccessControlGetMappingFuncAreaToSettings      Operation = "access.get_mapping_func_area_to_settings"
	OpW6HstAccessControlGetMappingFuncAreaToTasks         Operation = "access.get_mapping_func_area_to_tasks"
	OpW6HstAccessControlGetMappingFuncAreaToReports       Operation = "access.get_mapping_func_area_to_reports"
	OpW6HstAccessControlAddRole                           Operation = "access.add_role"
	OpW6HstAccessControlUpdateRole                        Operation = "access.update_role"
	OpW6HstAccessControlFindRoles                         Operation = "access.find_roles"
	OpW6HstAccessControlGetTrustee                        Operation = "access.get_trustee"
	OpW6HstAccessControlFindTrustees                      Operation = "access.find_trustees"
	OpW6HstAccessControlGetPolicyReadonlyNodes            Operation = "access.get_policy_readonly_nodes"
	OpW6HstAccessControlGetSettingsReadonlyNodes          Operation = "access.get_settings_readonly_nodes"
	OpW6HstAccessControlIsTaskTypeReadonly                Operation = "access.is_task_type_readonly"
	OpW6HstAccessControlCheckEffectiveRights              Operation = "access.check_effective_rights"
	OpW6SecurityPolicyAddUser                             Operation = "users.add_user"
	OpW6SecurityPolicyUpdateUser                          Operation = "users.update_user"
	OpW6SecurityPolicyChangeUserPassword                  Operation = "users.change_user_password"
	OpW6SecurityPolicyUpdateTrustee                       Operation = "users.update_trustee"
	OpW6SecurityPolicySavePerUserData                     Operation = "users.save_per_user_data"
	OpW6SecurityPolicyLoadPerUserData                     Operation = "users.load_per_user_data"
	OpW6SecurityPolicySavePerUserData2                    Operation = "users.save_per_user_data2"
	OpW6SecurityPolicyLoadPerUserData2                    Operation = "users.load_per_user_data2"
	OpW6SecurityPolicy3AddSecurityGroup                   Operation = "security_groups.add_security_group"
	OpW6SecurityPolicy3UpdateSecurityGroup                Operation = "security_groups.update_security_group"
	OpW6SecurityPolicy3AddUserIntoSecurityGroup           Operation = "security_groups.add_user_into_security_group"
	OpW6SecurityPolicy3DeleteUserFromSecurityGroup        Operation = "security_groups.delete_user_from_security_group"
	OpW6SecurityPolicy3MoveUserIntoOtherSecurityGroup     Operation = "security_groups.move_user_into_other_security_group"
	OpW6SecurityPolicy3AddTrusteeIntoSecurityGroup        Operation = "security_groups.add_trustee_into_security_group"
	OpW6SecurityPolicy3DeleteTrusteeFromSecurityGroup     Operation = "security_groups.delete_trustee_from_security_group"
	OpW6SecurityPolicy3MoveTrusteeIntoOtherSecurityGroup  Operation = "security_groups.move_trustee_into_other_security_group"
	OpW6SecurityPolicy3CloseUserConnections               Operation = "security_groups.close_user_connections"
	OpW6TotpGlobalSettingsSet2FaRequiredForAll            Operation = "totp_global.set2_fa_required_for_all"
	OpW6TotpGlobalSettingsSetTotpGlobalSettings           Operation = "totp_global.set_totp_global_settings"
	OpW6TotpUserSettingsClearUserSecret                   Operation = "totp_users.clear_user_secret"
	OpW6TotpUserSettingsIfCanClearUser2FaSecret           Operation = "totp_users.if_can_clear_user2_fa_secret"
	OpW6TotpUserSettingsAddUserToTotpRequrementExceptions Operation = "totp_users.add_user_to_totp_requrement_exceptions"
	OpW6TotpUserSettingsIfEnabled2FaForUser               Operation = "totp_users.if_enabled2_fa_for_user"
	OpW6TotpUserSettingsCheck2FaForUser                   Operation = "totp_users.check2_fa_for_user"
	OpW6TotpUserSettingsAddUserToSetupAllowedList         Operation = "totp_users.add_user_to_setup_allowed_list"
	OpW6TotpUserSettingsClearUserSecret2                  Operation = "totp_users.clear_user_secret2"
	OpW6GroupSyncGetSyncInfo                              Operation = "group_sync.get_sync_info"
	OpW6GroupSyncGetSyncHostsInfo                         Operation = "group_sync.get_sync_hosts_info"
	OpW6GroupSyncGetSyncDeliveryTime                      Operation = "group_sync.get_sync_delivery_time"
	OpW6ServerHierarchyRegisterServer                     Operation = "servers.register_server"
	OpW6ServerHierarchyUpdateServer                       Operation = "servers.update_server"
	OpW6ServerHierarchyFindSlaveServers                   Operation = "servers.find_slave_servers"
	OpW6VServersAddVServerInfo                            Operation = "vservers.add_v_server_info"
	OpW6VServersUpdateVServerInfo                         Operation = "vservers.update_v_server_info"
	OpW6VServersMoveVServer                               Operation = "vservers.move_v_server"
	OpW6VServersSetPermissions                            Operation = "vservers.set_permissions"
	OpW6VServersGetPermissions                            Operation = "vservers.get_permissions"
	OpW6VServersRecallCertAndCloseConnections             Operation = "vservers.recall_cert_and_close_connections"
	OpW6VServers2GetVServerStatistic                      Operation = "vservers.get_v_server_statistic"
)

// W6ClosureDescriptors returns descriptors for W6 closure methods.
func W6ClosureDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		updateDesc(OpW6HstAccessControlModifyScObjectAcl, "modifyScObjectAcl", BlastRadiusServer, "HstAccessControl.ModifyScObjectAcl"),
		updateDesc(OpW6HstAccessControlModifyScVServerAcl, "modifyScVServerAcl", BlastRadiusServer, "HstAccessControl.ModifyScVServerAcl"),
		updateDesc(OpW6HstAccessControlSetScObjectAcl, "setScObjectAcl", BlastRadiusServer, "HstAccessControl.SetScObjectAcl"),
		updateDesc(OpW6HstAccessControlSetScVServerAcl, "setScVServerAcl", BlastRadiusServer, "HstAccessControl.SetScVServerAcl"),
		readDesc(OpW6HstAccessControlGetScVServerAcl, "getScVServerAcl", "HstAccessControl.GetScVServerAcl"),
		deleteDesc(OpW6HstAccessControlDeleteScObjectAcl, "deleteScObjectAcl", EvidenceDocumented, "HstAccessControl.DeleteScObjectAcl"),
		deleteDesc(OpW6HstAccessControlDeleteScVServerAcl, "deleteScVServerAcl", EvidenceDocumented, "HstAccessControl.DeleteScVServerAcl"),
		readDesc(OpW6HstAccessControlGetVisualViewForAccessRights, "getVisualViewForAccessRights", "HstAccessControl.GetVisualViewForAccessRights"),
		updateDesc(OpW6HstAccessControlAccessCheckToAdmGroup, "accessCheckToAdmGroup", BlastRadiusServer, "HstAccessControl.AccessCheckToAdmGroup"),
		readDesc(OpW6HstAccessControlGetMappingFuncAreaToPolicies, "getMappingFuncAreaToPolicies", "HstAccessControl.GetMappingFuncAreaToPolicies"),
		readDesc(OpW6HstAccessControlGetMappingFuncAreaToSettings, "getMappingFuncAreaToSettings", "HstAccessControl.GetMappingFuncAreaToSettings"),
		readDesc(OpW6HstAccessControlGetMappingFuncAreaToTasks, "getMappingFuncAreaToTasks", "HstAccessControl.GetMappingFuncAreaToTasks"),
		readDesc(OpW6HstAccessControlGetMappingFuncAreaToReports, "getMappingFuncAreaToReports", "HstAccessControl.GetMappingFuncAreaToReports"),
		updateDesc(OpW6HstAccessControlAddRole, "addRole", BlastRadiusServer, "HstAccessControl.AddRole"),
		updateDesc(OpW6HstAccessControlUpdateRole, "updateRole", BlastRadiusServer, "HstAccessControl.UpdateRole"),
		readDesc(OpW6HstAccessControlFindRoles, "findRoles", "HstAccessControl.FindRoles"),
		readDesc(OpW6HstAccessControlGetTrustee, "getTrustee", "HstAccessControl.GetTrustee"),
		readDesc(OpW6HstAccessControlFindTrustees, "findTrustees", "HstAccessControl.FindTrustees"),
		readDesc(OpW6HstAccessControlGetPolicyReadonlyNodes, "getPolicyReadonlyNodes", "HstAccessControl.GetPolicyReadonlyNodes"),
		readDesc(OpW6HstAccessControlGetSettingsReadonlyNodes, "getSettingsReadonlyNodes", "HstAccessControl.GetSettingsReadonlyNodes"),
		readDesc(OpW6HstAccessControlIsTaskTypeReadonly, "isTaskTypeReadonly", "HstAccessControl.IsTaskTypeReadonly"),
		readDesc(OpW6HstAccessControlCheckEffectiveRights, "checkEffectiveRights", "HstAccessControl.CheckEffectiveRights"),
		updateDesc(OpW6SecurityPolicyAddUser, "addUser", BlastRadiusServer, "SecurityPolicy.AddUser"),
		updateDesc(OpW6SecurityPolicyUpdateUser, "updateUser", BlastRadiusServer, "SecurityPolicy.UpdateUser"),
		updateDesc(OpW6SecurityPolicyChangeUserPassword, "changeUserPassword", BlastRadiusServer, "SecurityPolicy.ChangeUserPassword"),
		updateDesc(OpW6SecurityPolicyUpdateTrustee, "updateTrustee", BlastRadiusServer, "SecurityPolicy.UpdateTrustee"),
		updateDesc(OpW6SecurityPolicySavePerUserData, "savePerUserData", BlastRadiusServer, "SecurityPolicy.SavePerUserData"),
		updateDesc(OpW6SecurityPolicyLoadPerUserData, "loadPerUserData", BlastRadiusServer, "SecurityPolicy.LoadPerUserData"),
		updateDesc(OpW6SecurityPolicySavePerUserData2, "savePerUserData2", BlastRadiusServer, "SecurityPolicy.SavePerUserData2"),
		updateDesc(OpW6SecurityPolicyLoadPerUserData2, "loadPerUserData2", BlastRadiusServer, "SecurityPolicy.LoadPerUserData2"),
		updateDesc(OpW6SecurityPolicy3AddSecurityGroup, "addSecurityGroup", BlastRadiusServer, "SecurityPolicy3.AddSecurityGroup"),
		updateDesc(OpW6SecurityPolicy3UpdateSecurityGroup, "updateSecurityGroup", BlastRadiusServer, "SecurityPolicy3.UpdateSecurityGroup"),
		updateDesc(OpW6SecurityPolicy3AddUserIntoSecurityGroup, "addUserIntoSecurityGroup", BlastRadiusServer, "SecurityPolicy3.AddUserIntoSecurityGroup"),
		deleteDesc(OpW6SecurityPolicy3DeleteUserFromSecurityGroup, "deleteUserFromSecurityGroup", EvidenceDocumented, "SecurityPolicy3.DeleteUserFromSecurityGroup"),
		execDesc(OpW6SecurityPolicy3MoveUserIntoOtherSecurityGroup, "moveUserIntoOtherSecurityGroup", DurationBounded, "SecurityPolicy3.MoveUserIntoOtherSecurityGroup"),
		updateDesc(OpW6SecurityPolicy3AddTrusteeIntoSecurityGroup, "addTrusteeIntoSecurityGroup", BlastRadiusServer, "SecurityPolicy3.AddTrusteeIntoSecurityGroup"),
		deleteDesc(OpW6SecurityPolicy3DeleteTrusteeFromSecurityGroup, "deleteTrusteeFromSecurityGroup", EvidenceDocumented, "SecurityPolicy3.DeleteTrusteeFromSecurityGroup"),
		execDesc(OpW6SecurityPolicy3MoveTrusteeIntoOtherSecurityGroup, "moveTrusteeIntoOtherSecurityGroup", DurationBounded, "SecurityPolicy3.MoveTrusteeIntoOtherSecurityGroup"),
		execDesc(OpW6SecurityPolicy3CloseUserConnections, "closeUserConnections", DurationBounded, "SecurityPolicy3.CloseUserConnections"),
		updateDesc(OpW6TotpGlobalSettingsSet2FaRequiredForAll, "set2FaRequiredForAll", BlastRadiusServer, "TotpGlobalSettings.Set2FaRequiredForAll"),
		updateDesc(OpW6TotpGlobalSettingsSetTotpGlobalSettings, "setTotpGlobalSettings", BlastRadiusServer, "TotpGlobalSettings.SetTotpGlobalSettings"),
		deleteDesc(OpW6TotpUserSettingsClearUserSecret, "clearUserSecret", EvidenceDocumented, "TotpUserSettings.ClearUserSecret"),
		readDesc(OpW6TotpUserSettingsIfCanClearUser2FaSecret, "ifCanClearUser2FaSecret", "TotpUserSettings.IfCanClearUser2FaSecret"),
		updateDesc(OpW6TotpUserSettingsAddUserToTotpRequrementExceptions, "addUserToTotpRequrementExceptions", BlastRadiusServer, "TotpUserSettings.AddUserToTotpRequrementExceptions"),
		readDesc(OpW6TotpUserSettingsIfEnabled2FaForUser, "ifEnabled2FaForUser", "TotpUserSettings.IfEnabled2FaForUser"),
		readDesc(OpW6TotpUserSettingsCheck2FaForUser, "check2FaForUser", "TotpUserSettings.Check2FaForUser"),
		updateDesc(OpW6TotpUserSettingsAddUserToSetupAllowedList, "addUserToSetupAllowedList", BlastRadiusServer, "TotpUserSettings.AddUserToSetupAllowedList"),
		deleteDesc(OpW6TotpUserSettingsClearUserSecret2, "clearUserSecret2", EvidenceDocumented, "TotpUserSettings.ClearUserSecret2"),
		readDesc(OpW6GroupSyncGetSyncInfo, "getSyncInfo", "GroupSync.GetSyncInfo"),
		readDesc(OpW6GroupSyncGetSyncHostsInfo, "getSyncHostsInfo", "GroupSync.GetSyncHostsInfo"),
		readDesc(OpW6GroupSyncGetSyncDeliveryTime, "getSyncDeliveryTime", "GroupSync.GetSyncDeliveryTime"),
		updateDesc(OpW6ServerHierarchyRegisterServer, "registerServer", BlastRadiusServer, "ServerHierarchy.RegisterServer"),
		updateDesc(OpW6ServerHierarchyUpdateServer, "updateServer", BlastRadiusServer, "ServerHierarchy.UpdateServer"),
		readDesc(OpW6ServerHierarchyFindSlaveServers, "findSlaveServers", "ServerHierarchy.FindSlaveServers"),
		updateDesc(OpW6VServersAddVServerInfo, "addVServerInfo", BlastRadiusServer, "VServers.AddVServerInfo"),
		updateDesc(OpW6VServersUpdateVServerInfo, "updateVServerInfo", BlastRadiusServer, "VServers.UpdateVServerInfo"),
		execDesc(OpW6VServersMoveVServer, "moveVServer", DurationBounded, "VServers.MoveVServer"),
		updateDesc(OpW6VServersSetPermissions, "setPermissions", BlastRadiusServer, "VServers.SetPermissions"),
		readDesc(OpW6VServersGetPermissions, "getPermissions", "VServers.GetPermissions"),
		execDesc(OpW6VServersRecallCertAndCloseConnections, "recallCertAndCloseConnections", DurationBounded, "VServers.RecallCertAndCloseConnections"),
		readDesc(OpW6VServers2GetVServerStatistic, "getVServerStatistic", "VServers2.GetVServerStatistic"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
