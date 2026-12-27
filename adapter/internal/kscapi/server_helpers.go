package kscapi

import (
	"bytes"
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
)

func serverDecodeBoolField(raw jsontext.Value) (bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return false, nil
	}
	if raw.Kind() == 't' || raw.Kind() == 'f' {
		var b bool
		if err := json.Unmarshal(raw, &b); err != nil {
			return false, ErrMalformedResponse
		}
		return b, nil
	}
	return false, ErrMalformedResponse
}

func serverDecodeBytesField(raw jsontext.Value) ([]byte, error) {
	s, err := serverDecodeStringField(raw)
	if err != nil {
		return nil, err
	}
	if s == "" {
		return nil, nil
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, ErrMalformedResponse
	}
	return b, nil
}

func serverDecodeIssuanceEntry(m map[string]jsontext.Value) (MdmIssuanceSettings, error) {
	var out MdmIssuanceSettings
	var err error
	if out.CertType, err = serverDecodeInt64Field(m["CI_nCertType"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.FeatureActive, err = serverDecodeBoolField(m["CI_bFeatureActive"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceDisabled, err = serverDecodeBoolField(m["CI_bAutoIssuanceDisabled"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceIos, err = serverDecodeBoolField(m["CI_bAutoIssuanceIos"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceKes, err = serverDecodeBoolField(m["CI_bAutoIssuanceKes"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceOwnCA, err = serverDecodeBoolField(m["CI_bAutoIssuanceOwnCA"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.AutorenewalEnabled, err = serverDecodeBoolField(m["CI_bAutorenewalEnabled"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.EncryptionEnabled, err = serverDecodeBoolField(m["CI_bEncryptionEnabled"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.EncryptionPwdLength, err = serverDecodeInt64Field(m["CI_nEncryptionPwdLength"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.ExpiryPeriodDays, err = serverDecodeInt64Field(m["CI_nExpiryPeriod"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.RenewalPeriodSec, err = serverDecodeInt64Field(m["CI_nRenewalPeriodSec"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceIosTag, err = serverDecodeStringField(m["CI_wstrAutoIssuanceIosTag"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.AutoIssuanceKesTag, err = serverDecodeStringField(m["CI_wstrAutoIssuanceKesTag"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	if out.PkiCertTemplateName, err = serverDecodeStringField(m["CI_wstrPkiCertTemplateName"]); err != nil {
		return MdmIssuanceSettings{}, err
	}
	return out, nil
}

// serverHasPxgError reports whether err wraps a TransportError with matching module and code.
func serverHasPxgError(err error, module string, code int) bool {
	var te *TransportError
	if !errors.As(err, &te) || te.PxgError == nil {
		return false
	}
	return te.PxgError.Module == module && te.PxgError.Code == code
}

// serverIsAssertion reports KLSTD 1198 (observed on AppCtrlApi.GetExeFileInfo).
func serverIsAssertion(err error) bool { return serverHasPxgError(err, "KLSTD", 1198) }

// serverIsBadParam reports KLSTD 1187 (invalid parameter name/value).
func serverIsBadParam(err error) bool { return serverHasPxgError(err, "KLSTD", 1187) }

// serverIsNotFound reports KLSTD 1186 (missing category, EULA, or inaccessible backup path).
func serverIsNotFound(err error) bool { return serverHasPxgError(err, "KLSTD", 1186) }

// serverIsNotPermitted reports KLSTD 1193 (observed on AdfsSso.* in standalone Linux IAM mode).
func serverIsNotPermitted(err error) bool { return serverHasPxgError(err, "KLSTD", 1193) }

// serverIsUnsupported reports KLSTD 1194 (observed on IOsMdmCertOpenApi.CanInstallCertificate).
func serverIsUnsupported(err error) bool { return serverHasPxgError(err, "KLSTD", 1194) }

func serverUnwrapParams(raw jsontext.Value) (map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(raw, &m); err != nil {
		return nil, ErrMalformedResponse
	}
	if typRaw, hasType := m["type"]; hasType && len(m) == 2 {
		if valRaw, hasVal := m["value"]; hasVal {
			var typ string
			if err := json.Unmarshal(typRaw, &typ); err == nil && typ == "params" {
				if valRaw.Kind() == 'n' {
					return nil, nil
				}
				var inner map[string]jsontext.Value
				if err := json.Unmarshal(valRaw, &inner); err != nil {
					return nil, ErrMalformedResponse
				}
				return inner, nil
			}
		}
	}
	return m, nil
}

func serverDecodeStringField(raw jsontext.Value) (string, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return "", nil
	}
	if raw.Kind() == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err != nil {
			return "", ErrMalformedResponse
		}
		return s, nil
	}
	if raw.Kind() == '{' {
		var wrap struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrap); err != nil {
			return "", ErrMalformedResponse
		}
		return wrap.Value, nil
	}
	return "", ErrMalformedResponse
}

func serverDecodeInt64Field(raw jsontext.Value) (int64, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return 0, nil
	}
	if raw.Kind() == '0' {
		var n int64
		if err := json.Unmarshal(raw, &n); err != nil {
			return 0, ErrMalformedResponse
		}
		return n, nil
	}
	if raw.Kind() == '{' {
		var wrap struct {
			Type  string `json:"type"`
			Value int64  `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrap); err != nil {
			return 0, ErrMalformedResponse
		}
		return wrap.Value, nil
	}
	return 0, ErrMalformedResponse
}

// DecodeEntraIdSettings decodes EntraIdSso.GetSettings PxgRetVal with ClientSecret redacted.

func serverEnsureMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func serverDecodeRawValue(body []byte) (jsontext.Value, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, ErrMalformedResponse
	}
	return jsontext.Value(body), nil
}
