package kscapiadapter

// W7 (Server Settings, Application Control, Mobile Devices) Operation IDs.
const (
	// Server settings
	OpGetAdmSharedFolder         Operation = "server.shared_folder.get"
	OpGetDBSize                  Operation = "server.database.size.get"
	OpGetDBDataSize              Operation = "server.database.data_size.get"
	OpGetDBEventsCount           Operation = "server.database.events_count.get"
	OpIsCloudSQL                 Operation = "server.database.is_cloud_sql.get"
	OpIsLinuxSQL                 Operation = "server.database.is_linux_sql.get"
	OpGetEntraIdEnabled          Operation = "server.sso.entra_id.enabled.get"
	OpGetEntraIdSettings         Operation = "server.sso.entra_id.settings.get"
	OpGetEntraIdScanningEnabled  Operation = "server.sso.entra_id.scanning_enabled.get"
	OpCheckGcmSettingsPresent    Operation = "server.gcm.present.get"
	OpGetGcmPropagation2VS       Operation = "server.gcm.propagation_2vs.get"
	OpGetGcmServerSettings       Operation = "server.gcm.settings.get"
	OpGetWebSrvCustomPkgHttpFqdn Operation = "server.web.custom_pkg_fqdn.get"
	OpGetRemoteWebServerHosts    Operation = "server.web.remote_hosts.list"
	OpGetKsnSettings             Operation = "server.ksn.settings.get"
	OpCheckKsnConnection         Operation = "server.ksn.connection.check"
	OpNeedToSendKsnStatistics    Operation = "server.ksn.stats_needed.get"
	OpAcquireKnownMigrationProds Operation = "server.migration.products.list"
	OpGetModulesIntegrityInfo    Operation = "server.integrity.get"
	OpGetOAuth2Clients           Operation = "server.oauth2.clients.list"
	OpGetOAuth2ResServers        Operation = "server.oauth2.resource_servers.list"
	OpGetManagedDevicesKSM       Operation = "server.transport.managed_ksm.get"
	OpGetManagedDevicesAgentless Operation = "server.transport.managed_agentless.get"

	// Application control
	OpGetFileCatModCounter  Operation = "app_control.categories.mod_counter.get"
	OpGetFileCatSyncID      Operation = "app_control.categories.sync_id.get"
	OpGetFileCatRefPolicies Operation = "app_control.categories.ref_policies.list"
	OpDeleteFileCategory    Operation = "app_control.categories.delete"

	// Mobile devices
	OpCheckMdmPkiEnabled           Operation = "mobile.pki.enabled.get"
	OpGetMdmIssuanceSettings       Operation = "mobile.pki.issuance_settings.list"
	OpGetMobileCommandsLibrary     Operation = "mobile.commands.library.list"
	OpGetMobileSafeBrowserAutoinst Operation = "mobile.safe_browser_autoinstall.get"
	OpGetMobileNotAcceptedEulaIDs  Operation = "mobile.eulas.unaccepted.list"
	OpGetMobileDevices             Operation = "mobile.devices.list"
	OpDeleteMobileDevice           Operation = "mobile.devices.delete"
)

