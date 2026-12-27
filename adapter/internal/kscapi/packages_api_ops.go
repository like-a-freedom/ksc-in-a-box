package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) ListPackages(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodPackagesGetPackages, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodePackagesList(env)
		return derr
	})
	return out, err
}

func (c *Client) ListPackages2(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodPackagesGetPackages2, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodePackagesList(env)
		return derr
	})
	return out, err
}

func (c *Client) GetPackageInfo(ctx context.Context, budget *Budget, packageID int64) (map[string]jsontext.Value, error) {
	req, err := BuildPackageIDRequest(packageID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetPackageInfo, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) GetPackageInfo2(ctx context.Context, budget *Budget, packageID int64) (map[string]jsontext.Value, error) {
	req, err := BuildPackageIDRequest(packageID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetPackageInfo2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) ListExecutablePackages(ctx context.Context, budget *Budget) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodPackagesGetExecutablePackages, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) DeletePackage(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := BuildPackageIDRequest(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesRemovePackage, req)
}

func (c *Client) RenamePackage(ctx context.Context, budget *Budget, packageID int64, newName string) error {
	req, err := BuildRenamePackageRequest(packageID, newName)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesRenamePackage, req)
}

func (c *Client) DeleteExecutablePackage(ctx context.Context, budget *Budget, pkgExecID int64) error {
	req, err := BuildPkgExecIDRequest(pkgExecID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesDeleteExecutablePkg, req)
}

func (c *Client) IsPackagePublished(ctx context.Context, budget *Budget, pkgExecID int64) (bool, error) {
	req, err := BuildPkgExecIDRequest(pkgExecID)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, MethodPackagesIsPackagePublished, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) PublishStandalonePackage(ctx context.Context, budget *Budget, publish bool, pkgExecID int64) error {
	req, err := BuildPublishStandaloneRequest(publish, pkgExecID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesPublishStandalone, req)
}

func (c *Client) PublishStandalonePackageForRemoteWebSrv(ctx context.Context, budget *Budget, publish bool, pkgExecID int64, webSrvHostID string) error {
	req, err := BuildPublishStandaloneRemoteRequest(publish, pkgExecID, webSrvHostID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesPublishStandaloneForRemoteWeb, req)
}

func (c *Client) PublishMobileManifest(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesPublishMobileManifest, req)
}

func (c *Client) PrePublishMobilePackage(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesPrePublishMobile, req)
}

func (c *Client) PrePublishMobilePackageForRemoteWebSrv(ctx context.Context, budget *Budget, packageID int64, webSrvHostID string) error {
	if err := deliveryRequireNonEmpty("szwWebSrvHostId", webSrvHostID); err != nil {
		return err
	}
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	req["szwWebSrvHostId"] = webSrvHostID
	return c.CallAck(ctx, budget, MethodPackagesPrePublishMobileForRemoteWeb, req)
}

func (c *Client) PublishMobilePackage(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesPublishMobile, req)
}

func (c *Client) UnpublishMobilePackage(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesUnpublishMobile, req)
}

func (c *Client) PublishStandaloneIosPackage(ctx context.Context, budget *Budget, publish bool, pkgExecID int64) error {
	req, err := BuildPublishStandaloneRequest(publish, pkgExecID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesPublishStandaloneIos, req)
}

func (c *Client) CancelRecordNewPackage(ctx context.Context, budget *Budget, requestID string) error {
	if err := deliveryRequireNonEmpty("wstrRequestId", requestID); err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesCancelRecordNewPackage, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) AllowSharedPrerequisitesInstallation(ctx context.Context, budget *Budget, packageID int64, allow bool) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	req["bAllow"] = allow
	return c.CallAck(ctx, budget, MethodPackagesAllowSharedPrerequisitesInstall, req)
}

func (c *Client) ResolvePackageLcid(ctx context.Context, budget *Budget, packageID int64, lcid int) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	if lcid <= 0 {
		return deliveryRequirePositive("nLcid", int64(lcid))
	}
	req["nLcid"] = lcid
	return c.CallAck(ctx, budget, MethodPackagesResolvePackageLcid, req)
}

