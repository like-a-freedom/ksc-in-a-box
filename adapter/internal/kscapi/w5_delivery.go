package kscapi

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

// KSC OpenAPI v1.0 method paths for W5: Delivery (160 methods across 16 classes).
// Every path below was verified present via Limits.IsMethodPresent on KSC Linux 17.0.0.3992.
// Note: W5MethodPackagesGetPackageInfo3 returns true from Limits.IsMethodPresent but
// returns KLSTD 1194 (Function is not implemented) when invoked on KSC Linux 17.0.0.3992.
// Note: W5MethodLicenseInfoSyncTryToUnistallLicense intentionally keeps the vendor typo.
const (
	// FileManager (6)
	W5MethodFileManagerSaveFile          = "/api/v1.0/FileManager.SaveFile"
	W5MethodFileManagerSetFileAttributes = "/api/v1.0/FileManager.SetFileAttributes"
	W5MethodFileManagerDeleteFile        = "/api/v1.0/FileManager.DeleteFile"
	W5MethodFileManagerGetFiles          = "/api/v1.0/FileManager.GetFiles"
	W5MethodFileManagerGetFileData       = "/api/v1.0/FileManager.GetFileData"
	W5MethodFileManagerGetFileData2      = "/api/v1.0/FileManager.GetFileData2"

	// FilesAcceptor (2)
	W5MethodFilesAcceptorInitiateFileUpload = "/api/v1.0/FilesAcceptor.InitiateFileUpload"
	W5MethodFilesAcceptorCancelFileUpload   = "/api/v1.0/FilesAcceptor.CancelFileUpload"

	// KLEVerControl (4)
	W5MethodKLEVerChangeCreatePackage           = "/api/v1.0/KLEVerControl.ChangeCreatePackage"
	W5MethodKLEVerDownloadDistributiveAsync     = "/api/v1.0/KLEVerControl.DownloadDistributiveAsync"
	W5MethodKLEVerCancelDownloadDistributive    = "/api/v1.0/KLEVerControl.CancelDownloadDistributive"
	W5MethodKLEVerGetDownloadDistributiveResult = "/api/v1.0/KLEVerControl.GetDownloadDistributiveResult"

	// PackagesApi (63)
	W5MethodPackagesIsPackagePublished              = "/api/v1.0/PackagesApi.IsPackagePublished"
	W5MethodPackagesPublishStandalone               = "/api/v1.0/PackagesApi.PublishStandalonePackage"
	W5MethodPackagesPublishStandaloneForRemoteWeb   = "/api/v1.0/PackagesApi.PublishStandalonePackageForRemoteWebSrv"
	W5MethodPackagesPublishMobileManifest           = "/api/v1.0/PackagesApi.PublishMobileManifest"
	W5MethodPackagesPrePublishMobile                = "/api/v1.0/PackagesApi.PrePublishMobilePackage"
	W5MethodPackagesPrePublishMobileForRemoteWeb    = "/api/v1.0/PackagesApi.PrePublishMobilePackageForRemoteWebSrv"
	W5MethodPackagesPublishMobile                   = "/api/v1.0/PackagesApi.PublishMobilePackage"
	W5MethodPackagesUnpublishMobile                 = "/api/v1.0/PackagesApi.UnpublishMobilePackage"
	W5MethodPackagesCancelRecordNewPackage          = "/api/v1.0/PackagesApi.CancelRecordNewPackage"
	W5MethodPackagesAllowSharedPrerequisitesInstall = "/api/v1.0/PackagesApi.AllowSharedPrerequisitesInstallation"
	W5MethodPackagesResolvePackageLcid              = "/api/v1.0/PackagesApi.ResolvePackageLcid"
	W5MethodPackagesGetUserAgreements               = "/api/v1.0/PackagesApi.GetUserAgreements"
	W5MethodPackagesRecordVapmPackageAsync          = "/api/v1.0/PackagesApi.RecordVapmPackageAsync"
	W5MethodPackagesGetPackages                     = "/api/v1.0/PackagesApi.GetPackages"
	W5MethodPackagesRenamePackage                   = "/api/v1.0/PackagesApi.RenamePackage"
	W5MethodPackagesGetIntranetFolderForNewPackage  = "/api/v1.0/PackagesApi.GetIntranetFolderForNewPackage"
	W5MethodPackagesRecordNewPackage                = "/api/v1.0/PackagesApi.RecordNewPackage"
	W5MethodPackagesRecordNewPackage2               = "/api/v1.0/PackagesApi.RecordNewPackage2"
	W5MethodPackagesRemovePackage                   = "/api/v1.0/PackagesApi.RemovePackage"
	W5MethodPackagesGetIntranetFolderForPackage     = "/api/v1.0/PackagesApi.GetIntranetFolderForPackage"
	W5MethodPackagesSSRead                          = "/api/v1.0/PackagesApi.SS_Read"
	W5MethodPackagesSSWrite                         = "/api/v1.0/PackagesApi.SS_Write"
	W5MethodPackagesSSSectionOperation              = "/api/v1.0/PackagesApi.SS_SectionOperation"
	W5MethodPackagesSSGetNames                      = "/api/v1.0/PackagesApi.SS_GetNames"
	W5MethodPackagesRemovePackage2                  = "/api/v1.0/PackagesApi.RemovePackage2"
	W5MethodPackagesGetLoginScript                  = "/api/v1.0/PackagesApi.GetLoginScript"
	W5MethodPackagesGetLicenseKey                   = "/api/v1.0/PackagesApi.GetLicenseKey"
	W5MethodPackagesSetLicenseKey                   = "/api/v1.0/PackagesApi.SetLicenseKey"
	W5MethodPackagesReadPkgCfgFile                  = "/api/v1.0/PackagesApi.ReadPkgCfgFile"
	W5MethodPackagesWritePkgCfgFile                 = "/api/v1.0/PackagesApi.WritePkgCfgFile"
	W5MethodPackagesReadKpdFile                     = "/api/v1.0/PackagesApi.ReadKpdFile"
	W5MethodPackagesGetKpdProfileString             = "/api/v1.0/PackagesApi.GetKpdProfileString"
	W5MethodPackagesWriteKpdProfileString           = "/api/v1.0/PackagesApi.WriteKpdProfileString"
	W5MethodPackagesGetRebootOptionsEx              = "/api/v1.0/PackagesApi.GetRebootOptionsEx"
	W5MethodPackagesRecordNewPackageAsync           = "/api/v1.0/PackagesApi.RecordNewPackageAsync"
	W5MethodPackagesGetPackageInfo                  = "/api/v1.0/PackagesApi.GetPackageInfo"
	W5MethodPackagesGetIncompatibleAppsInfo         = "/api/v1.0/PackagesApi.GetIncompatibleAppsInfo"
	W5MethodPackagesSetRemoveIncompatibleApps       = "/api/v1.0/PackagesApi.SetRemoveIncompatibleApps"
	W5MethodPackagesCreateExecutablePkgAsync        = "/api/v1.0/PackagesApi.CreateExecutablePkgAsync"
	W5MethodPackagesCancelCreateExecutablePkg       = "/api/v1.0/PackagesApi.CancelCreateExecutablePkg"
	W5MethodPackagesGetExecutablePackages           = "/api/v1.0/PackagesApi.GetExecutablePackages"
	W5MethodPackagesDeleteExecutablePkg             = "/api/v1.0/PackagesApi.DeleteExecutablePkg"
	W5MethodPackagesGetPackages2                    = "/api/v1.0/PackagesApi.GetPackages2"
	W5MethodPackagesGetPackageInfo2                 = "/api/v1.0/PackagesApi.GetPackageInfo2"
	W5MethodPackagesUpdateBasesInPackagesAsync      = "/api/v1.0/PackagesApi.UpdateBasesInPackagesAsync"
	W5MethodPackagesCancelUpdateBasesInPackages     = "/api/v1.0/PackagesApi.CancelUpdateBasesInPackages"
	W5MethodPackagesRetranslateToVServerAsync       = "/api/v1.0/PackagesApi.RetranslateToVServerAsync"
	W5MethodPackagesGetMoveRuleInfo                 = "/api/v1.0/PackagesApi.GetMoveRuleInfo"
	W5MethodPackagesGetExecutablePkgFileAsync       = "/api/v1.0/PackagesApi.GetExecutablePkgFileAsync"
	W5MethodPackagesCancelGetExecutablePkgFile      = "/api/v1.0/PackagesApi.CancelGetExecutablePkgFile"
	W5MethodPackagesGetEulaText                     = "/api/v1.0/PackagesApi.GetEulaText"
	W5MethodPackagesAcceptEulas                     = "/api/v1.0/PackagesApi.AcceptEulas"
	W5MethodPackagesResetDefaultServerSettings      = "/api/v1.0/PackagesApi.ResetDefaultServerSpecificSettings"
	W5MethodPackagesAddExtendedSign                 = "/api/v1.0/PackagesApi.AddExtendedSign"
	W5MethodPackagesAddExtendedSignAsync            = "/api/v1.0/PackagesApi.AddExtendedSignAsync"
	W5MethodPackagesGetPackageInfoFromArchive       = "/api/v1.0/PackagesApi.GetPackageInfoFromArchive"
	W5MethodPackagesRecordNewPackage3               = "/api/v1.0/PackagesApi.RecordNewPackage3"
	W5MethodPackagesRecordNewPackage3Async          = "/api/v1.0/PackagesApi.RecordNewPackage3Async"
	W5MethodPackagesGetPackagePlugin                = "/api/v1.0/PackagesApi.GetPackagePlugin"
	W5MethodPackagesUpdateCleanerFileAsync2         = "/api/v1.0/PackagesApi.UpdateCleanerFileAsync2"
	W5MethodPackagesCancelUpdateCleanerFileAsync    = "/api/v1.0/PackagesApi.CancelUpdateCleanerFileAsync"
	W5MethodPackagesGetPackageInfo3                 = "/api/v1.0/PackagesApi.GetPackageInfo3"
	W5MethodPackagesPublishStandaloneIos            = "/api/v1.0/PackagesApi.PublishStandaloneIosPackage"

	// PatchParameters (5)
	W5MethodPatchParametersGetTemplate    = "/api/v1.0/PatchParameters.GetTemplate"
	W5MethodPatchParametersSetValues      = "/api/v1.0/PatchParameters.SetValues"
	W5MethodPatchParametersGetValues      = "/api/v1.0/PatchParameters.GetValues"
	W5MethodPatchParametersSetValuesByPkg = "/api/v1.0/PatchParameters.SetValuesByPkg"
	W5MethodPatchParametersGetValuesByPkg = "/api/v1.0/PatchParameters.GetValuesByPkg"

	// AKPatches (2)
	W5MethodAKPatchesApprovePatch = "/api/v1.0/AKPatches.ApprovePatch"
	W5MethodAKPatchesForbidPatch  = "/api/v1.0/AKPatches.ForbidPatch"

	// IVapmSrvService (1)
	W5MethodIVapmSetProductAutoUpdateState = "/api/v1.0/IVapmSrvService.SetProductAutoUpdateState"

	// TrafficManager (4)
	W5MethodTrafficAddRestriction    = "/api/v1.0/TrafficManager.AddRestriction"
	W5MethodTrafficUpdateRestriction = "/api/v1.0/TrafficManager.UpdateRestriction"
	W5MethodTrafficDeleteRestriction = "/api/v1.0/TrafficManager.DeleteRestriction"
	W5MethodTrafficGetRestrictions   = "/api/v1.0/TrafficManager.GetRestrictions"

	// UaControl (10)
	W5MethodUaGetAssignAutomatically     = "/api/v1.0/UaControl.GetAssignUasAutomatically"
	W5MethodUaSetAssignAutomatically     = "/api/v1.0/UaControl.SetAssignUasAutomatically"
	W5MethodUaGetDefaultRegistrationInfo = "/api/v1.0/UaControl.GetDefaultUpdateAgentRegistrationInfo"
	W5MethodUaRegisterUpdateAgent        = "/api/v1.0/UaControl.RegisterUpdateAgent"
	W5MethodUaModifyUpdateAgent          = "/api/v1.0/UaControl.ModifyUpdateAgent"
	W5MethodUaUnregisterUpdateAgent      = "/api/v1.0/UaControl.UnregisterUpdateAgent"
	W5MethodUaGetUpdateAgentInfo         = "/api/v1.0/UaControl.GetUpdateAgentInfo"
	W5MethodUaGetDisplayInfoForHost      = "/api/v1.0/UaControl.GetUpdateAgentsDisplayInfoForHost"
	W5MethodUaGetUpdateAgentsList        = "/api/v1.0/UaControl.GetUpdateAgentsList"
	W5MethodUaRegisterDmzGateway         = "/api/v1.0/UaControl.RegisterDmzGateway"

	// Updates (4)
	W5MethodUpdatesGetInfo          = "/api/v1.0/Updates.GetUpdatesInfo"
	W5MethodUpdatesGetAvailableInfo = "/api/v1.0/Updates.GetAvailableUpdatesInfo"
	W5MethodUpdatesRemove           = "/api/v1.0/Updates.RemoveUpdates"
	W5MethodUpdatesRemoveCancel     = "/api/v1.0/Updates.RemoveUpdatesCancel"

	// UpdComps (3)
	W5MethodUpdCompsUpdateAsync = "/api/v1.0/UpdComps.UpdateAsync"
	W5MethodUpdCompsAsyncUpdate = "/api/v1.0/UpdComps.AsyncUpdate"
	W5MethodUpdCompsStop        = "/api/v1.0/UpdComps.Stop"

	// VapmControlApi (26)
	W5MethodVapmGetEulasIdsForPatchPrereqs    = "/api/v1.0/VapmControlApi.GetEulasIdsForPatchPrerequisites"
	W5MethodVapmGetSupportedLcidsForPrereqs   = "/api/v1.0/VapmControlApi.GetSupportedLcidsForPatchPrerequisites"
	W5MethodVapmDownloadPatchAsync            = "/api/v1.0/VapmControlApi.DownloadPatchAsync"
	W5MethodVapmCancelDownloadPatch           = "/api/v1.0/VapmControlApi.CancelDownloadPatch"
	W5MethodVapmGetDownloadPatchResult        = "/api/v1.0/VapmControlApi.GetDownloadPatchResult"
	W5MethodVapmGetDownloadPatchDataChunk     = "/api/v1.0/VapmControlApi.GetDownloadPatchDataChunk"
	W5MethodVapmDeleteFilesForUpdates         = "/api/v1.0/VapmControlApi.DeleteFilesForUpdates"
	W5MethodVapmDeleteFilesForAllMicrosoft    = "/api/v1.0/VapmControlApi.DeleteFilesForAllMicrosoftUpdates"
	W5MethodVapmDeleteFilesForAll3rdParty     = "/api/v1.0/VapmControlApi.DeleteFilesForAll3rdPartyUpdates"
	W5MethodVapmDeleteFilesForAllUpdates      = "/api/v1.0/VapmControlApi.DeleteFilesForAllUpdates"
	W5MethodVapmCancelDeleteFilesForUpdates   = "/api/v1.0/VapmControlApi.CancelDeleteFilesForUpdates"
	W5MethodVapmGetAttributesSetVersionNum    = "/api/v1.0/VapmControlApi.GetAttributesSetVersionNum"
	W5MethodVapmInitiateDownload              = "/api/v1.0/VapmControlApi.InitiateDownload"
	W5MethodVapmGetUpdateSupportedLangFilter  = "/api/v1.0/VapmControlApi.GetUpdateSupportedLanguagesFilter"
	W5MethodVapmGetPendingRulesTasks          = "/api/v1.0/VapmControlApi.GetPendingRulesTasks"
	W5MethodVapmChangeApproval                = "/api/v1.0/VapmControlApi.ChangeApproval"
	W5MethodVapmGetEulasIdsForUpdates         = "/api/v1.0/VapmControlApi.GetEulasIdsForUpdates"
	W5MethodVapmGetEulaParams                 = "/api/v1.0/VapmControlApi.GetEulaParams"
	W5MethodVapmGetEulasInfo                  = "/api/v1.0/VapmControlApi.GetEulasInfo"
	W5MethodVapmAcceptEulas                   = "/api/v1.0/VapmControlApi.AcceptEulas"
	W5MethodVapmDeclineEulas                  = "/api/v1.0/VapmControlApi.DeclineEulas"
	W5MethodVapmChangeVulnerabilityIgnorance  = "/api/v1.0/VapmControlApi.ChangeVulnerabilityIgnorance"
	W5MethodVapmSetPackagesToFixVulnerability = "/api/v1.0/VapmControlApi.SetPackagesToFixVulnerability"
	W5MethodVapmGetEulasIdsForVulnPatches     = "/api/v1.0/VapmControlApi.GetEulasIdsForVulnerabilitiesPatches"
	W5MethodVapmGetEulasIdsForVulnPatches2    = "/api/v1.0/VapmControlApi.GetEulasIdsForVulnerabilitiesPatches2"
	W5MethodVapmIsVapmBaseReady               = "/api/v1.0/VapmControlApi.IsVapmBaseReady"

	// InvLicenseProducts (7)
	W5MethodInvLicGetProducts   = "/api/v1.0/InvLicenseProducts.GetLicenseProducts"
	W5MethodInvLicAddProduct    = "/api/v1.0/InvLicenseProducts.AddLicenseProduct"
	W5MethodInvLicUpdateProduct = "/api/v1.0/InvLicenseProducts.UpdateLicenseProduct"
	W5MethodInvLicDeleteProduct = "/api/v1.0/InvLicenseProducts.DeleteLicenseProduct"
	W5MethodInvLicAddKey        = "/api/v1.0/InvLicenseProducts.AddLicenseKey"
	W5MethodInvLicUpdateKey     = "/api/v1.0/InvLicenseProducts.UpdateLicenseKey"
	W5MethodInvLicDeleteKey     = "/api/v1.0/InvLicenseProducts.DeleteLicenseKey"

	// LicenseInfoSync (9)
	W5MethodLicenseInfoSyncSynchronize2          = "/api/v1.0/LicenseInfoSync.SynchronizeLicInfo2"
	W5MethodLicenseInfoSyncTryToUnistallLicense  = "/api/v1.0/LicenseInfoSync.TryToUnistallLicense"
	W5MethodLicenseInfoSyncIsLicForSaasValid2    = "/api/v1.0/LicenseInfoSync.IsLicForSaasValid2"
	W5MethodLicenseInfoSyncTryToInstallSaas2     = "/api/v1.0/LicenseInfoSync.TryToInstallLicForSaas2"
	W5MethodLicenseInfoSyncIsPCloudKey           = "/api/v1.0/LicenseInfoSync.IsPCloudKey"
	W5MethodLicenseInfoSyncIsPCloudKey2          = "/api/v1.0/LicenseInfoSync.IsPCloudKey2"
	W5MethodLicenseInfoSyncAcquireKeysForProduct = "/api/v1.0/LicenseInfoSync.AcquireKeysForProductOnHost"
	W5MethodLicenseInfoSyncAcquireKeys2          = "/api/v1.0/LicenseInfoSync.AcquireKeysForProductOnHost2"
	W5MethodLicenseInfoSyncGetKeyDataForHost     = "/api/v1.0/LicenseInfoSync.GetKeyDataForHost"

	// LicenseKeys (11)
	W5MethodLicenseKeysInstallKey                = "/api/v1.0/LicenseKeys.InstallKey"
	W5MethodLicenseKeysUninstallKey              = "/api/v1.0/LicenseKeys.UninstallKey"
	W5MethodLicenseKeysGetKeyData                = "/api/v1.0/LicenseKeys.GetKeyData"
	W5MethodLicenseKeysEnumKeys                  = "/api/v1.0/LicenseKeys.EnumKeys"
	W5MethodLicenseKeysAcquireKeyHosts           = "/api/v1.0/LicenseKeys.AcquireKeyHosts"
	W5MethodLicenseKeysAcquireKeyUsageStatistics = "/api/v1.0/LicenseKeys.AcquireKeyUsageStatistics"
	W5MethodLicenseKeysCheckIfSaasLicenseIsValid = "/api/v1.0/LicenseKeys.CheckIfSaasLicenseIsValid"
	W5MethodLicenseKeysSaasTryToInstall          = "/api/v1.0/LicenseKeys.SaasTryToInstall"
	W5MethodLicenseKeysSaasTryToUninstall        = "/api/v1.0/LicenseKeys.SaasTryToUninstall"
	W5MethodLicenseKeysAdjustKey                 = "/api/v1.0/LicenseKeys.AdjustKey"
	W5MethodLicenseKeysDownloadKeyFiles          = "/api/v1.0/LicenseKeys.DownloadKeyFiles"

	// LicensePolicy (3)
	W5MethodLicensePolicyIsLimitedMode       = "/api/v1.0/LicensePolicy.IsLimitedMode"
	W5MethodLicensePolicyGetTotalLicenseCnt  = "/api/v1.0/LicensePolicy.GetTotalLicenseCount"
	W5MethodLicensePolicyGetFreeLicenseCount = "/api/v1.0/LicensePolicy.GetFreeLicenseCount"
)

