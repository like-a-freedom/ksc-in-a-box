package kscapi

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestW5DeliveryMethodPoliciesCompleteness(t *testing.T) {
	allMethods := []struct {
		path         string
		replayUnsafe bool
		ackOnly      bool
		rawDecode    bool
		allowNull    bool
	}{
		// FileManager (6)
		{W5MethodFileManagerSaveFile, true, true, false, false},
		{W5MethodFileManagerSetFileAttributes, true, true, false, false},
		{W5MethodFileManagerDeleteFile, true, true, false, false},
		{W5MethodFileManagerGetFiles, false, false, false, true},
		{W5MethodFileManagerGetFileData, false, false, false, false},
		{W5MethodFileManagerGetFileData2, false, false, false, false},

		// FilesAcceptor (2)
		{W5MethodFilesAcceptorInitiateFileUpload, true, false, true, false},
		{W5MethodFilesAcceptorCancelFileUpload, true, true, false, false},

		// KLEVerControl (4)
		{W5MethodKLEVerChangeCreatePackage, true, true, false, false},
		{W5MethodKLEVerDownloadDistributiveAsync, true, false, false, false},
		{W5MethodKLEVerCancelDownloadDistributive, true, true, false, false},
		{W5MethodKLEVerGetDownloadDistributiveResult, false, false, true, false},

		// PackagesApi (63)
		{W5MethodPackagesIsPackagePublished, false, false, false, false},
		{W5MethodPackagesPublishStandalone, true, false, false, false},
		{W5MethodPackagesPublishStandaloneForRemoteWeb, true, false, false, false},
		{W5MethodPackagesPublishMobileManifest, true, false, false, false},
		{W5MethodPackagesPrePublishMobile, true, false, false, false},
		{W5MethodPackagesPrePublishMobileForRemoteWeb, true, false, false, false},
		{W5MethodPackagesPublishMobile, true, true, false, false},
		{W5MethodPackagesUnpublishMobile, true, true, false, false},
		{W5MethodPackagesCancelRecordNewPackage, true, true, false, false},
		{W5MethodPackagesAllowSharedPrerequisitesInstall, true, true, false, false},
		{W5MethodPackagesResolvePackageLcid, true, true, false, false},
		{W5MethodPackagesGetUserAgreements, false, false, false, true},
		{W5MethodPackagesRecordVapmPackageAsync, true, false, false, false},
		{W5MethodPackagesGetPackages, false, false, false, true},
		{W5MethodPackagesRenamePackage, true, true, false, false},
		{W5MethodPackagesGetIntranetFolderForNewPackage, false, false, false, false},
		{W5MethodPackagesRecordNewPackage, true, false, false, false},
		{W5MethodPackagesRecordNewPackage2, true, false, false, false},
		{W5MethodPackagesRemovePackage, true, true, false, false},
		{W5MethodPackagesGetIntranetFolderForPackage, false, false, false, false},
		{W5MethodPackagesSSRead, false, false, false, false},
		{W5MethodPackagesSSWrite, true, true, false, false},
		{W5MethodPackagesSSSectionOperation, true, true, false, false},
		{W5MethodPackagesSSGetNames, false, false, false, true},
		{W5MethodPackagesRemovePackage2, true, false, true, false},
		{W5MethodPackagesGetLoginScript, false, false, false, false},
		{W5MethodPackagesGetLicenseKey, false, false, true, false},
		{W5MethodPackagesSetLicenseKey, true, true, false, false},
		{W5MethodPackagesReadPkgCfgFile, false, false, false, false},
		{W5MethodPackagesWritePkgCfgFile, true, true, false, false},
		{W5MethodPackagesReadKpdFile, false, false, false, false},
		{W5MethodPackagesGetKpdProfileString, false, false, false, false},
		{W5MethodPackagesWriteKpdProfileString, true, true, false, false},
		{W5MethodPackagesGetRebootOptionsEx, false, false, false, true},
		{W5MethodPackagesRecordNewPackageAsync, true, false, false, false},
		{W5MethodPackagesGetPackageInfo, false, false, false, false},
		{W5MethodPackagesGetIncompatibleAppsInfo, false, false, false, true},
		{W5MethodPackagesSetRemoveIncompatibleApps, true, false, false, false},
		{W5MethodPackagesCreateExecutablePkgAsync, true, false, false, false},
		{W5MethodPackagesCancelCreateExecutablePkg, true, true, false, false},
		{W5MethodPackagesGetExecutablePackages, false, false, false, true},
		{W5MethodPackagesDeleteExecutablePkg, true, true, false, false},
		{W5MethodPackagesGetPackages2, false, false, false, true},
		{W5MethodPackagesGetPackageInfo2, false, false, false, false},
		{W5MethodPackagesUpdateBasesInPackagesAsync, true, false, false, false},
		{W5MethodPackagesCancelUpdateBasesInPackages, true, true, false, false},
		{W5MethodPackagesRetranslateToVServerAsync, true, false, false, false},
		{W5MethodPackagesGetMoveRuleInfo, false, false, false, true},
		{W5MethodPackagesGetExecutablePkgFileAsync, true, false, false, false},
		{W5MethodPackagesCancelGetExecutablePkgFile, true, true, false, false},
		{W5MethodPackagesGetEulaText, false, false, true, false},
		{W5MethodPackagesAcceptEulas, true, true, false, false},
		{W5MethodPackagesResetDefaultServerSettings, true, false, false, false},
		{W5MethodPackagesAddExtendedSign, true, false, false, false},
		{W5MethodPackagesAddExtendedSignAsync, true, true, false, false},
		{W5MethodPackagesGetPackageInfoFromArchive, false, false, false, true},
		{W5MethodPackagesRecordNewPackage3, true, false, false, false},
		{W5MethodPackagesRecordNewPackage3Async, true, true, false, false},
		{W5MethodPackagesGetPackagePlugin, false, false, false, true},
		{W5MethodPackagesUpdateCleanerFileAsync2, true, false, false, false},
		{W5MethodPackagesCancelUpdateCleanerFileAsync, true, true, false, false},
		{W5MethodPackagesGetPackageInfo3, false, false, false, false},
		{W5MethodPackagesPublishStandaloneIos, true, false, false, false},

		// PatchParameters (5)
		{W5MethodPatchParametersGetTemplate, false, false, false, true},
		{W5MethodPatchParametersSetValues, true, true, false, false},
		{W5MethodPatchParametersGetValues, false, false, false, true},
		{W5MethodPatchParametersSetValuesByPkg, true, true, false, false},
		{W5MethodPatchParametersGetValuesByPkg, false, false, false, true},

		// AKPatches (2)
		{W5MethodAKPatchesApprovePatch, true, false, false, false},
		{W5MethodAKPatchesForbidPatch, true, false, false, false},

		// IVapmSrvService (1)
		{W5MethodIVapmSetProductAutoUpdateState, true, true, false, false},

		// TrafficManager (4)
		{W5MethodTrafficAddRestriction, true, false, false, false},
		{W5MethodTrafficUpdateRestriction, true, false, false, false},
		{W5MethodTrafficDeleteRestriction, true, true, false, false},
		{W5MethodTrafficGetRestrictions, false, false, true, false},

		// UaControl (10)
		{W5MethodUaGetAssignAutomatically, false, false, false, false},
		{W5MethodUaSetAssignAutomatically, true, true, false, false},
		{W5MethodUaGetDefaultRegistrationInfo, false, false, true, false},
		{W5MethodUaRegisterUpdateAgent, true, true, false, false},
		{W5MethodUaModifyUpdateAgent, true, true, false, false},
		{W5MethodUaUnregisterUpdateAgent, true, true, false, false},
		{W5MethodUaGetUpdateAgentInfo, false, false, true, false},
		{W5MethodUaGetDisplayInfoForHost, false, false, true, false},
		{W5MethodUaGetUpdateAgentsList, false, false, true, false},
		{W5MethodUaRegisterDmzGateway, true, true, false, false},

		// Updates (4)
		{W5MethodUpdatesGetInfo, false, false, false, true},
		{W5MethodUpdatesGetAvailableInfo, false, false, true, false},
		{W5MethodUpdatesRemove, true, false, false, false},
		{W5MethodUpdatesRemoveCancel, true, true, false, false},

		// UpdComps (3)
		{W5MethodUpdCompsUpdateAsync, true, true, false, false},
		{W5MethodUpdCompsAsyncUpdate, true, false, false, false},
		{W5MethodUpdCompsStop, true, true, false, false},

		// VapmControlApi (26)
		{W5MethodVapmGetEulasIdsForPatchPrereqs, false, false, true, false},
		{W5MethodVapmGetSupportedLcidsForPrereqs, false, false, true, false},
		{W5MethodVapmDownloadPatchAsync, true, true, false, false},
		{W5MethodVapmCancelDownloadPatch, true, true, false, false},
		{W5MethodVapmGetDownloadPatchResult, false, false, true, false},
		{W5MethodVapmGetDownloadPatchDataChunk, false, false, false, false},
		{W5MethodVapmDeleteFilesForUpdates, true, true, false, false},
		{W5MethodVapmDeleteFilesForAllMicrosoft, true, true, false, false},
		{W5MethodVapmDeleteFilesForAll3rdParty, true, true, false, false},
		{W5MethodVapmDeleteFilesForAllUpdates, true, true, false, false},
		{W5MethodVapmCancelDeleteFilesForUpdates, true, true, false, false},
		{W5MethodVapmGetAttributesSetVersionNum, false, false, false, false},
		{W5MethodVapmInitiateDownload, true, true, false, false},
		{W5MethodVapmGetUpdateSupportedLangFilter, false, false, true, false},
		{W5MethodVapmGetPendingRulesTasks, false, false, true, false},
		{W5MethodVapmChangeApproval, true, true, false, false},
		{W5MethodVapmGetEulasIdsForUpdates, false, false, true, false},
		{W5MethodVapmGetEulaParams, false, false, true, false},
		{W5MethodVapmGetEulasInfo, false, false, true, false},
		{W5MethodVapmAcceptEulas, true, true, false, false},
		{W5MethodVapmDeclineEulas, true, true, false, false},
		{W5MethodVapmChangeVulnerabilityIgnorance, true, true, false, false},
		{W5MethodVapmSetPackagesToFixVulnerability, true, true, false, false},
		{W5MethodVapmGetEulasIdsForVulnPatches, false, false, false, true},
		{W5MethodVapmGetEulasIdsForVulnPatches2, false, false, false, true},
		{W5MethodVapmIsVapmBaseReady, false, false, false, false},

		// InvLicenseProducts (7)
		{W5MethodInvLicGetProducts, false, false, false, true},
		{W5MethodInvLicAddProduct, true, false, false, false},
		{W5MethodInvLicUpdateProduct, true, true, false, false},
		{W5MethodInvLicDeleteProduct, true, true, false, false},
		{W5MethodInvLicAddKey, true, false, false, false},
		{W5MethodInvLicUpdateKey, true, true, false, false},
		{W5MethodInvLicDeleteKey, true, true, false, false},

		// LicenseInfoSync (9)
		{W5MethodLicenseInfoSyncSynchronize2, true, false, false, false},
		{W5MethodLicenseInfoSyncTryToUnistallLicense, true, true, false, false},
		{W5MethodLicenseInfoSyncIsLicForSaasValid2, true, true, false, false},
		{W5MethodLicenseInfoSyncTryToInstallSaas2, true, true, false, false},
		{W5MethodLicenseInfoSyncIsPCloudKey, false, false, false, false},
		{W5MethodLicenseInfoSyncIsPCloudKey2, false, false, false, false},
		{W5MethodLicenseInfoSyncAcquireKeysForProduct, false, false, true, false},
		{W5MethodLicenseInfoSyncAcquireKeys2, false, false, false, true},
		{W5MethodLicenseInfoSyncGetKeyDataForHost, false, false, false, true},

		// LicenseKeys (11)
		{W5MethodLicenseKeysInstallKey, true, false, false, false},
		{W5MethodLicenseKeysUninstallKey, true, true, false, false},
		{W5MethodLicenseKeysGetKeyData, false, false, false, true},
		{W5MethodLicenseKeysEnumKeys, true, false, true, false},
		{W5MethodLicenseKeysAcquireKeyHosts, true, false, true, false},
		{W5MethodLicenseKeysAcquireKeyUsageStatistics, false, false, false, true},
		{W5MethodLicenseKeysCheckIfSaasLicenseIsValid, true, true, false, false},
		{W5MethodLicenseKeysSaasTryToInstall, true, true, false, false},
		{W5MethodLicenseKeysSaasTryToUninstall, true, true, false, false},
		{W5MethodLicenseKeysAdjustKey, true, true, false, false},
		{W5MethodLicenseKeysDownloadKeyFiles, true, false, false, true},

		// LicensePolicy (3)
		{W5MethodLicensePolicyIsLimitedMode, false, false, false, false},
		{W5MethodLicensePolicyGetTotalLicenseCnt, false, false, false, false},
		{W5MethodLicensePolicyGetFreeLicenseCount, false, false, false, false},
	}

	if len(allMethods) != 160 {
		t.Fatalf("len(allMethods) = %d, want 160", len(allMethods))
	}

	policies := w5DeliveryMethodPolicies()
	if len(policies) != 160 {
		t.Fatalf("len(w5DeliveryMethodPolicies()) = %d, want 160", len(policies))
	}

	// Verify vendor typo preserved verbatim.
	if !strings.HasSuffix(W5MethodLicenseInfoSyncTryToUnistallLicense, ".TryToUnistallLicense") {
		t.Fatalf("vendor typo lost in W5MethodLicenseInfoSyncTryToUnistallLicense: %q", W5MethodLicenseInfoSyncTryToUnistallLicense)
	}

	var safe, unsafe int
	seen := make(map[string]bool, len(allMethods))
	for _, tc := range allMethods {
		if seen[tc.path] {
			t.Fatalf("duplicate method path %q", tc.path)
		}
		seen[tc.path] = true
		if !strings.HasPrefix(tc.path, "/api/v1.0/") || !strings.Contains(tc.path[len("/api/v1.0/"):], ".") {
			t.Fatalf("malformed method path %q", tc.path)
		}
		got, ok := policies[tc.path]
		if !ok {
			t.Fatalf("missing policy for %q", tc.path)
		}
		want := methodPolicy{
			replayUnsafe: tc.replayUnsafe,
			ackOnly:      tc.ackOnly,
			rawDecode:    tc.rawDecode,
			allowNull:    tc.allowNull,
		}
		if got != want {
			t.Errorf("%s policy = %+v, want %+v", tc.path, got, want)
		}
		if got.replayUnsafe {
			unsafe++
		} else {
			safe++
		}
	}
	if safe != 62 || unsafe != 98 {
		t.Fatalf("safe/unsafe split = %d/%d, want 62/98", safe, unsafe)
	}
}

