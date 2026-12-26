package kscapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"encoding/json/jsontext"
)

// --- PackagesApi publish/record ---

func (c *Client) IsPackagePublished(ctx context.Context, budget *Budget, pkgExecID int64) (bool, error) {
	req, err := BuildPkgExecIDRequest(pkgExecID)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesIsPackagePublished, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) PublishStandalonePackage(ctx context.Context, budget *Budget, publish bool, pkgExecID int64) error {
	req, err := BuildPublishStandaloneRequest(publish, pkgExecID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesPublishStandalone, req)
}

func (c *Client) PublishStandalonePackageForRemoteWebSrv(ctx context.Context, budget *Budget, publish bool, pkgExecID int64, webSrvHostID string) error {
	req, err := BuildPublishStandaloneRemoteRequest(publish, pkgExecID, webSrvHostID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesPublishStandaloneForRemoteWeb, req)
}

func pkgIDPayload(packageID int64) (map[string]any, error) { return BuildPackageIDRequest(packageID) }

func (c *Client) PublishMobileManifest(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesPublishMobileManifest, req)
}

func (c *Client) PrePublishMobilePackage(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesPrePublishMobile, req)
}

func (c *Client) PrePublishMobilePackageForRemoteWebSrv(ctx context.Context, budget *Budget, packageID int64, webSrvHostID string) error {
	if err := w5RequireNonEmpty("szwWebSrvHostId", webSrvHostID); err != nil {
		return err
	}
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	req["szwWebSrvHostId"] = webSrvHostID
	return c.CallAck(ctx, budget, W5MethodPackagesPrePublishMobileForRemoteWeb, req)
}

func (c *Client) PublishMobilePackage(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesPublishMobile, req)
}

func (c *Client) UnpublishMobilePackage(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesUnpublishMobile, req)
}

func (c *Client) PublishStandaloneIosPackage(ctx context.Context, budget *Budget, publish bool, pkgExecID int64) error {
	req, err := BuildPublishStandaloneRequest(publish, pkgExecID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesPublishStandaloneIos, req)
}

func (c *Client) CancelRecordNewPackage(ctx context.Context, budget *Budget, requestID string) error {
	if err := w5RequireNonEmpty("wstrRequestId", requestID); err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesCancelRecordNewPackage, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) AllowSharedPrerequisitesInstallation(ctx context.Context, budget *Budget, packageID int64, allow bool) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	req["bAllow"] = allow
	return c.CallAck(ctx, budget, W5MethodPackagesAllowSharedPrerequisitesInstall, req)
}

func (c *Client) ResolvePackageLcid(ctx context.Context, budget *Budget, packageID int64, lcid int) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	if lcid <= 0 {
		return w5RequirePositive("nLcid", int64(lcid))
	}
	req["nLcid"] = lcid
	return c.CallAck(ctx, budget, W5MethodPackagesResolvePackageLcid, req)
}

