package kscapiadapter

import (
	"context"
	"encoding/json/jsontext"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (d *Delivery) IsPackagePublished(ctx context.Context, pkgExecID int64) (bool, error) {
	var out bool
	err := d.client.runExtOp(ctx, OpW5PackagesIsPackagePublished, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.IsPackagePublished(ctx, b, pkgExecID)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete IsPackagePublished", err)
	}
	return out, nil
}

func (d *Delivery) PublishStandalonePackage(ctx context.Context, publish bool, pkgExecID int64) error {
	return d.client.runExtOp(ctx, OpW5PackagesPublishStandalonePackage, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.PublishStandalonePackage(ctx, b, publish, pkgExecID)
	})
}

func (d *Delivery) PublishStandalonePackageForRemoteWebSrv(ctx context.Context, publish bool, pkgExecID int64, webSrvHostID string) error {
	return d.client.runExtOp(ctx, OpW5PackagesPublishStandalonePackageForRemoteWebSrv, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.PublishStandalonePackageForRemoteWebSrv(ctx, b, publish, pkgExecID, webSrvHostID)
	})
}

func (d *Delivery) PublishMobileManifest(ctx context.Context, packageID int64) error {
	return d.client.runExtOp(ctx, OpW5PackagesPublishMobileManifest, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.PublishMobileManifest(ctx, b, packageID)
	})
}

func (d *Delivery) PrePublishMobilePackage(ctx context.Context, packageID int64) error {
	return d.client.runExtOp(ctx, OpW5PackagesPrePublishMobilePackage, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.PrePublishMobilePackage(ctx, b, packageID)
	})
}

func (d *Delivery) PrePublishMobilePackageForRemoteWebSrv(ctx context.Context, packageID int64, webSrvHostID string) error {
	return d.client.runExtOp(ctx, OpW5PackagesPrePublishMobilePackageForRemoteWebSrv, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.PrePublishMobilePackageForRemoteWebSrv(ctx, b, packageID, webSrvHostID)
	})
}

func (d *Delivery) PublishMobilePackage(ctx context.Context, packageID int64) error {
	return d.client.runExtOp(ctx, OpW5PackagesPublishMobilePackage, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.PublishMobilePackage(ctx, b, packageID)
	})
}

func (d *Delivery) UnpublishMobilePackage(ctx context.Context, packageID int64) error {
	return d.client.runExtOp(ctx, OpW5PackagesUnpublishMobilePackage, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.UnpublishMobilePackage(ctx, b, packageID)
	})
}

func (d *Delivery) PublishStandaloneIosPackage(ctx context.Context, publish bool, pkgExecID int64) error {
	return d.client.runExtOp(ctx, OpW5PackagesPublishStandaloneIosPackage, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.PublishStandaloneIosPackage(ctx, b, publish, pkgExecID)
	})
}

func (d *Delivery) CancelRecordNewPackage(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5PackagesCancelRecordNewPackage, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.CancelRecordNewPackage(ctx, b, requestID)
	})
}

func (d *Delivery) AllowSharedPrerequisitesInstallation(ctx context.Context, packageID int64, allow bool) error {
	return d.client.runExtOp(ctx, OpW5PackagesAllowSharedPrerequisitesInstallation, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.AllowSharedPrerequisitesInstallation(ctx, b, packageID, allow)
	})
}

func (d *Delivery) ResolvePackageLcid(ctx context.Context, packageID int64, lcid int) error {
	return d.client.runExtOp(ctx, OpW5PackagesResolvePackageLcid, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.ResolvePackageLcid(ctx, b, packageID, lcid)
	})
}

func (d *Delivery) GetUserAgreements(ctx context.Context) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PackagesGetUserAgreements, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetUserAgreements(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetUserAgreements", err)
	}
	return out, nil
}

func (d *Delivery) RecordVapmPackageAsync(ctx context.Context, fileID string, options map[string]any) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesRecordVapmPackageAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.RecordVapmPackageAsync(ctx, b, fileID, options)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete RecordVapmPackageAsync", err)
	}
	return out, nil
}

func (d *Delivery) GetIntranetFolderForNewPackage(ctx context.Context, productName, productVersion string) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesGetIntranetFolderForNewPackage, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetIntranetFolderForNewPackage(ctx, b, productName, productVersion)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete GetIntranetFolderForNewPackage", err)
	}
	return out, nil
}

func (d *Delivery) GetIntranetFolderForPackage(ctx context.Context, packageID int64) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesGetIntranetFolderForPackage, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetIntranetFolderForPackage(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete GetIntranetFolderForPackage", err)
	}
	return out, nil
}

func (d *Delivery) RecordNewPackage(ctx context.Context, pkgName, fileID, folder, prodName, prodVer, dispName, dispVer string) (int64, error) {
	var out int64
	err := d.client.runExtOp(ctx, OpW5PackagesRecordNewPackage, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.RecordNewPackage(ctx, b, pkgName, fileID, folder, prodName, prodVer, dispName, dispVer)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete RecordNewPackage", err)
	}
	return out, nil
}