// ServerDescriptors returns OperationDescriptors for W7 Server Settings,
// Application Control, and Mobile Devices operations.
func ServerDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		readDesc(OpGetAdmSharedFolder, "getAdmSharedFolder", "AdmServerSettings.GetSharedFolder"),
		readDesc(OpGetDBSize, "getDatabaseSize", "DatabaseInfo.GetDBSize"),
		readDesc(OpGetDBDataSize, "getDatabaseDataSize", "DatabaseInfo.GetDBDataSize"),
		readDesc(OpGetDBEventsCount, "getDatabaseEventsCount", "DatabaseInfo.GetDBEventsCount"),
		readDesc(OpIsCloudSQL, "getDatabaseIsCloudSql", "DatabaseInfo.IsCloudSQL"),
		readDesc(OpIsLinuxSQL, "getDatabaseIsLinuxSql", "DatabaseInfo.IsLinuxSQL"),
		readDesc(OpGetEntraIdEnabled, "getEntraIdEnabled", "EntraIdSso.GetEntraIdEnabled"),
		readDesc(OpGetEntraIdSettings, "getEntraIdSettings", "EntraIdSso.GetSettings"),
		readDesc(OpGetEntraIdScanningEnabled, "getEntraIdScanningEnabled", "EntraIdSso.GetScanningEnabledFlag"),
		readDesc(OpCheckGcmSettingsPresent, "getGcmSettingsPresent", "Gcm.CheckIfGcmServerSettingsPresent"),
		readDesc(OpGetGcmPropagation2VS, "getGcmPropagation2Vs", "Gcm.GetGcmPropagation2VS"),
		readDesc(OpGetGcmServerSettings, "getGcmServerSettings", "Gcm.GetGcmServerSettings"),
		readDesc(OpGetWebSrvCustomPkgHttpFqdn, "getWebServerCustomPkgFqdn", "IWebSrvSettings.GetCustomPkgHttpFqdn"),
		readDesc(OpGetRemoteWebServerHosts, "listRemoteWebServerHosts", "IWebSrvRemoteSettings.GetRemoteWebServerHosts"),
		readDesc(OpGetKsnSettings, "getKsnSettings", "KsnInternal.GetSettings"),
		readDesc(OpCheckKsnConnection, "checkKsnConnection", "KsnInternal.CheckKsnConnection"),
		readDesc(OpNeedToSendKsnStatistics, "getKsnNeedToSendStats", "KsnInternal.NeedToSendStatistics"),
		readDesc(OpAcquireKnownMigrationProds, "listMigrationProducts", "MigrationData.AcquireKnownProducts"),
		readDesc(OpGetModulesIntegrityInfo, "getModulesIntegrityInfo", "ModulesIntegrityCheck.GetIntegrityCheckInfo"),
		readDesc(OpGetOAuth2Clients, "listOAuth2Clients", "OAuth2.GetClients"),
		readDesc(OpGetOAuth2ResServers, "listOAuth2ResourceServers", "OAuth2.GetResServers"),
		readDesc(OpGetManagedDevicesKSM, "getManagedDevicesKsm", "ServerTransportSettings.GetNumberOfManagedDevicesKSM"),
		readDesc(OpGetManagedDevicesAgentless, "getManagedDevicesAgentless", "ServerTransportSettings.GetNumberOfManagedDevicesAgentless"),

		readDesc(OpGetFileCatModCounter, "getFileCategoriesModCounter", "FileCategorizer2.GetCategoriesModificationCounter"),
		readDesc(OpGetFileCatSyncID, "getFileCategoriesSyncId", "FileCategorizer2.GetSyncId"),
		readDesc(OpGetFileCatRefPolicies, "getFileCategoryRefPolicies", "FileCategorizer2.GetRefPolicies"),
		deleteDesc(OpDeleteFileCategory, "deleteFileCategory", EvidenceDocumented, "FileCategorizer2.DeleteCategory"),

		readDesc(OpCheckMdmPkiEnabled, "getMdmPkiEnabled", "MdmCertCtrlApi.CheckPkiEnabled"),
		readDesc(OpGetMdmIssuanceSettings, "listMdmIssuanceSettings", "MdmCertCtrlApi.GetIssuanceSettings"),
		readDesc(OpGetMobileCommandsLibrary, "listMobileCommandsLibrary", "UserDevicesApi.GetCommandsLibrary"),
		readDesc(OpGetMobileSafeBrowserAutoinst, "getMobileSafeBrowserAutoinstall", "UserDevicesApi.GetSafeBrowserAutoinstallFlag"),
		readDesc(OpGetMobileNotAcceptedEulaIDs, "listMobileUnacceptedEulas", "UserDevicesApi.GetNotAcceptedEulaIds"),
		readDesc(OpGetMobileDevices, "listMobileDevices", "UserDevicesApi.GetDevices"),
		deleteDesc(OpDeleteMobileDevice, "deleteMobileDevice", EvidenceDocumented, "UserDevicesApi.DeleteDevice"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