func (c *Client) GetUserAgreements(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, W5MethodPackagesGetUserAgreements, map[string]any{}, func(env Envelope) error {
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesRecordVapmPackageAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetIntranetFolderForNewPackage, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetIntranetFolderForPackage, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesRecordNewPackage, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesRecordNewPackage2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesRecordNewPackageAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesRecordNewPackage3, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesRecordNewPackage3Async, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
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
	err = c.CallRaw(ctx, budget, W5MethodPackagesRemovePackage2, req, func(body []byte) error {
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetLoginScript, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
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
	err = c.CallRaw(ctx, budget, W5MethodPackagesGetLicenseKey, req, func(body []byte) error {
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
	return c.CallAck(ctx, budget, W5MethodPackagesSetLicenseKey, req)
}

func (c *Client) ReadPkgCfgFile(ctx context.Context, budget *Budget, packageID int64, fileName string) ([]byte, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return nil, err
	}
	if err := w5RequireNonEmpty("wstrFileName", fileName); err != nil {
		return nil, err
	}
	req["wstrFileName"] = fileName
	var out []byte
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesReadPkgCfgFile, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BinaryRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) WritePkgCfgFile(ctx context.Context, budget *Budget, packageID int64, fileName string, data []byte) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	if err := w5RequireNonEmpty("wstrFileName", fileName); err != nil {
		return err
	}
	req["wstrFileName"] = fileName
	req["pData"] = w5EncodeBinary(data)
	return c.CallAck(ctx, budget, W5MethodPackagesWritePkgCfgFile, req)
}

func (c *Client) ReadKpdFile(ctx context.Context, budget *Budget, packageID int64) ([]byte, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesReadKpdFile, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BinaryRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetKpdProfileString(ctx context.Context, budget *Budget, packageID int64, profile, key string) (string, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return "", err
	}
	if err := w5RequireNonEmpty("wstrProfile", profile); err != nil {
		return "", err
	}
	if err := w5RequireNonEmpty("wstrKey", key); err != nil {
		return "", err
	}
	req["wstrProfile"] = profile
	req["wstrKey"] = key
	var out string
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetKpdProfileString, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) WriteKpdProfileString(ctx context.Context, budget *Budget, packageID int64, profile, key, value string) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	if err := w5RequireNonEmpty("wstrProfile", profile); err != nil {
		return err
	}
	if err := w5RequireNonEmpty("wstrKey", key); err != nil {
		return err
	}
	req["wstrProfile"] = profile
	req["wstrKey"] = key
	req["wstrValue"] = value
	return c.CallAck(ctx, budget, W5MethodPackagesWriteKpdProfileString, req)
}

func (c *Client) GetPackageRebootOptions(ctx context.Context, budget *Budget, packageID int64) (map[string]jsontext.Value, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetRebootOptionsEx, req, func(env Envelope) error {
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetIncompatibleAppsInfo, req, func(env Envelope) error {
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
	return c.CallAck(ctx, budget, W5MethodPackagesSetRemoveIncompatibleApps, req)
}

func (c *Client) CreateExecutablePkgAsync(ctx context.Context, budget *Budget, packageID int64, options map[string]any) (string, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return "", err
	}
	req["pOptions"] = w5EnsureMap(options)
	var out string
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesCreateExecutablePkgAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelCreateExecutablePkg(ctx context.Context, budget *Budget, requestID string) error {
	if err := w5RequireNonEmpty("wstrRequestId", requestID); err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesCancelCreateExecutablePkg, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) UpdateBasesInPackagesAsync(ctx context.Context, budget *Budget, packageIDs []int64) (string, error) {
	if len(packageIDs) == 0 {
		return "", w5RequirePositive("vecPackageIds", 0)
	}
	var out string
	err := c.CallEnvelope(ctx, budget, W5MethodPackagesUpdateBasesInPackagesAsync, map[string]any{"vecPackageIds": packageIDs}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelUpdateBasesInPackages(ctx context.Context, budget *Budget, requestID string) error {
	if err := w5RequireNonEmpty("wstrRequestId", requestID); err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesCancelUpdateBasesInPackages, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) RetranslateToVServerAsync(ctx context.Context, budget *Budget, packageID int64, vServerID int64) (string, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return "", err
	}
	req["nVServerId"] = vServerID
	var out string
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesRetranslateToVServerAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetMoveRuleInfo, req, func(env Envelope) error {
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetExecutablePkgFileAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelGetExecutablePkgFile(ctx context.Context, budget *Budget, requestID string) error {
	if err := w5RequireNonEmpty("wstrRequestId", requestID); err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesCancelGetExecutablePkgFile, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) GetEulaText(ctx context.Context, budget *Budget, eulaID int64) (string, error) {
	req, err := BuildPackageEulaRequest(eulaID)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, W5MethodPackagesGetEulaText, req, func(body []byte) error {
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
	return c.CallAck(ctx, budget, W5MethodPackagesAcceptEulas, req)
}

func (c *Client) ResetDefaultServerSpecificSettings(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesResetDefaultServerSettings, req)
}

func (c *Client) AddExtendedSign(ctx context.Context, budget *Budget, packageID int64, signData []byte) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	req["pSignData"] = w5EncodeBinary(signData)
	return c.CallAck(ctx, budget, W5MethodPackagesAddExtendedSign, req)
}

func (c *Client) AddExtendedSignAsync(ctx context.Context, budget *Budget, packageID int64, signData []byte) error {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return err
	}
	req["pSignData"] = w5EncodeBinary(signData)
	return c.CallAck(ctx, budget, W5MethodPackagesAddExtendedSignAsync, req)
}

func (c *Client) GetPackageInfoFromArchive(ctx context.Context, budget *Budget, fileID string) (map[string]jsontext.Value, error) {
	if err := w5RequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, W5MethodPackagesGetPackageInfoFromArchive, map[string]any{"wstrFileId": fileID}, func(env Envelope) error {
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetPackagePlugin, req, func(env Envelope) error {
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesUpdateCleanerFileAsync2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelUpdateCleanerFileAsync(ctx context.Context, budget *Budget, requestID string) error {
	if err := w5RequireNonEmpty("wstrRequestId", requestID); err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesCancelUpdateCleanerFileAsync, map[string]any{"wstrRequestId": requestID})
}

func (c *Client) GetPackageInfo3(ctx context.Context, budget *Budget, packageID int64) (map[string]jsontext.Value, error) {
	req, err := pkgIDPayload(packageID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetPackageInfo3, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

// --- PackagesApi SS_* ---

func (c *Client) PackageSSRead(ctx context.Context, budget *Budget, storageDescr, name, version, section string, timeoutMsec int) (map[string]jsontext.Value, error) {
	req, err := BuildPackageSSReadRequest(storageDescr, name, version, section, timeoutMsec)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesSSRead, req, func(env Envelope) error {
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
	return c.CallAck(ctx, budget, W5MethodPackagesSSWrite, req)
}

func (c *Client) PackageSSSectionOperation(ctx context.Context, budget *Budget, storageDescr, name, version, section string, timeoutMsec, opType int) error {
	req, err := BuildPackageSSReadRequest(storageDescr, name, version, section, timeoutMsec)
	if err != nil {
		return err
	}
	req["nOperationType"] = opType
	return c.CallAck(ctx, budget, W5MethodPackagesSSSectionOperation, req)
}

func (c *Client) PackageSSGetNames(ctx context.Context, budget *Budget, storageDescr, name, version string, timeoutMsec int) ([]string, error) {
	req, err := BuildPackageSSReadRequest(storageDescr, name, version, "", timeoutMsec)
	if err != nil {
		return nil, err
	}
	delete(req, "wstrSection")
	var out []string
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesSSGetNames, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringListResult(env.PxgRetVal)
		return derr
	})
	return out, err
}

// DecodeW5BinaryRetVal decodes a binary PxgRetVal (base64 params wrapper or raw string).
func DecodeW5BinaryRetVal(env Envelope) ([]byte, error) {
	if len(env.PxgRetVal) == 0 {
		return nil, ErrMalformedResponse
	}
	// Binary values arrive either as {"type":"binary","value":"<base64>"} or plain base64 string.
	var wrapped struct {
		Type  string `json:"type"`
		Value string `json:"value"`
	}
	if err := json.Unmarshal(env.PxgRetVal, &wrapped); err == nil && wrapped.Type != "" {
		data, derr := base64.StdEncoding.DecodeString(wrapped.Value)
		if derr != nil {
			return nil, ErrMalformedResponse
		}
		return data, nil
	}
	var s string
	if err := json.Unmarshal(env.PxgRetVal, &s); err != nil {
		return nil, ErrMalformedResponse
	}
	data, derr := base64.StdEncoding.DecodeString(s)
	if derr != nil {
		return nil, ErrMalformedResponse
	}
	return data, nil
}

// --- PatchParameters ---

func (c *Client) GetPatchTemplate(ctx context.Context, budget *Budget, patchID int64, locID int) (map[string]jsontext.Value, error) {
	req, err := BuildPatchParametersKeyRequest(patchID, locID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W5MethodPatchParametersGetTemplate, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) SetPatchParameterValues(ctx context.Context, budget *Budget, patchID int64, locID int, values map[string]any) error {
	req, err := BuildPatchParametersSetValuesRequest(patchID, locID, values)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPatchParametersSetValues, req)
}

func (c *Client) GetPatchParameterValues(ctx context.Context, budget *Budget, patchID int64, locID int) (map[string]jsontext.Value, error) {
	req, err := BuildPatchParametersKeyRequest(patchID, locID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W5MethodPatchParametersGetValues, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) SetPatchParameterValuesByPkg(ctx context.Context, budget *Budget, packageID int64, values map[string]any) error {
	req, err := BuildPatchParametersSetValuesByPkgRequest(packageID, values)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPatchParametersSetValuesByPkg, req)
}

func (c *Client) GetPatchParameterValuesByPkg(ctx context.Context, budget *Budget, packageID int64) (map[string]jsontext.Value, error) {
	req, err := BuildPatchParametersByPkgRequest(packageID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W5MethodPatchParametersGetValuesByPkg, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

// --- AKPatches / IVapm ---

func (c *Client) ApprovePatch(ctx context.Context, budget *Budget, patchID string, options map[string]any) error {
	req, err := BuildAKPatchDecisionRequest(patchID, options)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodAKPatchesApprovePatch, req)
}

func (c *Client) ForbidPatch(ctx context.Context, budget *Budget, patchID string, options map[string]any) error {
	req, err := BuildAKPatchDecisionRequest(patchID, options)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodAKPatchesForbidPatch, req)
}

func (c *Client) SetProductAutoUpdateState(ctx context.Context, budget *Budget, product map[string]any) error {
	req, err := BuildSetProductAutoUpdateStateRequest(product)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodIVapmSetProductAutoUpdateState, req)
}

// --- TrafficManager ---

func (c *Client) AddTrafficRestriction(ctx context.Context, budget *Budget, restriction map[string]any) (int64, error) {
	req, err := BuildTrafficAddRestrictionRequest(restriction)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, W5MethodTrafficAddRestriction, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateTrafficRestriction(ctx context.Context, budget *Budget, restrictionID int64, restriction map[string]any) error {
	req, err := BuildTrafficUpdateRestrictionRequest(restrictionID, restriction)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodTrafficUpdateRestriction, req)
}

func (c *Client) ListTrafficRestrictions(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallRaw(ctx, budget, W5MethodTrafficGetRestrictions, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeTrafficRestrictions(body)
		return derr
	})
	return out, err
}

// --- UaControl ---

func (c *Client) GetDefaultUpdateAgentRegistrationInfo(ctx context.Context, budget *Budget) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := c.CallRaw(ctx, budget, W5MethodUaGetDefaultRegistrationInfo, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeUaInfoOut(body)
		return derr
	})
	return out, err
}

func (c *Client) RegisterUpdateAgent(ctx context.Context, budget *Budget, info map[string]any) error {
	req, err := BuildRegisterUpdateAgentRequest(info)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodUaRegisterUpdateAgent, req)
}

func (c *Client) ModifyUpdateAgent(ctx context.Context, budget *Budget, uaHostID string, info map[string]any) error {
	req, err := BuildUaHostIDRequest(uaHostID)
	if err != nil {
		return err
	}
	if len(info) == 0 {
		return w5RequireNonEmpty("pUaInfo", "")
	}
	req["pUaInfo"] = info
	return c.CallAck(ctx, budget, W5MethodUaModifyUpdateAgent, req)
}

func (c *Client) UnregisterUpdateAgent(ctx context.Context, budget *Budget, uaHostID string) error {
	req, err := BuildUaHostIDRequest(uaHostID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodUaUnregisterUpdateAgent, req)
}

func (c *Client) GetUpdateAgentInfoNative(ctx context.Context, budget *Budget, uaHostID string) (map[string]jsontext.Value, error) {
	req, err := BuildUaHostIDRequest(uaHostID)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallRaw(ctx, budget, W5MethodUaGetUpdateAgentInfo, req, func(body []byte) error {
		var derr error
		out, derr = DecodeUaInfoOut(body)
		return derr
	})
	return out, err
}

func (c *Client) GetUpdateAgentsDisplayInfoForHost(ctx context.Context, budget *Budget, hostID string) ([]map[string]jsontext.Value, error) {
	req, err := BuildUaDisplayInfoForHostRequest(hostID)
	if err != nil {
		return nil, err
	}
	var out []map[string]jsontext.Value
	err = c.CallRaw(ctx, budget, W5MethodUaGetDisplayInfoForHost, req, func(body []byte) error {
		var derr error
		out, derr = DecodeUaDisplayInfoForHost(body)
		return derr
	})
	return out, err
}

func (c *Client) ListUpdateAgentsNative(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallRaw(ctx, budget, W5MethodUaGetUpdateAgentsList, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeUaList(body)
		return derr
	})
	return out, err
}

func (c *Client) RegisterDmzGateway(ctx context.Context, budget *Budget, info map[string]any) error {
	req, err := BuildRegisterDmzGatewayRequest(info)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodUaRegisterDmzGateway, req)
}

// --- Updates ---

func (c *Client) RemoveUpdates(ctx context.Context, budget *Budget, bundleIDs []string) error {
	return c.CallAck(ctx, budget, W5MethodUpdatesRemove, map[string]any{"vecBundleIDs": bundleIDs})
}

func (c *Client) CancelRemoveUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildRemoveUpdatesCancelRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodUpdatesRemoveCancel, req)
}

