package kscapi

import (
	"fmt"
	"strings"
)

const (
	MethodTotpGlobalSet2FaRequiredForAll   = "/api/v1.0/TotpGlobalSettings.Set2FaRequiredForAll"
	MethodTotpGlobalGet2FaRequiredForAll   = "/api/v1.0/TotpGlobalSettings.Get2FaRequiredForAll"
	MethodTotpGlobalSetSettings            = "/api/v1.0/TotpGlobalSettings.SetTotpGlobalSettings"
	MethodTotpGlobalGetSettings            = "/api/v1.0/TotpGlobalSettings.GetTotpGlobalSettings"
	MethodTotpGlobalIfCanConfigure2Fa      = "/api/v1.0/TotpGlobalSettings.IfCanConfigure2FaSettings"
	MethodTotpUserClearSecret              = "/api/v1.0/TotpUserSettings.ClearUserSecret"
	MethodTotpUserIfCanClear2FaSecret      = "/api/v1.0/TotpUserSettings.IfCanClearUser2FaSecret"
	MethodTotpUserAddToTotpRequrementExcep = "/api/v1.0/TotpUserSettings.AddUserToTotpRequrementExceptions"
	MethodTotpUserIfEnabled2FaForUser      = "/api/v1.0/TotpUserSettings.IfEnabled2FaForUser"
	MethodTotpUserCheck2FaForUser          = "/api/v1.0/TotpUserSettings.Check2FaForUser"
	MethodTotpUserAddToSetupAllowedList    = "/api/v1.0/TotpUserSettings.AddUserToSetupAllowedList"
	MethodTotpUserClearSecret2             = "/api/v1.0/TotpUserSettings.ClearUserSecret2"
	AttrTotpIssuer                         = "TotpIssuer"
	AttrTotpForbidConfigureMFA             = "TotpForbidConfigureMFA"
)

// TotpCheckRequest holds arguments for TotpUserSettings.Check2FaForUser.
type TotpCheckRequest struct {
	Key string `json:"-"`
}

func (r TotpCheckRequest) String() string {
	return fmt.Sprintf("TotpCheckRequest{Key:%s}", redacted)
}

func (r TotpCheckRequest) GoString() string { return r.String() }

// TotpSecretToken wraps any secret/token material returned or handled in TOTP flows.
type TotpSecretToken struct {
	Secret string `json:"-"`
	Token  string `json:"-"`
}

func (t TotpSecretToken) String() string {
	return fmt.Sprintf("TotpSecretToken{Secret:%s Token:%s}", redacted, redacted)
}

func (t TotpSecretToken) GoString() string { return t.String() }

// --- Typed domain structs ---

// TotpGlobalConfig represents TotpGlobalSettings.GetTotpGlobalSettings output.
type TotpGlobalConfig struct {
	ForbidConfigureMFA bool
	Issuer             string
}

// TotpCapability represents boolean capability + bLoggedInUsing2FA out-param responses.
type TotpCapability struct {
	Allowed         bool
	LoggedInUsing2F bool
}

func BuildSetTotpGlobalSettings(cfg TotpGlobalConfig) map[string]any {
	return map[string]any{
		"pSettings": map[string]any{
			AttrTotpForbidConfigureMFA: cfg.ForbidConfigureMFA,
			AttrTotpIssuer:             cfg.Issuer,
		},
	}
}

func BuildAddUserToTotpRequrementExceptions(trusteeID int64, inExceptions bool) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", errInvalidArg)
	}
	return map[string]any{
		"llTrusteeId":   trusteeID,
		"bInExceptions": inExceptions,
	}, nil
}

func DecodeTotpGlobalConfig(body []byte) (TotpGlobalConfig, error) {
	var wire struct {
		Settings struct {
			Forbid bool   `json:"TotpForbidConfigureMFA"`
			Issuer string `json:"TotpIssuer"`
		} `json:"pSettings"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil {
		return TotpGlobalConfig{}, err
	}
	return TotpGlobalConfig{
		ForbidConfigureMFA: wire.Settings.Forbid,
		Issuer:             wire.Settings.Issuer,
	}, nil
}

func DecodeTotpCapability(body []byte) (TotpCapability, error) {
	var wire struct {
		Allowed bool `json:"PxgRetVal"`
		MFA     bool `json:"bLoggedInUsing2FA"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil {
		return TotpCapability{}, err
	}
	return TotpCapability{Allowed: wire.Allowed, LoggedInUsing2F: wire.MFA}, nil
}

func BuildCheck2FaForUser(req TotpCheckRequest) (map[string]any, error) {
	if strings.TrimSpace(req.Key) == "" {
		return nil, fmt.Errorf("%w: wstrKey is required", errInvalidArg)
	}
	return map[string]any{"wstrKey": req.Key}, nil
}

func BuildClearUserSecret2(trusteeID int64, addToSetupAllowed bool) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", errInvalidArg)
	}
	return map[string]any{
		"llTrusteeId":            trusteeID,
		"bAddToSetupAllowedList": addToSetupAllowed,
	}, nil
}

func BuildSet2FaRequiredForAll(required bool) map[string]any {
	return map[string]any{"bRequiredForAll": required}
}
