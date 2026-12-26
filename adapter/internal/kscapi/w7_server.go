package kscapi

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

// KSC OpenAPI v1.0 method paths for W7: Server settings, Application control,
// and Mobile devices (205 exposed methods across 22 classes).
//
// Coverage note: native-coverage.md lists 208 total methods across these 22 classes
// (114 Server settings + 28 App control + 66 Mobile devices). The 3 multitenancy
// methods inside UserDevicesApi (GetMultitenancyServersInfo,
// GetMultitenancyServerSettings, SetMultitenancyServerSettings) are excluded per D8
// and intentionally omitted from both constants and w7ServerMethodPolicies().
//
// Verified against KSC Linux 17.0.0.3992 via Limits.IsMethodPresent: 203 of the 205
// exposed methods returned true; both IOsMdmCertOpenApi methods returned false and
// direct calls returned KLSTD 1194/0 for instance ”.
const (
	// AdfsSso (6)
	W7MethodAdfsSsoGetSettings         = "/api/v1.0/AdfsSso.GetSettings"
	W7MethodAdfsSsoGetJwks             = "/api/v1.0/AdfsSso.GetJwks"
	W7MethodAdfsSsoSetSettings         = "/api/v1.0/AdfsSso.SetSettings"
	W7MethodAdfsSsoSetEnabled          = "/api/v1.0/AdfsSso.SetAdfsEnabled"
	W7MethodAdfsSsoGetEnabled          = "/api/v1.0/AdfsSso.GetAdfsEnabled"
	W7MethodAdfsSsoCreateNonceAndState = "/api/v1.0/AdfsSso.CreateNonceAndStateForUserSession"

	// AdmServerSettings (2)
	W7MethodAdmServerGetSharedFolder    = "/api/v1.0/AdmServerSettings.GetSharedFolder"
	W7MethodAdmServerChangeSharedFolder = "/api/v1.0/AdmServerSettings.ChangeSharedFolder"

	// CertPoolCtrl (2)
	W7MethodCertPoolGetCertificateInfo = "/api/v1.0/CertPoolCtrl.GetCertificateInfo"
	W7MethodCertPoolSetCertificate     = "/api/v1.0/CertPoolCtrl.SetCertificate"

	// CertPoolCtrl2 (1)
	W7MethodCertPool2GetCertificateInfoDetails = "/api/v1.0/CertPoolCtrl2.GetCertificateInfoDetails"

	// DatabaseInfo (9)
	W7MethodDatabaseGetDBSize             = "/api/v1.0/DatabaseInfo.GetDBSize"
	W7MethodDatabaseGetDBDataSize         = "/api/v1.0/DatabaseInfo.GetDBDataSize"
	W7MethodDatabaseGetDBEventsCount      = "/api/v1.0/DatabaseInfo.GetDBEventsCount"
	W7MethodDatabaseCheckBackupPath       = "/api/v1.0/DatabaseInfo.CheckBackupPath"
	W7MethodDatabaseCheckBackupPath2      = "/api/v1.0/DatabaseInfo.CheckBackupPath2"
	W7MethodDatabaseCheckBackupCloudPath  = "/api/v1.0/DatabaseInfo.CheckBackupCloudPath"
	W7MethodDatabaseCheckBackupCloudPath2 = "/api/v1.0/DatabaseInfo.CheckBackupCloudPath2"
	W7MethodDatabaseIsCloudSQL            = "/api/v1.0/DatabaseInfo.IsCloudSQL"
	W7MethodDatabaseIsLinuxSQL            = "/api/v1.0/DatabaseInfo.IsLinuxSQL"

	// EntraIdSso (12)
	W7MethodEntraIdGetSettings         = "/api/v1.0/EntraIdSso.GetSettings"
	W7MethodEntraIdGetJwks             = "/api/v1.0/EntraIdSso.GetJwks"
	W7MethodEntraIdSetSettings         = "/api/v1.0/EntraIdSso.SetSettings"
	W7MethodEntraIdSetEnabled          = "/api/v1.0/EntraIdSso.SetEntraIdEnabled"
	W7MethodEntraIdGetEnabled          = "/api/v1.0/EntraIdSso.GetEntraIdEnabled"
	W7MethodEntraIdCreateNonceAndState = "/api/v1.0/EntraIdSso.CreateNonceAndStateForUserSession"
	W7MethodEntraIdValidateSettings    = "/api/v1.0/EntraIdSso.ValidateSettings"
	W7MethodEntraIdStartScanAsync      = "/api/v1.0/EntraIdSso.StartScanAsync"
	W7MethodEntraIdSetScanningSchedule = "/api/v1.0/EntraIdSso.SetScanningSchedule"
	W7MethodEntraIdGetScanningSchedule = "/api/v1.0/EntraIdSso.GetScanningSchedule"
	W7MethodEntraIdSetScanningEnabled  = "/api/v1.0/EntraIdSso.SetScanningEnabledFlag"
	W7MethodEntraIdGetScanningEnabled  = "/api/v1.0/EntraIdSso.GetScanningEnabledFlag"

	// Gcm (9)
	W7MethodGcmGetServerSettings      = "/api/v1.0/Gcm.GetGcmServerSettings"
	W7MethodGcmGetServerSettingsEx    = "/api/v1.0/Gcm.GetGcmServerSettingsEx"
	W7MethodGcmUpdateServerSettings   = "/api/v1.0/Gcm.UpdateGcmServerSettings"
	W7MethodGcmUpdateServerSettingsEx = "/api/v1.0/Gcm.UpdateGcmServerSettingsEx"
	W7MethodGcmDeleteServerSettings   = "/api/v1.0/Gcm.DeleteGcmServerSettings"
	W7MethodGcmGetPropagation2VS      = "/api/v1.0/Gcm.GetGcmPropagation2VS"
	W7MethodGcmSetPropagation2VS      = "/api/v1.0/Gcm.SetGcmPropagation2VS"
	W7MethodGcmCheckSettingsPresent   = "/api/v1.0/Gcm.CheckIfGcmServerSettingsPresent"
	W7MethodGcmCheckSettingsShouldSet = "/api/v1.0/Gcm.CheckIfGcmServerSettingsShouldBeSet"

	// IWebSrvRemoteSettings (9)
	W7MethodWebSrvRemoteGetCertificateInfo      = "/api/v1.0/IWebSrvRemoteSettings.GetCertificateInfo"
	W7MethodWebSrvRemoteSetCustomCertificate    = "/api/v1.0/IWebSrvRemoteSettings.SetCustomCertificate"
	W7MethodWebSrvRemoteGetCustomPkgHttpFqdn    = "/api/v1.0/IWebSrvRemoteSettings.GetCustomPkgHttpFqdn"
	W7MethodWebSrvRemoteSetCustomPkgHttpFqdn    = "/api/v1.0/IWebSrvRemoteSettings.SetCustomPkgHttpFqdn"
	W7MethodWebSrvRemoteGetRemoteWebServerHosts = "/api/v1.0/IWebSrvRemoteSettings.GetRemoteWebServerHosts"
	W7MethodWebSrvRemoteIsHostWebServer         = "/api/v1.0/IWebSrvRemoteSettings.IsHostWebServer"
	W7MethodWebSrvRemoteSetRemoteWebServerHosts = "/api/v1.0/IWebSrvRemoteSettings.SetRemoteWebServerHosts"
	W7MethodWebSrvRemoteSetSettings             = "/api/v1.0/IWebSrvRemoteSettings.SetWebSrvRemoteSettings"
	W7MethodWebSrvRemoteGetSettings             = "/api/v1.0/IWebSrvRemoteSettings.GetWebSrvRemoteSettings"

	// IWebSrvSettings (4)
	W7MethodWebSrvGetCertificateInfo   = "/api/v1.0/IWebSrvSettings.GetCertificateInfo"
	W7MethodWebSrvSetCustomCertificate = "/api/v1.0/IWebSrvSettings.SetCustomCertificate"
	W7MethodWebSrvGetCustomPkgHttpFqdn = "/api/v1.0/IWebSrvSettings.GetCustomPkgHttpFqdn"
	W7MethodWebSrvSetCustomPkgHttpFqdn = "/api/v1.0/IWebSrvSettings.SetCustomPkgHttpFqdn"

	// KeyService2 (2)
	W7MethodKeyService2ExportDpeKeys = "/api/v1.0/KeyService2.ExportDpeKeys"
	W7MethodKeyService2ImportDpeKeys = "/api/v1.0/KeyService2.ImportDpeKeys"

	// KsnInternal (8)
	W7MethodKsnVerifyNKsnSettings   = "/api/v1.0/KsnInternal.VerifyNKsnSettings"
	W7MethodKsnGetNKsnEula          = "/api/v1.0/KsnInternal.GetNKsnEula"
	W7MethodKsnGetNKsnEulas         = "/api/v1.0/KsnInternal.GetNKsnEulas"
	W7MethodKsnCheckConnection      = "/api/v1.0/KsnInternal.CheckKsnConnection"
	W7MethodKsnGetSettings          = "/api/v1.0/KsnInternal.GetSettings"
	W7MethodKsnSendStatistics       = "/api/v1.0/KsnInternal.SendKsnStatistics"
	W7MethodKsnNeedToSendStatistics = "/api/v1.0/KsnInternal.NeedToSendStatistics"
	W7MethodKsnVerifyKpsnConfigLoc  = "/api/v1.0/KsnInternal.VerifyKpsnConfigLoc"

	// MigrationData (5)
	W7MethodMigrationExport               = "/api/v1.0/MigrationData.Export"
	W7MethodMigrationCancelExport         = "/api/v1.0/MigrationData.CancelExport"
	W7MethodMigrationInitFileUpload       = "/api/v1.0/MigrationData.InitFileUpload"
	W7MethodMigrationImport               = "/api/v1.0/MigrationData.Import"
	W7MethodMigrationAcquireKnownProducts = "/api/v1.0/MigrationData.AcquireKnownProducts"

	// ModulesIntegrityCheck (1)
	W7MethodModulesIntegrityGetInfo = "/api/v1.0/ModulesIntegrityCheck.GetIntegrityCheckInfo"

	// OAuth2 (18)
	W7MethodOAuth2GetClients                    = "/api/v1.0/OAuth2.GetClients"
	W7MethodOAuth2UpdateClients                 = "/api/v1.0/OAuth2.UpdateClients"
	W7MethodOAuth2DeleteClients                 = "/api/v1.0/OAuth2.DeleteClients"
	W7MethodOAuth2GetNewClients                 = "/api/v1.0/OAuth2.GetNewClients"
	W7MethodOAuth2ApproveNewClients             = "/api/v1.0/OAuth2.ApproveNewClients"
	W7MethodOAuth2DeclineNewClients             = "/api/v1.0/OAuth2.DeclineNewClients"
	W7MethodOAuth2GetClientsToRegistration      = "/api/v1.0/OAuth2.GetClientsToRegistration"
	W7MethodOAuth2ConfirmClientsRegistration    = "/api/v1.0/OAuth2.ConfirmClientsRegistration"
	W7MethodOAuth2DeclineClientsRegistration    = "/api/v1.0/OAuth2.DeclineClientsRegistration"
	W7MethodOAuth2GetResServers                 = "/api/v1.0/OAuth2.GetResServers"
	W7MethodOAuth2UpdateResServers              = "/api/v1.0/OAuth2.UpdateResServers"
	W7MethodOAuth2DeleteResServers              = "/api/v1.0/OAuth2.DeleteResServers"
	W7MethodOAuth2GetNewResServers              = "/api/v1.0/OAuth2.GetNewResServers"
	W7MethodOAuth2ApproveNewResServers          = "/api/v1.0/OAuth2.ApproveNewResServers"
	W7MethodOAuth2DeclineNewResServers          = "/api/v1.0/OAuth2.DeclineNewResServers"
	W7MethodOAuth2GetResServersToRegistration   = "/api/v1.0/OAuth2.GetResServersToRegistration"
	W7MethodOAuth2ConfirmResServersRegistration = "/api/v1.0/OAuth2.ConfirmResServersRegistration"
	W7MethodOAuth2DeclineResServersRegistration = "/api/v1.0/OAuth2.DeclineResServersRegistration"

	// RetrFiles (4)
	W7MethodRetrFilesGetInfo           = "/api/v1.0/RetrFiles.GetInfo"
	W7MethodRetrFilesGetInfoAsync      = "/api/v1.0/RetrFiles.GetInfoAsync"
	W7MethodRetrFilesGetInfoAsync2     = "/api/v1.0/RetrFiles.GetInfoAsync2"
	W7MethodRetrFilesAddConsoleRetrReq = "/api/v1.0/RetrFiles.AddConsoleRetrRequest"

	// ServerTransportSettings (22)
	W7MethodSrvTrspIsFeatureActive                = "/api/v1.0/ServerTransportSettings.IsFeatureActive"
	W7MethodSrvTrspIsFeatureActiveEx              = "/api/v1.0/ServerTransportSettings.IsFeatureActiveEx"
	W7MethodSrvTrspSetFeatureActive               = "/api/v1.0/ServerTransportSettings.SetFeatureActive"
	W7MethodSrvTrspSetFeatureActiveEx             = "/api/v1.0/ServerTransportSettings.SetFeatureActiveEx"
	W7MethodSrvTrspSetFeatureSettings             = "/api/v1.0/ServerTransportSettings.SetFeatureSettings"
	W7MethodSrvTrspSetFeatureSettingsEx           = "/api/v1.0/ServerTransportSettings.SetFeatureSettingsEx"
	W7MethodSrvTrspGetFeatureSettings             = "/api/v1.0/ServerTransportSettings.GetFeatureSettings"
	W7MethodSrvTrspGetFeatureSettingsEx           = "/api/v1.0/ServerTransportSettings.GetFeatureSettingsEx"
	W7MethodSrvTrspGetCustomSrvCertInfo           = "/api/v1.0/ServerTransportSettings.GetCustomSrvCertificateInfo"
	W7MethodSrvTrspGetCustomSrvCertInfoEx         = "/api/v1.0/ServerTransportSettings.GetCustomSrvCertificateInfoEx"
	W7MethodSrvTrspSetCustomSrvCert               = "/api/v1.0/ServerTransportSettings.SetCustomSrvCertificate"
	W7MethodSrvTrspSetCustomSrvCertEx             = "/api/v1.0/ServerTransportSettings.SetCustomSrvCertificateEx"
	W7MethodSrvTrspCheckDefaultCertExists         = "/api/v1.0/ServerTransportSettings.CheckDefaultCertificateExists"
	W7MethodSrvTrspSetOrCreateDefaultCert         = "/api/v1.0/ServerTransportSettings.SetOrCreateDefaultCertificate"
	W7MethodSrvTrspGetDefaultConnectionSettings   = "/api/v1.0/ServerTransportSettings.GetDefaultConnectionSettings"
	W7MethodSrvTrspGetCurrentConnectionSettings   = "/api/v1.0/ServerTransportSettings.GetCurrentConnectionSettings"
	W7MethodSrvTrspGetCurrentConnectionSettingsEx = "/api/v1.0/ServerTransportSettings.GetCurrentConnectionSettingsEx"
	W7MethodSrvTrspResetDefaultReserveCert        = "/api/v1.0/ServerTransportSettings.ResetDefaultReserveCertificate"
	W7MethodSrvTrspResetCustomReserveCert         = "/api/v1.0/ServerTransportSettings.ResetCstmReserveCertificate"
	W7MethodSrvTrspResetCustomReserveCertEx       = "/api/v1.0/ServerTransportSettings.ResetCstmReserveCertificateEx"
	W7MethodSrvTrspGetManagedDevicesKSM           = "/api/v1.0/ServerTransportSettings.GetNumberOfManagedDevicesKSM"
	W7MethodSrvTrspGetManagedDevicesAgentless     = "/api/v1.0/ServerTransportSettings.GetNumberOfManagedDevicesAgentless"

	// AdSecManager (2)
	W7MethodAdSecApproveDetect  = "/api/v1.0/AdSecManager.ApproveDetect"
	W7MethodAdSecDisproveDetect = "/api/v1.0/AdSecManager.DisproveDetect"

	// AppCtrlApi (1)
	W7MethodAppCtrlGetExeFileInfo = "/api/v1.0/AppCtrlApi.GetExeFileInfo"

	// FileCategorizer2 (25)
	W7MethodFileCatCreateCategory            = "/api/v1.0/FileCategorizer2.CreateCategory"
	W7MethodFileCatGetCategory               = "/api/v1.0/FileCategorizer2.GetCategory"
	W7MethodFileCatGetCategoryByUUID         = "/api/v1.0/FileCategorizer2.GetCategoryByUUID"
	W7MethodFileCatUpdateCategory            = "/api/v1.0/FileCategorizer2.UpdateCategory"
	W7MethodFileCatDeleteCategory            = "/api/v1.0/FileCategorizer2.DeleteCategory"
	W7MethodFileCatForceCategoryUpdate       = "/api/v1.0/FileCategorizer2.ForceCategoryUpdate"
	W7MethodFileCatDoStaticAnalysisAsync     = "/api/v1.0/FileCategorizer2.DoStaticAnalysisAsync"
	W7MethodFileCatDoStaticAnalysisAsync2    = "/api/v1.0/FileCategorizer2.DoStaticAnalysisAsync2"
	W7MethodFileCatDoTestStaticAnalysisAsync = "/api/v1.0/FileCategorizer2.DoTestStaticAnalysisAsync"
	W7MethodFileCatDoTestStaticAnalysis2     = "/api/v1.0/FileCategorizer2.DoTestStaticAnalysisAsync2"
	W7MethodFileCatFinishStaticAnalysis      = "/api/v1.0/FileCategorizer2.FinishStaticAnalysis"
	W7MethodFileCatGetSerializedBody         = "/api/v1.0/FileCategorizer2.GetSerializedCategoryBody"
	W7MethodFileCatGetSerializedBody2        = "/api/v1.0/FileCategorizer2.GetSerializedCategoryBody2"
	W7MethodFileCatGetModCounter             = "/api/v1.0/FileCategorizer2.GetCategoriesModificationCounter"
	W7MethodFileCatGetSyncId                 = "/api/v1.0/FileCategorizer2.GetSyncId"
	W7MethodFileCatGetRefPolicies            = "/api/v1.0/FileCategorizer2.GetRefPolicies"
	W7MethodFileCatInitFileUpload            = "/api/v1.0/FileCategorizer2.InitFileUpload"
	W7MethodFileCatCancelFileUpload          = "/api/v1.0/FileCategorizer2.CancelFileUpload"
	W7MethodFileCatGetFileMetadata           = "/api/v1.0/FileCategorizer2.GetFileMetadata"
	W7MethodFileCatGetFilesMetadata          = "/api/v1.0/FileCategorizer2.GetFilesMetadata"
	W7MethodFileCatGetFilesMetadataFromMSI   = "/api/v1.0/FileCategorizer2.GetFilesMetadataFromMSI"
	W7MethodFileCatCancelFileMetadataOps     = "/api/v1.0/FileCategorizer2.CancelFileMetadataOperations"
	W7MethodFileCatAddExpressions            = "/api/v1.0/FileCategorizer2.AddExpressions"
	W7MethodFileCatUpdateExpressions         = "/api/v1.0/FileCategorizer2.UpdateExpressions"
	W7MethodFileCatDeleteExpression          = "/api/v1.0/FileCategorizer2.DeleteExpression"

	// IOsMdmCertOpenApi (2) — absent on KSC Linux 17.0.0.3992 (KLSTD 1194/0)
	W7MethodIOsMdmCanInstallCertificate     = "/api/v1.0/IOsMdmCertOpenApi.CanInstallCertificate"
	W7MethodIOsMdmGenerateReserveServerCert = "/api/v1.0/IOsMdmCertOpenApi.GenerateReserveServerCertificate"

	// MdmCertCtrlApi (20)
	W7MethodMdmCertSetCertificateAsync2          = "/api/v1.0/MdmCertCtrlApi.SetCertificateAsync2"
	W7MethodMdmCertCancelSetCertificate2         = "/api/v1.0/MdmCertCtrlApi.CancelSetCertificate2"
	W7MethodMdmCertGeneratePackageAsync2         = "/api/v1.0/MdmCertCtrlApi.GeneratePackageAsync2"
	W7MethodMdmCertCancelGeneratePackage2        = "/api/v1.0/MdmCertCtrlApi.CancelGeneratePackage2"
	W7MethodMdmCertRenewCertificate              = "/api/v1.0/MdmCertCtrlApi.RenewCertificate"
	W7MethodMdmCertSetCertificateTag             = "/api/v1.0/MdmCertCtrlApi.SetCertificateTag"
	W7MethodMdmCertGetRestoreData                = "/api/v1.0/MdmCertCtrlApi.GetRestoreData"
	W7MethodMdmCertDeleteCertificates            = "/api/v1.0/MdmCertCtrlApi.DeleteCertificates"
	W7MethodMdmCertGetCertificatePublic          = "/api/v1.0/MdmCertCtrlApi.GetCertificatePublic"
	W7MethodMdmCertCheckPkiEnabled               = "/api/v1.0/MdmCertCtrlApi.CheckPkiEnabled"
	W7MethodMdmCertCheckPkiAccount               = "/api/v1.0/MdmCertCtrlApi.CheckPkiAccount"
	W7MethodMdmCertGetPkiTemplates               = "/api/v1.0/MdmCertCtrlApi.GetPkiTemplates"
	W7MethodMdmCertGetPkiTemplatesByEKU          = "/api/v1.0/MdmCertCtrlApi.GetPkiTemplatesByEKU"
	W7MethodMdmCertUpdateIssuanceSettings        = "/api/v1.0/MdmCertCtrlApi.UpdateIssuanceSettings"
	W7MethodMdmCertGetIssuanceSettings           = "/api/v1.0/MdmCertCtrlApi.GetIssuanceSettings"
	W7MethodMdmCertGetIssuanceSettingsByType     = "/api/v1.0/MdmCertCtrlApi.GetIssuanceSettingsByType"
	W7MethodMdmCertGetPackagesByPackageProduct   = "/api/v1.0/MdmCertCtrlApi.GetPackagesByPackageProduct"
	W7MethodMdmCertCheckMailNotificationSettings = "/api/v1.0/MdmCertCtrlApi.CheckMailNotificationSettings"
	W7MethodMdmCertGetPkiAgentSettings           = "/api/v1.0/MdmCertCtrlApi.GetPkiAgentSettings"
	W7MethodMdmCertSetPkiAgentSettings           = "/api/v1.0/MdmCertCtrlApi.SetPkiAgentSettings"

	// UserDevicesApi (41 exposed; 3 multitenancy methods excluded per D8)
	W7MethodUserDevUpdateDevice              = "/api/v1.0/UserDevicesApi.UpdateDevice"
	W7MethodUserDevGetDevice                 = "/api/v1.0/UserDevicesApi.GetDevice"
	W7MethodUserDevGetDevices                = "/api/v1.0/UserDevicesApi.GetDevices"
	W7MethodUserDevGetLatestActivityDate     = "/api/v1.0/UserDevicesApi.GetLatestDeviceActivityDate"
	W7MethodUserDevDeleteDevice              = "/api/v1.0/UserDevicesApi.DeleteDevice"
	W7MethodUserDevGlueDevices               = "/api/v1.0/UserDevicesApi.GlueDevices"
	W7MethodUserDevCreateEnrollmentPkg       = "/api/v1.0/UserDevicesApi.CreateEnrollmentPackage"
	W7MethodUserDevGetEnrollmentPkgs         = "/api/v1.0/UserDevicesApi.GetEnrollmentPackages"
	W7MethodUserDevGetEnrollmentPkgsEx       = "/api/v1.0/UserDevicesApi.GetEnrollmentPackagesEx"
	W7MethodUserDevGetEnrollmentPkg          = "/api/v1.0/UserDevicesApi.GetEnrollmentPackage"
	W7MethodUserDevGetEnrollmentPkgEx        = "/api/v1.0/UserDevicesApi.GetEnrollmentPackageEx"
	W7MethodUserDevDeleteEnrollmentPkg       = "/api/v1.0/UserDevicesApi.DeleteEnrollmentPackage"
	W7MethodUserDevGetEnrollmentPkgFileInfo  = "/api/v1.0/UserDevicesApi.GetEnrollmentPackageFileInfo"
	W7MethodUserDevGetEnrollmentPkgFileData  = "/api/v1.0/UserDevicesApi.GetEnrollmentPackageFileData"
	W7MethodUserDevPostCommand               = "/api/v1.0/UserDevicesApi.PostCommand"
	W7MethodUserDevPostCommand2              = "/api/v1.0/UserDevicesApi.PostCommand2"
	W7MethodUserDevRecallCommand             = "/api/v1.0/UserDevicesApi.RecallCommand"
	W7MethodUserDevGetCommands               = "/api/v1.0/UserDevicesApi.GetCommands"
	W7MethodUserDevGetCommandsAll            = "/api/v1.0/UserDevicesApi.GetCommandsAll"
	W7MethodUserDevDeleteCommand             = "/api/v1.0/UserDevicesApi.DeleteCommand"
	W7MethodUserDevGetCommandsLibrary        = "/api/v1.0/UserDevicesApi.GetCommandsLibrary"
	W7MethodUserDevGetDecipheredCommandList  = "/api/v1.0/UserDevicesApi.GetDecipheredCommandList"
	W7MethodUserDevGenerateQRCode            = "/api/v1.0/UserDevicesApi.GenerateQRCode"
	W7MethodUserDevGetJournalRecords         = "/api/v1.0/UserDevicesApi.GetJournalRecords"
	W7MethodUserDevGetSyncInfo               = "/api/v1.0/UserDevicesApi.GetSyncInfo"
	W7MethodUserDevGetMobileAgentSSData      = "/api/v1.0/UserDevicesApi.GetMobileAgentSettingStorageData"
	W7MethodUserDevCreateEnrollmentPkg2      = "/api/v1.0/UserDevicesApi.CreateEnrollmentPackage2"
	W7MethodUserDevCreateEnrollmentPkg2Ex    = "/api/v1.0/UserDevicesApi.CreateEnrollmentPackage2Ex"
	W7MethodUserDevCreateEnrollmentPkgs      = "/api/v1.0/UserDevicesApi.CreateEnrollmentPackages"
	W7MethodUserDevCreateEnrollmentPkgsMulti = "/api/v1.0/UserDevicesApi.CreateEnrollmentPackagesMulti"
	W7MethodUserDevGetDevicesExtraData       = "/api/v1.0/UserDevicesApi.GetDevicesExtraData"
	W7MethodUserDevGetSafeBrowserAutoinstall = "/api/v1.0/UserDevicesApi.GetSafeBrowserAutoinstallFlag"
	W7MethodUserDevSetSafeBrowserAutoinstall = "/api/v1.0/UserDevicesApi.SetSafeBrowserAutoinstallFlag"
	W7MethodUserDevSspLoginAllowed           = "/api/v1.0/UserDevicesApi.SspLoginAllowed"
	W7MethodUserDevGenerateQRCodeMulti       = "/api/v1.0/UserDevicesApi.GenerateQRCodeMulti"
	W7MethodUserDevGetJournalRecords2        = "/api/v1.0/UserDevicesApi.GetJournalRecords2"
	W7MethodUserDevGetJournalCommandResult   = "/api/v1.0/UserDevicesApi.GetJournalCommandResult"
	W7MethodUserDevSaveEulaAndAccept         = "/api/v1.0/UserDevicesApi.SaveEulaAndAccept"
	W7MethodUserDevIsEulaAccepted            = "/api/v1.0/UserDevicesApi.IsEulaAccepted"
	W7MethodUserDevGetNotAcceptedEulaIds     = "/api/v1.0/UserDevicesApi.GetNotAcceptedEulaIds"
	W7MethodUserDevGetHostsUmdmInfo          = "/api/v1.0/UserDevicesApi.GetHostsUmdmInfo"
)