// Attribute keys verified live against KSC Linux 17.0.0.3992.
const (
	AttrUpdatesAvailableList = "KLUpdates"
	AttrUpdateBundleDwlDate  = "KLUPDSRV_BUNDLE_DWL_DATE"
	AttrUpdateBundleID       = "KLUPDSRV_BUNDLE_ID"
	AttrUpdateBundleTypeDesc = "KLUPDSRV_BUNDLE_TYPE_DESCR"

	AttrInvLicProductsArray = "KLINVLIC_LIC_PRODUCTS_ARRAY"

	AttrLicStatActiveHostCount = "KLLICSRV_ST_ACTIVE_HOST_COUNT"
	AttrLicStatHostCount       = "KLLICSRV_ST_HOST_COUNT"
	AttrLicStatIOSMDMDevCount  = "KLLICSRV_ST_IOSMDM_DEV_COUNT"
	AttrLicStatKESMobDevCount  = "KLLICSRV_ST_KESMOB_DEV_COUNT"
	AttrLicStatVServerID       = "KLLICSRV_ST_VSERVER_ID"
	AttrLicStatVServerName     = "KLLICSRV_ST_VSERVER_NAME"

	AttrUaMobileAuthCert = "CgMobileAuthCert"
)

// w5DeliveryMethodPolicies returns transport allowlist policies for all 160 W5
// Delivery methods, ready for registerMethodPolicies() in registry.go.
// 62 replay-safe reads, 98 replay-unsafe mutations/async/handle operations.
func w5DeliveryMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// FileManager (6)
		W5MethodFileManagerSaveFile:          {replayUnsafe: true, ackOnly: true},
		W5MethodFileManagerSetFileAttributes: {replayUnsafe: true, ackOnly: true},
		W5MethodFileManagerDeleteFile:        {replayUnsafe: true, ackOnly: true},
		W5MethodFileManagerGetFiles:          {allowNull: true},
		W5MethodFileManagerGetFileData:       {},
		W5MethodFileManagerGetFileData2:      {},

		// FilesAcceptor (2)
		W5MethodFilesAcceptorInitiateFileUpload: {replayUnsafe: true, rawDecode: true},
		W5MethodFilesAcceptorCancelFileUpload:   {replayUnsafe: true, ackOnly: true},

		// KLEVerControl (4)
		W5MethodKLEVerChangeCreatePackage:           {replayUnsafe: true, ackOnly: true},
		W5MethodKLEVerDownloadDistributiveAsync:     {replayUnsafe: true},
		W5MethodKLEVerCancelDownloadDistributive:    {replayUnsafe: true, ackOnly: true},
		W5MethodKLEVerGetDownloadDistributiveResult: {rawDecode: true},

		// PackagesApi (63)
		W5MethodPackagesIsPackagePublished:              {},
		W5MethodPackagesPublishStandalone:               {replayUnsafe: true},
		W5MethodPackagesPublishStandaloneForRemoteWeb:   {replayUnsafe: true},
		W5MethodPackagesPublishMobileManifest:           {replayUnsafe: true},
		W5MethodPackagesPrePublishMobile:                {replayUnsafe: true},
		W5MethodPackagesPrePublishMobileForRemoteWeb:    {replayUnsafe: true},
		W5MethodPackagesPublishMobile:                   {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesUnpublishMobile:                 {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesCancelRecordNewPackage:          {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesAllowSharedPrerequisitesInstall: {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesResolvePackageLcid:              {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesGetUserAgreements:               {allowNull: true},
		W5MethodPackagesRecordVapmPackageAsync:          {replayUnsafe: true},
		W5MethodPackagesGetPackages:                     {allowNull: true},
		W5MethodPackagesRenamePackage:                   {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesGetIntranetFolderForNewPackage:  {},
		W5MethodPackagesRecordNewPackage:                {replayUnsafe: true},
		W5MethodPackagesRecordNewPackage2:               {replayUnsafe: true},
		W5MethodPackagesRemovePackage:                   {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesGetIntranetFolderForPackage:     {},
		W5MethodPackagesSSRead:                          {},
		W5MethodPackagesSSWrite:                         {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesSSSectionOperation:              {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesSSGetNames:                      {allowNull: true},
		W5MethodPackagesRemovePackage2:                  {replayUnsafe: true, rawDecode: true},
		W5MethodPackagesGetLoginScript:                  {},
		W5MethodPackagesGetLicenseKey:                   {rawDecode: true},
		W5MethodPackagesSetLicenseKey:                   {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesReadPkgCfgFile:                  {},
		W5MethodPackagesWritePkgCfgFile:                 {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesReadKpdFile:                     {},
		W5MethodPackagesGetKpdProfileString:             {},
		W5MethodPackagesWriteKpdProfileString:           {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesGetRebootOptionsEx:              {allowNull: true},
		W5MethodPackagesRecordNewPackageAsync:           {replayUnsafe: true},
		W5MethodPackagesGetPackageInfo:                  {},
		W5MethodPackagesGetIncompatibleAppsInfo:         {allowNull: true},
		W5MethodPackagesSetRemoveIncompatibleApps:       {replayUnsafe: true},
		W5MethodPackagesCreateExecutablePkgAsync:        {replayUnsafe: true},
		W5MethodPackagesCancelCreateExecutablePkg:       {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesGetExecutablePackages:           {allowNull: true},
		W5MethodPackagesDeleteExecutablePkg:             {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesGetPackages2:                    {allowNull: true},
		W5MethodPackagesGetPackageInfo2:                 {},
		W5MethodPackagesUpdateBasesInPackagesAsync:      {replayUnsafe: true},
		W5MethodPackagesCancelUpdateBasesInPackages:     {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesRetranslateToVServerAsync:       {replayUnsafe: true},
		W5MethodPackagesGetMoveRuleInfo:                 {allowNull: true},
		W5MethodPackagesGetExecutablePkgFileAsync:       {replayUnsafe: true},
		W5MethodPackagesCancelGetExecutablePkgFile:      {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesGetEulaText:                     {rawDecode: true},
		W5MethodPackagesAcceptEulas:                     {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesResetDefaultServerSettings:      {replayUnsafe: true},
		W5MethodPackagesAddExtendedSign:                 {replayUnsafe: true},
		W5MethodPackagesAddExtendedSignAsync:            {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesGetPackageInfoFromArchive:       {allowNull: true},
		W5MethodPackagesRecordNewPackage3:               {replayUnsafe: true},
		W5MethodPackagesRecordNewPackage3Async:          {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesGetPackagePlugin:                {allowNull: true},
		W5MethodPackagesUpdateCleanerFileAsync2:         {replayUnsafe: true},
		W5MethodPackagesCancelUpdateCleanerFileAsync:    {replayUnsafe: true, ackOnly: true},
		W5MethodPackagesGetPackageInfo3:                 {},
		W5MethodPackagesPublishStandaloneIos:            {replayUnsafe: true},

		// PatchParameters (5)
		W5MethodPatchParametersGetTemplate:    {allowNull: true},
		W5MethodPatchParametersSetValues:      {replayUnsafe: true, ackOnly: true},
		W5MethodPatchParametersGetValues:      {allowNull: true},
		W5MethodPatchParametersSetValuesByPkg: {replayUnsafe: true, ackOnly: true},
		W5MethodPatchParametersGetValuesByPkg: {allowNull: true},

		// AKPatches (2)
		W5MethodAKPatchesApprovePatch: {replayUnsafe: true},
		W5MethodAKPatchesForbidPatch:  {replayUnsafe: true},

		// IVapmSrvService (1)
		W5MethodIVapmSetProductAutoUpdateState: {replayUnsafe: true, ackOnly: true},

		// TrafficManager (4)
		W5MethodTrafficAddRestriction:    {replayUnsafe: true},
		W5MethodTrafficUpdateRestriction: {replayUnsafe: true},
		W5MethodTrafficDeleteRestriction: {replayUnsafe: true, ackOnly: true},
		W5MethodTrafficGetRestrictions:   {rawDecode: true},

		// UaControl (10)
		W5MethodUaGetAssignAutomatically:     {},
		W5MethodUaSetAssignAutomatically:     {replayUnsafe: true, ackOnly: true},
		W5MethodUaGetDefaultRegistrationInfo: {rawDecode: true},
		W5MethodUaRegisterUpdateAgent:        {replayUnsafe: true, ackOnly: true},
		W5MethodUaModifyUpdateAgent:          {replayUnsafe: true, ackOnly: true},
		W5MethodUaUnregisterUpdateAgent:      {replayUnsafe: true, ackOnly: true},
		W5MethodUaGetUpdateAgentInfo:         {rawDecode: true},
		W5MethodUaGetDisplayInfoForHost:      {rawDecode: true},
		W5MethodUaGetUpdateAgentsList:        {rawDecode: true},
		W5MethodUaRegisterDmzGateway:         {replayUnsafe: true, ackOnly: true},

		// Updates (4)
		W5MethodUpdatesGetInfo:          {allowNull: true},
		W5MethodUpdatesGetAvailableInfo: {rawDecode: true},
		W5MethodUpdatesRemove:           {replayUnsafe: true},
		W5MethodUpdatesRemoveCancel:     {replayUnsafe: true, ackOnly: true},

		// UpdComps (3)
		W5MethodUpdCompsUpdateAsync: {replayUnsafe: true, ackOnly: true},
		W5MethodUpdCompsAsyncUpdate: {replayUnsafe: true},
		W5MethodUpdCompsStop:        {replayUnsafe: true, ackOnly: true},

		// VapmControlApi (26)
		W5MethodVapmGetEulasIdsForPatchPrereqs:    {rawDecode: true},
		W5MethodVapmGetSupportedLcidsForPrereqs:   {rawDecode: true},
		W5MethodVapmDownloadPatchAsync:            {replayUnsafe: true, ackOnly: true},
		W5MethodVapmCancelDownloadPatch:           {replayUnsafe: true, ackOnly: true},
		W5MethodVapmGetDownloadPatchResult:        {rawDecode: true},
		W5MethodVapmGetDownloadPatchDataChunk:     {rawDecode: true},
		W5MethodVapmDeleteFilesForUpdates:         {replayUnsafe: true, ackOnly: true},
		W5MethodVapmDeleteFilesForAllMicrosoft:    {replayUnsafe: true, ackOnly: true},
		W5MethodVapmDeleteFilesForAll3rdParty:     {replayUnsafe: true, ackOnly: true},
		W5MethodVapmDeleteFilesForAllUpdates:      {replayUnsafe: true, ackOnly: true},
		W5MethodVapmCancelDeleteFilesForUpdates:   {replayUnsafe: true, ackOnly: true},
		W5MethodVapmGetAttributesSetVersionNum:    {},
		W5MethodVapmInitiateDownload:              {replayUnsafe: true, ackOnly: true},
		W5MethodVapmGetUpdateSupportedLangFilter:  {rawDecode: true},
		W5MethodVapmGetPendingRulesTasks:          {rawDecode: true},
		W5MethodVapmChangeApproval:                {replayUnsafe: true, ackOnly: true},
		W5MethodVapmGetEulasIdsForUpdates:         {rawDecode: true},
		W5MethodVapmGetEulaParams:                 {rawDecode: true},
		W5MethodVapmGetEulasInfo:                  {rawDecode: true},
		W5MethodVapmAcceptEulas:                   {replayUnsafe: true, ackOnly: true},
		W5MethodVapmDeclineEulas:                  {replayUnsafe: true, ackOnly: true},
		W5MethodVapmChangeVulnerabilityIgnorance:  {replayUnsafe: true, ackOnly: true},
		W5MethodVapmSetPackagesToFixVulnerability: {replayUnsafe: true, ackOnly: true},
		W5MethodVapmGetEulasIdsForVulnPatches:     {allowNull: true},
		W5MethodVapmGetEulasIdsForVulnPatches2:    {allowNull: true},
		W5MethodVapmIsVapmBaseReady:               {},

		// InvLicenseProducts (7)
		W5MethodInvLicGetProducts:   {allowNull: true},
		W5MethodInvLicAddProduct:    {replayUnsafe: true},
		W5MethodInvLicUpdateProduct: {replayUnsafe: true, ackOnly: true},
		W5MethodInvLicDeleteProduct: {replayUnsafe: true, ackOnly: true},
		W5MethodInvLicAddKey:        {replayUnsafe: true},
		W5MethodInvLicUpdateKey:     {replayUnsafe: true, ackOnly: true},
		W5MethodInvLicDeleteKey:     {replayUnsafe: true, ackOnly: true},

		// LicenseInfoSync (9)
		W5MethodLicenseInfoSyncSynchronize2:          {replayUnsafe: true},
		W5MethodLicenseInfoSyncTryToUnistallLicense:  {replayUnsafe: true, ackOnly: true},
		W5MethodLicenseInfoSyncIsLicForSaasValid2:    {replayUnsafe: true, ackOnly: true},
		W5MethodLicenseInfoSyncTryToInstallSaas2:     {replayUnsafe: true, ackOnly: true},
		W5MethodLicenseInfoSyncIsPCloudKey:           {},
		W5MethodLicenseInfoSyncIsPCloudKey2:          {},
		W5MethodLicenseInfoSyncAcquireKeysForProduct: {rawDecode: true},
		W5MethodLicenseInfoSyncAcquireKeys2:          {allowNull: true},
		W5MethodLicenseInfoSyncGetKeyDataForHost:     {allowNull: true},

		// LicenseKeys (11)
		W5MethodLicenseKeysInstallKey:                {replayUnsafe: true},
		W5MethodLicenseKeysUninstallKey:              {replayUnsafe: true, ackOnly: true},
		W5MethodLicenseKeysGetKeyData:                {allowNull: true},
		W5MethodLicenseKeysEnumKeys:                  {replayUnsafe: true, rawDecode: true},
		W5MethodLicenseKeysAcquireKeyHosts:           {replayUnsafe: true, rawDecode: true},
		W5MethodLicenseKeysAcquireKeyUsageStatistics: {allowNull: true},
		W5MethodLicenseKeysCheckIfSaasLicenseIsValid: {replayUnsafe: true, ackOnly: true},
		W5MethodLicenseKeysSaasTryToInstall:          {replayUnsafe: true, ackOnly: true},
		W5MethodLicenseKeysSaasTryToUninstall:        {replayUnsafe: true, ackOnly: true},
		W5MethodLicenseKeysAdjustKey:                 {replayUnsafe: true, ackOnly: true},
		W5MethodLicenseKeysDownloadKeyFiles:          {replayUnsafe: true, allowNull: true},

		// LicensePolicy (3)
		W5MethodLicensePolicyIsLimitedMode:       {},
		W5MethodLicensePolicyGetTotalLicenseCnt:  {},
		W5MethodLicensePolicyGetFreeLicenseCount: {},
	}
}

// --- Live error classification helpers ---

// IsW5PackageNotFound reports whether err represents a missing installation
// package (custom module KLPKG 1342 or KLSTD 1186 on GetPackageInfo/2).
func IsW5PackageNotFound(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	if te.PxgError.Module == "KLPKG" && te.PxgError.Code == 1342 {
		return true
	}
	if te.PxgError.Module == "KLSTD" && te.PxgError.Code == 1186 {
		switch te.Method {
		case W5MethodPackagesGetPackageInfo, W5MethodPackagesGetPackageInfo2:
			return true
		}
	}
	return false
}

// IsW5PatchNotFound reports whether err is the live VAPM 2653 patch-not-found error.
func IsW5PatchNotFound(err error) bool {
	var te *TransportError
	return errors.As(err, &te) && te.PxgError != nil && te.PxgError.Module == "VAPM" && te.PxgError.Code == 2653
}

// IsW5UpdateAgentBadParams reports whether err is the live FT 1682 error returned
// by UaControl.GetUpdateAgentInfo for an unknown host ID.
func IsW5UpdateAgentBadParams(err error) bool {
	var te *TransportError
	return errors.As(err, &te) && te.PxgError != nil && te.PxgError.Module == "FT" && te.PxgError.Code == 1682
}

// IsW5PackageInfo3Unimplemented reports the live KSC 17.0.0.3992 behavior where
// PackagesApi.GetPackageInfo3 passes Limits.IsMethodPresent yet returns KLSTD 1194.
func IsW5PackageInfo3Unimplemented(err error) bool {
	var te *TransportError
	return errors.As(err, &te) && te.Method == W5MethodPackagesGetPackageInfo3 && te.IsUnsupportedMethod()
}

// --- Shared internal helpers ---

func w5RequireNonEmpty(field, v string) error {
	if strings.TrimSpace(v) == "" {
		return fmt.Errorf("kscapi: w5 %s must not be empty", field)
	}
	return nil
}

func w5RequirePositive(field string, v int64) error {
	if v <= 0 {
		return fmt.Errorf("kscapi: w5 %s must be positive", field)
	}
	return nil
}

func w5DecodeRawObject(body []byte) (map[string]jsontext.Value, error) {
	var obj map[string]jsontext.Value
	if err := json.Unmarshal(body, &obj); err != nil || obj == nil {
		return nil, ErrMalformedResponse
	}
	if rawErr, hasErr := obj["PxgError"]; hasErr && len(rawErr) != 0 && rawErr.Kind() != 'n' {
		var native *PxgError
		if err := json.Unmarshal(rawErr, &native); err != nil || native == nil {
			return nil, ErrMalformedResponse
		}
		return nil, &TransportError{Phase: "native", PxgError: native}
	}
	return obj, nil
}

func w5DecodeParamsMap(raw jsontext.Value) (map[string]jsontext.Value, error) {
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
	// Unwrap {"type":"params","value":{...}} when present.
	if tRaw, hasType := m["type"]; hasType {
		if vRaw, hasVal := m["value"]; hasVal && len(m) == 2 {
			var typ string
			if err := json.Unmarshal(tRaw, &typ); err == nil && typ == "params" {
				if vRaw.Kind() != '{' {
					return nil, ErrMalformedResponse
				}
				var inner map[string]jsontext.Value
				if err := json.Unmarshal(vRaw, &inner); err != nil {
					return nil, ErrMalformedResponse
				}
				return inner, nil
			}
		}
	}
	return m, nil
}

func w5DecodeParamsSlice(raw jsontext.Value) ([]map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var items []jsontext.Value
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]map[string]jsontext.Value, 0, len(items))
	for _, it := range items {
		m, err := w5DecodeParamsMap(it)
		if err != nil {
			return nil, err
		}
		if m == nil {
			return nil, ErrMalformedResponse
		}
		out = append(out, m)
	}
	return out, nil
}

func w5OptString(raw jsontext.Value) (string, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return "", false, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", false, ErrMalformedResponse
	}
	return s, true, nil
}

func w5OptBool(raw jsontext.Value) (bool, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return false, false, nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return false, false, ErrMalformedResponse
	}
	return b, true, nil
}

func w5OptInt64(raw jsontext.Value) (int64, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return 0, false, nil
	}
	v, present, _, err := DecodePxgInt64(raw)
	return v, present, err
}

func w5OptUint32(raw jsontext.Value) (uint32, bool, error) {
	v, ok, err := w5OptInt64(raw)
	if err != nil || !ok {
		return 0, ok, err
	}
	if v < 0 || v > math.MaxUint32 {
		return 0, false, ErrMalformedResponse
	}
	return uint32(v), true, nil
}

func w5OptStringSlice(raw jsontext.Value) ([]string, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

func w5OptInt64Slice(raw jsontext.Value) ([]int64, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var items []jsontext.Value
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]int64, 0, len(items))
	for _, it := range items {
		v, ok, err := w5OptInt64(it)
		if err != nil || !ok {
			return nil, ErrMalformedResponse
		}
		out = append(out, v)
	}
	return out, nil
}

func w5OptDateTime(raw jsontext.Value) (time.Time, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return time.Time{}, false, nil
	}
	if raw.Kind() == '{' {
		var wrapped struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "datetime" {
			return time.Time{}, false, ErrMalformedResponse
		}
		t, err := time.Parse(time.RFC3339, wrapped.Value)
		if err != nil {
			return time.Time{}, false, ErrMalformedResponse
		}
		return t, true, nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return time.Time{}, false, ErrMalformedResponse
	}
	if s == "" {
		return time.Time{}, false, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, false, ErrMalformedResponse
	}
	return t, true, nil
}

func w5EncodeBinary(data []byte) map[string]string {
	return map[string]string{
		"type":  "binary",
		"value": base64.StdEncoding.EncodeToString(data),
	}
}

func w5DecodeBinary(raw jsontext.Value) ([]byte, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	var encoded string
	if raw.Kind() == '{' {
		var wrapped struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "binary" {
			return nil, ErrMalformedResponse
		}
		encoded = wrapped.Value
	} else {
		if err := json.Unmarshal(raw, &encoded); err != nil {
			return nil, ErrMalformedResponse
		}
	}
	if encoded == "" {
		return []byte{}, nil
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, ErrMalformedResponse
	}
	return decoded, nil
}

func w5EnsureMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func w5EnsureStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

func w5EnsureInt64s(in []int64) []int64 {
	if in == nil {
		return []int64{}
	}
	return in
}

// w5RedactSensitive removes known secret/certificate fields from a decoded
// params map before returning it to callers or logs.
func w5RedactSensitive(m map[string]jsontext.Value) map[string]jsontext.Value {
	if m == nil {
		return nil
	}
	out := make(map[string]jsontext.Value, len(m))
	for k, v := range m {
		kl := strings.ToLower(k)
		if strings.Contains(kl, "password") || strings.Contains(kl, "secret") ||
			strings.Contains(kl, "token") || strings.Contains(kl, "cert") ||
			strings.Contains(kl, "activationcode") {
			continue
		}
		out[k] = v
	}
	return out
}

// --- FileManager (6) ---

func BuildFileManagerSaveFileRequest(fileID, tempFileID string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	if err := w5RequireNonEmpty("wstrTempFileId", tempFileID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrFileId": fileID, "wstrTempFileId": tempFileID}, nil
}

func BuildFileManagerSetAttributesRequest(fileID string, params map[string]any) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrFileId": fileID, "pParams": w5EnsureMap(params)}, nil
}

func BuildFileManagerDeleteFileRequest(fileID string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrFileId": fileID}, nil
}

func BuildFileManagerGetFileDataRequest(fileID string, offset, size int) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	if offset < 0 || size <= 0 {
		return nil, errors.New("kscapi: w5 FileManager.GetFileData requires offset >= 0 and size > 0")
	}
	return map[string]any{"wstrFileId": fileID, "lBuffOffset": offset, "lBuffSize": size}, nil
}

func BuildFileManagerGetFileData2Request(fileID string, offset, size int64) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	if offset < 0 || size <= 0 {
		return nil, errors.New("kscapi: w5 FileManager.GetFileData2 requires offset >= 0 and size > 0")
	}
	return map[string]any{"wstrFileId": fileID, "llBuffOffset": offset, "llBuffSize": size}, nil
}

func DecodeFileManagerFiles(env Envelope) ([]map[string]jsontext.Value, error) {
	return w5DecodeParamsSlice(env.PxgRetVal)
}

func DecodeBinaryRetVal(env Envelope) ([]byte, error) {
	return w5DecodeBinary(env.PxgRetVal)
}

// --- FilesAcceptor (2) ---

type InitiateFileUploadResponse struct {
	FileID    string
	UploadURL string
}

func BuildInitiateFileUploadRequest(isArchive bool, fileSize uint64) (map[string]any, error) {
	if fileSize == 0 {
		return nil, errors.New("kscapi: w5 FilesAcceptor.InitiateFileUpload requires fileSize > 0")
	}
	return map[string]any{"bIsArchive": isArchive, "qwFileSize": fileSize}, nil
}

func DecodeInitiateFileUploadResponse(body []byte) (InitiateFileUploadResponse, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return InitiateFileUploadResponse{}, err
	}
	fileID, okID, err := w5OptString(obj["wstrFileId"])
	if err != nil || !okID || fileID == "" {
		return InitiateFileUploadResponse{}, ErrMalformedResponse
	}
	url, okURL, err := w5OptString(obj["wstrUploadURL"])
	if err != nil || !okURL || url == "" {
		return InitiateFileUploadResponse{}, ErrMalformedResponse
	}
	return InitiateFileUploadResponse{FileID: fileID, UploadURL: url}, nil
}

func BuildCancelFileUploadRequest(fileID string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrFileId": fileID}, nil
}

// --- KLEVerControl (4) ---

func BuildChangeCreatePackageRequest(toCreate, notToCreate []int64, params map[string]any) map[string]any {
	return map[string]any{
		"vecDistribLocIdsToCreate":    w5EnsureInt64s(toCreate),
		"vecDistribLocIdsNotToCreate": w5EnsureInt64s(notToCreate),
		"parParams":                   w5EnsureMap(params),
	}
}

func BuildDownloadDistributiveAsyncRequest(distribLocID int, extendedSettings map[string]any) (map[string]any, error) {
	if distribLocID <= 0 {
		return nil, errors.New("kscapi: w5 lDistribLocId must be positive")
	}
	return map[string]any{
		"lDistribLocId":     distribLocID,
		"pExtendedSettings": w5EnsureMap(extendedSettings),
	}, nil
}

func BuildCancelDownloadDistributiveRequest(requestID string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrRequestId": requestID}, nil
}

func DecodeDownloadDistributiveResult(body []byte) (string, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return "", err
	}
	path, _, err := w5OptString(obj["wstrDownloadPath"])
	if err != nil {
		return "", ErrMalformedResponse
	}
	return path, nil
}

// --- PackagesApi (63) ---

type RemovePackage2Result struct {
	Removed        bool
	DependentTasks []jsontext.Value
}

// PackageLicenseKeyResult holds package license file metadata. Raw key bytes
// are omitted from String() to prevent accidental secret logging.
type PackageLicenseKeyResult struct {
	FileName string
	KeyBytes []byte
}

func (r PackageLicenseKeyResult) String() string {
	return fmt.Sprintf("PackageLicenseKeyResult{FileName:%q, KeyBytes:<redacted len=%d>}", r.FileName, len(r.KeyBytes))
}

func BuildPackageIDRequest(packageID int64) (map[string]any, error) {
	if err := w5RequirePositive("nPackageId", packageID); err != nil {
		return nil, err
	}
	return map[string]any{"nPackageId": packageID}, nil
}

func BuildPkgExecIDRequest(pkgExecID int64) (map[string]any, error) {
	if err := w5RequirePositive("nPkgExecId", pkgExecID); err != nil {
		return nil, err
	}
	return map[string]any{"nPkgExecId": pkgExecID}, nil
}

func BuildPublishStandaloneRequest(publish bool, pkgExecID int64) (map[string]any, error) {
	if err := w5RequirePositive("nPkgExecId", pkgExecID); err != nil {
		return nil, err
	}
	return map[string]any{"bPublish": publish, "nPkgExecId": pkgExecID}, nil
}

func BuildPublishStandaloneRemoteRequest(publish bool, pkgExecID int64, webSrvHostID string) (map[string]any, error) {
	if err := w5RequirePositive("nPkgExecId", pkgExecID); err != nil {
		return nil, err
	}
	if err := w5RequireNonEmpty("szwWebSrvHostId", webSrvHostID); err != nil {
		return nil, err
	}
	return map[string]any{"bPublish": publish, "nPkgExecId": pkgExecID, "szwWebSrvHostId": webSrvHostID}, nil
}

func BuildRenamePackageRequest(packageID int64, newName string) (map[string]any, error) {
	if err := w5RequirePositive("nPackageId", packageID); err != nil {
		return nil, err
	}
	if err := w5RequireNonEmpty("wstrNewPackageName", newName); err != nil {
		return nil, err
	}
	return map[string]any{"nPackageId": packageID, "wstrNewPackageName": newName}, nil
}

func BuildIntranetFolderForNewPackageRequest(productName, productVersion string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrProductName", productName); err != nil {
		return nil, err
	}
	if err := w5RequireNonEmpty("wstrProductVersion", productVersion); err != nil {
		return nil, err
	}
	return map[string]any{"wstrProductName": productName, "wstrProductVersion": productVersion}, nil
}

func BuildRecordNewPackage2Request(pkgName, fileID, folder, prodName, prodVer, dispName, dispVer string) (map[string]any, error) {
	for k, v := range map[string]string{
		"wstrPackageName": pkgName,
		"wstrFileId":      fileID,
		"wstrProductName": prodName,
	} {
		if err := w5RequireNonEmpty(k, v); err != nil {
			return nil, err
		}
	}
	return map[string]any{
		"wstrPackageName":         pkgName,
		"wstrFileId":              fileID,
		"wstrFolder":              folder,
		"wstrProductName":         prodName,
		"wstrProductVersion":      prodVer,
		"wstrProductDisplName":    dispName,
		"wstrProductDisplVersion": dispVer,
	}, nil
}

func BuildRecordNewPackage3Request(fileID string, options map[string]any) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrFileId": fileID, "pOptions": w5EnsureMap(options)}, nil
}

func BuildPackageSSReadRequest(storageDescr, name, version, section string, timeoutMsec int) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrStorageDescr", storageDescr); err != nil {
		return nil, err
	}
	if timeoutMsec < 0 {
		return nil, errors.New("kscapi: w5 nTimeoutMsec must be >= 0")
	}
	return map[string]any{
		"wstrStorageDescr": storageDescr,
		"wstrName":         name,
		"wstrVersion":      version,
		"wstrSection":      section,
		"nTimeoutMsec":     timeoutMsec,
	}, nil
}

func BuildPackageSSWriteRequest(storageDescr, name, version, section string, data map[string]any, timeoutMsec, opType int) (map[string]any, error) {
	req, err := BuildPackageSSReadRequest(storageDescr, name, version, section, timeoutMsec)
	if err != nil {
		return nil, err
	}
	req["pData"] = w5EnsureMap(data)
	req["nOperationType"] = opType
	return req, nil
}

func BuildPackageSetLicenseKeyRequest(packageID int64, keyFileName string, data []byte, removeExisting bool) (map[string]any, error) {
	if err := w5RequirePositive("nPackageId", packageID); err != nil {
		return nil, err
	}
	return map[string]any{
		"nPackageId":      packageID,
		"wstrKeyFileName": keyFileName,
		"pData":           w5EncodeBinary(data),
		"bRemoveExisting": removeExisting,
	}, nil
}

func BuildPackageEulaRequest(eulaID int64) (map[string]any, error) {
	if err := w5RequirePositive("nEulaId", eulaID); err != nil {
		return nil, err
	}
	return map[string]any{"nEulaId": eulaID}, nil
}

func BuildAcceptEulasRequest(eulaIDs []int64) (map[string]any, error) {
	if len(eulaIDs) == 0 {
		return nil, errors.New("kscapi: w5 vecEulaIDs must not be empty")
	}
	return map[string]any{"vecEulaIDs": eulaIDs}, nil
}

func BuildPackageMoveRuleInfoRequest(ruleID int64) (map[string]any, error) {
	if err := w5RequirePositive("nRuleId", ruleID); err != nil {
		return nil, err
	}
	return map[string]any{"nRuleId": ruleID}, nil
}

// DecodePackagesList handles both GetPackages (null when empty) and GetPackages2 ([] when empty).
func DecodePackagesList(env Envelope) ([]map[string]jsontext.Value, error) {
	return w5DecodeParamsSlice(env.PxgRetVal)
}

func DecodePackageParams(env Envelope) (map[string]jsontext.Value, error) {
	return w5DecodeParamsMap(env.PxgRetVal)
}

func DecodeRemovePackage2Response(body []byte) (RemovePackage2Result, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return RemovePackage2Result{}, err
	}
	res, _, err := w5OptBool(obj["bResult"])
	if err != nil {
		return RemovePackage2Result{}, ErrMalformedResponse
	}
	var tasks []jsontext.Value
	if rawTasks := obj["pTasks"]; len(rawTasks) != 0 && rawTasks.Kind() != 'n' {
		if rawTasks.Kind() != '[' {
			return RemovePackage2Result{}, ErrMalformedResponse
		}
		if err := json.Unmarshal(rawTasks, &tasks); err != nil {
			return RemovePackage2Result{}, ErrMalformedResponse
		}
	}
	return RemovePackage2Result{Removed: res, DependentTasks: tasks}, nil
}

func DecodePackageLicenseKeyResponse(body []byte) (PackageLicenseKeyResult, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return PackageLicenseKeyResult{}, err
	}
	name, _, err := w5OptString(obj["wstrKeyFileName"])
	if err != nil {
		return PackageLicenseKeyResult{}, ErrMalformedResponse
	}
	data, err := w5DecodeBinary(obj["pMemoryChunk"])
	if err != nil {
		return PackageLicenseKeyResult{}, err
	}
	return PackageLicenseKeyResult{FileName: name, KeyBytes: data}, nil
}