// --- UpdComps ---

func (c *Client) UpdateComponentsAsync(ctx context.Context, budget *Budget, params map[string]any, requestID string) error {
	req, err := BuildUpdCompsUpdateAsyncRequest(params, requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodUpdCompsUpdateAsync, req)
}

func (c *Client) AsyncUpdateComponents(ctx context.Context, budget *Budget, params map[string]any) (string, error) {
	var out string
	err := c.CallEnvelope(ctx, budget, W5MethodUpdCompsAsyncUpdate, BuildUpdCompsAsyncUpdateRequest(params), func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) StopComponentUpdates(ctx context.Context, budget *Budget, requestID string, wait bool) error {
	req, err := BuildUpdCompsStopRequest(requestID, wait)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodUpdCompsStop, req)
}

// --- KLEVerControl ---

func (c *Client) DownloadDistributiveAsync(ctx context.Context, budget *Budget, distribLocID int, extendedSettings map[string]any) (string, error) {
	req, err := BuildDownloadDistributiveAsyncRequest(distribLocID, extendedSettings)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, W5MethodKLEVerDownloadDistributiveAsync, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CancelDownloadDistributive(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildCancelDownloadDistributiveRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodKLEVerCancelDownloadDistributive, req)
}

func (c *Client) GetDownloadDistributiveResult(ctx context.Context, budget *Budget, requestID string) (string, error) {
	req, err := BuildCancelDownloadDistributiveRequest(requestID)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallRaw(ctx, budget, W5MethodKLEVerGetDownloadDistributiveResult, req, func(body []byte) error {
		var derr error
		out, derr = DecodeDownloadDistributiveResult(body)
		return derr
	})
	return out, err
}

