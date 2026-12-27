package kscapi

import "errors"

const (
	MethodLicenseKeysInstallKey                = "/api/v1.0/LicenseKeys.InstallKey"
	MethodLicenseKeysUninstallKey              = "/api/v1.0/LicenseKeys.UninstallKey"
	MethodLicenseKeysGetKeyData                = "/api/v1.0/LicenseKeys.GetKeyData"
	MethodLicenseKeysEnumKeys                  = "/api/v1.0/LicenseKeys.EnumKeys"
	MethodLicenseKeysAcquireKeyHosts           = "/api/v1.0/LicenseKeys.AcquireKeyHosts"
	MethodLicenseKeysAcquireKeyUsageStatistics = "/api/v1.0/LicenseKeys.AcquireKeyUsageStatistics"
	MethodLicenseKeysCheckIfSaasLicenseIsValid = "/api/v1.0/LicenseKeys.CheckIfSaasLicenseIsValid"
	MethodLicenseKeysSaasTryToInstall          = "/api/v1.0/LicenseKeys.SaasTryToInstall"
	MethodLicenseKeysSaasTryToUninstall        = "/api/v1.0/LicenseKeys.SaasTryToUninstall"
	MethodLicenseKeysAdjustKey                 = "/api/v1.0/LicenseKeys.AdjustKey"
	MethodLicenseKeysDownloadKeyFiles          = "/api/v1.0/LicenseKeys.DownloadKeyFiles"
	AttrLicStatActiveHostCount                 = "KLLICSRV_ST_ACTIVE_HOST_COUNT"
	AttrLicStatHostCount                       = "KLLICSRV_ST_HOST_COUNT"
	AttrLicStatIOSMDMDevCount                  = "KLLICSRV_ST_IOSMDM_DEV_COUNT"
	AttrLicStatKESMobDevCount                  = "KLLICSRV_ST_KESMOB_DEV_COUNT"
	AttrLicStatVServerID                       = "KLLICSRV_ST_VSERVER_ID"
	AttrLicStatVServerName                     = "KLLICSRV_ST_VSERVER_NAME"
)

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
		return nil, errors.New("kscapi: delivery pKeyInfo must not be empty")
	}
	return map[string]any{"pKeyInfo": keyInfo}, nil
}

// BuildLicenseEnumKeysRequest requires non-empty pFields. Live KSC 17.0.0.3992
// returns KLSTD 1187 (Bad parameter "vecFields") when pFields is empty or omitted.
func BuildLicenseEnumKeysRequest(fields, order []string, options map[string]any, timeoutSec int) (map[string]any, error) {
	if len(fields) == 0 {
		return nil, errors.New("kscapi: delivery LicenseKeys.EnumKeys requires non-empty pFields")
	}
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	return map[string]any{
		"pFields":        fields,
		"pFieldsToOrder": deliveryEnsureStrings(order),
		"pOptions":       deliveryEnsureMap(options),
		"lTimeoutSec":    timeoutSec,
	}, nil
}

func BuildLicenseAcquireKeyHostsRequest(inData map[string]any, fields, order []string, options map[string]any, timeoutSec int) (map[string]any, error) {
	if len(inData) == 0 {
		return nil, errors.New("kscapi: delivery pInData must not be empty")
	}
	if len(fields) == 0 {
		return nil, errors.New("kscapi: delivery LicenseKeys.AcquireKeyHosts requires non-empty pFields")
	}
	if timeoutSec <= 0 {
		timeoutSec = 60
	}
	return map[string]any{
		"pInData":        inData,
		"pFields":        fields,
		"pFieldsToOrder": deliveryEnsureStrings(order),
		"pOptions":       deliveryEnsureMap(options),
		"lTimeoutSec":    timeoutSec,
	}, nil
}

func BuildLicenseUsageStatsRequest(serial string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrSerial", serial); err != nil {
		return nil, err
	}
	return map[string]any{"wstrSerial": serial}, nil
}

func BuildLicenseDownloadKeyFilesRequest(activationCode string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrActivationCode", activationCode); err != nil {
		return nil, err
	}
	return map[string]any{"wstrActivationCode": activationCode}, nil
}

func DecodeLicenseEnumResponse(body []byte) (LicenseEnumResponse, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return LicenseEnumResponse{}, err
	}
	cnt, okCnt, err := deliveryOptInt64(obj["lKeyCount"])
	if err != nil || !okCnt || cnt < 0 {
		return LicenseEnumResponse{}, ErrMalformedResponse
	}
	it, _, err := deliveryOptString(obj["wstrIterator"])
	if err != nil {
		return LicenseEnumResponse{}, ErrMalformedResponse
	}
	return LicenseEnumResponse{KeyCount: cnt, Iterator: it}, nil
}

func DecodeLicenseUsageStatistics(env Envelope) ([]LicenseUsageStat, error) {
	items, err := deliveryDecodeParamsSlice(env.PxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]LicenseUsageStat, 0, len(items))
	for _, m := range items {
		var s LicenseUsageStat
		if s.ActiveHostCount, _, err = deliveryOptInt64(m[AttrLicStatActiveHostCount]); err != nil {
			return nil, err
		}
		if s.HostCount, _, err = deliveryOptInt64(m[AttrLicStatHostCount]); err != nil {
			return nil, err
		}
		if s.IOSMDMDevCount, _, err = deliveryOptInt64(m[AttrLicStatIOSMDMDevCount]); err != nil {
			return nil, err
		}
		if s.KESMobDevCount, _, err = deliveryOptInt64(m[AttrLicStatKESMobDevCount]); err != nil {
			return nil, err
		}
		if s.VServerID, _, err = deliveryOptInt64(m[AttrLicStatVServerID]); err != nil {
			return nil, err
		}
		if s.VServerName, _, err = deliveryOptString(m[AttrLicStatVServerName]); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, nil
}
