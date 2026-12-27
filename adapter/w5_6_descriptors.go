package kscapiadapter

// W5 (Packages, Updates, Licensing) and W6 (Access Control, Topology) Operation IDs.
const (
	// W5 Packages & Deployment
	OpListPackages            Operation = "packages.list"
	OpListPackages2           Operation = "packages.v2.list"
	OpGetPackageInfo          Operation = "packages.get"
	OpListExecutablePackages  Operation = "packages.executables.list"
	OpDeletePackage           Operation = "packages.delete"
	OpDeleteExecutablePackage Operation = "packages.executables.delete"

	// W5 Updates, Update Agents, Traffic & VAPM
	OpGetTrafficRestrictions    Operation = "traffic.restrictions.list"
	OpDeleteTrafficRestriction  Operation = "traffic.restrictions.delete"
	OpGetAssignUasAutomatically Operation = "update_agents.auto_assign.get"
	OpSetAssignUasAutomatically Operation = "update_agents.auto_assign.set"
	OpListUpdateAgents          Operation = "update_agents.list"
	OpGetUpdatesInfo            Operation = "updates.info.get"
	OpGetAvailableUpdatesInfo   Operation = "updates.available.get"
	OpIsVapmBaseReady           Operation = "vapm.base_ready.get"
	OpGetVapmAttributesVersion  Operation = "vapm.attributes_version.get"

	// W5 Licensing
	OpListLicenseProducts     Operation = "licenses.products.list"
	OpDeleteLicenseProduct    Operation = "licenses.products.delete"
	OpGetLicenseLimitedMode   Operation = "licenses.limited_mode.get"
	OpGetTotalLicenseCount    Operation = "licenses.total_count.get"
	OpGetFreeLicenseCount     Operation = "licenses.free_count.get"
	OpGetLicenseUsageBySerial Operation = "licenses.usage.get"

	// W6 Access Control & TOTP
	OpListUsers               Operation = "access.users.list"
	OpGetCurrentUser          Operation = "access.current_user.get"
	OpGetCurrentUserDetails   Operation = "access.current_user.details.get"
	OpGetCurrentUserTrusteeID Operation = "access.current_user.trustee_id.get"
	OpIsCurrentUserPwdExpire  Operation = "access.current_user.password_expiring.get"
	OpDeleteUser              Operation = "access.users.delete"
	OpDeleteSecurityGroup     Operation = "access.security_groups.delete"
	OpGetRole                 Operation = "access.roles.get"
	OpDeleteRole              Operation = "access.roles.delete"
	OpGetObjectAcl            Operation = "access.acl.get"
	OpGetAccessibleFuncAreas  Operation = "access.func_areas.list"
	OpGetTotpRequiredForAll   Operation = "access.totp.required_all.get"
	OpGetTotpGlobalSettings   Operation = "access.totp.settings.get"
	OpCanConfigure2Fa         Operation = "access.totp.can_configure.get"

	// W6 Server Topology & Virtual Servers
	OpGetChildServers      Operation = "topology.servers.list"
	OpGetServerInfo        Operation = "topology.servers.get"
	OpDeleteServer         Operation = "topology.servers.delete"
	OpGetVServers          Operation = "topology.vservers.list"
	OpGetVServerInfo       Operation = "topology.vservers.get"
	OpGetVServerStatistic2 Operation = "topology.vservers.stats.get"
	OpDeleteVServer        Operation = "topology.vservers.delete"
)

