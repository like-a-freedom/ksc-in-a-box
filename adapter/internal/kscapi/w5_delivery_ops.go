package kscapi

import (
	"context"
	"encoding/json/jsontext"
)

func (c *Client) ListPackages(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, W5MethodPackagesGetPackages, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodePackagesList(env)
		return derr
	})
	return out, err
}

func (c *Client) ListPackages2(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, W5MethodPackagesGetPackages2, map[string]any{}, func(env Envelope) error {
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetPackageInfo, req, func(env Envelope) error {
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
	err = c.CallEnvelope(ctx, budget, W5MethodPackagesGetPackageInfo2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePackageParams(env)
		return derr
	})
	return out, err
}

func (c *Client) ListExecutablePackages(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, W5MethodPackagesGetExecutablePackages, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodePackagesList(env)
		return derr
	})
	return out, err
}

func (c *Client) DeletePackage(ctx context.Context, budget *Budget, packageID int64) error {
	req, err := BuildPackageIDRequest(packageID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesRemovePackage, req)
}

func (c *Client) RenamePackage(ctx context.Context, budget *Budget, packageID int64, newName string) error {
	req, err := BuildRenamePackageRequest(packageID, newName)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesRenamePackage, req)
}

func (c *Client) DeleteExecutablePackage(ctx context.Context, budget *Budget, pkgExecID int64) error {
	req, err := BuildPkgExecIDRequest(pkgExecID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodPackagesDeleteExecutablePkg, req)
}

func (c *Client) GetTrafficRestrictions(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallRaw(ctx, budget, W5MethodTrafficGetRestrictions, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeTrafficRestrictions(body)
		return derr
	})
	return out, err
}

func (c *Client) DeleteTrafficRestriction(ctx context.Context, budget *Budget, restrictionID int64) error {
	req, err := BuildTrafficDeleteRestrictionRequest(restrictionID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodTrafficDeleteRestriction, req)
}

func (c *Client) GetAssignUasAutomatically(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W5MethodUaGetAssignAutomatically, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) SetAssignUasAutomatically(ctx context.Context, budget *Budget, enabled bool) error {
	return c.CallAck(ctx, budget, W5MethodUaSetAssignAutomatically, BuildSetAssignUasAutomaticallyRequest(enabled))
}

func (c *Client) GetUpdateAgentsList(ctx context.Context, budget *Budget) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallRaw(ctx, budget, W5MethodUaGetUpdateAgentsList, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeUaList(body)
		return derr
	})
	return out, err
}

func (c *Client) GetUpdateAgentInfo(ctx context.Context, budget *Budget, hostID string) (map[string]jsontext.Value, error) {
	req, err := BuildUaHostIDRequest(hostID)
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

func (c *Client) GetUpdatesInfo(ctx context.Context, budget *Budget, filter []any) ([]UpdateBundleInfo, error) {
	var out []UpdateBundleInfo
	err := c.CallEnvelope(ctx, budget, W5MethodUpdatesGetInfo, BuildGetUpdatesInfoRequest(filter), func(env Envelope) error {
		var derr error
		out, derr = DecodeUpdatesInfo(env)
		return derr
	})
	return out, err
}

func (c *Client) GetAvailableUpdatesInfo(ctx context.Context, budget *Budget, localization string) ([]AvailableUpdateComponent, error) {
	req, err := BuildGetAvailableUpdatesInfoRequest(localization)
	if err != nil {
		return nil, err
	}
	var out []AvailableUpdateComponent
	err = c.CallRaw(ctx, budget, W5MethodUpdatesGetAvailableInfo, req, func(body []byte) error {
		var derr error
		out, derr = DecodeAvailableUpdatesInfo(body)
		return derr
	})
	return out, err
}

func (c *Client) IsVapmBaseReady(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W5MethodVapmIsVapmBaseReady, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetVapmAttributesSetVersionNum(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, W5MethodVapmGetAttributesSetVersionNum, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetLicenseProducts(ctx context.Context, budget *Budget, params map[string]any) ([]map[string]jsontext.Value, error) {
	var out []map[string]jsontext.Value
	err := c.CallEnvelope(ctx, budget, W5MethodInvLicGetProducts, BuildInvLicGetProductsRequest(params), func(env Envelope) error {
		var derr error
		out, derr = DecodeInvLicenseProducts(env)
		return derr
	})
	return out, err
}

func (c *Client) DeleteLicenseProduct(ctx context.Context, budget *Budget, id int64) error {
	req, err := BuildInvLicDeleteProductRequest(id)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W5MethodInvLicDeleteProduct, req)
}

func (c *Client) IsLicenseLimitedMode(ctx context.Context, budget *Budget, functionality uint32) (bool, error) {
	req, err := BuildLicensePolicyRequest(functionality)
	if err != nil {
		return false, err
	}
	var out bool
	err = c.CallEnvelope(ctx, budget, W5MethodLicensePolicyIsLimitedMode, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodLicensePolicyGetTotalLicenseCnt, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Uint32RetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodLicensePolicyGetFreeLicenseCount, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Uint32RetVal(env)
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
	err = c.CallEnvelope(ctx, budget, W5MethodLicenseKeysAcquireKeyUsageStatistics, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeLicenseUsageStatistics(env)
		return derr
	})
	return out, err
}
