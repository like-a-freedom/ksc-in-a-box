package kscapi

import (
	"encoding/base64"
	"fmt"
	"strings"
)

const (
	MethodDatabaseGetDBSize             = "/api/v1.0/DatabaseInfo.GetDBSize"
	MethodDatabaseGetDBDataSize         = "/api/v1.0/DatabaseInfo.GetDBDataSize"
	MethodDatabaseGetDBEventsCount      = "/api/v1.0/DatabaseInfo.GetDBEventsCount"
	MethodDatabaseCheckBackupPath       = "/api/v1.0/DatabaseInfo.CheckBackupPath"
	MethodDatabaseCheckBackupPath2      = "/api/v1.0/DatabaseInfo.CheckBackupPath2"
	MethodDatabaseCheckBackupCloudPath  = "/api/v1.0/DatabaseInfo.CheckBackupCloudPath"
	MethodDatabaseCheckBackupCloudPath2 = "/api/v1.0/DatabaseInfo.CheckBackupCloudPath2"
	MethodDatabaseIsCloudSQL            = "/api/v1.0/DatabaseInfo.IsCloudSQL"
	MethodDatabaseIsLinuxSQL            = "/api/v1.0/DatabaseInfo.IsLinuxSQL"
)

func BuildDatabaseCheckBackupPath(path string) (map[string]any, error) {
	if strings.TrimSpace(path) == "" {
		return nil, fmt.Errorf("%w: szwPath is required", errInvalidArg)
	}
	return map[string]any{"szwPath": path}, nil
}

// BuildDatabaseCheckBackupPath2 sends both Windows and Linux paths.
// Live caveat: KSC Linux validates szwWinPath as well as szwLinuxPath.
func BuildDatabaseCheckBackupPath2(winPath, linuxPath string) (map[string]any, error) {
	if strings.TrimSpace(winPath) == "" || strings.TrimSpace(linuxPath) == "" {
		return nil, fmt.Errorf("%w: szwWinPath and szwLinuxPath are required", errInvalidArg)
	}
	return map[string]any{"szwWinPath": winPath, "szwLinuxPath": linuxPath}, nil
}

func BuildDatabaseCheckBackupCloudPath(p CloudBackupParams) (map[string]any, error) {
	if strings.TrimSpace(p.CloudPath) == "" {
		return nil, fmt.Errorf("%w: szwCloudPath is required", errInvalidArg)
	}
	return map[string]any{
		"nCloudType":       p.CloudType,
		"szwCloudPath":     p.CloudPath,
		"szwClientId":      p.ClientID,
		"pSecretChunk":     base64.StdEncoding.EncodeToString(p.SecretChunk.Bytes()),
		"szwStorageKey":    p.StorageKey.Value(),
		"szwAzureResName":  p.AzureResName,
		"szwAzureResGroup": p.AzureResGroup,
		"szwAzureAppID":    p.AzureAppID,
	}, nil
}

func BuildDatabaseCheckBackupCloudPath2(p CloudBackupParams) (map[string]any, error) {
	if strings.TrimSpace(p.CloudPath) == "" {
		return nil, fmt.Errorf("%w: szwCloudPath is required", errInvalidArg)
	}
	return map[string]any{
		"nCloudType":       p.CloudType,
		"szwCloudPath":     p.CloudPath,
		"szwClientId":      p.ClientID,
		"pSecretChunk":     base64.StdEncoding.EncodeToString(p.SecretChunk.Bytes()),
		"pStorageKey":      base64.StdEncoding.EncodeToString(p.StorageKeyBin.Bytes()),
		"szwAzureResName":  p.AzureResName,
		"szwAzureResGroup": p.AzureResGroup,
		"szwAzureAppID":    p.AzureAppID,
	}, nil
}

func BuildDatabaseIsCloudSQL(cloudType int) map[string]any {
	return map[string]any{"nCloudType": cloudType}
}

// CloudBackupParams holds DatabaseInfo.CheckBackupCloudPath{,2} parameters.
type CloudBackupParams struct {
	CloudType     int
	CloudPath     string
	ClientID      string
	SecretChunk   SecretBytes
	StorageKey    SecretString
	StorageKeyBin SecretBytes
	AzureResName  string
	AzureResGroup string
	AzureAppID    string
}
