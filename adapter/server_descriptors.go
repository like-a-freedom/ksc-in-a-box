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
const (
	OpAKPatchesApprovePatch                       Operation = "patches.approve_patch"
	OpAKPatchesForbidPatch                        Operation = "patches.forbid_patch"
	OpFinalDeleteExtAud                           Operation = "ext_aud.objects.delete"
	OpGetExtAudRevision                           Operation = "ext_aud.revision.get"
	OpIVapmSrvServiceSetProductAutoUpdateState    Operation = "vapm_service.set_product_auto_update_state"
	OpInvLicenseProductsAddLicenseKey             Operation = "inv_license_products.add_license_key"
	OpInvLicenseProductsAddLicenseProduct         Operation = "inv_license_products.add_license_product"
	OpInvLicenseProductsDeleteLicenseKey          Operation = "inv_license_products.delete_license_key"
	OpInvLicenseProductsUpdateLicenseKey          Operation = "inv_license_products.update_license_key"
	OpInvLicenseProductsUpdateLicenseProduct      Operation = "inv_license_products.update_license_product"
	OpKLEVerControlCancelDownloadDistributive     Operation = "distributives.cancel_download_distributive"
	OpKLEVerControlChangeCreatePackage            Operation = "distributives.change_create_package"
	OpKLEVerControlDownloadDistributiveAsync      Operation = "distributives.download_distributive_async"
	OpKLEVerControlGetDownloadDistributiveResult  Operation = "distributives.get_download_distributive_result"
	OpLicenseInfoSyncAcquireKeysForProductOnHost  Operation = "license_sync.acquire_keys_for_product_on_host"
	OpLicenseInfoSyncAcquireKeysForProductOnHost2 Operation = "license_sync.acquire_keys_for_product_on_host2"
	OpLicenseInfoSyncGetKeyDataForHost            Operation = "license_sync.get_key_data_for_host"
	OpLicenseInfoSyncIsLicForSaasValid2           Operation = "license_sync.is_lic_for_saas_valid2"
	OpLicenseInfoSyncIsPCloudKey                  Operation = "license_sync.is_p_cloud_key"
	OpLicenseInfoSyncIsPCloudKey2                 Operation = "license_sync.is_p_cloud_key2"
	OpLicenseInfoSyncSynchronizeLicInfo2          Operation = "license_sync.synchronize_lic_info2"
	OpLicenseInfoSyncTryToInstallLicForSaas2      Operation = "license_sync.try_to_install_lic_for_saas2"
	OpLicenseInfoSyncTryToUnistallLicense         Operation = "license_sync.try_to_unistall_license"
	OpPatchParametersGetTemplate                  Operation = "patch_parameters.get_template"
	OpPatchParametersGetValues                    Operation = "patch_parameters.get_values"
	OpPatchParametersGetValuesByPkg               Operation = "patch_parameters.get_values_by_pkg"
	OpPatchParametersSetValues                    Operation = "patch_parameters.set_values"
	OpPatchParametersSetValuesByPkg               Operation = "patch_parameters.set_values_by_pkg"
	OpUpdCompsAsyncUpdate                         Operation = "component_updates.async_update"
	OpUpdCompsStop                                Operation = "component_updates.stop"
	OpUpdCompsUpdateAsync                         Operation = "component_updates.update_async"
	OpUpdateExtAudRevisionDesc                    Operation = "ext_aud.revision.update_desc"
	OpetrFilesAddConsoleRetrRequest               Operation = "retr_files.add_console_retr_request"
	OpetrFilesGetInfo                             Operation = "retr_files.get_info"
	OpetrFilesGetInfoAsync                        Operation = "retr_files.get_info_async"
	OpetrFilesGetInfoAsync2                       Operation = "retr_files.get_info_async2"
)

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