func (d *Delivery) RecordNewPackage2(ctx context.Context, pkgName, fileID, folder, prodName, prodVer, dispName, dispVer string) (int64, error) {
	var out int64
	err := d.client.runExtOp(ctx, OpW5PackagesRecordNewPackage2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.RecordNewPackage2(ctx, b, pkgName, fileID, folder, prodName, prodVer, dispName, dispVer)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete RecordNewPackage2", err)
	}
	return out, nil
}

func (d *Delivery) RecordNewPackageAsync(ctx context.Context, pkgName, fileID, folder, prodName, prodVer, dispName, dispVer string) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesRecordNewPackageAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.RecordNewPackageAsync(ctx, b, pkgName, fileID, folder, prodName, prodVer, dispName, dispVer)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete RecordNewPackageAsync", err)
	}
	return out, nil
}

func (d *Delivery) RecordNewPackage3(ctx context.Context, fileID string, options map[string]any) (int64, error) {
	var out int64
	err := d.client.runExtOp(ctx, OpW5PackagesRecordNewPackage3, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.RecordNewPackage3(ctx, b, fileID, options)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete RecordNewPackage3", err)
	}
	return out, nil
}

func (d *Delivery) RecordNewPackage3Async(ctx context.Context, fileID string, options map[string]any) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesRecordNewPackage3Async, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.RecordNewPackage3Async(ctx, b, fileID, options)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete RecordNewPackage3Async", err)
	}
	return out, nil
}

func (d *Delivery) RemovePackage2(ctx context.Context, packageID int64) (RemovePackage2Result, error) {
	var out RemovePackage2Result
	err := d.client.runExtOp(ctx, OpW5PackagesRemovePackage2, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.RemovePackage2(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return RemovePackage2Result{}, upstreamError("could not complete RemovePackage2", err)
	}
	return out, nil
}

func (d *Delivery) GetPackageLoginScript(ctx context.Context, packageID int64) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesGetLoginScript, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPackageLoginScript(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete GetPackageLoginScript", err)
	}
	return out, nil
}

func (d *Delivery) GetPackageLicenseKey(ctx context.Context, packageID int64) (PackageLicenseKeyResult, error) {
	var out PackageLicenseKeyResult
	err := d.client.runExtOp(ctx, OpW5PackagesGetLicenseKey, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPackageLicenseKey(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return PackageLicenseKeyResult{}, upstreamError("could not complete GetPackageLicenseKey", err)
	}
	return out, nil
}

func (d *Delivery) SetPackageLicenseKey(ctx context.Context, packageID int64, keyFileName string, data []byte, removeExisting bool) error {
	return d.client.runExtOp(ctx, OpW5PackagesSetLicenseKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.SetPackageLicenseKey(ctx, b, packageID, keyFileName, data, removeExisting)
	})
}

func (d *Delivery) ReadPkgCfgFile(ctx context.Context, packageID int64, fileName string) ([]byte, error) {
	var out []byte
	err := d.client.runExtOp(ctx, OpW5PackagesReadPkgCfgFile, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.ReadPkgCfgFile(ctx, b, packageID, fileName)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ReadPkgCfgFile", err)
	}
	return out, nil
}

func (d *Delivery) WritePkgCfgFile(ctx context.Context, packageID int64, fileName string, data []byte) error {
	return d.client.runExtOp(ctx, OpW5PackagesWritePkgCfgFile, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.WritePkgCfgFile(ctx, b, packageID, fileName, data)
	})
}

func (d *Delivery) ReadKpdFile(ctx context.Context, packageID int64) ([]byte, error) {
	var out []byte
	err := d.client.runExtOp(ctx, OpW5PackagesReadKpdFile, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.ReadKpdFile(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ReadKpdFile", err)
	}
	return out, nil
}

func (d *Delivery) GetKpdProfileString(ctx context.Context, packageID int64, profile, key string) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesGetKpdProfileString, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetKpdProfileString(ctx, b, packageID, profile, key)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete GetKpdProfileString", err)
	}
	return out, nil
}

func (d *Delivery) WriteKpdProfileString(ctx context.Context, packageID int64, profile, key, value string) error {
	return d.client.runExtOp(ctx, OpW5PackagesWriteKpdProfileString, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.WriteKpdProfileString(ctx, b, packageID, profile, key, value)
	})
}

func (d *Delivery) GetPackageRebootOptions(ctx context.Context, packageID int64) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PackagesGetRebootOptionsEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPackageRebootOptions(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetPackageRebootOptions", err)
	}
	return out, nil
}

func (d *Delivery) GetIncompatibleAppsInfo(ctx context.Context, packageID int64) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PackagesGetIncompatibleAppsInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetIncompatibleAppsInfo(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetIncompatibleAppsInfo", err)
	}
	return out, nil
}