func DecodeGetEulaTextResponse(body []byte) (string, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return "", err
	}
	text, _, err := w5OptString(obj["wstrEulaText"])
	if err != nil {
		return "", ErrMalformedResponse
	}
	return text, nil
}

func DecodeW5BoolRetVal(env Envelope) (bool, error) {
	v, ok, err := w5OptBool(env.PxgRetVal)
	if err != nil || !ok {
		return false, ErrMalformedResponse
	}
	return v, nil
}

func DecodeW5StringRetVal(env Envelope) (string, error) {
	v, ok, err := w5OptString(env.PxgRetVal)
	if err != nil || !ok {
		return "", ErrMalformedResponse
	}
	return v, nil
}

func DecodeW5Int64RetVal(env Envelope) (int64, error) {
	v, ok, err := w5OptInt64(env.PxgRetVal)
	if err != nil || !ok {
		return 0, ErrMalformedResponse
	}
	return v, nil
}

func DecodeW5Uint32RetVal(env Envelope) (uint32, error) {
	v, ok, err := w5OptUint32(env.PxgRetVal)
	if err != nil || !ok {
		return 0, ErrMalformedResponse
	}
	return v, nil
}

// --- PatchParameters (5) ---

func BuildPatchParametersKeyRequest(patchID int64, locID int) (map[string]any, error) {
	if err := w5RequirePositive("patchID", patchID); err != nil {
		return nil, err
	}
	if locID <= 0 {
		return nil, errors.New("kscapi: w5 locID must be positive")
	}
	return map[string]any{"patchID": patchID, "locID": locID}, nil
}