func TestW5LiveErrorClassifiers(t *testing.T) {
	pkgMissing := &TransportError{Method: W5MethodPackagesGetIntranetFolderForPackage, PxgError: &PxgError{Module: "KLPKG", Code: 1342}}
	if !IsW5PackageNotFound(pkgMissing) {
		t.Fatal("expected KLPKG 1342 to classify as package not found")
	}
	pkgInfoMissing := &TransportError{Method: W5MethodPackagesGetPackageInfo2, PxgError: &PxgError{Module: "KLSTD", Code: 1186}}
	if !IsW5PackageNotFound(pkgInfoMissing) {
		t.Fatal("expected KLSTD 1186 on GetPackageInfo2 to classify as package not found")
	}
	otherMissing := &TransportError{Method: W5MethodUpdatesGetInfo, PxgError: &PxgError{Module: "KLSTD", Code: 1186}}
	if IsW5PackageNotFound(otherMissing) {
		t.Fatal("did not expect KLSTD 1186 on Updates.GetUpdatesInfo to classify as package not found")
	}

	if !IsW5PatchNotFound(&TransportError{Method: W5MethodPatchParametersGetTemplate, PxgError: &PxgError{Module: "VAPM", Code: 2653}}) {
		t.Fatal("expected VAPM 2653 to classify as patch not found")
	}
	if !IsW5UpdateAgentBadParams(&TransportError{Method: W5MethodUaGetUpdateAgentInfo, PxgError: &PxgError{Module: "FT", Code: 1682}}) {
		t.Fatal("expected FT 1682 to classify as UA bad params")
	}
	info3 := &TransportError{Method: W5MethodPackagesGetPackageInfo3, PxgError: &PxgError{Module: "KLSTD", Code: 1194}}
	if !IsW5PackageInfo3Unimplemented(info3) {
		t.Fatal("expected KLSTD 1194 on GetPackageInfo3 to classify as unimplemented")
	}
	if IsW5PackageInfo3Unimplemented(&TransportError{Method: W5MethodPackagesGetPackageInfo2, PxgError: &PxgError{Module: "KLSTD", Code: 1194}}) {
		t.Fatal("did not expect GetPackageInfo2 KLSTD 1194 to match IsW5PackageInfo3Unimplemented")
	}
}