func (c *Client) ChangeCreatePackage(ctx context.Context, budget *Budget, toCreate, notToCreate []int64, params map[string]any) error {
	return c.CallAck(ctx, budget, W5MethodKLEVerChangeCreatePackage, BuildChangeCreatePackageRequest(toCreate, notToCreate, params))
}

// --- VapmControlApi ---

func (c *Client) GetEulasIDsForPatchPrerequisites(ctx context.Context, budget *Budget, patchGlobalID int64, lcid int) ([]int64, error) {
	req, err := BuildVapmPatchPrereqRequest(patchGlobalID, lcid)
	if err != nil {
		return nil, err
	}
	var out []int64
	err = c.CallRaw(ctx, budget, W5MethodVapmGetEulasIdsForPatchPrereqs, req, func(body []byte) error {
		var derr error
		out, derr = DecodeVapmInt64SliceOut(body, "vecEulaIds")
		return derr
	})
	return out, err
}

func (c *Client) GetSupportedLcidsForPatchPrerequisites(ctx context.Context, budget *Budget, patchGlobalID int64, originalLcid int) ([]int, error) {
	req, err := BuildVapmSupportedLcidsRequest(patchGlobalID, originalLcid)
	if err != nil {
		return nil, err
	}
	var raw []int64
	err = c.CallRaw(ctx, budget, W5MethodVapmGetSupportedLcidsForPrereqs, req, func(body []byte) error {
		var derr error
		raw, derr = DecodeVapmInt64SliceOut(body, "vecLcids")
		return derr
	})
	if err != nil {
		return nil, err
	}
	out := make([]int, len(raw))
	for i, v := range raw {
		out[i] = int(v)
	}
	return out, nil
}

