package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) GetManagedDevicesKSM(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspGetManagedDevicesKSM, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetManagedDevicesAgentless(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, MethodSrvTrspGetManagedDevicesAgentless, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetMobileCommandsLibrary(ctx context.Context, budget *Budget) ([]MobileCommandDef, error) {
	var out []MobileCommandDef
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetCommandsLibrary, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeMobileCommandsLibrary(env)
		return derr
	})
	return out, err
}

func (c *Client) GetMobileSafeBrowserAutoinstall(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetSafeBrowserAutoinstall, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetMobileNotAcceptedEulaIDs(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetNotAcceptedEulaIds, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) GetMobileDevices(ctx context.Context, budget *Budget) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetDevices, map[string]any{}, func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) DeleteMobileDevice(ctx context.Context, budget *Budget, deviceID int) error {
	req, err := BuildUserDevGetDevice(deviceID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodUserDevDeleteDevice, req)
}

func (c *Client) UserDevicesGetMobileAgentSettingStorageData(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetMobileAgentSSData, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesUpdateDevice(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodUserDevUpdateDevice, serverEnsureMap(params))
}

func (c *Client) UserDevicesGetDevice(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetDevice, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetLatestDeviceActivityDate(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetLatestActivityDate, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGlueDevices(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodUserDevGlueDevices, serverEnsureMap(params))
}

func (c *Client) UserDevicesCreateEnrollmentPackage(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevCreateEnrollmentPkg, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetEnrollmentPackages(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetEnrollmentPkgs, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetEnrollmentPackagesEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetEnrollmentPkgsEx, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetEnrollmentPackage(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetEnrollmentPkg, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetEnrollmentPackageEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetEnrollmentPkgEx, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesDeleteEnrollmentPackage(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodUserDevDeleteEnrollmentPkg, serverEnsureMap(params))
}

func (c *Client) UserDevicesGetEnrollmentPackageFileInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetEnrollmentPkgFileInfo, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetEnrollmentPackageFileData(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetEnrollmentPkgFileData, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesPostCommand(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodUserDevPostCommand, serverEnsureMap(params))
}

func (c *Client) UserDevicesPostCommand2(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodUserDevPostCommand2, serverEnsureMap(params))
}

func (c *Client) UserDevicesRecallCommand(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevRecallCommand, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetCommands(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetCommands, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetCommandsAll(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetCommandsAll, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesDeleteCommand(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevDeleteCommand, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetDecipheredCommandList(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetDecipheredCommandList, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGenerateQRCode(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGenerateQRCode, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetJournalRecords(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetJournalRecords, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetSyncInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetSyncInfo, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesCreateEnrollmentPackage2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevCreateEnrollmentPkg2, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesCreateEnrollmentPackage2Ex(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevCreateEnrollmentPkg2Ex, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesCreateEnrollmentPackages(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevCreateEnrollmentPkgs, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesCreateEnrollmentPackagesMulti(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevCreateEnrollmentPkgsMulti, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetDevicesExtraData(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetDevicesExtraData, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesSetSafeBrowserAutoinstallFlag(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodUserDevSetSafeBrowserAutoinstall, serverEnsureMap(params))
}

func (c *Client) UserDevicesSspLoginAllowed(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodUserDevSspLoginAllowed, serverEnsureMap(params))
}

func (c *Client) UserDevicesGenerateQRCodeMulti(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGenerateQRCodeMulti, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetJournalRecords2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetJournalRecords2, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetJournalCommandResult(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetJournalCommandResult, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesSaveEulaAndAccept(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, MethodUserDevSaveEulaAndAccept, serverEnsureMap(params))
}

func (c *Client) UserDevicesIsEulaAccepted(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevIsEulaAccepted, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) UserDevicesGetHostsUmdmInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, MethodUserDevGetHostsUmdmInfo, serverEnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}
