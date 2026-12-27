package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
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
)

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