func (d *Delivery) SetRemoveIncompatibleApps(ctx context.Context, packageID int64, remove bool) error {
	return d.client.runExtOp(ctx, OpW5PackagesSetRemoveIncompatibleApps, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.SetRemoveIncompatibleApps(ctx, b, packageID, remove)
	})
}

func (d *Delivery) CreateExecutablePkgAsync(ctx context.Context, packageID int64, options map[string]any) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesCreateExecutablePkgAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.CreateExecutablePkgAsync(ctx, b, packageID, options)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete CreateExecutablePkgAsync", err)
	}
	return out, nil
}

func (d *Delivery) CancelCreateExecutablePkg(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5PackagesCancelCreateExecutablePkg, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.CancelCreateExecutablePkg(ctx, b, requestID)
	})
}

func (d *Delivery) UpdateBasesInPackagesAsync(ctx context.Context, packageIDs []int64) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesUpdateBasesInPackagesAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.UpdateBasesInPackagesAsync(ctx, b, packageIDs)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete UpdateBasesInPackagesAsync", err)
	}
	return out, nil
}

func (d *Delivery) CancelUpdateBasesInPackages(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5PackagesCancelUpdateBasesInPackages, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.CancelUpdateBasesInPackages(ctx, b, requestID)
	})
}

func (d *Delivery) RetranslateToVServerAsync(ctx context.Context, packageID int64, vServerID int64) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesRetranslateToVServerAsync, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.RetranslateToVServerAsync(ctx, b, packageID, vServerID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete RetranslateToVServerAsync", err)
	}
	return out, nil
}

func (d *Delivery) GetPackageMoveRuleInfo(ctx context.Context, ruleID int64) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PackagesGetMoveRuleInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPackageMoveRuleInfo(ctx, b, ruleID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetPackageMoveRuleInfo", err)
	}
	return out, nil
}

func (d *Delivery) GetExecutablePkgFileAsync(ctx context.Context, pkgExecID int64) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesGetExecutablePkgFileAsync, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetExecutablePkgFileAsync(ctx, b, pkgExecID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete GetExecutablePkgFileAsync", err)
	}
	return out, nil
}

func (d *Delivery) CancelGetExecutablePkgFile(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5PackagesCancelGetExecutablePkgFile, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.CancelGetExecutablePkgFile(ctx, b, requestID)
	})
}

func (d *Delivery) GetEulaText(ctx context.Context, eulaID int64) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesGetEulaText, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetEulaText(ctx, b, eulaID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete GetEulaText", err)
	}
	return out, nil
}

func (d *Delivery) AcceptPackageEulas(ctx context.Context, eulaIDs []int64) error {
	return d.client.runExtOp(ctx, OpW5PackagesAcceptEulas, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.AcceptPackageEulas(ctx, b, eulaIDs)
	})
}

func (d *Delivery) ResetDefaultServerSpecificSettings(ctx context.Context, packageID int64) error {
	return d.client.runExtOp(ctx, OpW5PackagesResetDefaultServerSpecificSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.ResetDefaultServerSpecificSettings(ctx, b, packageID)
	})
}

func (d *Delivery) AddExtendedSign(ctx context.Context, packageID int64, signData []byte) error {
	return d.client.runExtOp(ctx, OpW5PackagesAddExtendedSign, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.AddExtendedSign(ctx, b, packageID, signData)
	})
}

func (d *Delivery) AddExtendedSignAsync(ctx context.Context, packageID int64, signData []byte) error {
	return d.client.runExtOp(ctx, OpW5PackagesAddExtendedSignAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.AddExtendedSignAsync(ctx, b, packageID, signData)
	})
}

func (d *Delivery) GetPackageInfoFromArchive(ctx context.Context, fileID string) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PackagesGetPackageInfoFromArchive, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPackageInfoFromArchive(ctx, b, fileID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetPackageInfoFromArchive", err)
	}
	return out, nil
}

func (d *Delivery) GetPackagePlugin(ctx context.Context, packageID int64) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PackagesGetPackagePlugin, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPackagePlugin(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetPackagePlugin", err)
	}
	return out, nil
}

func (d *Delivery) UpdateCleanerFileAsync2(ctx context.Context, packageID int64) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5PackagesUpdateCleanerFileAsync2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.UpdateCleanerFileAsync2(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete UpdateCleanerFileAsync2", err)
	}
	return out, nil
}

func (d *Delivery) CancelUpdateCleanerFileAsync(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5PackagesCancelUpdateCleanerFileAsync, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.CancelUpdateCleanerFileAsync(ctx, b, requestID)
	})
}

func (d *Delivery) GetPackageInfo3(ctx context.Context, packageID int64) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PackagesGetPackageInfo3, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPackageInfo3(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetPackageInfo3", err)
	}
	return out, nil
}

func (d *Delivery) PackageSSRead(ctx context.Context, storageDescr, name, version, section string, timeoutMsec int) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PackagesSS_Read, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.PackageSSRead(ctx, b, storageDescr, name, version, section, timeoutMsec)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete PackageSSRead", err)
	}
	return out, nil
}

