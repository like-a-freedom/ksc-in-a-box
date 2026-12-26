package httpapi

import (
	"context"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func w5ClosureRoutes() []route {
	return []route{
		{method: http.MethodGet, path: "/v1/packages/{ref}/published", operationID: "isPackagePublished", serve: (*Handler).serveW5IsPackagePublished},
		{method: http.MethodPost, path: "/v1/packages/{ref}/publish-standalone", operationID: "publishStandalonePackage", serve: (*Handler).serveW5PublishStandalonePackage},
		{method: http.MethodPost, path: "/v1/packages/{ref}/publish-standalone/remote", operationID: "publishStandalonePackageForRemoteWebSrv", serve: (*Handler).serveW5PublishStandalonePackageForRemoteWebSrv},
		{method: http.MethodPost, path: "/v1/packages/{ref}/publish-mobile-manifest", operationID: "publishMobileManifest", serve: (*Handler).serveW5PublishMobileManifest},
		{method: http.MethodPost, path: "/v1/packages/{ref}/prepublish-mobile", operationID: "prePublishMobilePackage", serve: (*Handler).serveW5PrePublishMobilePackage},
		{method: http.MethodPost, path: "/v1/packages/{ref}/prepublish-mobile/remote", operationID: "prePublishMobilePackageForRemoteWebSrv", serve: (*Handler).serveW5PrePublishMobilePackageForRemoteWebSrv},
		{method: http.MethodPost, path: "/v1/packages/{ref}/publish-mobile", operationID: "publishMobilePackage", serve: (*Handler).serveW5PublishMobilePackage},
		{method: http.MethodDelete, path: "/v1/packages/{ref}/publish-mobile", operationID: "unpublishMobilePackage", serve: (*Handler).serveW5UnpublishMobilePackage},
		{method: http.MethodPost, path: "/v1/packages/executables/{ref}/publish-ios", operationID: "publishStandaloneIosPackage", serve: (*Handler).serveW5PublishStandaloneIosPackage},
		{method: http.MethodPost, path: "/v1/packages/record/cancel", operationID: "cancelRecordNewPackage", serve: (*Handler).serveW5CancelRecordNewPackage},
		{method: http.MethodPost, path: "/v1/packages/{ref}/allow-shared-prerequisites", operationID: "allowSharedPrerequisitesInstallation", serve: (*Handler).serveW5AllowSharedPrerequisitesInstallation},
		{method: http.MethodPost, path: "/v1/packages/{ref}/resolve-lcid", operationID: "resolvePackageLcid", serve: (*Handler).serveW5ResolvePackageLcid},
		{method: http.MethodGet, path: "/v1/packages/user-agreements", operationID: "getUserAgreements", serve: (*Handler).serveW5GetUserAgreements},
		{method: http.MethodPost, path: "/v1/packages/record-vapm-async", operationID: "recordVapmPackageAsync", serve: (*Handler).serveW5RecordVapmPackageAsync},
		{method: http.MethodPost, path: "/v1/packages/intranet-folder/new", operationID: "getIntranetFolderForNewPackage", serve: (*Handler).serveW5GetIntranetFolderForNewPackage},
		{method: http.MethodGet, path: "/v1/packages/{ref}/intranet-folder", operationID: "getIntranetFolderForPackage", serve: (*Handler).serveW5GetIntranetFolderForPackage},
		{method: http.MethodPost, path: "/v1/packages/record", operationID: "recordNewPackage", serve: (*Handler).serveW5RecordNewPackage},
		{method: http.MethodPost, path: "/v1/packages/record2", operationID: "recordNewPackage2", serve: (*Handler).serveW5RecordNewPackage2},
		{method: http.MethodPost, path: "/v1/packages/record-async", operationID: "recordNewPackageAsync", serve: (*Handler).serveW5RecordNewPackageAsync},
		{method: http.MethodPost, path: "/v1/packages/record3", operationID: "recordNewPackage3", serve: (*Handler).serveW5RecordNewPackage3},
		{method: http.MethodPost, path: "/v1/packages/record3-async", operationID: "recordNewPackage3Async", serve: (*Handler).serveW5RecordNewPackage3Async},
		{method: http.MethodDelete, path: "/v1/packages/{ref}/remove2", operationID: "removePackage2", serve: (*Handler).serveW5RemovePackage2},
		{method: http.MethodGet, path: "/v1/packages/{ref}/login-script", operationID: "getLoginScript", serve: (*Handler).serveW5GetPackageLoginScript},
		{method: http.MethodGet, path: "/v1/packages/{ref}/license-key", operationID: "getLicenseKey", serve: (*Handler).serveW5GetPackageLicenseKey},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/license-key", operationID: "setLicenseKey", serve: (*Handler).serveW5SetPackageLicenseKey},
		{method: http.MethodGet, path: "/v1/packages/{ref}/cfg-file", operationID: "readPkgCfgFile", serve: (*Handler).serveW5ReadPkgCfgFile},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/cfg-file", operationID: "writePkgCfgFile", serve: (*Handler).serveW5WritePkgCfgFile},
		{method: http.MethodGet, path: "/v1/packages/{ref}/kpd-file", operationID: "readKpdFile", serve: (*Handler).serveW5ReadKpdFile},
		{method: http.MethodGet, path: "/v1/packages/{ref}/kpd/profile-string", operationID: "getKpdProfileString", serve: (*Handler).serveW5GetKpdProfileString},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/kpd/profile-string", operationID: "writeKpdProfileString", serve: (*Handler).serveW5WriteKpdProfileString},
		{method: http.MethodGet, path: "/v1/packages/{ref}/reboot-options", operationID: "getRebootOptionsEx", serve: (*Handler).serveW5GetPackageRebootOptions},
		{method: http.MethodGet, path: "/v1/packages/{ref}/incompatible-apps", operationID: "getIncompatibleAppsInfo", serve: (*Handler).serveW5GetIncompatibleAppsInfo},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/incompatible-apps/remove", operationID: "setRemoveIncompatibleApps", serve: (*Handler).serveW5SetRemoveIncompatibleApps},
		{method: http.MethodPost, path: "/v1/packages/{ref}/executable/create-async", operationID: "createExecutablePkgAsync", serve: (*Handler).serveW5CreateExecutablePkgAsync},
		{method: http.MethodPost, path: "/v1/packages/executables/cancel-create", operationID: "cancelCreateExecutablePkg", serve: (*Handler).serveW5CancelCreateExecutablePkg},
		{method: http.MethodPost, path: "/v1/packages/update-bases-async", operationID: "updateBasesInPackagesAsync", serve: (*Handler).serveW5UpdateBasesInPackagesAsync},
		{method: http.MethodPost, path: "/v1/packages/update-bases/cancel", operationID: "cancelUpdateBasesInPackages", serve: (*Handler).serveW5CancelUpdateBasesInPackages},
		{method: http.MethodPost, path: "/v1/packages/{ref}/retranslate-async", operationID: "retranslateToVServerAsync", serve: (*Handler).serveW5RetranslateToVServerAsync},
		{method: http.MethodGet, path: "/v1/packages/move-rules/{ref}", operationID: "getMoveRuleInfo", serve: (*Handler).serveW5GetPackageMoveRuleInfo},
		{method: http.MethodPost, path: "/v1/packages/executables/{ref}/file-async", operationID: "getExecutablePkgFileAsync", serve: (*Handler).serveW5GetExecutablePkgFileAsync},
		{method: http.MethodPost, path: "/v1/packages/executables/cancel-file", operationID: "cancelGetExecutablePkgFile", serve: (*Handler).serveW5CancelGetExecutablePkgFile},
		{method: http.MethodGet, path: "/v1/packages/eulas/{ref}", operationID: "getEulaText", serve: (*Handler).serveW5GetEulaText},
		{method: http.MethodPost, path: "/v1/packages/eulas/accept", operationID: "acceptEulas", serve: (*Handler).serveW5AcceptPackageEulas},
		{method: http.MethodPost, path: "/v1/packages/{ref}/reset-server-settings", operationID: "resetDefaultServerSpecificSettings", serve: (*Handler).serveW5ResetDefaultServerSpecificSettings},
		{method: http.MethodPost, path: "/v1/packages/{ref}/extended-sign", operationID: "addExtendedSign", serve: (*Handler).serveW5AddExtendedSign},
		{method: http.MethodPost, path: "/v1/packages/{ref}/extended-sign-async", operationID: "addExtendedSignAsync", serve: (*Handler).serveW5AddExtendedSignAsync},
		{method: http.MethodGet, path: "/v1/packages/from-archive/{ref}", operationID: "getPackageInfoFromArchive", serve: (*Handler).serveW5GetPackageInfoFromArchive},
		{method: http.MethodGet, path: "/v1/packages/{ref}/plugin", operationID: "getPackagePlugin", serve: (*Handler).serveW5GetPackagePlugin},
		{method: http.MethodPost, path: "/v1/packages/{ref}/cleaner/update-async", operationID: "updateCleanerFileAsync2", serve: (*Handler).serveW5UpdateCleanerFileAsync2},
		{method: http.MethodPost, path: "/v1/packages/cleaner/cancel", operationID: "cancelUpdateCleanerFileAsync", serve: (*Handler).serveW5CancelUpdateCleanerFileAsync},
		{method: http.MethodGet, path: "/v1/packages/{ref}/info2", operationID: "getPackageInfo2", serve: (*Handler).serveW5GetPackageInfo2},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/rename", operationID: "renamePackage", serve: (*Handler).serveW5RenamePackage},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/rename/preview", operationID: "previewRenamePackage", serve: (*Handler).serveW5RenamePackagePreview},
		{method: http.MethodGet, path: "/v1/packages/{ref}/info3", operationID: "getPackageInfo3", serve: (*Handler).serveW5GetPackageInfo3},
		{method: http.MethodGet, path: "/v1/packages/{ref}/settings/{section}", operationID: "sS_Read", serve: (*Handler).serveW5PackageSSRead},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/settings/{section}", operationID: "sS_Write", serve: (*Handler).serveW5PackageSSWrite},
		{method: http.MethodPost, path: "/v1/packages/{ref}/settings/{section}/operation", operationID: "sS_SectionOperation", serve: (*Handler).serveW5PackageSSSectionOperation},
		{method: http.MethodGet, path: "/v1/packages/{ref}/settings", operationID: "sS_GetNames", serve: (*Handler).serveW5PackageSSGetNames},
		{method: http.MethodGet, path: "/v1/patches/{ref}/template", operationID: "getTemplate", serve: (*Handler).serveW5GetPatchTemplate},
		{method: http.MethodPatch, path: "/v1/patches/{ref}/values", operationID: "setValues", serve: (*Handler).serveW5SetPatchParameterValues},
		{method: http.MethodGet, path: "/v1/patches/{ref}/values", operationID: "getValues", serve: (*Handler).serveW5GetPatchParameterValues},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/patch-values", operationID: "setValuesByPkg", serve: (*Handler).serveW5SetPatchParameterValuesByPkg},
		{method: http.MethodGet, path: "/v1/packages/{ref}/patch-values", operationID: "getValuesByPkg", serve: (*Handler).serveW5GetPatchParameterValuesByPkg},
		{method: http.MethodPost, path: "/v1/patches/approve", operationID: "approvePatch", serve: (*Handler).serveW5ApprovePatch},
		{method: http.MethodPost, path: "/v1/patches/forbid", operationID: "forbidPatch", serve: (*Handler).serveW5ForbidPatch},
		{method: http.MethodPatch, path: "/v1/vapm/products/auto-update", operationID: "setProductAutoUpdateState", serve: (*Handler).serveW5SetProductAutoUpdateState},
		{method: http.MethodPost, path: "/v1/traffic/restrictions", operationID: "addRestriction", serve: (*Handler).serveW5AddTrafficRestriction},
		{method: http.MethodPatch, path: "/v1/traffic/restrictions/{ref}", operationID: "updateRestriction", serve: (*Handler).serveW5UpdateTrafficRestriction},
		{method: http.MethodGet, path: "/v1/update-agents/default-registration", operationID: "getDefaultUpdateAgentRegistrationInfo", serve: (*Handler).serveW5GetDefaultUpdateAgentRegistrationInfo},
		{method: http.MethodPost, path: "/v1/update-agents", operationID: "registerUpdateAgent", serve: (*Handler).serveW5RegisterUpdateAgent},
		{method: http.MethodPatch, path: "/v1/update-agents/{ref}", operationID: "modifyUpdateAgent", serve: (*Handler).serveW5ModifyUpdateAgent},
		{method: http.MethodDelete, path: "/v1/update-agents/{ref}", operationID: "unregisterUpdateAgent", serve: (*Handler).serveW5UnregisterUpdateAgent},
		{method: http.MethodGet, path: "/v1/update-agents/{ref}/info", operationID: "getUpdateAgentInfo", serve: (*Handler).serveW5GetUpdateAgentInfoNative},
		{method: http.MethodGet, path: "/v1/update-agents/host/{ref}/display-info", operationID: "getUpdateAgentsDisplayInfoForHost", serve: (*Handler).serveW5GetUpdateAgentsDisplayInfoForHost},
		{method: http.MethodPost, path: "/v1/update-agents/dmz-gateways", operationID: "registerDmzGateway", serve: (*Handler).serveW5RegisterDmzGateway},
		{method: http.MethodPost, path: "/v1/updates/remove", operationID: "removeUpdates", serve: (*Handler).serveW5RemoveUpdates},
		{method: http.MethodPost, path: "/v1/updates/remove/cancel", operationID: "removeUpdatesCancel", serve: (*Handler).serveW5CancelRemoveUpdates},
		{method: http.MethodPost, path: "/v1/component-updates/update-async", operationID: "updateAsync", serve: (*Handler).serveW5UpdateComponentsAsync},
		{method: http.MethodPost, path: "/v1/component-updates/async-update", operationID: "asyncUpdate", serve: (*Handler).serveW5AsyncUpdateComponents},
		{method: http.MethodPost, path: "/v1/component-updates/stop", operationID: "stop", serve: (*Handler).serveW5StopComponentUpdates},
		{method: http.MethodPost, path: "/v1/distributives/{ref}/download-async", operationID: "downloadDistributiveAsync", serve: (*Handler).serveW5DownloadDistributiveAsync},
		{method: http.MethodPost, path: "/v1/distributives/cancel-download", operationID: "cancelDownloadDistributive", serve: (*Handler).serveW5CancelDownloadDistributive},
		{method: http.MethodGet, path: "/v1/distributives/{ref}/download-result", operationID: "getDownloadDistributiveResult", serve: (*Handler).serveW5GetDownloadDistributiveResult},
		{method: http.MethodPost, path: "/v1/distributives/change-create", operationID: "changeCreatePackage", serve: (*Handler).serveW5ChangeCreatePackage},
		{method: http.MethodGet, path: "/v1/vapm/patches/{ref}/eula-ids", operationID: "getEulasIdsForPatchPrerequisites", serve: (*Handler).serveW5GetEulasIDsForPatchPrerequisites},
		{method: http.MethodGet, path: "/v1/vapm/patches/{ref}/supported-lcids", operationID: "getSupportedLcidsForPatchPrerequisites", serve: (*Handler).serveW5GetSupportedLcidsForPatchPrerequisites},
		{method: http.MethodPost, path: "/v1/vapm/patches/download-async", operationID: "downloadPatchAsync", serve: (*Handler).serveW5DownloadPatchAsync},
		{method: http.MethodPost, path: "/v1/vapm/patches/cancel-download", operationID: "cancelDownloadPatch", serve: (*Handler).serveW5CancelDownloadPatch},
		{method: http.MethodGet, path: "/v1/vapm/patches/{ref}/download-result", operationID: "getDownloadPatchResult", serve: (*Handler).serveW5GetDownloadPatchResult},
		{method: http.MethodPost, path: "/v1/vapm/patches/download-chunk", operationID: "getDownloadPatchDataChunk", serve: (*Handler).serveW5GetDownloadPatchDataChunk},
		{method: http.MethodPost, path: "/v1/vapm/files/delete", operationID: "deleteFilesForUpdates", serve: (*Handler).serveW5DeleteFilesForUpdates},
		{method: http.MethodPost, path: "/v1/vapm/files/delete-microsoft", operationID: "deleteFilesForAllMicrosoftUpdates", serve: (*Handler).serveW5DeleteFilesForAllMicrosoftUpdates},
		{method: http.MethodPost, path: "/v1/vapm/files/delete-thirdparty", operationID: "deleteFilesForAll3rdPartyUpdates", serve: (*Handler).serveW5DeleteFilesForAll3rdPartyUpdates},
		{method: http.MethodPost, path: "/v1/vapm/files/delete-all", operationID: "deleteFilesForAllUpdates", serve: (*Handler).serveW5DeleteFilesForAllUpdates},
		{method: http.MethodPost, path: "/v1/vapm/files/cancel-delete", operationID: "cancelDeleteFilesForUpdates", serve: (*Handler).serveW5CancelDeleteFilesForUpdates},
		{method: http.MethodPost, path: "/v1/vapm/download/initiate", operationID: "initiateDownload", serve: (*Handler).serveW5InitiateVapmDownload},
		{method: http.MethodGet, path: "/v1/vapm/languages", operationID: "getUpdateSupportedLanguagesFilter", serve: (*Handler).serveW5GetUpdateSupportedLanguagesFilter},
		{method: http.MethodGet, path: "/v1/vapm/pending-tasks", operationID: "getPendingRulesTasks", serve: (*Handler).serveW5GetPendingRulesTasks},
		{method: http.MethodPost, path: "/v1/vapm/patches/approval", operationID: "changeApproval", serve: (*Handler).serveW5ChangePatchApproval},
		{method: http.MethodGet, path: "/v1/vapm/eulas/ids-for-updates", operationID: "getEulasIdsForUpdates", serve: (*Handler).serveW5GetEulasIDsForUpdates},
		{method: http.MethodGet, path: "/v1/vapm/eulas/{ref}", operationID: "getEulaParams", serve: (*Handler).serveW5GetVapmEulaParams},
		{method: http.MethodPost, path: "/v1/vapm/eulas/info", operationID: "getEulasInfo", serve: (*Handler).serveW5GetVapmEulasInfo},
		{method: http.MethodPost, path: "/v1/vapm/eulas/accept", operationID: "acceptVapmEulas", serve: (*Handler).serveW5AcceptVapmEulas},
		{method: http.MethodPost, path: "/v1/vapm/eulas/decline", operationID: "declineEulas", serve: (*Handler).serveW5DeclineVapmEulas},
		{method: http.MethodPost, path: "/v1/vapm/vulnerabilities/ignorance", operationID: "changeVulnerabilityIgnorance", serve: (*Handler).serveW5ChangeVulnerabilityIgnorance},
		{method: http.MethodPost, path: "/v1/vapm/vulnerabilities/fix-packages", operationID: "setPackagesToFixVulnerability", serve: (*Handler).serveW5SetPackagesToFixVulnerability},
		{method: http.MethodGet, path: "/v1/vapm/vulnerabilities/eula-ids", operationID: "getEulasIdsForVulnerabilitiesPatches", serve: (*Handler).serveW5GetEulasIDsForVulnerabilitiesPatches},
		{method: http.MethodGet, path: "/v1/vapm/vulnerabilities/eula-ids2", operationID: "getEulasIdsForVulnerabilitiesPatches2", serve: (*Handler).serveW5GetEulasIDsForVulnerabilitiesPatches2},
		{method: http.MethodPost, path: "/v1/licenses/inventory/products", operationID: "addLicenseProduct", serve: (*Handler).serveW5AddInvLicenseProduct},
		{method: http.MethodPatch, path: "/v1/licenses/inventory/products/{ref}", operationID: "updateLicenseProduct", serve: (*Handler).serveW5UpdateInvLicenseProduct},
		{method: http.MethodPost, path: "/v1/licenses/inventory/keys", operationID: "addLicenseKey", serve: (*Handler).serveW5AddInvLicenseKey},
		{method: http.MethodPatch, path: "/v1/licenses/inventory/keys/{ref}", operationID: "updateLicenseKey", serve: (*Handler).serveW5UpdateInvLicenseKey},
		{method: http.MethodDelete, path: "/v1/licenses/inventory/keys/{ref}", operationID: "deleteLicenseKey", serve: (*Handler).serveW5DeleteInvLicenseKey},
		{method: http.MethodPost, path: "/v1/licenses/sync", operationID: "synchronizeLicInfo2", serve: (*Handler).serveW5SynchronizeLicInfo2},
		{method: http.MethodPost, path: "/v1/licenses/uninstall", operationID: "tryToUnistallLicense", serve: (*Handler).serveW5TryToUninstallLicense},
		{method: http.MethodPost, path: "/v1/licenses/saas/valid", operationID: "isLicForSaasValid2", serve: (*Handler).serveW5IsLicForSaasValid2},
		{method: http.MethodPost, path: "/v1/licenses/saas/install", operationID: "tryToInstallLicForSaas2", serve: (*Handler).serveW5TryToInstallLicForSaas2},
		{method: http.MethodGet, path: "/v1/licenses/pcloud/{ref}", operationID: "isPCloudKey", serve: (*Handler).serveW5IsPCloudKey},
		{method: http.MethodPost, path: "/v1/licenses/pcloud/check", operationID: "isPCloudKey2", serve: (*Handler).serveW5IsPCloudKey2},
		{method: http.MethodGet, path: "/v1/licenses/host-keys", operationID: "acquireKeysForProductOnHost", serve: (*Handler).serveW5AcquireKeysForProductOnHost},
		{method: http.MethodGet, path: "/v1/licenses/host-keys2", operationID: "acquireKeysForProductOnHost2", serve: (*Handler).serveW5AcquireKeysForProductOnHost2},
		{method: http.MethodGet, path: "/v1/licenses/host-key-data", operationID: "getKeyDataForHost", serve: (*Handler).serveW5GetKeyDataForHost},
		{method: http.MethodPost, path: "/v1/licenses/keys/install", operationID: "installKey", serve: (*Handler).serveW5InstallLicenseKey},
		{method: http.MethodPost, path: "/v1/licenses/keys/uninstall", operationID: "uninstallKey", serve: (*Handler).serveW5UninstallLicenseKey},
		{method: http.MethodPost, path: "/v1/licenses/keys/data", operationID: "getKeyData", serve: (*Handler).serveW5GetLicenseKeyData},
		{method: http.MethodPost, path: "/v1/licenses/keys/enum", operationID: "enumKeys", serve: (*Handler).serveW5EnumLicenseKeys},
		{method: http.MethodPost, path: "/v1/licenses/keys/hosts", operationID: "acquireKeyHosts", serve: (*Handler).serveW5AcquireKeyHosts},
		{method: http.MethodPost, path: "/v1/licenses/keys/saas-valid", operationID: "checkIfSaasLicenseIsValid", serve: (*Handler).serveW5CheckSaasLicenseValid},
		{method: http.MethodPost, path: "/v1/licenses/keys/saas-install", operationID: "saasTryToInstall", serve: (*Handler).serveW5SaasTryToInstallLicense},
		{method: http.MethodPost, path: "/v1/licenses/keys/saas-uninstall", operationID: "saasTryToUninstall", serve: (*Handler).serveW5SaasTryToUninstallLicense},
		{method: http.MethodPost, path: "/v1/licenses/keys/adjust", operationID: "adjustKey", serve: (*Handler).serveW5AdjustLicenseKey},
		{method: http.MethodPost, path: "/v1/licenses/keys/download-files", operationID: "downloadKeyFiles", serve: (*Handler).serveW5DownloadLicenseKeyFiles},
	}
}