func TestW5FilesAcceptorAndFileManagerCodecs(t *testing.T) {
	if _, err := BuildInitiateFileUploadRequest(true, 0); err == nil {
		t.Fatal("expected error for zero fileSize")
	}
	req, err := BuildInitiateFileUploadRequest(true, 4096)
	if err != nil || req["bIsArchive"] != true || req["qwFileSize"] != uint64(4096) {
		t.Fatalf("unexpected InitiateFileUpload request: %#v, err=%v", req, err)
	}
	resp, err := DecodeInitiateFileUploadResponse([]byte(`{"wstrFileId":"tmp-1","wstrUploadURL":"https://ksc.localhost:13299/upload/tmp-1"}`))
	if err != nil || resp.FileID != "tmp-1" || resp.UploadURL == "" {
		t.Fatalf("unexpected InitiateFileUploadResponse: %+v, err=%v", resp, err)
	}
	if _, err := DecodeInitiateFileUploadResponse([]byte(`{"wstrFileId":"tmp-1"}`)); !errors.Is(err, ErrMalformedResponse) {
		t.Fatalf("expected ErrMalformedResponse when wstrUploadURL missing, got %v", err)
	}
	if _, err := BuildFileManagerGetFileDataRequest("f1", -1, 10); err == nil {
		t.Fatal("expected error for negative offset")
	}
	if _, err := BuildFileManagerGetFileData2Request("f1", 0, 0); err == nil {
		t.Fatal("expected error for zero size")
	}
	raw := base64.StdEncoding.EncodeToString([]byte("hello-ksc"))
	env, err := DecodeEnvelope([]byte(fmt.Sprintf(`{"PxgRetVal":{"type":"binary","value":%q}}`, raw)))
	if err != nil {
		t.Fatalf("DecodeEnvelope failed: %v", err)
	}
	got, err := DecodeBinaryRetVal(env)
	if err != nil || string(got) != "hello-ksc" {
		t.Fatalf("DecodeBinaryRetVal = %q, err=%v", got, err)
	}
}

