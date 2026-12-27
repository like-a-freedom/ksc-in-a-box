package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"strings"
)

const (
	MethodIOsMdmCanInstallCertificate          = "/api/v1.0/IOsMdmCertOpenApi.CanInstallCertificate"
	MethodIOsMdmGenerateReserveServerCert      = "/api/v1.0/IOsMdmCertOpenApi.GenerateReserveServerCertificate"
	MethodMdmCertSetCertificateAsync2          = "/api/v1.0/MdmCertCtrlApi.SetCertificateAsync2"
	MethodMdmCertCancelSetCertificate2         = "/api/v1.0/MdmCertCtrlApi.CancelSetCertificate2"
	MethodMdmCertGeneratePackageAsync2         = "/api/v1.0/MdmCertCtrlApi.GeneratePackageAsync2"
	MethodMdmCertCancelGeneratePackage2        = "/api/v1.0/MdmCertCtrlApi.CancelGeneratePackage2"
	MethodMdmCertRenewCertificate              = "/api/v1.0/MdmCertCtrlApi.RenewCertificate"
	MethodMdmCertSetCertificateTag             = "/api/v1.0/MdmCertCtrlApi.SetCertificateTag"
	MethodMdmCertGetRestoreData                = "/api/v1.0/MdmCertCtrlApi.GetRestoreData"
	MethodMdmCertDeleteCertificates            = "/api/v1.0/MdmCertCtrlApi.DeleteCertificates"
	MethodMdmCertGetCertificatePublic          = "/api/v1.0/MdmCertCtrlApi.GetCertificatePublic"
	MethodMdmCertCheckPkiEnabled               = "/api/v1.0/MdmCertCtrlApi.CheckPkiEnabled"
	MethodMdmCertCheckPkiAccount               = "/api/v1.0/MdmCertCtrlApi.CheckPkiAccount"
	MethodMdmCertGetPkiTemplates               = "/api/v1.0/MdmCertCtrlApi.GetPkiTemplates"
	MethodMdmCertGetPkiTemplatesByEKU          = "/api/v1.0/MdmCertCtrlApi.GetPkiTemplatesByEKU"
	MethodMdmCertUpdateIssuanceSettings        = "/api/v1.0/MdmCertCtrlApi.UpdateIssuanceSettings"
	MethodMdmCertGetIssuanceSettings           = "/api/v1.0/MdmCertCtrlApi.GetIssuanceSettings"
	MethodMdmCertGetIssuanceSettingsByType     = "/api/v1.0/MdmCertCtrlApi.GetIssuanceSettingsByType"
	MethodMdmCertGetPackagesByPackageProduct   = "/api/v1.0/MdmCertCtrlApi.GetPackagesByPackageProduct"
	MethodMdmCertCheckMailNotificationSettings = "/api/v1.0/MdmCertCtrlApi.CheckMailNotificationSettings"
	MethodMdmCertGetPkiAgentSettings           = "/api/v1.0/MdmCertCtrlApi.GetPkiAgentSettings"
	MethodMdmCertSetPkiAgentSettings           = "/api/v1.0/MdmCertCtrlApi.SetPkiAgentSettings"
	MdmCertTypeUnknown                         = 0
	MdmCertTypeUser                            = 1
	MdmCertTypeEmail                           = 2
	MdmCertTypeVPN                             = 3
)

func BuildMdmCertGetCertificatePublic(certID int) (map[string]any, error) {
	if certID <= 0 {
		return nil, fmt.Errorf("%w: nCertId must be positive", errInvalidArg)
	}
	return map[string]any{"nCertId": certID}, nil
}

func BuildMdmCertCheckPkiAccount(accountName string, password SecretString, hostName string) (map[string]any, error) {
	if strings.TrimSpace(accountName) == "" {
		return nil, fmt.Errorf("%w: wsAccountName is required", errInvalidArg)
	}
	return map[string]any{
		"wsAccountName": accountName,
		"pAccountPwd":   base64.StdEncoding.EncodeToString([]byte(password.Value())),
		"wsHostName":    hostName,
	}, nil
}

func BuildMdmCertGetIssuanceByType(certType int) (map[string]any, error) {
	if certType <= 0 {
		return nil, fmt.Errorf("%w: nCertType must be positive", errInvalidArg)
	}
	return map[string]any{"nCertType": certType}, nil
}

// MdmRestoreData holds sensitive mobile restore data from MdmCertCtrlApi.GetRestoreData.
type MdmRestoreData struct {
	Data SecretBytes `json:"-"`
}