func (h *Handler) serveW5IsPackagePublished(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/published", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().IsPackagePublished(ctx, int64(refID))
	})
}

func (h *Handler) serveW5PublishStandalonePackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/publish-standalone", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Publish bool `json:"publish"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "publishStandalonePackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PublishStandalonePackage(ctx, body.Publish, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5PublishStandalonePackageForRemoteWebSrv(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/publish-standalone/remote", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Publish      bool   `json:"publish"`
		WebSrvHostID string `json:"web_srv_host_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "publishStandalonePackageForRemoteWebSrv", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PublishStandalonePackageForRemoteWebSrv(ctx, body.Publish, int64(refID), body.WebSrvHostID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5PublishMobileManifest(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/publish-mobile-manifest", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "publishMobileManifest", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PublishMobileManifest(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5PrePublishMobilePackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/prepublish-mobile", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "prePublishMobilePackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PrePublishMobilePackage(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5PrePublishMobilePackageForRemoteWebSrv(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/prepublish-mobile/remote", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		WebSrvHostID string `json:"web_srv_host_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "prePublishMobilePackageForRemoteWebSrv", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PrePublishMobilePackageForRemoteWebSrv(ctx, int64(refID), body.WebSrvHostID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5PublishMobilePackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/publish-mobile", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "publishMobilePackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PublishMobilePackage(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5UnpublishMobilePackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/publish-mobile", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "unpublishMobilePackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().UnpublishMobilePackage(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5PublishStandaloneIosPackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/executables/{ref}/publish-ios", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Publish bool `json:"publish"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "publishStandaloneIosPackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PublishStandaloneIosPackage(ctx, body.Publish, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5CancelRecordNewPackage(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelRecordNewPackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelRecordNewPackage(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5AllowSharedPrerequisitesInstallation(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/allow-shared-prerequisites", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Allow bool `json:"allow"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "allowSharedPrerequisitesInstallation", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().AllowSharedPrerequisitesInstallation(ctx, int64(refID), body.Allow); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5ResolvePackageLcid(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/resolve-lcid", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Lcid int `json:"lcid"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "resolvePackageLcid", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ResolvePackageLcid(ctx, int64(refID), body.Lcid); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetUserAgreements(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetUserAgreements(ctx)
	})
}

