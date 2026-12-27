package kscapi

import (
	"fmt"
	"strings"
)

const (
	MethodAdmServerGetSharedFolder    = "/api/v1.0/AdmServerSettings.GetSharedFolder"
	MethodAdmServerChangeSharedFolder = "/api/v1.0/AdmServerSettings.ChangeSharedFolder"
)

func BuildAdmServerChangeSharedFolder(networkPath string) (map[string]any, error) {
	if strings.TrimSpace(networkPath) == "" {
		return nil, fmt.Errorf("%w: wstrNetworkPath is required", errInvalidArg)
	}
	return map[string]any{"wstrNetworkPath": networkPath}, nil
}
