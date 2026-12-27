package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
)

const (
	MethodKeyService2ExportDpeKeys = "/api/v1.0/KeyService2.ExportDpeKeys"
	MethodKeyService2ImportDpeKeys = "/api/v1.0/KeyService2.ImportDpeKeys"
)

// DpeKeysExport holds the encrypted key material returned by KeyService2.ExportDpeKeys.
type DpeKeysExport struct {
	EncryptedKeysData SecretBytes `json:"-"`
}

func (e DpeKeysExport) String() string {
	return fmt.Sprintf("DpeKeysExport{EncryptedKeysData:%s}", redacted)
}

func (e DpeKeysExport) GoString() string { return e.String() }

func BuildKeyService2ExportDpeKeys(encryptedData SecretBytes) (map[string]any, error) {
	if encryptedData.Len() == 0 {
		return nil, fmt.Errorf("%w: pEncryptedData is required", errInvalidArg)
	}
	return map[string]any{"pEncryptedData": base64.StdEncoding.EncodeToString(encryptedData.Bytes())}, nil
}

func BuildKeyService2ImportDpeKeys(encryptedData, encryptedKeysData SecretBytes) (map[string]any, error) {
	if encryptedData.Len() == 0 || encryptedKeysData.Len() == 0 {
		return nil, fmt.Errorf("%w: pEncryptedData and pEncryptedKeysData are required", errInvalidArg)
	}
	return map[string]any{
		"pEncryptedData":     base64.StdEncoding.EncodeToString(encryptedData.Bytes()),
		"pEncryptedKeysData": base64.StdEncoding.EncodeToString(encryptedKeysData.Bytes()),
	}, nil
}

// DecodeDpeKeysExportRaw decodes KeyService2.ExportDpeKeys raw out-parameter.
func DecodeDpeKeysExportRaw(body []byte) (DpeKeysExport, error) {
	var m map[string]jsontext.Value
	if err := json.Unmarshal(body, &m); err != nil {
		return DpeKeysExport{}, ErrMalformedResponse
	}
	raw, err := serverDecodeBytesField(m["pEncryptedKeysData"])
	if err != nil {
		return DpeKeysExport{}, err
	}
	if len(raw) == 0 {
		return DpeKeysExport{}, ErrMalformedResponse
	}
	return DpeKeysExport{EncryptedKeysData: NewSecretBytes(raw)}, nil
}