// ServerClosureDescriptors returns descriptors for W7 closure methods.
const (
	OpAdfsSsoGetSettings                                    Operation = "adfs_sso.get_settings"
	OpAdfsSsoGetJwks                                        Operation = "adfs_sso.get_jwks"
	OpAdfsSsoSetSettings                                    Operation = "adfs_sso.set_settings"
	OpAdfsSsoSetAdfsEnabled                                 Operation = "adfs_sso.set_adfs_enabled"
	OpAdfsSsoGetAdfsEnabled                                 Operation = "adfs_sso.get_adfs_enabled"
	OpAdfsSsoCreateNonceAndStateForUserSession              Operation = "adfs_sso.create_nonce_and_state_for_user_session"
	OpAdmServerSettingsChangeSharedFolder                   Operation = "adm_server_settings.change_shared_folder"
	OpCertPoolCtrlGetCertificateInfo                        Operation = "cert_pool_ctrl.get_certificate_info"
	OpCertPoolCtrlSetCertificate                            Operation = "cert_pool_ctrl.set_certificate"
	OpCertPoolCtrl2GetCertificateInfoDetails                Operation = "cert_pool_ctrl2.get_certificate_info_details"
	OpDatabaseInfoCheckBackupPath                           Operation = "database_info.check_backup_path"
	OpDatabaseInfoCheckBackupPath2                          Operation = "database_info.check_backup_path2"
	OpDatabaseInfoCheckBackupCloudPath                      Operation = "database_info.check_backup_cloud_path"
	OpDatabaseInfoCheckBackupCloudPath2                     Operation = "database_info.check_backup_cloud_path2"
	OpEntraIdSsoGetJwks                                     Operation = "entra_id_sso.get_jwks"
	OpEntraIdSsoSetSettings                                 Operation = "entra_id_sso.set_settings"
	OpEntraIdSsoSetEntraIdEnabled                           Operation = "entra_id_sso.set_entra_id_enabled"
	OpEntraIdSsoCreateNonceAndStateForUserSession           Operation = "entra_id_sso.create_nonce_and_state_for_user_session"
	OpEntraIdSsoValidateSettings                            Operation = "entra_id_sso.validate_settings"
	OpEntraIdSsoStartScanAsync                              Operation = "entra_id_sso.start_scan_async"
	OpEntraIdSsoSetScanningSchedule                         Operation = "entra_id_sso.set_scanning_schedule"
	OpEntraIdSsoGetScanningSchedule                         Operation = "entra_id_sso.get_scanning_schedule"
	OpEntraIdSsoSetScanningEnabledFlag                      Operation = "entra_id_sso.set_scanning_enabled_flag"
	OpGcmGetGcmServerSettingsEx                             Operation = "gcm.get_gcm_server_settings_ex"
	OpGcmUpdateGcmServerSettings                            Operation = "gcm.update_gcm_server_settings"
	OpGcmUpdateGcmServerSettingsEx                          Operation = "gcm.update_gcm_server_settings_ex"
	OpGcmDeleteGcmServerSettings                            Operation = "gcm.delete_gcm_server_settings"
	OpGcmSetGcmPropagation2VS                               Operation = "gcm.set_gcm_propagation2_vs"
	OpGcmCheckIfGcmServerSettingsShouldBeSet                Operation = "gcm.check_if_gcm_server_settings_should_be_set"
	OpIWebSrvRemoteSettingsGetCertificateInfo               Operation = "i_web_srv_remote_settings.get_certificate_info"
	OpIWebSrvRemoteSettingsSetCustomCertificate             Operation = "i_web_srv_remote_settings.set_custom_certificate"
	OpIWebSrvRemoteSettingsGetCustomPkgHttpFqdn             Operation = "i_web_srv_remote_settings.get_custom_pkg_http_fqdn"
	OpIWebSrvRemoteSettingsSetCustomPkgHttpFqdn             Operation = "i_web_srv_remote_settings.set_custom_pkg_http_fqdn"
	OpIWebSrvRemoteSettingsIsHostWebServer                  Operation = "i_web_srv_remote_settings.is_host_web_server"
	OpIWebSrvRemoteSettingsSetRemoteWebServerHosts          Operation = "i_web_srv_remote_settings.set_remote_web_server_hosts"
	OpIWebSrvRemoteSettingsSetWebSrvRemoteSettings          Operation = "i_web_srv_remote_settings.set_web_srv_remote_settings"
	OpIWebSrvRemoteSettingsGetWebSrvRemoteSettings          Operation = "i_web_srv_remote_settings.get_web_srv_remote_settings"
	OpIWebSrvSettingsGetCertificateInfo                     Operation = "i_web_srv_settings.get_certificate_info"
	OpIWebSrvSettingsSetCustomCertificate                   Operation = "i_web_srv_settings.set_custom_certificate"
	OpIWebSrvSettingsSetCustomPkgHttpFqdn                   Operation = "i_web_srv_settings.set_custom_pkg_http_fqdn"
	OpKeyService2ExportDpeKeys                              Operation = "key_service2.export_dpe_keys"
	OpKeyService2ImportDpeKeys                              Operation = "key_service2.import_dpe_keys"
	OpKsnInternalVerifyNKsnSettings                         Operation = "ksn_internal.verify_n_ksn_settings"
	OpKsnInternalGetNKsnEula                                Operation = "ksn_internal.get_n_ksn_eula"
	OpKsnInternalGetNKsnEulas                               Operation = "ksn_internal.get_n_ksn_eulas"
	OpKsnInternalSendKsnStatistics                          Operation = "ksn_internal.send_ksn_statistics"
	OpKsnInternalVerifyKpsnConfigLoc                        Operation = "ksn_internal.verify_kpsn_config_loc"
	OpMigrationDataExport                                   Operation = "migration_data.export"
	OpMigrationDataCancelExport                             Operation = "migration_data.cancel_export"
	OpMigrationDataImport                                   Operation = "migration_data.import"
	OpOAuth2UpdateClients                                   Operation = "o_auth2.update_clients"
	OpOAuth2DeleteClients                                   Operation = "o_auth2.delete_clients"
	OpOAuth2GetNewClients                                   Operation = "o_auth2.get_new_clients"
	OpOAuth2ApproveNewClients                               Operation = "o_auth2.approve_new_clients"
	OpOAuth2DeclineNewClients                               Operation = "o_auth2.decline_new_clients"
	OpOAuth2GetClientsToRegistration                        Operation = "o_auth2.get_clients_to_registration"
	OpOAuth2ConfirmClientsRegistration                      Operation = "o_auth2.confirm_clients_registration"
	OpOAuth2DeclineClientsRegistration                      Operation = "o_auth2.decline_clients_registration"
	OpOAuth2UpdateResServers                                Operation = "o_auth2.update_res_servers"
	OpOAuth2DeleteResServers                                Operation = "o_auth2.delete_res_servers"
	OpOAuth2GetNewResServers                                Operation = "o_auth2.get_new_res_servers"
	OpOAuth2ApproveNewResServers                            Operation = "o_auth2.approve_new_res_servers"
	OpOAuth2DeclineNewResServers                            Operation = "o_auth2.decline_new_res_servers"
	OpOAuth2GetResServersToRegistration                     Operation = "o_auth2.get_res_servers_to_registration"
	OpOAuth2ConfirmResServersRegistration                   Operation = "o_auth2.confirm_res_servers_registration"
	OpOAuth2DeclineResServersRegistration                   Operation = "o_auth2.decline_res_servers_registration"
	OpRetrFilesGetInfo                                      Operation = "retr_files.get_info"
	OpRetrFilesGetInfoAsync                                 Operation = "retr_files.get_info_async"
	OpRetrFilesGetInfoAsync2                                Operation = "retr_files.get_info_async2"
	OpRetrFilesAddConsoleRetrRequest                        Operation = "retr_files.add_console_retr_request"
	OpServerTransportSettingsIsFeatureActive                Operation = "server_transport_settings.is_feature_active"
	OpServerTransportSettingsIsFeatureActiveEx              Operation = "server_transport_settings.is_feature_active_ex"
	OpServerTransportSettingsSetFeatureActive               Operation = "server_transport_settings.set_feature_active"
	OpServerTransportSettingsSetFeatureActiveEx             Operation = "server_transport_settings.set_feature_active_ex"
	OpServerTransportSettingsSetFeatureSettings             Operation = "server_transport_settings.set_feature_settings"
	OpServerTransportSettingsSetFeatureSettingsEx           Operation = "server_transport_settings.set_feature_settings_ex"
	OpServerTransportSettingsGetFeatureSettings             Operation = "server_transport_settings.get_feature_settings"
	OpServerTransportSettingsGetFeatureSettingsEx           Operation = "server_transport_settings.get_feature_settings_ex"
	OpServerTransportSettingsGetCustomSrvCertificateInfo    Operation = "server_transport_settings.get_custom_srv_certificate_info"
	OpServerTransportSettingsGetCustomSrvCertificateInfoEx  Operation = "server_transport_settings.get_custom_srv_certificate_info_ex"
	OpServerTransportSettingsSetCustomSrvCertificate        Operation = "server_transport_settings.set_custom_srv_certificate"
	OpServerTransportSettingsSetCustomSrvCertificateEx      Operation = "server_transport_settings.set_custom_srv_certificate_ex"
	OpServerTransportSettingsCheckDefaultCertificateExists  Operation = "server_transport_settings.check_default_certificate_exists"
	OpServerTransportSettingsSetOrCreateDefaultCertificate  Operation = "server_transport_settings.set_or_create_default_certificate"
	OpServerTransportSettingsGetDefaultConnectionSettings   Operation = "server_transport_settings.get_default_connection_settings"
	OpServerTransportSettingsGetCurrentConnectionSettings   Operation = "server_transport_settings.get_current_connection_settings"
	OpServerTransportSettingsGetCurrentConnectionSettingsEx Operation = "server_transport_settings.get_current_connection_settings_ex"
	OpServerTransportSettingsResetDefaultReserveCertificate Operation = "server_transport_settings.reset_default_reserve_certificate"
	OpServerTransportSettingsResetCstmReserveCertificate    Operation = "server_transport_settings.reset_cstm_reserve_certificate"
	OpServerTransportSettingsResetCstmReserveCertificateEx  Operation = "server_transport_settings.reset_cstm_reserve_certificate_ex"
	OpAdSecManagerApproveDetect                             Operation = "ad_sec_manager.approve_detect"
	OpAdSecManagerDisproveDetect                            Operation = "ad_sec_manager.disprove_detect"
	OpAppCtrlApiGetExeFileInfo                              Operation = "app_ctrl_api.get_exe_file_info"
	OpFileCategorizer2CreateCategory                        Operation = "file_categorizer2.create_category"
	OpFileCategorizer2GetCategory                           Operation = "file_categorizer2.get_category"
	OpFileCategorizer2GetCategoryByUUID                     Operation = "file_categorizer2.get_category_by_uuid"
	OpFileCategorizer2UpdateCategory                        Operation = "file_categorizer2.update_category"
	OpFileCategorizer2ForceCategoryUpdate                   Operation = "file_categorizer2.force_category_update"
	OpFileCategorizer2DoStaticAnalysisAsync                 Operation = "file_categorizer2.do_static_analysis_async"
	OpFileCategorizer2DoStaticAnalysisAsync2                Operation = "file_categorizer2.do_static_analysis_async2"
	OpFileCategorizer2DoTestStaticAnalysisAsync             Operation = "file_categorizer2.do_test_static_analysis_async"
	OpFileCategorizer2DoTestStaticAnalysisAsync2            Operation = "file_categorizer2.do_test_static_analysis_async2"
	OpFileCategorizer2FinishStaticAnalysis                  Operation = "file_categorizer2.finish_static_analysis"
	OpFileCategorizer2GetSerializedCategoryBody             Operation = "file_categorizer2.get_serialized_category_body"
	OpFileCategorizer2GetSerializedCategoryBody2            Operation = "file_categorizer2.get_serialized_category_body2"
	OpFileCategorizer2GetFileMetadata                       Operation = "file_categorizer2.get_file_metadata"
	OpFileCategorizer2GetFilesMetadata                      Operation = "file_categorizer2.get_files_metadata"
	OpFileCategorizer2GetFilesMetadataFromMSI               Operation = "file_categorizer2.get_files_metadata_from_msi"
	OpFileCategorizer2CancelFileMetadataOperations          Operation = "file_categorizer2.cancel_file_metadata_operations"
	OpFileCategorizer2AddExpressions                        Operation = "file_categorizer2.add_expressions"
	OpFileCategorizer2UpdateExpressions                     Operation = "file_categorizer2.update_expressions"
	OpFileCategorizer2DeleteExpression                      Operation = "file_categorizer2.delete_expression"
	OpIOsMdmCertOpenApiCanInstallCertificate                Operation = "i_os_mdm_cert_open_api.can_install_certificate"
	OpIOsMdmCertOpenApiGenerateReserveServerCertificate     Operation = "i_os_mdm_cert_open_api.generate_reserve_server_certificate"
	OpMdmCertCtrlApiSetCertificateAsync2                    Operation = "mdm_cert_ctrl_api.set_certificate_async2"
	OpMdmCertCtrlApiCancelSetCertificate2                   Operation = "mdm_cert_ctrl_api.cancel_set_certificate2"
	OpMdmCertCtrlApiGeneratePackageAsync2                   Operation = "mdm_cert_ctrl_api.generate_package_async2"
	OpMdmCertCtrlApiCancelGeneratePackage2                  Operation = "mdm_cert_ctrl_api.cancel_generate_package2"
	OpMdmCertCtrlApiRenewCertificate                        Operation = "mdm_cert_ctrl_api.renew_certificate"
	OpMdmCertCtrlApiSetCertificateTag                       Operation = "mdm_cert_ctrl_api.set_certificate_tag"
	OpMdmCertCtrlApiGetRestoreData                          Operation = "mdm_cert_ctrl_api.get_restore_data"
	OpMdmCertCtrlApiDeleteCertificates                      Operation = "mdm_cert_ctrl_api.delete_certificates"
	OpMdmCertCtrlApiGetCertificatePublic                    Operation = "mdm_cert_ctrl_api.get_certificate_public"
	OpMdmCertCtrlApiCheckPkiAccount                         Operation = "mdm_cert_ctrl_api.check_pki_account"
	OpMdmCertCtrlApiGetPkiTemplates                         Operation = "mdm_cert_ctrl_api.get_pki_templates"
	OpMdmCertCtrlApiGetPkiTemplatesByEKU                    Operation = "mdm_cert_ctrl_api.get_pki_templates_by_eku"
	OpMdmCertCtrlApiUpdateIssuanceSettings                  Operation = "mdm_cert_ctrl_api.update_issuance_settings"
	OpMdmCertCtrlApiGetIssuanceSettingsByType               Operation = "mdm_cert_ctrl_api.get_issuance_settings_by_type"
	OpMdmCertCtrlApiGetPackagesByPackageProduct             Operation = "mdm_cert_ctrl_api.get_packages_by_package_product"
	OpMdmCertCtrlApiCheckMailNotificationSettings           Operation = "mdm_cert_ctrl_api.check_mail_notification_settings"
	OpMdmCertCtrlApiGetPkiAgentSettings                     Operation = "mdm_cert_ctrl_api.get_pki_agent_settings"
	OpMdmCertCtrlApiSetPkiAgentSettings                     Operation = "mdm_cert_ctrl_api.set_pki_agent_settings"
	OpUserDevicesApiUpdateDevice                            Operation = "user_devices_api.update_device"
	OpUserDevicesApiGetDevice                               Operation = "user_devices_api.get_device"
	OpUserDevicesApiGetLatestDeviceActivityDate             Operation = "user_devices_api.get_latest_device_activity_date"
	OpUserDevicesApiGlueDevices                             Operation = "user_devices_api.glue_devices"
	OpUserDevicesApiCreateEnrollmentPackage                 Operation = "user_devices_api.create_enrollment_package"
	OpUserDevicesApiGetEnrollmentPackages                   Operation = "user_devices_api.get_enrollment_packages"
	OpUserDevicesApiGetEnrollmentPackagesEx                 Operation = "user_devices_api.get_enrollment_packages_ex"
	OpUserDevicesApiGetEnrollmentPackage                    Operation = "user_devices_api.get_enrollment_package"
	OpUserDevicesApiGetEnrollmentPackageEx                  Operation = "user_devices_api.get_enrollment_package_ex"
	OpUserDevicesApiDeleteEnrollmentPackage                 Operation = "user_devices_api.delete_enrollment_package"
	OpUserDevicesApiGetEnrollmentPackageFileInfo            Operation = "user_devices_api.get_enrollment_package_file_info"
	OpUserDevicesApiGetEnrollmentPackageFileData            Operation = "user_devices_api.get_enrollment_package_file_data"
	OpUserDevicesApiPostCommand                             Operation = "user_devices_api.post_command"
	OpUserDevicesApiPostCommand2                            Operation = "user_devices_api.post_command2"
	OpUserDevicesApiRecallCommand                           Operation = "user_devices_api.recall_command"
	OpUserDevicesApiGetCommands                             Operation = "user_devices_api.get_commands"
	OpUserDevicesApiGetCommandsAll                          Operation = "user_devices_api.get_commands_all"
	OpUserDevicesApiDeleteCommand                           Operation = "user_devices_api.delete_command"
	OpUserDevicesApiGetDecipheredCommandList                Operation = "user_devices_api.get_deciphered_command_list"
	OpUserDevicesApiGenerateQRCode                          Operation = "user_devices_api.generate_qr_code"
	OpUserDevicesApiGetJournalRecords                       Operation = "user_devices_api.get_journal_records"
	OpUserDevicesApiGetSyncInfo                             Operation = "user_devices_api.get_sync_info"
	OpUserDevicesApiGetMobileAgentSettingStorageData        Operation = "user_devices_api.get_mobile_agent_setting_storage_data"
	OpUserDevicesApiCreateEnrollmentPackage2                Operation = "user_devices_api.create_enrollment_package2"
	OpUserDevicesApiCreateEnrollmentPackage2Ex              Operation = "user_devices_api.create_enrollment_package2_ex"
	OpUserDevicesApiCreateEnrollmentPackages                Operation = "user_devices_api.create_enrollment_packages"
	OpUserDevicesApiCreateEnrollmentPackagesMulti           Operation = "user_devices_api.create_enrollment_packages_multi"
	OpUserDevicesApiGetDevicesExtraData                     Operation = "user_devices_api.get_devices_extra_data"
	OpUserDevicesApiSetSafeBrowserAutoinstallFlag           Operation = "user_devices_api.set_safe_browser_autoinstall_flag"
	OpUserDevicesApiSspLoginAllowed                         Operation = "user_devices_api.ssp_login_allowed"
	OpUserDevicesApiGenerateQRCodeMulti                     Operation = "user_devices_api.generate_qr_code_multi"
	OpUserDevicesApiGetJournalRecords2                      Operation = "user_devices_api.get_journal_records2"
	OpUserDevicesApiGetJournalCommandResult                 Operation = "user_devices_api.get_journal_command_result"
	OpUserDevicesApiSaveEulaAndAccept                       Operation = "user_devices_api.save_eula_and_accept"
	OpUserDevicesApiIsEulaAccepted                          Operation = "user_devices_api.is_eula_accepted"
	OpUserDevicesApiGetHostsUmdmInfo                        Operation = "user_devices_api.get_hosts_umdm_info"
)

func ServerClosureDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		readDesc(OpAdfsSsoGetSettings, "getSettings", "AdfsSso.GetSettings"),
		readDesc(OpAdfsSsoGetJwks, "getJwks", "AdfsSso.GetJwks"),
		execDesc(OpAdfsSsoSetSettings, "setAdfsSettings", DurationBounded, "AdfsSso.SetSettings"),
		execDesc(OpAdfsSsoSetAdfsEnabled, "setAdfsEnabled", DurationBounded, "AdfsSso.SetAdfsEnabled"),
		readDesc(OpAdfsSsoGetAdfsEnabled, "getAdfsEnabled", "AdfsSso.GetAdfsEnabled"),
		updateDesc(OpAdfsSsoCreateNonceAndStateForUserSession, "createAdfsNonceAndState", BlastRadiusServer, "AdfsSso.CreateNonceAndStateForUserSession"),
		updateDesc(OpAdmServerSettingsChangeSharedFolder, "changeSharedFolder", BlastRadiusServer, "AdmServerSettings.ChangeSharedFolder"),
		readDesc(OpCertPoolCtrlGetCertificateInfo, "getCertPoolCertificateInfo", "CertPoolCtrl.GetCertificateInfo"),
		execDesc(OpCertPoolCtrlSetCertificate, "setCertificate", DurationBounded, "CertPoolCtrl.SetCertificate"),
		readDesc(OpCertPoolCtrl2GetCertificateInfoDetails, "getCertificateInfoDetails", "CertPoolCtrl2.GetCertificateInfoDetails"),
		readDesc(OpDatabaseInfoCheckBackupPath, "checkBackupPath", "DatabaseInfo.CheckBackupPath"),
		readDesc(OpDatabaseInfoCheckBackupPath2, "checkBackupPath2", "DatabaseInfo.CheckBackupPath2"),
		readDesc(OpDatabaseInfoCheckBackupCloudPath, "checkBackupCloudPath", "DatabaseInfo.CheckBackupCloudPath"),
		readDesc(OpDatabaseInfoCheckBackupCloudPath2, "checkBackupCloudPath2", "DatabaseInfo.CheckBackupCloudPath2"),
		readDesc(OpEntraIdSsoGetJwks, "getEntraIdJwks", "EntraIdSso.GetJwks"),
		execDesc(OpEntraIdSsoSetSettings, "setEntraIdSettings", DurationBounded, "EntraIdSso.SetSettings"),
		execDesc(OpEntraIdSsoSetEntraIdEnabled, "setEntraIdEnabled", DurationBounded, "EntraIdSso.SetEntraIdEnabled"),
		updateDesc(OpEntraIdSsoCreateNonceAndStateForUserSession, "createEntraIdNonceAndState", BlastRadiusServer, "EntraIdSso.CreateNonceAndStateForUserSession"),
		updateDesc(OpEntraIdSsoValidateSettings, "validateSettings", BlastRadiusServer, "EntraIdSso.ValidateSettings"),
		execDesc(OpEntraIdSsoStartScanAsync, "startScanAsync", DurationBounded, "EntraIdSso.StartScanAsync"),
		execDesc(OpEntraIdSsoSetScanningSchedule, "setScanningSchedule", DurationBounded, "EntraIdSso.SetScanningSchedule"),
		readDesc(OpEntraIdSsoGetScanningSchedule, "getScanningSchedule", "EntraIdSso.GetScanningSchedule"),
		execDesc(OpEntraIdSsoSetScanningEnabledFlag, "setScanningEnabledFlag", DurationBounded, "EntraIdSso.SetScanningEnabledFlag"),
		readDesc(OpGcmGetGcmServerSettingsEx, "getGcmServerSettingsEx", "Gcm.GetGcmServerSettingsEx"),
		updateDesc(OpGcmUpdateGcmServerSettings, "updateGcmServerSettings", BlastRadiusServer, "Gcm.UpdateGcmServerSettings"),
		updateDesc(OpGcmUpdateGcmServerSettingsEx, "updateGcmServerSettingsEx", BlastRadiusServer, "Gcm.UpdateGcmServerSettingsEx"),
		deleteDesc(OpGcmDeleteGcmServerSettings, "deleteGcmServerSettings", EvidenceDocumented, "Gcm.DeleteGcmServerSettings"),
		execDesc(OpGcmSetGcmPropagation2VS, "setGcmPropagation2VS", DurationBounded, "Gcm.SetGcmPropagation2VS"),
		readDesc(OpGcmCheckIfGcmServerSettingsShouldBeSet, "checkIfGcmServerSettingsShouldBeSet", "Gcm.CheckIfGcmServerSettingsShouldBeSet"),
		readDesc(OpIWebSrvRemoteSettingsGetCertificateInfo, "getRemoteWebCertificateInfo", "IWebSrvRemoteSettings.GetCertificateInfo"),
		execDesc(OpIWebSrvRemoteSettingsSetCustomCertificate, "setRemoteWebCustomCertificate", DurationBounded, "IWebSrvRemoteSettings.SetCustomCertificate"),
		readDesc(OpIWebSrvRemoteSettingsGetCustomPkgHttpFqdn, "getCustomPkgHttpFqdn", "IWebSrvRemoteSettings.GetCustomPkgHttpFqdn"),
		execDesc(OpIWebSrvRemoteSettingsSetCustomPkgHttpFqdn, "setRemoteWebCustomPkgFqdn", DurationBounded, "IWebSrvRemoteSettings.SetCustomPkgHttpFqdn"),
		readDesc(OpIWebSrvRemoteSettingsIsHostWebServer, "isHostWebServer", "IWebSrvRemoteSettings.IsHostWebServer"),
		execDesc(OpIWebSrvRemoteSettingsSetRemoteWebServerHosts, "setRemoteWebServerHosts", DurationBounded, "IWebSrvRemoteSettings.SetRemoteWebServerHosts"),
		execDesc(OpIWebSrvRemoteSettingsSetWebSrvRemoteSettings, "setWebSrvRemoteSettings", DurationBounded, "IWebSrvRemoteSettings.SetWebSrvRemoteSettings"),
		readDesc(OpIWebSrvRemoteSettingsGetWebSrvRemoteSettings, "getWebSrvRemoteSettings", "IWebSrvRemoteSettings.GetWebSrvRemoteSettings"),
		readDesc(OpIWebSrvSettingsGetCertificateInfo, "getCertificateInfo", "IWebSrvSettings.GetCertificateInfo"),
		execDesc(OpIWebSrvSettingsSetCustomCertificate, "setWebCustomCertificate", DurationBounded, "IWebSrvSettings.SetCustomCertificate"),
		execDesc(OpIWebSrvSettingsSetCustomPkgHttpFqdn, "setWebCustomPkgFqdn", DurationBounded, "IWebSrvSettings.SetCustomPkgHttpFqdn"),
		readDesc(OpKeyService2ExportDpeKeys, "exportDpeKeys", "KeyService2.ExportDpeKeys"),
		updateDesc(OpKeyService2ImportDpeKeys, "importDpeKeys", BlastRadiusServer, "KeyService2.ImportDpeKeys"),
		readDesc(OpKsnInternalVerifyNKsnSettings, "verifyNKsnSettings", "KsnInternal.VerifyNKsnSettings"),
		readDesc(OpKsnInternalGetNKsnEula, "getNKsnEula", "KsnInternal.GetNKsnEula"),
		readDesc(OpKsnInternalGetNKsnEulas, "getNKsnEulas", "KsnInternal.GetNKsnEulas"),
		execDesc(OpKsnInternalSendKsnStatistics, "sendKsnStatistics", DurationBounded, "KsnInternal.SendKsnStatistics"),
		readDesc(OpKsnInternalVerifyKpsnConfigLoc, "verifyKpsnConfigLoc", "KsnInternal.VerifyKpsnConfigLoc"),
		updateDesc(OpMigrationDataExport, "export", BlastRadiusServer, "MigrationData.Export"),
		readDesc(OpMigrationDataCancelExport, "cancelExport", "MigrationData.CancelExport"),
		updateDesc(OpMigrationDataImport, "import", BlastRadiusServer, "MigrationData.Import"),
		updateDesc(OpOAuth2UpdateClients, "updateClients", BlastRadiusServer, "OAuth2.UpdateClients"),
		deleteDesc(OpOAuth2DeleteClients, "deleteClients", EvidenceDocumented, "OAuth2.DeleteClients"),
		readDesc(OpOAuth2GetNewClients, "getNewClients", "OAuth2.GetNewClients"),
		updateDesc(OpOAuth2ApproveNewClients, "approveNewClients", BlastRadiusServer, "OAuth2.ApproveNewClients"),
		deleteDesc(OpOAuth2DeclineNewClients, "declineNewClients", EvidenceDocumented, "OAuth2.DeclineNewClients"),
		readDesc(OpOAuth2GetClientsToRegistration, "getClientsToRegistration", "OAuth2.GetClientsToRegistration"),
		updateDesc(OpOAuth2ConfirmClientsRegistration, "confirmClientsRegistration", BlastRadiusServer, "OAuth2.ConfirmClientsRegistration"),
		deleteDesc(OpOAuth2DeclineClientsRegistration, "declineClientsRegistration", EvidenceDocumented, "OAuth2.DeclineClientsRegistration"),
		updateDesc(OpOAuth2UpdateResServers, "updateResServers", BlastRadiusServer, "OAuth2.UpdateResServers"),
		deleteDesc(OpOAuth2DeleteResServers, "deleteResServers", EvidenceDocumented, "OAuth2.DeleteResServers"),
		readDesc(OpOAuth2GetNewResServers, "getNewResServers", "OAuth2.GetNewResServers"),
		updateDesc(OpOAuth2ApproveNewResServers, "approveNewResServers", BlastRadiusServer, "OAuth2.ApproveNewResServers"),
		deleteDesc(OpOAuth2DeclineNewResServers, "declineNewResServers", EvidenceDocumented, "OAuth2.DeclineNewResServers"),
		readDesc(OpOAuth2GetResServersToRegistration, "getResServersToRegistration", "OAuth2.GetResServersToRegistration"),
		updateDesc(OpOAuth2ConfirmResServersRegistration, "confirmResServersRegistration", BlastRadiusServer, "OAuth2.ConfirmResServersRegistration"),
		deleteDesc(OpOAuth2DeclineResServersRegistration, "declineResServersRegistration", EvidenceDocumented, "OAuth2.DeclineResServersRegistration"),
		readDesc(OpetrFilesGetInfo, "getInfo", "RetrFiles.GetInfo"),
		readDesc(OpetrFilesGetInfoAsync, "getInfoAsync", "RetrFiles.GetInfoAsync"),
		readDesc(OpetrFilesGetInfoAsync2, "getInfoAsync2", "RetrFiles.GetInfoAsync2"),
		updateDesc(OpetrFilesAddConsoleRetrRequest, "addConsoleRetrRequest", BlastRadiusServer, "RetrFiles.AddConsoleRetrRequest"),
		readDesc(OpServerTransportSettingsIsFeatureActive, "isFeatureActive", "ServerTransportSettings.IsFeatureActive"),
		readDesc(OpServerTransportSettingsIsFeatureActiveEx, "isFeatureActiveEx", "ServerTransportSettings.IsFeatureActiveEx"),
		execDesc(OpServerTransportSettingsSetFeatureActive, "setFeatureActive", DurationBounded, "ServerTransportSettings.SetFeatureActive"),
		execDesc(OpServerTransportSettingsSetFeatureActiveEx, "setFeatureActiveEx", DurationBounded, "ServerTransportSettings.SetFeatureActiveEx"),
		execDesc(OpServerTransportSettingsSetFeatureSettings, "setFeatureSettings", DurationBounded, "ServerTransportSettings.SetFeatureSettings"),
		execDesc(OpServerTransportSettingsSetFeatureSettingsEx, "setFeatureSettingsEx", DurationBounded, "ServerTransportSettings.SetFeatureSettingsEx"),
		readDesc(OpServerTransportSettingsGetFeatureSettings, "getFeatureSettings", "ServerTransportSettings.GetFeatureSettings"),
		readDesc(OpServerTransportSettingsGetFeatureSettingsEx, "getFeatureSettingsEx", "ServerTransportSettings.GetFeatureSettingsEx"),
		readDesc(OpServerTransportSettingsGetCustomSrvCertificateInfo, "getCustomSrvCertificateInfo", "ServerTransportSettings.GetCustomSrvCertificateInfo"),
		readDesc(OpServerTransportSettingsGetCustomSrvCertificateInfoEx, "getCustomSrvCertificateInfoEx", "ServerTransportSettings.GetCustomSrvCertificateInfoEx"),
		execDesc(OpServerTransportSettingsSetCustomSrvCertificate, "setCustomSrvCertificate", DurationBounded, "ServerTransportSettings.SetCustomSrvCertificate"),
		execDesc(OpServerTransportSettingsSetCustomSrvCertificateEx, "setCustomSrvCertificateEx", DurationBounded, "ServerTransportSettings.SetCustomSrvCertificateEx"),
		readDesc(OpServerTransportSettingsCheckDefaultCertificateExists, "checkDefaultCertificateExists", "ServerTransportSettings.CheckDefaultCertificateExists"),
		execDesc(OpServerTransportSettingsSetOrCreateDefaultCertificate, "setOrCreateDefaultCertificate", DurationBounded, "ServerTransportSettings.SetOrCreateDefaultCertificate"),
		readDesc(OpServerTransportSettingsGetDefaultConnectionSettings, "getDefaultConnectionSettings", "ServerTransportSettings.GetDefaultConnectionSettings"),
		readDesc(OpServerTransportSettingsGetCurrentConnectionSettings, "getCurrentConnectionSettings", "ServerTransportSettings.GetCurrentConnectionSettings"),
		readDesc(OpServerTransportSettingsGetCurrentConnectionSettingsEx, "getCurrentConnectionSettingsEx", "ServerTransportSettings.GetCurrentConnectionSettingsEx"),
		execDesc(OpServerTransportSettingsResetDefaultReserveCertificate, "resetDefaultReserveCertificate", DurationBounded, "ServerTransportSettings.ResetDefaultReserveCertificate"),
		execDesc(OpServerTransportSettingsResetCstmReserveCertificate, "resetCstmReserveCertificate", DurationBounded, "ServerTransportSettings.ResetCstmReserveCertificate"),
		execDesc(OpServerTransportSettingsResetCstmReserveCertificateEx, "resetCstmReserveCertificateEx", DurationBounded, "ServerTransportSettings.ResetCstmReserveCertificateEx"),
		updateDesc(OpAdSecManagerApproveDetect, "approveDetect", BlastRadiusServer, "AdSecManager.ApproveDetect"),
		updateDesc(OpAdSecManagerDisproveDetect, "disproveDetect", BlastRadiusServer, "AdSecManager.DisproveDetect"),
		readDesc(OpAppCtrlApiGetExeFileInfo, "getExeFileInfo", "AppCtrlApi.GetExeFileInfo"),
		updateDesc(OpFileCategorizer2CreateCategory, "createCategory", BlastRadiusServer, "FileCategorizer2.CreateCategory"),
		readDesc(OpFileCategorizer2GetCategory, "getCategory", "FileCategorizer2.GetCategory"),
		readDesc(OpFileCategorizer2GetCategoryByUUID, "getCategoryByUUID", "FileCategorizer2.GetCategoryByUUID"),
		updateDesc(OpFileCategorizer2UpdateCategory, "updateCategory", BlastRadiusServer, "FileCategorizer2.UpdateCategory"),
		execDesc(OpFileCategorizer2ForceCategoryUpdate, "forceCategoryUpdate", DurationBounded, "FileCategorizer2.ForceCategoryUpdate"),
		updateDesc(OpFileCategorizer2DoStaticAnalysisAsync, "doStaticAnalysisAsync", BlastRadiusServer, "FileCategorizer2.DoStaticAnalysisAsync"),
		updateDesc(OpFileCategorizer2DoStaticAnalysisAsync2, "doStaticAnalysisAsync2", BlastRadiusServer, "FileCategorizer2.DoStaticAnalysisAsync2"),
		updateDesc(OpFileCategorizer2DoTestStaticAnalysisAsync, "doTestStaticAnalysisAsync", BlastRadiusServer, "FileCategorizer2.DoTestStaticAnalysisAsync"),
		updateDesc(OpFileCategorizer2DoTestStaticAnalysisAsync2, "doTestStaticAnalysisAsync2", BlastRadiusServer, "FileCategorizer2.DoTestStaticAnalysisAsync2"),
		execDesc(OpFileCategorizer2FinishStaticAnalysis, "finishStaticAnalysis", DurationBounded, "FileCategorizer2.FinishStaticAnalysis"),
		readDesc(OpFileCategorizer2GetSerializedCategoryBody, "getSerializedCategoryBody", "FileCategorizer2.GetSerializedCategoryBody"),
		readDesc(OpFileCategorizer2GetSerializedCategoryBody2, "getSerializedCategoryBody2", "FileCategorizer2.GetSerializedCategoryBody2"),
		readDesc(OpFileCategorizer2GetFileMetadata, "getFileMetadata", "FileCategorizer2.GetFileMetadata"),
		readDesc(OpFileCategorizer2GetFilesMetadata, "getFilesMetadata", "FileCategorizer2.GetFilesMetadata"),
		readDesc(OpFileCategorizer2GetFilesMetadataFromMSI, "getFilesMetadataFromMSI", "FileCategorizer2.GetFilesMetadataFromMSI"),
		readDesc(OpFileCategorizer2CancelFileMetadataOperations, "cancelFileMetadataOperations", "FileCategorizer2.CancelFileMetadataOperations"),
		updateDesc(OpFileCategorizer2AddExpressions, "addExpressions", BlastRadiusServer, "FileCategorizer2.AddExpressions"),
		updateDesc(OpFileCategorizer2UpdateExpressions, "updateExpressions", BlastRadiusServer, "FileCategorizer2.UpdateExpressions"),
		deleteDesc(OpFileCategorizer2DeleteExpression, "deleteExpression", EvidenceDocumented, "FileCategorizer2.DeleteExpression"),
		readDesc(OpIOsMdmCertOpenApiCanInstallCertificate, "canInstallCertificate", "IOsMdmCertOpenApi.CanInstallCertificate"),
		execDesc(OpIOsMdmCertOpenApiGenerateReserveServerCertificate, "generateReserveServerCertificate", DurationBounded, "IOsMdmCertOpenApi.GenerateReserveServerCertificate"),
		execDesc(OpMdmCertCtrlApiSetCertificateAsync2, "setCertificateAsync2", DurationBounded, "MdmCertCtrlApi.SetCertificateAsync2"),
		readDesc(OpMdmCertCtrlApiCancelSetCertificate2, "cancelSetCertificate2", "MdmCertCtrlApi.CancelSetCertificate2"),
		execDesc(OpMdmCertCtrlApiGeneratePackageAsync2, "generatePackageAsync2", DurationBounded, "MdmCertCtrlApi.GeneratePackageAsync2"),
		readDesc(OpMdmCertCtrlApiCancelGeneratePackage2, "cancelGeneratePackage2", "MdmCertCtrlApi.CancelGeneratePackage2"),
		updateDesc(OpMdmCertCtrlApiRenewCertificate, "renewCertificate", BlastRadiusServer, "MdmCertCtrlApi.RenewCertificate"),
		execDesc(OpMdmCertCtrlApiSetCertificateTag, "setCertificateTag", DurationBounded, "MdmCertCtrlApi.SetCertificateTag"),
		readDesc(OpMdmCertCtrlApiGetRestoreData, "getRestoreData", "MdmCertCtrlApi.GetRestoreData"),
		deleteDesc(OpMdmCertCtrlApiDeleteCertificates, "deleteCertificates", EvidenceDocumented, "MdmCertCtrlApi.DeleteCertificates"),
		readDesc(OpMdmCertCtrlApiGetCertificatePublic, "getCertificatePublic", "MdmCertCtrlApi.GetCertificatePublic"),
		readDesc(OpMdmCertCtrlApiCheckPkiAccount, "checkPkiAccount", "MdmCertCtrlApi.CheckPkiAccount"),
		readDesc(OpMdmCertCtrlApiGetPkiTemplates, "getPkiTemplates", "MdmCertCtrlApi.GetPkiTemplates"),
		readDesc(OpMdmCertCtrlApiGetPkiTemplatesByEKU, "getPkiTemplatesByEKU", "MdmCertCtrlApi.GetPkiTemplatesByEKU"),
		updateDesc(OpMdmCertCtrlApiUpdateIssuanceSettings, "updateIssuanceSettings", BlastRadiusServer, "MdmCertCtrlApi.UpdateIssuanceSettings"),
		readDesc(OpMdmCertCtrlApiGetIssuanceSettingsByType, "getIssuanceSettingsByType", "MdmCertCtrlApi.GetIssuanceSettingsByType"),
		readDesc(OpMdmCertCtrlApiGetPackagesByPackageProduct, "getPackagesByPackageProduct", "MdmCertCtrlApi.GetPackagesByPackageProduct"),
		readDesc(OpMdmCertCtrlApiCheckMailNotificationSettings, "checkMailNotificationSettings", "MdmCertCtrlApi.CheckMailNotificationSettings"),
		readDesc(OpMdmCertCtrlApiGetPkiAgentSettings, "getPkiAgentSettings", "MdmCertCtrlApi.GetPkiAgentSettings"),
		execDesc(OpMdmCertCtrlApiSetPkiAgentSettings, "setPkiAgentSettings", DurationBounded, "MdmCertCtrlApi.SetPkiAgentSettings"),
		updateDesc(OpUserDevicesApiUpdateDevice, "updateMobileDevice", BlastRadiusServer, "UserDevicesApi.UpdateDevice"),
		readDesc(OpUserDevicesApiGetDevice, "getMobileDevice", "UserDevicesApi.GetDevice"),
		readDesc(OpUserDevicesApiGetLatestDeviceActivityDate, "getLatestDeviceActivityDate", "UserDevicesApi.GetLatestDeviceActivityDate"),
		updateDesc(OpUserDevicesApiGlueDevices, "glueDevices", BlastRadiusServer, "UserDevicesApi.GlueDevices"),
		updateDesc(OpUserDevicesApiCreateEnrollmentPackage, "createEnrollmentPackage", BlastRadiusServer, "UserDevicesApi.CreateEnrollmentPackage"),
		readDesc(OpUserDevicesApiGetEnrollmentPackages, "getEnrollmentPackages", "UserDevicesApi.GetEnrollmentPackages"),
		readDesc(OpUserDevicesApiGetEnrollmentPackagesEx, "getEnrollmentPackagesEx", "UserDevicesApi.GetEnrollmentPackagesEx"),
		readDesc(OpUserDevicesApiGetEnrollmentPackage, "getEnrollmentPackage", "UserDevicesApi.GetEnrollmentPackage"),
		readDesc(OpUserDevicesApiGetEnrollmentPackageEx, "getEnrollmentPackageEx", "UserDevicesApi.GetEnrollmentPackageEx"),
		deleteDesc(OpUserDevicesApiDeleteEnrollmentPackage, "deleteEnrollmentPackage", EvidenceDocumented, "UserDevicesApi.DeleteEnrollmentPackage"),
		readDesc(OpUserDevicesApiGetEnrollmentPackageFileInfo, "getEnrollmentPackageFileInfo", "UserDevicesApi.GetEnrollmentPackageFileInfo"),
		readDesc(OpUserDevicesApiGetEnrollmentPackageFileData, "getEnrollmentPackageFileData", "UserDevicesApi.GetEnrollmentPackageFileData"),
		updateDesc(OpUserDevicesApiPostCommand, "postCommand", BlastRadiusServer, "UserDevicesApi.PostCommand"),
		updateDesc(OpUserDevicesApiPostCommand2, "postCommand2", BlastRadiusServer, "UserDevicesApi.PostCommand2"),
		execDesc(OpUserDevicesApiRecallCommand, "recallCommand", DurationBounded, "UserDevicesApi.RecallCommand"),
		readDesc(OpUserDevicesApiGetCommands, "getCommands", "UserDevicesApi.GetCommands"),
		readDesc(OpUserDevicesApiGetCommandsAll, "getCommandsAll", "UserDevicesApi.GetCommandsAll"),
		deleteDesc(OpUserDevicesApiDeleteCommand, "deleteCommand", EvidenceDocumented, "UserDevicesApi.DeleteCommand"),
		readDesc(OpUserDevicesApiGetDecipheredCommandList, "getDecipheredCommandList", "UserDevicesApi.GetDecipheredCommandList"),
		execDesc(OpUserDevicesApiGenerateQRCode, "generateQRCode", DurationBounded, "UserDevicesApi.GenerateQRCode"),
		readDesc(OpUserDevicesApiGetJournalRecords, "getJournalRecords", "UserDevicesApi.GetJournalRecords"),
		readDesc(OpUserDevicesApiGetSyncInfo, "getMobileSyncInfo", "UserDevicesApi.GetSyncInfo"),
		readDesc(OpUserDevicesApiGetMobileAgentSettingStorageData, "getMobileAgentSettingStorageData", "UserDevicesApi.GetMobileAgentSettingStorageData"),
		updateDesc(OpUserDevicesApiCreateEnrollmentPackage2, "createEnrollmentPackage2", BlastRadiusServer, "UserDevicesApi.CreateEnrollmentPackage2"),
		updateDesc(OpUserDevicesApiCreateEnrollmentPackage2Ex, "createEnrollmentPackage2Ex", BlastRadiusServer, "UserDevicesApi.CreateEnrollmentPackage2Ex"),
		updateDesc(OpUserDevicesApiCreateEnrollmentPackages, "createEnrollmentPackages", BlastRadiusServer, "UserDevicesApi.CreateEnrollmentPackages"),
		updateDesc(OpUserDevicesApiCreateEnrollmentPackagesMulti, "createEnrollmentPackagesMulti", BlastRadiusServer, "UserDevicesApi.CreateEnrollmentPackagesMulti"),
		readDesc(OpUserDevicesApiGetDevicesExtraData, "getDevicesExtraData", "UserDevicesApi.GetDevicesExtraData"),
		execDesc(OpUserDevicesApiSetSafeBrowserAutoinstallFlag, "setSafeBrowserAutoinstallFlag", DurationBounded, "UserDevicesApi.SetSafeBrowserAutoinstallFlag"),
		updateDesc(OpUserDevicesApiSspLoginAllowed, "sspLoginAllowed", BlastRadiusServer, "UserDevicesApi.SspLoginAllowed"),
		execDesc(OpUserDevicesApiGenerateQRCodeMulti, "generateQRCodeMulti", DurationBounded, "UserDevicesApi.GenerateQRCodeMulti"),
		readDesc(OpUserDevicesApiGetJournalRecords2, "getJournalRecords2", "UserDevicesApi.GetJournalRecords2"),
		readDesc(OpUserDevicesApiGetJournalCommandResult, "getJournalCommandResult", "UserDevicesApi.GetJournalCommandResult"),
		updateDesc(OpUserDevicesApiSaveEulaAndAccept, "saveEulaAndAccept", BlastRadiusServer, "UserDevicesApi.SaveEulaAndAccept"),
		readDesc(OpUserDevicesApiIsEulaAccepted, "isEulaAccepted", "UserDevicesApi.IsEulaAccepted"),
		readDesc(OpUserDevicesApiGetHostsUmdmInfo, "getHostsUmdmInfo", "UserDevicesApi.GetHostsUmdmInfo"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
