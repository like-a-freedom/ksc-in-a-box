package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
)

const (
	MethodUserDevUpdateDevice              = "/api/v1.0/UserDevicesApi.UpdateDevice"
	MethodUserDevGetDevice                 = "/api/v1.0/UserDevicesApi.GetDevice"
	MethodUserDevGetDevices                = "/api/v1.0/UserDevicesApi.GetDevices"
	MethodUserDevGetLatestActivityDate     = "/api/v1.0/UserDevicesApi.GetLatestDeviceActivityDate"
	MethodUserDevDeleteDevice              = "/api/v1.0/UserDevicesApi.DeleteDevice"
	MethodUserDevGlueDevices               = "/api/v1.0/UserDevicesApi.GlueDevices"
	MethodUserDevCreateEnrollmentPkg       = "/api/v1.0/UserDevicesApi.CreateEnrollmentPackage"
	MethodUserDevGetEnrollmentPkgs         = "/api/v1.0/UserDevicesApi.GetEnrollmentPackages"
	MethodUserDevGetEnrollmentPkgsEx       = "/api/v1.0/UserDevicesApi.GetEnrollmentPackagesEx"
	MethodUserDevGetEnrollmentPkg          = "/api/v1.0/UserDevicesApi.GetEnrollmentPackage"
	MethodUserDevGetEnrollmentPkgEx        = "/api/v1.0/UserDevicesApi.GetEnrollmentPackageEx"
	MethodUserDevDeleteEnrollmentPkg       = "/api/v1.0/UserDevicesApi.DeleteEnrollmentPackage"
	MethodUserDevGetEnrollmentPkgFileInfo  = "/api/v1.0/UserDevicesApi.GetEnrollmentPackageFileInfo"
	MethodUserDevGetEnrollmentPkgFileData  = "/api/v1.0/UserDevicesApi.GetEnrollmentPackageFileData"
	MethodUserDevPostCommand               = "/api/v1.0/UserDevicesApi.PostCommand"
	MethodUserDevPostCommand2              = "/api/v1.0/UserDevicesApi.PostCommand2"
	MethodUserDevRecallCommand             = "/api/v1.0/UserDevicesApi.RecallCommand"
	MethodUserDevGetCommands               = "/api/v1.0/UserDevicesApi.GetCommands"
	MethodUserDevGetCommandsAll            = "/api/v1.0/UserDevicesApi.GetCommandsAll"
	MethodUserDevDeleteCommand             = "/api/v1.0/UserDevicesApi.DeleteCommand"
	MethodUserDevGetCommandsLibrary        = "/api/v1.0/UserDevicesApi.GetCommandsLibrary"
	MethodUserDevGetDecipheredCommandList  = "/api/v1.0/UserDevicesApi.GetDecipheredCommandList"
	MethodUserDevGenerateQRCode            = "/api/v1.0/UserDevicesApi.GenerateQRCode"
	MethodUserDevGetJournalRecords         = "/api/v1.0/UserDevicesApi.GetJournalRecords"
	MethodUserDevGetSyncInfo               = "/api/v1.0/UserDevicesApi.GetSyncInfo"
	MethodUserDevGetMobileAgentSSData      = "/api/v1.0/UserDevicesApi.GetMobileAgentSettingStorageData"
	MethodUserDevCreateEnrollmentPkg2      = "/api/v1.0/UserDevicesApi.CreateEnrollmentPackage2"
	MethodUserDevCreateEnrollmentPkg2Ex    = "/api/v1.0/UserDevicesApi.CreateEnrollmentPackage2Ex"
	MethodUserDevCreateEnrollmentPkgs      = "/api/v1.0/UserDevicesApi.CreateEnrollmentPackages"
	MethodUserDevCreateEnrollmentPkgsMulti = "/api/v1.0/UserDevicesApi.CreateEnrollmentPackagesMulti"
	MethodUserDevGetDevicesExtraData       = "/api/v1.0/UserDevicesApi.GetDevicesExtraData"
	MethodUserDevGetSafeBrowserAutoinstall = "/api/v1.0/UserDevicesApi.GetSafeBrowserAutoinstallFlag"
	MethodUserDevSetSafeBrowserAutoinstall = "/api/v1.0/UserDevicesApi.SetSafeBrowserAutoinstallFlag"
	MethodUserDevSspLoginAllowed           = "/api/v1.0/UserDevicesApi.SspLoginAllowed"
	MethodUserDevGenerateQRCodeMulti       = "/api/v1.0/UserDevicesApi.GenerateQRCodeMulti"
	MethodUserDevGetJournalRecords2        = "/api/v1.0/UserDevicesApi.GetJournalRecords2"
	MethodUserDevGetJournalCommandResult   = "/api/v1.0/UserDevicesApi.GetJournalCommandResult"
	MethodUserDevSaveEulaAndAccept         = "/api/v1.0/UserDevicesApi.SaveEulaAndAccept"
	MethodUserDevIsEulaAccepted            = "/api/v1.0/UserDevicesApi.IsEulaAccepted"
	MethodUserDevGetNotAcceptedEulaIds     = "/api/v1.0/UserDevicesApi.GetNotAcceptedEulaIds"
	MethodUserDevGetHostsUmdmInfo          = "/api/v1.0/UserDevicesApi.GetHostsUmdmInfo"
)

func BuildUserDevGetDevice(deviceID int) (map[string]any, error) {
	if deviceID <= 0 {
		return nil, fmt.Errorf("%w: lDeviceId must be positive", errInvalidArg)
	}
	return map[string]any{"lDeviceId": deviceID}, nil
}

// DecodeMobileCommandsLibrary decodes UserDevicesApi.GetCommandsLibrary.
func DecodeMobileCommandsLibrary(env Envelope) ([]MobileCommandDef, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return nil, nil
	}
	var items []jsontext.Value
	if err := json.Unmarshal(env.PxgRetVal, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]MobileCommandDef, 0, len(items))
	for _, item := range items {
		m, err := serverUnwrapParams(item)
		if err != nil || m == nil {
			return nil, ErrMalformedResponse
		}
		var d MobileCommandDef
		if d.DisplayName, err = serverDecodeStringField(m["KLMDM_CMD_DEF_DISPLAY_NAME"]); err != nil {
			return nil, err
		}
		if d.Flag, err = serverDecodeInt64Field(m["KLMDM_CMD_FLAG"]); err != nil {
			return nil, err
		}
		if d.Type, err = serverDecodeStringField(m["KLMDM_CMD_TYPE"]); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, nil
}

// MobileCommandDef holds an entry from UserDevicesApi.GetCommandsLibrary.
type MobileCommandDef struct {
	DisplayName string `json:"display_name"`
	Flag        int64  `json:"flag"`
	Type        string `json:"type"`
}