// Doc-sourced ServerTransportSettings certificate type constants.
// Note: live KSC Linux 17.0.0.3992 (the server response)
// currently rejects these literal strings with KLSTD 1187/0 ("Bad parameter \"wstrCertType\"").
const (
	W7CertTypeMobile   = "CERT_TYPE_MOBILE"
	W7CertTypeWebSrv   = "CERT_TYPE_WEBSRV"
	W7CertTypeEmbedded = "CERT_TYPE_EMBEDDED"
)

// MdmCertCtrlApi certificate types (verified live with GetIssuanceSettings).
const (
	W7MdmCertTypeUnknown = 0
	W7MdmCertTypeUser    = 1
	W7MdmCertTypeEmail   = 2
	W7MdmCertTypeVPN     = 3
)

var (
	w7ErrInvalidArg = errors.New("kscapi: invalid W7 argument")
	w7Redacted      = "[REDACTED]"
)

// w7ServerMethodPolicies returns the transport allowlist for all 205 exposed W7
// methods (104 replay-safe reads, 101 replay-unsafe mutations/async/uploads).
// The 3 multitenancy methods in UserDevicesApi are intentionally excluded per D8.
func w7ServerMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// AdfsSso (6)
		W7MethodAdfsSsoGetSettings:         {},
		W7MethodAdfsSsoGetJwks:             {allowNull: true},
		W7MethodAdfsSsoSetSettings:         {replayUnsafe: true, ackOnly: true},
		W7MethodAdfsSsoSetEnabled:          {replayUnsafe: true, ackOnly: true},
		W7MethodAdfsSsoGetEnabled:          {},
		W7MethodAdfsSsoCreateNonceAndState: {replayUnsafe: true, rawDecode: true},

		// AdmServerSettings (2)
		W7MethodAdmServerGetSharedFolder:    {},
		W7MethodAdmServerChangeSharedFolder: {replayUnsafe: true},

		// CertPoolCtrl (2)
		W7MethodCertPoolGetCertificateInfo: {},
		W7MethodCertPoolSetCertificate:     {replayUnsafe: true, ackOnly: true},

		// CertPoolCtrl2 (1)
		W7MethodCertPool2GetCertificateInfoDetails: {},

		// DatabaseInfo (9)
		W7MethodDatabaseGetDBSize:             {},
		W7MethodDatabaseGetDBDataSize:         {},
		W7MethodDatabaseGetDBEventsCount:      {},
		W7MethodDatabaseCheckBackupPath:       {ackOnly: true},
		W7MethodDatabaseCheckBackupPath2:      {ackOnly: true},
		W7MethodDatabaseCheckBackupCloudPath:  {ackOnly: true},
		W7MethodDatabaseCheckBackupCloudPath2: {ackOnly: true},
		W7MethodDatabaseIsCloudSQL:            {},
		W7MethodDatabaseIsLinuxSQL:            {},

		// EntraIdSso (12)
		W7MethodEntraIdGetSettings:         {},
		W7MethodEntraIdGetJwks:             {allowNull: true},
		W7MethodEntraIdSetSettings:         {replayUnsafe: true, ackOnly: true},
		W7MethodEntraIdSetEnabled:          {replayUnsafe: true, ackOnly: true},
		W7MethodEntraIdGetEnabled:          {},
		W7MethodEntraIdCreateNonceAndState: {replayUnsafe: true, rawDecode: true},
		W7MethodEntraIdValidateSettings:    {replayUnsafe: true, ackOnly: true},
		W7MethodEntraIdStartScanAsync:      {replayUnsafe: true, rawDecode: true},
		W7MethodEntraIdSetScanningSchedule: {replayUnsafe: true, ackOnly: true},
		W7MethodEntraIdGetScanningSchedule: {},
		W7MethodEntraIdSetScanningEnabled:  {replayUnsafe: true, ackOnly: true},
		W7MethodEntraIdGetScanningEnabled:  {},

		// Gcm (9)
		W7MethodGcmGetServerSettings:      {rawDecode: true},
		W7MethodGcmGetServerSettingsEx:    {rawDecode: true},
		W7MethodGcmUpdateServerSettings:   {replayUnsafe: true},
		W7MethodGcmUpdateServerSettingsEx: {replayUnsafe: true},
		W7MethodGcmDeleteServerSettings:   {replayUnsafe: true, ackOnly: true},
		W7MethodGcmGetPropagation2VS:      {rawDecode: true},
		W7MethodGcmSetPropagation2VS:      {replayUnsafe: true, ackOnly: true},
		W7MethodGcmCheckSettingsPresent:   {},
		W7MethodGcmCheckSettingsShouldSet: {},

		// IWebSrvRemoteSettings (9)
		W7MethodWebSrvRemoteGetCertificateInfo:      {},
		W7MethodWebSrvRemoteSetCustomCertificate:    {replayUnsafe: true, ackOnly: true},
		W7MethodWebSrvRemoteGetCustomPkgHttpFqdn:    {},
		W7MethodWebSrvRemoteSetCustomPkgHttpFqdn:    {replayUnsafe: true, ackOnly: true},
		W7MethodWebSrvRemoteGetRemoteWebServerHosts: {},
		W7MethodWebSrvRemoteIsHostWebServer:         {},
		W7MethodWebSrvRemoteSetRemoteWebServerHosts: {replayUnsafe: true, ackOnly: true},
		W7MethodWebSrvRemoteSetSettings:             {replayUnsafe: true, ackOnly: true},
		W7MethodWebSrvRemoteGetSettings:             {},

		// IWebSrvSettings (4)
		W7MethodWebSrvGetCertificateInfo:   {},
		W7MethodWebSrvSetCustomCertificate: {replayUnsafe: true, ackOnly: true},
		W7MethodWebSrvGetCustomPkgHttpFqdn: {},
		W7MethodWebSrvSetCustomPkgHttpFqdn: {replayUnsafe: true, ackOnly: true},

		// KeyService2 (2)
		W7MethodKeyService2ExportDpeKeys: {replayUnsafe: true, rawDecode: true},
		W7MethodKeyService2ImportDpeKeys: {replayUnsafe: true, ackOnly: true},

		// KsnInternal (8)
		W7MethodKsnVerifyNKsnSettings:   {rawDecode: true},
		W7MethodKsnGetNKsnEula:          {rawDecode: true},
		W7MethodKsnGetNKsnEulas:         {rawDecode: true},
		W7MethodKsnCheckConnection:      {},
		W7MethodKsnGetSettings:          {rawDecode: true},
		W7MethodKsnSendStatistics:       {replayUnsafe: true, ackOnly: true},
		W7MethodKsnNeedToSendStatistics: {},
		W7MethodKsnVerifyKpsnConfigLoc:  {rawDecode: true},

		// MigrationData (5)
		W7MethodMigrationExport:               {replayUnsafe: true},
		W7MethodMigrationCancelExport:         {replayUnsafe: true, ackOnly: true},
		W7MethodMigrationInitFileUpload:       {replayUnsafe: true},
		W7MethodMigrationImport:               {replayUnsafe: true},
		W7MethodMigrationAcquireKnownProducts: {},

		// ModulesIntegrityCheck (1)
		W7MethodModulesIntegrityGetInfo: {},

		// OAuth2 (18)
		W7MethodOAuth2GetClients:                    {allowNull: true},
		W7MethodOAuth2UpdateClients:                 {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2DeleteClients:                 {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2GetNewClients:                 {allowNull: true},
		W7MethodOAuth2ApproveNewClients:             {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2DeclineNewClients:             {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2GetClientsToRegistration:      {allowNull: true},
		W7MethodOAuth2ConfirmClientsRegistration:    {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2DeclineClientsRegistration:    {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2GetResServers:                 {allowNull: true},
		W7MethodOAuth2UpdateResServers:              {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2DeleteResServers:              {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2GetNewResServers:              {allowNull: true},
		W7MethodOAuth2ApproveNewResServers:          {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2DeclineNewResServers:          {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2GetResServersToRegistration:   {allowNull: true},
		W7MethodOAuth2ConfirmResServersRegistration: {replayUnsafe: true, ackOnly: true},
		W7MethodOAuth2DeclineResServersRegistration: {replayUnsafe: true, ackOnly: true},

		// RetrFiles (4)
		W7MethodRetrFilesGetInfo:           {},
		W7MethodRetrFilesGetInfoAsync:      {replayUnsafe: true},
		W7MethodRetrFilesGetInfoAsync2:     {replayUnsafe: true},
		W7MethodRetrFilesAddConsoleRetrReq: {replayUnsafe: true, ackOnly: true},

		// ServerTransportSettings (22)
		W7MethodSrvTrspIsFeatureActive:                {},
		W7MethodSrvTrspIsFeatureActiveEx:              {},
		W7MethodSrvTrspSetFeatureActive:               {replayUnsafe: true, ackOnly: true},
		W7MethodSrvTrspSetFeatureActiveEx:             {replayUnsafe: true, ackOnly: true},
		W7MethodSrvTrspSetFeatureSettings:             {replayUnsafe: true, ackOnly: true},
		W7MethodSrvTrspSetFeatureSettingsEx:           {replayUnsafe: true, ackOnly: true},
		W7MethodSrvTrspGetFeatureSettings:             {},
		W7MethodSrvTrspGetFeatureSettingsEx:           {},
		W7MethodSrvTrspGetCustomSrvCertInfo:           {},
		W7MethodSrvTrspGetCustomSrvCertInfoEx:         {},
		W7MethodSrvTrspSetCustomSrvCert:               {replayUnsafe: true, ackOnly: true},
		W7MethodSrvTrspSetCustomSrvCertEx:             {replayUnsafe: true, ackOnly: true},
		W7MethodSrvTrspCheckDefaultCertExists:         {},
		W7MethodSrvTrspSetOrCreateDefaultCert:         {replayUnsafe: true, ackOnly: true},
		W7MethodSrvTrspGetDefaultConnectionSettings:   {},
		W7MethodSrvTrspGetCurrentConnectionSettings:   {},
		W7MethodSrvTrspGetCurrentConnectionSettingsEx: {},
		W7MethodSrvTrspResetDefaultReserveCert:        {replayUnsafe: true, ackOnly: true},
		W7MethodSrvTrspResetCustomReserveCert:         {replayUnsafe: true, ackOnly: true},
		W7MethodSrvTrspResetCustomReserveCertEx:       {replayUnsafe: true, ackOnly: true},
		W7MethodSrvTrspGetManagedDevicesKSM:           {},
		W7MethodSrvTrspGetManagedDevicesAgentless:     {},

		// AdSecManager (2)
		W7MethodAdSecApproveDetect:  {replayUnsafe: true, ackOnly: true},
		W7MethodAdSecDisproveDetect: {replayUnsafe: true, ackOnly: true},

		// AppCtrlApi (1)
		W7MethodAppCtrlGetExeFileInfo: {},

		// FileCategorizer2 (25)
		W7MethodFileCatCreateCategory:            {replayUnsafe: true},
		W7MethodFileCatGetCategory:               {rawDecode: true},
		W7MethodFileCatGetCategoryByUUID:         {rawDecode: true},
		W7MethodFileCatUpdateCategory:            {replayUnsafe: true, ackOnly: true},
		W7MethodFileCatDeleteCategory:            {replayUnsafe: true, ackOnly: true},
		W7MethodFileCatForceCategoryUpdate:       {replayUnsafe: true, ackOnly: true},
		W7MethodFileCatDoStaticAnalysisAsync:     {replayUnsafe: true, ackOnly: true},
		W7MethodFileCatDoStaticAnalysisAsync2:    {replayUnsafe: true, rawDecode: true},
		W7MethodFileCatDoTestStaticAnalysisAsync: {replayUnsafe: true, ackOnly: true},
		W7MethodFileCatDoTestStaticAnalysis2:     {replayUnsafe: true, rawDecode: true},
		W7MethodFileCatFinishStaticAnalysis:      {replayUnsafe: true, ackOnly: true},
		W7MethodFileCatGetSerializedBody:         {rawDecode: true},
		W7MethodFileCatGetSerializedBody2:        {rawDecode: true},
		W7MethodFileCatGetModCounter:             {},
		W7MethodFileCatGetSyncId:                 {},
		W7MethodFileCatGetRefPolicies:            {rawDecode: true},
		W7MethodFileCatInitFileUpload:            {replayUnsafe: true, rawDecode: true},
		W7MethodFileCatCancelFileUpload:          {replayUnsafe: true, ackOnly: true},
		W7MethodFileCatGetFileMetadata:           {replayUnsafe: true, rawDecode: true},
		W7MethodFileCatGetFilesMetadata:          {replayUnsafe: true, rawDecode: true},
		W7MethodFileCatGetFilesMetadataFromMSI:   {replayUnsafe: true, rawDecode: true},
		W7MethodFileCatCancelFileMetadataOps:     {replayUnsafe: true, ackOnly: true},
		W7MethodFileCatAddExpressions:            {replayUnsafe: true, rawDecode: true},
		W7MethodFileCatUpdateExpressions:         {replayUnsafe: true, rawDecode: true},
		W7MethodFileCatDeleteExpression:          {replayUnsafe: true, rawDecode: true},

		// IOsMdmCertOpenApi (2)
		W7MethodIOsMdmCanInstallCertificate:     {},
		W7MethodIOsMdmGenerateReserveServerCert: {replayUnsafe: true},

		// MdmCertCtrlApi (20)
		W7MethodMdmCertSetCertificateAsync2:          {replayUnsafe: true, rawDecode: true},
		W7MethodMdmCertCancelSetCertificate2:         {replayUnsafe: true, ackOnly: true},
		W7MethodMdmCertGeneratePackageAsync2:         {replayUnsafe: true, rawDecode: true},
		W7MethodMdmCertCancelGeneratePackage2:        {replayUnsafe: true, ackOnly: true},
		W7MethodMdmCertRenewCertificate:              {replayUnsafe: true, ackOnly: true},
		W7MethodMdmCertSetCertificateTag:             {replayUnsafe: true},
		W7MethodMdmCertGetRestoreData:                {rawDecode: true},
		W7MethodMdmCertDeleteCertificates:            {replayUnsafe: true, ackOnly: true},
		W7MethodMdmCertGetCertificatePublic:          {},
		W7MethodMdmCertCheckPkiEnabled:               {},
		W7MethodMdmCertCheckPkiAccount:               {},
		W7MethodMdmCertGetPkiTemplates:               {allowNull: true},
		W7MethodMdmCertGetPkiTemplatesByEKU:          {allowNull: true},
		W7MethodMdmCertUpdateIssuanceSettings:        {replayUnsafe: true, ackOnly: true},
		W7MethodMdmCertGetIssuanceSettings:           {},
		W7MethodMdmCertGetIssuanceSettingsByType:     {},
		W7MethodMdmCertGetPackagesByPackageProduct:   {allowNull: true},
		W7MethodMdmCertCheckMailNotificationSettings: {},
		W7MethodMdmCertGetPkiAgentSettings:           {},
		W7MethodMdmCertSetPkiAgentSettings:           {replayUnsafe: true, ackOnly: true},

		// UserDevicesApi (41 exposed)
		W7MethodUserDevUpdateDevice:              {replayUnsafe: true, ackOnly: true},
		W7MethodUserDevGetDevice:                 {allowNull: true},
		W7MethodUserDevGetDevices:                {allowNull: true},
		W7MethodUserDevGetLatestActivityDate:     {},
		W7MethodUserDevDeleteDevice:              {replayUnsafe: true, ackOnly: true},
		W7MethodUserDevGlueDevices:               {replayUnsafe: true, ackOnly: true},
		W7MethodUserDevCreateEnrollmentPkg:       {replayUnsafe: true},
		W7MethodUserDevGetEnrollmentPkgs:         {allowNull: true},
		W7MethodUserDevGetEnrollmentPkgsEx:       {allowNull: true},
		W7MethodUserDevGetEnrollmentPkg:          {allowNull: true},
		W7MethodUserDevGetEnrollmentPkgEx:        {allowNull: true},
		W7MethodUserDevDeleteEnrollmentPkg:       {replayUnsafe: true, ackOnly: true},
		W7MethodUserDevGetEnrollmentPkgFileInfo:  {},
		W7MethodUserDevGetEnrollmentPkgFileData:  {allowNull: true},
		W7MethodUserDevPostCommand:               {replayUnsafe: true, ackOnly: true},
		W7MethodUserDevPostCommand2:              {replayUnsafe: true, ackOnly: true},
		W7MethodUserDevRecallCommand:             {replayUnsafe: true},
		W7MethodUserDevGetCommands:               {allowNull: true},
		W7MethodUserDevGetCommandsAll:            {allowNull: true},
		W7MethodUserDevDeleteCommand:             {replayUnsafe: true},
		W7MethodUserDevGetCommandsLibrary:        {},
		W7MethodUserDevGetDecipheredCommandList:  {},
		W7MethodUserDevGenerateQRCode:            {replayUnsafe: true},
		W7MethodUserDevGetJournalRecords:         {allowNull: true},
		W7MethodUserDevGetSyncInfo:               {},
		W7MethodUserDevGetMobileAgentSSData:      {allowNull: true},
		W7MethodUserDevCreateEnrollmentPkg2:      {replayUnsafe: true},
		W7MethodUserDevCreateEnrollmentPkg2Ex:    {replayUnsafe: true},
		W7MethodUserDevCreateEnrollmentPkgs:      {replayUnsafe: true},
		W7MethodUserDevCreateEnrollmentPkgsMulti: {replayUnsafe: true},
		W7MethodUserDevGetDevicesExtraData:       {allowNull: true},
		W7MethodUserDevGetSafeBrowserAutoinstall: {},
		W7MethodUserDevSetSafeBrowserAutoinstall: {replayUnsafe: true, ackOnly: true},
		W7MethodUserDevSspLoginAllowed:           {ackOnly: true},
		W7MethodUserDevGenerateQRCodeMulti:       {replayUnsafe: true},
		W7MethodUserDevGetJournalRecords2:        {allowNull: true},
		W7MethodUserDevGetJournalCommandResult:   {allowNull: true},
		W7MethodUserDevSaveEulaAndAccept:         {replayUnsafe: true, ackOnly: true},
		W7MethodUserDevIsEulaAccepted:            {},
		W7MethodUserDevGetNotAcceptedEulaIds:     {allowNull: true},
		W7MethodUserDevGetHostsUmdmInfo:          {},
	}
}

// --- Secret-redacting typed structs ---

// W7SecretBytes holds sensitive binary material (certificates, private keys,
// client secrets, encrypted DPE key blobs, restore payloads, QR images) and
// prevents accidental JSON or fmt serialization.
type W7SecretBytes struct {
	raw []byte
}

// NewW7SecretBytes wraps a copy of raw sensitive bytes.
func NewW7SecretBytes(raw []byte) W7SecretBytes {
	if len(raw) == 0 {
		return W7SecretBytes{}
	}
	cp := make([]byte, len(raw))
	copy(cp, raw)
	return W7SecretBytes{raw: cp}
}

// Bytes returns a defensive copy of the underlying sensitive bytes.
func (s W7SecretBytes) Bytes() []byte {
	if len(s.raw) == 0 {
		return nil
	}
	cp := make([]byte, len(s.raw))
	copy(cp, s.raw)
	return cp
}

// Len reports the byte length without exposing contents.
func (s W7SecretBytes) Len() int { return len(s.raw) }

// MarshalJSON always returns JSON null so secret bytes never leak.
func (s W7SecretBytes) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

// String redacts secret bytes for logs and formatting.
func (s W7SecretBytes) String() string { return w7Redacted }

// GoString redacts secret bytes for %#v formatting.
func (s W7SecretBytes) GoString() string {
	return fmt.Sprintf("W7SecretBytes(%s, len=%d)", w7Redacted, len(s.raw))
}

// W7SecretString holds sensitive text values (API keys, OAuth secrets,
// nonces, states, storage keys, passwords, JWKS JSON) and prevents accidental leakage.
type W7SecretString struct {
	raw string
}

// NewW7SecretString wraps a sensitive string.
func NewW7SecretString(raw string) W7SecretString { return W7SecretString{raw: raw} }

// Value returns the underlying sensitive string for explicit outbound RPC encoding.
func (s W7SecretString) Value() string { return s.raw }

// IsEmpty reports whether the secret string is empty.
func (s W7SecretString) IsEmpty() bool { return s.raw == "" }

// MarshalJSON always returns JSON null so secrets never leak.
func (s W7SecretString) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

// String redacts secret text for logs and formatting.
func (s W7SecretString) String() string { return w7Redacted }

// GoString redacts secret text for %#v formatting.
func (s W7SecretString) GoString() string {
	return fmt.Sprintf("W7SecretString(%s, len=%d)", w7Redacted, len(s.raw))
}

// W7SsoExtendedSettings holds non-secret OpenID Connect discovery endpoints.
type W7SsoExtendedSettings struct {
	AccessTokenIssuer  string `json:"access_token_issuer"`
	AuthEndpoint       string `json:"auth_endpoint"`
	EndSessionEndpoint string `json:"end_session_endpoint"`
	IssuerURL          string `json:"issuer_url"`
	JwksURI            string `json:"jwks_uri"`
	TokenEndpoint      string `json:"token_endpoint"`
	UserInfoEndpoint   string `json:"user_info_endpoint"`
}

// W7EntraIdSettings represents EntraIdSso.GetSettings output with ClientSecret redacted.
type W7EntraIdSettings struct {
	CallbackURL  string                 `json:"callback_url"`
	ClientID     string                 `json:"client_id"`
	ClientSecret W7SecretBytes          `json:"-"`
	TenantID     string                 `json:"tenant_id"`
	Extended     *W7SsoExtendedSettings `json:"extended,omitempty"`
}

func (s W7EntraIdSettings) String() string {
	return fmt.Sprintf("W7EntraIdSettings{TenantID:%q ClientID:%q CallbackURL:%q ClientSecret:%s}", s.TenantID, s.ClientID, s.CallbackURL, w7Redacted)
}

func (s W7EntraIdSettings) GoString() string { return s.String() }

// W7SsoNonceState holds the raw out-parameters from CreateNonceAndStateForUserSession.
type W7SsoNonceState struct {
	Nonce W7SecretString `json:"-"`
	State W7SecretString `json:"-"`
}

func (s W7SsoNonceState) String() string {
	return fmt.Sprintf("W7SsoNonceState{Nonce:%s State:%s}", w7Redacted, w7Redacted)
}

func (s W7SsoNonceState) GoString() string { return s.String() }

// W7JwksPayload holds raw JWKS JSON returned by AdfsSso.GetJwks / EntraIdSso.GetJwks.
type W7JwksPayload struct {
	Present bool           `json:"present"`
	Raw     W7SecretString `json:"-"`
}

func (p W7JwksPayload) String() string {
	return fmt.Sprintf("W7JwksPayload{Present:%t Raw:%s}", p.Present, w7Redacted)
}

func (p W7JwksPayload) GoString() string { return p.String() }

// W7GcmServerSettings holds decoded Gcm.GetGcmServerSettings output with APIKey redacted.
type W7GcmServerSettings struct {
	Configured bool           `json:"configured"`
	SenderID   string         `json:"sender_id"`
	APIKey     W7SecretString `json:"-"`
}

func (s W7GcmServerSettings) String() string {
	return fmt.Sprintf("W7GcmServerSettings{Configured:%t SenderID:%q APIKey:%s}", s.Configured, s.SenderID, w7Redacted)
}

func (s W7GcmServerSettings) GoString() string { return s.String() }

// W7DpeKeysExport holds the encrypted key material returned by KeyService2.ExportDpeKeys.
type W7DpeKeysExport struct {
	EncryptedKeysData W7SecretBytes `json:"-"`
}

func (e W7DpeKeysExport) String() string {
	return fmt.Sprintf("W7DpeKeysExport{EncryptedKeysData:%s}", w7Redacted)
}

func (e W7DpeKeysExport) GoString() string { return e.String() }

// W7KsnProxySettings holds the observed KsnInternal.GetSettings response.
type W7KsnProxySettings struct {
	Enable                 bool  `json:"KSNPROXY_ENABLE"`
	EnableHTTPS            bool  `json:"KSNPROXY_ENABLE_HTTPS"`
	EnablePatchManStat     bool  `json:"KSNPROXY_ENABLE_PATCH_MAN_STAT"`
	HTTPSPort              int64 `json:"KSNPROXY_HTTPS_PORT"`
	TCPPort                int64 `json:"KSNPROXY_TCP_PORT"`
	UDPPort                int64 `json:"KSNPROXY_UDP_PORT"`
	UseDirectConnKpsn      bool  `json:"KSNPROXY_USE_DIRECT_CONN_KPSN"`
	UseMasterKsnProxyAsKsn bool  `json:"KSNPROXY_USE_MASTER_KSNPROXY_AS_KSN"`
}

// W7KsnVerifyResult holds decoded KsnInternal.VerifyNKsnSettings output.
type W7KsnVerifyResult struct {
	Valid  bool                      `json:"valid"`
	Result map[string]jsontext.Value `json:"result,omitempty"`
}

// W7MigrationProduct holds an entry from MigrationData.AcquireKnownProducts.
type W7MigrationProduct struct {
	DisplayName string `json:"display_name"`
	Name        string `json:"name"`
	Version     string `json:"version"`
}

// W7ModulesIntegrityInfo holds ModulesIntegrityCheck.GetIntegrityCheckInfo output.
type W7ModulesIntegrityInfo struct {
	IsInvoked bool                      `json:"is_invoked"`
	Extra     map[string]jsontext.Value `json:"extra,omitempty"`
}

// W7MdmRestoreData holds sensitive mobile restore data from MdmCertCtrlApi.GetRestoreData.
type W7MdmRestoreData struct {
	Data W7SecretBytes `json:"-"`
}

func (d W7MdmRestoreData) String() string {
	return fmt.Sprintf("W7MdmRestoreData{Data:%s}", w7Redacted)
}

func (d W7MdmRestoreData) GoString() string { return d.String() }

// W7MdmIssuanceSettings holds observed MdmCertCtrlApi.GetIssuanceSettings items.
type W7MdmIssuanceSettings struct {
	CertType             int64  `json:"cert_type"`
	FeatureActive        bool   `json:"feature_active"`
	AutoIssuanceDisabled bool   `json:"auto_issuance_disabled"`
	AutoIssuanceIos      bool   `json:"auto_issuance_ios"`
	AutoIssuanceKes      bool   `json:"auto_issuance_kes"`
	AutoIssuanceOwnCA    bool   `json:"auto_issuance_own_ca"`
	AutorenewalEnabled   bool   `json:"autorenewal_enabled"`
	EncryptionEnabled    bool   `json:"encryption_enabled"`
	EncryptionPwdLength  int64  `json:"encryption_pwd_length"`
	ExpiryPeriodDays     int64  `json:"expiry_period_days"`
	RenewalPeriodSec     int64  `json:"renewal_period_sec"`
	AutoIssuanceIosTag   string `json:"auto_issuance_ios_tag"`
	AutoIssuanceKesTag   string `json:"auto_issuance_kes_tag"`
	PkiCertTemplateName  string `json:"pki_cert_template_name"`
}

// W7PkiAgentSettings holds MdmCertCtrlApi.GetPkiAgentSettings output.
type W7PkiAgentSettings struct {
	Enabled          bool   `json:"enabled"`
	HostName         string `json:"host_name"`
	PkiUserLogonName string `json:"pki_user_logon_name"`
	TemplateName     string `json:"template_name"`
}

// W7MobileCommandDef holds an entry from UserDevicesApi.GetCommandsLibrary.
type W7MobileCommandDef struct {
	DisplayName string `json:"display_name"`
	Flag        int64  `json:"flag"`
	Type        string `json:"type"`
}

// W7EnrollmentPkgFileInfo holds UserDevicesApi.GetEnrollmentPackageFileInfo output.
type W7EnrollmentPkgFileInfo struct {
	Status int64                     `json:"status"`
	Extra  map[string]jsontext.Value `json:"extra,omitempty"`
}

// W7CertificatePayload wraps outbound certificate data (e.g. PFX/PEM + password)
// with full secret redaction.
type W7CertificatePayload struct {
	Data     W7SecretBytes  `json:"-"`
	Password W7SecretString `json:"-"`
}

func (c W7CertificatePayload) String() string {
	return fmt.Sprintf("W7CertificatePayload{Data:%s Password:%s}", w7Redacted, w7Redacted)
}

func (c W7CertificatePayload) GoString() string { return c.String() }

// W7CloudBackupParams holds DatabaseInfo.CheckBackupCloudPath{,2} parameters.
type W7CloudBackupParams struct {
	CloudType     int
	CloudPath     string
	ClientID      string
	SecretChunk   W7SecretBytes
	StorageKey    W7SecretString
	StorageKeyBin W7SecretBytes
	AzureResName  string
	AzureResGroup string
	AzureAppID    string
}

func (p W7CloudBackupParams) String() string {
	return fmt.Sprintf("W7CloudBackupParams{CloudType:%d CloudPath:%q ClientID:%q SecretChunk:%s StorageKey:%s}",
		p.CloudType, p.CloudPath, p.ClientID, w7Redacted, w7Redacted)
}

func (p W7CloudBackupParams) GoString() string { return p.String() }

// --- Error classifiers (verified live on KSC Linux 17.0.0.3992) ---

// w7HasPxgError reports whether err wraps a TransportError with matching module and code.
func w7HasPxgError(err error, module string, code int) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	return te.PxgError.Module == module && te.PxgError.Code == code
}

// w7IsNotPermitted reports KLSTD 1193 (observed on AdfsSso.* in standalone Linux IAM mode).
func w7IsNotPermitted(err error) bool { return w7HasPxgError(err, "KLSTD", 1193) }

// w7IsUnsupported reports KLSTD 1194 (observed on IOsMdmCertOpenApi.CanInstallCertificate).
func w7IsUnsupported(err error) bool { return w7HasPxgError(err, "KLSTD", 1194) }

// w7IsNotFound reports KLSTD 1186 (missing category, EULA, or inaccessible backup path).
func w7IsNotFound(err error) bool { return w7HasPxgError(err, "KLSTD", 1186) }

// w7IsBadParam reports KLSTD 1187 (invalid parameter name/value).
func w7IsBadParam(err error) bool { return w7HasPxgError(err, "KLSTD", 1187) }

// w7IsAssertion reports KLSTD 1198 (observed on AppCtrlApi.GetExeFileInfo).
func w7IsAssertion(err error) bool { return w7HasPxgError(err, "KLSTD", 1198) }

// --- Request builders ---

// W7BuildSsoGetSettings preserves Kaspersky's wire typo "bExtenedSettings".
func W7BuildSsoGetSettings(extended bool) map[string]any {
	return map[string]any{"bExtenedSettings": extended}
}

func W7BuildSsoCreateNonceAndState(userSessionID string) (map[string]any, error) {
	if strings.TrimSpace(userSessionID) == "" {
		return nil, fmt.Errorf("%w: wstrUserSessionId is required", w7ErrInvalidArg)
	}
	return map[string]any{"wstrUserSessionId": userSessionID}, nil
}

func W7BuildAdmServerChangeSharedFolder(networkPath string) (map[string]any, error) {
	if strings.TrimSpace(networkPath) == "" {
		return nil, fmt.Errorf("%w: wstrNetworkPath is required", w7ErrInvalidArg)
	}
	return map[string]any{"wstrNetworkPath": networkPath}, nil
}

func W7BuildCertPoolGetCertificateInfo(vserverID, function int) (map[string]any, error) {
	if function <= 0 {
		return nil, fmt.Errorf("%w: nFunction must be positive", w7ErrInvalidArg)
	}
	return map[string]any{"nVServerId": vserverID, "nFunction": function}, nil
}

func W7BuildDatabaseCheckBackupPath(path string) (map[string]any, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("%w: szwPath is required", w7ErrInvalidArg)
	}
	return map[string]any{"szwPath": path}, nil
}

// W7BuildDatabaseCheckBackupPath2 sends both Windows and Linux paths.
// Live caveat: KSC Linux validates szwWinPath as well as szwLinuxPath.
func W7BuildDatabaseCheckBackupPath2(winPath, linuxPath string) (map[string]any, error) {
	if strings.TrimSpace(winPath) == "" || strings.TrimSpace(linuxPath) == "" {
		return nil, fmt.Errorf("%w: szwWinPath and szwLinuxPath are required", w7ErrInvalidArg)
	}
	return map[string]any{"szwWinPath": winPath, "szwLinuxPath": linuxPath}, nil
}

func W7BuildDatabaseCheckBackupCloudPath(p W7CloudBackupParams) (map[string]any, error) {
	if strings.TrimSpace(p.CloudPath) == "" {
		return nil, fmt.Errorf("%w: szwCloudPath is required", w7ErrInvalidArg)
	}
	return map[string]any{
		"nCloudType":       p.CloudType,
		"szwCloudPath":     p.CloudPath,
		"szwClientId":      p.ClientID,
		"pSecretChunk":     base64.StdEncoding.EncodeToString(p.SecretChunk.Bytes()),
		"szwStorageKey":    p.StorageKey.Value(),
		"szwAzureResName":  p.AzureResName,
		"szwAzureResGroup": p.AzureResGroup,
		"szwAzureAppID":    p.AzureAppID,
	}, nil
}

func W7BuildDatabaseCheckBackupCloudPath2(p W7CloudBackupParams) (map[string]any, error) {
	if strings.TrimSpace(p.CloudPath) == "" {
		return nil, fmt.Errorf("%w: szwCloudPath is required", w7ErrInvalidArg)
	}
	return map[string]any{
		"nCloudType":       p.CloudType,
		"szwCloudPath":     p.CloudPath,
		"szwClientId":      p.ClientID,
		"pSecretChunk":     base64.StdEncoding.EncodeToString(p.SecretChunk.Bytes()),
		"pStorageKey":      base64.StdEncoding.EncodeToString(p.StorageKeyBin.Bytes()),
		"szwAzureResName":  p.AzureResName,
		"szwAzureResGroup": p.AzureResGroup,
		"szwAzureAppID":    p.AzureAppID,
	}, nil
}

func W7BuildDatabaseIsCloudSQL(cloudType int) map[string]any {
	return map[string]any{"nCloudType": cloudType}
}

func W7BuildGcmUpdateServerSettings(senderID string, apiKey W7SecretString) (map[string]any, error) {
	if strings.TrimSpace(senderID) == "" || apiKey.IsEmpty() {
		return nil, fmt.Errorf("%w: wstrSenderId and wstrApiKey are required", w7ErrInvalidArg)
	}
	return map[string]any{"wstrSenderId": senderID, "wstrApiKey": apiKey.Value()}, nil
}

func W7BuildWebSrvRemoteHost(hostID string) (map[string]any, error) {
	if strings.TrimSpace(hostID) == "" {
		return nil, fmt.Errorf("%w: wstrHostId is required", w7ErrInvalidArg)
	}
	return map[string]any{"wstrHostId": hostID}, nil
}

func W7BuildKeyService2ExportDpeKeys(encryptedData W7SecretBytes) (map[string]any, error) {
	if encryptedData.Len() == 0 {
		return nil, fmt.Errorf("%w: pEncryptedData is required", w7ErrInvalidArg)
	}
	return map[string]any{"pEncryptedData": base64.StdEncoding.EncodeToString(encryptedData.Bytes())}, nil
}

func W7BuildKeyService2ImportDpeKeys(encryptedData, encryptedKeysData W7SecretBytes) (map[string]any, error) {
	if encryptedData.Len() == 0 || encryptedKeysData.Len() == 0 {
		return nil, fmt.Errorf("%w: pEncryptedData and pEncryptedKeysData are required", w7ErrInvalidArg)
	}
	return map[string]any{
		"pEncryptedData":     base64.StdEncoding.EncodeToString(encryptedData.Bytes()),
		"pEncryptedKeysData": base64.StdEncoding.EncodeToString(encryptedKeysData.Bytes()),
	}, nil
}

// W7BuildKsnVerifyNKsnSettings encodes pSettings as a raw base64 string (not a params wrapper).
func W7BuildKsnVerifyNKsnSettings(settings []byte) (map[string]any, error) {
	if len(settings) == 0 {
		return nil, fmt.Errorf("%w: pSettings is required", w7ErrInvalidArg)
	}
	return map[string]any{"pSettings": base64.StdEncoding.EncodeToString(settings)}, nil
}

// W7BuildKsnVerifyKpsnConfigLoc uses live parameter name "pSettings" (docs say pKpsnConfigPkcs7).
func W7BuildKsnVerifyKpsnConfigLoc(pkcs7Config []byte, locale string) (map[string]any, error) {
	if len(pkcs7Config) == 0 || strings.TrimSpace(locale) == "" {
		return nil, fmt.Errorf("%w: pSettings and wstrLoc are required", w7ErrInvalidArg)
	}
	return map[string]any{
		"pSettings": base64.StdEncoding.EncodeToString(pkcs7Config),
		"wstrLoc":   locale,
	}, nil
}

func W7BuildKsnGetNKsnEula(locale string) (map[string]any, error) {
	if strings.TrimSpace(locale) == "" {
		return nil, fmt.Errorf("%w: wstrNKsnLoc is required", w7ErrInvalidArg)
	}
	return map[string]any{"wstrNKsnLoc": locale}, nil
}

func W7BuildOAuth2FilterByState(state int) map[string]any {
	return map[string]any{"nFilterByState": state}
}

// W7BuildSrvTrspCertType uses live parameter name "wstrCertType" (docs say szwCertType).
func W7BuildSrvTrspCertType(certType string) (map[string]any, error) {
	if strings.TrimSpace(certType) == "" {
		return nil, fmt.Errorf("%w: wstrCertType is required", w7ErrInvalidArg)
	}
	return map[string]any{"wstrCertType": certType}, nil
}

// W7BuildSrvTrspCertTypeEx uses live parameter name "wstrCertType" plus pSettings.
func W7BuildSrvTrspCertTypeEx(certType string, settings map[string]any) (map[string]any, error) {
	if strings.TrimSpace(certType) == "" {
		return nil, fmt.Errorf("%w: wstrCertType is required", w7ErrInvalidArg)
	}
	if settings == nil {
		settings = map[string]any{}
	}
	return map[string]any{"wstrCertType": certType, "pSettings": settings}, nil
}

func W7BuildAppCtrlGetExeFileInfo(hostID string, fileID int64, filter map[string]any) (map[string]any, error) {
	if strings.TrimSpace(hostID) == "" || fileID <= 0 {
		return nil, fmt.Errorf("%w: szwHostId and positive lFileId are required", w7ErrInvalidArg)
	}
	if filter == nil {
		filter = map[string]any{}
	}
	return map[string]any{"szwHostId": hostID, "lFileId": fileID, "pFilter": filter}, nil
}

func W7BuildFileCatByID(categoryID int) (map[string]any, error) {
	if categoryID <= 0 {
		return nil, fmt.Errorf("%w: nCategoryId must be positive", w7ErrInvalidArg)
	}
	return map[string]any{"nCategoryId": categoryID}, nil
}

// W7BuildFileCatByUUID encodes pCategoryUUID as a raw base64 string (not a params wrapper).
func W7BuildFileCatByUUID(uuid [16]byte) map[string]any {
	return map[string]any{"pCategoryUUID": base64.StdEncoding.EncodeToString(uuid[:])}
}

func W7BuildFileCatGetRefPolicies(catID int) (map[string]any, error) {
	if catID <= 0 {
		return nil, fmt.Errorf("%w: nCatId must be positive", w7ErrInvalidArg)
	}
	return map[string]any{"nCatId": catID}, nil
}

func W7BuildMdmCertGetCertificatePublic(certID int) (map[string]any, error) {
	if certID <= 0 {
		return nil, fmt.Errorf("%w: nCertId must be positive", w7ErrInvalidArg)
	}
	return map[string]any{"nCertId": certID}, nil
}

func W7BuildMdmCertCheckPkiAccount(accountName string, password W7SecretString, hostName string) (map[string]any, error) {
	if strings.TrimSpace(accountName) == "" {
		return nil, fmt.Errorf("%w: wsAccountName is required", w7ErrInvalidArg)
	}
	return map[string]any{
		"wsAccountName": accountName,
		"pAccountPwd":   base64.StdEncoding.EncodeToString([]byte(password.Value())),
		"wsHostName":    hostName,
	}, nil
}

func W7BuildMdmCertGetIssuanceByType(certType int) (map[string]any, error) {
	if certType <= 0 {
		return nil, fmt.Errorf("%w: nCertType must be positive", w7ErrInvalidArg)
	}
	return map[string]any{"nCertType": certType}, nil
}

// W7BuildUserDevIsEulaAccepted encodes binEulaUID as a raw base64 string (not a params wrapper).
func W7BuildUserDevIsEulaAccepted(eulaUID [16]byte) map[string]any {
	return map[string]any{"binEulaUID": base64.StdEncoding.EncodeToString(eulaUID[:])}
}

func W7BuildUserDevGetDevice(deviceID int) (map[string]any, error) {
	if deviceID <= 0 {
		return nil, fmt.Errorf("%w: lDeviceId must be positive", w7ErrInvalidArg)
	}
	return map[string]any{"lDeviceId": deviceID}, nil
}

func W7BuildUserDevGetEnrollmentPkgFileInfo(packageID, userAgent, fileType string) (map[string]any, error) {
	if strings.TrimSpace(packageID) == "" {
		return nil, fmt.Errorf("%w: c_wstrPackageId is required", w7ErrInvalidArg)
	}
	return map[string]any{
		"c_wstrPackageId":       packageID,
		"c_wstrUserAgent":       userAgent,
		"c_wstrPackageFileType": fileType,
	}, nil
}

func W7BuildUserDevGetSyncInfo(groupID, gsyncID int, fields []string) map[string]any {
	if fields == nil {
		fields = []string{}
	}
	return map[string]any{"nGroupId": groupID, "nGSyncId": gsyncID, "pFields": fields}
}

// --- Response decoders ---

func w7UnwrapParams(raw jsontext.Value) (map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, ErrMalformedResponse
	}
	if typRaw, hasType := m["type"]; hasType && len(m) == 2 {
		if valRaw, hasVal := m["value"]; hasVal {
			var typ string
			if err := json.Unmarshal(typRaw, &typ); err == nil && typ == "params" {
				if valRaw.Kind() == 'n' {
					return nil, nil
				}
				var inner map[string]jsontext.Value
				if err := json.Unmarshal(valRaw, &inner); err != nil {
					return nil, ErrMalformedResponse
				}
				return inner, nil
			}
		}
	}
	return m, nil
}

func w7DecodeStringField(raw jsontext.Value) (string, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return "", nil
	}
	if raw.Kind() == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return "", ErrMalformedResponse
		}
		return s, nil
	}
	if raw.Kind() == '{' {
		var wrap struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrap); err != nil {
			return "", ErrMalformedResponse
		}
		return wrap.Value, nil
	}
	return "", ErrMalformedResponse
}

func w7DecodeBytesField(raw jsontext.Value) ([]byte, error) {
	s, err := w7DecodeStringField(raw)
	if err != nil {
		return nil, err
	}
	if s == "" {
		return nil, nil
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, ErrMalformedResponse
	}
	return b, nil
}

func w7DecodeBoolField(raw jsontext.Value) (bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return false, nil
	}
	if raw.Kind() == 't' || raw.Kind() == 'f' {
		var b bool
		if err := json.Unmarshal(raw, &b); err != nil {
			return false, ErrMalformedResponse
		}
		return b, nil
	}
	return false, ErrMalformedResponse
}