func (c *Client) GetUserAgreements(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodPackagesGetUserAgreements, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodePackagesList(env)
		return derr
	})
	return out, err
}

func (c *Client) RecordVapmPackageAsync(ctx context.Context, budget *Budget, fileID string, options map[string]any) (string, error) {
	req, err := BuildRecordNewPackage3Request(fileID, options)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesRecordVapmPackageAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetIntranetFolderForNewPackage(ctx context.Context, budget *Budget, productName, productVersion string) (string, error) {
	req, err := BuildIntranetFolderForNewPackageRequest(productName, productVersion)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetIntranetFolderForNewPackage, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetIntranetFolderForPackage(ctx context.Context, budget *Budget, packageID int64) (string, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetIntranetFolderForPackage, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) RecordNewPackage(ctx context.Context, budget *Budget, pkgName, fileID, folder, prodName, prodVer, dispName, dispVer string) (int64, error) {
	req, err := BuildRecordNewPackage2Request(pkgName, fileID, folder, prodName, prodVer, dispName, dispVer)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodPackagesRecordNewPackage, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) RecordNewPackage2(ctx context.Context, budget *Budget, pkgName, fileID, folder, prodName, prodVer, dispName, dispVer string) (int64, error) {
	req, err := BuildRecordNewPackage2Request(pkgName, fileID, folder, prodName, prodVer, dispName, dispVer)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodPackagesRecordNewPackage2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) RecordNewPackageAsync(ctx context.Context, budget *Budget, pkgName, fileID, folder, prodName, prodVer, dispName, dispVer string) (string, error) {
	req, err := BuildRecordNewPackage2Request(pkgName, fileID, folder, prodName, prodVer, dispName, dispVer)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesRecordNewPackageAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) RecordNewPackage3(ctx context.Context, budget *Budget, fileID string, options map[string]any) (int64, error) {
	req, err := BuildRecordNewPackage3Request(fileID, options)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodPackagesRecordNewPackage3, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) RecordNewPackage3Async(ctx context.Context, budget *Budget, fileID string, options map[string]any) (string, error) {
	req, err := BuildRecordNewPackage3Request(fileID, options)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesRecordNewPackage3Async, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) RemovePackage2(ctx context.Context, budget *Budget, packageID int64) (RemovePackage2Result, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return RemovePackage2Result{}, err
	}
	var out RemovePackage2Result
	err = c.CallRaw(ctx, budget, MethodPackagesRemovePackage2, req, func(body []byte) error {
		var derr error
		out, derr = DecodeRemovePackage2Response(body)
		return derr
	})
	return out, err
}

func (c *Client) GetPackageLoginScript(ctx context.Context, budget *Budget, packageID int64) (string, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetLoginScript, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetPackageLicenseKey(ctx context.Context, budget *Budget, packageID int64) (PackageLicenseKeyResult, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return PackageLicenseKeyResult{}, err
	}
	var out PackageLicenseKeyResult
	err = c.CallRaw(ctx, budget, MethodPackagesGetLicenseKey, req, func(body []byte) error {
		var derr error
		out, derr = DecodePackageLicenseKeyResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) SetPackageLicenseKey(ctx context.Context, budget *Budget, packageID int64, keyFileName string, data []byte, removeExisting bool) error {
	req, err := BuildPackageSetLicenseKeyRequest(packageID, keyFileName, data, removeExisting)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesSetLicenseKey, req)
}

func (c *Client) ReadPkgCfgFile(ctx context.Context, budget *Budget, packageID int64, fileName string) ([]byte, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return nil, err
	}
	if err := deliveryRequireNonEmpty("wstrFileName", fileName); err != nil {
		return nil, err
	}
	req["wstrFileName"] = fileName
	var out []byte
	err = c.CallEnvelope(ctx, budget, MethodPackagesReadPkgCfgFile, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBinaryRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) WritePkgCfgFile(ctx context.Context, budget *Budget, packageID int64, fileName string, data []byte) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	if err := deliveryRequireNonEmpty("wstrFileName", fileName); err != nil {
		return err
	}
	req["wstrFileName"] = fileName
	req["pData"] = deliveryEncodeBinary(data)
	return c.CallAck(ctx, budget, MethodPackagesWritePkgCfgFile, req)
}

func (c *Client) ReadKpdFile(ctx context.Context, budget *Budget, packageID int64) ([]byte, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallEnvelope(ctx, budget, MethodPackagesReadKpdFile, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBinaryRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetKpdProfileString(ctx context.Context, budget *Budget, packageID int64, profile, key string) (string, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return "", err
	}
	if err := deliveryRequireNonEmpty("wstrProfile", profile); err != nil {
		return "", err
	}
	if err := deliveryRequireNonEmpty("wstrKey", key); err != nil {
		return "", err
	}
	req["wstrProfile"] = profile
	req["wstrKey"] = key
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetKpdProfileString, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) WriteKpdProfileString(ctx context.Context, budget *Budget, packageID int64, profile, key, value string) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	if err := deliveryRequireNonEmpty("wstrProfile", profile); err != nil {
		return err
	}
	if err := deliveryRequireNonEmpty("wstrKey", key); err != nil {
		return err
	}
	req["wstrProfile"] = profile
	req["wstrKey"] = key
	req["wstrValue"] = value
	return c.CallAck(ctx, budget, MethodPackagesWriteKpdProfileString, req)
}

func (c *Client) GetPackageRebootOptions(ctx context.Context, budget *Budget, packageID int64) (map[string]jsontext.Value, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetRebootOptionsEx, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) GetIncompatibleAppsInfo(ctx context.Context, budget *Budget, packageID int64) ([]map[string]jsontext.Value, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return nil, err
	}
	var out []map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetIncompatibleAppsInfo, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackagesList(env)
		return derr
	})
	return out, err
}