func (d *Delivery) PackageSSWrite(ctx context.Context, storageDescr, name, version, section string, data map[string]any, timeoutMsec, opType int) error {
	return d.client.runExtOp(ctx, OpW5PackagesSS_Write, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.PackageSSWrite(ctx, b, storageDescr, name, version, section, data, timeoutMsec, opType)
	})
}

func (d *Delivery) PackageSSSectionOperation(ctx context.Context, storageDescr, name, version, section string, timeoutMsec, opType int) error {
	return d.client.runExtOp(ctx, OpW5PackagesSS_SectionOperation, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.PackageSSSectionOperation(ctx, b, storageDescr, name, version, section, timeoutMsec, opType)
	})
}

func (d *Delivery) PackageSSGetNames(ctx context.Context, storageDescr, name, version string, timeoutMsec int) ([]string, error) {
	var out []string
	err := d.client.runExtOp(ctx, OpW5PackagesSS_GetNames, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.PackageSSGetNames(ctx, b, storageDescr, name, version, timeoutMsec)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete PackageSSGetNames", err)
	}
	return out, nil
}

func (d *Delivery) GetPatchTemplate(ctx context.Context, patchID int64, locID int) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PatchParametersGetTemplate, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPatchTemplate(ctx, b, patchID, locID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetPatchTemplate", err)
	}
	return out, nil
}

func (d *Delivery) SetPatchParameterValues(ctx context.Context, patchID int64, locID int, values map[string]any) error {
	return d.client.runExtOp(ctx, OpW5PatchParametersSetValues, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.SetPatchParameterValues(ctx, b, patchID, locID, values)
	})
}

func (d *Delivery) GetPatchParameterValues(ctx context.Context, patchID int64, locID int) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PatchParametersGetValues, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPatchParameterValues(ctx, b, patchID, locID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetPatchParameterValues", err)
	}
	return out, nil
}

func (d *Delivery) SetPatchParameterValuesByPkg(ctx context.Context, packageID int64, values map[string]any) error {
	return d.client.runExtOp(ctx, OpW5PatchParametersSetValuesByPkg, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.SetPatchParameterValuesByPkg(ctx, b, packageID, values)
	})
}

func (d *Delivery) GetPatchParameterValuesByPkg(ctx context.Context, packageID int64) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PatchParametersGetValuesByPkg, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPatchParameterValuesByPkg(ctx, b, packageID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetPatchParameterValuesByPkg", err)
	}
	return out, nil
}

func (d *Delivery) ApprovePatch(ctx context.Context, patchID string, options map[string]any) error {
	return d.client.runExtOp(ctx, OpW5AKPatchesApprovePatch, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.ApprovePatch(ctx, b, patchID, options)
	})
}

func (d *Delivery) ForbidPatch(ctx context.Context, patchID string, options map[string]any) error {
	return d.client.runExtOp(ctx, OpW5AKPatchesForbidPatch, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.ForbidPatch(ctx, b, patchID, options)
	})
}

func (d *Delivery) SetProductAutoUpdateState(ctx context.Context, product map[string]any) error {
	return d.client.runExtOp(ctx, OpW5IVapmSrvServiceSetProductAutoUpdateState, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.SetProductAutoUpdateState(ctx, b, product)
	})
}

func (d *Delivery) AddTrafficRestriction(ctx context.Context, restriction map[string]any) (int64, error) {
	var out int64
	err := d.client.runExtOp(ctx, OpW5TrafficManagerAddRestriction, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.AddTrafficRestriction(ctx, b, restriction)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete AddTrafficRestriction", err)
	}
	return out, nil
}

func (d *Delivery) UpdateTrafficRestriction(ctx context.Context, restrictionID int64, restriction map[string]any) error {
	return d.client.runExtOp(ctx, OpW5TrafficManagerUpdateRestriction, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.UpdateTrafficRestriction(ctx, b, restrictionID, restriction)
	})
}

func (d *Delivery) GetDefaultUpdateAgentRegistrationInfo(ctx context.Context) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5UaControlGetDefaultUpdateAgentRegistrationInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetDefaultUpdateAgentRegistrationInfo(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetDefaultUpdateAgentRegistrationInfo", err)
	}
	return out, nil
}

func (d *Delivery) RegisterUpdateAgent(ctx context.Context, info map[string]any) error {
	return d.client.runExtOp(ctx, OpW5UaControlRegisterUpdateAgent, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.RegisterUpdateAgent(ctx, b, info)
	})
}

func (d *Delivery) ModifyUpdateAgent(ctx context.Context, uaHostID string, info map[string]any) error {
	return d.client.runExtOp(ctx, OpW5UaControlModifyUpdateAgent, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.ModifyUpdateAgent(ctx, b, uaHostID, info)
	})
}

func (d *Delivery) UnregisterUpdateAgent(ctx context.Context, uaHostID string) error {
	return d.client.runExtOp(ctx, OpW5UaControlUnregisterUpdateAgent, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.UnregisterUpdateAgent(ctx, b, uaHostID)
	})
}