func TestW5PackagesAndPatchParametersCodecs(t *testing.T) {
	// GetPackages returns null when empty, GetPackages2 returns [].
	envNull, err := DecodeEnvelope([]byte(`{"PxgRetVal":null}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope null failed: %v", err)
	}
	if list, err := DecodePackagesList(envNull); err != nil || list != nil {
		t.Fatalf("DecodePackagesList(null) = %v, %v", list, err)
	}
	envEmpty, err := DecodeEnvelope([]byte(`{"PxgRetVal":[]}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope empty failed: %v", err)
	}
	if list, err := DecodePackagesList(envEmpty); err != nil || len(list) != 0 {
		t.Fatalf("DecodePackagesList([]) = %v, %v", list, err)
	}

	rm, err := DecodeRemovePackage2Response([]byte(`{"bResult":false,"pTasks":[{"task":"t1"}]}`))
	if err != nil || rm.Removed || len(rm.DependentTasks) != 1 {
		t.Fatalf("DecodeRemovePackage2Response = %+v, err=%v", rm, err)
	}

	// Secret hygiene: PackageLicenseKeyResult.String() must redact raw key bytes.
	keyRes, err := DecodePackageLicenseKeyResponse([]byte(fmt.Sprintf(`{"wstrKeyFileName":"lab.key","pMemoryChunk":{"type":"binary","value":%q}}`, base64.StdEncoding.EncodeToString([]byte("SUPER-SECRET-KEY")))))
	if err != nil {
		t.Fatalf("DecodePackageLicenseKeyResponse failed: %v", err)
	}
	if strings.Contains(keyRes.String(), "SUPER-SECRET-KEY") || !strings.Contains(keyRes.String(), "redacted") {
		t.Fatalf("PackageLicenseKeyResult.String() leaked key material: %s", keyRes.String())
	}

	eula, err := DecodeGetEulaTextResponse([]byte(`{"wstrEulaText":""}`))
	if err != nil || eula != "" {
		t.Fatalf("DecodeGetEulaTextResponse = %q, err=%v", eula, err)
	}

	// PatchParameters.GetValuesByPkg MUST serialize lowercase "packageId".
	byPkg, err := BuildPatchParametersByPkgRequest(42)
	if err != nil {
		t.Fatalf("BuildPatchParametersByPkgRequest failed: %v", err)
	}
	if _, hasCorrect := byPkg["packageId"]; !hasCorrect {
		t.Fatalf("expected lowercase packageId key, got %#v", byPkg)
	}
	if _, hasWrong := byPkg["packageID"]; hasWrong {
		t.Fatalf("must not emit uppercase packageID key: %#v", byPkg)
	}
}

func TestW5UaControlExplicitBoolAndRedaction(t *testing.T) {
	// Live trap: omitted bEnabled silently disables UA auto-assignment.
	reqTrue := BuildSetAssignUasAutomaticallyRequest(true)
	if v, ok := reqTrue["bEnabled"]; !ok || v != true {
		t.Fatalf("expected explicit bEnabled=true, got %#v", reqTrue)
	}
	reqFalse := BuildSetAssignUasAutomaticallyRequest(false)
	if v, ok := reqFalse["bEnabled"]; !ok || v != false {
		t.Fatalf("expected explicit bEnabled=false, got %#v", reqFalse)
	}

	raw := fmt.Sprintf(`{"pUaInfo":{"%s":{"type":"binary","value":"AAAA"},"UaPort":13000,"UaDistributePackages":true}}`, AttrUaMobileAuthCert)
	info, err := DecodeUaInfoOut([]byte(raw))
	if err != nil {
		t.Fatalf("DecodeUaInfoOut failed: %v", err)
	}
	if _, leaked := info[AttrUaMobileAuthCert]; leaked {
		t.Fatalf("DecodeUaInfoOut failed to strip %s", AttrUaMobileAuthCert)
	}
	if string(info["UaPort"]) != "13000" {
		t.Fatalf("expected UaPort=13000, got %s", info["UaPort"])
	}
}

func TestW5UpdatesLiveResponseShapes(t *testing.T) {
	liveUpdates := `{
		"PxgRetVal": [
			{
				"type": "params",
				"value": {
					"ChangeStatus": "Unchanged",
					"CompId": "HIPS2",
					"Component": "HIPS2",
					"ComponentList": ["HIPS2"],
					"Date": {"type": "datetime", "value": "2026-12-26T04:21:00Z"},
					"FileName": "Host Intrusion Prevention",
					"Index": "index/umeta.xml",
					"KLUPDSRV_BUNDLE_DWL_DATE": {"type": "datetime", "value": "2026-12-18T08:50:12Z"},
					"KLUPDSRV_BUNDLE_ID": "Host Intrusion Prevention Updates for Host Intrusion Prevention",
					"KLUPDSRV_BUNDLE_TYPE_DESCR": "Updates for Host Intrusion Prevention",
					"RelativeSrvPath": "updates/hips/ckl3/",
					"Size": {"type": "long", "value": 2230791},
					"Type": "Desc"
				}
			}
		]
	}`
	env, err := DecodeEnvelope([]byte(liveUpdates))
	if err != nil {
		t.Fatalf("DecodeEnvelope failed: %v", err)
	}
	bundles, err := DecodeUpdatesInfo(env)
	if err != nil || len(bundles) != 1 {
		t.Fatalf("DecodeUpdatesInfo = %+v, err=%v", bundles, err)
	}
	if bundles[0].CompID != "HIPS2" || !bundles[0].HasSize || bundles[0].Size != 2230791 || !bundles[0].HasDate {
		t.Fatalf("unexpected UpdateBundleInfo: %+v", bundles[0])
	}

	liveAvail := `{
		"pAvailableUpdateComps": {
			"KLUpdates": [
				{
					"type": "params",
					"value": {
						"AppId": "",
						"AppSuperId": "",
						"CompId": "AVS",
						"Descr": "Description of viruses",
						"Name": "Anti-virus databases"
					}
				}
			]
		}
	}`
	comps, err := DecodeAvailableUpdatesInfo([]byte(liveAvail))
	if err != nil || len(comps) != 1 || comps[0].CompID != "AVS" || comps[0].Name != "Anti-virus databases" {
		t.Fatalf("DecodeAvailableUpdatesInfo = %+v, err=%v", comps, err)
	}
}

func TestW5VapmAndLicensingLiveShapesAndGuards(t *testing.T) {
	langs, err := DecodeVapmInt64SliceOut([]byte(`{"pSupportedLanguages":[1025,1033,1049]}`), "pSupportedLanguages")
	if err != nil || len(langs) != 3 || langs[1] != 1033 {
		t.Fatalf("DecodeVapmInt64SliceOut = %v, err=%v", langs, err)
	}
	if tasks, err := DecodeVapmStringSliceOut([]byte(`{"pTasksIds":null}`), "pTasksIds"); err != nil || tasks != nil {
		t.Fatalf("DecodeVapmStringSliceOut(null) = %v, err=%v", tasks, err)
	}
	eulaNull, err := DecodeVapmEulaParams([]byte(`{"pEulaParams":null}`))
	if err != nil || eulaNull != nil {
		t.Fatalf("DecodeVapmEulaParams(null) = %+v, err=%v", eulaNull, err)
	}
	eula, err := DecodeVapmEulaParams([]byte(`{"pEulaParams":{"nLCID":1033,"nSource":4,"strEULA":"EULA text"}}`))
	if err != nil || eula == nil || eula.LCID != 1033 || eula.Source != 4 || eula.EULA != "EULA text" {
		t.Fatalf("DecodeVapmEulaParams = %+v, err=%v", eula, err)
	}
	if info, err := DecodeVapmEulasInfo([]byte(`{"pEulasInfo":null}`)); err != nil || info != nil {
		t.Fatalf("DecodeVapmEulasInfo(null) = %v, err=%v", info, err)
	}

	// LicenseKeys.EnumKeys rejects empty pFields (live KLSTD 1187 vecFields trap).
	if _, err := BuildLicenseEnumKeysRequest(nil, nil, nil, 30); err == nil {
		t.Fatal("expected error for empty pFields")
	}
	enumResp, err := DecodeLicenseEnumResponse([]byte(`{"lKeyCount":0,"wstrIterator":"D74ED08FFABFB1EBE4125A4C597CB64B"}`))
	if err != nil || enumResp.KeyCount != 0 || enumResp.Iterator == "" {
		t.Fatalf("DecodeLicenseEnumResponse = %+v, err=%v", enumResp, err)
	}

	statsEnv, err := DecodeEnvelope([]byte(`{
		"PxgRetVal": [{
			"type": "params",
			"value": {
				"KLLICSRV_ST_ACTIVE_HOST_COUNT": 0,
				"KLLICSRV_ST_HOST_COUNT": 0,
				"KLLICSRV_ST_IOSMDM_DEV_COUNT": 0,
				"KLLICSRV_ST_KESMOB_DEV_COUNT": 0,
				"KLLICSRV_ST_VSERVER_ID": 0,
				"KLLICSRV_ST_VSERVER_NAME": ""
			}
		}]
	}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope stats failed: %v", err)
	}
	stats, err := DecodeLicenseUsageStatistics(statsEnv)
	if err != nil || len(stats) != 1 || stats[0].VServerID != 0 {
		t.Fatalf("DecodeLicenseUsageStatistics = %+v, err=%v", stats, err)
	}

	// LicenseInfoSync.HostProductKeys.String() redacts key strings.
	hk, err := DecodeHostProductKeysOut([]byte(`{"wstrActiveKey":"SECRET-ACTIVE","wstrReservedKey":""}`))
	if err != nil {
		t.Fatalf("DecodeHostProductKeysOut failed: %v", err)
	}
	if strings.Contains(hk.String(), "SECRET-ACTIVE") || !strings.Contains(hk.String(), "HasActive:true") {
		t.Fatalf("HostProductKeys.String() leaked secret: %s", hk.String())
	}

	// InvLicenseProducts live empty response.
	ilpEnv, err := DecodeEnvelope([]byte(`{"PxgRetVal":{"KLINVLIC_LIC_PRODUCTS_ARRAY":[]}}`))
	if err != nil {
		t.Fatalf("DecodeEnvelope inv lic failed: %v", err)
	}
	if prods, err := DecodeInvLicenseProducts(ilpEnv); err != nil || len(prods) != 0 {
		t.Fatalf("DecodeInvLicenseProducts = %v, err=%v", prods, err)
	}

	// LicensePolicy valid functionality IDs verified live: 1, 2, 4, 5.
	for _, valid := range []uint32{1, 2, 4, 5} {
		if !IsValidLicenseFunctionality(valid) {
			t.Errorf("expected nFunctionality=%d to be valid", valid)
		}
		if _, err := BuildLicensePolicyRequest(valid); err != nil {
			t.Errorf("BuildLicensePolicyRequest(%d) failed: %v", valid, err)
		}
	}
	for _, invalid := range []uint32{0, 3, 6, 7, 10} {
		if IsValidLicenseFunctionality(invalid) {
			t.Errorf("expected nFunctionality=%d to be invalid", invalid)
		}
		if _, err := BuildLicensePolicyRequest(invalid); err == nil {
			t.Errorf("expected BuildLicensePolicyRequest(%d) error", invalid)
		}
	}
}