func w7DecodeInt64Field(raw jsontext.Value) (int64, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return 0, nil
	}
	if raw.Kind() == '0' {
		var n int64
		if err := json.Unmarshal(raw, &n); err != nil {
			return 0, ErrMalformedResponse
		}
		return n, nil
	}
	if raw.Kind() == '{' {
		var wrap struct {
			Type  string `json:"type"`
			Value int64  `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrap); err != nil {
			return 0, ErrMalformedResponse
		}
		return wrap.Value, nil
	}
	return 0, ErrMalformedResponse
}

// W7DecodeEntraIdSettings decodes EntraIdSso.GetSettings PxgRetVal with ClientSecret redacted.
func W7DecodeEntraIdSettings(env Envelope) (W7EntraIdSettings, error) {
	m, err := w7UnwrapParams(env.PxgRetVal)
	if err != nil {
		return W7EntraIdSettings{}, err
	}
	if m == nil {
		return W7EntraIdSettings{}, ErrMalformedResponse
	}
	var out W7EntraIdSettings
	if out.CallbackURL, err = w7DecodeStringField(m["callback_url"]); err != nil {
		return W7EntraIdSettings{}, err
	}
	if out.ClientID, err = w7DecodeStringField(m["client_id"]); err != nil {
		return W7EntraIdSettings{}, err
	}
	if out.TenantID, err = w7DecodeStringField(m["tenant_id"]); err != nil {
		return W7EntraIdSettings{}, err
	}
	secretBytes, err := w7DecodeBytesField(m["client_secret"])
	if err != nil {
		return W7EntraIdSettings{}, err
	}
	out.ClientSecret = NewW7SecretBytes(secretBytes)
	if extRaw, ok := m["extended"]; ok && extRaw.Kind() != 'n' {
		em, err := w7UnwrapParams(extRaw)
		if err != nil {
			return W7EntraIdSettings{}, err
		}
		if em != nil {
			ext := &W7SsoExtendedSettings{}
			if ext.AccessTokenIssuer, err = w7DecodeStringField(em["access_token_issuer"]); err != nil {
				return W7EntraIdSettings{}, err
			}
			if ext.AuthEndpoint, err = w7DecodeStringField(em["auth_endpoint"]); err != nil {
				return W7EntraIdSettings{}, err
			}
			if ext.EndSessionEndpoint, err = w7DecodeStringField(em["end_session_endpoint"]); err != nil {
				return W7EntraIdSettings{}, err
			}
			if ext.IssuerURL, err = w7DecodeStringField(em["issuer_url"]); err != nil {
				return W7EntraIdSettings{}, err
			}
			if ext.JwksURI, err = w7DecodeStringField(em["jwks_uri"]); err != nil {
				return W7EntraIdSettings{}, err
			}
			if ext.TokenEndpoint, err = w7DecodeStringField(em["token_endpoint"]); err != nil {
				return W7EntraIdSettings{}, err
			}
			if ext.UserInfoEndpoint, err = w7DecodeStringField(em["user_info_endpoint"]); err != nil {
				return W7EntraIdSettings{}, err
			}
			out.Extended = ext
		}
	}
	return out, nil
}

// W7DecodeSsoNonceStateRaw decodes raw out-parameters wstrNonce and wstrState.
func W7DecodeSsoNonceStateRaw(body []byte) (W7SsoNonceState, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return W7SsoNonceState{}, ErrMalformedResponse
	}
	nonce, err := w7DecodeStringField(m["wstrNonce"])
	if err != nil {
		return W7SsoNonceState{}, err
	}
	state, err := w7DecodeStringField(m["wstrState"])
	if err != nil {
		return W7SsoNonceState{}, err
	}
	if nonce == "" || state == "" {
		return W7SsoNonceState{}, ErrMalformedResponse
	}
	return W7SsoNonceState{
		Nonce: NewW7SecretString(nonce),
		State: NewW7SecretString(state),
	}, nil
}

// W7DecodeJwks decodes nullable JWKS responses into a redacted struct.
func W7DecodeJwks(env Envelope) (W7JwksPayload, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return W7JwksPayload{Present: false}, nil
	}
	return W7JwksPayload{Present: true, Raw: NewW7SecretString(string(env.PxgRetVal))}, nil
}

// W7DecodeGcmServerSettingsRaw decodes Gcm.GetGcmServerSettings raw response.
func W7DecodeGcmServerSettingsRaw(body []byte) (W7GcmServerSettings, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return W7GcmServerSettings{}, ErrMalformedResponse
	}
	var out W7GcmServerSettings
	var err error
	if out.Configured, err = w7DecodeBoolField(m["PxgRetVal"]); err != nil {
		return W7GcmServerSettings{}, err
	}
	if out.SenderID, err = w7DecodeStringField(m["wstrSenderId"]); err != nil {
		return W7GcmServerSettings{}, err
	}
	apiKey, err := w7DecodeStringField(m["wstrApiKey"])
	if err != nil {
		return W7GcmServerSettings{}, err
	}
	out.APIKey = NewW7SecretString(apiKey)
	return out, nil
}

// W7DecodeGcmPropagation2VSRaw decodes Gcm.GetGcmPropagation2VS raw response.
func W7DecodeGcmPropagation2VSRaw(body []byte) (bool, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return false, ErrMalformedResponse
	}
	raw, ok := m["bPropagate2VS"]
	if !ok {
		return false, ErrMalformedResponse
	}
	return w7DecodeBoolField(raw)
}

// W7DecodeDpeKeysExportRaw decodes KeyService2.ExportDpeKeys raw out-parameter.
func W7DecodeDpeKeysExportRaw(body []byte) (W7DpeKeysExport, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return W7DpeKeysExport{}, ErrMalformedResponse
	}
	raw, err := w7DecodeBytesField(m["pEncryptedKeysData"])
	if err != nil {
		return W7DpeKeysExport{}, err
	}
	if len(raw) == 0 {
		return W7DpeKeysExport{}, ErrMalformedResponse
	}
	return W7DpeKeysExport{EncryptedKeysData: NewW7SecretBytes(raw)}, nil
}

// W7DecodeKsnSettingsRaw decodes KsnInternal.GetSettings raw response.
func W7DecodeKsnSettingsRaw(body []byte) (W7KsnProxySettings, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return W7KsnProxySettings{}, ErrMalformedResponse
	}
	pm, err := w7UnwrapParams(m["pSettings"])
	if err != nil || pm == nil {
		return W7KsnProxySettings{}, ErrMalformedResponse
	}
	var out W7KsnProxySettings
	if out.Enable, err = w7DecodeBoolField(pm["KSNPROXY_ENABLE"]); err != nil {
		return W7KsnProxySettings{}, err
	}
	if out.EnableHTTPS, err = w7DecodeBoolField(pm["KSNPROXY_ENABLE_HTTPS"]); err != nil {
		return W7KsnProxySettings{}, err
	}
	if out.EnablePatchManStat, err = w7DecodeBoolField(pm["KSNPROXY_ENABLE_PATCH_MAN_STAT"]); err != nil {
		return W7KsnProxySettings{}, err
	}
	if out.HTTPSPort, err = w7DecodeInt64Field(pm["KSNPROXY_HTTPS_PORT"]); err != nil {
		return W7KsnProxySettings{}, err
	}
	if out.TCPPort, err = w7DecodeInt64Field(pm["KSNPROXY_TCP_PORT"]); err != nil {
		return W7KsnProxySettings{}, err
	}
	if out.UDPPort, err = w7DecodeInt64Field(pm["KSNPROXY_UDP_PORT"]); err != nil {
		return W7KsnProxySettings{}, err
	}
	if out.UseDirectConnKpsn, err = w7DecodeBoolField(pm["KSNPROXY_USE_DIRECT_CONN_KPSN"]); err != nil {
		return W7KsnProxySettings{}, err
	}
	if out.UseMasterKsnProxyAsKsn, err = w7DecodeBoolField(pm["KSNPROXY_USE_MASTER_KSNPROXY_AS_KSN"]); err != nil {
		return W7KsnProxySettings{}, err
	}
	return out, nil
}

// W7DecodeKsnVerifyResultRaw decodes KsnInternal.VerifyNKsnSettings raw response.
func W7DecodeKsnVerifyResultRaw(body []byte) (W7KsnVerifyResult, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return W7KsnVerifyResult{}, ErrMalformedResponse
	}
	valid, err := w7DecodeBoolField(m["PxgRetVal"])
	if err != nil {
		return W7KsnVerifyResult{}, err
	}
	res, err := w7UnwrapParams(m["ppResult"])
	if err != nil {
		return W7KsnVerifyResult{}, err
	}
	return W7KsnVerifyResult{Valid: valid, Result: res}, nil
}

// W7DecodeMigrationProducts decodes MigrationData.AcquireKnownProducts PxgRetVal.
func W7DecodeMigrationProducts(env Envelope) ([]W7MigrationProduct, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return nil, nil
	}
	var items []jsontext.Value
	if err := json.Unmarshal(env.PxgRetVal, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]W7MigrationProduct, 0, len(items))
	for _, item := range items {
		m, err := w7UnwrapParams(item)
		if err != nil || m == nil {
			return nil, ErrMalformedResponse
		}
		var p W7MigrationProduct
		if p.DisplayName, err = w7DecodeStringField(m["KLMIGR_PRODUCT_INFO_DN"]); err != nil {
			return nil, err
		}
		if p.Name, err = w7DecodeStringField(m["KLMIGR_PRODUCT_INFO_NAME"]); err != nil {
			return nil, err
		}
		if p.Version, err = w7DecodeStringField(m["KLMIGR_PRODUCT_INFO_VERSION"]); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}

// W7DecodeModulesIntegrityInfo decodes ModulesIntegrityCheck.GetIntegrityCheckInfo.
func W7DecodeModulesIntegrityInfo(env Envelope) (W7ModulesIntegrityInfo, error) {
	m, err := w7UnwrapParams(env.PxgRetVal)
	if err != nil || m == nil {
		return W7ModulesIntegrityInfo{}, ErrMalformedResponse
	}
	invoked, err := w7DecodeBoolField(m["IsInvoked"])
	if err != nil {
		return W7ModulesIntegrityInfo{}, err
	}
	delete(m, "IsInvoked")
	var extra map[string]jsontext.Value
	if len(m) > 0 {
		extra = m
	}
	return W7ModulesIntegrityInfo{IsInvoked: invoked, Extra: extra}, nil
}

// W7DecodeFileCatRefPoliciesRaw decodes FileCategorizer2.GetRefPolicies raw response.
func W7DecodeFileCatRefPoliciesRaw(body []byte) ([]int64, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return nil, ErrMalformedResponse
	}
	pm, err := w7UnwrapParams(m["pPolicies"])
	if err != nil {
		return nil, err
	}
	if pm == nil {
		return nil, nil
	}
	rawArr, ok := pm["RefPolicies"]
	if !ok || rawArr.Kind() == 'n' {
		return nil, nil
	}
	var ids []int64
	if err := json.Unmarshal(rawArr, &ids); err != nil {
		return nil, ErrMalformedResponse
	}
	return ids, nil
}

// W7DecodeMdmRestoreDataRaw decodes MdmCertCtrlApi.GetRestoreData raw response.
func W7DecodeMdmRestoreDataRaw(body []byte) (W7MdmRestoreData, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return W7MdmRestoreData{}, ErrMalformedResponse
	}
	raw, err := w7DecodeBytesField(m["pRestoreData"])
	if err != nil {
		return W7MdmRestoreData{}, err
	}
	return W7MdmRestoreData{Data: NewW7SecretBytes(raw)}, nil
}

func w7DecodeIssuanceEntry(m map[string]jsontext.Value) (W7MdmIssuanceSettings, error) {
	var out W7MdmIssuanceSettings
	var err error
	if out.CertType, err = w7DecodeInt64Field(m["CI_nCertType"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.FeatureActive, err = w7DecodeBoolField(m["CI_bFeatureActive"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceDisabled, err = w7DecodeBoolField(m["CI_bAutoIssuanceDisabled"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceIos, err = w7DecodeBoolField(m["CI_bAutoIssuanceIos"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceKes, err = w7DecodeBoolField(m["CI_bAutoIssuanceKes"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceOwnCA, err = w7DecodeBoolField(m["CI_bAutoIssuanceOwnCA"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.AutorenewalEnabled, err = w7DecodeBoolField(m["CI_bAutorenewalEnabled"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.EncryptionEnabled, err = w7DecodeBoolField(m["CI_bEncryptionEnabled"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.EncryptionPwdLength, err = w7DecodeInt64Field(m["CI_nEncryptionPwdLength"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.ExpiryPeriodDays, err = w7DecodeInt64Field(m["CI_nExpiryPeriod"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.RenewalPeriodSec, err = w7DecodeInt64Field(m["CI_nRenewalPeriodSec"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceIosTag, err = w7DecodeStringField(m["CI_wstrAutoIssuanceIosTag"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceKesTag, err = w7DecodeStringField(m["CI_wstrAutoIssuanceKesTag"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	if out.PkiCertTemplateName, err = w7DecodeStringField(m["CI_wstrPkiCertTemplateName"]); err != nil {
		return W7MdmIssuanceSettings{}, err
	}
	return out, nil
}

// W7DecodeMdmIssuanceSettings decodes MdmCertCtrlApi.GetIssuanceSettings PxgRetVal.
func W7DecodeMdmIssuanceSettings(env Envelope) ([]W7MdmIssuanceSettings, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return nil, nil
	}
	var items []jsontext.Value
	if err := json.Unmarshal(env.PxgRetVal, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]W7MdmIssuanceSettings, 0, len(items))
	for _, item := range items {
		m, err := w7UnwrapParams(item)
		if err != nil || m == nil {
			return nil, ErrMalformedResponse
		}
		entry, err := w7DecodeIssuanceEntry(m)
		if err != nil {
			return nil, err
		}
		out = append(out, entry)
	}
	return out, nil
}

// W7DecodeMdmIssuanceSettingsByType decodes MdmCertCtrlApi.GetIssuanceSettingsByType.
func W7DecodeMdmIssuanceSettingsByType(env Envelope) (W7MdmIssuanceSettings, error) {
	m, err := w7UnwrapParams(env.PxgRetVal)
	if err != nil || m == nil {
		return W7MdmIssuanceSettings{}, ErrMalformedResponse
	}
	return w7DecodeIssuanceEntry(m)
}

// W7DecodePkiAgentSettings decodes MdmCertCtrlApi.GetPkiAgentSettings.
func W7DecodePkiAgentSettings(env Envelope) (W7PkiAgentSettings, error) {
	m, err := w7UnwrapParams(env.PxgRetVal)
	if err != nil || m == nil {
		return W7PkiAgentSettings{}, ErrMalformedResponse
	}
	var out W7PkiAgentSettings
	if out.Enabled, err = w7DecodeBoolField(m["Enabled"]); err != nil {
		return W7PkiAgentSettings{}, err
	}
	if out.HostName, err = w7DecodeStringField(m["HostName"]); err != nil {
		return W7PkiAgentSettings{}, err
	}
	if out.PkiUserLogonName, err = w7DecodeStringField(m["PkiUserLogonName"]); err != nil {
		return W7PkiAgentSettings{}, err
	}
	if out.TemplateName, err = w7DecodeStringField(m["TemplateName"]); err != nil {
		return W7PkiAgentSettings{}, err
	}
	return out, nil
}

// W7DecodeMobileCommandsLibrary decodes UserDevicesApi.GetCommandsLibrary.
func W7DecodeMobileCommandsLibrary(env Envelope) ([]W7MobileCommandDef, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return nil, nil
	}
	var items []jsontext.Value
	if err := json.Unmarshal(env.PxgRetVal, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]W7MobileCommandDef, 0, len(items))
	for _, item := range items {
		m, err := w7UnwrapParams(item)
		if err != nil || m == nil {
			return nil, ErrMalformedResponse
		}
		var d W7MobileCommandDef
		if d.DisplayName, err = w7DecodeStringField(m["KLMDM_CMD_DEF_DISPLAY_NAME"]); err != nil {
			return nil, err
		}
		if d.Flag, err = w7DecodeInt64Field(m["KLMDM_CMD_FLAG"]); err != nil {
			return nil, err
		}
		if d.Type, err = w7DecodeStringField(m["KLMDM_CMD_TYPE"]); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// W7DecodeEnrollmentPkgFileInfo decodes UserDevicesApi.GetEnrollmentPackageFileInfo.
func W7DecodeEnrollmentPkgFileInfo(env Envelope) (W7EnrollmentPkgFileInfo, error) {
	m, err := w7UnwrapParams(env.PxgRetVal)
	if err != nil || m == nil {
		return W7EnrollmentPkgFileInfo{}, ErrMalformedResponse
	}
	status, err := w7DecodeInt64Field(m["KLMDM_ENR_PKG_FILE_STATUS"])
	if err != nil {
		return W7EnrollmentPkgFileInfo{}, err
	}
	delete(m, "KLMDM_ENR_PKG_FILE_STATUS")
	var extra map[string]jsontext.Value
	if len(m) > 0 {
		extra = m
	}
	return W7EnrollmentPkgFileInfo{Status: status, Extra: extra}, nil
}