func (h *Handler) serveW5RecordVapmPackageAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		FileID  string         `json:"file_id"`
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordVapmPackageAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordVapmPackageAsync(ctx, body.FileID, body.Options)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5GetIntranetFolderForNewPackage(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ProductName    string `json:"product_name"`
		ProductVersion string `json:"product_version"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "getIntranetFolderForNewPackage", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().GetIntranetFolderForNewPackage(ctx, body.ProductName, body.ProductVersion)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetIntranetFolderForPackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/intranet-folder", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetIntranetFolderForPackage(ctx, int64(refID))
	})
}

func (h *Handler) serveW5RecordNewPackage(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PkgName  string `json:"pkg_name"`
		FileID   string `json:"file_id"`
		Folder   string `json:"folder"`
		ProdName string `json:"prod_name"`
		ProdVer  string `json:"prod_ver"`
		DispName string `json:"disp_name"`
		DispVer  string `json:"disp_ver"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordNewPackage", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordNewPackage(ctx, body.PkgName, body.FileID, body.Folder, body.ProdName, body.ProdVer, body.DispName, body.DispVer)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5RecordNewPackage2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PkgName  string `json:"pkg_name"`
		FileID   string `json:"file_id"`
		Folder   string `json:"folder"`
		ProdName string `json:"prod_name"`
		ProdVer  string `json:"prod_ver"`
		DispName string `json:"disp_name"`
		DispVer  string `json:"disp_ver"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordNewPackage2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordNewPackage2(ctx, body.PkgName, body.FileID, body.Folder, body.ProdName, body.ProdVer, body.DispName, body.DispVer)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5RecordNewPackageAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PkgName  string `json:"pkg_name"`
		FileID   string `json:"file_id"`
		Folder   string `json:"folder"`
		ProdName string `json:"prod_name"`
		ProdVer  string `json:"prod_ver"`
		DispName string `json:"disp_name"`
		DispVer  string `json:"disp_ver"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordNewPackageAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordNewPackageAsync(ctx, body.PkgName, body.FileID, body.Folder, body.ProdName, body.ProdVer, body.DispName, body.DispVer)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5RecordNewPackage3(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		FileID  string         `json:"file_id"`
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordNewPackage3", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordNewPackage3(ctx, body.FileID, body.Options)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5RecordNewPackage3Async(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		FileID  string         `json:"file_id"`
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordNewPackage3Async", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordNewPackage3Async(ctx, body.FileID, body.Options)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5RemovePackage2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/remove2", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "removePackage2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RemovePackage2(ctx, int64(refID))
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetPackageLoginScript(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/login-script", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageLoginScript(ctx, int64(refID))
	})
}