func BuildPatchParametersSetValuesRequest(patchID int64, locID int, values map[string]any) (map[string]any, error) {
	req, err := BuildPatchParametersKeyRequest(patchID, locID)
	if err != nil {
		return nil, err
	}
	req["parsValues"] = w5EnsureMap(values)
	return req, nil
}

// BuildPatchParametersByPkgRequest emits lowercase "packageId". Live KSC 17.0.0.3992
// rejects "packageID" with KLSTD 1187 (Bad parameter "packageID").
func BuildPatchParametersByPkgRequest(packageID int64) (map[string]any, error) {
	if err := w5RequirePositive("packageId", packageID); err != nil {
		return nil, err
	}
	return map[string]any{"packageId": packageID}, nil
}

func BuildPatchParametersSetValuesByPkgRequest(packageID int64, values map[string]any) (map[string]any, error) {
	req, err := BuildPatchParametersByPkgRequest(packageID)
	if err != nil {
		return nil, err
	}
	req["parsValues"] = w5EnsureMap(values)
	return req, nil
}

// --- AKPatches (2) & IVapmSrvService (1) ---

func BuildAKPatchDecisionRequest(patchID string, options map[string]any) (map[string]any, error) {
	if err := w5RequireNonEmpty("szwPatchId", patchID); err != nil {
		return nil, err
	}
	return map[string]any{"szwPatchId": patchID, "parOptions": w5EnsureMap(options)}, nil
}

