package kscapiadapter

// W7 closure canonical dotted Operation IDs.
const (
	OpW7AdfsSsoGetSettings                                    Operation = "adfs_sso.get_settings"
	OpW7AdfsSsoGetJwks                                        Operation = "adfs_sso.get_jwks"
	OpW7AdfsSsoSetSettings                                    Operation = "adfs_sso.set_settings"
	OpW7AdfsSsoSetAdfsEnabled                                 Operation = "adfs_sso.set_adfs_enabled"
	OpW7AdfsSsoGetAdfsEnabled                                 Operation = "adfs_sso.get_adfs_enabled"
	OpW7AdfsSsoCreateNonceAndStateForUserSession              Operation = "adfs_sso.create_nonce_and_state_for_user_session"
	OpW7AdmServerSettingsChangeSharedFolder                   Operation = "adm_server_settings.change_shared_folder"
	OpW7CertPoolCtrlGetCertificateInfo                        Operation = "cert_pool_ctrl.get_certificate_info"
	OpW7CertPoolCtrlSetCertificate                            Operation = "cert_pool_ctrl.set_certificate"
	OpW7CertPoolCtrl2GetCertificateInfoDetails                Operation = "cert_pool_ctrl2.get_certificate_info_details"
	OpW7DatabaseInfoCheckBackupPath                           Operation = "database_info.check_backup_path"
	OpW7DatabaseInfoCheckBackupPath2                          Operation = "database_info.check_backup_path2"
	OpW7DatabaseInfoCheckBackupCloudPath                      Operation = "database_info.check_backup_cloud_path"
	OpW7DatabaseInfoCheckBackupCloudPath2                     Operation = "database_info.check_backup_cloud_path2"
	OpW7EntraIdSsoGetJwks                                     Operation = "entra_id_sso.get_jwks"
	OpW7EntraIdSsoSetSettings                                 Operation = "entra_id_sso.set_settings"
	OpW7EntraIdSsoSetEntraIdEnabled                           Operation = "entra_id_sso.set_entra_id_enabled"
	OpW7EntraIdSsoCreateNonceAndStateForUserSession           Operation = "entra_id_sso.create_nonce_and_state_for_user_session"
	OpW7EntraIdSsoValidateSettings                            Operation = "entra_id_sso.validate_settings"
	OpW7EntraIdSsoStartScanAsync                              Operation = "entra_id_sso.start_scan_async"
	OpW7EntraIdSsoSetScanningSchedule                         Operation = "entra_id_sso.set_scanning_schedule"
	OpW7EntraIdSsoGetScanningSchedule                         Operation = "entra_id_sso.get_scanning_schedule"
	OpW7EntraIdSsoSetScanningEnabledFlag                      Operation = "entra_id_sso.set_scanning_enabled_flag"
	OpW7GcmGetGcmServerSettingsEx                             Operation = "gcm.get_gcm_server_settings_ex"
	OpW7GcmUpdateGcmServerSettings                            Operation = "gcm.update_gcm_server_settings"
	OpW7GcmUpdateGcmServerSettingsEx                          Operation = "gcm.update_gcm_server_settings_ex"
	OpW7GcmDeleteGcmServerSettings                            Operation = "gcm.delete_gcm_server_settings"
	OpW7GcmSetGcmPropagation2VS                               Operation = "gcm.set_gcm_propagation2_vs"
	OpW7GcmCheckIfGcmServerSettingsShouldBeSet                Operation = "gcm.check_if_gcm_server_settings_should_be_set"
	OpW7IWebSrvRemoteSettingsGetCertificateInfo               Operation = "i_web_srv_remote_settings.get_certificate_info"
	OpW7IWebSrvRemoteSettingsSetCustomCertificate             Operation = "i_web_srv_remote_settings.set_custom_certificate"
	OpW7IWebSrvRemoteSettingsGetCustomPkgHttpFqdn             Operation = "i_web_srv_remote_settings.get_custom_pkg_http_fqdn"
	OpW7IWebSrvRemoteSettingsSetCustomPkgHttpFqdn             Operation = "i_web_srv_remote_settings.set_custom_pkg_http_fqdn"
	OpW7IWebSrvRemoteSettingsIsHostWebServer                  Operation = "i_web_srv_remote_settings.is_host_web_server"
	OpW7IWebSrvRemoteSettingsSetRemoteWebServerHosts          Operation = "i_web_srv_remote_settings.set_remote_web_server_hosts"
	OpW7IWebSrvRemoteSettingsSetWebSrvRemoteSettings          Operation = "i_web_srv_remote_settings.set_web_srv_remote_settings"
	OpW7IWebSrvRemoteSettingsGetWebSrvRemoteSettings          Operation = "i_web_srv_remote_settings.get_web_srv_remote_settings"
	OpW7IWebSrvSettingsGetCertificateInfo                     Operation = "i_web_srv_settings.get_certificate_info"
	OpW7IWebSrvSettingsSetCustomCertificate                   Operation = "i_web_srv_settings.set_custom_certificate"
	OpW7IWebSrvSettingsSetCustomPkgHttpFqdn                   Operation = "i_web_srv_settings.set_custom_pkg_http_fqdn"
	OpW7KeyService2ExportDpeKeys                              Operation = "key_service2.export_dpe_keys"
	OpW7KeyService2ImportDpeKeys                              Operation = "key_service2.import_dpe_keys"
	OpW7KsnInternalVerifyNKsnSettings                         Operation = "ksn_internal.verify_n_ksn_settings"
	OpW7KsnInternalGetNKsnEula                                Operation = "ksn_internal.get_n_ksn_eula"
	OpW7KsnInternalGetNKsnEulas                               Operation = "ksn_internal.get_n_ksn_eulas"
	OpW7KsnInternalSendKsnStatistics                          Operation = "ksn_internal.send_ksn_statistics"
	OpW7KsnInternalVerifyKpsnConfigLoc                        Operation = "ksn_internal.verify_kpsn_config_loc"
	OpW7MigrationDataExport                                   Operation = "migration_data.export"
	OpW7MigrationDataCancelExport                             Operation = "migration_data.cancel_export"
	OpW7MigrationDataImport                                   Operation = "migration_data.import"
	OpW7OAuth2UpdateClients                                   Operation = "o_auth2.update_clients"
	OpW7OAuth2DeleteClients                                   Operation = "o_auth2.delete_clients"
	OpW7OAuth2GetNewClients                                   Operation = "o_auth2.get_new_clients"
	OpW7OAuth2ApproveNewClients                               Operation = "o_auth2.approve_new_clients"
	OpW7OAuth2DeclineNewClients                               Operation = "o_auth2.decline_new_clients"
	OpW7OAuth2GetClientsToRegistration                        Operation = "o_auth2.get_clients_to_registration"
	OpW7OAuth2ConfirmClientsRegistration                      Operation = "o_auth2.confirm_clients_registration"
	OpW7OAuth2DeclineClientsRegistration                      Operation = "o_auth2.decline_clients_registration"
	OpW7OAuth2UpdateResServers                                Operation = "o_auth2.update_res_servers"
	OpW7OAuth2DeleteResServers                                Operation = "o_auth2.delete_res_servers"
	OpW7OAuth2GetNewResServers                                Operation = "o_auth2.get_new_res_servers"
	OpW7OAuth2ApproveNewResServers                            Operation = "o_auth2.approve_new_res_servers"
	OpW7OAuth2DeclineNewResServers                            Operation = "o_auth2.decline_new_res_servers"
	OpW7OAuth2GetResServersToRegistration                     Operation = "o_auth2.get_res_servers_to_registration"
	OpW7OAuth2ConfirmResServersRegistration                   Operation = "o_auth2.confirm_res_servers_registration"
	OpW7OAuth2DeclineResServersRegistration                   Operation = "o_auth2.decline_res_servers_registration"
	OpW7RetrFilesGetInfo                                      Operation = "retr_files.get_info"
	OpW7RetrFilesGetInfoAsync                                 Operation = "retr_files.get_info_async"
	OpW7RetrFilesGetInfoAsync2                                Operation = "retr_files.get_info_async2"
	OpW7RetrFilesAddConsoleRetrRequest                        Operation = "retr_files.add_console_retr_request"
	OpW7ServerTransportSettingsIsFeatureActive                Operation = "server_transport_settings.is_feature_active"
	OpW7ServerTransportSettingsIsFeatureActiveEx              Operation = "server_transport_settings.is_feature_active_ex"
	OpW7ServerTransportSettingsSetFeatureActive               Operation = "server_transport_settings.set_feature_active"
	OpW7ServerTransportSettingsSetFeatureActiveEx             Operation = "server_transport_settings.set_feature_active_ex"
	OpW7ServerTransportSettingsSetFeatureSettings             Operation = "server_transport_settings.set_feature_settings"
	OpW7ServerTransportSettingsSetFeatureSettingsEx           Operation = "server_transport_settings.set_feature_settings_ex"
	OpW7ServerTransportSettingsGetFeatureSettings             Operation = "server_transport_settings.get_feature_settings"
	OpW7ServerTransportSettingsGetFeatureSettingsEx           Operation = "server_transport_settings.get_feature_settings_ex"
	OpW7ServerTransportSettingsGetCustomSrvCertificateInfo    Operation = "server_transport_settings.get_custom_srv_certificate_info"
	OpW7ServerTransportSettingsGetCustomSrvCertificateInfoEx  Operation = "server_transport_settings.get_custom_srv_certificate_info_ex"
	OpW7ServerTransportSettingsSetCustomSrvCertificate        Operation = "server_transport_settings.set_custom_srv_certificate"
	OpW7ServerTransportSettingsSetCustomSrvCertificateEx      Operation = "server_transport_settings.set_custom_srv_certificate_ex"
	OpW7ServerTransportSettingsCheckDefaultCertificateExists  Operation = "server_transport_settings.check_default_certificate_exists"
	OpW7ServerTransportSettingsSetOrCreateDefaultCertificate  Operation = "server_transport_settings.set_or_create_default_certificate"
	OpW7ServerTransportSettingsGetDefaultConnectionSettings   Operation = "server_transport_settings.get_default_connection_settings"
	OpW7ServerTransportSettingsGetCurrentConnectionSettings   Operation = "server_transport_settings.get_current_connection_settings"
	OpW7ServerTransportSettingsGetCurrentConnectionSettingsEx Operation = "server_transport_settings.get_current_connection_settings_ex"
	OpW7ServerTransportSettingsResetDefaultReserveCertificate Operation = "server_transport_settings.reset_default_reserve_certificate"
	OpW7ServerTransportSettingsResetCstmReserveCertificate    Operation = "server_transport_settings.reset_cstm_reserve_certificate"
	OpW7ServerTransportSettingsResetCstmReserveCertificateEx  Operation = "server_transport_settings.reset_cstm_reserve_certificate_ex"
	OpW7AdSecManagerApproveDetect                             Operation = "ad_sec_manager.approve_detect"
	OpW7AdSecManagerDisproveDetect                            Operation = "ad_sec_manager.disprove_detect"
	OpW7AppCtrlApiGetExeFileInfo                              Operation = "app_ctrl_api.get_exe_file_info"
	OpW7FileCategorizer2CreateCategory                        Operation = "file_categorizer2.create_category"
	OpW7FileCategorizer2GetCategory                           Operation = "file_categorizer2.get_category"
	OpW7FileCategorizer2GetCategoryByUUID                     Operation = "file_categorizer2.get_category_by_uuid"
	OpW7FileCategorizer2UpdateCategory                        Operation = "file_categorizer2.update_category"
	OpW7FileCategorizer2ForceCategoryUpdate                   Operation = "file_categorizer2.force_category_update"
	OpW7FileCategorizer2DoStaticAnalysisAsync                 Operation = "file_categorizer2.do_static_analysis_async"
	OpW7FileCategorizer2DoStaticAnalysisAsync2                Operation = "file_categorizer2.do_static_analysis_async2"
	OpW7FileCategorizer2DoTestStaticAnalysisAsync             Operation = "file_categorizer2.do_test_static_analysis_async"
	OpW7FileCategorizer2DoTestStaticAnalysisAsync2            Operation = "file_categorizer2.do_test_static_analysis_async2"
	OpW7FileCategorizer2FinishStaticAnalysis                  Operation = "file_categorizer2.finish_static_analysis"
	OpW7FileCategorizer2GetSerializedCategoryBody             Operation = "file_categorizer2.get_serialized_category_body"
	OpW7FileCategorizer2GetSerializedCategoryBody2            Operation = "file_categorizer2.get_serialized_category_body2"
	OpW7FileCategorizer2GetFileMetadata                       Operation = "file_categorizer2.get_file_metadata"
	OpW7FileCategorizer2GetFilesMetadata                      Operation = "file_categorizer2.get_files_metadata"
	OpW7FileCategorizer2GetFilesMetadataFromMSI               Operation = "file_categorizer2.get_files_metadata_from_msi"
	OpW7FileCategorizer2CancelFileMetadataOperations          Operation = "file_categorizer2.cancel_file_metadata_operations"
	OpW7FileCategorizer2AddExpressions                        Operation = "file_categorizer2.add_expressions"
	OpW7FileCategorizer2UpdateExpressions                     Operation = "file_categorizer2.update_expressions"
	OpW7FileCategorizer2DeleteExpression                      Operation = "file_categorizer2.delete_expression"
	OpW7IOsMdmCertOpenApiCanInstallCertificate                Operation = "i_os_mdm_cert_open_api.can_install_certificate"
	OpW7IOsMdmCertOpenApiGenerateReserveServerCertificate     Operation = "i_os_mdm_cert_open_api.generate_reserve_server_certificate"
	OpW7MdmCertCtrlApiSetCertificateAsync2                    Operation = "mdm_cert_ctrl_api.set_certificate_async2"
	OpW7MdmCertCtrlApiCancelSetCertificate2                   Operation = "mdm_cert_ctrl_api.cancel_set_certificate2"
	OpW7MdmCertCtrlApiGeneratePackageAsync2                   Operation = "mdm_cert_ctrl_api.generate_package_async2"
	OpW7MdmCertCtrlApiCancelGeneratePackage2                  Operation = "mdm_cert_ctrl_api.cancel_generate_package2"
	OpW7MdmCertCtrlApiRenewCertificate                        Operation = "mdm_cert_ctrl_api.renew_certificate"
	OpW7MdmCertCtrlApiSetCertificateTag                       Operation = "mdm_cert_ctrl_api.set_certificate_tag"
	OpW7MdmCertCtrlApiGetRestoreData                          Operation = "mdm_cert_ctrl_api.get_restore_data"
	OpW7MdmCertCtrlApiDeleteCertificates                      Operation = "mdm_cert_ctrl_api.delete_certificates"
	OpW7MdmCertCtrlApiGetCertificatePublic                    Operation = "mdm_cert_ctrl_api.get_certificate_public"
	OpW7MdmCertCtrlApiCheckPkiAccount                         Operation = "mdm_cert_ctrl_api.check_pki_account"
	OpW7MdmCertCtrlApiGetPkiTemplates                         Operation = "mdm_cert_ctrl_api.get_pki_templates"
	OpW7MdmCertCtrlApiGetPkiTemplatesByEKU                    Operation = "mdm_cert_ctrl_api.get_pki_templates_by_eku"
	OpW7MdmCertCtrlApiUpdateIssuanceSettings                  Operation = "mdm_cert_ctrl_api.update_issuance_settings"
	OpW7MdmCertCtrlApiGetIssuanceSettingsByType               Operation = "mdm_cert_ctrl_api.get_issuance_settings_by_type"
	OpW7MdmCertCtrlApiGetPackagesByPackageProduct             Operation = "mdm_cert_ctrl_api.get_packages_by_package_product"
	OpW7MdmCertCtrlApiCheckMailNotificationSettings           Operation = "mdm_cert_ctrl_api.check_mail_notification_settings"
	OpW7MdmCertCtrlApiGetPkiAgentSettings                     Operation = "mdm_cert_ctrl_api.get_pki_agent_settings"
	OpW7MdmCertCtrlApiSetPkiAgentSettings                     Operation = "mdm_cert_ctrl_api.set_pki_agent_settings"
	OpW7UserDevicesApiUpdateDevice                            Operation = "user_devices_api.update_device"
	OpW7UserDevicesApiGetDevice                               Operation = "user_devices_api.get_device"
	OpW7UserDevicesApiGetLatestDeviceActivityDate             Operation = "user_devices_api.get_latest_device_activity_date"
	OpW7UserDevicesApiGlueDevices                             Operation = "user_devices_api.glue_devices"
	OpW7UserDevicesApiCreateEnrollmentPackage                 Operation = "user_devices_api.create_enrollment_package"
	OpW7UserDevicesApiGetEnrollmentPackages                   Operation = "user_devices_api.get_enrollment_packages"
	OpW7UserDevicesApiGetEnrollmentPackagesEx                 Operation = "user_devices_api.get_enrollment_packages_ex"
	OpW7UserDevicesApiGetEnrollmentPackage                    Operation = "user_devices_api.get_enrollment_package"
	OpW7UserDevicesApiGetEnrollmentPackageEx                  Operation = "user_devices_api.get_enrollment_package_ex"
	OpW7UserDevicesApiDeleteEnrollmentPackage                 Operation = "user_devices_api.delete_enrollment_package"
	OpW7UserDevicesApiGetEnrollmentPackageFileInfo            Operation = "user_devices_api.get_enrollment_package_file_info"
	OpW7UserDevicesApiGetEnrollmentPackageFileData            Operation = "user_devices_api.get_enrollment_package_file_data"
	OpW7UserDevicesApiPostCommand                             Operation = "user_devices_api.post_command"
	OpW7UserDevicesApiPostCommand2                            Operation = "user_devices_api.post_command2"
	OpW7UserDevicesApiRecallCommand                           Operation = "user_devices_api.recall_command"
	OpW7UserDevicesApiGetCommands                             Operation = "user_devices_api.get_commands"
	OpW7UserDevicesApiGetCommandsAll                          Operation = "user_devices_api.get_commands_all"
	OpW7UserDevicesApiDeleteCommand                           Operation = "user_devices_api.delete_command"
	OpW7UserDevicesApiGetDecipheredCommandList                Operation = "user_devices_api.get_deciphered_command_list"
	OpW7UserDevicesApiGenerateQRCode                          Operation = "user_devices_api.generate_qr_code"
	OpW7UserDevicesApiGetJournalRecords                       Operation = "user_devices_api.get_journal_records"
	OpW7UserDevicesApiGetSyncInfo                             Operation = "user_devices_api.get_sync_info"
	OpW7UserDevicesApiGetMobileAgentSettingStorageData        Operation = "user_devices_api.get_mobile_agent_setting_storage_data"
	OpW7UserDevicesApiCreateEnrollmentPackage2                Operation = "user_devices_api.create_enrollment_package2"
	OpW7UserDevicesApiCreateEnrollmentPackage2Ex              Operation = "user_devices_api.create_enrollment_package2_ex"
	OpW7UserDevicesApiCreateEnrollmentPackages                Operation = "user_devices_api.create_enrollment_packages"
	OpW7UserDevicesApiCreateEnrollmentPackagesMulti           Operation = "user_devices_api.create_enrollment_packages_multi"
	OpW7UserDevicesApiGetDevicesExtraData                     Operation = "user_devices_api.get_devices_extra_data"
	OpW7UserDevicesApiSetSafeBrowserAutoinstallFlag           Operation = "user_devices_api.set_safe_browser_autoinstall_flag"
	OpW7UserDevicesApiSspLoginAllowed                         Operation = "user_devices_api.ssp_login_allowed"
	OpW7UserDevicesApiGenerateQRCodeMulti                     Operation = "user_devices_api.generate_qr_code_multi"
	OpW7UserDevicesApiGetJournalRecords2                      Operation = "user_devices_api.get_journal_records2"
	OpW7UserDevicesApiGetJournalCommandResult                 Operation = "user_devices_api.get_journal_command_result"
	OpW7UserDevicesApiSaveEulaAndAccept                       Operation = "user_devices_api.save_eula_and_accept"
	OpW7UserDevicesApiIsEulaAccepted                          Operation = "user_devices_api.is_eula_accepted"
	OpW7UserDevicesApiGetHostsUmdmInfo                        Operation = "user_devices_api.get_hosts_umdm_info"
)

