package kscapi

import (
	"fmt"
	"strings"
)

const (
	MethodWebSrvRemoteGetCertificateInfo      = "/api/v1.0/IWebSrvRemoteSettings.GetCertificateInfo"
	MethodWebSrvRemoteSetCustomCertificate    = "/api/v1.0/IWebSrvRemoteSettings.SetCustomCertificate"
	MethodWebSrvRemoteGetCustomPkgHttpFqdn    = "/api/v1.0/IWebSrvRemoteSettings.GetCustomPkgHttpFqdn"
	MethodWebSrvRemoteSetCustomPkgHttpFqdn    = "/api/v1.0/IWebSrvRemoteSettings.SetCustomPkgHttpFqdn"
	MethodWebSrvRemoteGetRemoteWebServerHosts = "/api/v1.0/IWebSrvRemoteSettings.GetRemoteWebServerHosts"
	MethodWebSrvRemoteIsHostWebServer         = "/api/v1.0/IWebSrvRemoteSettings.IsHostWebServer"
	MethodWebSrvRemoteSetRemoteWebServerHosts = "/api/v1.0/IWebSrvRemoteSettings.SetRemoteWebServerHosts"
	MethodWebSrvRemoteSetSettings             = "/api/v1.0/IWebSrvRemoteSettings.SetWebSrvRemoteSettings"
	MethodWebSrvRemoteGetSettings             = "/api/v1.0/IWebSrvRemoteSettings.GetWebSrvRemoteSettings"
	MethodWebSrvGetCertificateInfo            = "/api/v1.0/IWebSrvSettings.GetCertificateInfo"
	MethodWebSrvSetCustomCertificate          = "/api/v1.0/IWebSrvSettings.SetCustomCertificate"
	MethodWebSrvGetCustomPkgHttpFqdn          = "/api/v1.0/IWebSrvSettings.GetCustomPkgHttpFqdn"
	MethodWebSrvSetCustomPkgHttpFqdn          = "/api/v1.0/IWebSrvSettings.SetCustomPkgHttpFqdn"
)

func BuildWebSrvRemoteHost(hostID string) (map[string]any, error) {
	if strings.TrimSpace(hostID) == "" {
		return nil, fmt.Errorf("%w: wstrHostId is required", errInvalidArg)
	}
	return map[string]any{"wstrHostId": hostID}, nil
}
