package kscapi

import (
	"fmt"
)

const (
	MethodEntraIdGetSettings         = "/api/v1.0/EntraIdSso.GetSettings"
	MethodEntraIdGetJwks             = "/api/v1.0/EntraIdSso.GetJwks"
	MethodEntraIdSetSettings         = "/api/v1.0/EntraIdSso.SetSettings"
	MethodEntraIdSetEnabled          = "/api/v1.0/EntraIdSso.SetEntraIdEnabled"
	MethodEntraIdGetEnabled          = "/api/v1.0/EntraIdSso.GetEntraIdEnabled"
	MethodEntraIdCreateNonceAndState = "/api/v1.0/EntraIdSso.CreateNonceAndStateForUserSession"
	MethodEntraIdValidateSettings    = "/api/v1.0/EntraIdSso.ValidateSettings"
	MethodEntraIdStartScanAsync      = "/api/v1.0/EntraIdSso.StartScanAsync"
	MethodEntraIdSetScanningSchedule = "/api/v1.0/EntraIdSso.SetScanningSchedule"
	MethodEntraIdGetScanningSchedule = "/api/v1.0/EntraIdSso.GetScanningSchedule"
	MethodEntraIdSetScanningEnabled  = "/api/v1.0/EntraIdSso.SetScanningEnabledFlag"
	MethodEntraIdGetScanningEnabled  = "/api/v1.0/EntraIdSso.GetScanningEnabledFlag"
)

// EntraIdSettings represents EntraIdSso.GetSettings output with ClientSecret redacted.
type EntraIdSettings struct {
	CallbackURL  string               `json:"callback_url"`
	ClientID     string               `json:"client_id"`
	ClientSecret SecretBytes          `json:"-"`
	TenantID     string               `json:"tenant_id"`
	Extended     *SsoExtendedSettings `json:"extended,omitempty"`
}

func (s EntraIdSettings) String() string {
	return fmt.Sprintf("EntraIdSettings{TenantID:%q ClientID:%q CallbackURL:%q ClientSecret:%s}", s.TenantID, s.ClientID, s.CallbackURL, redacted)
}

func (s EntraIdSettings) GoString() string { return s.String() }

// SsoNonceState holds the raw out-parameters from CreateNonceAndStateForUserSession.
type SsoNonceState struct {
	Nonce SecretString `json:"-"`
	State SecretString `json:"-"`
}

func (s SsoNonceState) String() string {
	return fmt.Sprintf("SsoNonceState{Nonce:%s State:%s}", redacted, redacted)
}

func (s SsoNonceState) GoString() string { return s.String() }

// DecodeEntraIdSettings decodes EntraIdSso.GetSettings PxgRetVal with ClientSecret redacted.
func DecodeEntraIdSettings(env Envelope) (EntraIdSettings, error) {
	m, err := serverUnwrapParams(env.PxgRetVal)
	if err != nil {
		return EntraIdSettings{}, err
	}
	if m == nil {
		return EntraIdSettings{}, ErrMalformedResponse
	}
	var out EntraIdSettings
	if out.CallbackURL, err = serverDecodeStringField(m["callback_url"]); err != nil {
		return EntraIdSettings{}, err
	}
	if out.ClientID, err = serverDecodeStringField(m["client_id"]); err != nil {
		return EntraIdSettings{}, err
	}
	if out.TenantID, err = serverDecodeStringField(m["tenant_id"]); err != nil {
		return EntraIdSettings{}, err
	}
	secretBytes, err := serverDecodeBytesField(m["client_secret"])
	if err != nil {
		return EntraIdSettings{}, err
	}
	out.ClientSecret = NewSecretBytes(secretBytes)
	if extRaw, ok := m["extended"]; ok && extRaw.Kind() != 'n' {
		em, err := serverUnwrapParams(extRaw)
		if err != nil {
			return EntraIdSettings{}, err
		}
		if em != nil {
			ext := &SsoExtendedSettings{}
			if ext.AccessTokenIssuer, err = serverDecodeStringField(em["access_token_issuer"]); err != nil {
				return EntraIdSettings{}, err
			}
			if ext.AuthEndpoint, err = serverDecodeStringField(em["auth_endpoint"]); err != nil {
				return EntraIdSettings{}, err
			}
			if ext.EndSessionEndpoint, err = serverDecodeStringField(em["end_session_endpoint"]); err != nil {
				return EntraIdSettings{}, err
			}
			if ext.IssuerURL, err = serverDecodeStringField(em["issuer_url"]); err != nil {
				return EntraIdSettings{}, err
			}
			if ext.JwksURI, err = serverDecodeStringField(em["jwks_uri"]); err != nil {
				return EntraIdSettings{}, err
			}
			if ext.TokenEndpoint, err = serverDecodeStringField(em["token_endpoint"]); err != nil {
				return EntraIdSettings{}, err
			}
			if ext.UserInfoEndpoint, err = serverDecodeStringField(em["user_info_endpoint"]); err != nil {
				return EntraIdSettings{}, err
			}
			out.Extended = ext
		}
	}
	return out, nil
}

// SsoExtendedSettings holds non-secret OpenID Connect discovery endpoints.
type SsoExtendedSettings struct {
	AccessTokenIssuer  string `json:"access_token_issuer"`
	AuthEndpoint       string `json:"auth_endpoint"`
	EndSessionEndpoint string `json:"end_session_endpoint"`
	IssuerURL          string `json:"issuer_url"`
	JwksURI            string `json:"jwks_uri"`
	TokenEndpoint      string `json:"token_endpoint"`
	UserInfoEndpoint   string `json:"user_info_endpoint"`
}

// BuildSsoGetSettings preserves Kaspersky's wire typo "bExtenedSettings".
func BuildSsoGetSettings(extended bool) map[string]any {
	return map[string]any{"bExtenedSettings": extended}
}
