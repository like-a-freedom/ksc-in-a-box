package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) IsLicenseLimitedMode(ctx context.Context, budget *Budget, functionality uint32) (bool, error) {
	req, err := BuildLicensePolicyRequest(functionality)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, MethodLicensePolicyIsLimitedMode, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetTotalLicenseCount(ctx context.Context, budget *Budget, functionality uint32) (uint32, error) {
	req, err := BuildLicensePolicyRequest(functionality)
	if err != nil {
		return 0, err
	}
	var out uint32
	err = c.CallEnvelope(ctx, budget, MethodLicensePolicyGetTotalLicenseCnt, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeUint32RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetFreeLicenseCount(ctx context.Context, budget *Budget, functionality uint32) (uint32, error) {
	req, err := BuildLicensePolicyRequest(functionality)
	if err != nil {
		return 0, err
	}
	var out uint32
	err = c.CallEnvelope(ctx, budget, MethodLicensePolicyGetFreeLicenseCount, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeUint32RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetLicenseUsageStatistics(ctx context.Context, budget *Budget, serial string) ([]LicenseUsageStat, error) {
	req, err := BuildLicenseUsageStatsRequest(serial)
	if err != nil {
		return nil, err
	}
	var out []LicenseUsageStat
	err = c.CallEnvelope(ctx, budget, MethodLicenseKeysAcquireKeyUsageStatistics, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeLicenseUsageStatistics(env)
		return derr
	})
	return out, err
}

func (c *Client) InstallLicenseKey(ctx context.Context, budget *Budget, keyInfo map[string]any) error {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodLicenseKeysInstallKey, req)
}

func (c *Client) UninstallLicenseKey(ctx context.Context, budget *Budget, keyInfo map[string]any) error {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodLicenseKeysUninstallKey, req)
}

func (c *Client) GetLicenseKeyData(ctx context.Context, budget *Budget, keyInfo map[string]any) (map[string]jsontext.Value, error) {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodLicenseKeysGetKeyData, req, func(env Envelope) error {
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
	err = c.CallRaw(ctx, budget, MethodLicenseKeysEnumKeys, req, func(body []byte) error {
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
	err = c.CallRaw(ctx, budget, MethodLicenseKeysAcquireKeyHosts, req, func(body []byte) error {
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
	err = c.CallEnvelope(ctx, budget, MethodLicenseKeysCheckIfSaasLicenseIsValid, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) SaasTryToInstallLicense(ctx context.Context, budget *Budget, keyInfo map[string]any, asCurrent bool) error {
	req, err := BuildLicenseSaasKeyRequest(keyInfo, asCurrent)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodLicenseKeysSaasTryToInstall, req)
}

func (c *Client) SaasTryToUninstallLicense(ctx context.Context, budget *Budget, keyInfo map[string]any) error {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodLicenseKeysSaasTryToUninstall, req)
}

func (c *Client) AdjustLicenseKey(ctx context.Context, budget *Budget, keyInfo map[string]any) error {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodLicenseKeysAdjustKey, req)
}

func (c *Client) DownloadLicenseKeyFiles(ctx context.Context, budget *Budget, activationCode string) (map[string]jsontext.Value, error) {
	req, err := BuildLicenseDownloadKeyFilesRequest(activationCode)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodLicenseKeysDownloadKeyFiles, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}
