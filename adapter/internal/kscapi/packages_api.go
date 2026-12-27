package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
)

const (
	MethodPackagesIsPackagePublished              = "/api/v1.0/PackagesApi.IsPackagePublished"
	MethodPackagesPublishStandalone               = "/api/v1.0/PackagesApi.PublishStandalonePackage"
	MethodPackagesPublishStandaloneForRemoteWeb   = "/api/v1.0/PackagesApi.PublishStandalonePackageForRemoteWebSrv"
	MethodPackagesPublishMobileManifest           = "/api/v1.0/PackagesApi.PublishMobileManifest"
	MethodPackagesPrePublishMobile                = "/api/v1.0/PackagesApi.PrePublishMobilePackage"
	MethodPackagesPrePublishMobileForRemoteWeb    = "/api/v1.0/PackagesApi.PrePublishMobilePackageForRemoteWebSrv"
	MethodPackagesPublishMobile                   = "/api/v1.0/PackagesApi.PublishMobilePackage"
	MethodPackagesUnpublishMobile                 = "/api/v1.0/PackagesApi.UnpublishMobilePackage"
	MethodPackagesCancelRecordNewPackage          = "/api/v1.0/PackagesApi.CancelRecordNewPackage"
	MethodPackagesAllowSharedPrerequisitesInstall = "/api/v1.0/PackagesApi.AllowSharedPrerequisitesInstallation"
	MethodPackagesResolvePackageLcid              = "/api/v1.0/PackagesApi.ResolvePackageLcid"
	MethodPackagesGetUserAgreements               = "/api/v1.0/PackagesApi.GetUserAgreements"
	MethodPackagesRecordVapmPackageAsync          = "/api/v1.0/PackagesApi.RecordVapmPackageAsync"
	MethodPackagesGetPackages                     = "/api/v1.0/PackagesApi.GetPackages"
	MethodPackagesRenamePackage                   = "/api/v1.0/PackagesApi.RenamePackage"
	MethodPackagesGetIntranetFolderForNewPackage  = "/api/v1.0/PackagesApi.GetIntranetFolderForNewPackage"
	MethodPackagesRecordNewPackage                = "/api/v1.0/PackagesApi.RecordNewPackage"
	MethodPackagesRecordNewPackage2               = "/api/v1.0/PackagesApi.RecordNewPackage2"
	MethodPackagesRemovePackage                   = "/api/v1.0/PackagesApi.RemovePackage"
	MethodPackagesGetIntranetFolderForPackage     = "/api/v1.0/PackagesApi.GetIntranetFolderForPackage"
	MethodPackagesSSRead                          = "/api/v1.0/PackagesApi.SS_Read"
	MethodPackagesSSWrite                         = "/api/v1.0/PackagesApi.SS_Write"
	MethodPackagesSSSectionOperation              = "/api/v1.0/PackagesApi.SS_SectionOperation"
	MethodPackagesSSGetNames                      = "/api/v1.0/PackagesApi.SS_GetNames"
	MethodPackagesRemovePackage2                  = "/api/v1.0/PackagesApi.RemovePackage2"
	MethodPackagesGetLoginScript                  = "/api/v1.0/PackagesApi.GetLoginScript"
	MethodPackagesGetLicenseKey                   = "/api/v1.0/PackagesApi.GetLicenseKey"
	MethodPackagesSetLicenseKey                   = "/api/v1.0/PackagesApi.SetLicenseKey"
	MethodPackagesReadPkgCfgFile                  = "/api/v1.0/PackagesApi.ReadPkgCfgFile"
	MethodPackagesWritePkgCfgFile                 = "/api/v1.0/PackagesApi.WritePkgCfgFile"
	MethodPackagesReadKpdFile                     = "/api/v1.0/PackagesApi.ReadKpdFile"
	MethodPackagesGetKpdProfileString             = "/api/v1.0/PackagesApi.GetKpdProfileString"
	MethodPackagesWriteKpdProfileString           = "/api/v1.0/PackagesApi.WriteKpdProfileString"
	MethodPackagesGetRebootOptionsEx              = "/api/v1.0/PackagesApi.GetRebootOptionsEx"
	MethodPackagesRecordNewPackageAsync           = "/api/v1.0/PackagesApi.RecordNewPackageAsync"
	MethodPackagesGetPackageInfo                  = "/api/v1.0/PackagesApi.GetPackageInfo"
	MethodPackagesGetIncompatibleAppsInfo         = "/api/v1.0/PackagesApi.GetIncompatibleAppsInfo"
	MethodPackagesSetRemoveIncompatibleApps       = "/api/v1.0/PackagesApi.SetRemoveIncompatibleApps"
	MethodPackagesCreateExecutablePkgAsync        = "/api/v1.0/PackagesApi.CreateExecutablePkgAsync"
	MethodPackagesCancelCreateExecutablePkg       = "/api/v1.0/PackagesApi.CancelCreateExecutablePkg"
	MethodPackagesGetExecutablePackages           = "/api/v1.0/PackagesApi.GetExecutablePackages"
	MethodPackagesDeleteExecutablePkg             = "/api/v1.0/PackagesApi.DeleteExecutablePkg"
	MethodPackagesGetPackages2                    = "/api/v1.0/PackagesApi.GetPackages2"
	MethodPackagesGetPackageInfo2                 = "/api/v1.0/PackagesApi.GetPackageInfo2"
	MethodPackagesUpdateBasesInPackagesAsync      = "/api/v1.0/PackagesApi.UpdateBasesInPackagesAsync"
	MethodPackagesCancelUpdateBasesInPackages     = "/api/v1.0/PackagesApi.CancelUpdateBasesInPackages"
	MethodPackagesRetranslateToVServerAsync       = "/api/v1.0/PackagesApi.RetranslateToVServerAsync"
	MethodPackagesGetMoveRuleInfo                 = "/api/v1.0/PackagesApi.GetMoveRuleInfo"
	MethodPackagesGetExecutablePkgFileAsync       = "/api/v1.0/PackagesApi.GetExecutablePkgFileAsync"
	MethodPackagesCancelGetExecutablePkgFile      = "/api/v1.0/PackagesApi.CancelGetExecutablePkgFile"
	MethodPackagesGetEulaText                     = "/api/v1.0/PackagesApi.GetEulaText"
	MethodPackagesAcceptEulas                     = "/api/v1.0/PackagesApi.AcceptEulas"
	MethodPackagesResetDefaultServerSettings      = "/api/v1.0/PackagesApi.ResetDefaultServerSpecificSettings"
	MethodPackagesAddExtendedSign                 = "/api/v1.0/PackagesApi.AddExtendedSign"
	MethodPackagesAddExtendedSignAsync            = "/api/v1.0/PackagesApi.AddExtendedSignAsync"
	MethodPackagesGetPackageInfoFromArchive       = "/api/v1.0/PackagesApi.GetPackageInfoFromArchive"
	MethodPackagesRecordNewPackage3               = "/api/v1.0/PackagesApi.RecordNewPackage3"
	MethodPackagesRecordNewPackage3Async          = "/api/v1.0/PackagesApi.RecordNewPackage3Async"
	MethodPackagesGetPackagePlugin                = "/api/v1.0/PackagesApi.GetPackagePlugin"
	MethodPackagesUpdateCleanerFileAsync2         = "/api/v1.0/PackagesApi.UpdateCleanerFileAsync2"
	MethodPackagesCancelUpdateCleanerFileAsync    = "/api/v1.0/PackagesApi.CancelUpdateCleanerFileAsync"
	MethodPackagesGetPackageInfo3                 = "/api/v1.0/PackagesApi.GetPackageInfo3"
	MethodPackagesPublishStandaloneIos            = "/api/v1.0/PackagesApi.PublishStandaloneIosPackage"
)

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
	if err := deliveryRequirePositive("nPackageId", packageID); err != nil {
		return nil, err
	}
	return map[string]any{"nPackageId": packageID}, nil
}

