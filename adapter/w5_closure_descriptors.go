package kscapiadapter

import "time"

// W5 closure canonical dotted Operation IDs.
const (
	OpW5KLEVerControlChangeCreatePackage                  Operation = "distributives.change_create_package"
	OpW5KLEVerControlDownloadDistributiveAsync            Operation = "distributives.download_distributive_async"
	OpW5KLEVerControlCancelDownloadDistributive           Operation = "distributives.cancel_download_distributive"
	OpW5KLEVerControlGetDownloadDistributiveResult        Operation = "distributives.get_download_distributive_result"
	OpW5PackagesIsPackagePublished                        Operation = "packages.is_package_published"
	OpW5PackagesPublishStandalonePackage                  Operation = "packages.publish_standalone_package"
	OpW5PackagesPublishStandalonePackageForRemoteWebSrv   Operation = "packages.publish_standalone_package_for_remote_web_srv"
	OpW5PackagesPublishMobileManifest                     Operation = "packages.publish_mobile_manifest"
	OpW5PackagesPrePublishMobilePackage                   Operation = "packages.pre_publish_mobile_package"
	OpW5PackagesPrePublishMobilePackageForRemoteWebSrv    Operation = "packages.pre_publish_mobile_package_for_remote_web_srv"
	OpW5PackagesPublishMobilePackage                      Operation = "packages.publish_mobile_package"
	OpW5PackagesUnpublishMobilePackage                    Operation = "packages.unpublish_mobile_package"
	OpW5PackagesCancelRecordNewPackage                    Operation = "packages.cancel_record_new_package"
	OpW5PackagesAllowSharedPrerequisitesInstallation      Operation = "packages.allow_shared_prerequisites_installation"
	OpW5PackagesResolvePackageLcid                        Operation = "packages.resolve_package_lcid"
	OpW5PackagesGetUserAgreements                         Operation = "packages.get_user_agreements"
	OpW5PackagesRecordVapmPackageAsync                    Operation = "packages.record_vapm_package_async"
	OpW5PackagesRenamePackage                             Operation = "packages.rename_package"
	OpW5PackagesGetIntranetFolderForNewPackage            Operation = "packages.get_intranet_folder_for_new_package"
	OpW5PackagesRecordNewPackage                          Operation = "packages.record_new_package"
	OpW5PackagesRecordNewPackage2                         Operation = "packages.record_new_package2"
	OpW5PackagesGetIntranetFolderForPackage               Operation = "packages.get_intranet_folder_for_package"
	OpW5PackagesSS_Read                                   Operation = "packages.ss_read"
	OpW5PackagesSS_Write                                  Operation = "packages.ss_write"
	OpW5PackagesSS_SectionOperation                       Operation = "packages.ss_section_operation"
	OpW5PackagesSS_GetNames                               Operation = "packages.ss_get_names"
	OpW5PackagesRemovePackage2                            Operation = "packages.remove_package2"
	OpW5PackagesGetLoginScript                            Operation = "packages.get_login_script"
	OpW5PackagesGetLicenseKey                             Operation = "packages.get_license_key"
	OpW5PackagesSetLicenseKey                             Operation = "packages.set_license_key"
	OpW5PackagesReadPkgCfgFile                            Operation = "packages.read_pkg_cfg_file"
	OpW5PackagesWritePkgCfgFile                           Operation = "packages.write_pkg_cfg_file"
	OpW5PackagesReadKpdFile                               Operation = "packages.read_kpd_file"
	OpW5PackagesGetKpdProfileString                       Operation = "packages.get_kpd_profile_string"
	OpW5PackagesWriteKpdProfileString                     Operation = "packages.write_kpd_profile_string"
	OpW5PackagesGetRebootOptionsEx                        Operation = "packages.get_reboot_options_ex"
	OpW5PackagesRecordNewPackageAsync                     Operation = "packages.record_new_package_async"
	OpW5PackagesGetIncompatibleAppsInfo                   Operation = "packages.get_incompatible_apps_info"
	OpW5PackagesSetRemoveIncompatibleApps                 Operation = "packages.set_remove_incompatible_apps"
	OpW5PackagesCreateExecutablePkgAsync                  Operation = "packages.create_executable_pkg_async"
	OpW5PackagesCancelCreateExecutablePkg                 Operation = "packages.cancel_create_executable_pkg"
	OpW5PackagesGetPackageInfo2                           Operation = "packages.get_package_info2"
	OpW5PackagesUpdateBasesInPackagesAsync                Operation = "packages.update_bases_in_packages_async"
	OpW5PackagesCancelUpdateBasesInPackages               Operation = "packages.cancel_update_bases_in_packages"
	OpW5PackagesRetranslateToVServerAsync                 Operation = "packages.retranslate_to_v_server_async"
	OpW5PackagesGetMoveRuleInfo                           Operation = "packages.get_move_rule_info"
	OpW5PackagesGetExecutablePkgFileAsync                 Operation = "packages.get_executable_pkg_file_async"
	OpW5PackagesCancelGetExecutablePkgFile                Operation = "packages.cancel_get_executable_pkg_file"
	OpW5PackagesGetEulaText                               Operation = "packages.get_eula_text"
	OpW5PackagesAcceptEulas                               Operation = "packages.accept_eulas"
	OpW5PackagesResetDefaultServerSpecificSettings        Operation = "packages.reset_default_server_specific_settings"
	OpW5PackagesAddExtendedSign                           Operation = "packages.add_extended_sign"
	OpW5PackagesAddExtendedSignAsync                      Operation = "packages.add_extended_sign_async"
	OpW5PackagesGetPackageInfoFromArchive                 Operation = "packages.get_package_info_from_archive"
	OpW5PackagesRecordNewPackage3                         Operation = "packages.record_new_package3"
	OpW5PackagesRecordNewPackage3Async                    Operation = "packages.record_new_package3_async"
	OpW5PackagesGetPackagePlugin                          Operation = "packages.get_package_plugin"
	OpW5PackagesUpdateCleanerFileAsync2                   Operation = "packages.update_cleaner_file_async2"
	OpW5PackagesCancelUpdateCleanerFileAsync              Operation = "packages.cancel_update_cleaner_file_async"
	OpW5PackagesGetPackageInfo3                           Operation = "packages.get_package_info3"
	OpW5PackagesPublishStandaloneIosPackage               Operation = "packages.publish_standalone_ios_package"
	OpW5PatchParametersGetTemplate                        Operation = "patch_parameters.get_template"
	OpW5PatchParametersSetValues                          Operation = "patch_parameters.set_values"
	OpW5PatchParametersGetValues                          Operation = "patch_parameters.get_values"
	OpW5PatchParametersSetValuesByPkg                     Operation = "patch_parameters.set_values_by_pkg"
	OpW5PatchParametersGetValuesByPkg                     Operation = "patch_parameters.get_values_by_pkg"
	OpW5AKPatchesApprovePatch                             Operation = "patches.approve_patch"
	OpW5AKPatchesForbidPatch                              Operation = "patches.forbid_patch"
	OpW5IVapmSrvServiceSetProductAutoUpdateState          Operation = "vapm_service.set_product_auto_update_state"
	OpW5TrafficManagerAddRestriction                      Operation = "traffic.add_restriction"
	OpW5TrafficManagerUpdateRestriction                   Operation = "traffic.update_restriction"
	OpW5UaControlGetDefaultUpdateAgentRegistrationInfo    Operation = "update_agents.get_default_update_agent_registration_info"
	OpW5UaControlRegisterUpdateAgent                      Operation = "update_agents.register_update_agent"
	OpW5UaControlModifyUpdateAgent                        Operation = "update_agents.modify_update_agent"
	OpW5UaControlUnregisterUpdateAgent                    Operation = "update_agents.unregister_update_agent"
	OpW5UaControlGetUpdateAgentInfo                       Operation = "update_agents.get_update_agent_info"
	OpW5UaControlGetUpdateAgentsDisplayInfoForHost        Operation = "update_agents.get_update_agents_display_info_for_host"
	OpW5UaControlRegisterDmzGateway                       Operation = "update_agents.register_dmz_gateway"
	OpW5UpdatesRemoveUpdates                              Operation = "updates.remove_updates"
	OpW5UpdatesRemoveUpdatesCancel                        Operation = "updates.remove_updates_cancel"
	OpW5UpdCompsUpdateAsync                               Operation = "component_updates.update_async"
	OpW5UpdCompsAsyncUpdate                               Operation = "component_updates.async_update"
	OpW5UpdCompsStop                                      Operation = "component_updates.stop"
	OpW5VapmControlGetEulasIdsForPatchPrerequisites       Operation = "vapm.get_eulas_ids_for_patch_prerequisites"
	OpW5VapmControlGetSupportedLcidsForPatchPrerequisites Operation = "vapm.get_supported_lcids_for_patch_prerequisites"
	OpW5VapmControlDownloadPatchAsync                     Operation = "vapm.download_patch_async"
	OpW5VapmControlCancelDownloadPatch                    Operation = "vapm.cancel_download_patch"
	OpW5VapmControlGetDownloadPatchResult                 Operation = "vapm.get_download_patch_result"
	OpW5VapmControlGetDownloadPatchDataChunk              Operation = "vapm.get_download_patch_data_chunk"
	OpW5VapmControlDeleteFilesForUpdates                  Operation = "vapm.delete_files_for_updates"
	OpW5VapmControlDeleteFilesForAllMicrosoftUpdates      Operation = "vapm.delete_files_for_all_microsoft_updates"
	OpW5VapmControlDeleteFilesForAll3rdPartyUpdates       Operation = "vapm.delete_files_for_all3rd_party_updates"
	OpW5VapmControlDeleteFilesForAllUpdates               Operation = "vapm.delete_files_for_all_updates"
	OpW5VapmControlCancelDeleteFilesForUpdates            Operation = "vapm.cancel_delete_files_for_updates"
	OpW5VapmControlInitiateDownload                       Operation = "vapm.initiate_download"
	OpW5VapmControlGetUpdateSupportedLanguagesFilter      Operation = "vapm.get_update_supported_languages_filter"
	OpW5VapmControlGetPendingRulesTasks                   Operation = "vapm.get_pending_rules_tasks"
	OpW5VapmControlChangeApproval                         Operation = "vapm.change_approval"
	OpW5VapmControlGetEulasIdsForUpdates                  Operation = "vapm.get_eulas_ids_for_updates"
	OpW5VapmControlGetEulaParams                          Operation = "vapm.get_eula_params"
	OpW5VapmControlGetEulasInfo                           Operation = "vapm.get_eulas_info"
	OpW5VapmControlAcceptEulas                            Operation = "vapm.accept_eulas"
	OpW5VapmControlDeclineEulas                           Operation = "vapm.decline_eulas"
	OpW5VapmControlChangeVulnerabilityIgnorance           Operation = "vapm.change_vulnerability_ignorance"
	OpW5VapmControlSetPackagesToFixVulnerability          Operation = "vapm.set_packages_to_fix_vulnerability"
	OpW5VapmControlGetEulasIdsForVulnerabilitiesPatches   Operation = "vapm.get_eulas_ids_for_vulnerabilities_patches"
	OpW5VapmControlGetEulasIdsForVulnerabilitiesPatches2  Operation = "vapm.get_eulas_ids_for_vulnerabilities_patches2"
	OpW5InvLicenseProductsAddLicenseProduct               Operation = "inv_license_products.add_license_product"
	OpW5InvLicenseProductsUpdateLicenseProduct            Operation = "inv_license_products.update_license_product"
	OpW5InvLicenseProductsAddLicenseKey                   Operation = "inv_license_products.add_license_key"
	OpW5InvLicenseProductsUpdateLicenseKey                Operation = "inv_license_products.update_license_key"
	OpW5InvLicenseProductsDeleteLicenseKey                Operation = "inv_license_products.delete_license_key"
	OpW5LicenseInfoSyncSynchronizeLicInfo2                Operation = "license_sync.synchronize_lic_info2"
	OpW5LicenseInfoSyncTryToUnistallLicense               Operation = "license_sync.try_to_unistall_license"
	OpW5LicenseInfoSyncIsLicForSaasValid2                 Operation = "license_sync.is_lic_for_saas_valid2"
	OpW5LicenseInfoSyncTryToInstallLicForSaas2            Operation = "license_sync.try_to_install_lic_for_saas2"
	OpW5LicenseInfoSyncIsPCloudKey                        Operation = "license_sync.is_p_cloud_key"
	OpW5LicenseInfoSyncIsPCloudKey2                       Operation = "license_sync.is_p_cloud_key2"
	OpW5LicenseInfoSyncAcquireKeysForProductOnHost        Operation = "license_sync.acquire_keys_for_product_on_host"
	OpW5LicenseInfoSyncAcquireKeysForProductOnHost2       Operation = "license_sync.acquire_keys_for_product_on_host2"
	OpW5LicenseInfoSyncGetKeyDataForHost                  Operation = "license_sync.get_key_data_for_host"
	OpW5LicenseKeysInstallKey                             Operation = "license_keys.install_key"
	OpW5LicenseKeysUninstallKey                           Operation = "license_keys.uninstall_key"
	OpW5LicenseKeysGetKeyData                             Operation = "license_keys.get_key_data"
	OpW5LicenseKeysEnumKeys                               Operation = "license_keys.enum_keys"
	OpW5LicenseKeysAcquireKeyHosts                        Operation = "license_keys.acquire_key_hosts"
	OpW5LicenseKeysCheckIfSaasLicenseIsValid              Operation = "license_keys.check_if_saas_license_is_valid"
	OpW5LicenseKeysSaasTryToInstall                       Operation = "license_keys.saas_try_to_install"
	OpW5LicenseKeysSaasTryToUninstall                     Operation = "license_keys.saas_try_to_uninstall"
	OpW5LicenseKeysAdjustKey                              Operation = "license_keys.adjust_key"
	OpW5LicenseKeysDownloadKeyFiles                       Operation = "license_keys.download_key_files"
)

