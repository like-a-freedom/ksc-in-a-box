package kscapi

import (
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

func BuildDatabaseIsCloudSQL(cloudType int) map[string]any {
	return map[string]any{"nCloudType": cloudType}
}