func BuildSetProductAutoUpdateStateRequest(product map[string]any) (map[string]any, error) {
	if len(product) == 0 {
		return nil, errors.New("kscapi: w5 parProd must not be empty")
	}
	return map[string]any{"parProd": product}, nil
}

// --- TrafficManager (4) ---

func BuildTrafficAddRestrictionRequest(restriction map[string]any) (map[string]any, error) {
	if len(restriction) == 0 {
		return nil, errors.New("kscapi: w5 pRestriction must not be empty")
	}
	return map[string]any{"pRestriction": restriction}, nil
}

func BuildTrafficUpdateRestrictionRequest(restrictionID int64, restriction map[string]any) (map[string]any, error) {
	if err := w5RequirePositive("nRestrictionId", restrictionID); err != nil {
		return nil, err
	}
	if len(restriction) == 0 {
		return nil, errors.New("kscapi: w5 pRestriction must not be empty")
	}
	return map[string]any{"nRestrictionId": restrictionID, "pRestriction": restriction}, nil
}

func BuildTrafficDeleteRestrictionRequest(restrictionID int64) (map[string]any, error) {
	if err := w5RequirePositive("nRestrictionId", restrictionID); err != nil {
		return nil, err
	}
	return map[string]any{"nRestrictionId": restrictionID}, nil
}

