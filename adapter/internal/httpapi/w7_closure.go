package httpapi

import (
	"context"
	"net/http"
)

func w7ClosureRoutes() []route {
	return []route{
		{method: http.MethodGet, path: "/v1/server/sso/adfs/get_settings", operationID: "getSettings", serve: (*Handler).serveW7W7AdfsSsoGetSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/sso/adfs/get_jwks", operationID: "getJwks", serve: (*Handler).serveW7W7AdfsSsoGetJwksGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/adfs/set_settings", operationID: "setAdfsSettings", serve: (*Handler).serveW7W7AdfsSsoSetSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/adfs/set_adfs_enabled", operationID: "setAdfsEnabled", serve: (*Handler).serveW7W7AdfsSsoSetAdfsEnabledGeneric},
		{method: http.MethodGet, path: "/v1/server/sso/adfs/get_adfs_enabled", operationID: "getAdfsEnabled", serve: (*Handler).serveW7W7AdfsSsoGetAdfsEnabledGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/adfs/create_nonce_and_state_for_user_session", operationID: "createAdfsNonceAndState", serve: (*Handler).serveW7W7AdfsSsoCreateNonceAndStateForUserSessionGeneric},
		{method: http.MethodPost, path: "/v1/server/change_shared_folder", operationID: "changeSharedFolder", serve: (*Handler).serveW7W7AdmServerSettingsChangeSharedFolderGeneric},
		{method: http.MethodGet, path: "/v1/server/cert-pool/get_certificate_info", operationID: "getCertPoolCertificateInfo", serve: (*Handler).serveW7W7CertPoolCtrlGetCertificateInfoGeneric},
		{method: http.MethodPost, path: "/v1/server/cert-pool/set_certificate", operationID: "setCertificate", serve: (*Handler).serveW7W7CertPoolCtrlSetCertificateGeneric},
		{method: http.MethodGet, path: "/v1/server/cert-pool/details/get_certificate_info_details", operationID: "getCertificateInfoDetails", serve: (*Handler).serveW7W7CertPoolCtrl2GetCertificateInfoDetailsGeneric},
		{method: http.MethodPost, path: "/v1/server/database/check_backup_path", operationID: "checkBackupPath", serve: (*Handler).serveW7W7DatabaseInfoCheckBackupPathGeneric},
		{method: http.MethodPost, path: "/v1/server/database/check_backup_path2", operationID: "checkBackupPath2", serve: (*Handler).serveW7W7DatabaseInfoCheckBackupPath2Generic},
		{method: http.MethodPost, path: "/v1/server/database/check_backup_cloud_path", operationID: "checkBackupCloudPath", serve: (*Handler).serveW7W7DatabaseInfoCheckBackupCloudPathGeneric},
		{method: http.MethodPost, path: "/v1/server/database/check_backup_cloud_path2", operationID: "checkBackupCloudPath2", serve: (*Handler).serveW7W7DatabaseInfoCheckBackupCloudPath2Generic},
		{method: http.MethodGet, path: "/v1/server/sso/entra-id/get_jwks", operationID: "getEntraIdJwks", serve: (*Handler).serveW7W7EntraIdSsoGetJwksGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/set_settings", operationID: "setEntraIdSettings", serve: (*Handler).serveW7W7EntraIdSsoSetSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/set_entra_id_enabled", operationID: "setEntraIdEnabled", serve: (*Handler).serveW7W7EntraIdSsoSetEntraIdEnabledGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/create_nonce_and_state_for_user_session", operationID: "createEntraIdNonceAndState", serve: (*Handler).serveW7W7EntraIdSsoCreateNonceAndStateForUserSessionGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/validate_settings", operationID: "validateSettings", serve: (*Handler).serveW7W7EntraIdSsoValidateSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/start_scan_async", operationID: "startScanAsync", serve: (*Handler).serveW7W7EntraIdSsoStartScanAsyncGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/set_scanning_schedule", operationID: "setScanningSchedule", serve: (*Handler).serveW7W7EntraIdSsoSetScanningScheduleGeneric},
		{method: http.MethodGet, path: "/v1/server/sso/entra-id/get_scanning_schedule", operationID: "getScanningSchedule", serve: (*Handler).serveW7W7EntraIdSsoGetScanningScheduleGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/set_scanning_enabled_flag", operationID: "setScanningEnabledFlag", serve: (*Handler).serveW7W7EntraIdSsoSetScanningEnabledFlagGeneric},
		{method: http.MethodGet, path: "/v1/server/gcm/get_gcm_server_settings_ex", operationID: "getGcmServerSettingsEx", serve: (*Handler).serveW7W7GcmGetGcmServerSettingsExGeneric},
		{method: http.MethodPost, path: "/v1/server/gcm/update_gcm_server_settings", operationID: "updateGcmServerSettings", serve: (*Handler).serveW7W7GcmUpdateGcmServerSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/gcm/update_gcm_server_settings_ex", operationID: "updateGcmServerSettingsEx", serve: (*Handler).serveW7W7GcmUpdateGcmServerSettingsExGeneric},
		{method: http.MethodDelete, path: "/v1/server/gcm/delete_gcm_server_settings", operationID: "deleteGcmServerSettings", serve: (*Handler).serveW7W7GcmDeleteGcmServerSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/gcm/set_gcm_propagation2_vs", operationID: "setGcmPropagation2VS", serve: (*Handler).serveW7W7GcmSetGcmPropagation2VSGeneric},
		{method: http.MethodGet, path: "/v1/server/gcm/check_if_gcm_server_settings_should_be_set", operationID: "checkIfGcmServerSettingsShouldBeSet", serve: (*Handler).serveW7W7GcmCheckIfGcmServerSettingsShouldBeSetGeneric},
		{method: http.MethodGet, path: "/v1/server/web/remote/get_certificate_info", operationID: "getRemoteWebCertificateInfo", serve: (*Handler).serveW7W7IWebSrvRemoteSettingsGetCertificateInfoGeneric},
		{method: http.MethodPost, path: "/v1/server/web/remote/set_custom_certificate", operationID: "setRemoteWebCustomCertificate", serve: (*Handler).serveW7W7IWebSrvRemoteSettingsSetCustomCertificateGeneric},
		{method: http.MethodGet, path: "/v1/server/web/remote/get_custom_pkg_http_fqdn", operationID: "getCustomPkgHttpFqdn", serve: (*Handler).serveW7W7IWebSrvRemoteSettingsGetCustomPkgHttpFqdnGeneric},
		{method: http.MethodPost, path: "/v1/server/web/remote/set_custom_pkg_http_fqdn", operationID: "setRemoteWebCustomPkgFqdn", serve: (*Handler).serveW7W7IWebSrvRemoteSettingsSetCustomPkgHttpFqdnGeneric},
		{method: http.MethodGet, path: "/v1/server/web/remote/is_host_web_server", operationID: "isHostWebServer", serve: (*Handler).serveW7W7IWebSrvRemoteSettingsIsHostWebServerGeneric},
		{method: http.MethodPost, path: "/v1/server/web/remote/set_remote_web_server_hosts", operationID: "setRemoteWebServerHosts", serve: (*Handler).serveW7W7IWebSrvRemoteSettingsSetRemoteWebServerHostsGeneric},
		{method: http.MethodPost, path: "/v1/server/web/remote/set_web_srv_remote_settings", operationID: "setWebSrvRemoteSettings", serve: (*Handler).serveW7W7IWebSrvRemoteSettingsSetWebSrvRemoteSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/web/remote/get_web_srv_remote_settings", operationID: "getWebSrvRemoteSettings", serve: (*Handler).serveW7W7IWebSrvRemoteSettingsGetWebSrvRemoteSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/web/get_certificate_info", operationID: "getCertificateInfo", serve: (*Handler).serveW7W7IWebSrvSettingsGetCertificateInfoGeneric},
		{method: http.MethodPost, path: "/v1/server/web/set_custom_certificate", operationID: "setWebCustomCertificate", serve: (*Handler).serveW7W7IWebSrvSettingsSetCustomCertificateGeneric},
		{method: http.MethodPost, path: "/v1/server/web/set_custom_pkg_http_fqdn", operationID: "setWebCustomPkgFqdn", serve: (*Handler).serveW7W7IWebSrvSettingsSetCustomPkgHttpFqdnGeneric},
		{method: http.MethodGet, path: "/v1/server/keys/export_dpe_keys", operationID: "exportDpeKeys", serve: (*Handler).serveW7W7KeyService2ExportDpeKeysGeneric},
		{method: http.MethodPost, path: "/v1/server/keys/import_dpe_keys", operationID: "importDpeKeys", serve: (*Handler).serveW7W7KeyService2ImportDpeKeysGeneric},
		{method: http.MethodGet, path: "/v1/server/ksn/verify_n_ksn_settings", operationID: "verifyNKsnSettings", serve: (*Handler).serveW7W7KsnInternalVerifyNKsnSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/ksn/get_n_ksn_eula", operationID: "getNKsnEula", serve: (*Handler).serveW7W7KsnInternalGetNKsnEulaGeneric},
		{method: http.MethodGet, path: "/v1/server/ksn/get_n_ksn_eulas", operationID: "getNKsnEulas", serve: (*Handler).serveW7W7KsnInternalGetNKsnEulasGeneric},
		{method: http.MethodPost, path: "/v1/server/ksn/send_ksn_statistics", operationID: "sendKsnStatistics", serve: (*Handler).serveW7W7KsnInternalSendKsnStatisticsGeneric},
		{method: http.MethodGet, path: "/v1/server/ksn/verify_kpsn_config_loc", operationID: "verifyKpsnConfigLoc", serve: (*Handler).serveW7W7KsnInternalVerifyKpsnConfigLocGeneric},
		{method: http.MethodPost, path: "/v1/server/migration/export", operationID: "export", serve: (*Handler).serveW7W7MigrationDataExportGeneric},
		{method: http.MethodPost, path: "/v1/server/migration/cancel_export", operationID: "cancelExport", serve: (*Handler).serveW7W7MigrationDataCancelExportGeneric},
		{method: http.MethodPost, path: "/v1/server/migration/import", operationID: "import", serve: (*Handler).serveW7W7MigrationDataImportGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/update_clients", operationID: "updateClients", serve: (*Handler).serveW7W7OAuth2UpdateClientsGeneric},
		{method: http.MethodDelete, path: "/v1/server/oauth2/delete_clients", operationID: "deleteClients", serve: (*Handler).serveW7W7OAuth2DeleteClientsGeneric},
		{method: http.MethodGet, path: "/v1/server/oauth2/get_new_clients", operationID: "getNewClients", serve: (*Handler).serveW7W7OAuth2GetNewClientsGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/approve_new_clients", operationID: "approveNewClients", serve: (*Handler).serveW7W7OAuth2ApproveNewClientsGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/decline_new_clients", operationID: "declineNewClients", serve: (*Handler).serveW7W7OAuth2DeclineNewClientsGeneric},
		{method: http.MethodGet, path: "/v1/server/oauth2/get_clients_to_registration", operationID: "getClientsToRegistration", serve: (*Handler).serveW7W7OAuth2GetClientsToRegistrationGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/confirm_clients_registration", operationID: "confirmClientsRegistration", serve: (*Handler).serveW7W7OAuth2ConfirmClientsRegistrationGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/decline_clients_registration", operationID: "declineClientsRegistration", serve: (*Handler).serveW7W7OAuth2DeclineClientsRegistrationGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/update_res_servers", operationID: "updateResServers", serve: (*Handler).serveW7W7OAuth2UpdateResServersGeneric},
		{method: http.MethodDelete, path: "/v1/server/oauth2/delete_res_servers", operationID: "deleteResServers", serve: (*Handler).serveW7W7OAuth2DeleteResServersGeneric},
		{method: http.MethodGet, path: "/v1/server/oauth2/get_new_res_servers", operationID: "getNewResServers", serve: (*Handler).serveW7W7OAuth2GetNewResServersGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/approve_new_res_servers", operationID: "approveNewResServers", serve: (*Handler).serveW7W7OAuth2ApproveNewResServersGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/decline_new_res_servers", operationID: "declineNewResServers", serve: (*Handler).serveW7W7OAuth2DeclineNewResServersGeneric},
		{method: http.MethodGet, path: "/v1/server/oauth2/get_res_servers_to_registration", operationID: "getResServersToRegistration", serve: (*Handler).serveW7W7OAuth2GetResServersToRegistrationGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/confirm_res_servers_registration", operationID: "confirmResServersRegistration", serve: (*Handler).serveW7W7OAuth2ConfirmResServersRegistrationGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/decline_res_servers_registration", operationID: "declineResServersRegistration", serve: (*Handler).serveW7W7OAuth2DeclineResServersRegistrationGeneric},
		{method: http.MethodGet, path: "/v1/server/retrieved-files/get_info", operationID: "getInfo", serve: (*Handler).serveW7W7RetrFilesGetInfoGeneric},
		{method: http.MethodGet, path: "/v1/server/retrieved-files/get_info_async", operationID: "getInfoAsync", serve: (*Handler).serveW7W7RetrFilesGetInfoAsyncGeneric},
		{method: http.MethodGet, path: "/v1/server/retrieved-files/get_info_async2", operationID: "getInfoAsync2", serve: (*Handler).serveW7W7RetrFilesGetInfoAsync2Generic},
		{method: http.MethodPost, path: "/v1/server/retrieved-files/add_console_retr_request", operationID: "addConsoleRetrRequest", serve: (*Handler).serveW7W7RetrFilesAddConsoleRetrRequestGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/is_feature_active", operationID: "isFeatureActive", serve: (*Handler).serveW7W7ServerTransportSettingsIsFeatureActiveGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/is_feature_active_ex", operationID: "isFeatureActiveEx", serve: (*Handler).serveW7W7ServerTransportSettingsIsFeatureActiveExGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_feature_active", operationID: "setFeatureActive", serve: (*Handler).serveW7W7ServerTransportSettingsSetFeatureActiveGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_feature_active_ex", operationID: "setFeatureActiveEx", serve: (*Handler).serveW7W7ServerTransportSettingsSetFeatureActiveExGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_feature_settings", operationID: "setFeatureSettings", serve: (*Handler).serveW7W7ServerTransportSettingsSetFeatureSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_feature_settings_ex", operationID: "setFeatureSettingsEx", serve: (*Handler).serveW7W7ServerTransportSettingsSetFeatureSettingsExGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_feature_settings", operationID: "getFeatureSettings", serve: (*Handler).serveW7W7ServerTransportSettingsGetFeatureSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_feature_settings_ex", operationID: "getFeatureSettingsEx", serve: (*Handler).serveW7W7ServerTransportSettingsGetFeatureSettingsExGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_custom_srv_certificate_info", operationID: "getCustomSrvCertificateInfo", serve: (*Handler).serveW7W7ServerTransportSettingsGetCustomSrvCertificateInfoGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_custom_srv_certificate_info_ex", operationID: "getCustomSrvCertificateInfoEx", serve: (*Handler).serveW7W7ServerTransportSettingsGetCustomSrvCertificateInfoExGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_custom_srv_certificate", operationID: "setCustomSrvCertificate", serve: (*Handler).serveW7W7ServerTransportSettingsSetCustomSrvCertificateGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_custom_srv_certificate_ex", operationID: "setCustomSrvCertificateEx", serve: (*Handler).serveW7W7ServerTransportSettingsSetCustomSrvCertificateExGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/check_default_certificate_exists", operationID: "checkDefaultCertificateExists", serve: (*Handler).serveW7W7ServerTransportSettingsCheckDefaultCertificateExistsGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_or_create_default_certificate", operationID: "setOrCreateDefaultCertificate", serve: (*Handler).serveW7W7ServerTransportSettingsSetOrCreateDefaultCertificateGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_default_connection_settings", operationID: "getDefaultConnectionSettings", serve: (*Handler).serveW7W7ServerTransportSettingsGetDefaultConnectionSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_current_connection_settings", operationID: "getCurrentConnectionSettings", serve: (*Handler).serveW7W7ServerTransportSettingsGetCurrentConnectionSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_current_connection_settings_ex", operationID: "getCurrentConnectionSettingsEx", serve: (*Handler).serveW7W7ServerTransportSettingsGetCurrentConnectionSettingsExGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/reset_default_reserve_certificate", operationID: "resetDefaultReserveCertificate", serve: (*Handler).serveW7W7ServerTransportSettingsResetDefaultReserveCertificateGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/reset_cstm_reserve_certificate", operationID: "resetCstmReserveCertificate", serve: (*Handler).serveW7W7ServerTransportSettingsResetCstmReserveCertificateGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/reset_cstm_reserve_certificate_ex", operationID: "resetCstmReserveCertificateEx", serve: (*Handler).serveW7W7ServerTransportSettingsResetCstmReserveCertificateExGeneric},
		{method: http.MethodPost, path: "/v1/app-control/adsec/approve_detect", operationID: "approveDetect", serve: (*Handler).serveW7W7AdSecManagerApproveDetectGeneric},
		{method: http.MethodPost, path: "/v1/app-control/adsec/disprove_detect", operationID: "disproveDetect", serve: (*Handler).serveW7W7AdSecManagerDisproveDetectGeneric},
		{method: http.MethodGet, path: "/v1/app-control/exe/get_exe_file_info", operationID: "getExeFileInfo", serve: (*Handler).serveW7W7AppCtrlGetExeFileInfoGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/create_category", operationID: "createCategory", serve: (*Handler).serveW7W7FileCategorizer2CreateCategoryGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_category", operationID: "getCategory", serve: (*Handler).serveW7W7FileCategorizer2GetCategoryGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_category_by_uuid", operationID: "getCategoryByUUID", serve: (*Handler).serveW7W7FileCategorizer2GetCategoryByUUIDGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/update_category", operationID: "updateCategory", serve: (*Handler).serveW7W7FileCategorizer2UpdateCategoryGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/force_category_update", operationID: "forceCategoryUpdate", serve: (*Handler).serveW7W7FileCategorizer2ForceCategoryUpdateGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/do_static_analysis_async", operationID: "doStaticAnalysisAsync", serve: (*Handler).serveW7W7FileCategorizer2DoStaticAnalysisAsyncGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/do_static_analysis_async2", operationID: "doStaticAnalysisAsync2", serve: (*Handler).serveW7W7FileCategorizer2DoStaticAnalysisAsync2Generic},
		{method: http.MethodPost, path: "/v1/app-control/categories/do_test_static_analysis_async", operationID: "doTestStaticAnalysisAsync", serve: (*Handler).serveW7W7FileCategorizer2DoTestStaticAnalysisAsyncGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/do_test_static_analysis_async2", operationID: "doTestStaticAnalysisAsync2", serve: (*Handler).serveW7W7FileCategorizer2DoTestStaticAnalysisAsync2Generic},
		{method: http.MethodPost, path: "/v1/app-control/categories/finish_static_analysis", operationID: "finishStaticAnalysis", serve: (*Handler).serveW7W7FileCategorizer2FinishStaticAnalysisGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_serialized_category_body", operationID: "getSerializedCategoryBody", serve: (*Handler).serveW7W7FileCategorizer2GetSerializedCategoryBodyGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_serialized_category_body2", operationID: "getSerializedCategoryBody2", serve: (*Handler).serveW7W7FileCategorizer2GetSerializedCategoryBody2Generic},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_file_metadata", operationID: "getFileMetadata", serve: (*Handler).serveW7W7FileCategorizer2GetFileMetadataGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_files_metadata", operationID: "getFilesMetadata", serve: (*Handler).serveW7W7FileCategorizer2GetFilesMetadataGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_files_metadata_from_msi", operationID: "getFilesMetadataFromMSI", serve: (*Handler).serveW7W7FileCategorizer2GetFilesMetadataFromMSIGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/cancel_file_metadata_operations", operationID: "cancelFileMetadataOperations", serve: (*Handler).serveW7W7FileCategorizer2CancelFileMetadataOperationsGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/add_expressions", operationID: "addExpressions", serve: (*Handler).serveW7W7FileCategorizer2AddExpressionsGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/update_expressions", operationID: "updateExpressions", serve: (*Handler).serveW7W7FileCategorizer2UpdateExpressionsGeneric},
		{method: http.MethodDelete, path: "/v1/app-control/categories/delete_expression", operationID: "deleteExpression", serve: (*Handler).serveW7W7FileCategorizer2DeleteExpressionGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/can_install_certificate", operationID: "canInstallCertificate", serve: (*Handler).serveW7W7IOsMdmCertOpenCanInstallCertificateGeneric},
		{method: http.MethodPost, path: "/v1/mobile/certs/generate_reserve_server_certificate", operationID: "generateReserveServerCertificate", serve: (*Handler).serveW7W7IOsMdmCertOpenGenerateReserveServerCertificateGeneric},
		{method: http.MethodPost, path: "/v1/mobile/certs/set_certificate_async2", operationID: "setCertificateAsync2", serve: (*Handler).serveW7W7MdmCertCtrlSetCertificateAsync2Generic},
		{method: http.MethodPost, path: "/v1/mobile/certs/cancel_set_certificate2", operationID: "cancelSetCertificate2", serve: (*Handler).serveW7W7MdmCertCtrlCancelSetCertificate2Generic},
		{method: http.MethodPost, path: "/v1/mobile/certs/generate_package_async2", operationID: "generatePackageAsync2", serve: (*Handler).serveW7W7MdmCertCtrlGeneratePackageAsync2Generic},
		{method: http.MethodPost, path: "/v1/mobile/certs/cancel_generate_package2", operationID: "cancelGeneratePackage2", serve: (*Handler).serveW7W7MdmCertCtrlCancelGeneratePackage2Generic},
		{method: http.MethodPost, path: "/v1/mobile/certs/renew_certificate", operationID: "renewCertificate", serve: (*Handler).serveW7W7MdmCertCtrlRenewCertificateGeneric},
		{method: http.MethodPost, path: "/v1/mobile/certs/set_certificate_tag", operationID: "setCertificateTag", serve: (*Handler).serveW7W7MdmCertCtrlSetCertificateTagGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_restore_data", operationID: "getRestoreData", serve: (*Handler).serveW7W7MdmCertCtrlGetRestoreDataGeneric},
		{method: http.MethodDelete, path: "/v1/mobile/certs/delete_certificates", operationID: "deleteCertificates", serve: (*Handler).serveW7W7MdmCertCtrlDeleteCertificatesGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_certificate_public", operationID: "getCertificatePublic", serve: (*Handler).serveW7W7MdmCertCtrlGetCertificatePublicGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/check_pki_account", operationID: "checkPkiAccount", serve: (*Handler).serveW7W7MdmCertCtrlCheckPkiAccountGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_pki_templates", operationID: "getPkiTemplates", serve: (*Handler).serveW7W7MdmCertCtrlGetPkiTemplatesGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_pki_templates_by_eku", operationID: "getPkiTemplatesByEKU", serve: (*Handler).serveW7W7MdmCertCtrlGetPkiTemplatesByEKUGeneric},
		{method: http.MethodPost, path: "/v1/mobile/certs/update_issuance_settings", operationID: "updateIssuanceSettings", serve: (*Handler).serveW7W7MdmCertCtrlUpdateIssuanceSettingsGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_issuance_settings_by_type", operationID: "getIssuanceSettingsByType", serve: (*Handler).serveW7W7MdmCertCtrlGetIssuanceSettingsByTypeGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_packages_by_package_product", operationID: "getPackagesByPackageProduct", serve: (*Handler).serveW7W7MdmCertCtrlGetPackagesByPackageProductGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/check_mail_notification_settings", operationID: "checkMailNotificationSettings", serve: (*Handler).serveW7W7MdmCertCtrlCheckMailNotificationSettingsGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_pki_agent_settings", operationID: "getPkiAgentSettings", serve: (*Handler).serveW7W7MdmCertCtrlGetPkiAgentSettingsGeneric},
		{method: http.MethodPost, path: "/v1/mobile/certs/set_pki_agent_settings", operationID: "setPkiAgentSettings", serve: (*Handler).serveW7W7MdmCertCtrlSetPkiAgentSettingsGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/update_device", operationID: "updateMobileDevice", serve: (*Handler).serveW7W7UserDevicesUpdateDeviceGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_device", operationID: "getMobileDevice", serve: (*Handler).serveW7W7UserDevicesGetDeviceGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_latest_device_activity_date", operationID: "getLatestDeviceActivityDate", serve: (*Handler).serveW7W7UserDevicesGetLatestDeviceActivityDateGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/glue_devices", operationID: "glueDevices", serve: (*Handler).serveW7W7UserDevicesGlueDevicesGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/create_enrollment_package", operationID: "createEnrollmentPackage", serve: (*Handler).serveW7W7UserDevicesCreateEnrollmentPackageGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_packages", operationID: "getEnrollmentPackages", serve: (*Handler).serveW7W7UserDevicesGetEnrollmentPackagesGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_packages_ex", operationID: "getEnrollmentPackagesEx", serve: (*Handler).serveW7W7UserDevicesGetEnrollmentPackagesExGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_package", operationID: "getEnrollmentPackage", serve: (*Handler).serveW7W7UserDevicesGetEnrollmentPackageGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_package_ex", operationID: "getEnrollmentPackageEx", serve: (*Handler).serveW7W7UserDevicesGetEnrollmentPackageExGeneric},
		{method: http.MethodDelete, path: "/v1/mobile/devices/delete_enrollment_package", operationID: "deleteEnrollmentPackage", serve: (*Handler).serveW7W7UserDevicesDeleteEnrollmentPackageGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_package_file_info", operationID: "getEnrollmentPackageFileInfo", serve: (*Handler).serveW7W7UserDevicesGetEnrollmentPackageFileInfoGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_package_file_data", operationID: "getEnrollmentPackageFileData", serve: (*Handler).serveW7W7UserDevicesGetEnrollmentPackageFileDataGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/post_command", operationID: "postCommand", serve: (*Handler).serveW7W7UserDevicesPostCommandGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/post_command2", operationID: "postCommand2", serve: (*Handler).serveW7W7UserDevicesPostCommand2Generic},
		{method: http.MethodPost, path: "/v1/mobile/devices/recall_command", operationID: "recallCommand", serve: (*Handler).serveW7W7UserDevicesRecallCommandGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_commands", operationID: "getCommands", serve: (*Handler).serveW7W7UserDevicesGetCommandsGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_commands_all", operationID: "getCommandsAll", serve: (*Handler).serveW7W7UserDevicesGetCommandsAllGeneric},
		{method: http.MethodDelete, path: "/v1/mobile/devices/delete_command", operationID: "deleteCommand", serve: (*Handler).serveW7W7UserDevicesDeleteCommandGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_deciphered_command_list", operationID: "getDecipheredCommandList", serve: (*Handler).serveW7W7UserDevicesGetDecipheredCommandListGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/generate_qr_code", operationID: "generateQRCode", serve: (*Handler).serveW7W7UserDevicesGenerateQRCodeGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_journal_records", operationID: "getJournalRecords", serve: (*Handler).serveW7W7UserDevicesGetJournalRecordsGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_sync_info", operationID: "getMobileSyncInfo", serve: (*Handler).serveW7W7UserDevicesGetSyncInfoGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_mobile_agent_setting_storage_data", operationID: "getMobileAgentSettingStorageData", serve: (*Handler).serveW7W7UserDevicesGetMobileAgentSettingStorageDataGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/create_enrollment_package2", operationID: "createEnrollmentPackage2", serve: (*Handler).serveW7W7UserDevicesCreateEnrollmentPackage2Generic},
		{method: http.MethodPost, path: "/v1/mobile/devices/create_enrollment_package2_ex", operationID: "createEnrollmentPackage2Ex", serve: (*Handler).serveW7W7UserDevicesCreateEnrollmentPackage2ExGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/create_enrollment_packages", operationID: "createEnrollmentPackages", serve: (*Handler).serveW7W7UserDevicesCreateEnrollmentPackagesGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/create_enrollment_packages_multi", operationID: "createEnrollmentPackagesMulti", serve: (*Handler).serveW7W7UserDevicesCreateEnrollmentPackagesMultiGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_devices_extra_data", operationID: "getDevicesExtraData", serve: (*Handler).serveW7W7UserDevicesGetDevicesExtraDataGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/set_safe_browser_autoinstall_flag", operationID: "setSafeBrowserAutoinstallFlag", serve: (*Handler).serveW7W7UserDevicesSetSafeBrowserAutoinstallFlagGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/ssp_login_allowed", operationID: "sspLoginAllowed", serve: (*Handler).serveW7W7UserDevicesSspLoginAllowedGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/generate_qr_code_multi", operationID: "generateQRCodeMulti", serve: (*Handler).serveW7W7UserDevicesGenerateQRCodeMultiGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_journal_records2", operationID: "getJournalRecords2", serve: (*Handler).serveW7W7UserDevicesGetJournalRecords2Generic},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_journal_command_result", operationID: "getJournalCommandResult", serve: (*Handler).serveW7W7UserDevicesGetJournalCommandResultGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/save_eula_and_accept", operationID: "saveEulaAndAccept", serve: (*Handler).serveW7W7UserDevicesSaveEulaAndAcceptGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/is_eula_accepted", operationID: "isEulaAccepted", serve: (*Handler).serveW7W7UserDevicesIsEulaAcceptedGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_hosts_umdm_info", operationID: "getHostsUmdmInfo", serve: (*Handler).serveW7W7UserDevicesGetHostsUmdmInfoGeneric},
	}
}

func (h *Handler) serveW7W7AdfsSsoGetSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7AdfsSsoGetSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7AdfsSsoGetJwksGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7AdfsSsoGetJwksGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7AdfsSsoSetSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setAdfsSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7AdfsSsoSetSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7AdfsSsoSetAdfsEnabledGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setAdfsEnabled", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7AdfsSsoSetAdfsEnabledGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7AdfsSsoGetAdfsEnabledGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7AdfsSsoGetAdfsEnabledGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7AdfsSsoCreateNonceAndStateForUserSessionGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7AdfsSsoCreateNonceAndStateForUserSessionGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7AdmServerSettingsChangeSharedFolderGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7AdmServerSettingsChangeSharedFolderGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7CertPoolCtrlGetCertificateInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7CertPoolCtrlGetCertificateInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7CertPoolCtrlSetCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7CertPoolCtrlSetCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7CertPoolCtrl2GetCertificateInfoDetailsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7CertPoolCtrl2GetCertificateInfoDetailsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7DatabaseInfoCheckBackupPathGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "checkBackupPath", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7DatabaseInfoCheckBackupPathGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7DatabaseInfoCheckBackupPath2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "checkBackupPath2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7DatabaseInfoCheckBackupPath2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7DatabaseInfoCheckBackupCloudPathGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "checkBackupCloudPath", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7DatabaseInfoCheckBackupCloudPathGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7DatabaseInfoCheckBackupCloudPath2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "checkBackupCloudPath2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7DatabaseInfoCheckBackupCloudPath2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7EntraIdSsoGetJwksGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7EntraIdSsoGetJwksGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7EntraIdSsoSetSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setEntraIdSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7EntraIdSsoSetSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7EntraIdSsoSetEntraIdEnabledGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setEntraIdEnabled", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7EntraIdSsoSetEntraIdEnabledGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7EntraIdSsoCreateNonceAndStateForUserSessionGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7EntraIdSsoCreateNonceAndStateForUserSessionGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7EntraIdSsoValidateSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "validateSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7EntraIdSsoValidateSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7EntraIdSsoStartScanAsyncGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7EntraIdSsoStartScanAsyncGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7EntraIdSsoSetScanningScheduleGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setScanningSchedule", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7EntraIdSsoSetScanningScheduleGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7EntraIdSsoGetScanningScheduleGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7EntraIdSsoGetScanningScheduleGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7EntraIdSsoSetScanningEnabledFlagGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setScanningEnabledFlag", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7EntraIdSsoSetScanningEnabledFlagGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7GcmGetGcmServerSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7GcmGetGcmServerSettingsExGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7GcmUpdateGcmServerSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7GcmUpdateGcmServerSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7GcmUpdateGcmServerSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7GcmUpdateGcmServerSettingsExGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7GcmDeleteGcmServerSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteGcmServerSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7GcmDeleteGcmServerSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7GcmSetGcmPropagation2VSGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setGcmPropagation2VS", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7GcmSetGcmPropagation2VSGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7GcmCheckIfGcmServerSettingsShouldBeSetGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7GcmCheckIfGcmServerSettingsShouldBeSetGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7IWebSrvRemoteSettingsGetCertificateInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7IWebSrvRemoteSettingsGetCertificateInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7IWebSrvRemoteSettingsSetCustomCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setRemoteWebCustomCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7IWebSrvRemoteSettingsSetCustomCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7IWebSrvRemoteSettingsGetCustomPkgHttpFqdnGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7IWebSrvRemoteSettingsGetCustomPkgHttpFqdnGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7IWebSrvRemoteSettingsSetCustomPkgHttpFqdnGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setRemoteWebCustomPkgFqdn", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7IWebSrvRemoteSettingsSetCustomPkgHttpFqdnGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7IWebSrvRemoteSettingsIsHostWebServerGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7IWebSrvRemoteSettingsIsHostWebServerGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7IWebSrvRemoteSettingsSetRemoteWebServerHostsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setRemoteWebServerHosts", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7IWebSrvRemoteSettingsSetRemoteWebServerHostsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7IWebSrvRemoteSettingsSetWebSrvRemoteSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setWebSrvRemoteSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7IWebSrvRemoteSettingsSetWebSrvRemoteSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7IWebSrvRemoteSettingsGetWebSrvRemoteSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7IWebSrvRemoteSettingsGetWebSrvRemoteSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7IWebSrvSettingsGetCertificateInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7IWebSrvSettingsGetCertificateInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7IWebSrvSettingsSetCustomCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setWebCustomCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7IWebSrvSettingsSetCustomCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7IWebSrvSettingsSetCustomPkgHttpFqdnGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setWebCustomPkgFqdn", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7IWebSrvSettingsSetCustomPkgHttpFqdnGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7KeyService2ExportDpeKeysGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7KeyService2ExportDpeKeysGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7KeyService2ImportDpeKeysGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "importDpeKeys", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7KeyService2ImportDpeKeysGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7KsnInternalVerifyNKsnSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7KsnInternalVerifyNKsnSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7KsnInternalGetNKsnEulaGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7KsnInternalGetNKsnEulaGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7KsnInternalGetNKsnEulasGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7KsnInternalGetNKsnEulasGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7KsnInternalSendKsnStatisticsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "sendKsnStatistics", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7KsnInternalSendKsnStatisticsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7KsnInternalVerifyKpsnConfigLocGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7KsnInternalVerifyKpsnConfigLocGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MigrationDataExportGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "export", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Server().W7MigrationDataExportGeneric(ctx, body)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7MigrationDataCancelExportGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "cancelExport", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7MigrationDataCancelExportGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7MigrationDataImportGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "import", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Server().W7MigrationDataImportGeneric(ctx, body)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2UpdateClientsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateClients", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2UpdateClientsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2DeleteClientsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteClients", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2DeleteClientsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2GetNewClientsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7OAuth2GetNewClientsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7OAuth2ApproveNewClientsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "approveNewClients", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2ApproveNewClientsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2DeclineNewClientsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "declineNewClients", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2DeclineNewClientsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2GetClientsToRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7OAuth2GetClientsToRegistrationGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7OAuth2ConfirmClientsRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "confirmClientsRegistration", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2ConfirmClientsRegistrationGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2DeclineClientsRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "declineClientsRegistration", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2DeclineClientsRegistrationGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2UpdateResServersGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateResServers", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2UpdateResServersGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2DeleteResServersGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteResServers", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2DeleteResServersGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2GetNewResServersGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7OAuth2GetNewResServersGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7OAuth2ApproveNewResServersGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "approveNewResServers", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2ApproveNewResServersGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2DeclineNewResServersGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "declineNewResServers", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2DeclineNewResServersGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2GetResServersToRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7OAuth2GetResServersToRegistrationGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7OAuth2ConfirmResServersRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "confirmResServersRegistration", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2ConfirmResServersRegistrationGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7OAuth2DeclineResServersRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "declineResServersRegistration", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7OAuth2DeclineResServersRegistrationGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7RetrFilesGetInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7RetrFilesGetInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7RetrFilesGetInfoAsyncGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7RetrFilesGetInfoAsyncGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7RetrFilesGetInfoAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7RetrFilesGetInfoAsync2Generic(ctx, body)
	})
}

func (h *Handler) serveW7W7RetrFilesAddConsoleRetrRequestGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "addConsoleRetrRequest", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7RetrFilesAddConsoleRetrRequestGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsIsFeatureActiveGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7ServerTransportSettingsIsFeatureActiveGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsIsFeatureActiveExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7ServerTransportSettingsIsFeatureActiveExGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsSetFeatureActiveGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureActive", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7ServerTransportSettingsSetFeatureActiveGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsSetFeatureActiveExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureActiveEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7ServerTransportSettingsSetFeatureActiveExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsSetFeatureSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7ServerTransportSettingsSetFeatureSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsSetFeatureSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureSettingsEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7ServerTransportSettingsSetFeatureSettingsExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsGetFeatureSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7ServerTransportSettingsGetFeatureSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsGetFeatureSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7ServerTransportSettingsGetFeatureSettingsExGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsGetCustomSrvCertificateInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7ServerTransportSettingsGetCustomSrvCertificateInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsGetCustomSrvCertificateInfoExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7ServerTransportSettingsGetCustomSrvCertificateInfoExGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsSetCustomSrvCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setCustomSrvCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7ServerTransportSettingsSetCustomSrvCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsSetCustomSrvCertificateExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setCustomSrvCertificateEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7ServerTransportSettingsSetCustomSrvCertificateExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsCheckDefaultCertificateExistsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7ServerTransportSettingsCheckDefaultCertificateExistsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsSetOrCreateDefaultCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setOrCreateDefaultCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7ServerTransportSettingsSetOrCreateDefaultCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsGetDefaultConnectionSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7ServerTransportSettingsGetDefaultConnectionSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsGetCurrentConnectionSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7ServerTransportSettingsGetCurrentConnectionSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsGetCurrentConnectionSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().W7ServerTransportSettingsGetCurrentConnectionSettingsExGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsResetDefaultReserveCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "resetDefaultReserveCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7ServerTransportSettingsResetDefaultReserveCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsResetCstmReserveCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "resetCstmReserveCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7ServerTransportSettingsResetCstmReserveCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7ServerTransportSettingsResetCstmReserveCertificateExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "resetCstmReserveCertificateEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().W7ServerTransportSettingsResetCstmReserveCertificateExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7AdSecManagerApproveDetectGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "approveDetect", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().W7AdSecManagerApproveDetectGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7AdSecManagerDisproveDetectGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "disproveDetect", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().W7AdSecManagerDisproveDetectGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7AppCtrlGetExeFileInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7AppCtrlGetExeFileInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2CreateCategoryGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2CreateCategoryGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2GetCategoryGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2GetCategoryGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2GetCategoryByUUIDGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2GetCategoryByUUIDGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2UpdateCategoryGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateCategory", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().W7FileCategorizer2UpdateCategoryGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7FileCategorizer2ForceCategoryUpdateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "forceCategoryUpdate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().W7FileCategorizer2ForceCategoryUpdateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7FileCategorizer2DoStaticAnalysisAsyncGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "doStaticAnalysisAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().W7FileCategorizer2DoStaticAnalysisAsyncGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7FileCategorizer2DoStaticAnalysisAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2DoStaticAnalysisAsync2Generic(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2DoTestStaticAnalysisAsyncGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "doTestStaticAnalysisAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().W7FileCategorizer2DoTestStaticAnalysisAsyncGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7FileCategorizer2DoTestStaticAnalysisAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2DoTestStaticAnalysisAsync2Generic(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2FinishStaticAnalysisGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "finishStaticAnalysis", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().W7FileCategorizer2FinishStaticAnalysisGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7FileCategorizer2GetSerializedCategoryBodyGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2GetSerializedCategoryBodyGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2GetSerializedCategoryBody2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2GetSerializedCategoryBody2Generic(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2GetFileMetadataGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2GetFileMetadataGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2GetFilesMetadataGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2GetFilesMetadataGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2GetFilesMetadataFromMSIGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2GetFilesMetadataFromMSIGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2CancelFileMetadataOperationsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "cancelFileMetadataOperations", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().W7FileCategorizer2CancelFileMetadataOperationsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7FileCategorizer2AddExpressionsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2AddExpressionsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2UpdateExpressionsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2UpdateExpressionsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7FileCategorizer2DeleteExpressionGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.AppControl().W7FileCategorizer2DeleteExpressionGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7IOsMdmCertOpenCanInstallCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7IOsMdmCertOpenCanInstallCertificateGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7IOsMdmCertOpenGenerateReserveServerCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7IOsMdmCertOpenGenerateReserveServerCertificateGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlSetCertificateAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlSetCertificateAsync2Generic(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlCancelSetCertificate2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "cancelSetCertificate2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7MdmCertCtrlCancelSetCertificate2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7MdmCertCtrlGeneratePackageAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlGeneratePackageAsync2Generic(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlCancelGeneratePackage2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "cancelGeneratePackage2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7MdmCertCtrlCancelGeneratePackage2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7MdmCertCtrlRenewCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "renewCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7MdmCertCtrlRenewCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7MdmCertCtrlSetCertificateTagGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlSetCertificateTagGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlGetRestoreDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlGetRestoreDataGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlDeleteCertificatesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteCertificates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7MdmCertCtrlDeleteCertificatesGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7MdmCertCtrlGetCertificatePublicGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlGetCertificatePublicGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlCheckPkiAccountGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlCheckPkiAccountGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlGetPkiTemplatesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlGetPkiTemplatesGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlGetPkiTemplatesByEKUGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlGetPkiTemplatesByEKUGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlUpdateIssuanceSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateIssuanceSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7MdmCertCtrlUpdateIssuanceSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7MdmCertCtrlGetIssuanceSettingsByTypeGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlGetIssuanceSettingsByTypeGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlGetPackagesByPackageProductGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlGetPackagesByPackageProductGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlCheckMailNotificationSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlCheckMailNotificationSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlGetPkiAgentSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7MdmCertCtrlGetPkiAgentSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7MdmCertCtrlSetPkiAgentSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setPkiAgentSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7MdmCertCtrlSetPkiAgentSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7UserDevicesUpdateDeviceGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateMobileDevice", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7UserDevicesUpdateDeviceGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7UserDevicesGetDeviceGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetDeviceGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetLatestDeviceActivityDateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetLatestDeviceActivityDateGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGlueDevicesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "glueDevices", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7UserDevicesGlueDevicesGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7UserDevicesCreateEnrollmentPackageGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesCreateEnrollmentPackageGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetEnrollmentPackagesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetEnrollmentPackagesGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetEnrollmentPackagesExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetEnrollmentPackagesExGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetEnrollmentPackageGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetEnrollmentPackageGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetEnrollmentPackageExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetEnrollmentPackageExGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesDeleteEnrollmentPackageGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteEnrollmentPackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7UserDevicesDeleteEnrollmentPackageGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7UserDevicesGetEnrollmentPackageFileInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetEnrollmentPackageFileInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetEnrollmentPackageFileDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetEnrollmentPackageFileDataGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesPostCommandGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "postCommand", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7UserDevicesPostCommandGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7UserDevicesPostCommand2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "postCommand2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7UserDevicesPostCommand2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7UserDevicesRecallCommandGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "recallCommand", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Mobile().W7UserDevicesRecallCommandGeneric(ctx, body)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7UserDevicesGetCommandsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetCommandsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetCommandsAllGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetCommandsAllGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesDeleteCommandGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesDeleteCommandGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetDecipheredCommandListGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetDecipheredCommandListGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGenerateQRCodeGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGenerateQRCodeGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetJournalRecordsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetJournalRecordsGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetSyncInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetSyncInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetMobileAgentSettingStorageDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetMobileAgentSettingStorageDataGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesCreateEnrollmentPackage2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesCreateEnrollmentPackage2Generic(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesCreateEnrollmentPackage2ExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesCreateEnrollmentPackage2ExGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesCreateEnrollmentPackagesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesCreateEnrollmentPackagesGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesCreateEnrollmentPackagesMultiGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesCreateEnrollmentPackagesMultiGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetDevicesExtraDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetDevicesExtraDataGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesSetSafeBrowserAutoinstallFlagGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setSafeBrowserAutoinstallFlag", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7UserDevicesSetSafeBrowserAutoinstallFlagGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7UserDevicesSspLoginAllowedGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "sspLoginAllowed", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7UserDevicesSspLoginAllowedGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7UserDevicesGenerateQRCodeMultiGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGenerateQRCodeMultiGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetJournalRecords2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetJournalRecords2Generic(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetJournalCommandResultGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetJournalCommandResultGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesSaveEulaAndAcceptGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "saveEulaAndAccept", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().W7UserDevicesSaveEulaAndAcceptGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW7W7UserDevicesIsEulaAcceptedGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesIsEulaAcceptedGeneric(ctx, body)
	})
}

func (h *Handler) serveW7W7UserDevicesGetHostsUmdmInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().W7UserDevicesGetHostsUmdmInfoGeneric(ctx, body)
	})
}