func (h *Handler) serveW5GetPackageLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/license-key", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageLicenseKey(ctx, int64(refID))
	})
}

func (h *Handler) serveW5SetPackageLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/license-key", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		KeyFileName    string `json:"key_file_name"`
		Data           []byte `json:"data"`
		RemoveExisting bool   `json:"remove_existing"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setLicenseKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetPackageLicenseKey(ctx, int64(refID), body.KeyFileName, body.Data, body.RemoveExisting); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5ReadPkgCfgFile(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/cfg-file", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		FileName string `json:"file_name"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().ReadPkgCfgFile(ctx, int64(refID), body.FileName)
	})
}

func (h *Handler) serveW5WritePkgCfgFile(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/cfg-file", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		FileName string `json:"file_name"`
		Data     []byte `json:"data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "writePkgCfgFile", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().WritePkgCfgFile(ctx, int64(refID), body.FileName, body.Data); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5ReadKpdFile(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/kpd-file", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().ReadKpdFile(ctx, int64(refID))
	})
}

func (h *Handler) serveW5GetKpdProfileString(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/kpd/profile-string", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Profile string `json:"profile"`
		Key     string `json:"key"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetKpdProfileString(ctx, int64(refID), body.Profile, body.Key)
	})
}

func (h *Handler) serveW5WriteKpdProfileString(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/kpd/profile-string", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Profile string `json:"profile"`
		Key     string `json:"key"`
		Value   string `json:"value"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "writeKpdProfileString", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().WriteKpdProfileString(ctx, int64(refID), body.Profile, body.Key, body.Value); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetPackageRebootOptions(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/reboot-options", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageRebootOptions(ctx, int64(refID))
	})
}

func (h *Handler) serveW5GetIncompatibleAppsInfo(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/incompatible-apps", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetIncompatibleAppsInfo(ctx, int64(refID))
	})
}

func (h *Handler) serveW5SetRemoveIncompatibleApps(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/incompatible-apps/remove", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Remove bool `json:"remove"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setRemoveIncompatibleApps", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetRemoveIncompatibleApps(ctx, int64(refID), body.Remove); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5CreateExecutablePkgAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/executable/create-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "createExecutablePkgAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().CreateExecutablePkgAsync(ctx, int64(refID), body.Options)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5CancelCreateExecutablePkg(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelCreateExecutablePkg", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelCreateExecutablePkg(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5UpdateBasesInPackagesAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PackageIDs []int64 `json:"package_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateBasesInPackagesAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().UpdateBasesInPackagesAsync(ctx, body.PackageIDs)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5CancelUpdateBasesInPackages(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelUpdateBasesInPackages", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelUpdateBasesInPackages(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5RetranslateToVServerAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/retranslate-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		VServerID int64 `json:"v_server_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "retranslateToVServerAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RetranslateToVServerAsync(ctx, int64(refID), body.VServerID)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetPackageMoveRuleInfo(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/move-rules/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageMoveRuleInfo(ctx, int64(refID))
	})
}