func BuildPkgExecIDRequest(pkgExecID int64) (map[string]any, error) {
	if err := deliveryRequirePositive("nPkgExecId", pkgExecID); err != nil {
		return nil, err
	}
	return map[string]any{"nPkgExecId": pkgExecID}, nil
}

func BuildPublishStandaloneRequest(publish bool, pkgExecID int64) (map[string]any, error) {
	if err := deliveryRequirePositive("nPkgExecId", pkgExecID); err != nil {
		return nil, err
	}
	return map[string]any{"bPublish": publish, "nPkgExecId": pkgExecID}, nil
}

func BuildPublishStandaloneRemoteRequest(publish bool, pkgExecID int64, webSrvHostID string) (map[string]any, error) {
	if err := deliveryRequirePositive("nPkgExecId", pkgExecID); err != nil {
		return nil, err
	}
	if err := deliveryRequireNonEmpty("szwWebSrvHostId", webSrvHostID); err != nil {
		return nil, err
	}
	return map[string]any{"bPublish": publish, "nPkgExecId": pkgExecID, "szwWebSrvHostId": webSrvHostID}, nil
}

func BuildRenamePackageRequest(packageID int64, newName string) (map[string]any, error) {
	if err := deliveryRequirePositive("nPackageId", packageID); err != nil {
		return nil, err
	}
	if err := deliveryRequireNonEmpty("wstrNewPackageName", newName); err != nil {
		return nil, err
	}
	return map[string]any{"nPackageId": packageID, "wstrNewPackageName": newName}, nil
}