// W7ClosureDescriptors returns descriptors for W7 closure methods.
func W7ClosureDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		readDesc(OpW7AdfsSsoGetSettings, "getSettings", "AdfsSso.GetSettings"),
		readDesc(OpW7AdfsSsoGetJwks, "getJwks", "AdfsSso.GetJwks"),
		execDesc(OpW7AdfsSsoSetSettings, "setAdfsSettings", DurationBounded, "AdfsSso.SetSettings"),
		execDesc(OpW7AdfsSsoSetAdfsEnabled, "setAdfsEnabled", DurationBounded, "AdfsSso.SetAdfsEnabled"),
		readDesc(OpW7AdfsSsoGetAdfsEnabled, "getAdfsEnabled", "AdfsSso.GetAdfsEnabled"),
		updateDesc(OpW7AdfsSsoCreateNonceAndStateForUserSession, "createAdfsNonceAndState", BlastRadiusServer, "AdfsSso.CreateNonceAndStateForUserSession"),
		updateDesc(OpW7AdmServerSettingsChangeSharedFolder, "changeSharedFolder", BlastRadiusServer, "AdmServerSettings.ChangeSharedFolder"),
		readDesc(OpW7CertPoolCtrlGetCertificateInfo, "getCertPoolCertificateInfo", "CertPoolCtrl.GetCertificateInfo"),
		execDesc(OpW7CertPoolCtrlSetCertificate, "setCertificate", DurationBounded, "CertPoolCtrl.SetCertificate"),
		readDesc(OpW7CertPoolCtrl2GetCertificateInfoDetails, "getCertificateInfoDetails", "CertPoolCtrl2.GetCertificateInfoDetails"),
		readDesc(OpW7DatabaseInfoCheckBackupPath, "checkBackupPath", "DatabaseInfo.CheckBackupPath"),
		readDesc(OpW7DatabaseInfoCheckBackupPath2, "checkBackupPath2", "DatabaseInfo.CheckBackupPath2"),
		readDesc(OpW7DatabaseInfoCheckBackupCloudPath, "checkBackupCloudPath", "DatabaseInfo.CheckBackupCloudPath"),
		readDesc(OpW7DatabaseInfoCheckBackupCloudPath2, "checkBackupCloudPath2", "DatabaseInfo.CheckBackupCloudPath2"),
		readDesc(OpW7EntraIdSsoGetJwks, "getEntraIdJwks", "EntraIdSso.GetJwks"),
		execDesc(OpW7EntraIdSsoSetSettings, "setEntraIdSettings", DurationBounded, "EntraIdSso.SetSettings"),
		execDesc(OpW7EntraIdSsoSetEntraIdEnabled, "setEntraIdEnabled", DurationBounded, "EntraIdSso.SetEntraIdEnabled"),
		updateDesc(OpW7EntraIdSsoCreateNonceAndStateForUserSession, "createEntraIdNonceAndState", BlastRadiusServer, "EntraIdSso.CreateNonceAndStateForUserSession"),
		updateDesc(OpW7EntraIdSsoValidateSettings, "validateSettings", BlastRadiusServer, "EntraIdSso.ValidateSettings"),
		execDesc(OpW7EntraIdSsoStartScanAsync, "startScanAsync", DurationBounded, "EntraIdSso.StartScanAsync"),
		execDesc(OpW7EntraIdSsoSetScanningSchedule, "setScanningSchedule", DurationBounded, "EntraIdSso.SetScanningSchedule"),
		readDesc(OpW7EntraIdSsoGetScanningSchedule, "getScanningSchedule", "EntraIdSso.GetScanningSchedule"),
		execDesc(OpW7EntraIdSsoSetScanningEnabledFlag, "setScanningEnabledFlag", DurationBounded, "EntraIdSso.SetScanningEnabledFlag"),
		readDesc(OpW7GcmGetGcmServerSettingsEx, "getGcmServerSettingsEx", "Gcm.GetGcmServerSettingsEx"),
		updateDesc(OpW7GcmUpdateGcmServerSettings, "updateGcmServerSettings", BlastRadiusServer, "Gcm.UpdateGcmServerSettings"),
		updateDesc(OpW7GcmUpdateGcmServerSettingsEx, "updateGcmServerSettingsEx", BlastRadiusServer, "Gcm.UpdateGcmServerSettingsEx"),
		deleteDesc(OpW7GcmDeleteGcmServerSettings, "deleteGcmServerSettings", EvidenceDocumented, "Gcm.DeleteGcmServerSettings"),
		execDesc(OpW7GcmSetGcmPropagation2VS, "setGcmPropagation2VS", DurationBounded, "Gcm.SetGcmPropagation2VS"),
		readDesc(OpW7GcmCheckIfGcmServerSettingsShouldBeSet, "checkIfGcmServerSettingsShouldBeSet", "Gcm.CheckIfGcmServerSettingsShouldBeSet"),
		readDesc(OpW7IWebSrvRemoteSettingsGetCertificateInfo, "getRemoteWebCertificateInfo", "IWebSrvRemoteSettings.GetCertificateInfo"),
		execDesc(OpW7IWebSrvRemoteSettingsSetCustomCertificate, "setRemoteWebCustomCertificate", DurationBounded, "IWebSrvRemoteSettings.SetCustomCertificate"),
		readDesc(OpW7IWebSrvRemoteSettingsGetCustomPkgHttpFqdn, "getCustomPkgHttpFqdn", "IWebSrvRemoteSettings.GetCustomPkgHttpFqdn"),
		execDesc(OpW7IWebSrvRemoteSettingsSetCustomPkgHttpFqdn, "setRemoteWebCustomPkgFqdn", DurationBounded, "IWebSrvRemoteSettings.SetCustomPkgHttpFqdn"),
		readDesc(OpW7IWebSrvRemoteSettingsIsHostWebServer, "isHostWebServer", "IWebSrvRemoteSettings.IsHostWebServer"),
		execDesc(OpW7IWebSrvRemoteSettingsSetRemoteWebServerHosts, "setRemoteWebServerHosts", DurationBounded, "IWebSrvRemoteSettings.SetRemoteWebServerHosts"),
		execDesc(OpW7IWebSrvRemoteSettingsSetWebSrvRemoteSettings, "setWebSrvRemoteSettings", DurationBounded, "IWebSrvRemoteSettings.SetWebSrvRemoteSettings"),
		readDesc(OpW7IWebSrvRemoteSettingsGetWebSrvRemoteSettings, "getWebSrvRemoteSettings", "IWebSrvRemoteSettings.GetWebSrvRemoteSettings"),
		readDesc(OpW7IWebSrvSettingsGetCertificateInfo, "getCertificateInfo", "IWebSrvSettings.GetCertificateInfo"),
		execDesc(OpW7IWebSrvSettingsSetCustomCertificate, "setWebCustomCertificate", DurationBounded, "IWebSrvSettings.SetCustomCertificate"),
		execDesc(OpW7IWebSrvSettingsSetCustomPkgHttpFqdn, "setWebCustomPkgFqdn", DurationBounded, "IWebSrvSettings.SetCustomPkgHttpFqdn"),
		updateDesc(OpW7KeyService2ExportDpeKeys, "exportDpeKeys", BlastRadiusServer, "KeyService2.ExportDpeKeys"),
		updateDesc(OpW7KeyService2ImportDpeKeys, "importDpeKeys", BlastRadiusServer, "KeyService2.ImportDpeKeys"),
		updateDesc(OpW7KsnInternalVerifyNKsnSettings, "verifyNKsnSettings", BlastRadiusServer, "KsnInternal.VerifyNKsnSettings"),
		readDesc(OpW7KsnInternalGetNKsnEula, "getNKsnEula", "KsnInternal.GetNKsnEula"),
		readDesc(OpW7KsnInternalGetNKsnEulas, "getNKsnEulas", "KsnInternal.GetNKsnEulas"),
		execDesc(OpW7KsnInternalSendKsnStatistics, "sendKsnStatistics", DurationBounded, "KsnInternal.SendKsnStatistics"),
		updateDesc(OpW7KsnInternalVerifyKpsnConfigLoc, "verifyKpsnConfigLoc", BlastRadiusServer, "KsnInternal.VerifyKpsnConfigLoc"),
		updateDesc(OpW7MigrationDataExport, "export", BlastRadiusServer, "MigrationData.Export"),
		readDesc(OpW7MigrationDataCancelExport, "cancelExport", "MigrationData.CancelExport"),
		updateDesc(OpW7MigrationDataImport, "import", BlastRadiusServer, "MigrationData.Import"),
		updateDesc(OpW7OAuth2UpdateClients, "updateClients", BlastRadiusServer, "OAuth2.UpdateClients"),
		deleteDesc(OpW7OAuth2DeleteClients, "deleteClients", EvidenceDocumented, "OAuth2.DeleteClients"),
		readDesc(OpW7OAuth2GetNewClients, "getNewClients", "OAuth2.GetNewClients"),
		updateDesc(OpW7OAuth2ApproveNewClients, "approveNewClients", BlastRadiusServer, "OAuth2.ApproveNewClients"),
		deleteDesc(OpW7OAuth2DeclineNewClients, "declineNewClients", EvidenceDocumented, "OAuth2.DeclineNewClients"),
		readDesc(OpW7OAuth2GetClientsToRegistration, "getClientsToRegistration", "OAuth2.GetClientsToRegistration"),
		updateDesc(OpW7OAuth2ConfirmClientsRegistration, "confirmClientsRegistration", BlastRadiusServer, "OAuth2.ConfirmClientsRegistration"),
		deleteDesc(OpW7OAuth2DeclineClientsRegistration, "declineClientsRegistration", EvidenceDocumented, "OAuth2.DeclineClientsRegistration"),
		updateDesc(OpW7OAuth2UpdateResServers, "updateResServers", BlastRadiusServer, "OAuth2.UpdateResServers"),
		deleteDesc(OpW7OAuth2DeleteResServers, "deleteResServers", EvidenceDocumented, "OAuth2.DeleteResServers"),
		readDesc(OpW7OAuth2GetNewResServers, "getNewResServers", "OAuth2.GetNewResServers"),
		updateDesc(OpW7OAuth2ApproveNewResServers, "approveNewResServers", BlastRadiusServer, "OAuth2.ApproveNewResServers"),
		deleteDesc(OpW7OAuth2DeclineNewResServers, "declineNewResServers", EvidenceDocumented, "OAuth2.DeclineNewResServers"),
		readDesc(OpW7OAuth2GetResServersToRegistration, "getResServersToRegistration", "OAuth2.GetResServersToRegistration"),
		updateDesc(OpW7OAuth2ConfirmResServersRegistration, "confirmResServersRegistration", BlastRadiusServer, "OAuth2.ConfirmResServersRegistration"),
		deleteDesc(OpW7OAuth2DeclineResServersRegistration, "declineResServersRegistration", EvidenceDocumented, "OAuth2.DeclineResServersRegistration"),
		readDesc(OpW7RetrFilesGetInfo, "getInfo", "RetrFiles.GetInfo"),
		readDesc(OpW7RetrFilesGetInfoAsync, "getInfoAsync", "RetrFiles.GetInfoAsync"),
		readDesc(OpW7RetrFilesGetInfoAsync2, "getInfoAsync2", "RetrFiles.GetInfoAsync2"),
		updateDesc(OpW7RetrFilesAddConsoleRetrRequest, "addConsoleRetrRequest", BlastRadiusServer, "RetrFiles.AddConsoleRetrRequest"),
		readDesc(OpW7ServerTransportSettingsIsFeatureActive, "isFeatureActive", "ServerTransportSettings.IsFeatureActive"),
		readDesc(OpW7ServerTransportSettingsIsFeatureActiveEx, "isFeatureActiveEx", "ServerTransportSettings.IsFeatureActiveEx"),
		execDesc(OpW7ServerTransportSettingsSetFeatureActive, "setFeatureActive", DurationBounded, "ServerTransportSettings.SetFeatureActive"),
		execDesc(OpW7ServerTransportSettingsSetFeatureActiveEx, "setFeatureActiveEx", DurationBounded, "ServerTransportSettings.SetFeatureActiveEx"),
		execDesc(OpW7ServerTransportSettingsSetFeatureSettings, "setFeatureSettings", DurationBounded, "ServerTransportSettings.SetFeatureSettings"),
		execDesc(OpW7ServerTransportSettingsSetFeatureSettingsEx, "setFeatureSettingsEx", DurationBounded, "ServerTransportSettings.SetFeatureSettingsEx"),
		readDesc(OpW7ServerTransportSettingsGetFeatureSettings, "getFeatureSettings", "ServerTransportSettings.GetFeatureSettings"),
		readDesc(OpW7ServerTransportSettingsGetFeatureSettingsEx, "getFeatureSettingsEx", "ServerTransportSettings.GetFeatureSettingsEx"),
		readDesc(OpW7ServerTransportSettingsGetCustomSrvCertificateInfo, "getCustomSrvCertificateInfo", "ServerTransportSettings.GetCustomSrvCertificateInfo"),
		readDesc(OpW7ServerTransportSettingsGetCustomSrvCertificateInfoEx, "getCustomSrvCertificateInfoEx", "ServerTransportSettings.GetCustomSrvCertificateInfoEx"),
		execDesc(OpW7ServerTransportSettingsSetCustomSrvCertificate, "setCustomSrvCertificate", DurationBounded, "ServerTransportSettings.SetCustomSrvCertificate"),
		execDesc(OpW7ServerTransportSettingsSetCustomSrvCertificateEx, "setCustomSrvCertificateEx", DurationBounded, "ServerTransportSettings.SetCustomSrvCertificateEx"),
		readDesc(OpW7ServerTransportSettingsCheckDefaultCertificateExists, "checkDefaultCertificateExists", "ServerTransportSettings.CheckDefaultCertificateExists"),
		execDesc(OpW7ServerTransportSettingsSetOrCreateDefaultCertificate, "setOrCreateDefaultCertificate", DurationBounded, "ServerTransportSettings.SetOrCreateDefaultCertificate"),
		readDesc(OpW7ServerTransportSettingsGetDefaultConnectionSettings, "getDefaultConnectionSettings", "ServerTransportSettings.GetDefaultConnectionSettings"),
		readDesc(OpW7ServerTransportSettingsGetCurrentConnectionSettings, "getCurrentConnectionSettings", "ServerTransportSettings.GetCurrentConnectionSettings"),
		readDesc(OpW7ServerTransportSettingsGetCurrentConnectionSettingsEx, "getCurrentConnectionSettingsEx", "ServerTransportSettings.GetCurrentConnectionSettingsEx"),
		execDesc(OpW7ServerTransportSettingsResetDefaultReserveCertificate, "resetDefaultReserveCertificate", DurationBounded, "ServerTransportSettings.ResetDefaultReserveCertificate"),
		execDesc(OpW7ServerTransportSettingsResetCstmReserveCertificate, "resetCstmReserveCertificate", DurationBounded, "ServerTransportSettings.ResetCstmReserveCertificate"),
		execDesc(OpW7ServerTransportSettingsResetCstmReserveCertificateEx, "resetCstmReserveCertificateEx", DurationBounded, "ServerTransportSettings.ResetCstmReserveCertificateEx"),
		updateDesc(OpW7AdSecManagerApproveDetect, "approveDetect", BlastRadiusServer, "AdSecManager.ApproveDetect"),
		updateDesc(OpW7AdSecManagerDisproveDetect, "disproveDetect", BlastRadiusServer, "AdSecManager.DisproveDetect"),
		readDesc(OpW7AppCtrlApiGetExeFileInfo, "getExeFileInfo", "AppCtrlApi.GetExeFileInfo"),
		updateDesc(OpW7FileCategorizer2CreateCategory, "createCategory", BlastRadiusServer, "FileCategorizer2.CreateCategory"),
		readDesc(OpW7FileCategorizer2GetCategory, "getCategory", "FileCategorizer2.GetCategory"),
		readDesc(OpW7FileCategorizer2GetCategoryByUUID, "getCategoryByUUID", "FileCategorizer2.GetCategoryByUUID"),
		updateDesc(OpW7FileCategorizer2UpdateCategory, "updateCategory", BlastRadiusServer, "FileCategorizer2.UpdateCategory"),
		execDesc(OpW7FileCategorizer2ForceCategoryUpdate, "forceCategoryUpdate", DurationBounded, "FileCategorizer2.ForceCategoryUpdate"),
		updateDesc(OpW7FileCategorizer2DoStaticAnalysisAsync, "doStaticAnalysisAsync", BlastRadiusServer, "FileCategorizer2.DoStaticAnalysisAsync"),
		updateDesc(OpW7FileCategorizer2DoStaticAnalysisAsync2, "doStaticAnalysisAsync2", BlastRadiusServer, "FileCategorizer2.DoStaticAnalysisAsync2"),
		updateDesc(OpW7FileCategorizer2DoTestStaticAnalysisAsync, "doTestStaticAnalysisAsync", BlastRadiusServer, "FileCategorizer2.DoTestStaticAnalysisAsync"),
		updateDesc(OpW7FileCategorizer2DoTestStaticAnalysisAsync2, "doTestStaticAnalysisAsync2", BlastRadiusServer, "FileCategorizer2.DoTestStaticAnalysisAsync2"),
		execDesc(OpW7FileCategorizer2FinishStaticAnalysis, "finishStaticAnalysis", DurationBounded, "FileCategorizer2.FinishStaticAnalysis"),
		readDesc(OpW7FileCategorizer2GetSerializedCategoryBody, "getSerializedCategoryBody", "FileCategorizer2.GetSerializedCategoryBody"),
		readDesc(OpW7FileCategorizer2GetSerializedCategoryBody2, "getSerializedCategoryBody2", "FileCategorizer2.GetSerializedCategoryBody2"),
		readDesc(OpW7FileCategorizer2GetFileMetadata, "getFileMetadata", "FileCategorizer2.GetFileMetadata"),
		readDesc(OpW7FileCategorizer2GetFilesMetadata, "getFilesMetadata", "FileCategorizer2.GetFilesMetadata"),
		readDesc(OpW7FileCategorizer2GetFilesMetadataFromMSI, "getFilesMetadataFromMSI", "FileCategorizer2.GetFilesMetadataFromMSI"),
		readDesc(OpW7FileCategorizer2CancelFileMetadataOperations, "cancelFileMetadataOperations", "FileCategorizer2.CancelFileMetadataOperations"),
		updateDesc(OpW7FileCategorizer2AddExpressions, "addExpressions", BlastRadiusServer, "FileCategorizer2.AddExpressions"),
		updateDesc(OpW7FileCategorizer2UpdateExpressions, "updateExpressions", BlastRadiusServer, "FileCategorizer2.UpdateExpressions"),
		deleteDesc(OpW7FileCategorizer2DeleteExpression, "deleteExpression", EvidenceDocumented, "FileCategorizer2.DeleteExpression"),
		readDesc(OpW7IOsMdmCertOpenApiCanInstallCertificate, "canInstallCertificate", "IOsMdmCertOpenApi.CanInstallCertificate"),
		execDesc(OpW7IOsMdmCertOpenApiGenerateReserveServerCertificate, "generateReserveServerCertificate", DurationBounded, "IOsMdmCertOpenApi.GenerateReserveServerCertificate"),
		execDesc(OpW7MdmCertCtrlApiSetCertificateAsync2, "setCertificateAsync2", DurationBounded, "MdmCertCtrlApi.SetCertificateAsync2"),
		readDesc(OpW7MdmCertCtrlApiCancelSetCertificate2, "cancelSetCertificate2", "MdmCertCtrlApi.CancelSetCertificate2"),
		execDesc(OpW7MdmCertCtrlApiGeneratePackageAsync2, "generatePackageAsync2", DurationBounded, "MdmCertCtrlApi.GeneratePackageAsync2"),
		readDesc(OpW7MdmCertCtrlApiCancelGeneratePackage2, "cancelGeneratePackage2", "MdmCertCtrlApi.CancelGeneratePackage2"),
		updateDesc(OpW7MdmCertCtrlApiRenewCertificate, "renewCertificate", BlastRadiusServer, "MdmCertCtrlApi.RenewCertificate"),
		execDesc(OpW7MdmCertCtrlApiSetCertificateTag, "setCertificateTag", DurationBounded, "MdmCertCtrlApi.SetCertificateTag"),
		readDesc(OpW7MdmCertCtrlApiGetRestoreData, "getRestoreData", "MdmCertCtrlApi.GetRestoreData"),
		deleteDesc(OpW7MdmCertCtrlApiDeleteCertificates, "deleteCertificates", EvidenceDocumented, "MdmCertCtrlApi.DeleteCertificates"),
		readDesc(OpW7MdmCertCtrlApiGetCertificatePublic, "getCertificatePublic", "MdmCertCtrlApi.GetCertificatePublic"),
		readDesc(OpW7MdmCertCtrlApiCheckPkiAccount, "checkPkiAccount", "MdmCertCtrlApi.CheckPkiAccount"),
		readDesc(OpW7MdmCertCtrlApiGetPkiTemplates, "getPkiTemplates", "MdmCertCtrlApi.GetPkiTemplates"),
		readDesc(OpW7MdmCertCtrlApiGetPkiTemplatesByEKU, "getPkiTemplatesByEKU", "MdmCertCtrlApi.GetPkiTemplatesByEKU"),
		updateDesc(OpW7MdmCertCtrlApiUpdateIssuanceSettings, "updateIssuanceSettings", BlastRadiusServer, "MdmCertCtrlApi.UpdateIssuanceSettings"),
		readDesc(OpW7MdmCertCtrlApiGetIssuanceSettingsByType, "getIssuanceSettingsByType", "MdmCertCtrlApi.GetIssuanceSettingsByType"),
		readDesc(OpW7MdmCertCtrlApiGetPackagesByPackageProduct, "getPackagesByPackageProduct", "MdmCertCtrlApi.GetPackagesByPackageProduct"),
		readDesc(OpW7MdmCertCtrlApiCheckMailNotificationSettings, "checkMailNotificationSettings", "MdmCertCtrlApi.CheckMailNotificationSettings"),
		readDesc(OpW7MdmCertCtrlApiGetPkiAgentSettings, "getPkiAgentSettings", "MdmCertCtrlApi.GetPkiAgentSettings"),
		execDesc(OpW7MdmCertCtrlApiSetPkiAgentSettings, "setPkiAgentSettings", DurationBounded, "MdmCertCtrlApi.SetPkiAgentSettings"),
		updateDesc(OpW7UserDevicesApiUpdateDevice, "updateMobileDevice", BlastRadiusServer, "UserDevicesApi.UpdateDevice"),
		readDesc(OpW7UserDevicesApiGetDevice, "getMobileDevice", "UserDevicesApi.GetDevice"),
		readDesc(OpW7UserDevicesApiGetLatestDeviceActivityDate, "getLatestDeviceActivityDate", "UserDevicesApi.GetLatestDeviceActivityDate"),
		updateDesc(OpW7UserDevicesApiGlueDevices, "glueDevices", BlastRadiusServer, "UserDevicesApi.GlueDevices"),
		updateDesc(OpW7UserDevicesApiCreateEnrollmentPackage, "createEnrollmentPackage", BlastRadiusServer, "UserDevicesApi.CreateEnrollmentPackage"),
		readDesc(OpW7UserDevicesApiGetEnrollmentPackages, "getEnrollmentPackages", "UserDevicesApi.GetEnrollmentPackages"),
		readDesc(OpW7UserDevicesApiGetEnrollmentPackagesEx, "getEnrollmentPackagesEx", "UserDevicesApi.GetEnrollmentPackagesEx"),
		readDesc(OpW7UserDevicesApiGetEnrollmentPackage, "getEnrollmentPackage", "UserDevicesApi.GetEnrollmentPackage"),
		readDesc(OpW7UserDevicesApiGetEnrollmentPackageEx, "getEnrollmentPackageEx", "UserDevicesApi.GetEnrollmentPackageEx"),
		deleteDesc(OpW7UserDevicesApiDeleteEnrollmentPackage, "deleteEnrollmentPackage", EvidenceDocumented, "UserDevicesApi.DeleteEnrollmentPackage"),
		readDesc(OpW7UserDevicesApiGetEnrollmentPackageFileInfo, "getEnrollmentPackageFileInfo", "UserDevicesApi.GetEnrollmentPackageFileInfo"),
		readDesc(OpW7UserDevicesApiGetEnrollmentPackageFileData, "getEnrollmentPackageFileData", "UserDevicesApi.GetEnrollmentPackageFileData"),
		updateDesc(OpW7UserDevicesApiPostCommand, "postCommand", BlastRadiusServer, "UserDevicesApi.PostCommand"),
		updateDesc(OpW7UserDevicesApiPostCommand2, "postCommand2", BlastRadiusServer, "UserDevicesApi.PostCommand2"),
		execDesc(OpW7UserDevicesApiRecallCommand, "recallCommand", DurationBounded, "UserDevicesApi.RecallCommand"),
		readDesc(OpW7UserDevicesApiGetCommands, "getCommands", "UserDevicesApi.GetCommands"),
		readDesc(OpW7UserDevicesApiGetCommandsAll, "getCommandsAll", "UserDevicesApi.GetCommandsAll"),
		deleteDesc(OpW7UserDevicesApiDeleteCommand, "deleteCommand", EvidenceDocumented, "UserDevicesApi.DeleteCommand"),
		readDesc(OpW7UserDevicesApiGetDecipheredCommandList, "getDecipheredCommandList", "UserDevicesApi.GetDecipheredCommandList"),
		execDesc(OpW7UserDevicesApiGenerateQRCode, "generateQRCode", DurationBounded, "UserDevicesApi.GenerateQRCode"),
		readDesc(OpW7UserDevicesApiGetJournalRecords, "getJournalRecords", "UserDevicesApi.GetJournalRecords"),
		readDesc(OpW7UserDevicesApiGetSyncInfo, "getMobileSyncInfo", "UserDevicesApi.GetSyncInfo"),
		readDesc(OpW7UserDevicesApiGetMobileAgentSettingStorageData, "getMobileAgentSettingStorageData", "UserDevicesApi.GetMobileAgentSettingStorageData"),
		updateDesc(OpW7UserDevicesApiCreateEnrollmentPackage2, "createEnrollmentPackage2", BlastRadiusServer, "UserDevicesApi.CreateEnrollmentPackage2"),
		updateDesc(OpW7UserDevicesApiCreateEnrollmentPackage2Ex, "createEnrollmentPackage2Ex", BlastRadiusServer, "UserDevicesApi.CreateEnrollmentPackage2Ex"),
		updateDesc(OpW7UserDevicesApiCreateEnrollmentPackages, "createEnrollmentPackages", BlastRadiusServer, "UserDevicesApi.CreateEnrollmentPackages"),
		updateDesc(OpW7UserDevicesApiCreateEnrollmentPackagesMulti, "createEnrollmentPackagesMulti", BlastRadiusServer, "UserDevicesApi.CreateEnrollmentPackagesMulti"),
		readDesc(OpW7UserDevicesApiGetDevicesExtraData, "getDevicesExtraData", "UserDevicesApi.GetDevicesExtraData"),
		execDesc(OpW7UserDevicesApiSetSafeBrowserAutoinstallFlag, "setSafeBrowserAutoinstallFlag", DurationBounded, "UserDevicesApi.SetSafeBrowserAutoinstallFlag"),
		updateDesc(OpW7UserDevicesApiSspLoginAllowed, "sspLoginAllowed", BlastRadiusServer, "UserDevicesApi.SspLoginAllowed"),
		execDesc(OpW7UserDevicesApiGenerateQRCodeMulti, "generateQRCodeMulti", DurationBounded, "UserDevicesApi.GenerateQRCodeMulti"),
		readDesc(OpW7UserDevicesApiGetJournalRecords2, "getJournalRecords2", "UserDevicesApi.GetJournalRecords2"),
		readDesc(OpW7UserDevicesApiGetJournalCommandResult, "getJournalCommandResult", "UserDevicesApi.GetJournalCommandResult"),
		updateDesc(OpW7UserDevicesApiSaveEulaAndAccept, "saveEulaAndAccept", BlastRadiusServer, "UserDevicesApi.SaveEulaAndAccept"),
		readDesc(OpW7UserDevicesApiIsEulaAccepted, "isEulaAccepted", "UserDevicesApi.IsEulaAccepted"),
		readDesc(OpW7UserDevicesApiGetHostsUmdmInfo, "getHostsUmdmInfo", "UserDevicesApi.GetHostsUmdmInfo"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