func (h *Handler) serveW5GetExecutablePkgFileAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/executables/{ref}/file-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "getExecutablePkgFileAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().GetExecutablePkgFileAsync(ctx, int64(refID))
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5CancelGetExecutablePkgFile(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelGetExecutablePkgFile", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelGetExecutablePkgFile(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetEulaText(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/eulas/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetEulaText(ctx, int64(refID))
	})
}

func (h *Handler) serveW5AcceptPackageEulas(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		EulaIDs []int64 `json:"eula_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "acceptEulas", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().AcceptPackageEulas(ctx, body.EulaIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5ResetDefaultServerSpecificSettings(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/reset-server-settings", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "resetDefaultServerSpecificSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ResetDefaultServerSpecificSettings(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5AddExtendedSign(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/extended-sign", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		SignData []byte `json:"sign_data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addExtendedSign", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().AddExtendedSign(ctx, int64(refID), body.SignData); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5AddExtendedSignAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/extended-sign-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		SignData []byte `json:"sign_data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addExtendedSignAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().AddExtendedSignAsync(ctx, int64(refID), body.SignData); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5GetPackageInfoFromArchive(w *responseWriter, r *http.Request, requestID string) {
	_, _ = pathRef("/v1/packages/from-archive/{ref}", r.URL.Path)
	var body struct {
		FileID string `json:"file_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageInfoFromArchive(ctx, body.FileID)
	})
}

