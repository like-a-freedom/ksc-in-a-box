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
		{MethodFileManagerSaveFile, true, true, false, false},
		{MethodFileManagerSetFileAttributes, true, true, false, false},
		{MethodFileManagerDeleteFile, true, true, false, false},
		{MethodFileManagerGetFiles, false, false, false, true},
		{MethodFileManagerGetFileData, false, false, false, false},
		{MethodFileManagerGetFileData2, false, false, false, false},

		// FilesAcceptor (2)
		{MethodFilesAcceptorInitiateFileUpload, true, false, true, false},
		{MethodFilesAcceptorCancelFileUpload, true, true, false, false},

		// KLEVerControl (4)
		{MethodKLEVerChangeCreatePackage, true, true, false, false},
		{MethodKLEVerDownloadDistributiveAsync, true, false, false, false},
		{MethodKLEVerCancelDownloadDistributive, true, true, false, false},
		{MethodKLEVerGetDownloadDistributiveResult, false, false, true, false},

		// PackagesApi (63)
		{MethodPackagesIsPackagePublished, false, false, false, false},
		{MethodPackagesPublishStandalone, true, false, false, false},
		{MethodPackagesPublishStandaloneForRemoteWeb, true, false, false, false},
		{MethodPackagesPublishMobileManifest, true, false, false, false},
		{MethodPackagesPrePublishMobile, true, false, false, false},
		{MethodPackagesPrePublishMobileForRemoteWeb, true, false, false, false},
		{MethodPackagesPublishMobile, true, true, false, false},
		{MethodPackagesUnpublishMobile, true, true, false, false},
		{MethodPackagesCancelRecordNewPackage, true, true, false, false},
		{MethodPackagesAllowSharedPrerequisitesInstall, true, true, false, false},
		{MethodPackagesResolvePackageLcid, true, true, false, false},
		{MethodPackagesGetUserAgreements, false, false, false, true},
		{MethodPackagesRecordVapmPackageAsync, true, false, false, false},
		{MethodPackagesGetPackages, false, false, false, true},
		{MethodPackagesRenamePackage, true, true, false, false},
		{MethodPackagesGetIntranetFolderForNewPackage, false, false, false, false},
		{MethodPackagesRecordNewPackage, true, false, false, false},
		{MethodPackagesRecordNewPackage2, true, false, false, false},
		{MethodPackagesRemovePackage, true, true, false, false},
		{MethodPackagesGetIntranetFolderForPackage, false, false, false, false},
		{MethodPackagesSSRead, false, false, false, false},
		{MethodPackagesSSWrite, true, true, false, false},
		{MethodPackagesSSSectionOperation, true, true, false, false},
		{MethodPackagesSSGetNames, false, false, false, true},
		{MethodPackagesRemovePackage2, true, false, true, false},
		{MethodPackagesGetLoginScript, false, false, false, false},
		{MethodPackagesGetLicenseKey, false, false, true, false},
		{MethodPackagesSetLicenseKey, true, true, false, false},
		{MethodPackagesReadPkgCfgFile, false, false, false, false},
		{MethodPackagesWritePkgCfgFile, true, true, false, false},
		{MethodPackagesReadKpdFile, false, false, false, false},
		{MethodPackagesGetKpdProfileString, false, false, false, false},
		{MethodPackagesWriteKpdProfileString, true, true, false, false},
		{MethodPackagesGetRebootOptionsEx, false, false, false, true},
		{MethodPackagesRecordNewPackageAsync, true, false, false, false},
		{MethodPackagesGetPackageInfo, false, false, false, false},
		{MethodPackagesGetIncompatibleAppsInfo, false, false, false, true},
		{MethodPackagesSetRemoveIncompatibleApps, true, false, false, false},
		{MethodPackagesCreateExecutablePkgAsync, true, false, false, false},
		{MethodPackagesCancelCreateExecutablePkg, true, true, false, false},
		{MethodPackagesGetExecutablePackages, false, false, false, true},
		{MethodPackagesDeleteExecutablePkg, true, true, false, false},
		{MethodPackagesGetPackages2, false, false, false, true},
		{MethodPackagesGetPackageInfo2, false, false, false, false},
		{MethodPackagesUpdateBasesInPackagesAsync, true, false, false, false},
		{MethodPackagesCancelUpdateBasesInPackages, true, true, false, false},
		{MethodPackagesRetranslateToVServerAsync, true, false, false, false},
		{MethodPackagesGetMoveRuleInfo, false, false, false, true},
		{MethodPackagesGetExecutablePkgFileAsync, true, false, false, false},
		{MethodPackagesCancelGetExecutablePkgFile, true, true, false, false},
		{MethodPackagesGetEulaText, false, false, true, false},
		{MethodPackagesAcceptEulas, true, true, false, false},
		{MethodPackagesResetDefaultServerSettings, true, false, false, false},
		{MethodPackagesAddExtendedSign, true, false, false, false},
		{MethodPackagesAddExtendedSignAsync, true, true, false, false},
		{MethodPackagesGetPackageInfoFromArchive, false, false, false, true},
		{MethodPackagesRecordNewPackage3, true, false, false, false},
		{MethodPackagesRecordNewPackage3Async, true, true, false, false},
		{MethodPackagesGetPackagePlugin, false, false, false, true},
		{MethodPackagesUpdateCleanerFileAsync2, true, false, false, false},
		{MethodPackagesCancelUpdateCleanerFileAsync, true, true, false, false},
		{MethodPackagesGetPackageInfo3, false, false, false, false},
		{MethodPackagesPublishStandaloneIos, true, false, false, false},

		// PatchParameters (5)
		{MethodPatchParametersGetTemplate, false, false, false, true},
		{MethodPatchParametersSetValues, true, true, false, false},
		{MethodPatchParametersGetValues, false, false, false, true},
		{MethodPatchParametersSetValuesByPkg, true, true, false, false},
		{MethodPatchParametersGetValuesByPkg, false, false, false, true},

		// AKPatches (2)
		{MethodAKPatchesApprovePatch, true, false, false, false},
		{MethodAKPatchesForbidPatch, true, false, false, false},

		// IVapmSrvService (1)
		{MethodIVapmSetProductAutoUpdateState, true, true, false, false},

		// TrafficManager (4)
		{MethodTrafficAddRestriction, true, false, false, false},
		{MethodTrafficUpdateRestriction, true, false, false, false},
		{MethodTrafficDeleteRestriction, true, true, false, false},
		{MethodTrafficGetRestrictions, false, false, true, false},

		// UaControl (10)
		{MethodUaGetAssignAutomatically, false, false, false, false},
		{MethodUaSetAssignAutomatically, true, true, false, false},
		{MethodUaGetDefaultRegistrationInfo, false, false, true, false},
		{MethodUaRegisterUpdateAgent, true, true, false, false},
		{MethodUaModifyUpdateAgent, true, true, false, false},
		{MethodUaUnregisterUpdateAgent, true, true, false, false},
		{MethodUaGetUpdateAgentInfo, false, false, true, false},
		{MethodUaGetDisplayInfoForHost, false, false, true, false},
		{MethodUaGetUpdateAgentsList, false, false, true, false},
		{MethodUaRegisterDmzGateway, true, true, false, false},

		// Updates (4)
		{MethodUpdatesGetInfo, false, false, false, true},
		{MethodUpdatesGetAvailableInfo, false, false, true, false},
		{MethodUpdatesRemove, true, false, false, false},
		{MethodUpdatesRemoveCancel, true, true, false, false},

		// UpdComps (3)
		{MethodUpdCompsUpdateAsync, true, true, false, false},
		{MethodUpdCompsAsyncUpdate, true, false, false, false},
		{MethodUpdCompsStop, true, true, false, false},

		// VapmControlApi (26)
		{MethodVapmGetEulasIdsForPatchPrereqs, false, false, true, false},
		{MethodVapmGetSupportedLcidsForPrereqs, false, false, true, false},
		{MethodVapmDownloadPatchAsync, true, true, false, false},
		{MethodVapmCancelDownloadPatch, true, true, false, false},
		{MethodVapmGetDownloadPatchResult, false, false, true, false},
		{MethodVapmGetDownloadPatchDataChunk, false, false, true, false},
		{MethodVapmDeleteFilesForUpdates, true, true, false, false},
		{MethodVapmDeleteFilesForAllMicrosoft, true, true, false, false},
		{MethodVapmDeleteFilesForAll3rdParty, true, true, false, false},
		{MethodVapmDeleteFilesForAllUpdates, true, true, false, false},
		{MethodVapmCancelDeleteFilesForUpdates, true, true, false, false},
		{MethodVapmGetAttributesSetVersionNum, false, false, false, false},
		{MethodVapmInitiateDownload, true, true, false, false},
		{MethodVapmGetUpdateSupportedLangFilter, false, false, true, false},
		{MethodVapmGetPendingRulesTasks, false, false, true, false},
		{MethodVapmChangeApproval, true, true, false, false},
		{MethodVapmGetEulasIdsForUpdates, false, false, true, false},
		{MethodVapmGetEulaParams, false, false, true, false},
		{MethodVapmGetEulasInfo, false, false, true, false},
		{MethodVapmAcceptEulas, true, true, false, false},
		{MethodVapmDeclineEulas, true, true, false, false},
		{MethodVapmChangeVulnerabilityIgnorance, true, true, false, false},
		{MethodVapmSetPackagesToFixVulnerability, true, true, false, false},
		{MethodVapmGetEulasIdsForVulnPatches, false, false, false, true},
		{MethodVapmGetEulasIdsForVulnPatches2, false, false, false, true},
		{MethodVapmIsVapmBaseReady, false, false, false, false},

		// InvLicenseProducts (7)
		{MethodInvLicGetProducts, false, false, false, true},
		{MethodInvLicAddProduct, true, false, false, false},
		{MethodInvLicUpdateProduct, true, true, false, false},
		{MethodInvLicDeleteProduct, true, true, false, false},
		{MethodInvLicAddKey, true, false, false, false},
		{MethodInvLicUpdateKey, true, true, false, false},
		{MethodInvLicDeleteKey, true, true, false, false},

		// LicenseInfoSync (9)
		{MethodLicenseInfoSyncSynchronize2, true, false, false, false},
		{MethodLicenseInfoSyncTryToUnistallLicense, true, true, false, false},
		{MethodLicenseInfoSyncIsLicForSaasValid2, true, true, false, false},
		{MethodLicenseInfoSyncTryToInstallSaas2, true, true, false, false},
		{MethodLicenseInfoSyncIsPCloudKey, false, false, false, false},
		{MethodLicenseInfoSyncIsPCloudKey2, false, false, false, false},
		{MethodLicenseInfoSyncAcquireKeysForProduct, false, false, true, false},
		{MethodLicenseInfoSyncAcquireKeys2, false, false, false, true},
		{MethodLicenseInfoSyncGetKeyDataForHost, false, false, false, true},

		// LicenseKeys (11)
		{MethodLicenseKeysInstallKey, true, false, false, false},
		{MethodLicenseKeysUninstallKey, true, true, false, false},
		{MethodLicenseKeysGetKeyData, false, false, false, true},
		{MethodLicenseKeysEnumKeys, true, false, true, false},
		{MethodLicenseKeysAcquireKeyHosts, true, false, true, false},
		{MethodLicenseKeysAcquireKeyUsageStatistics, false, false, false, true},
		{MethodLicenseKeysCheckIfSaasLicenseIsValid, true, true, false, false},
		{MethodLicenseKeysSaasTryToInstall, true, true, false, false},
		{MethodLicenseKeysSaasTryToUninstall, true, true, false, false},
		{MethodLicenseKeysAdjustKey, true, true, false, false},
		{MethodLicenseKeysDownloadKeyFiles, true, false, false, true},

		// LicensePolicy (3)
		{MethodLicensePolicyIsLimitedMode, false, false, false, false},
		{MethodLicensePolicyGetTotalLicenseCnt, false, false, false, false},
		{MethodLicensePolicyGetFreeLicenseCount, false, false, false, false},
	}

	if len(allMethods) != 160 {
		t.Fatalf("len(allMethods) = %d, want 160", len(allMethods))
	}

	policies := deliveryMethodPolicies()
	if len(policies) != 160 {
		t.Fatalf("len(deliveryMethodPolicies()) = %d, want 160", len(policies))
	}

	// Verify vendor typo preserved verbatim.
	if !strings.HasSuffix(MethodLicenseInfoSyncTryToUnistallLicense, ".TryToUnistallLicense") {
		t.Fatalf("vendor typo lost in MethodLicenseInfoSyncTryToUnistallLicense: %q", MethodLicenseInfoSyncTryToUnistallLicense)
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
	pkgMissing := &TransportError{Method: MethodPackagesGetIntranetFolderForPackage, PxgError: &PxgError{Module: "KLPKG", Code: 1342}}
	if !IsPackageNotFound(pkgMissing) {
		t.Fatal("expected KLPKG 1342 to classify as package not found")
	}
	pkgInfoMissing := &TransportError{Method: MethodPackagesGetPackageInfo2, PxgError: &PxgError{Module: "KLSTD", Code: 1186}}
	if !IsPackageNotFound(pkgInfoMissing) {
		t.Fatal("expected KLSTD 1186 on GetPackageInfo2 to classify as package not found")
	}
	otherMissing := &TransportError{Method: MethodUpdatesGetInfo, PxgError: &PxgError{Module: "KLSTD", Code: 1186}}
	if IsPackageNotFound(otherMissing) {
		t.Fatal("did not expect KLSTD 1186 on Updates.GetUpdatesInfo to classify as package not found")
	}

	if !IsPatchNotFound(&TransportError{Method: MethodPatchParametersGetTemplate, PxgError: &PxgError{Module: "VAPM", Code: 2653}}) {
		t.Fatal("expected VAPM 2653 to classify as patch not found")
	}
	if !IsUpdateAgentBadParams(&TransportError{Method: MethodUaGetUpdateAgentInfo, PxgError: &PxgError{Module: "FT", Code: 1682}}) {
		t.Fatal("expected FT 1682 to classify as UA bad params")
	}
	info3 := &TransportError{Method: MethodPackagesGetPackageInfo3, PxgError: &PxgError{Module: "KLSTD", Code: 1194}}
	if !IsPackageInfo3Unimplemented(info3) {
		t.Fatal("expected KLSTD 1194 on GetPackageInfo3 to classify as unimplemented")
	}
	if IsPackageInfo3Unimplemented(&TransportError{Method: MethodPackagesGetPackageInfo2, PxgError: &PxgError{Module: "KLSTD", Code: 1194}}) {
		t.Fatal("did not expect GetPackageInfo2 KLSTD 1194 to match IsPackageInfo3Unimplemented")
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
