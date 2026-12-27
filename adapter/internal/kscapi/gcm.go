package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"strings"
)

const (
	MethodGcmGetServerSettings      = "/api/v1.0/Gcm.GetGcmServerSettings"
	MethodGcmGetServerSettingsEx    = "/api/v1.0/Gcm.GetGcmServerSettingsEx"
	MethodGcmUpdateServerSettings   = "/api/v1.0/Gcm.UpdateGcmServerSettings"
	MethodGcmUpdateServerSettingsEx = "/api/v1.0/Gcm.UpdateGcmServerSettingsEx"
	MethodGcmDeleteServerSettings   = "/api/v1.0/Gcm.DeleteGcmServerSettings"
	MethodGcmGetPropagation2VS      = "/api/v1.0/Gcm.GetGcmPropagation2VS"
	MethodGcmSetPropagation2VS      = "/api/v1.0/Gcm.SetGcmPropagation2VS"
	MethodGcmCheckSettingsPresent   = "/api/v1.0/Gcm.CheckIfGcmServerSettingsPresent"
	MethodGcmCheckSettingsShouldSet = "/api/v1.0/Gcm.CheckIfGcmServerSettingsShouldBeSet"
)

// GcmServerSettings holds decoded Gcm.GetGcmServerSettings output with APIKey redacted.
type GcmServerSettings struct {
	Configured bool         `json:"configured"`
	SenderID   string       `json:"sender_id"`
	APIKey     SecretString `json:"-"`
}

func (s GcmServerSettings) String() string {
	return fmt.Sprintf("GcmServerSettings{Configured:%t SenderID:%q APIKey:%s}", s.Configured, s.SenderID, redacted)
}

func (s GcmServerSettings) GoString() string { return s.String() }

func BuildGcmUpdateServerSettings(senderID string, apiKey SecretString) (map[string]any, error) {
	if strings.TrimSpace(senderID) == "" || apiKey.IsEmpty() {
		return nil, fmt.Errorf("%w: wstrSenderId and wstrApiKey are required", errInvalidArg)
	}
	return map[string]any{"wstrSenderId": senderID, "wstrApiKey": apiKey.Value()}, nil
}

// DecodeGcmServerSettingsRaw decodes Gcm.GetGcmServerSettings raw response.
func DecodeGcmServerSettingsRaw(body []byte) (GcmServerSettings, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return GcmServerSettings{}, ErrMalformedResponse
	}
	var out GcmServerSettings
	var err error
	if out.Configured, err = serverDecodeBoolField(m["PxgRetVal"]); err != nil {
		return GcmServerSettings{}, err
	}
	if out.SenderID, err = serverDecodeStringField(m["wstrSenderId"]); err != nil {
		return GcmServerSettings{}, err
	}
	apiKey, err := serverDecodeStringField(m["wstrApiKey"])
	if err != nil {
		return GcmServerSettings{}, err
	}
	out.APIKey = NewSecretString(apiKey)
	return out, nil
}

// DecodeGcmPropagation2VSRaw decodes Gcm.GetGcmPropagation2VS raw response.
func DecodeGcmPropagation2VSRaw(body []byte) (bool, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return false, ErrMalformedResponse
	}
	raw, ok := m["bPropagate2VS"]
	if !ok {
		return false, ErrMalformedResponse
	}
	return serverDecodeBoolField(raw)
}
