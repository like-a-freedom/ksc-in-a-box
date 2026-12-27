package kscapi

import (
	"fmt"
)

const (
	MethodCertPoolGetCertificateInfo         = "/api/v1.0/CertPoolCtrl.GetCertificateInfo"
	MethodCertPoolSetCertificate             = "/api/v1.0/CertPoolCtrl.SetCertificate"
	MethodCertPool2GetCertificateInfoDetails = "/api/v1.0/CertPoolCtrl2.GetCertificateInfoDetails"
	CertTypeEmbedded                         = "CERT_TYPE_EMBEDDED"
	CertTypeWebSrv                           = "CERT_TYPE_WEBSRV"
	CertTypeMobile                           = "CERT_TYPE_MOBILE"
)

func BuildCertPoolGetCertificateInfo(vserverID, function int) (map[string]any, error) {
	if function <= 0 {
		return nil, fmt.Errorf("%w: nFunction must be positive", errInvalidArg)
	}
	return map[string]any{"nVServerId": vserverID, "nFunction": function}, nil
}