func BuildIntranetFolderForNewPackageRequest(productName, productVersion string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrProductName", productName); err != nil {
		return nil, err
	}
	if err := deliveryRequireNonEmpty("wstrProductVersion", productVersion); err != nil {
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
		if err := deliveryRequireNonEmpty(k, v); err != nil {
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
	if err := deliveryRequireNonEmpty("wstrFileId", fileID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrFileId": fileID, "pOptions": deliveryEnsureMap(options)}, nil
}

func BuildPackageSSReadRequest(storageDescr, name, version, section string, timeoutMsec int) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrStorageDescr", storageDescr); err != nil {
		return nil, err
	}
	if timeoutMsec < 0 {
		return nil, errors.New("kscapi: delivery nTimeoutMsec must be >= 0")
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
	req["pData"] = deliveryEnsureMap(data)
	req["nOperationType"] = opType
	return req, nil
}

func BuildPackageSetLicenseKeyRequest(packageID int64, keyFileName string, data []byte, removeExisting bool) (map[string]any, error) {
	if err := deliveryRequirePositive("nPackageId", packageID); err != nil {
		return nil, err
	}
	return map[string]any{
		"nPackageId":      packageID,
		"wstrKeyFileName": keyFileName,
		"pData":           deliveryEncodeBinary(data),
		"bRemoveExisting": removeExisting,
	}, nil
}

func BuildPackageEulaRequest(eulaID int64) (map[string]any, error) {
	if err := deliveryRequirePositive("nEulaId", eulaID); err != nil {
		return nil, err
	}
	return map[string]any{"nEulaId": eulaID}, nil
}

func BuildAcceptEulasRequest(eulaIDs []int64) (map[string]any, error) {
	if len(eulaIDs) == 0 {
		return nil, errors.New("kscapi: delivery vecEulaIDs must not be empty")
	}
	return map[string]any{"vecEulaIDs": eulaIDs}, nil
}

func BuildPackageMoveRuleInfoRequest(ruleID int64) (map[string]any, error) {
	if err := deliveryRequirePositive("nRuleId", ruleID); err != nil {
		return nil, err
	}
	return map[string]any{"nRuleId": ruleID}, nil
}

// DecodePackagesList handles both GetPackages (null when empty) and GetPackages2 ([] when empty).
func DecodePackagesList(env Envelope) ([]map[string]jsontext.Value, error) {
	return deliveryDecodeParamsSlice(env.PxgRetVal)
}

func DecodePackageParams(env Envelope) (map[string]jsontext.Value, error) {
	return deliveryDecodeParamsMap(env.PxgRetVal)
}

func DecodeRemovePackage2Response(body []byte) (RemovePackage2Result, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return RemovePackage2Result{}, err
	}
	res, _, err := deliveryOptBool(obj["bResult"])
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
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return PackageLicenseKeyResult{}, err
	}
	name, _, err := deliveryOptString(obj["wstrKeyFileName"])
	if err != nil {
		return PackageLicenseKeyResult{}, ErrMalformedResponse
	}
	data, err := deliveryDecodeBinary(obj["pMemoryChunk"])
	if err != nil {
		return PackageLicenseKeyResult{}, err
	}
	return PackageLicenseKeyResult{FileName: name, KeyBytes: data}, nil
}

func DecodeGetEulaTextResponse(body []byte) (string, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return "", err
	}
	text, _, err := deliveryOptString(obj["wstrEulaText"])
	if err != nil {
		return "", ErrMalformedResponse
	}
	return text, nil
}

func DecodeBoolRetVal(env Envelope) (bool, error) {
	v, ok, err := deliveryOptBool(env.PxgRetVal)
	if err != nil || !ok {
		return false, ErrMalformedResponse
	}
	return v, nil
}

func DecodeStringRetVal(env Envelope) (string, error) {
	v, ok, err := deliveryOptString(env.PxgRetVal)
	if err != nil || !ok {
		return "", ErrMalformedResponse
	}
	return v, nil
}

func DecodeInt64RetVal(env Envelope) (int64, error) {
	v, ok, err := deliveryOptInt64(env.PxgRetVal)
	if err != nil || !ok {
		return 0, ErrMalformedResponse
	}
	return v, nil
}

func DecodeUint32RetVal(env Envelope) (uint32, error) {
	v, ok, err := deliveryOptUint32(env.PxgRetVal)
	if err != nil || !ok {
		return 0, ErrMalformedResponse
	}
	return v, nil
}