func DecodeTrafficRestrictions(body []byte) ([]map[string]jsontext.Value, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	return w5DecodeParamsSlice(obj["pRestrictions"])
}

// --- UaControl (10) ---

// BuildSetAssignUasAutomaticallyRequest always emits explicit bEnabled.
// Live KSC 17.0.0.3992 silently coerces an omitted bEnabled to false!
func BuildSetAssignUasAutomaticallyRequest(enabled bool) map[string]any {
	return map[string]any{"bEnabled": enabled}
}

func BuildUaHostIDRequest(uaHostID string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrUaHostId", uaHostID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrUaHostId": uaHostID}, nil
}

func BuildUaDisplayInfoForHostRequest(hostID string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrHostId", hostID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrHostId": hostID}, nil
}

func BuildRegisterUpdateAgentRequest(info map[string]any) (map[string]any, error) {
	if len(info) == 0 {
		return nil, errors.New("kscapi: w5 pUaInfo must not be empty")
	}
	return map[string]any{"pUaInfo": info}, nil
}

func BuildRegisterDmzGatewayRequest(info map[string]any) (map[string]any, error) {
	if len(info) == 0 {
		return nil, errors.New("kscapi: w5 pCgInfo must not be empty")
	}
	return map[string]any{"pCgInfo": info}, nil
}