func (c *Client) DownloadPatchAsync(ctx context.Context, budget *Budget, patchGlobalID int64, lcid int, requestID string) error {
	req, err := BuildVapmDownloadPatchAsyncRequest(patchGlobalID, lcid, requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmDownloadPatchAsync, req)
}

func (c *Client) CancelDownloadPatch(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmCancelDownloadPatch, req)
}

func (c *Client) GetDownloadPatchResult(ctx context.Context, budget *Budget, requestID string) (VapmDownloadPatchResult, error) {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return VapmDownloadPatchResult{}, err
	}
	var out VapmDownloadPatchResult
	err = c.CallRaw(ctx, budget, W5MethodVapmGetDownloadPatchResult, req, func(body []byte) error {
		var derr error
		out, derr = DecodeVapmDownloadPatchResult(body)
		return derr
	})
	return out, err
}

func (c *Client) GetDownloadPatchDataChunk(ctx context.Context, budget *Budget, requestID string, startPos, maxSize int) ([]byte, error) {
	req, err := BuildVapmDownloadPatchChunkRequest(requestID, startPos, maxSize)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallRaw(ctx, budget, W5MethodVapmGetDownloadPatchDataChunk, req, func(body []byte) error {
		obj, derr := w5DecodeRawObject(body)
		if derr != nil {
			return derr
		}
		out, derr = w5DecodeBinary(obj["pChunk"])
		return derr
	})
	return out, err
}