// DeliveryAccessDescriptors returns OperationDescriptors for W5 Delivery/Licensing and
// W6 Access Control/Topology operations.
func DeliveryAccessDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		// W5 Packages
		readDesc(OpListPackages, "listPackages", "PackagesApi.GetPackages"),
		readDesc(OpListPackages2, "listPackages2", "PackagesApi.GetPackages2"),
		readDesc(OpGetPackageInfo, "getPackageInfo", "PackagesApi.GetPackageInfo"),
		readDesc(OpListExecutablePackages, "listExecutablePackages", "PackagesApi.GetExecutablePackages"),
		withPrecondition(deleteDesc(OpDeletePackage, "deletePackage", EvidenceDocumented, "PackagesApi.RemovePackage"), PreconditionFingerprint),
		deleteDesc(OpDeleteExecutablePackage, "deleteExecutablePackage", EvidenceDocumented, "PackagesApi.DeleteExecutablePkg"),

		// W5 Traffic / Update Agents / Updates / VAPM
		readDesc(OpGetTrafficRestrictions, "listTrafficRestrictions", "TrafficManager.GetRestrictions"),
		deleteDesc(OpDeleteTrafficRestriction, "deleteTrafficRestriction", EvidenceDocumented, "TrafficManager.DeleteRestriction"),
		readDesc(OpGetAssignUasAutomatically, "getUpdateAgentsAutoAssign", "UaControl.GetAssignUasAutomatically"),
		withPrecondition(updateDesc(OpSetAssignUasAutomatically, "setUpdateAgentsAutoAssign", BlastRadiusServer, "UaControl.SetAssignUasAutomatically"), PreconditionFingerprint),
		readDesc(OpListUpdateAgents, "listUpdateAgents", "UaControl.GetUpdateAgentsList"),
		readDesc(OpGetUpdatesInfo, "getUpdatesInfo", "Updates.GetUpdatesInfo"),
		readDesc(OpGetAvailableUpdatesInfo, "getAvailableUpdatesInfo", "Updates.GetAvailableUpdatesInfo"),
		readDesc(OpIsVapmBaseReady, "getVapmBaseReady", "VapmControlApi.IsVapmBaseReady"),
		readDesc(OpGetVapmAttributesVersion, "getVapmAttributesVersion", "VapmControlApi.GetAttributesSetVersionNum"),

		// W5 Licensing
		readDesc(OpListLicenseProducts, "listLicenseProducts", "InvLicenseProducts.GetLicenseProducts"),
		deleteDesc(OpDeleteLicenseProduct, "deleteLicenseProduct", EvidenceDocumented, "InvLicenseProducts.DeleteLicenseProduct"),
		readDesc(OpGetLicenseLimitedMode, "getLicenseLimitedMode", "LicensePolicy.IsLimitedMode"),
		readDesc(OpGetTotalLicenseCount, "getTotalLicenseCount", "LicensePolicy.GetTotalLicenseCount"),
		readDesc(OpGetFreeLicenseCount, "getFreeLicenseCount", "LicensePolicy.GetFreeLicenseCount"),
		readDesc(OpGetLicenseUsageBySerial, "getLicenseUsage", "LicenseKeys.AcquireKeyUsageStatistics"),

		// W6 Access Control & TOTP
		readDesc(OpListUsers, "listUsers", "SecurityPolicy.GetUsers"),
		readDesc(OpGetCurrentUser, "getCurrentUser", "SecurityPolicy.GetCurrentUserId"),
		readDesc(OpGetCurrentUserDetails, "getCurrentUserDetails", "SecurityPolicy.GetCurrentUserId2"),
		readDesc(OpGetCurrentUserTrusteeID, "getCurrentUserTrusteeId", "SecurityPolicy.GetCurrentUserTrusteeId"),
		readDesc(OpIsCurrentUserPwdExpire, "getCurrentUserPasswordExpiring", "SecurityPolicy.IsCurrentUserPassExpiration"),
		deleteDesc(OpDeleteUser, "deleteUser", EvidenceDocumented, "SecurityPolicy.DeleteUser"),
		deleteDesc(OpDeleteSecurityGroup, "deleteSecurityGroup", EvidenceDocumented, "SecurityPolicy3.DeleteSecurityGroup"),
		readDesc(OpGetRole, "getRole", "HstAccessControl.GetRole"),
		withPrecondition(deleteDesc(OpDeleteRole, "deleteRole", EvidenceDocumented, "HstAccessControl.DeleteRole"), PreconditionFingerprint),
		readDesc(OpGetObjectAcl, "getObjectAcl", "HstAccessControl.GetScObjectAcl"),
		readDesc(OpGetAccessibleFuncAreas, "listAccessibleFuncAreas", "HstAccessControl.GetAccessibleFuncAreas"),
		readDesc(OpGetTotpRequiredForAll, "getTotpRequiredForAll", "TotpGlobalSettings.Get2FaRequiredForAll"),
		readDesc(OpGetTotpGlobalSettings, "getTotpGlobalSettings", "TotpGlobalSettings.GetTotpGlobalSettings"),
		readDesc(OpCanConfigure2Fa, "getCanConfigure2Fa", "TotpGlobalSettings.IfCanConfigure2FaSettings"),

		// W6 Server Topology & Virtual Servers
		readDesc(OpGetChildServers, "listChildServers", "ServerHierarchy.GetChildServers"),
		readDesc(OpGetServerInfo, "getServerInfo", "ServerHierarchy.GetServerInfo"),
		withPrecondition(deleteDesc(OpDeleteServer, "deleteServer", EvidenceDocumented, "ServerHierarchy.DelServer"), PreconditionFingerprint),
		readDesc(OpGetVServers, "listVServers", "VServers.GetVServers"),
		readDesc(OpGetVServerInfo, "getVServerInfo", "VServers.GetVServerInfo"),
		readDesc(OpGetVServerStatistic2, "getVServerStats", "VServers2.GetVServerStatistic2"),
		withPrecondition(deleteDesc(OpDeleteVServer, "deleteVServer", EvidenceDocumented, "VServers.DelVServer"), PreconditionFingerprint),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
