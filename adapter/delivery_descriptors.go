package kscapiadapter

import "time"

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

// DeliveryClosureDescriptors returns descriptors for W5 closure methods.
const (
	OpLicenseKeysAcquireKeyHosts                        Operation = "license_keys.acquire_key_hosts"
	OpLicenseKeysAdjustKey                              Operation = "license_keys.adjust_key"
	OpLicenseKeysCheckIfSaasLicenseIsValid              Operation = "license_keys.check_if_saas_license_is_valid"
	OpLicenseKeysDownloadKeyFiles                       Operation = "license_keys.download_key_files"
	OpLicenseKeysEnumKeys                               Operation = "license_keys.enum_keys"
	OpLicenseKeysGetKeyData                             Operation = "license_keys.get_key_data"
	OpLicenseKeysInstallKey                             Operation = "license_keys.install_key"
	OpLicenseKeysSaasTryToInstall                       Operation = "license_keys.saas_try_to_install"
	OpLicenseKeysSaasTryToUninstall                     Operation = "license_keys.saas_try_to_uninstall"
	OpLicenseKeysUninstallKey                           Operation = "license_keys.uninstall_key"
	OpPackagesAcceptEulas                               Operation = "packages.accept_eulas"
	OpPackagesAddExtendedSign                           Operation = "packages.add_extended_sign"
	OpPackagesAddExtendedSignAsync                      Operation = "packages.add_extended_sign_async"
	OpPackagesAllowSharedPrerequisitesInstallation      Operation = "packages.allow_shared_prerequisites_installation"
	OpPackagesCancelCreateExecutablePkg                 Operation = "packages.cancel_create_executable_pkg"
	OpPackagesCancelGetExecutablePkgFile                Operation = "packages.cancel_get_executable_pkg_file"
	OpPackagesCancelRecordNewPackage                    Operation = "packages.cancel_record_new_package"
	OpPackagesCancelUpdateBasesInPackages               Operation = "packages.cancel_update_bases_in_packages"
	OpPackagesCancelUpdateCleanerFileAsync              Operation = "packages.cancel_update_cleaner_file_async"
	OpPackagesCreateExecutablePkgAsync                  Operation = "packages.create_executable_pkg_async"
	OpPackagesGetEulaText                               Operation = "packages.get_eula_text"
	OpPackagesGetExecutablePkgFileAsync                 Operation = "packages.get_executable_pkg_file_async"
	OpPackagesGetIncompatibleAppsInfo                   Operation = "packages.get_incompatible_apps_info"
	OpPackagesGetIntranetFolderForNewPackage            Operation = "packages.get_intranet_folder_for_new_package"
	OpPackagesGetIntranetFolderForPackage               Operation = "packages.get_intranet_folder_for_package"
	OpPackagesGetKpdProfileString                       Operation = "packages.get_kpd_profile_string"
	OpPackagesGetLicenseKey                             Operation = "packages.get_license_key"
	OpPackagesGetLoginScript                            Operation = "packages.get_login_script"
	OpPackagesGetMoveRuleInfo                           Operation = "packages.get_move_rule_info"
	OpPackagesGetPackageInfo2                           Operation = "packages.get_package_info2"
	OpPackagesGetPackageInfo3                           Operation = "packages.get_package_info3"
	OpPackagesGetPackageInfoFromArchive                 Operation = "packages.get_package_info_from_archive"
	OpPackagesGetPackagePlugin                          Operation = "packages.get_package_plugin"
	OpPackagesGetRebootOptionsEx                        Operation = "packages.get_reboot_options_ex"
	OpPackagesGetUserAgreements                         Operation = "packages.get_user_agreements"
	OpPackagesIsPackagePublished                        Operation = "packages.is_package_published"
	OpPackagesPrePublishMobilePackage                   Operation = "packages.pre_publish_mobile_package"
	OpPackagesPrePublishMobilePackageForRemoteWebSrv    Operation = "packages.pre_publish_mobile_package_for_remote_web_srv"
	OpPackagesPublishMobileManifest                     Operation = "packages.publish_mobile_manifest"
	OpPackagesPublishMobilePackage                      Operation = "packages.publish_mobile_package"
	OpPackagesPublishStandaloneIosPackage               Operation = "packages.publish_standalone_ios_package"
	OpPackagesPublishStandalonePackage                  Operation = "packages.publish_standalone_package"
	OpPackagesPublishStandalonePackageForRemoteWebSrv   Operation = "packages.publish_standalone_package_for_remote_web_srv"
	OpPackagesReadKpdFile                               Operation = "packages.read_kpd_file"
	OpPackagesReadPkgCfgFile                            Operation = "packages.read_pkg_cfg_file"
	OpPackagesRecordNewPackage                          Operation = "packages.record_new_package"
	OpPackagesRecordNewPackage2                         Operation = "packages.record_new_package2"
	OpPackagesRecordNewPackage3                         Operation = "packages.record_new_package3"
	OpPackagesRecordNewPackage3Async                    Operation = "packages.record_new_package3_async"
	OpPackagesRecordNewPackageAsync                     Operation = "packages.record_new_package_async"
	OpPackagesRecordVapmPackageAsync                    Operation = "packages.record_vapm_package_async"
	OpPackagesRemovePackage2                            Operation = "packages.remove_package2"
	OpPackagesRenamePackage                             Operation = "packages.rename_package"
	OpPackagesResetDefaultServerSpecificSettings        Operation = "packages.reset_default_server_specific_settings"
	OpPackagesResolvePackageLcid                        Operation = "packages.resolve_package_lcid"
	OpPackagesRetranslateToVServerAsync                 Operation = "packages.retranslate_to_v_server_async"
	OpPackagesSS_GetNames                               Operation = "packages.ss_get_names"
	OpPackagesSS_Read                                   Operation = "packages.ss_read"
	OpPackagesSS_SectionOperation                       Operation = "packages.ss_section_operation"
	OpPackagesSS_Write                                  Operation = "packages.ss_write"
	OpPackagesSetLicenseKey                             Operation = "packages.set_license_key"
	OpPackagesSetRemoveIncompatibleApps                 Operation = "packages.set_remove_incompatible_apps"
	OpPackagesUnpublishMobilePackage                    Operation = "packages.unpublish_mobile_package"
	OpPackagesUpdateBasesInPackagesAsync                Operation = "packages.update_bases_in_packages_async"
	OpPackagesUpdateCleanerFileAsync2                   Operation = "packages.update_cleaner_file_async2"
	OpPackagesWriteKpdProfileString                     Operation = "packages.write_kpd_profile_string"
	OpPackagesWritePkgCfgFile                           Operation = "packages.write_pkg_cfg_file"
	OpTrafficManagerAddRestriction                      Operation = "traffic.add_restriction"
	OpTrafficManagerUpdateRestriction                   Operation = "traffic.update_restriction"
	OpUaControlGetDefaultUpdateAgentRegistrationInfo    Operation = "update_agents.get_default_update_agent_registration_info"
	OpUaControlGetUpdateAgentInfo                       Operation = "update_agents.get_update_agent_info"
	OpUaControlGetUpdateAgentsDisplayInfoForHost        Operation = "update_agents.get_update_agents_display_info_for_host"
	OpUaControlModifyUpdateAgent                        Operation = "update_agents.modify_update_agent"
	OpUaControlRegisterDmzGateway                       Operation = "update_agents.register_dmz_gateway"
	OpUaControlRegisterUpdateAgent                      Operation = "update_agents.register_update_agent"
	OpUaControlUnregisterUpdateAgent                    Operation = "update_agents.unregister_update_agent"
	OpUpdatesRemoveUpdates                              Operation = "updates.remove_updates"
	OpUpdatesRemoveUpdatesCancel                        Operation = "updates.remove_updates_cancel"
	OpVapmControlAcceptEulas                            Operation = "vapm.accept_eulas"
	OpVapmControlCancelDeleteFilesForUpdates            Operation = "vapm.cancel_delete_files_for_updates"
	OpVapmControlCancelDownloadPatch                    Operation = "vapm.cancel_download_patch"
	OpVapmControlChangeApproval                         Operation = "vapm.change_approval"
	OpVapmControlChangeVulnerabilityIgnorance           Operation = "vapm.change_vulnerability_ignorance"
	OpVapmControlDeclineEulas                           Operation = "vapm.decline_eulas"
	OpVapmControlDeleteFilesForAll3rdPartyUpdates       Operation = "vapm.delete_files_for_all3rd_party_updates"
	OpVapmControlDeleteFilesForAllMicrosoftUpdates      Operation = "vapm.delete_files_for_all_microsoft_updates"
	OpVapmControlDeleteFilesForAllUpdates               Operation = "vapm.delete_files_for_all_updates"
	OpVapmControlDeleteFilesForUpdates                  Operation = "vapm.delete_files_for_updates"
	OpVapmControlDownloadPatchAsync                     Operation = "vapm.download_patch_async"
	OpVapmControlGetDownloadPatchDataChunk              Operation = "vapm.get_download_patch_data_chunk"
	OpVapmControlGetDownloadPatchResult                 Operation = "vapm.get_download_patch_result"
	OpVapmControlGetEulaParams                          Operation = "vapm.get_eula_params"
	OpVapmControlGetEulasIdsForPatchPrerequisites       Operation = "vapm.get_eulas_ids_for_patch_prerequisites"
	OpVapmControlGetEulasIdsForUpdates                  Operation = "vapm.get_eulas_ids_for_updates"
	OpVapmControlGetEulasIdsForVulnerabilitiesPatches   Operation = "vapm.get_eulas_ids_for_vulnerabilities_patches"
	OpVapmControlGetEulasIdsForVulnerabilitiesPatches2  Operation = "vapm.get_eulas_ids_for_vulnerabilities_patches2"
	OpVapmControlGetEulasInfo                           Operation = "vapm.get_eulas_info"
	OpVapmControlGetPendingRulesTasks                   Operation = "vapm.get_pending_rules_tasks"
	OpVapmControlGetSupportedLcidsForPatchPrerequisites Operation = "vapm.get_supported_lcids_for_patch_prerequisites"
	OpVapmControlGetUpdateSupportedLanguagesFilter      Operation = "vapm.get_update_supported_languages_filter"
	OpVapmControlInitiateDownload                       Operation = "vapm.initiate_download"
	OpVapmControlSetPackagesToFixVulnerability          Operation = "vapm.set_packages_to_fix_vulnerability"
)

func DeliveryClosureDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		updateDesc(OpKLEVerControlChangeCreatePackage, "changeCreatePackage", BlastRadiusTarget, "KLEVerControl.ChangeCreatePackage"),
		execDesc(OpKLEVerControlDownloadDistributiveAsync, "downloadDistributiveAsync", DurationAsyncAction, "KLEVerControl.DownloadDistributiveAsync"),
		execDesc(OpKLEVerControlCancelDownloadDistributive, "cancelDownloadDistributive", DurationBounded, "KLEVerControl.CancelDownloadDistributive"),
		readDesc(OpKLEVerControlGetDownloadDistributiveResult, "getDownloadDistributiveResult", "KLEVerControl.GetDownloadDistributiveResult"),
		readDesc(OpPackagesIsPackagePublished, "isPackagePublished", "PackagesApi.IsPackagePublished"),
		updateDesc(OpPackagesPublishStandalonePackage, "publishStandalonePackage", BlastRadiusTarget, "PackagesApi.PublishStandalonePackage"),
		updateDesc(OpPackagesPublishStandalonePackageForRemoteWebSrv, "publishStandalonePackageForRemoteWebSrv", BlastRadiusTarget, "PackagesApi.PublishStandalonePackageForRemoteWebSrv"),
		updateDesc(OpPackagesPublishMobileManifest, "publishMobileManifest", BlastRadiusTarget, "PackagesApi.PublishMobileManifest"),
		updateDesc(OpPackagesPrePublishMobilePackage, "prePublishMobilePackage", BlastRadiusTarget, "PackagesApi.PrePublishMobilePackage"),
		updateDesc(OpPackagesPrePublishMobilePackageForRemoteWebSrv, "prePublishMobilePackageForRemoteWebSrv", BlastRadiusTarget, "PackagesApi.PrePublishMobilePackageForRemoteWebSrv"),
		updateDesc(OpPackagesPublishMobilePackage, "publishMobilePackage", BlastRadiusTarget, "PackagesApi.PublishMobilePackage"),
		deleteDesc(OpPackagesUnpublishMobilePackage, "unpublishMobilePackage", EvidenceDocumented, "PackagesApi.UnpublishMobilePackage"),
		execDesc(OpPackagesCancelRecordNewPackage, "cancelRecordNewPackage", DurationBounded, "PackagesApi.CancelRecordNewPackage"),
		updateDesc(OpPackagesAllowSharedPrerequisitesInstallation, "allowSharedPrerequisitesInstallation", BlastRadiusTarget, "PackagesApi.AllowSharedPrerequisitesInstallation"),
		updateDesc(OpPackagesResolvePackageLcid, "resolvePackageLcid", BlastRadiusTarget, "PackagesApi.ResolvePackageLcid"),
		readDesc(OpPackagesGetUserAgreements, "getUserAgreements", "PackagesApi.GetUserAgreements"),
		updateDesc(OpPackagesRecordVapmPackageAsync, "recordVapmPackageAsync", BlastRadiusTarget, "PackagesApi.RecordVapmPackageAsync"),
		updateDesc(OpPackagesRenamePackage, "renamePackage", BlastRadiusTarget, "PackagesApi.RenamePackage"),
		readDesc(OpPackagesGetIntranetFolderForNewPackage, "getIntranetFolderForNewPackage", "PackagesApi.GetIntranetFolderForNewPackage"),
		updateDesc(OpPackagesRecordNewPackage, "recordNewPackage", BlastRadiusTarget, "PackagesApi.RecordNewPackage"),
		updateDesc(OpPackagesRecordNewPackage2, "recordNewPackage2", BlastRadiusTarget, "PackagesApi.RecordNewPackage2"),
		readDesc(OpPackagesGetIntranetFolderForPackage, "getIntranetFolderForPackage", "PackagesApi.GetIntranetFolderForPackage"),
		readDesc(OpPackagesSS_Read, "sS_Read", "PackagesApi.SS_Read"),
		updateDesc(OpPackagesSS_Write, "sS_Write", BlastRadiusTarget, "PackagesApi.SS_Write"),
		updateDesc(OpPackagesSS_SectionOperation, "sS_SectionOperation", BlastRadiusTarget, "PackagesApi.SS_SectionOperation"),
		readDesc(OpPackagesSS_GetNames, "sS_GetNames", "PackagesApi.SS_GetNames"),
		deleteDesc(OpPackagesRemovePackage2, "removePackage2", EvidenceDocumented, "PackagesApi.RemovePackage2"),
		readDesc(OpPackagesGetLoginScript, "getLoginScript", "PackagesApi.GetLoginScript"),
		readDesc(OpPackagesGetLicenseKey, "getLicenseKey", "PackagesApi.GetLicenseKey"),
		updateDesc(OpPackagesSetLicenseKey, "setLicenseKey", BlastRadiusTarget, "PackagesApi.SetLicenseKey"),
		readDesc(OpPackagesReadPkgCfgFile, "readPkgCfgFile", "PackagesApi.ReadPkgCfgFile"),
		updateDesc(OpPackagesWritePkgCfgFile, "writePkgCfgFile", BlastRadiusTarget, "PackagesApi.WritePkgCfgFile"),
		readDesc(OpPackagesReadKpdFile, "readKpdFile", "PackagesApi.ReadKpdFile"),
		readDesc(OpPackagesGetKpdProfileString, "getKpdProfileString", "PackagesApi.GetKpdProfileString"),
		updateDesc(OpPackagesWriteKpdProfileString, "writeKpdProfileString", BlastRadiusTarget, "PackagesApi.WriteKpdProfileString"),
		readDesc(OpPackagesGetRebootOptionsEx, "getRebootOptionsEx", "PackagesApi.GetRebootOptionsEx"),
		updateDesc(OpPackagesRecordNewPackageAsync, "recordNewPackageAsync", BlastRadiusTarget, "PackagesApi.RecordNewPackageAsync"),
		readDesc(OpPackagesGetIncompatibleAppsInfo, "getIncompatibleAppsInfo", "PackagesApi.GetIncompatibleAppsInfo"),
		updateDesc(OpPackagesSetRemoveIncompatibleApps, "setRemoveIncompatibleApps", BlastRadiusTarget, "PackagesApi.SetRemoveIncompatibleApps"),
		updateDesc(OpPackagesCreateExecutablePkgAsync, "createExecutablePkgAsync", BlastRadiusTarget, "PackagesApi.CreateExecutablePkgAsync"),
		execDesc(OpPackagesCancelCreateExecutablePkg, "cancelCreateExecutablePkg", DurationBounded, "PackagesApi.CancelCreateExecutablePkg"),
		readDesc(OpPackagesGetPackageInfo2, "getPackageInfo2", "PackagesApi.GetPackageInfo2"),
		updateDesc(OpPackagesUpdateBasesInPackagesAsync, "updateBasesInPackagesAsync", BlastRadiusTarget, "PackagesApi.UpdateBasesInPackagesAsync"),
		execDesc(OpPackagesCancelUpdateBasesInPackages, "cancelUpdateBasesInPackages", DurationBounded, "PackagesApi.CancelUpdateBasesInPackages"),
		execDesc(OpPackagesRetranslateToVServerAsync, "retranslateToVServerAsync", DurationAsyncAction, "PackagesApi.RetranslateToVServerAsync"),
		readDesc(OpPackagesGetMoveRuleInfo, "getMoveRuleInfo", "PackagesApi.GetMoveRuleInfo"),
		readDesc(OpPackagesGetExecutablePkgFileAsync, "getExecutablePkgFileAsync", "PackagesApi.GetExecutablePkgFileAsync"),
		execDesc(OpPackagesCancelGetExecutablePkgFile, "cancelGetExecutablePkgFile", DurationBounded, "PackagesApi.CancelGetExecutablePkgFile"),
		readDesc(OpPackagesGetEulaText, "getEulaText", "PackagesApi.GetEulaText"),
		updateDesc(OpPackagesAcceptEulas, "acceptEulas", BlastRadiusTarget, "PackagesApi.AcceptEulas"),
		updateDesc(OpPackagesResetDefaultServerSpecificSettings, "resetDefaultServerSpecificSettings", BlastRadiusTarget, "PackagesApi.ResetDefaultServerSpecificSettings"),
		updateDesc(OpPackagesAddExtendedSign, "addExtendedSign", BlastRadiusTarget, "PackagesApi.AddExtendedSign"),
		updateDesc(OpPackagesAddExtendedSignAsync, "addExtendedSignAsync", BlastRadiusTarget, "PackagesApi.AddExtendedSignAsync"),
		readDesc(OpPackagesGetPackageInfoFromArchive, "getPackageInfoFromArchive", "PackagesApi.GetPackageInfoFromArchive"),
		updateDesc(OpPackagesRecordNewPackage3, "recordNewPackage3", BlastRadiusTarget, "PackagesApi.RecordNewPackage3"),
		updateDesc(OpPackagesRecordNewPackage3Async, "recordNewPackage3Async", BlastRadiusTarget, "PackagesApi.RecordNewPackage3Async"),
		readDesc(OpPackagesGetPackagePlugin, "getPackagePlugin", "PackagesApi.GetPackagePlugin"),
		updateDesc(OpPackagesUpdateCleanerFileAsync2, "updateCleanerFileAsync2", BlastRadiusTarget, "PackagesApi.UpdateCleanerFileAsync2"),
		execDesc(OpPackagesCancelUpdateCleanerFileAsync, "cancelUpdateCleanerFileAsync", DurationAsyncAction, "PackagesApi.CancelUpdateCleanerFileAsync"),
		readDesc(OpPackagesGetPackageInfo3, "getPackageInfo3", "PackagesApi.GetPackageInfo3"),
		updateDesc(OpPackagesPublishStandaloneIosPackage, "publishStandaloneIosPackage", BlastRadiusTarget, "PackagesApi.PublishStandaloneIosPackage"),
		readDesc(OpPatchParametersGetTemplate, "getTemplate", "PatchParameters.GetTemplate"),
		updateDesc(OpPatchParametersSetValues, "setValues", BlastRadiusTarget, "PatchParameters.SetValues"),
		readDesc(OpPatchParametersGetValues, "getValues", "PatchParameters.GetValues"),
		updateDesc(OpPatchParametersSetValuesByPkg, "setValuesByPkg", BlastRadiusTarget, "PatchParameters.SetValuesByPkg"),
		readDesc(OpPatchParametersGetValuesByPkg, "getValuesByPkg", "PatchParameters.GetValuesByPkg"),
		updateDesc(OpAKPatchesApprovePatch, "approvePatch", BlastRadiusTarget, "AKPatches.ApprovePatch"),
		updateDesc(OpAKPatchesForbidPatch, "forbidPatch", BlastRadiusTarget, "AKPatches.ForbidPatch"),
		updateDesc(OpIVapmSrvServiceSetProductAutoUpdateState, "setProductAutoUpdateState", BlastRadiusTarget, "IVapmSrvService.SetProductAutoUpdateState"),
		updateDesc(OpTrafficManagerAddRestriction, "addRestriction", BlastRadiusTarget, "TrafficManager.AddRestriction"),
		updateDesc(OpTrafficManagerUpdateRestriction, "updateRestriction", BlastRadiusTarget, "TrafficManager.UpdateRestriction"),
		readDesc(OpUaControlGetDefaultUpdateAgentRegistrationInfo, "getDefaultUpdateAgentRegistrationInfo", "UaControl.GetDefaultUpdateAgentRegistrationInfo"),
		updateDesc(OpUaControlRegisterUpdateAgent, "registerUpdateAgent", BlastRadiusTarget, "UaControl.RegisterUpdateAgent"),
		updateDesc(OpUaControlModifyUpdateAgent, "modifyUpdateAgent", BlastRadiusTarget, "UaControl.ModifyUpdateAgent"),
		deleteDesc(OpUaControlUnregisterUpdateAgent, "unregisterUpdateAgent", EvidenceDocumented, "UaControl.UnregisterUpdateAgent"),
		readDesc(OpUaControlGetUpdateAgentInfo, "getUpdateAgentInfo", "UaControl.GetUpdateAgentInfo"),
		readDesc(OpUaControlGetUpdateAgentsDisplayInfoForHost, "getUpdateAgentsDisplayInfoForHost", "UaControl.GetUpdateAgentsDisplayInfoForHost"),
		updateDesc(OpUaControlRegisterDmzGateway, "registerDmzGateway", BlastRadiusTarget, "UaControl.RegisterDmzGateway"),
		deleteDesc(OpUpdatesRemoveUpdates, "removeUpdates", EvidenceDocumented, "Updates.RemoveUpdates"),
		deleteDesc(OpUpdatesRemoveUpdatesCancel, "removeUpdatesCancel", EvidenceDocumented, "Updates.RemoveUpdatesCancel"),
		updateDesc(OpUpdCompsUpdateAsync, "updateAsync", BlastRadiusTarget, "UpdComps.UpdateAsync"),
		updateDesc(OpUpdCompsAsyncUpdate, "asyncUpdate", BlastRadiusTarget, "UpdComps.AsyncUpdate"),
		execDesc(OpUpdCompsStop, "stop", DurationBounded, "UpdComps.Stop"),
		readDesc(OpVapmControlGetEulasIdsForPatchPrerequisites, "getEulasIdsForPatchPrerequisites", "VapmControlApi.GetEulasIdsForPatchPrerequisites"),
		readDesc(OpVapmControlGetSupportedLcidsForPatchPrerequisites, "getSupportedLcidsForPatchPrerequisites", "VapmControlApi.GetSupportedLcidsForPatchPrerequisites"),
		execDesc(OpVapmControlDownloadPatchAsync, "downloadPatchAsync", DurationAsyncAction, "VapmControlApi.DownloadPatchAsync"),
		execDesc(OpVapmControlCancelDownloadPatch, "cancelDownloadPatch", DurationBounded, "VapmControlApi.CancelDownloadPatch"),
		readDesc(OpVapmControlGetDownloadPatchResult, "getDownloadPatchResult", "VapmControlApi.GetDownloadPatchResult"),
		readDesc(OpVapmControlGetDownloadPatchDataChunk, "getDownloadPatchDataChunk", "VapmControlApi.GetDownloadPatchDataChunk"),
		deleteDesc(OpVapmControlDeleteFilesForUpdates, "deleteFilesForUpdates", EvidenceDocumented, "VapmControlApi.DeleteFilesForUpdates"),
		deleteDesc(OpVapmControlDeleteFilesForAllMicrosoftUpdates, "deleteFilesForAllMicrosoftUpdates", EvidenceDocumented, "VapmControlApi.DeleteFilesForAllMicrosoftUpdates"),
		deleteDesc(OpVapmControlDeleteFilesForAll3rdPartyUpdates, "deleteFilesForAll3rdPartyUpdates", EvidenceDocumented, "VapmControlApi.DeleteFilesForAll3rdPartyUpdates"),
		deleteDesc(OpVapmControlDeleteFilesForAllUpdates, "deleteFilesForAllUpdates", EvidenceDocumented, "VapmControlApi.DeleteFilesForAllUpdates"),
		execDesc(OpVapmControlCancelDeleteFilesForUpdates, "cancelDeleteFilesForUpdates", DurationBounded, "VapmControlApi.CancelDeleteFilesForUpdates"),
		execDesc(OpVapmControlInitiateDownload, "initiateDownload", DurationBounded, "VapmControlApi.InitiateDownload"),
		readDesc(OpVapmControlGetUpdateSupportedLanguagesFilter, "getUpdateSupportedLanguagesFilter", "VapmControlApi.GetUpdateSupportedLanguagesFilter"),
		readDesc(OpVapmControlGetPendingRulesTasks, "getPendingRulesTasks", "VapmControlApi.GetPendingRulesTasks"),
		updateDesc(OpVapmControlChangeApproval, "changeApproval", BlastRadiusTarget, "VapmControlApi.ChangeApproval"),
		readDesc(OpVapmControlGetEulasIdsForUpdates, "getEulasIdsForUpdates", "VapmControlApi.GetEulasIdsForUpdates"),
		readDesc(OpVapmControlGetEulaParams, "getEulaParams", "VapmControlApi.GetEulaParams"),
		readDesc(OpVapmControlGetEulasInfo, "getEulasInfo", "VapmControlApi.GetEulasInfo"),
		updateDesc(OpVapmControlAcceptEulas, "acceptVapmEulas", BlastRadiusTarget, "VapmControlApi.AcceptEulas"),
		deleteDesc(OpVapmControlDeclineEulas, "declineEulas", EvidenceDocumented, "VapmControlApi.DeclineEulas"),
		updateDesc(OpVapmControlChangeVulnerabilityIgnorance, "changeVulnerabilityIgnorance", BlastRadiusTarget, "VapmControlApi.ChangeVulnerabilityIgnorance"),
		updateDesc(OpVapmControlSetPackagesToFixVulnerability, "setPackagesToFixVulnerability", BlastRadiusTarget, "VapmControlApi.SetPackagesToFixVulnerability"),
		readDesc(OpVapmControlGetEulasIdsForVulnerabilitiesPatches, "getEulasIdsForVulnerabilitiesPatches", "VapmControlApi.GetEulasIdsForVulnerabilitiesPatches"),
		readDesc(OpVapmControlGetEulasIdsForVulnerabilitiesPatches2, "getEulasIdsForVulnerabilitiesPatches2", "VapmControlApi.GetEulasIdsForVulnerabilitiesPatches2"),
		updateDesc(OpInvLicenseProductsAddLicenseProduct, "addLicenseProduct", BlastRadiusTarget, "InvLicenseProducts.AddLicenseProduct"),
		updateDesc(OpInvLicenseProductsUpdateLicenseProduct, "updateLicenseProduct", BlastRadiusTarget, "InvLicenseProducts.UpdateLicenseProduct"),
		updateDesc(OpInvLicenseProductsAddLicenseKey, "addLicenseKey", BlastRadiusTarget, "InvLicenseProducts.AddLicenseKey"),
		updateDesc(OpInvLicenseProductsUpdateLicenseKey, "updateLicenseKey", BlastRadiusTarget, "InvLicenseProducts.UpdateLicenseKey"),
		deleteDesc(OpInvLicenseProductsDeleteLicenseKey, "deleteLicenseKey", EvidenceDocumented, "InvLicenseProducts.DeleteLicenseKey"),
		execDesc(OpLicenseInfoSyncSynchronizeLicInfo2, "synchronizeLicInfo2", DurationBounded, "LicenseInfoSync.SynchronizeLicInfo2"),
		execDesc(OpLicenseInfoSyncTryToUnistallLicense, "tryToUnistallLicense", DurationBounded, "LicenseInfoSync.TryToUnistallLicense"),
		readDesc(OpLicenseInfoSyncIsLicForSaasValid2, "isLicForSaasValid2", "LicenseInfoSync.IsLicForSaasValid2"),
		execDesc(OpLicenseInfoSyncTryToInstallLicForSaas2, "tryToInstallLicForSaas2", DurationBounded, "LicenseInfoSync.TryToInstallLicForSaas2"),
		readDesc(OpLicenseInfoSyncIsPCloudKey, "isPCloudKey", "LicenseInfoSync.IsPCloudKey"),
		readDesc(OpLicenseInfoSyncIsPCloudKey2, "isPCloudKey2", "LicenseInfoSync.IsPCloudKey2"),
		readDesc(OpLicenseInfoSyncAcquireKeysForProductOnHost, "acquireKeysForProductOnHost", "LicenseInfoSync.AcquireKeysForProductOnHost"),
		readDesc(OpLicenseInfoSyncAcquireKeysForProductOnHost2, "acquireKeysForProductOnHost2", "LicenseInfoSync.AcquireKeysForProductOnHost2"),
		readDesc(OpLicenseInfoSyncGetKeyDataForHost, "getKeyDataForHost", "LicenseInfoSync.GetKeyDataForHost"),
		updateDesc(OpLicenseKeysInstallKey, "installKey", BlastRadiusTarget, "LicenseKeys.InstallKey"),
		updateDesc(OpLicenseKeysUninstallKey, "uninstallKey", BlastRadiusTarget, "LicenseKeys.UninstallKey"),
		readDesc(OpLicenseKeysGetKeyData, "getKeyData", "LicenseKeys.GetKeyData"),
		readDesc(OpLicenseKeysEnumKeys, "enumKeys", "LicenseKeys.EnumKeys"),
		execDesc(OpLicenseKeysAcquireKeyHosts, "acquireKeyHosts", DurationBounded, "LicenseKeys.AcquireKeyHosts"),
		readDesc(OpLicenseKeysCheckIfSaasLicenseIsValid, "checkIfSaasLicenseIsValid", "LicenseKeys.CheckIfSaasLicenseIsValid"),
		updateDesc(OpLicenseKeysSaasTryToInstall, "saasTryToInstall", BlastRadiusTarget, "LicenseKeys.SaasTryToInstall"),
		updateDesc(OpLicenseKeysSaasTryToUninstall, "saasTryToUninstall", BlastRadiusTarget, "LicenseKeys.SaasTryToUninstall"),
		updateDesc(OpLicenseKeysAdjustKey, "adjustKey", BlastRadiusTarget, "LicenseKeys.AdjustKey"),
		execDesc(OpLicenseKeysDownloadKeyFiles, "downloadKeyFiles", DurationBounded, "LicenseKeys.DownloadKeyFiles"),
	}
	for i := range raw {
		if raw[i].Duration == DurationAsyncAction && raw[i].MaxWait == 0 {
			raw[i].MaxWait = 120 * time.Second
		}
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