func (c *Client) DeleteFilesForUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmDeleteFilesForUpdates, req)
}

func (c *Client) DeleteFilesForAllMicrosoftUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmDeleteFilesForAllMicrosoft, req)
}

func (c *Client) DeleteFilesForAll3rdPartyUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmDeleteFilesForAll3rdParty, req)
}

func (c *Client) DeleteFilesForAllUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmDeleteFilesForAllUpdates, req)
}

func (c *Client) CancelDeleteFilesForUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmCancelDeleteFilesForUpdates, req)
}

func (c *Client) InitiateVapmDownload(ctx context.Context, budget *Budget, updateSource int) error {
	return c.CallAck(ctx, budget, W5MethodVapmInitiateDownload, BuildVapmUpdateLangsRequest(updateSource))
}

func (c *Client) GetUpdateSupportedLanguagesFilter(ctx context.Context, budget *Budget, updateSource int) ([]string, error) {
	var out []string
	err := c.CallRaw(ctx, budget, W5MethodVapmGetUpdateSupportedLangFilter, BuildVapmUpdateLangsRequest(updateSource), func(body []byte) error {
		var derr error
		out, derr = DecodeVapmStringSliceOut(body, "vecLanguages")
		return derr
	})
	return out, err
}

func (c *Client) GetPendingRulesTasks(ctx context.Context, budget *Budget) ([]string, error) {
	var out []string
	err := c.CallRaw(ctx, budget, W5MethodVapmGetPendingRulesTasks, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeVapmStringSliceOut(body, "vecTaskIds")
		return derr
	})
	return out, err
}

func (c *Client) ChangePatchApproval(ctx context.Context, budget *Budget, updates []any, approvalState int) error {
	req, err := BuildVapmChangeApprovalRequest(updates, approvalState)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmChangeApproval, req)
}

func (c *Client) GetEulasIDsForUpdates(ctx context.Context, budget *Budget, updates []any, lcid int) ([]int64, error) {
	var out []int64
	err := c.CallRaw(ctx, budget, W5MethodVapmGetEulasIdsForUpdates, BuildVapmUpdatesEulaRequest(updates, lcid), func(body []byte) error {
		var derr error
		out, derr = DecodeVapmInt64SliceOut(body, "vecEulaIds")
		return derr
	})
	return out, err
}

func (c *Client) GetVapmEulaParams(ctx context.Context, budget *Budget, eulaID int64) (*VapmEulaParams, error) {
	req, err := BuildVapmEulaIDRequest(eulaID)
	if err != nil {
		return nil, err
	}
	var out *VapmEulaParams
	err = c.CallRaw(ctx, budget, W5MethodVapmGetEulaParams, req, func(body []byte) error {
		var derr error
		out, derr = DecodeVapmEulaParams(body)
		return derr
	})
	return out, err
}

func (c *Client) GetVapmEulasInfo(ctx context.Context, budget *Budget, eulaIDs []int64) ([]map[string]jsontext.Value, error) {
	req, err := BuildVapmEulaDecisionRequest(eulaIDs)
	if err != nil {
		return nil, err
	}
	var out []map[string]jsontext.Value
	err = c.CallRaw(ctx, budget, W5MethodVapmGetEulasInfo, req, func(body []byte) error {
		var derr error
		out, derr = DecodeVapmEulasInfo(body)
		return derr
	})
	return out, err
}

func (c *Client) AcceptVapmEulas(ctx context.Context, budget *Budget, eulaIDs []int64) error {
	req, err := BuildVapmEulaDecisionRequest(eulaIDs)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmAcceptEulas, req)
}

func (c *Client) DeclineVapmEulas(ctx context.Context, budget *Budget, eulaIDs []int64) error {
	req, err := BuildVapmEulaDecisionRequest(eulaIDs)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmDeclineEulas, req)
}

func (c *Client) ChangeVulnerabilityIgnorance(ctx context.Context, budget *Budget, vulnUID, hostID string, ignore bool) error {
	req, err := BuildVapmVulnIgnoranceRequest(vulnUID, hostID, ignore)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmChangeVulnerabilityIgnorance, req)
}

