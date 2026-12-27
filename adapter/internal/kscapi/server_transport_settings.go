package kscapi

import (
	"fmt"
	"strings"
)

const (
	MethodSrvTrspIsFeatureActive                = "/api/v1.0/ServerTransportSettings.IsFeatureActive"
	MethodSrvTrspIsFeatureActiveEx              = "/api/v1.0/ServerTransportSettings.IsFeatureActiveEx"
	MethodSrvTrspSetFeatureActive               = "/api/v1.0/ServerTransportSettings.SetFeatureActive"
	MethodSrvTrspSetFeatureActiveEx             = "/api/v1.0/ServerTransportSettings.SetFeatureActiveEx"
	MethodSrvTrspSetFeatureSettings             = "/api/v1.0/ServerTransportSettings.SetFeatureSettings"
	MethodSrvTrspSetFeatureSettingsEx           = "/api/v1.0/ServerTransportSettings.SetFeatureSettingsEx"
	MethodSrvTrspGetFeatureSettings             = "/api/v1.0/ServerTransportSettings.GetFeatureSettings"
	MethodSrvTrspGetFeatureSettingsEx           = "/api/v1.0/ServerTransportSettings.GetFeatureSettingsEx"
	MethodSrvTrspGetCustomSrvCertInfo           = "/api/v1.0/ServerTransportSettings.GetCustomSrvCertificateInfo"
	MethodSrvTrspGetCustomSrvCertInfoEx         = "/api/v1.0/ServerTransportSettings.GetCustomSrvCertificateInfoEx"
	MethodSrvTrspSetCustomSrvCert               = "/api/v1.0/ServerTransportSettings.SetCustomSrvCertificate"
	MethodSrvTrspSetCustomSrvCertEx             = "/api/v1.0/ServerTransportSettings.SetCustomSrvCertificateEx"
	MethodSrvTrspCheckDefaultCertExists         = "/api/v1.0/ServerTransportSettings.CheckDefaultCertificateExists"
	MethodSrvTrspSetOrCreateDefaultCert         = "/api/v1.0/ServerTransportSettings.SetOrCreateDefaultCertificate"
	MethodSrvTrspGetDefaultConnectionSettings   = "/api/v1.0/ServerTransportSettings.GetDefaultConnectionSettings"
	MethodSrvTrspGetCurrentConnectionSettings   = "/api/v1.0/ServerTransportSettings.GetCurrentConnectionSettings"
	MethodSrvTrspGetCurrentConnectionSettingsEx = "/api/v1.0/ServerTransportSettings.GetCurrentConnectionSettingsEx"
	MethodSrvTrspResetDefaultReserveCert        = "/api/v1.0/ServerTransportSettings.ResetDefaultReserveCertificate"
	MethodSrvTrspResetCustomReserveCert         = "/api/v1.0/ServerTransportSettings.ResetCstmReserveCertificate"
	MethodSrvTrspResetCustomReserveCertEx       = "/api/v1.0/ServerTransportSettings.ResetCstmReserveCertificateEx"
	MethodSrvTrspGetManagedDevicesKSM           = "/api/v1.0/ServerTransportSettings.GetNumberOfManagedDevicesKSM"
	MethodSrvTrspGetManagedDevicesAgentless     = "/api/v1.0/ServerTransportSettings.GetNumberOfManagedDevicesAgentless"
)

// BuildSrvTrspCertType uses live parameter name "wstrCertType" (docs say szwCertType).
func BuildSrvTrspCertType(certType string) (map[string]any, error) {
	if strings.TrimSpace(certType) == "" {
		return nil, fmt.Errorf("%w: wstrCertType is required", errInvalidArg)
	}
	return map[string]any{"wstrCertType": certType}, nil
}

// BuildSrvTrspCertTypeEx uses live parameter name "wstrCertType" plus pSettings.
func BuildSrvTrspCertTypeEx(certType string, settings map[string]any) (map[string]any, error) {
	if strings.TrimSpace(certType) == "" {
		return nil, fmt.Errorf("%w: wstrCertType is required", errInvalidArg)
	}
	if settings == nil {
		settings = map[string]any{}
	}
	return map[string]any{"wstrCertType": certType, "pSettings": settings}, nil
}