func (h *Handler) serveW5GetPackagePlugin(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/plugin", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackagePlugin(ctx, int64(refID))
	})
}

func (h *Handler) serveW5UpdateCleanerFileAsync2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/cleaner/update-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "updateCleanerFileAsync2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().UpdateCleanerFileAsync2(ctx, int64(refID))
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5CancelUpdateCleanerFileAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelUpdateCleanerFileAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelUpdateCleanerFileAsync(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetPackageInfo2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/info2", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageInfo2(ctx, int64(refID))
	})
}

func (h *Handler) serveW5RenamePackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/rename", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		NewName string `json:"new_name"`
	}
	h.serveWriteBody(w, r, requestID, "renamePackage", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().RenamePackage(ctx, int64(refID), body.NewName); err != nil {
			return nil, 0, err
		}
		return map[string]any{"renamed": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5RenamePackagePreview(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/rename/preview", r.URL.Path)
	var body struct {
		NewName string `json:"new_name"`
	}
	h.serveWritePreview(w, r, requestID, "renamePackage", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, map[string]any{"ref": raw, "new_name": body.NewName})
}

func (h *Handler) serveW5GetPackageInfo3(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/info3", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageInfo3(ctx, int64(refID))
	})
}

func (h *Handler) serveW5PackageSSRead(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		StorageDescr string `json:"storage_descr"`
		Name         string `json:"name"`
		Version      string `json:"version"`
		Section      string `json:"section"`
		TimeoutMsec  int    `json:"timeout_msec"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().PackageSSRead(ctx, body.StorageDescr, body.Name, body.Version, body.Section, body.TimeoutMsec)
	})
}

func (h *Handler) serveW5PackageSSWrite(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		StorageDescr string         `json:"storage_descr"`
		Name         string         `json:"name"`
		Version      string         `json:"version"`
		Section      string         `json:"section"`
		Data         map[string]any `json:"data"`
		TimeoutMsec  int            `json:"timeout_msec"`
		OpType       int            `json:"op_type"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "sS_Write", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PackageSSWrite(ctx, body.StorageDescr, body.Name, body.Version, body.Section, body.Data, body.TimeoutMsec, body.OpType); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5PackageSSSectionOperation(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		StorageDescr string `json:"storage_descr"`
		Name         string `json:"name"`
		Version      string `json:"version"`
		Section      string `json:"section"`
		TimeoutMsec  int    `json:"timeout_msec"`
		OpType       int    `json:"op_type"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "sS_SectionOperation", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PackageSSSectionOperation(ctx, body.StorageDescr, body.Name, body.Version, body.Section, body.TimeoutMsec, body.OpType); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5PackageSSGetNames(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		StorageDescr string `json:"storage_descr"`
		Name         string `json:"name"`
		Version      string `json:"version"`
		TimeoutMsec  int    `json:"timeout_msec"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().PackageSSGetNames(ctx, body.StorageDescr, body.Name, body.Version, body.TimeoutMsec)
	})
}

func (h *Handler) serveW5GetPatchTemplate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/patches/{ref}/template", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		LocID int `json:"loc_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPatchTemplate(ctx, int64(refID), body.LocID)
	})
}

func (h *Handler) serveW5SetPatchParameterValues(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/patches/{ref}/values", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		LocID  int            `json:"loc_id"`
		Values map[string]any `json:"values"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setValues", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetPatchParameterValues(ctx, int64(refID), body.LocID, body.Values); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetPatchParameterValues(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/patches/{ref}/values", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		LocID int `json:"loc_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPatchParameterValues(ctx, int64(refID), body.LocID)
	})
}

func (h *Handler) serveW5SetPatchParameterValuesByPkg(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/patch-values", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Values map[string]any `json:"values"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setValuesByPkg", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetPatchParameterValuesByPkg(ctx, int64(refID), body.Values); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetPatchParameterValuesByPkg(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/patch-values", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPatchParameterValuesByPkg(ctx, int64(refID))
	})
}