// DecodeUaInfoOut decodes pUaInfo from GetDefaultUpdateAgentRegistrationInfo or
// GetUpdateAgentInfo and strips CgMobileAuthCert / secret fields.
func DecodeUaInfoOut(body []byte) (map[string]jsontext.Value, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	info, err := w5DecodeParamsMap(obj["pUaInfo"])
	if err != nil {
		return nil, err
	}
	return w5RedactSensitive(info), nil
}

func DecodeUaDisplayInfoForHost(body []byte) ([]map[string]jsontext.Value, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	return w5DecodeParamsSlice(obj["pUaInfo"])
}

func DecodeUaList(body []byte) ([]map[string]jsontext.Value, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	items, err := w5DecodeParamsSlice(obj["pUasArr"])
	if err != nil {
		return nil, err
	}
	out := make([]map[string]jsontext.Value, 0, len(items))
	for _, it := range items {
		out = append(out, w5RedactSensitive(it))
	}
	return out, nil
}

// --- Updates (4) ---

type UpdateBundleInfo struct {
	ChangeStatus    string
	CompID          string
	Component       string
	ComponentList   []string
	Date            time.Time
	HasDate         bool
	FileName        string
	Index           string
	DownloadDate    time.Time
	HasDownloadDate bool
	BundleID        string
	BundleTypeDescr string
	RelativeSrvPath string
	Size            int64
	HasSize         bool
	Type            string
}

type AvailableUpdateComponent struct {
	AppID      string
	AppSuperID string
	CompID     string
	Descr      string
	Name       string
}

func BuildGetUpdatesInfoRequest(filter []any) map[string]any {
	if filter == nil {
		filter = []any{}
	}
	return map[string]any{"pFilter": filter}
}

func BuildGetAvailableUpdatesInfoRequest(localization string) (map[string]any, error) {
	if err := w5RequireNonEmpty("strLocalization", localization); err != nil {
		return nil, err
	}
	return map[string]any{"strLocalization": localization}, nil
}

func BuildRemoveUpdatesCancelRequest(requestID string) (map[string]any, error) {
	if err := w5RequireNonEmpty("strRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"strRequestId": requestID}, nil
}

func DecodeUpdatesInfo(env Envelope) ([]UpdateBundleInfo, error) {
	items, err := w5DecodeParamsSlice(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]UpdateBundleInfo, 0, len(items))
	for _, m := range items {
		var u UpdateBundleInfo
		if u.ChangeStatus, _, err = w5OptString(m["ChangeStatus"]); err != nil {
			return nil, err
		}
		if u.CompID, _, err = w5OptString(m["CompId"]); err != nil {
			return nil, err
		}
		if u.Component, _, err = w5OptString(m["Component"]); err != nil {
			return nil, err
		}
		if u.ComponentList, err = w5OptStringSlice(m["ComponentList"]); err != nil {
			return nil, err
		}
		if u.Date, u.HasDate, err = w5OptDateTime(m["Date"]); err != nil {
			return nil, err
		}
		if u.FileName, _, err = w5OptString(m["FileName"]); err != nil {
			return nil, err
		}
		if u.Index, _, err = w5OptString(m["Index"]); err != nil {
			return nil, err
		}
		if u.DownloadDate, u.HasDownloadDate, err = w5OptDateTime(m[AttrUpdateBundleDwlDate]); err != nil {
			return nil, err
		}
		if u.BundleID, _, err = w5OptString(m[AttrUpdateBundleID]); err != nil {
			return nil, err
		}
		if u.BundleTypeDescr, _, err = w5OptString(m[AttrUpdateBundleTypeDesc]); err != nil {
			return nil, err
		}
		if u.RelativeSrvPath, _, err = w5OptString(m["RelativeSrvPath"]); err != nil {
			return nil, err
		}
		if u.Size, u.HasSize, err = w5OptInt64(m["Size"]); err != nil {
			return nil, err
		}
		if u.Type, _, err = w5OptString(m["Type"]); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, nil
}

func DecodeAvailableUpdatesInfo(body []byte) ([]AvailableUpdateComponent, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	comps, err := w5DecodeParamsMap(obj["pAvailableUpdateComps"])
	if err != nil {
		return nil, err
	}
	if comps == nil {
		return nil, nil
	}
	items, err := w5DecodeParamsSlice(comps[AttrUpdatesAvailableList])
	if err != nil {
		return nil, err
	}
	out := make([]AvailableUpdateComponent, 0, len(items))
	for _, m := range items {
		var c AvailableUpdateComponent
		if c.AppID, _, err = w5OptString(m["AppId"]); err != nil {
			return nil, err
		}
		if c.AppSuperID, _, err = w5OptString(m["AppSuperId"]); err != nil {
			return nil, err
		}
		if c.CompID, _, err = w5OptString(m["CompId"]); err != nil {
			return nil, err
		}
		if c.Descr, _, err = w5OptString(m["Descr"]); err != nil {
			return nil, err
		}
		if c.Name, _, err = w5OptString(m["Name"]); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// --- UpdComps (3) ---

func BuildUpdCompsUpdateAsyncRequest(params map[string]any, requestID string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wsRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"pParams": w5EnsureMap(params), "wsRequestId": requestID}, nil
}

func BuildUpdCompsAsyncUpdateRequest(params map[string]any) map[string]any {
	return map[string]any{"pParams": w5EnsureMap(params)}
}

func BuildUpdCompsStopRequest(requestID string, wait bool) (map[string]any, error) {
	if err := w5RequireNonEmpty("wsRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"wsRequestId": requestID, "bWait": wait}, nil
}

// --- VapmControlApi (26) ---

type VapmDownloadPatchResult struct {
	FileName string
	Size     int64
}

type VapmEulaParams struct {
	LCID   int64
	Source int64
	EULA   string
}

func BuildVapmPatchPrereqRequest(patchGlobalID int64, lcid int) (map[string]any, error) {
	if err := w5RequirePositive("llPatchGlobalId", patchGlobalID); err != nil {
		return nil, err
	}
	if lcid <= 0 {
		return nil, errors.New("kscapi: w5 nLCID must be positive")
	}
	return map[string]any{"llPatchGlobalId": patchGlobalID, "nLCID": lcid}, nil
}

func BuildVapmSupportedLcidsRequest(patchGlobalID int64, originalLcid int) (map[string]any, error) {
	if err := w5RequirePositive("llPatchGlobalId", patchGlobalID); err != nil {
		return nil, err
	}
	return map[string]any{"llPatchGlobalId": patchGlobalID, "nOriginalLcid": originalLcid}, nil
}

func BuildVapmDownloadPatchAsyncRequest(patchGlobalID int64, lcid int, requestID string) (map[string]any, error) {
	if err := w5RequirePositive("llPatchGlbId", patchGlobalID); err != nil {
		return nil, err
	}
	if err := w5RequireNonEmpty("wstrRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"llPatchGlbId": patchGlobalID, "nLcid": lcid, "wstrRequestId": requestID}, nil
}

func BuildVapmRequestIDRequest(requestID string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrRequestId": requestID}, nil
}

func BuildVapmDownloadPatchChunkRequest(requestID string, startPos, maxSize int) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrRequestId", requestID); err != nil {
		return nil, err
	}
	if startPos < 0 || maxSize <= 0 {
		return nil, errors.New("kscapi: w5 GetDownloadPatchDataChunk requires startPos >= 0 and maxSize > 0")
	}
	return map[string]any{"wstrRequestId": requestID, "nStartPos": startPos, "nSizeMax": maxSize}, nil
}

func BuildVapmUpdateLangsRequest(updateSource int) map[string]any {
	return map[string]any{"nUpdateSource": updateSource}
}

func BuildVapmChangeApprovalRequest(updates []any, approvalState int) (map[string]any, error) {
	if len(updates) == 0 {
		return nil, errors.New("kscapi: w5 pUpdates must not be empty")
	}
	return map[string]any{"pUpdates": updates, "nApprovementState": approvalState}, nil
}

func BuildVapmUpdatesEulaRequest(updates []any, lcid int) map[string]any {
	if updates == nil {
		updates = []any{}
	}
	return map[string]any{"pUpdates": updates, "nLcid": lcid}
}

func BuildVapmEulaIDRequest(eulaID int64) (map[string]any, error) {
	if err := w5RequirePositive("nEulaId", eulaID); err != nil {
		return nil, err
	}
	return map[string]any{"nEulaId": eulaID}, nil
}

func BuildVapmEulaDecisionRequest(eulaIDs []int64) (map[string]any, error) {
	if len(eulaIDs) == 0 {
		return nil, errors.New("kscapi: w5 pEulaIDs must not be empty")
	}
	return map[string]any{"pEulaIDs": eulaIDs}, nil
}

func BuildVapmVulnIgnoranceRequest(vulnUID, hostID string, ignore bool) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrVulnerabilityUid", vulnUID); err != nil {
		return nil, err
	}
	if err := w5RequireNonEmpty("wstrHostId", hostID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrVulnerabilityUid": vulnUID, "wstrHostId": hostID, "bIgnore": ignore}, nil
}

func BuildVapmSetPackagesToFixVulnRequest(vulnUID string, packages []any, params map[string]any) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrVulnerabilityUid", vulnUID); err != nil {
		return nil, err
	}
	if packages == nil {
		packages = []any{}
	}
	return map[string]any{"wstrVulnerabilityUid": vulnUID, "pPackages": packages, "pParams": w5EnsureMap(params)}, nil
}

func BuildVapmVulnEulasRequest(vulns []any, lcid int) map[string]any {
	if vulns == nil {
		vulns = []any{}
	}
	return map[string]any{"pVulnerabilities": vulns, "nLCID": lcid}
}

func BuildVapmVulnEulas2Request(vulns []any, lcid int, params map[string]any) map[string]any {
	if vulns == nil {
		vulns = []any{}
	}
	return map[string]any{"pVulnerabilities": vulns, "nLCID": lcid, "pParams": w5EnsureMap(params)}
}

func DecodeVapmInt64SliceOut(body []byte, key string) ([]int64, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	return w5OptInt64Slice(obj[key])
}

func DecodeVapmStringSliceOut(body []byte, key string) ([]string, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	return w5OptStringSlice(obj[key])
}