func (c *Client) SetRemoveIncompatibleApps(ctx context.Context, budget *Budget, packageID int64, remove bool) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	req["bRemoveIncompatibleApps"] = remove
	return c.CallAck(ctx, budget, MethodPackagesSetRemoveIncompatibleApps, req)
}

func (c *Client) CreateExecutablePkgAsync(ctx context.Context, budget *Budget, packageID int64, options map[string]any) (string, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return "", err
	}
	req["pOptions"] = deliveryEnsureMap(options)
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesCreateExecutablePkgAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelCreateExecutablePkg(ctx context.Context, budget *Budget, requestID string) error {
	if err := deliveryRequireNonEmpty("wstrRequestId", requestID); err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesCancelCreateExecutablePkg, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) UpdateBasesInPackagesAsync(ctx context.Context, budget *Budget, packageIDs []int64) (string, error) {
	if len(packageIDs) == 0 {
		return "", deliveryRequirePositive("vecPackageIds", 0)
	}
	var out string
	err := c.CallEnvelope(ctx, budget, MethodPackagesUpdateBasesInPackagesAsync, map[string]any{"vecPackageIds": packageIDs}, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelUpdateBasesInPackages(ctx context.Context, budget *Budget, requestID string) error {
	if err := deliveryRequireNonEmpty("wstrRequestId", requestID); err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesCancelUpdateBasesInPackages, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) RetranslateToVServerAsync(ctx context.Context, budget *Budget, packageID int64, vServerID int64) (string, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return "", err
	}
	req["nVServerId"] = vServerID
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesRetranslateToVServerAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetPackageMoveRuleInfo(ctx context.Context, budget *Budget, ruleID int64) (map[string]jsontext.Value, error) {
	req, err := BuildPackageMoveRuleInfoRequest(ruleID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetMoveRuleInfo, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) GetExecutablePkgFileAsync(ctx context.Context, budget *Budget, pkgExecID int64) (string, error) {
	req, err := BuildPkgExecIDRequest(pkgExecID)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetExecutablePkgFileAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelGetExecutablePkgFile(ctx context.Context, budget *Budget, requestID string) error {
	if err := deliveryRequireNonEmpty("wstrRequestId", requestID); err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesCancelGetExecutablePkgFile, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) GetEulaText(ctx context.Context, budget *Budget, eulaID int64) (string, error) {
	req, err := BuildPackageEulaRequest(eulaID)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, MethodPackagesGetEulaText, req, func(body []byte) error {
		var derr error
		out, derr = DecodeGetEulaTextResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) AcceptPackageEulas(ctx context.Context, budget *Budget, eulaIDs []int64) error {
	req, err := BuildAcceptEulasRequest(eulaIDs)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesAcceptEulas, req)
}

func (c *Client) ResetDefaultServerSpecificSettings(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesResetDefaultServerSettings, req)
}

func (c *Client) AddExtendedSign(ctx context.Context, budget *Budget, packageID int64, signData []byte) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	req["pSignData"] = deliveryEncodeBinary(signData)
	return c.CallAck(ctx, budget, MethodPackagesAddExtendedSign, req)
}

func (c *Client) AddExtendedSignAsync(ctx context.Context, budget *Budget, packageID int64, signData []byte) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	req["pSignData"] = deliveryEncodeBinary(signData)
	return c.CallAck(ctx, budget, MethodPackagesAddExtendedSignAsync, req)
}

func (c *Client) GetPackageInfoFromArchive(ctx context.Context, budget *Budget, fileID string) (map[string]jsontext.Value, error) {
	if err := deliveryRequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodPackagesGetPackageInfoFromArchive, map[string]any{"wstrFileId": fileID}, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) GetPackagePlugin(ctx context.Context, budget *Budget, packageID int64) (map[string]jsontext.Value, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetPackagePlugin, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateCleanerFileAsync2(ctx context.Context, budget *Budget, packageID int64) (string, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPackagesUpdateCleanerFileAsync2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelUpdateCleanerFileAsync(ctx context.Context, budget *Budget, requestID string) error {
	if err := deliveryRequireNonEmpty("wstrRequestId", requestID); err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesCancelUpdateCleanerFileAsync, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) GetPackageInfo3(ctx context.Context, budget *Budget, packageID int64) (map[string]jsontext.Value, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPackagesGetPackageInfo3, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) PackageSSRead(ctx context.Context, budget *Budget, storageDescr, name, version, section string, timeoutMsec int) (map[string]jsontext.Value, error) {
	req, err := BuildPackageSSReadRequest(storageDescr, name, version, section, timeoutMsec)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodPackagesSSRead, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) PackageSSWrite(ctx context.Context, budget *Budget, storageDescr, name, version, section string, data map[string]any, timeoutMsec, opType int) error {
	req, err := BuildPackageSSWriteRequest(storageDescr, name, version, section, data, timeoutMsec, opType)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPackagesSSWrite, req)
}

func (c *Client) PackageSSSectionOperation(ctx context.Context, budget *Budget, storageDescr, name, version, section string, timeoutMsec, opType int) error {
	req, err := BuildPackageSSReadRequest(storageDescr, name, version, section, timeoutMsec)
	if err != nil {
		return err
	}
	req["nOperationType"] = opType
	return c.CallAck(ctx, budget, MethodPackagesSSSectionOperation, req)
}

func (c *Client) PackageSSGetNames(ctx context.Context, budget *Budget, storageDescr, name, version string, timeoutMsec int) ([]string, error) {
	req, err := BuildPackageSSReadRequest(storageDescr, name, version, "", timeoutMsec)
	if err != nil {
		return nil, err
	}
	delete(req, "wstrSection")
	var out []string
	err = c.CallEnvelope(ctx, budget, MethodPackagesSSGetNames, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringListResult(env.PxgRetVal)
		return derr
	})
	return out, err
}

func pkgIDPayload(packageID int64) (map[string]any, error) { return BuildPackageIDRequest(packageID) }
