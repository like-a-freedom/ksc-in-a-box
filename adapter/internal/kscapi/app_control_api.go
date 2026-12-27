package kscapi

import (
	"fmt"
	"strings"
)

const (
	MethodAppCtrlGetExeFileInfo = "/api/v1.0/AppCtrlApi.GetExeFileInfo"
)

func BuildAppCtrlGetExeFileInfo(hostID string, fileID int64, filter map[string]any) (map[string]any, error) {
	if strings.TrimSpace(hostID) == "" || fileID <= 0 {
		return nil, fmt.Errorf("%w: szwHostId and positive lFileId are required", errInvalidArg)
	}
	if filter == nil {
		filter = map[string]any{}
	}
	return map[string]any{"szwHostId": hostID, "lFileId": fileID, "pFilter": filter}, nil
}