func (c *Client) SetPackagesToFixVulnerability(ctx context.Context, budget *Budget, vulnUID string, packages []any, params map[string]any) error {
	req, err := BuildVapmSetPackagesToFixVulnRequest(vulnUID, packages, params)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodVapmSetPackagesToFixVulnerability, req)
}

func (c *Client) GetEulasIDsForVulnerabilitiesPatches(ctx context.Context, budget *Budget, vulns []any, lcid int) ([]int64, error) {
	var out []int64
	err := c.CallRaw(ctx, budget, W5MethodVapmGetEulasIdsForVulnPatches, BuildVapmVulnEulasRequest(vulns, lcid), func(body []byte) error {
		var derr error
		out, derr = DecodeVapmInt64SliceOut(body, "vecEulaIds")
		return derr
	})
	return out, err
}

func (c *Client) GetEulasIDsForVulnerabilitiesPatches2(ctx context.Context, budget *Budget, vulns []any, lcid int, params map[string]any) ([]int64, error) {
	var out []int64
	err := c.CallRaw(ctx, budget, W5MethodVapmGetEulasIdsForVulnPatches2, BuildVapmVulnEulas2Request(vulns, lcid, params), func(body []byte) error {
		var derr error
		out, derr = DecodeVapmInt64SliceOut(body, "vecEulaIds")
		return derr
	})
	return out, err
}

// --- InvLicenseProducts ---

func (c *Client) ListInvLicenseProducts(ctx context.Context, budget *Budget, params map[string]any) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, W5MethodInvLicGetProducts, BuildInvLicGetProductsRequest(params), func(env Envelope) error {
		var derr error
		out, derr = DecodeInvLicenseProducts(env)
		return derr
	})
	return out, err
}

func (c *Client) AddInvLicenseProduct(ctx context.Context, budget *Budget, data map[string]any) (int64, error) {
	req, err := BuildInvLicProductRequest(data)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, W5MethodInvLicAddProduct, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateInvLicenseProduct(ctx context.Context, budget *Budget, id int64, data map[string]any) error {
	req, err := BuildInvLicUpdateProductRequest(id, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodInvLicUpdateProduct, req)
}

func (c *Client) DeleteInvLicenseProduct(ctx context.Context, budget *Budget, id int64) error {
	req, err := BuildInvLicDeleteProductRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodInvLicDeleteProduct, req)
}

func (c *Client) AddInvLicenseKey(ctx context.Context, budget *Budget, data map[string]any) (int64, error) {
	req, err := BuildInvLicProductRequest(data)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, W5MethodInvLicAddKey, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) UpdateInvLicenseKey(ctx context.Context, budget *Budget, id int64, data map[string]any) error {
	req, err := BuildInvLicUpdateProductRequest(id, data)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodInvLicUpdateKey, req)
}

func (c *Client) DeleteInvLicenseKey(ctx context.Context, budget *Budget, id int64) error {
	req, err := BuildInvLicDeleteKeyRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodInvLicDeleteKey, req)
}

// --- LicenseInfoSync ---

func (c *Client) SynchronizeLicInfo2(ctx context.Context, budget *Budget) error {
	return c.CallAck(ctx, budget, W5MethodLicenseInfoSyncSynchronize2, map[string]any{})
}

func (c *Client) TryToUninstallLicense(ctx context.Context, budget *Budget, current bool) error {
	return c.CallAck(ctx, budget, W5MethodLicenseInfoSyncTryToUnistallLicense, BuildLicenseTryToUnistallRequest(current))
}

func (c *Client) IsLicForSaasValid2(ctx context.Context, budget *Budget, keyInfo map[string]any) (bool, error) {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, W5MethodLicenseInfoSyncIsLicForSaasValid2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) TryToInstallLicForSaas2(ctx context.Context, budget *Budget, keyInfo map[string]any, asCurrent bool) error {
	req, err := BuildLicenseSaasKeyRequest(keyInfo, asCurrent)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodLicenseInfoSyncTryToInstallSaas2, req)
}

func (c *Client) IsPCloudKey(ctx context.Context, budget *Budget, productID int) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W5MethodLicenseInfoSyncIsPCloudKey, BuildLicenseIsPCloudKeyRequest(productID), func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) IsPCloudKey2(ctx context.Context, budget *Budget, keyInfo map[string]any) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W5MethodLicenseInfoSyncIsPCloudKey2, BuildLicenseIsPCloudKey2Request(keyInfo), func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) AcquireKeysForProductOnHost(ctx context.Context, budget *Budget, hostName, product, version string) (HostProductKeys, error) {
	req, err := BuildLicenseHostProductRequest(hostName, product, version)
	if err != nil {
		return HostProductKeys{}, err
	}
	var out HostProductKeys
	err = c.CallRaw(ctx, budget, W5MethodLicenseInfoSyncAcquireKeysForProduct, req, func(body []byte) error {
		var derr error
		out, derr = DecodeHostProductKeysOut(body)
		return derr
	})
	return out, err
}

