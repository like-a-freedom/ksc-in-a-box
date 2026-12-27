package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (l *Licensing) ListProducts(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]jsontext.Value
	err := l.client.runExtOp(ctx, OpListLicenseProducts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.GetLicenseProducts(ctx, b, nil)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list license products", err)
	}
	return decodeRawSlice(out)
}

func (l *Licensing) DeleteProduct(ctx context.Context, id int64) error {
	return l.client.runExtOp(ctx, OpDeleteLicenseProduct, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.DeleteLicenseProduct(ctx, b, id)
	})
}

func (l *Licensing) IsLimitedMode(ctx context.Context, functionality uint32) (bool, error) {
	var out bool
	err := l.client.runExtOp(ctx, OpGetLicenseLimitedMode, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.IsLicenseLimitedMode(ctx, b, functionality)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check license limited mode", err)
	}
	return out, nil
}

func (l *Licensing) TotalCount(ctx context.Context, functionality uint32) (uint32, error) {
	var out uint32
	err := l.client.runExtOp(ctx, OpGetTotalLicenseCount, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.GetTotalLicenseCount(ctx, b, functionality)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get total license count", err)
	}
	return out, nil
}

func (l *Licensing) FreeCount(ctx context.Context, functionality uint32) (uint32, error) {
	var out uint32
	err := l.client.runExtOp(ctx, OpGetFreeLicenseCount, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.GetFreeLicenseCount(ctx, b, functionality)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get free license count", err)
	}
	return out, nil
}

func (l *Licensing) UsageStatistics(ctx context.Context, serial string) ([]kscapi.LicenseUsageStat, error) {
	var out []kscapi.LicenseUsageStat
	err := l.client.runExtOp(ctx, OpGetLicenseUsageBySerial, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.GetLicenseUsageStatistics(ctx, b, serial)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get license usage statistics", err)
	}
	return out, nil
}

// --- W6 Access Control & TOTP ---

func (l *Licensing) AddInvLicenseProduct(ctx context.Context, data map[string]any) (int64, error) {
	var out int64
	err := l.client.runExtOp(ctx, OpInvLicenseProductsAddLicenseProduct, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return l.client.runExtOp(ctx, OpInvLicenseProductsUpdateLicenseProduct, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.UpdateInvLicenseProduct(ctx, b, id, data)
	})
}

func (l *Licensing) AddInvLicenseKey(ctx context.Context, data map[string]any) (int64, error) {
	var out int64
	err := l.client.runExtOp(ctx, OpInvLicenseProductsAddLicenseKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return l.client.runExtOp(ctx, OpInvLicenseProductsUpdateLicenseKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.UpdateInvLicenseKey(ctx, b, id, data)
	})
}

func (l *Licensing) DeleteInvLicenseKey(ctx context.Context, id int64) error {
	return l.client.runExtOp(ctx, OpInvLicenseProductsDeleteLicenseKey, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.DeleteInvLicenseKey(ctx, b, id)
	})
}

func (l *Licensing) SynchronizeLicInfo2(ctx context.Context) error {
	return l.client.runExtOp(ctx, OpLicenseInfoSyncSynchronizeLicInfo2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.SynchronizeLicInfo2(ctx, b)
	})
}

func (l *Licensing) TryToUninstallLicense(ctx context.Context, current bool) error {
	return l.client.runExtOp(ctx, OpLicenseInfoSyncTryToUnistallLicense, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.TryToUninstallLicense(ctx, b, current)
	})
}

func (l *Licensing) IsLicForSaasValid2(ctx context.Context, keyInfo map[string]any) (bool, error) {
	var out bool
	err := l.client.runExtOp(ctx, OpLicenseInfoSyncIsLicForSaasValid2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return l.client.runExtOp(ctx, OpLicenseInfoSyncTryToInstallLicForSaas2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.TryToInstallLicForSaas2(ctx, b, keyInfo, asCurrent)
	})
}

func (l *Licensing) IsPCloudKey(ctx context.Context, productID int) (bool, error) {
	var out bool
	err := l.client.runExtOp(ctx, OpLicenseInfoSyncIsPCloudKey, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := l.client.runExtOp(ctx, OpLicenseInfoSyncIsPCloudKey2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := l.client.runExtOp(ctx, OpLicenseInfoSyncAcquireKeysForProductOnHost, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := l.client.runExtOp(ctx, OpLicenseInfoSyncAcquireKeysForProductOnHost2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := l.client.runExtOp(ctx, OpLicenseInfoSyncGetKeyDataForHost, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return l.client.runExtOp(ctx, OpLicenseKeysInstallKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.InstallLicenseKey(ctx, b, keyInfo)
	})
}

func (l *Licensing) UninstallLicenseKey(ctx context.Context, keyInfo map[string]any) error {
	return l.client.runExtOp(ctx, OpLicenseKeysUninstallKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.UninstallLicenseKey(ctx, b, keyInfo)
	})
}

func (l *Licensing) GetLicenseKeyData(ctx context.Context, keyInfo map[string]any) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := l.client.runExtOp(ctx, OpLicenseKeysGetKeyData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := l.client.runExtOp(ctx, OpLicenseKeysEnumKeys, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := l.client.runExtOp(ctx, OpLicenseKeysAcquireKeyHosts, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := l.client.runExtOp(ctx, OpLicenseKeysCheckIfSaasLicenseIsValid, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return l.client.runExtOp(ctx, OpLicenseKeysSaasTryToInstall, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.SaasTryToInstallLicense(ctx, b, keyInfo, asCurrent)
	})
}

func (l *Licensing) SaasTryToUninstallLicense(ctx context.Context, keyInfo map[string]any) error {
	return l.client.runExtOp(ctx, OpLicenseKeysSaasTryToUninstall, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.SaasTryToUninstallLicense(ctx, b, keyInfo)
	})
}

func (l *Licensing) AdjustLicenseKey(ctx context.Context, keyInfo map[string]any) error {
	return l.client.runExtOp(ctx, OpLicenseKeysAdjustKey, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.AdjustLicenseKey(ctx, b, keyInfo)
	})
}

func (l *Licensing) DownloadLicenseKeyFiles(ctx context.Context, activationCode string) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := l.client.runExtOp(ctx, OpLicenseKeysDownloadKeyFiles, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.DownloadLicenseKeyFiles(ctx, b, activationCode)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete DownloadLicenseKeyFiles", err)
	}
	return out, nil
}
