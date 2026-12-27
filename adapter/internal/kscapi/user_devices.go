package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"strings"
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

func BuildUserDevGetEnrollmentPkgFileInfo(packageID, userAgent, fileType string) (map[string]any, error) {
	if strings.TrimSpace(packageID) == "" {
		return nil, fmt.Errorf("%w: c_wstrPackageId is required", errInvalidArg)
	}
	return map[string]any{
		"c_wstrPackageId":       packageID,
		"c_wstrUserAgent":       userAgent,
		"c_wstrPackageFileType": fileType,
	}, nil
}

func BuildUserDevGetSyncInfo(groupID, gsyncID int, fields []string) map[string]any {
	if fields == nil {
		fields = []string{}
	}
	return map[string]any{"nGroupId": groupID, "nGSyncId": gsyncID, "pFields": fields}
}

// BuildUserDevIsEulaAccepted encodes binEulaUID as a raw base64 string (not a params wrapper).
func BuildUserDevIsEulaAccepted(eulaUID [16]byte) map[string]any {
	return map[string]any{"binEulaUID": base64.StdEncoding.EncodeToString(eulaUID[:])}
}

// DecodeEnrollmentPkgFileInfo decodes UserDevicesApi.GetEnrollmentPackageFileInfo.
func DecodeEnrollmentPkgFileInfo(env Envelope) (EnrollmentPkgFileInfo, error) {
	m, err := serverUnwrapParams(env.PxgRetVal)
	if err != nil || m == nil {
		return EnrollmentPkgFileInfo{}, ErrMalformedResponse
	}
	status, err := serverDecodeInt64Field(m["KLMDM_ENR_PKG_FILE_STATUS"])
	if err != nil {
		return EnrollmentPkgFileInfo{}, err
	}
	delete(m, "KLMDM_ENR_PKG_FILE_STATUS")
	var extra map[string]jsontext.Value
	if len(m) > 0 {
		extra = m
	}
	return EnrollmentPkgFileInfo{Status: status, Extra: extra}, nil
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

// EnrollmentPkgFileInfo holds UserDevicesApi.GetEnrollmentPackageFileInfo output.
type EnrollmentPkgFileInfo struct {
	Status int64                     `json:"status"`
	Extra  map[string]jsontext.Value `json:"extra,omitempty"`
}

// CertificatePayload wraps outbound certificate data (e.g. PFX/PEM + password)
// with full secret redaction.

// MobileCommandDef holds an entry from UserDevicesApi.GetCommandsLibrary.
type MobileCommandDef struct {
	DisplayName string `json:"display_name"`
	Flag        int64  `json:"flag"`
	Type        string `json:"type"`
}

// EnrollmentPkgFileInfo holds UserDevicesApi.GetEnrollmentPackageFileInfo output.