func (c *Client) AcquireKeysForProductOnHost2(ctx context.Context, budget *Budget, hostName, product, version string) (HostProductKeys, error) {
	req, err := BuildLicenseHostProductRequest(hostName, product, version)
	if err != nil {
		return HostProductKeys{}, err
	}
	var out HostProductKeys
	err = c.CallRaw(ctx, budget, W5MethodLicenseInfoSyncAcquireKeys2, req, func(body []byte) error {
		var derr error
		out, derr = DecodeHostProductKeysOut(body)
		return derr
	})
	return out, err
}

func (c *Client) GetKeyDataForHost(ctx context.Context, budget *Budget, serial, hostName, product, version string) (HostProductKeys, error) {
	req, err := BuildLicenseKeyDataForHostRequest(serial, hostName, product, version)
	if err != nil {
		return HostProductKeys{}, err
	}
	var out HostProductKeys
	err = c.CallRaw(ctx, budget, W5MethodLicenseInfoSyncGetKeyDataForHost, req, func(body []byte) error {
		var derr error
		out, derr = DecodeHostProductKeysOut(body)
		return derr
	})
	return out, err
}

// --- LicenseKeys ---

func (c *Client) InstallLicenseKey(ctx context.Context, budget *Budget, keyInfo map[string]any) error {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodLicenseKeysInstallKey, req)
}

func (c *Client) UninstallLicenseKey(ctx context.Context, budget *Budget, keyInfo map[string]any) error {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodLicenseKeysUninstallKey, req)
}

func (c *Client) GetLicenseKeyData(ctx context.Context, budget *Budget, keyInfo map[string]any) (map[string]jsontext.Value, error) {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W5MethodLicenseKeysGetKeyData, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) EnumLicenseKeys(ctx context.Context, budget *Budget, fields, order []string, options map[string]any, timeoutSec int) (LicenseEnumResponse, error) {
	req, err := BuildLicenseEnumKeysRequest(fields, order, options, timeoutSec)
	if err != nil {
		return LicenseEnumResponse{}, err
	}
	var out LicenseEnumResponse
	err = c.CallRaw(ctx, budget, W5MethodLicenseKeysEnumKeys, req, func(body []byte) error {
		var derr error
		out, derr = DecodeLicenseEnumResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) AcquireKeyHosts(ctx context.Context, budget *Budget, inData map[string]any, fields, order []string, options map[string]any, timeoutSec int) (LicenseEnumResponse, error) {
	req, err := BuildLicenseAcquireKeyHostsRequest(inData, fields, order, options, timeoutSec)
	if err != nil {
		return LicenseEnumResponse{}, err
	}
	var out LicenseEnumResponse
	err = c.CallRaw(ctx, budget, W5MethodLicenseKeysAcquireKeyHosts, req, func(body []byte) error {
		var derr error
		out, derr = DecodeLicenseEnumResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) CheckSaasLicenseValid(ctx context.Context, budget *Budget, keyInfo map[string]any) (bool, error) {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, W5MethodLicenseKeysCheckIfSaasLicenseIsValid, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) SaasTryToInstallLicense(ctx context.Context, budget *Budget, keyInfo map[string]any, asCurrent bool) error {
	req, err := BuildLicenseSaasKeyRequest(keyInfo, asCurrent)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodLicenseKeysSaasTryToInstall, req)
}

func (c *Client) SaasTryToUninstallLicense(ctx context.Context, budget *Budget, keyInfo map[string]any) error {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodLicenseKeysSaasTryToUninstall, req)
}

func (c *Client) AdjustLicenseKey(ctx context.Context, budget *Budget, keyInfo map[string]any) error {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodLicenseKeysAdjustKey, req)
}

func (c *Client) DownloadLicenseKeyFiles(ctx context.Context, budget *Budget, activationCode string) (map[string]jsontext.Value, error) {
	req, err := BuildLicenseDownloadKeyFilesRequest(activationCode)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, W5MethodLicenseKeysDownloadKeyFiles, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}