func (h *Handler) serveW5ApprovePatch(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PatchID string         `json:"patch_id"`
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "approvePatch", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ApprovePatch(ctx, body.PatchID, body.Options); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5ForbidPatch(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PatchID string         `json:"patch_id"`
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "forbidPatch", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ForbidPatch(ctx, body.PatchID, body.Options); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5SetProductAutoUpdateState(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Product map[string]any `json:"product"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setProductAutoUpdateState", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetProductAutoUpdateState(ctx, body.Product); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5AddTrafficRestriction(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Restriction map[string]any `json:"restriction"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addRestriction", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().AddTrafficRestriction(ctx, body.Restriction)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5UpdateTrafficRestriction(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/traffic/restrictions/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Restriction map[string]any `json:"restriction"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateRestriction", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().UpdateTrafficRestriction(ctx, int64(refID), body.Restriction); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetDefaultUpdateAgentRegistrationInfo(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetDefaultUpdateAgentRegistrationInfo(ctx)
	})
}

func (h *Handler) serveW5RegisterUpdateAgent(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Info map[string]any `json:"info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "registerUpdateAgent", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().RegisterUpdateAgent(ctx, body.Info); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5ModifyUpdateAgent(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UaHostID string         `json:"ua_host_id"`
		Info     map[string]any `json:"info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "modifyUpdateAgent", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ModifyUpdateAgent(ctx, body.UaHostID, body.Info); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5UnregisterUpdateAgent(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UaHostID string `json:"ua_host_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "unregisterUpdateAgent", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().UnregisterUpdateAgent(ctx, body.UaHostID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetUpdateAgentInfoNative(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UaHostID string `json:"ua_host_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetUpdateAgentInfoNative(ctx, body.UaHostID)
	})
}

func (h *Handler) serveW5GetUpdateAgentsDisplayInfoForHost(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		HostID string `json:"host_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetUpdateAgentsDisplayInfoForHost(ctx, body.HostID)
	})
}

func (h *Handler) serveW5RegisterDmzGateway(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Info map[string]any `json:"info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "registerDmzGateway", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().RegisterDmzGateway(ctx, body.Info); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5RemoveUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		BundleIDs []string `json:"bundle_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "removeUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().RemoveUpdates(ctx, body.BundleIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5CancelRemoveUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "removeUpdatesCancel", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelRemoveUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5UpdateComponentsAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params    map[string]any `json:"params"`
		RequestID string         `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().UpdateComponentsAsync(ctx, body.Params, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5AsyncUpdateComponents(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "asyncUpdate", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().AsyncUpdateComponents(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5StopComponentUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
		Wait      bool   `json:"wait"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "stop", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().StopComponentUpdates(ctx, body.RequestID, body.Wait); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5DownloadDistributiveAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/distributives/{ref}/download-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		ExtendedSettings map[string]any `json:"extended_settings"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "downloadDistributiveAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().DownloadDistributiveAsync(ctx, refID, body.ExtendedSettings)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5CancelDownloadDistributive(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelDownloadDistributive", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelDownloadDistributive(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetDownloadDistributiveResult(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetDownloadDistributiveResult(ctx, body.RequestID)
	})
}

func (h *Handler) serveW5ChangeCreatePackage(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ToCreate    []int64        `json:"to_create"`
		NotToCreate []int64        `json:"not_to_create"`
		Params      map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "changeCreatePackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ChangeCreatePackage(ctx, body.ToCreate, body.NotToCreate, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5GetEulasIDsForPatchPrerequisites(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/vapm/patches/{ref}/eula-ids", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		PatchGlobalID int64 `json:"patch_global_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetEulasIDsForPatchPrerequisites(ctx, body.PatchGlobalID, refID)
	})
}

func (h *Handler) serveW5GetSupportedLcidsForPatchPrerequisites(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PatchGlobalID int64 `json:"patch_global_id"`
		OriginalLcid  int   `json:"original_lcid"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetSupportedLcidsForPatchPrerequisites(ctx, body.PatchGlobalID, body.OriginalLcid)
	})
}

func (h *Handler) serveW5DownloadPatchAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PatchGlobalID int64  `json:"patch_global_id"`
		Lcid          int    `json:"lcid"`
		RequestID     string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "downloadPatchAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DownloadPatchAsync(ctx, body.PatchGlobalID, body.Lcid, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5CancelDownloadPatch(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelDownloadPatch", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelDownloadPatch(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetDownloadPatchResult(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetDownloadPatchResult(ctx, body.RequestID)
	})
}

func (h *Handler) serveW5GetDownloadPatchDataChunk(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
		StartPos  int    `json:"start_pos"`
		MaxSize   int    `json:"max_size"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "getDownloadPatchDataChunk", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		data, err := h.client.Delivery().GetDownloadPatchDataChunk(ctx, body.RequestID, body.StartPos, body.MaxSize)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"data": data}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5DeleteFilesForUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteFilesForUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DeleteFilesForUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5DeleteFilesForAllMicrosoftUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteFilesForAllMicrosoftUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DeleteFilesForAllMicrosoftUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5DeleteFilesForAll3rdPartyUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteFilesForAll3rdPartyUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DeleteFilesForAll3rdPartyUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5DeleteFilesForAllUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteFilesForAllUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DeleteFilesForAllUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5CancelDeleteFilesForUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelDeleteFilesForUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelDeleteFilesForUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5InitiateVapmDownload(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UpdateSource int `json:"update_source"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "initiateDownload", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().InitiateVapmDownload(ctx, body.UpdateSource); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetUpdateSupportedLanguagesFilter(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UpdateSource int `json:"update_source"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetUpdateSupportedLanguagesFilter(ctx, body.UpdateSource)
	})
}

func (h *Handler) serveW5GetPendingRulesTasks(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPendingRulesTasks(ctx)
	})
}

func (h *Handler) serveW5ChangePatchApproval(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Updates       []any `json:"updates"`
		ApprovalState int   `json:"approval_state"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "changeApproval", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ChangePatchApproval(ctx, body.Updates, body.ApprovalState); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetEulasIDsForUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Updates []any `json:"updates"`
		Lcid    int   `json:"lcid"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetEulasIDsForUpdates(ctx, body.Updates, body.Lcid)
	})
}

func (h *Handler) serveW5GetVapmEulaParams(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/vapm/eulas/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetVapmEulaParams(ctx, int64(refID))
	})
}