func (d *Delivery) GetUpdateAgentInfoNative(ctx context.Context, uaHostID string) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5UaControlGetUpdateAgentInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetUpdateAgentInfoNative(ctx, b, uaHostID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetUpdateAgentInfoNative", err)
	}
	return out, nil
}

func (d *Delivery) GetUpdateAgentsDisplayInfoForHost(ctx context.Context, hostID string) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5UaControlGetUpdateAgentsDisplayInfoForHost, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetUpdateAgentsDisplayInfoForHost(ctx, b, hostID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetUpdateAgentsDisplayInfoForHost", err)
	}
	return out, nil
}

func (d *Delivery) RegisterDmzGateway(ctx context.Context, info map[string]any) error {
	return d.client.runExtOp(ctx, OpW5UaControlRegisterDmzGateway, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.RegisterDmzGateway(ctx, b, info)
	})
}

func (d *Delivery) RemoveUpdates(ctx context.Context, bundleIDs []string) error {
	return d.client.runExtOp(ctx, OpW5UpdatesRemoveUpdates, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.RemoveUpdates(ctx, b, bundleIDs)
	})
}

func (d *Delivery) CancelRemoveUpdates(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5UpdatesRemoveUpdatesCancel, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.CancelRemoveUpdates(ctx, b, requestID)
	})
}

func (d *Delivery) UpdateComponentsAsync(ctx context.Context, params map[string]any, requestID string) error {
	return d.client.runExtOp(ctx, OpW5UpdCompsUpdateAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.UpdateComponentsAsync(ctx, b, params, requestID)
	})
}

func (d *Delivery) AsyncUpdateComponents(ctx context.Context, params map[string]any) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5UpdCompsAsyncUpdate, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.AsyncUpdateComponents(ctx, b, params)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete AsyncUpdateComponents", err)
	}
	return out, nil
}

func (d *Delivery) StopComponentUpdates(ctx context.Context, requestID string, wait bool) error {
	return d.client.runExtOp(ctx, OpW5UpdCompsStop, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.StopComponentUpdates(ctx, b, requestID, wait)
	})
}

func (d *Delivery) DownloadDistributiveAsync(ctx context.Context, distribLocID int, extendedSettings map[string]any) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5KLEVerControlDownloadDistributiveAsync, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.DownloadDistributiveAsync(ctx, b, distribLocID, extendedSettings)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete DownloadDistributiveAsync", err)
	}
	return out, nil
}

func (d *Delivery) CancelDownloadDistributive(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5KLEVerControlCancelDownloadDistributive, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.CancelDownloadDistributive(ctx, b, requestID)
	})
}

func (d *Delivery) GetDownloadDistributiveResult(ctx context.Context, requestID string) (string, error) {
	var out string
	err := d.client.runExtOp(ctx, OpW5KLEVerControlGetDownloadDistributiveResult, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetDownloadDistributiveResult(ctx, b, requestID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete GetDownloadDistributiveResult", err)
	}
	return out, nil
}

func (d *Delivery) ChangeCreatePackage(ctx context.Context, toCreate, notToCreate []int64, params map[string]any) error {
	return d.client.runExtOp(ctx, OpW5KLEVerControlChangeCreatePackage, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.ChangeCreatePackage(ctx, b, toCreate, notToCreate, params)
	})
}

func (d *Delivery) GetEulasIDsForPatchPrerequisites(ctx context.Context, patchGlobalID int64, lcid int) ([]int64, error) {
	var out []int64
	err := d.client.runExtOp(ctx, OpW5VapmControlGetEulasIdsForPatchPrerequisites, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetEulasIDsForPatchPrerequisites(ctx, b, patchGlobalID, lcid)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetEulasIDsForPatchPrerequisites", err)
	}
	return out, nil
}

func (d *Delivery) GetSupportedLcidsForPatchPrerequisites(ctx context.Context, patchGlobalID int64, originalLcid int) ([]int, error) {
	var out []int
	err := d.client.runExtOp(ctx, OpW5VapmControlGetSupportedLcidsForPatchPrerequisites, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetSupportedLcidsForPatchPrerequisites(ctx, b, patchGlobalID, originalLcid)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetSupportedLcidsForPatchPrerequisites", err)
	}
	return out, nil
}

func (d *Delivery) DownloadPatchAsync(ctx context.Context, patchGlobalID int64, lcid int, requestID string) error {
	return d.client.runExtOp(ctx, OpW5VapmControlDownloadPatchAsync, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.DownloadPatchAsync(ctx, b, patchGlobalID, lcid, requestID)
	})
}

func (d *Delivery) CancelDownloadPatch(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5VapmControlCancelDownloadPatch, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.CancelDownloadPatch(ctx, b, requestID)
	})
}