// DeliveryClosureDescriptors returns descriptors for W5 closure methods.
func DeliveryClosureDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		updateDesc(OpW5KLEVerControlChangeCreatePackage, "changeCreatePackage", BlastRadiusTarget, "KLEVerControl.ChangeCreatePackage"),
		execDesc(OpW5KLEVerControlDownloadDistributiveAsync, "downloadDistributiveAsync", DurationAsyncAction, "KLEVerControl.DownloadDistributiveAsync"),
		execDesc(OpW5KLEVerControlCancelDownloadDistributive, "cancelDownloadDistributive", DurationBounded, "KLEVerControl.CancelDownloadDistributive"),
		readDesc(OpW5KLEVerControlGetDownloadDistributiveResult, "getDownloadDistributiveResult", "KLEVerControl.GetDownloadDistributiveResult"),
		readDesc(OpW5PackagesIsPackagePublished, "isPackagePublished", "PackagesApi.IsPackagePublished"),
		updateDesc(OpW5PackagesPublishStandalonePackage, "publishStandalonePackage", BlastRadiusTarget, "PackagesApi.PublishStandalonePackage"),
		updateDesc(OpW5PackagesPublishStandalonePackageForRemoteWebSrv, "publishStandalonePackageForRemoteWebSrv", BlastRadiusTarget, "PackagesApi.PublishStandalonePackageForRemoteWebSrv"),
		updateDesc(OpW5PackagesPublishMobileManifest, "publishMobileManifest", BlastRadiusTarget, "PackagesApi.PublishMobileManifest"),
		updateDesc(OpW5PackagesPrePublishMobilePackage, "prePublishMobilePackage", BlastRadiusTarget, "PackagesApi.PrePublishMobilePackage"),
		updateDesc(OpW5PackagesPrePublishMobilePackageForRemoteWebSrv, "prePublishMobilePackageForRemoteWebSrv", BlastRadiusTarget, "PackagesApi.PrePublishMobilePackageForRemoteWebSrv"),
		updateDesc(OpW5PackagesPublishMobilePackage, "publishMobilePackage", BlastRadiusTarget, "PackagesApi.PublishMobilePackage"),
		deleteDesc(OpW5PackagesUnpublishMobilePackage, "unpublishMobilePackage", EvidenceDocumented, "PackagesApi.UnpublishMobilePackage"),
		execDesc(OpW5PackagesCancelRecordNewPackage, "cancelRecordNewPackage", DurationBounded, "PackagesApi.CancelRecordNewPackage"),
		updateDesc(OpW5PackagesAllowSharedPrerequisitesInstallation, "allowSharedPrerequisitesInstallation", BlastRadiusTarget, "PackagesApi.AllowSharedPrerequisitesInstallation"),
		updateDesc(OpW5PackagesResolvePackageLcid, "resolvePackageLcid", BlastRadiusTarget, "PackagesApi.ResolvePackageLcid"),
		readDesc(OpW5PackagesGetUserAgreements, "getUserAgreements", "PackagesApi.GetUserAgreements"),
		updateDesc(OpW5PackagesRecordVapmPackageAsync, "recordVapmPackageAsync", BlastRadiusTarget, "PackagesApi.RecordVapmPackageAsync"),
		updateDesc(OpW5PackagesRenamePackage, "renamePackage", BlastRadiusTarget, "PackagesApi.RenamePackage"),
		readDesc(OpW5PackagesGetIntranetFolderForNewPackage, "getIntranetFolderForNewPackage", "PackagesApi.GetIntranetFolderForNewPackage"),
		updateDesc(OpW5PackagesRecordNewPackage, "recordNewPackage", BlastRadiusTarget, "PackagesApi.RecordNewPackage"),
		updateDesc(OpW5PackagesRecordNewPackage2, "recordNewPackage2", BlastRadiusTarget, "PackagesApi.RecordNewPackage2"),
		readDesc(OpW5PackagesGetIntranetFolderForPackage, "getIntranetFolderForPackage", "PackagesApi.GetIntranetFolderForPackage"),
		readDesc(OpW5PackagesSS_Read, "sS_Read", "PackagesApi.SS_Read"),
		updateDesc(OpW5PackagesSS_Write, "sS_Write", BlastRadiusTarget, "PackagesApi.SS_Write"),
		updateDesc(OpW5PackagesSS_SectionOperation, "sS_SectionOperation", BlastRadiusTarget, "PackagesApi.SS_SectionOperation"),
		readDesc(OpW5PackagesSS_GetNames, "sS_GetNames", "PackagesApi.SS_GetNames"),
		deleteDesc(OpW5PackagesRemovePackage2, "removePackage2", EvidenceDocumented, "PackagesApi.RemovePackage2"),
		readDesc(OpW5PackagesGetLoginScript, "getLoginScript", "PackagesApi.GetLoginScript"),
		readDesc(OpW5PackagesGetLicenseKey, "getLicenseKey", "PackagesApi.GetLicenseKey"),
		updateDesc(OpW5PackagesSetLicenseKey, "setLicenseKey", BlastRadiusTarget, "PackagesApi.SetLicenseKey"),
		readDesc(OpW5PackagesReadPkgCfgFile, "readPkgCfgFile", "PackagesApi.ReadPkgCfgFile"),
		updateDesc(OpW5PackagesWritePkgCfgFile, "writePkgCfgFile", BlastRadiusTarget, "PackagesApi.WritePkgCfgFile"),
		readDesc(OpW5PackagesReadKpdFile, "readKpdFile", "PackagesApi.ReadKpdFile"),
		readDesc(OpW5PackagesGetKpdProfileString, "getKpdProfileString", "PackagesApi.GetKpdProfileString"),
		updateDesc(OpW5PackagesWriteKpdProfileString, "writeKpdProfileString", BlastRadiusTarget, "PackagesApi.WriteKpdProfileString"),
		readDesc(OpW5PackagesGetRebootOptionsEx, "getRebootOptionsEx", "PackagesApi.GetRebootOptionsEx"),
		updateDesc(OpW5PackagesRecordNewPackageAsync, "recordNewPackageAsync", BlastRadiusTarget, "PackagesApi.RecordNewPackageAsync"),
		readDesc(OpW5PackagesGetIncompatibleAppsInfo, "getIncompatibleAppsInfo", "PackagesApi.GetIncompatibleAppsInfo"),
		updateDesc(OpW5PackagesSetRemoveIncompatibleApps, "setRemoveIncompatibleApps", BlastRadiusTarget, "PackagesApi.SetRemoveIncompatibleApps"),
		updateDesc(OpW5PackagesCreateExecutablePkgAsync, "createExecutablePkgAsync", BlastRadiusTarget, "PackagesApi.CreateExecutablePkgAsync"),
		execDesc(OpW5PackagesCancelCreateExecutablePkg, "cancelCreateExecutablePkg", DurationBounded, "PackagesApi.CancelCreateExecutablePkg"),
		readDesc(OpW5PackagesGetPackageInfo2, "getPackageInfo2", "PackagesApi.GetPackageInfo2"),
		updateDesc(OpW5PackagesUpdateBasesInPackagesAsync, "updateBasesInPackagesAsync", BlastRadiusTarget, "PackagesApi.UpdateBasesInPackagesAsync"),
		execDesc(OpW5PackagesCancelUpdateBasesInPackages, "cancelUpdateBasesInPackages", DurationBounded, "PackagesApi.CancelUpdateBasesInPackages"),
		execDesc(OpW5PackagesRetranslateToVServerAsync, "retranslateToVServerAsync", DurationAsyncAction, "PackagesApi.RetranslateToVServerAsync"),
		readDesc(OpW5PackagesGetMoveRuleInfo, "getMoveRuleInfo", "PackagesApi.GetMoveRuleInfo"),
		readDesc(OpW5PackagesGetExecutablePkgFileAsync, "getExecutablePkgFileAsync", "PackagesApi.GetExecutablePkgFileAsync"),
		execDesc(OpW5PackagesCancelGetExecutablePkgFile, "cancelGetExecutablePkgFile", DurationBounded, "PackagesApi.CancelGetExecutablePkgFile"),
		readDesc(OpW5PackagesGetEulaText, "getEulaText", "PackagesApi.GetEulaText"),
		updateDesc(OpW5PackagesAcceptEulas, "acceptEulas", BlastRadiusTarget, "PackagesApi.AcceptEulas"),
		updateDesc(OpW5PackagesResetDefaultServerSpecificSettings, "resetDefaultServerSpecificSettings", BlastRadiusTarget, "PackagesApi.ResetDefaultServerSpecificSettings"),
		updateDesc(OpW5PackagesAddExtendedSign, "addExtendedSign", BlastRadiusTarget, "PackagesApi.AddExtendedSign"),
		updateDesc(OpW5PackagesAddExtendedSignAsync, "addExtendedSignAsync", BlastRadiusTarget, "PackagesApi.AddExtendedSignAsync"),
		readDesc(OpW5PackagesGetPackageInfoFromArchive, "getPackageInfoFromArchive", "PackagesApi.GetPackageInfoFromArchive"),
		updateDesc(OpW5PackagesRecordNewPackage3, "recordNewPackage3", BlastRadiusTarget, "PackagesApi.RecordNewPackage3"),
		updateDesc(OpW5PackagesRecordNewPackage3Async, "recordNewPackage3Async", BlastRadiusTarget, "PackagesApi.RecordNewPackage3Async"),
		readDesc(OpW5PackagesGetPackagePlugin, "getPackagePlugin", "PackagesApi.GetPackagePlugin"),
		updateDesc(OpW5PackagesUpdateCleanerFileAsync2, "updateCleanerFileAsync2", BlastRadiusTarget, "PackagesApi.UpdateCleanerFileAsync2"),
		execDesc(OpW5PackagesCancelUpdateCleanerFileAsync, "cancelUpdateCleanerFileAsync", DurationAsyncAction, "PackagesApi.CancelUpdateCleanerFileAsync"),
		readDesc(OpW5PackagesGetPackageInfo3, "getPackageInfo3", "PackagesApi.GetPackageInfo3"),
		updateDesc(OpW5PackagesPublishStandaloneIosPackage, "publishStandaloneIosPackage", BlastRadiusTarget, "PackagesApi.PublishStandaloneIosPackage"),
		readDesc(OpW5PatchParametersGetTemplate, "getTemplate", "PatchParameters.GetTemplate"),
		updateDesc(OpW5PatchParametersSetValues, "setValues", BlastRadiusTarget, "PatchParameters.SetValues"),
		readDesc(OpW5PatchParametersGetValues, "getValues", "PatchParameters.GetValues"),
		updateDesc(OpW5PatchParametersSetValuesByPkg, "setValuesByPkg", BlastRadiusTarget, "PatchParameters.SetValuesByPkg"),
		readDesc(OpW5PatchParametersGetValuesByPkg, "getValuesByPkg", "PatchParameters.GetValuesByPkg"),
		updateDesc(OpW5AKPatchesApprovePatch, "approvePatch", BlastRadiusTarget, "AKPatches.ApprovePatch"),
		updateDesc(OpW5AKPatchesForbidPatch, "forbidPatch", BlastRadiusTarget, "AKPatches.ForbidPatch"),
		updateDesc(OpW5IVapmSrvServiceSetProductAutoUpdateState, "setProductAutoUpdateState", BlastRadiusTarget, "IVapmSrvService.SetProductAutoUpdateState"),
		updateDesc(OpW5TrafficManagerAddRestriction, "addRestriction", BlastRadiusTarget, "TrafficManager.AddRestriction"),
		updateDesc(OpW5TrafficManagerUpdateRestriction, "updateRestriction", BlastRadiusTarget, "TrafficManager.UpdateRestriction"),
		readDesc(OpW5UaControlGetDefaultUpdateAgentRegistrationInfo, "getDefaultUpdateAgentRegistrationInfo", "UaControl.GetDefaultUpdateAgentRegistrationInfo"),
		updateDesc(OpW5UaControlRegisterUpdateAgent, "registerUpdateAgent", BlastRadiusTarget, "UaControl.RegisterUpdateAgent"),
		updateDesc(OpW5UaControlModifyUpdateAgent, "modifyUpdateAgent", BlastRadiusTarget, "UaControl.ModifyUpdateAgent"),
		deleteDesc(OpW5UaControlUnregisterUpdateAgent, "unregisterUpdateAgent", EvidenceDocumented, "UaControl.UnregisterUpdateAgent"),
		readDesc(OpW5UaControlGetUpdateAgentInfo, "getUpdateAgentInfo", "UaControl.GetUpdateAgentInfo"),
		readDesc(OpW5UaControlGetUpdateAgentsDisplayInfoForHost, "getUpdateAgentsDisplayInfoForHost", "UaControl.GetUpdateAgentsDisplayInfoForHost"),
		updateDesc(OpW5UaControlRegisterDmzGateway, "registerDmzGateway", BlastRadiusTarget, "UaControl.RegisterDmzGateway"),
		deleteDesc(OpW5UpdatesRemoveUpdates, "removeUpdates", EvidenceDocumented, "Updates.RemoveUpdates"),
		deleteDesc(OpW5UpdatesRemoveUpdatesCancel, "removeUpdatesCancel", EvidenceDocumented, "Updates.RemoveUpdatesCancel"),
		updateDesc(OpW5UpdCompsUpdateAsync, "updateAsync", BlastRadiusTarget, "UpdComps.UpdateAsync"),
		updateDesc(OpW5UpdCompsAsyncUpdate, "asyncUpdate", BlastRadiusTarget, "UpdComps.AsyncUpdate"),
		execDesc(OpW5UpdCompsStop, "stop", DurationBounded, "UpdComps.Stop"),
		readDesc(OpW5VapmControlGetEulasIdsForPatchPrerequisites, "getEulasIdsForPatchPrerequisites", "VapmControlApi.GetEulasIdsForPatchPrerequisites"),
		readDesc(OpW5VapmControlGetSupportedLcidsForPatchPrerequisites, "getSupportedLcidsForPatchPrerequisites", "VapmControlApi.GetSupportedLcidsForPatchPrerequisites"),
		execDesc(OpW5VapmControlDownloadPatchAsync, "downloadPatchAsync", DurationAsyncAction, "VapmControlApi.DownloadPatchAsync"),
		execDesc(OpW5VapmControlCancelDownloadPatch, "cancelDownloadPatch", DurationBounded, "VapmControlApi.CancelDownloadPatch"),
		readDesc(OpW5VapmControlGetDownloadPatchResult, "getDownloadPatchResult", "VapmControlApi.GetDownloadPatchResult"),
		readDesc(OpW5VapmControlGetDownloadPatchDataChunk, "getDownloadPatchDataChunk", "VapmControlApi.GetDownloadPatchDataChunk"),
		deleteDesc(OpW5VapmControlDeleteFilesForUpdates, "deleteFilesForUpdates", EvidenceDocumented, "VapmControlApi.DeleteFilesForUpdates"),
		deleteDesc(OpW5VapmControlDeleteFilesForAllMicrosoftUpdates, "deleteFilesForAllMicrosoftUpdates", EvidenceDocumented, "VapmControlApi.DeleteFilesForAllMicrosoftUpdates"),
		deleteDesc(OpW5VapmControlDeleteFilesForAll3rdPartyUpdates, "deleteFilesForAll3rdPartyUpdates", EvidenceDocumented, "VapmControlApi.DeleteFilesForAll3rdPartyUpdates"),
		deleteDesc(OpW5VapmControlDeleteFilesForAllUpdates, "deleteFilesForAllUpdates", EvidenceDocumented, "VapmControlApi.DeleteFilesForAllUpdates"),
		execDesc(OpW5VapmControlCancelDeleteFilesForUpdates, "cancelDeleteFilesForUpdates", DurationBounded, "VapmControlApi.CancelDeleteFilesForUpdates"),
		execDesc(OpW5VapmControlInitiateDownload, "initiateDownload", DurationBounded, "VapmControlApi.InitiateDownload"),
		readDesc(OpW5VapmControlGetUpdateSupportedLanguagesFilter, "getUpdateSupportedLanguagesFilter", "VapmControlApi.GetUpdateSupportedLanguagesFilter"),
		readDesc(OpW5VapmControlGetPendingRulesTasks, "getPendingRulesTasks", "VapmControlApi.GetPendingRulesTasks"),
		updateDesc(OpW5VapmControlChangeApproval, "changeApproval", BlastRadiusTarget, "VapmControlApi.ChangeApproval"),
		readDesc(OpW5VapmControlGetEulasIdsForUpdates, "getEulasIdsForUpdates", "VapmControlApi.GetEulasIdsForUpdates"),
		readDesc(OpW5VapmControlGetEulaParams, "getEulaParams", "VapmControlApi.GetEulaParams"),
		readDesc(OpW5VapmControlGetEulasInfo, "getEulasInfo", "VapmControlApi.GetEulasInfo"),
		updateDesc(OpW5VapmControlAcceptEulas, "acceptVapmEulas", BlastRadiusTarget, "VapmControlApi.AcceptEulas"),
		deleteDesc(OpW5VapmControlDeclineEulas, "declineEulas", EvidenceDocumented, "VapmControlApi.DeclineEulas"),
		updateDesc(OpW5VapmControlChangeVulnerabilityIgnorance, "changeVulnerabilityIgnorance", BlastRadiusTarget, "VapmControlApi.ChangeVulnerabilityIgnorance"),
		updateDesc(OpW5VapmControlSetPackagesToFixVulnerability, "setPackagesToFixVulnerability", BlastRadiusTarget, "VapmControlApi.SetPackagesToFixVulnerability"),
		readDesc(OpW5VapmControlGetEulasIdsForVulnerabilitiesPatches, "getEulasIdsForVulnerabilitiesPatches", "VapmControlApi.GetEulasIdsForVulnerabilitiesPatches"),
		readDesc(OpW5VapmControlGetEulasIdsForVulnerabilitiesPatches2, "getEulasIdsForVulnerabilitiesPatches2", "VapmControlApi.GetEulasIdsForVulnerabilitiesPatches2"),
		updateDesc(OpW5InvLicenseProductsAddLicenseProduct, "addLicenseProduct", BlastRadiusTarget, "InvLicenseProducts.AddLicenseProduct"),
		updateDesc(OpW5InvLicenseProductsUpdateLicenseProduct, "updateLicenseProduct", BlastRadiusTarget, "InvLicenseProducts.UpdateLicenseProduct"),
		updateDesc(OpW5InvLicenseProductsAddLicenseKey, "addLicenseKey", BlastRadiusTarget, "InvLicenseProducts.AddLicenseKey"),
		updateDesc(OpW5InvLicenseProductsUpdateLicenseKey, "updateLicenseKey", BlastRadiusTarget, "InvLicenseProducts.UpdateLicenseKey"),
		deleteDesc(OpW5InvLicenseProductsDeleteLicenseKey, "deleteLicenseKey", EvidenceDocumented, "InvLicenseProducts.DeleteLicenseKey"),
		execDesc(OpW5LicenseInfoSyncSynchronizeLicInfo2, "synchronizeLicInfo2", DurationBounded, "LicenseInfoSync.SynchronizeLicInfo2"),
		execDesc(OpW5LicenseInfoSyncTryToUnistallLicense, "tryToUnistallLicense", DurationBounded, "LicenseInfoSync.TryToUnistallLicense"),
		readDesc(OpW5LicenseInfoSyncIsLicForSaasValid2, "isLicForSaasValid2", "LicenseInfoSync.IsLicForSaasValid2"),
		execDesc(OpW5LicenseInfoSyncTryToInstallLicForSaas2, "tryToInstallLicForSaas2", DurationBounded, "LicenseInfoSync.TryToInstallLicForSaas2"),
		readDesc(OpW5LicenseInfoSyncIsPCloudKey, "isPCloudKey", "LicenseInfoSync.IsPCloudKey"),
		readDesc(OpW5LicenseInfoSyncIsPCloudKey2, "isPCloudKey2", "LicenseInfoSync.IsPCloudKey2"),
		readDesc(OpW5LicenseInfoSyncAcquireKeysForProductOnHost, "acquireKeysForProductOnHost", "LicenseInfoSync.AcquireKeysForProductOnHost"),
		readDesc(OpW5LicenseInfoSyncAcquireKeysForProductOnHost2, "acquireKeysForProductOnHost2", "LicenseInfoSync.AcquireKeysForProductOnHost2"),
		readDesc(OpW5LicenseInfoSyncGetKeyDataForHost, "getKeyDataForHost", "LicenseInfoSync.GetKeyDataForHost"),
		updateDesc(OpW5LicenseKeysInstallKey, "installKey", BlastRadiusTarget, "LicenseKeys.InstallKey"),
		updateDesc(OpW5LicenseKeysUninstallKey, "uninstallKey", BlastRadiusTarget, "LicenseKeys.UninstallKey"),
		readDesc(OpW5LicenseKeysGetKeyData, "getKeyData", "LicenseKeys.GetKeyData"),
		readDesc(OpW5LicenseKeysEnumKeys, "enumKeys", "LicenseKeys.EnumKeys"),
		execDesc(OpW5LicenseKeysAcquireKeyHosts, "acquireKeyHosts", DurationBounded, "LicenseKeys.AcquireKeyHosts"),
		readDesc(OpW5LicenseKeysCheckIfSaasLicenseIsValid, "checkIfSaasLicenseIsValid", "LicenseKeys.CheckIfSaasLicenseIsValid"),
		updateDesc(OpW5LicenseKeysSaasTryToInstall, "saasTryToInstall", BlastRadiusTarget, "LicenseKeys.SaasTryToInstall"),
		updateDesc(OpW5LicenseKeysSaasTryToUninstall, "saasTryToUninstall", BlastRadiusTarget, "LicenseKeys.SaasTryToUninstall"),
		updateDesc(OpW5LicenseKeysAdjustKey, "adjustKey", BlastRadiusTarget, "LicenseKeys.AdjustKey"),
		execDesc(OpW5LicenseKeysDownloadKeyFiles, "downloadKeyFiles", DurationBounded, "LicenseKeys.DownloadKeyFiles"),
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
