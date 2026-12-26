package kscapi

import (
	"context"
	"encoding/json/jsontext"
)

func (c *Client) GetAdmSharedFolder(ctx context.Context, budget *Budget) (string, error) {
	var out string
	err := c.CallEnvelope(ctx, budget, W7MethodAdmServerGetSharedFolder, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetDBSize(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, W7MethodDatabaseGetDBSize, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetDBDataSize(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, W7MethodDatabaseGetDBDataSize, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetDBEventsCount(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, W7MethodDatabaseGetDBEventsCount, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) IsCloudSQL(ctx context.Context, budget *Budget, cloudType int) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W7MethodDatabaseIsCloudSQL, W7BuildDatabaseIsCloudSQL(cloudType), func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) IsLinuxSQL(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W7MethodDatabaseIsLinuxSQL, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetEntraIdEnabled(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W7MethodEntraIdGetEnabled, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetEntraIdSettings(ctx context.Context, budget *Budget, extended bool) (W7EntraIdSettings, error) {
	var out W7EntraIdSettings
	err := c.CallEnvelope(ctx, budget, W7MethodEntraIdGetSettings, W7BuildSsoGetSettings(extended), func(env Envelope) error {
		var derr error
		out, derr = W7DecodeEntraIdSettings(env)
		return derr
	})
	return out, err
}

func (c *Client) GetEntraIdScanningEnabled(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W7MethodEntraIdGetScanningEnabled, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) CheckGcmSettingsPresent(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W7MethodGcmCheckSettingsPresent, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetGcmPropagation2VS(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallRaw(ctx, budget, W7MethodGcmGetPropagation2VS, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = W7DecodeGcmPropagation2VSRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) GetGcmServerSettings(ctx context.Context, budget *Budget) (W7GcmServerSettings, error) {
	var out W7GcmServerSettings
	err := c.CallRaw(ctx, budget, W7MethodGcmGetServerSettings, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = W7DecodeGcmServerSettingsRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) GetWebSrvCustomPkgHttpFqdn(ctx context.Context, budget *Budget) (string, error) {
	var out string
	err := c.CallEnvelope(ctx, budget, W7MethodWebSrvGetCustomPkgHttpFqdn, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5StringRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetRemoteWebServerHosts(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodWebSrvRemoteGetRemoteWebServerHosts, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetKsnSettings(ctx context.Context, budget *Budget) (W7KsnProxySettings, error) {
	var out W7KsnProxySettings
	err := c.CallRaw(ctx, budget, W7MethodKsnGetSettings, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = W7DecodeKsnSettingsRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) CheckKsnConnection(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W7MethodKsnCheckConnection, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) NeedToSendKsnStatistics(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W7MethodKsnNeedToSendStatistics, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) AcquireKnownMigrationProducts(ctx context.Context, budget *Budget) ([]W7MigrationProduct, error) {
	var out []W7MigrationProduct
	err := c.CallEnvelope(ctx, budget, W7MethodMigrationAcquireKnownProducts, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = W7DecodeMigrationProducts(env)
		return derr
	})
	return out, err
}

func (c *Client) GetModulesIntegrityInfo(ctx context.Context, budget *Budget) (W7ModulesIntegrityInfo, error) {
	var out W7ModulesIntegrityInfo
	err := c.CallEnvelope(ctx, budget, W7MethodModulesIntegrityGetInfo, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = W7DecodeModulesIntegrityInfo(env)
		return derr
	})
	return out, err
}

func (c *Client) GetOAuth2Clients(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodOAuth2GetClients, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetOAuth2ResServers(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodOAuth2GetResServers, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetManagedDevicesKSM(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspGetManagedDevicesKSM, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetManagedDevicesAgentless(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspGetManagedDevicesAgentless, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetCategoriesModificationCounter(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, W7MethodFileCatGetModCounter, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetFileCategorizerSyncID(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, W7MethodFileCatGetSyncId, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5Int64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetFileCategoryRefPolicies(ctx context.Context, budget *Budget, catID int) ([]int64, error) {
	req, err := W7BuildFileCatGetRefPolicies(catID)
	if err != nil {
		return nil, err
	}
	var out []int64
	err = c.CallRaw(ctx, budget, W7MethodFileCatGetRefPolicies, req, func(body []byte) error {
		var derr error
		out, derr = W7DecodeFileCatRefPoliciesRaw(body)
		return derr
	})
	return out, err
}

func (c *Client) DeleteFileCategory(ctx context.Context, budget *Budget, catID int) error {
	req, err := W7BuildFileCatByID(catID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W7MethodFileCatDeleteCategory, req)
}

func (c *Client) CheckMdmPkiEnabled(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertCheckPkiEnabled, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetMdmIssuanceSettings(ctx context.Context, budget *Budget) ([]W7MdmIssuanceSettings, error) {
	var out []W7MdmIssuanceSettings
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertGetIssuanceSettings, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = W7DecodeMdmIssuanceSettings(env)
		return derr
	})
	return out, err
}

func (c *Client) GetMobileCommandsLibrary(ctx context.Context, budget *Budget) ([]W7MobileCommandDef, error) {
	var out []W7MobileCommandDef
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetCommandsLibrary, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = W7DecodeMobileCommandsLibrary(env)
		return derr
	})
	return out, err
}

func (c *Client) GetMobileSafeBrowserAutoinstall(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetSafeBrowserAutoinstall, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeW5BoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetMobileNotAcceptedEulaIDs(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetNotAcceptedEulaIds, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetMobileDevices(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetDevices, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) DeleteMobileDevice(ctx context.Context, budget *Budget, deviceID int) error {
	req, err := W7BuildUserDevGetDevice(deviceID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, W7MethodUserDevDeleteDevice, req)
}