func (d *Delivery) GetDownloadPatchDataChunk(ctx context.Context, requestID string, startPos, maxSize int) ([]byte, error) {
	var out []byte
	err := d.client.runExtOp(ctx, OpW5VapmControlGetDownloadPatchDataChunk, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetDownloadPatchDataChunk(ctx, b, requestID, startPos, maxSize)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read patch data chunk", err)
	}
	return out, nil
}

func (d *Delivery) GetDownloadPatchResult(ctx context.Context, requestID string) (VapmDownloadPatchResult, error) {
	var out VapmDownloadPatchResult
	err := d.client.runExtOp(ctx, OpW5VapmControlGetDownloadPatchResult, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetDownloadPatchResult(ctx, b, requestID)
		return rerr
	})
	if err != nil {
		return VapmDownloadPatchResult{}, upstreamError("could not complete GetDownloadPatchResult", err)
	}
	return out, nil
}

func (d *Delivery) DeleteFilesForUpdates(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5VapmControlDeleteFilesForUpdates, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.DeleteFilesForUpdates(ctx, b, requestID)
	})
}

func (d *Delivery) DeleteFilesForAllMicrosoftUpdates(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5VapmControlDeleteFilesForAllMicrosoftUpdates, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.DeleteFilesForAllMicrosoftUpdates(ctx, b, requestID)
	})
}

func (d *Delivery) DeleteFilesForAll3rdPartyUpdates(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5VapmControlDeleteFilesForAll3rdPartyUpdates, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.DeleteFilesForAll3rdPartyUpdates(ctx, b, requestID)
	})
}

func (d *Delivery) DeleteFilesForAllUpdates(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5VapmControlDeleteFilesForAllUpdates, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.DeleteFilesForAllUpdates(ctx, b, requestID)
	})
}

func (d *Delivery) CancelDeleteFilesForUpdates(ctx context.Context, requestID string) error {
	return d.client.runExtOp(ctx, OpW5VapmControlCancelDeleteFilesForUpdates, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.CancelDeleteFilesForUpdates(ctx, b, requestID)
	})
}

func (d *Delivery) InitiateVapmDownload(ctx context.Context, updateSource int) error {
	return d.client.runExtOp(ctx, OpW5VapmControlInitiateDownload, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.InitiateVapmDownload(ctx, b, updateSource)
	})
}

func (d *Delivery) GetUpdateSupportedLanguagesFilter(ctx context.Context, updateSource int) ([]string, error) {
	var out []string
	err := d.client.runExtOp(ctx, OpW5VapmControlGetUpdateSupportedLanguagesFilter, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetUpdateSupportedLanguagesFilter(ctx, b, updateSource)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetUpdateSupportedLanguagesFilter", err)
	}
	return out, nil
}

func (d *Delivery) GetPendingRulesTasks(ctx context.Context) ([]string, error) {
	var out []string
	err := d.client.runExtOp(ctx, OpW5VapmControlGetPendingRulesTasks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPendingRulesTasks(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetPendingRulesTasks", err)
	}
	return out, nil
}

func (d *Delivery) ChangePatchApproval(ctx context.Context, updates []any, approvalState int) error {
	return d.client.runExtOp(ctx, OpW5VapmControlChangeApproval, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.ChangePatchApproval(ctx, b, updates, approvalState)
	})
}

func (d *Delivery) GetEulasIDsForUpdates(ctx context.Context, updates []any, lcid int) ([]int64, error) {
	var out []int64
	err := d.client.runExtOp(ctx, OpW5VapmControlGetEulasIdsForUpdates, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetEulasIDsForUpdates(ctx, b, updates, lcid)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetEulasIDsForUpdates", err)
	}
	return out, nil
}

func (d *Delivery) GetVapmEulaParams(ctx context.Context, eulaID int64) (*VapmEulaParams, error) {
	var out *VapmEulaParams
	err := d.client.runExtOp(ctx, OpW5VapmControlGetEulaParams, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetVapmEulaParams(ctx, b, eulaID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetVapmEulaParams", err)
	}
	return out, nil
}

func (d *Delivery) GetVapmEulasInfo(ctx context.Context, eulaIDs []int64) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5VapmControlGetEulasInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetVapmEulasInfo(ctx, b, eulaIDs)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetVapmEulasInfo", err)
	}
	return out, nil
}

func (d *Delivery) AcceptVapmEulas(ctx context.Context, eulaIDs []int64) error {
	return d.client.runExtOp(ctx, OpW5VapmControlAcceptEulas, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.AcceptVapmEulas(ctx, b, eulaIDs)
	})
}

func (d *Delivery) DeclineVapmEulas(ctx context.Context, eulaIDs []int64) error {
	return d.client.runExtOp(ctx, OpW5VapmControlDeclineEulas, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.DeclineVapmEulas(ctx, b, eulaIDs)
	})
}

func (d *Delivery) ChangeVulnerabilityIgnorance(ctx context.Context, vulnUID, hostID string, ignore bool) error {
	return d.client.runExtOp(ctx, OpW5VapmControlChangeVulnerabilityIgnorance, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.ChangeVulnerabilityIgnorance(ctx, b, vulnUID, hostID, ignore)
	})
}

