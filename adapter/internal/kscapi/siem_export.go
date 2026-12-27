package kscapi

import jsontext "encoding/json/jsontext"

const (
	MethodSiemExportSetSettings  = "/api/v1.0/SiemExport.SetSiemSettings"
	MethodSiemExportGetSettings  = "/api/v1.0/SiemExport.GetSiemSettings"
	MethodSiemExportTestSettings = "/api/v1.0/SiemExport.TestSiemSettings"
)

// SiemSettings wraps SiemExport.GetSiemSettings. Raw fields may carry credentials or keys.
type SiemSettings struct {
	Raw map[string]jsontext.Value `json:"-"`
}

func (SiemSettings) String() string { return "kscapi.SiemSettings{[REDACTED]}" }

func BuildSiemSettingsRequest(params map[string]any) (map[string]any, error) {
	if params == nil {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"pParams": params}, nil
}

func DecodeSiemSettingsEnvelope(env Envelope) (SiemSettings, error) {
	m, err := eventUnwrapRetValParams(env)
	if err != nil {
		return SiemSettings{}, err
	}
	return SiemSettings{Raw: m}, nil
}

func (s SiemSettings) GoString() string { return s.String() }