func DecodeVapmDownloadPatchResult(body []byte) (VapmDownloadPatchResult, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return VapmDownloadPatchResult{}, err
	}
	name, _, err := w5OptString(obj["wstrFileName"])
	if err != nil {
		return VapmDownloadPatchResult{}, ErrMalformedResponse
	}
	size, _, err := w5OptInt64(obj["nSize"])
	if err != nil {
		return VapmDownloadPatchResult{}, ErrMalformedResponse
	}
	return VapmDownloadPatchResult{FileName: name, Size: size}, nil
}

func DecodeVapmEulaParams(body []byte) (*VapmEulaParams, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	m, err := w5DecodeParamsMap(obj["pEulaParams"])
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, nil
	}
	var out VapmEulaParams
	if out.LCID, _, err = w5OptInt64(m["nLCID"]); err != nil {
		return nil, err
	}
	if out.Source, _, err = w5OptInt64(m["nSource"]); err != nil {
		return nil, err
	}
	if out.EULA, _, err = w5OptString(m["strEULA"]); err != nil {
		return nil, err
	}
	return &out, nil
}

func DecodeVapmEulasInfo(body []byte) ([]map[string]jsontext.Value, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	return w5DecodeParamsSlice(obj["pEulasInfo"])
}

// --- InvLicenseProducts (7) ---

func BuildInvLicGetProductsRequest(params map[string]any) map[string]any {
	return map[string]any{"pParams": w5EnsureMap(params)}
}

func BuildInvLicProductRequest(data map[string]any) (map[string]any, error) {
	if len(data) == 0 {
		return nil, errors.New("kscapi: w5 pLicProdData must not be empty")
	}
	return map[string]any{"pLicProdData": data}, nil
}

func BuildInvLicUpdateProductRequest(id int64, data map[string]any) (map[string]any, error) {
	if err := w5RequirePositive("nLicProdId", id); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("kscapi: w5 pLicProdData must not be empty")
	}
	return map[string]any{"nLicProdId": id, "pLicProdData": data}, nil
}

func BuildInvLicDeleteProductRequest(id int64) (map[string]any, error) {
	if err := w5RequirePositive("nLicProdId", id); err != nil {
		return nil, err
	}
	return map[string]any{"nLicProdId": id}, nil
}

func BuildInvLicDeleteKeyRequest(id int64) (map[string]any, error) {
	if err := w5RequirePositive("nLicKeyId", id); err != nil {
		return nil, err
	}
	return map[string]any{"nLicKeyId": id}, nil
}

func DecodeInvLicenseProducts(env Envelope) ([]map[string]jsontext.Value, error) {
	m, err := w5DecodeParamsMap(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, nil
	}
	return w5DecodeParamsSlice(m[AttrInvLicProductsArray])
}

// --- LicenseInfoSync (9) ---

type HostProductKeys struct {
	ActiveKey   string
	ReservedKey string
}

func (h HostProductKeys) String() string {
	return fmt.Sprintf("HostProductKeys{HasActive:%t, HasReserved:%t}", h.ActiveKey != "", h.ReservedKey != "")
}

func BuildLicenseTryToUnistallRequest(current bool) map[string]any {
	return map[string]any{"bCurrent": current}
}

func BuildLicenseSaasKeyRequest(keyInfo map[string]any, asCurrent bool) (map[string]any, error) {
	if len(keyInfo) == 0 {
		return nil, errors.New("kscapi: w5 pKeyInfo must not be empty")
	}
	return map[string]any{"pKeyInfo": keyInfo, "bAsCurrent": asCurrent}, nil
}

func BuildLicenseIsPCloudKeyRequest(productID int) map[string]any {
	return map[string]any{"nProductId": productID}
}

func BuildLicenseIsPCloudKey2Request(keyInfo map[string]any) map[string]any {
	return map[string]any{"pKeyInfo": w5EnsureMap(keyInfo)}
}

func BuildLicenseHostProductRequest(hostName, product, version string) (map[string]any, error) {
	for k, v := range map[string]string{
		"szwHostName": hostName,
		"szwProduct":  product,
		"szwVersion":  version,
	} {
		if err := w5RequireNonEmpty(k, v); err != nil {
			return nil, err
		}
	}
	return map[string]any{"szwHostName": hostName, "szwProduct": product, "szwVersion": version}, nil
}

func BuildLicenseKeyDataForHostRequest(serial, hostName, product, version string) (map[string]any, error) {
	if err := w5RequireNonEmpty("szwSerial", serial); err != nil {
		return nil, err
	}
	req, err := BuildLicenseHostProductRequest(hostName, product, version)
	if err != nil {
		return nil, err
	}
	req["szwSerial"] = serial
	return req, nil
}

func DecodeHostProductKeysOut(body []byte) (HostProductKeys, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return HostProductKeys{}, err
	}
	active, _, err := w5OptString(obj["wstrActiveKey"])
	if err != nil {
		return HostProductKeys{}, ErrMalformedResponse
	}
	reserved, _, err := w5OptString(obj["wstrReservedKey"])
	if err != nil {
		return HostProductKeys{}, ErrMalformedResponse
	}
	return HostProductKeys{ActiveKey: active, ReservedKey: reserved}, nil
}

// --- LicenseKeys (11) ---

type LicenseEnumResponse struct {
	KeyCount int64
	Iterator string
}

type LicenseUsageStat struct {
	ActiveHostCount int64
	HostCount       int64
	IOSMDMDevCount  int64
	KESMobDevCount  int64
	VServerID       int64
	VServerName     string
}

func BuildLicenseKeyInfoRequest(keyInfo map[string]any) (map[string]any, error) {
	if len(keyInfo) == 0 {
		return nil, errors.New("kscapi: w5 pKeyInfo must not be empty")
	}
	return map[string]any{"pKeyInfo": keyInfo}, nil
}

// BuildLicenseEnumKeysRequest requires non-empty pFields. Live KSC 17.0.0.3992
// returns KLSTD 1187 (Bad parameter "vecFields") when pFields is empty or omitted.
func BuildLicenseEnumKeysRequest(fields, order []string, options map[string]any, timeoutSec int) (map[string]any, error) {
	if len(fields) == 0 {
		return nil, errors.New("kscapi: w5 LicenseKeys.EnumKeys requires non-empty pFields")
	}
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	return map[string]any{
		"pFields":        fields,
		"pFieldsToOrder": w5EnsureStrings(order),
		"pOptions":       w5EnsureMap(options),
		"lTimeoutSec":    timeoutSec,
	}, nil
}

func BuildLicenseAcquireKeyHostsRequest(inData map[string]any, fields, order []string, options map[string]any, timeoutSec int) (map[string]any, error) {
	if len(inData) == 0 {
		return nil, errors.New("kscapi: w5 pInData must not be empty")
	}
	if len(fields) == 0 {
		return nil, errors.New("kscapi: w5 LicenseKeys.AcquireKeyHosts requires non-empty pFields")
	}
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	return map[string]any{
		"pInData":        inData,
		"pFields":        fields,
		"pFieldsToOrder": w5EnsureStrings(order),
		"pOptions":       w5EnsureMap(options),
		"lTimeoutSec":    timeoutSec,
	}, nil
}

func BuildLicenseUsageStatsRequest(serial string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrSerial", serial); err != nil {
		return nil, err
	}
	return map[string]any{"wstrSerial": serial}, nil
}

func BuildLicenseDownloadKeyFilesRequest(activationCode string) (map[string]any, error) {
	if err := w5RequireNonEmpty("wstrActivationCode", activationCode); err != nil {
		return nil, err
	}
	return map[string]any{"wstrActivationCode": activationCode}, nil
}

func DecodeLicenseEnumResponse(body []byte) (LicenseEnumResponse, error) {
	obj, err := w5DecodeRawObject(body)
	if err != nil {
		return LicenseEnumResponse{}, err
	}
	cnt, okCnt, err := w5OptInt64(obj["lKeyCount"])
	if err != nil || !okCnt || cnt < 0 {
		return LicenseEnumResponse{}, ErrMalformedResponse
	}
	it, _, err := w5OptString(obj["wstrIterator"])
	if err != nil {
		return LicenseEnumResponse{}, ErrMalformedResponse
	}
	return LicenseEnumResponse{KeyCount: cnt, Iterator: it}, nil
}

func DecodeLicenseUsageStatistics(env Envelope) ([]LicenseUsageStat, error) {
	items, err := w5DecodeParamsSlice(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]LicenseUsageStat, 0, len(items))
	for _, m := range items {
		var s LicenseUsageStat
		if s.ActiveHostCount, _, err = w5OptInt64(m[AttrLicStatActiveHostCount]); err != nil {
			return nil, err
		}
		if s.HostCount, _, err = w5OptInt64(m[AttrLicStatHostCount]); err != nil {
			return nil, err
		}
		if s.IOSMDMDevCount, _, err = w5OptInt64(m[AttrLicStatIOSMDMDevCount]); err != nil {
			return nil, err
		}
		if s.KESMobDevCount, _, err = w5OptInt64(m[AttrLicStatKESMobDevCount]); err != nil {
			return nil, err
		}
		if s.VServerID, _, err = w5OptInt64(m[AttrLicStatVServerID]); err != nil {
			return nil, err
		}
		if s.VServerName, _, err = w5OptString(m[AttrLicStatVServerName]); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}

// --- LicensePolicy (3) ---

// IsValidLicenseFunctionality checks whether nFunctionality is accepted by
// KSC Linux 17.0.0.3992 (probed 0..10: 1, 2, 4, 5 succeed; others return KLSTD 1187).
func IsValidLicenseFunctionality(n uint32) bool {
	switch n {
	case 1, 2, 4, 5:
		return true
	default:
		return false
	}
}

func BuildLicensePolicyRequest(n uint32) (map[string]any, error) {
	if !IsValidLicenseFunctionality(n) {
		return nil, fmt.Errorf("kscapi: w5 unsupported nFunctionality %d", n)
	}
	return map[string]any{"nFunctionality": n}, nil
}