// MdmIssuanceSettings holds observed MdmCertCtrlApi.GetIssuanceSettings items.
type MdmIssuanceSettings struct {
	CertType             int64  `json:"cert_type"`
	FeatureActive        bool   `json:"feature_active"`
	AutoIssuanceDisabled bool   `json:"auto_issuance_disabled"`
	AutoIssuanceIos      bool   `json:"auto_issuance_ios"`
	AutoIssuanceKes      bool   `json:"auto_issuance_kes"`
	AutoIssuanceOwnCA    bool   `json:"auto_issuance_own_ca"`
	AutorenewalEnabled   bool   `json:"autorenewal_enabled"`
	EncryptionEnabled    bool   `json:"encryption_enabled"`
	EncryptionPwdLength  int64  `json:"encryption_pwd_length"`
	ExpiryPeriodDays     int64  `json:"expiry_period_days"`
	RenewalPeriodSec     int64  `json:"renewal_period_sec"`
	AutoIssuanceIosTag   string `json:"auto_issuance_ios_tag"`
	AutoIssuanceKesTag   string `json:"auto_issuance_kes_tag"`
	PkiCertTemplateName  string `json:"pki_cert_template_name"`
}

// PkiAgentSettings holds MdmCertCtrlApi.GetPkiAgentSettings output.

// PkiAgentSettings holds MdmCertCtrlApi.GetPkiAgentSettings output.
type PkiAgentSettings struct {
	Enabled          bool   `json:"enabled"`
	HostName         string `json:"host_name"`
	PkiUserLogonName string `json:"pki_user_logon_name"`
	TemplateName     string `json:"template_name"`
}

// MobileCommandDef holds an entry from UserDevicesApi.GetCommandsLibrary.

func (d MdmRestoreData) String() string {
	return fmt.Sprintf("MdmRestoreData{Data:%s}", redacted)
}

func (d MdmRestoreData) GoString() string { return d.String() }

// CertificatePayload wraps outbound certificate data (e.g. PFX/PEM + password)
// with full secret redaction.
type CertificatePayload struct {
	Data     SecretBytes  `json:"-"`
	Password SecretString `json:"-"`
}

// DecodeMdmIssuanceSettings decodes MdmCertCtrlApi.GetIssuanceSettings PxgRetVal.
func DecodeMdmIssuanceSettings(env Envelope) ([]MdmIssuanceSettings, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return nil, nil
	}
	var items []jsontext.Value
	if err := json.Unmarshal(env.PxgRetVal, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]MdmIssuanceSettings, 0, len(items))
	for _, item := range items {
		m, err := serverUnwrapParams(item)
		if err != nil || m == nil {
			return nil, ErrMalformedResponse
		}
		entry, err := serverDecodeIssuanceEntry(m)
		if err != nil {
			return nil, err
		}
		out = append(out, entry)
	}
	return out, nil
}

// DecodeMdmIssuanceSettingsByType decodes MdmCertCtrlApi.GetIssuanceSettingsByType.
func DecodeMdmIssuanceSettingsByType(env Envelope) (MdmIssuanceSettings, error) {
	m, err := serverUnwrapParams(env.PxgRetVal)
	if err != nil || m == nil {
		return MdmIssuanceSettings{}, ErrMalformedResponse
	}
	return serverDecodeIssuanceEntry(m)
}

// DecodeMdmRestoreDataRaw decodes MdmCertCtrlApi.GetRestoreData raw response.
func DecodeMdmRestoreDataRaw(body []byte) (MdmRestoreData, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return MdmRestoreData{}, ErrMalformedResponse
	}
	raw, err := serverDecodeBytesField(m["pRestoreData"])
	if err != nil {
		return MdmRestoreData{}, err
	}
	return MdmRestoreData{Data: NewSecretBytes(raw)}, nil
}

// DecodePkiAgentSettings decodes MdmCertCtrlApi.GetPkiAgentSettings.
func DecodePkiAgentSettings(env Envelope) (PkiAgentSettings, error) {
	m, err := serverUnwrapParams(env.PxgRetVal)
	if err != nil || m == nil {
		return PkiAgentSettings{}, ErrMalformedResponse
	}
	var out PkiAgentSettings
	if out.Enabled, err = serverDecodeBoolField(m["Enabled"]); err != nil {
		return PkiAgentSettings{}, err
	}
	if out.HostName, err = serverDecodeStringField(m["HostName"]); err != nil {
		return PkiAgentSettings{}, err
	}
	if out.PkiUserLogonName, err = serverDecodeStringField(m["PkiUserLogonName"]); err != nil {
		return PkiAgentSettings{}, err
	}
	if out.TemplateName, err = serverDecodeStringField(m["TemplateName"]); err != nil {
		return PkiAgentSettings{}, err
	}
	return out, nil
}