func (h *Handler) serveW5GetVapmEulasInfo(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		EulaIDs []int64 `json:"eula_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "getEulasInfo", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().GetVapmEulasInfo(ctx, body.EulaIDs)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5AcceptVapmEulas(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		EulaIDs []int64 `json:"eula_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "acceptVapmEulas", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().AcceptVapmEulas(ctx, body.EulaIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5DeclineVapmEulas(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		EulaIDs []int64 `json:"eula_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "declineEulas", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DeclineVapmEulas(ctx, body.EulaIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5ChangeVulnerabilityIgnorance(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		VulnUID string `json:"vuln_uid"`
		HostID  string `json:"host_id"`
		Ignore  bool   `json:"ignore"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "changeVulnerabilityIgnorance", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ChangeVulnerabilityIgnorance(ctx, body.VulnUID, body.HostID, body.Ignore); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5SetPackagesToFixVulnerability(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		VulnUID  string         `json:"vuln_uid"`
		Packages []any          `json:"packages"`
		Params   map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setPackagesToFixVulnerability", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetPackagesToFixVulnerability(ctx, body.VulnUID, body.Packages, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetEulasIDsForVulnerabilitiesPatches(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Vulns []any `json:"vulns"`
		Lcid  int   `json:"lcid"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetEulasIDsForVulnerabilitiesPatches(ctx, body.Vulns, body.Lcid)
	})
}

func (h *Handler) serveW5GetEulasIDsForVulnerabilitiesPatches2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Vulns  []any          `json:"vulns"`
		Lcid   int            `json:"lcid"`
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetEulasIDsForVulnerabilitiesPatches2(ctx, body.Vulns, body.Lcid, body.Params)
	})
}

func (h *Handler) serveW5AddInvLicenseProduct(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Data map[string]any `json:"data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addLicenseProduct", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().AddInvLicenseProduct(ctx, body.Data)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5UpdateInvLicenseProduct(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/licenses/inventory/products/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindKey)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Data map[string]any `json:"data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateLicenseProduct", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().UpdateInvLicenseProduct(ctx, int64(refID), body.Data); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5AddInvLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Data map[string]any `json:"data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addLicenseKey", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().AddInvLicenseKey(ctx, body.Data)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveW5UpdateInvLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/licenses/inventory/keys/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindKey)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Data map[string]any `json:"data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateLicenseKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().UpdateInvLicenseKey(ctx, int64(refID), body.Data); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5DeleteInvLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/licenses/inventory/keys/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindKey)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "deleteLicenseKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().DeleteInvLicenseKey(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5SynchronizeLicInfo2(w *responseWriter, r *http.Request, requestID string) {
	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "synchronizeLicInfo2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().SynchronizeLicInfo2(ctx); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5TryToUninstallLicense(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Current bool `json:"current"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "tryToUnistallLicense", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().TryToUninstallLicense(ctx, body.Current); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5IsLicForSaasValid2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "isLicForSaasValid2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().IsLicForSaasValid2(ctx, body.KeyInfo)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5TryToInstallLicForSaas2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo   map[string]any `json:"key_info"`
		AsCurrent bool           `json:"as_current"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "tryToInstallLicForSaas2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().TryToInstallLicForSaas2(ctx, body.KeyInfo, body.AsCurrent); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5IsPCloudKey(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/licenses/pcloud/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().IsPCloudKey(ctx, refID)
	})
}

func (h *Handler) serveW5IsPCloudKey2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "isPCloudKey2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().IsPCloudKey2(ctx, body.KeyInfo)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5AcquireKeysForProductOnHost(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		HostName string `json:"host_name"`
		Product  string `json:"product"`
		Version  string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().AcquireKeysForProductOnHost(ctx, body.HostName, body.Product, body.Version)
	})
}

func (h *Handler) serveW5AcquireKeysForProductOnHost2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		HostName string `json:"host_name"`
		Product  string `json:"product"`
		Version  string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().AcquireKeysForProductOnHost2(ctx, body.HostName, body.Product, body.Version)
	})
}

func (h *Handler) serveW5GetKeyDataForHost(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Serial   string `json:"serial"`
		HostName string `json:"host_name"`
		Product  string `json:"product"`
		Version  string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().GetKeyDataForHost(ctx, body.Serial, body.HostName, body.Product, body.Version)
	})
}

func (h *Handler) serveW5InstallLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "installKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().InstallLicenseKey(ctx, body.KeyInfo); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5UninstallLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "uninstallKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().UninstallLicenseKey(ctx, body.KeyInfo); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5GetLicenseKeyData(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "getKeyData", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().GetLicenseKeyData(ctx, body.KeyInfo)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5EnumLicenseKeys(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Fields     []string       `json:"fields"`
		Order      []string       `json:"order"`
		Options    map[string]any `json:"options"`
		TimeoutSec int            `json:"timeout_sec"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "enumKeys", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().EnumLicenseKeys(ctx, body.Fields, body.Order, body.Options, body.TimeoutSec)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5AcquireKeyHosts(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		InData     map[string]any `json:"in_data"`
		Fields     []string       `json:"fields"`
		Order      []string       `json:"order"`
		Options    map[string]any `json:"options"`
		TimeoutSec int            `json:"timeout_sec"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "acquireKeyHosts", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().AcquireKeyHosts(ctx, body.InData, body.Fields, body.Order, body.Options, body.TimeoutSec)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5CheckSaasLicenseValid(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "checkIfSaasLicenseIsValid", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().CheckSaasLicenseValid(ctx, body.KeyInfo)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW5SaasTryToInstallLicense(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo   map[string]any `json:"key_info"`
		AsCurrent bool           `json:"as_current"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "saasTryToInstall", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().SaasTryToInstallLicense(ctx, body.KeyInfo, body.AsCurrent); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5SaasTryToUninstallLicense(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "saasTryToUninstall", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().SaasTryToUninstallLicense(ctx, body.KeyInfo); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5AdjustLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "adjustKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().AdjustLicenseKey(ctx, body.KeyInfo); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW5DownloadLicenseKeyFiles(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ActivationCode string `json:"activation_code"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "downloadKeyFiles", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().DownloadLicenseKeyFiles(ctx, body.ActivationCode)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}