func (d *Delivery) SetPackagesToFixVulnerability(ctx context.Context, vulnUID string, packages []any, params map[string]any) error {
	return d.client.runExtOp(ctx, OpW5VapmControlSetPackagesToFixVulnerability, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.SetPackagesToFixVulnerability(ctx, b, vulnUID, packages, params)
	})
}

func (d *Delivery) GetEulasIDsForVulnerabilitiesPatches(ctx context.Context, vulns []any, lcid int) ([]int64, error) {
	var out []int64
	err := d.client.runExtOp(ctx, OpW5VapmControlGetEulasIdsForVulnerabilitiesPatches, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetEulasIDsForVulnerabilitiesPatches(ctx, b, vulns, lcid)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetEulasIDsForVulnerabilitiesPatches", err)
	}
	return out, nil
}

func (d *Delivery) GetEulasIDsForVulnerabilitiesPatches2(ctx context.Context, vulns []any, lcid int, params map[string]any) ([]int64, error) {
	var out []int64
	err := d.client.runExtOp(ctx, OpW5VapmControlGetEulasIdsForVulnerabilitiesPatches2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetEulasIDsForVulnerabilitiesPatches2(ctx, b, vulns, lcid, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetEulasIDsForVulnerabilitiesPatches2", err)
	}
	return out, nil
}

func (l *Licensing) AddInvLicenseProduct(ctx context.Context, data map[string]any) (int64, error) {
	var out int64
	err := l.client.runExtOp(ctx, OpW5InvLicenseProductsAddLicenseProduct, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.AddInvLicenseProduct(ctx, b, data)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete AddInvLicenseProduct", err)
	}
	return out, nil
}

func (l *Licensing) UpdateInvLicenseProduct(ctx context.Context, id int64, data map[string]any) error {
	return l.client.runExtOp(ctx, OpW5InvLicenseProductsUpdateLicenseProduct, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.UpdateInvLicenseProduct(ctx, b, id, data)
	})
}

func (l *Licensing) AddInvLicenseKey(ctx context.Context, data map[string]any) (int64, error) {
	var out int64
	err := l.client.runExtOp(ctx, OpW5InvLicenseProductsAddLicenseKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.AddInvLicenseKey(ctx, b, data)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete AddInvLicenseKey", err)
	}
	return out, nil
}

func (l *Licensing) UpdateInvLicenseKey(ctx context.Context, id int64, data map[string]any) error {
	return l.client.runExtOp(ctx, OpW5InvLicenseProductsUpdateLicenseKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.UpdateInvLicenseKey(ctx, b, id, data)
	})
}

func (l *Licensing) DeleteInvLicenseKey(ctx context.Context, id int64) error {
	return l.client.runExtOp(ctx, OpW5InvLicenseProductsDeleteLicenseKey, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.DeleteInvLicenseKey(ctx, b, id)
	})
}

func (l *Licensing) SynchronizeLicInfo2(ctx context.Context) error {
	return l.client.runExtOp(ctx, OpW5LicenseInfoSyncSynchronizeLicInfo2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.SynchronizeLicInfo2(ctx, b)
	})
}

func (l *Licensing) TryToUninstallLicense(ctx context.Context, current bool) error {
	return l.client.runExtOp(ctx, OpW5LicenseInfoSyncTryToUnistallLicense, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.TryToUninstallLicense(ctx, b, current)
	})
}

func (l *Licensing) IsLicForSaasValid2(ctx context.Context, keyInfo map[string]any) (bool, error) {
	var out bool
	err := l.client.runExtOp(ctx, OpW5LicenseInfoSyncIsLicForSaasValid2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.IsLicForSaasValid2(ctx, b, keyInfo)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete IsLicForSaasValid2", err)
	}
	return out, nil
}

func (l *Licensing) TryToInstallLicForSaas2(ctx context.Context, keyInfo map[string]any, asCurrent bool) error {
	return l.client.runExtOp(ctx, OpW5LicenseInfoSyncTryToInstallLicForSaas2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.TryToInstallLicForSaas2(ctx, b, keyInfo, asCurrent)
	})
}

func (l *Licensing) IsPCloudKey(ctx context.Context, productID int) (bool, error) {
	var out bool
	err := l.client.runExtOp(ctx, OpW5LicenseInfoSyncIsPCloudKey, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.IsPCloudKey(ctx, b, productID)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete IsPCloudKey", err)
	}
	return out, nil
}

func (l *Licensing) IsPCloudKey2(ctx context.Context, keyInfo map[string]any) (bool, error) {
	var out bool
	err := l.client.runExtOp(ctx, OpW5LicenseInfoSyncIsPCloudKey2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.IsPCloudKey2(ctx, b, keyInfo)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete IsPCloudKey2", err)
	}
	return out, nil
}

