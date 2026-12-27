package kscapi

import "context"

func (c *Client) SynchronizeLicInfo2(ctx context.Context, budget *Budget) error {
	return c.CallAck(ctx, budget, MethodLicenseInfoSyncSynchronize2, map[string]any{})
}

func (c *Client) TryToUninstallLicense(ctx context.Context, budget *Budget, current bool) error {
	return c.CallAck(ctx, budget, MethodLicenseInfoSyncTryToUnistallLicense, BuildLicenseTryToUnistallRequest(current))
}

func (c *Client) IsLicForSaasValid2(ctx context.Context, budget *Budget, keyInfo map[string]any) (bool, error) {
	req, err := BuildLicenseKeyInfoRequest(keyInfo)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, MethodLicenseInfoSyncIsLicForSaasValid2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) TryToInstallLicForSaas2(ctx context.Context, budget *Budget, keyInfo map[string]any, asCurrent bool) error {
	req, err := BuildLicenseSaasKeyRequest(keyInfo, asCurrent)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodLicenseInfoSyncTryToInstallSaas2, req)
}

func (c *Client) IsPCloudKey(ctx context.Context, budget *Budget, productID int) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodLicenseInfoSyncIsPCloudKey, BuildLicenseIsPCloudKeyRequest(productID), func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) IsPCloudKey2(ctx context.Context, budget *Budget, keyInfo map[string]any) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodLicenseInfoSyncIsPCloudKey2, BuildLicenseIsPCloudKey2Request(keyInfo), func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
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
	err = c.CallRaw(ctx, budget, MethodLicenseInfoSyncAcquireKeysForProduct, req, func(body []byte) error {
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
	err = c.CallRaw(ctx, budget, MethodLicenseInfoSyncAcquireKeys2, req, func(body []byte) error {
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
	err = c.CallRaw(ctx, budget, MethodLicenseInfoSyncGetKeyDataForHost, req, func(body []byte) error {
		var derr error
		out, derr = DecodeHostProductKeysOut(body)
		return derr
	})
	return out, err
}
