package kscapi

import (
	"errors"
	"fmt"
)

const (
	MethodLicenseInfoSyncSynchronize2          = "/api/v1.0/LicenseInfoSync.SynchronizeLicInfo2"
	MethodLicenseInfoSyncTryToUnistallLicense  = "/api/v1.0/LicenseInfoSync.TryToUnistallLicense"
	MethodLicenseInfoSyncIsLicForSaasValid2    = "/api/v1.0/LicenseInfoSync.IsLicForSaasValid2"
	MethodLicenseInfoSyncTryToInstallSaas2     = "/api/v1.0/LicenseInfoSync.TryToInstallLicForSaas2"
	MethodLicenseInfoSyncIsPCloudKey           = "/api/v1.0/LicenseInfoSync.IsPCloudKey"
	MethodLicenseInfoSyncIsPCloudKey2          = "/api/v1.0/LicenseInfoSync.IsPCloudKey2"
	MethodLicenseInfoSyncAcquireKeysForProduct = "/api/v1.0/LicenseInfoSync.AcquireKeysForProductOnHost"
	MethodLicenseInfoSyncAcquireKeys2          = "/api/v1.0/LicenseInfoSync.AcquireKeysForProductOnHost2"
	MethodLicenseInfoSyncGetKeyDataForHost     = "/api/v1.0/LicenseInfoSync.GetKeyDataForHost"
)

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
		return nil, errors.New("kscapi: delivery pKeyInfo must not be empty")
	}
	return map[string]any{"pKeyInfo": keyInfo, "bAsCurrent": asCurrent}, nil
}

func BuildLicenseIsPCloudKeyRequest(productID int) map[string]any {
	return map[string]any{"nProductId": productID}
}

func BuildLicenseIsPCloudKey2Request(keyInfo map[string]any) map[string]any {
	return map[string]any{"pKeyInfo": deliveryEnsureMap(keyInfo)}
}

func BuildLicenseHostProductRequest(hostName, product, version string) (map[string]any, error) {
	for k, v := range map[string]string{
		"szwHostName": hostName,
		"szwProduct":  product,
		"szwVersion":  version,
	} {
		if err := deliveryRequireNonEmpty(k, v); err != nil {
			return nil, err
		}
	}
	return map[string]any{"szwHostName": hostName, "szwProduct": product, "szwVersion": version}, nil
}

func BuildLicenseKeyDataForHostRequest(serial, hostName, product, version string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("szwSerial", serial); err != nil {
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
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return HostProductKeys{}, err
	}
	active, _, err := deliveryOptString(obj["wstrActiveKey"])
	if err != nil {
		return HostProductKeys{}, ErrMalformedResponse
	}
	reserved, _, err := deliveryOptString(obj["wstrReservedKey"])
	if err != nil {
		return HostProductKeys{}, ErrMalformedResponse
	}
	return HostProductKeys{ActiveKey: active, ReservedKey: reserved}, nil
}
