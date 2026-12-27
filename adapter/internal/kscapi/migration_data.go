package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
)

const (
	MethodMigrationExport               = "/api/v1.0/MigrationData.Export"
	MethodMigrationCancelExport         = "/api/v1.0/MigrationData.CancelExport"
	MethodMigrationInitFileUpload       = "/api/v1.0/MigrationData.InitFileUpload"
	MethodMigrationImport               = "/api/v1.0/MigrationData.Import"
	MethodMigrationAcquireKnownProducts = "/api/v1.0/MigrationData.AcquireKnownProducts"
)

// MigrationProduct holds an entry from MigrationData.AcquireKnownProducts.
type MigrationProduct struct {
	DisplayName string `json:"display_name"`
	Name        string `json:"name"`
	Version     string `json:"version"`
}

// DecodeMigrationProducts decodes MigrationData.AcquireKnownProducts PxgRetVal.
func DecodeMigrationProducts(env Envelope) ([]MigrationProduct, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return nil, nil
	}
	var items []jsontext.Value
	if err := json.Unmarshal(env.PxgRetVal, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]MigrationProduct, 0, len(items))
	for _, item := range items {
		m, err := serverUnwrapParams(item)
		if err != nil || m == nil {
			return nil, ErrMalformedResponse
		}
		var p MigrationProduct
		if p.DisplayName, err = serverDecodeStringField(m["KLMIGR_PRODUCT_INFO_DN"]); err != nil {
			return nil, err
		}
		if p.Name, err = serverDecodeStringField(m["KLMIGR_PRODUCT_INFO_NAME"]); err != nil {
			return nil, err
		}
		if p.Version, err = serverDecodeStringField(m["KLMIGR_PRODUCT_INFO_VERSION"]); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, nil
}
