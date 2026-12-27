package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"strings"
)

const (
	MethodKsnVerifyNKsnSettings   = "/api/v1.0/KsnInternal.VerifyNKsnSettings"
	MethodKsnGetNKsnEula          = "/api/v1.0/KsnInternal.GetNKsnEula"
	MethodKsnGetNKsnEulas         = "/api/v1.0/KsnInternal.GetNKsnEulas"
	MethodKsnCheckConnection      = "/api/v1.0/KsnInternal.CheckKsnConnection"
	MethodKsnGetSettings          = "/api/v1.0/KsnInternal.GetSettings"
	MethodKsnSendStatistics       = "/api/v1.0/KsnInternal.SendKsnStatistics"
	MethodKsnNeedToSendStatistics = "/api/v1.0/KsnInternal.NeedToSendStatistics"
	MethodKsnVerifyKpsnConfigLoc  = "/api/v1.0/KsnInternal.VerifyKpsnConfigLoc"
)

// KsnProxySettings holds the observed KsnInternal.GetSettings response.
type KsnProxySettings struct {
	Enable                 bool  `json:"KSNPROXY_ENABLE"`
	EnableHTTPS            bool  `json:"KSNPROXY_ENABLE_HTTPS"`
	EnablePatchManStat     bool  `json:"KSNPROXY_ENABLE_PATCH_MAN_STAT"`
	HTTPSPort              int64 `json:"KSNPROXY_HTTPS_PORT"`
	TCPPort                int64 `json:"KSNPROXY_TCP_PORT"`
	UDPPort                int64 `json:"KSNPROXY_UDP_PORT"`
	UseDirectConnKpsn      bool  `json:"KSNPROXY_USE_DIRECT_CONN_KPSN"`
	UseMasterKsnProxyAsKsn bool  `json:"KSNPROXY_USE_MASTER_KSNPROXY_AS_KSN"`
}

// KsnVerifyResult holds decoded KsnInternal.VerifyNKsnSettings output.
type KsnVerifyResult struct {
	Valid  bool                      `json:"valid"`
	Result map[string]jsontext.Value `json:"result,omitempty"`
}

// BuildKsnVerifyNKsnSettings encodes pSettings as a raw base64 string (not a params wrapper).
func BuildKsnVerifyNKsnSettings(settings []byte) (map[string]any, error) {
	if len(settings) == 0 {
		return nil, fmt.Errorf("%w: pSettings is required", errInvalidArg)
	}
	return map[string]any{"pSettings": base64.StdEncoding.EncodeToString(settings)}, nil
}

// BuildKsnVerifyKpsnConfigLoc uses live parameter name "pSettings" (docs say pKpsnConfigPkcs7).
func BuildKsnVerifyKpsnConfigLoc(pkcs7Config []byte, locale string) (map[string]any, error) {
	if len(pkcs7Config) == 0 || strings.TrimSpace(locale) == "" {
		return nil, fmt.Errorf("%w: pSettings and wstrLoc are required", errInvalidArg)
	}
	return map[string]any{
		"pSettings": base64.StdEncoding.EncodeToString(pkcs7Config),
		"wstrLoc":   locale,
	}, nil
}

func BuildKsnGetNKsnEula(locale string) (map[string]any, error) {
	if strings.TrimSpace(locale) == "" {
		return nil, fmt.Errorf("%w: wstrNKsnLoc is required", errInvalidArg)
	}
	return map[string]any{"wstrNKsnLoc": locale}, nil
}

// DecodeKsnSettingsRaw decodes KsnInternal.GetSettings raw response.
func DecodeKsnSettingsRaw(body []byte) (KsnProxySettings, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return KsnProxySettings{}, ErrMalformedResponse
	}
	pm, err := serverUnwrapParams(m["pSettings"])
	if err != nil || pm == nil {
		return KsnProxySettings{}, ErrMalformedResponse
	}
	var out KsnProxySettings
	if out.Enable, err = serverDecodeBoolField(pm["KSNPROXY_ENABLE"]); err != nil {
		return KsnProxySettings{}, err
	}
	if out.EnableHTTPS, err = serverDecodeBoolField(pm["KSNPROXY_ENABLE_HTTPS"]); err != nil {
		return KsnProxySettings{}, err
	}
	if out.EnablePatchManStat, err = serverDecodeBoolField(pm["KSNPROXY_ENABLE_PATCH_MAN_STAT"]); err != nil {
		return KsnProxySettings{}, err
	}
	if out.HTTPSPort, err = serverDecodeInt64Field(pm["KSNPROXY_HTTPS_PORT"]); err != nil {
		return KsnProxySettings{}, err
	}
	if out.TCPPort, err = serverDecodeInt64Field(pm["KSNPROXY_TCP_PORT"]); err != nil {
		return KsnProxySettings{}, err
	}
	if out.UDPPort, err = serverDecodeInt64Field(pm["KSNPROXY_UDP_PORT"]); err != nil {
		return KsnProxySettings{}, err
	}
	if out.UseDirectConnKpsn, err = serverDecodeBoolField(pm["KSNPROXY_USE_DIRECT_CONN_KPSN"]); err != nil {
		return KsnProxySettings{}, err
	}
	if out.UseMasterKsnProxyAsKsn, err = serverDecodeBoolField(pm["KSNPROXY_USE_MASTER_KSNPROXY_AS_KSN"]); err != nil {
		return KsnProxySettings{}, err
	}
	return out, nil
}

// DecodeKsnVerifyResultRaw decodes KsnInternal.VerifyNKsnSettings raw response.
func DecodeKsnVerifyResultRaw(body []byte) (KsnVerifyResult, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return KsnVerifyResult{}, ErrMalformedResponse
	}
	valid, err := serverDecodeBoolField(m["PxgRetVal"])
	if err != nil {
		return KsnVerifyResult{}, err
	}
	res, err := serverUnwrapParams(m["ppResult"])
	if err != nil {
		return KsnVerifyResult{}, err
	}
	return KsnVerifyResult{Valid: valid, Result: res}, nil
}