func (l *Licensing) AcquireKeysForProductOnHost(ctx context.Context, hostName, product, version string) (HostProductKeys, error) {
	var out HostProductKeys
	err := l.client.runExtOp(ctx, OpW5LicenseInfoSyncAcquireKeysForProductOnHost, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.AcquireKeysForProductOnHost(ctx, b, hostName, product, version)
		return rerr
	})
	if err != nil {
		return HostProductKeys{}, upstreamError("could not complete AcquireKeysForProductOnHost", err)
	}
	return out, nil
}

func (l *Licensing) AcquireKeysForProductOnHost2(ctx context.Context, hostName, product, version string) (HostProductKeys, error) {
	var out HostProductKeys
	err := l.client.runExtOp(ctx, OpW5LicenseInfoSyncAcquireKeysForProductOnHost2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.AcquireKeysForProductOnHost2(ctx, b, hostName, product, version)
		return rerr
	})
	if err != nil {
		return HostProductKeys{}, upstreamError("could not complete AcquireKeysForProductOnHost2", err)
	}
	return out, nil
}

func (l *Licensing) GetKeyDataForHost(ctx context.Context, serial, hostName, product, version string) (HostProductKeys, error) {
	var out HostProductKeys
	err := l.client.runExtOp(ctx, OpW5LicenseInfoSyncGetKeyDataForHost, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.GetKeyDataForHost(ctx, b, serial, hostName, product, version)
		return rerr
	})
	if err != nil {
		return HostProductKeys{}, upstreamError("could not complete GetKeyDataForHost", err)
	}
	return out, nil
}

func (l *Licensing) InstallLicenseKey(ctx context.Context, keyInfo map[string]any) error {
	return l.client.runExtOp(ctx, OpW5LicenseKeysInstallKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.InstallLicenseKey(ctx, b, keyInfo)
	})
}

func (l *Licensing) UninstallLicenseKey(ctx context.Context, keyInfo map[string]any) error {
	return l.client.runExtOp(ctx, OpW5LicenseKeysUninstallKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.UninstallLicenseKey(ctx, b, keyInfo)
	})
}

func (l *Licensing) GetLicenseKeyData(ctx context.Context, keyInfo map[string]any) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := l.client.runExtOp(ctx, OpW5LicenseKeysGetKeyData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.GetLicenseKeyData(ctx, b, keyInfo)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetLicenseKeyData", err)
	}
	return out, nil
}

func (l *Licensing) EnumLicenseKeys(ctx context.Context, fields, order []string, options map[string]any, timeoutSec int) (LicenseEnumResponse, error) {
	var out LicenseEnumResponse
	err := l.client.runExtOp(ctx, OpW5LicenseKeysEnumKeys, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.EnumLicenseKeys(ctx, b, fields, order, options, timeoutSec)
		return rerr
	})
	if err != nil {
		return LicenseEnumResponse{}, upstreamError("could not complete EnumLicenseKeys", err)
	}
	return out, nil
}

func (l *Licensing) AcquireKeyHosts(ctx context.Context, inData map[string]any, fields, order []string, options map[string]any, timeoutSec int) (LicenseEnumResponse, error) {
	var out LicenseEnumResponse
	err := l.client.runExtOp(ctx, OpW5LicenseKeysAcquireKeyHosts, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.AcquireKeyHosts(ctx, b, inData, fields, order, options, timeoutSec)
		return rerr
	})
	if err != nil {
		return LicenseEnumResponse{}, upstreamError("could not complete AcquireKeyHosts", err)
	}
	return out, nil
}

func (l *Licensing) CheckSaasLicenseValid(ctx context.Context, keyInfo map[string]any) (bool, error) {
	var out bool
	err := l.client.runExtOp(ctx, OpW5LicenseKeysCheckIfSaasLicenseIsValid, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.CheckSaasLicenseValid(ctx, b, keyInfo)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not complete CheckSaasLicenseValid", err)
	}
	return out, nil
}

func (l *Licensing) SaasTryToInstallLicense(ctx context.Context, keyInfo map[string]any, asCurrent bool) error {
	return l.client.runExtOp(ctx, OpW5LicenseKeysSaasTryToInstall, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.SaasTryToInstallLicense(ctx, b, keyInfo, asCurrent)
	})
}

func (l *Licensing) SaasTryToUninstallLicense(ctx context.Context, keyInfo map[string]any) error {
	return l.client.runExtOp(ctx, OpW5LicenseKeysSaasTryToUninstall, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.SaasTryToUninstallLicense(ctx, b, keyInfo)
	})
}

func (l *Licensing) AdjustLicenseKey(ctx context.Context, keyInfo map[string]any) error {
	return l.client.runExtOp(ctx, OpW5LicenseKeysAdjustKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.AdjustLicenseKey(ctx, b, keyInfo)
	})
}

func (l *Licensing) DownloadLicenseKeyFiles(ctx context.Context, activationCode string) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := l.client.runExtOp(ctx, OpW5LicenseKeysDownloadKeyFiles, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.DownloadLicenseKeyFiles(ctx, b, activationCode)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete DownloadLicenseKeyFiles", err)
	}
	return out, nil
}
