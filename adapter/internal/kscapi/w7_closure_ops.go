package kscapi

import (
	"bytes"
	"context"
	"encoding/json/jsontext"
)

// W7 closure generic ops. Payloads are doc-sourced params maps; policies
// in w7ServerMethodPolicies() govern replay/ack/raw behavior.

func w7EnsureMap(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func w7DecodeRawValue(body []byte) (jsontext.Value, error) {
	if len(bytes.TrimSpace(body)) == 0 {
		return nil, ErrMalformedResponse
	}
	return jsontext.Value(body), nil
}

func (c *Client) W7AdfsSsoGetSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodAdfsSsoGetSettings, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7AdfsSsoGetJwks(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodAdfsSsoGetJwks, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7AdfsSsoSetSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodAdfsSsoSetSettings, w7EnsureMap(params))
}

func (c *Client) W7AdfsSsoSetAdfsEnabled(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodAdfsSsoSetEnabled, w7EnsureMap(params))
}

func (c *Client) W7AdfsSsoGetAdfsEnabled(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodAdfsSsoGetEnabled, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7AdfsSsoCreateNonceAndStateForUserSession(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodAdfsSsoCreateNonceAndState, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7AdmServerSettingsChangeSharedFolder(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodAdmServerChangeSharedFolder, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7CertPoolCtrlGetCertificateInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodCertPoolGetCertificateInfo, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7CertPoolCtrlSetCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodCertPoolSetCertificate, w7EnsureMap(params))
}

func (c *Client) W7CertPoolCtrl2GetCertificateInfoDetails(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodCertPool2GetCertificateInfoDetails, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7DatabaseInfoCheckBackupPath(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodDatabaseCheckBackupPath, w7EnsureMap(params))
}

func (c *Client) W7DatabaseInfoCheckBackupPath2(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodDatabaseCheckBackupPath2, w7EnsureMap(params))
}

func (c *Client) W7DatabaseInfoCheckBackupCloudPath(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodDatabaseCheckBackupCloudPath, w7EnsureMap(params))
}

func (c *Client) W7DatabaseInfoCheckBackupCloudPath2(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodDatabaseCheckBackupCloudPath2, w7EnsureMap(params))
}

func (c *Client) W7EntraIdSsoGetJwks(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodEntraIdGetJwks, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7EntraIdSsoSetSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodEntraIdSetSettings, w7EnsureMap(params))
}

func (c *Client) W7EntraIdSsoSetEntraIdEnabled(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodEntraIdSetEnabled, w7EnsureMap(params))
}

func (c *Client) W7EntraIdSsoCreateNonceAndStateForUserSession(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodEntraIdCreateNonceAndState, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7EntraIdSsoValidateSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodEntraIdValidateSettings, w7EnsureMap(params))
}

func (c *Client) W7EntraIdSsoStartScanAsync(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodEntraIdStartScanAsync, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7EntraIdSsoSetScanningSchedule(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodEntraIdSetScanningSchedule, w7EnsureMap(params))
}

func (c *Client) W7EntraIdSsoGetScanningSchedule(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodEntraIdGetScanningSchedule, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7EntraIdSsoSetScanningEnabledFlag(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodEntraIdSetScanningEnabled, w7EnsureMap(params))
}

func (c *Client) W7GcmGetGcmServerSettingsEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodGcmGetServerSettingsEx, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7GcmUpdateGcmServerSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodGcmUpdateServerSettings, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7GcmUpdateGcmServerSettingsEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodGcmUpdateServerSettingsEx, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7GcmDeleteGcmServerSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodGcmDeleteServerSettings, w7EnsureMap(params))
}

func (c *Client) W7GcmSetGcmPropagation2VS(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodGcmSetPropagation2VS, w7EnsureMap(params))
}

func (c *Client) W7GcmCheckIfGcmServerSettingsShouldBeSet(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodGcmCheckSettingsShouldSet, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7IWebSrvRemoteSettingsGetCertificateInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodWebSrvRemoteGetCertificateInfo, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7IWebSrvRemoteSettingsSetCustomCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodWebSrvRemoteSetCustomCertificate, w7EnsureMap(params))
}

func (c *Client) W7IWebSrvRemoteSettingsGetCustomPkgHttpFqdn(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodWebSrvRemoteGetCustomPkgHttpFqdn, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7IWebSrvRemoteSettingsSetCustomPkgHttpFqdn(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodWebSrvRemoteSetCustomPkgHttpFqdn, w7EnsureMap(params))
}

func (c *Client) W7IWebSrvRemoteSettingsIsHostWebServer(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodWebSrvRemoteIsHostWebServer, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7IWebSrvRemoteSettingsSetRemoteWebServerHosts(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodWebSrvRemoteSetRemoteWebServerHosts, w7EnsureMap(params))
}

func (c *Client) W7IWebSrvRemoteSettingsSetWebSrvRemoteSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodWebSrvRemoteSetSettings, w7EnsureMap(params))
}

func (c *Client) W7IWebSrvRemoteSettingsGetWebSrvRemoteSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodWebSrvRemoteGetSettings, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7IWebSrvSettingsGetCertificateInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodWebSrvGetCertificateInfo, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7IWebSrvSettingsSetCustomCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodWebSrvSetCustomCertificate, w7EnsureMap(params))
}

func (c *Client) W7IWebSrvSettingsSetCustomPkgHttpFqdn(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodWebSrvSetCustomPkgHttpFqdn, w7EnsureMap(params))
}

func (c *Client) W7KeyService2ExportDpeKeys(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodKeyService2ExportDpeKeys, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7KeyService2ImportDpeKeys(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodKeyService2ImportDpeKeys, w7EnsureMap(params))
}

func (c *Client) W7KsnInternalVerifyNKsnSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodKsnVerifyNKsnSettings, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7KsnInternalGetNKsnEula(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodKsnGetNKsnEula, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7KsnInternalGetNKsnEulas(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodKsnGetNKsnEulas, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7KsnInternalSendKsnStatistics(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodKsnSendStatistics, w7EnsureMap(params))
}

func (c *Client) W7KsnInternalVerifyKpsnConfigLoc(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodKsnVerifyKpsnConfigLoc, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7MigrationDataExport(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMigrationExport, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MigrationDataCancelExport(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodMigrationCancelExport, w7EnsureMap(params))
}

func (c *Client) W7MigrationDataImport(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMigrationImport, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7OAuth2UpdateClients(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2UpdateClients, w7EnsureMap(params))
}

func (c *Client) W7OAuth2DeleteClients(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2DeleteClients, w7EnsureMap(params))
}

func (c *Client) W7OAuth2GetNewClients(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodOAuth2GetNewClients, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7OAuth2ApproveNewClients(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2ApproveNewClients, w7EnsureMap(params))
}

func (c *Client) W7OAuth2DeclineNewClients(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2DeclineNewClients, w7EnsureMap(params))
}

func (c *Client) W7OAuth2GetClientsToRegistration(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodOAuth2GetClientsToRegistration, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7OAuth2ConfirmClientsRegistration(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2ConfirmClientsRegistration, w7EnsureMap(params))
}

func (c *Client) W7OAuth2DeclineClientsRegistration(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2DeclineClientsRegistration, w7EnsureMap(params))
}

func (c *Client) W7OAuth2UpdateResServers(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2UpdateResServers, w7EnsureMap(params))
}

func (c *Client) W7OAuth2DeleteResServers(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2DeleteResServers, w7EnsureMap(params))
}

func (c *Client) W7OAuth2GetNewResServers(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodOAuth2GetNewResServers, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7OAuth2ApproveNewResServers(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2ApproveNewResServers, w7EnsureMap(params))
}

func (c *Client) W7OAuth2DeclineNewResServers(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2DeclineNewResServers, w7EnsureMap(params))
}

func (c *Client) W7OAuth2GetResServersToRegistration(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodOAuth2GetResServersToRegistration, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7OAuth2ConfirmResServersRegistration(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2ConfirmResServersRegistration, w7EnsureMap(params))
}

func (c *Client) W7OAuth2DeclineResServersRegistration(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodOAuth2DeclineResServersRegistration, w7EnsureMap(params))
}

func (c *Client) W7RetrFilesGetInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodRetrFilesGetInfo, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7RetrFilesGetInfoAsync(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodRetrFilesGetInfoAsync, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7RetrFilesGetInfoAsync2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodRetrFilesGetInfoAsync2, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7RetrFilesAddConsoleRetrRequest(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodRetrFilesAddConsoleRetrReq, w7EnsureMap(params))
}

func (c *Client) W7ServerTransportSettingsIsFeatureActive(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspIsFeatureActive, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7ServerTransportSettingsIsFeatureActiveEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspIsFeatureActiveEx, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7ServerTransportSettingsSetFeatureActive(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodSrvTrspSetFeatureActive, w7EnsureMap(params))
}

func (c *Client) W7ServerTransportSettingsSetFeatureActiveEx(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodSrvTrspSetFeatureActiveEx, w7EnsureMap(params))
}

func (c *Client) W7ServerTransportSettingsSetFeatureSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodSrvTrspSetFeatureSettings, w7EnsureMap(params))
}

func (c *Client) W7ServerTransportSettingsSetFeatureSettingsEx(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodSrvTrspSetFeatureSettingsEx, w7EnsureMap(params))
}

func (c *Client) W7ServerTransportSettingsGetFeatureSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspGetFeatureSettings, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7ServerTransportSettingsGetFeatureSettingsEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspGetFeatureSettingsEx, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7ServerTransportSettingsGetCustomSrvCertificateInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspGetCustomSrvCertInfo, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7ServerTransportSettingsGetCustomSrvCertificateInfoEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspGetCustomSrvCertInfoEx, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7ServerTransportSettingsSetCustomSrvCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodSrvTrspSetCustomSrvCert, w7EnsureMap(params))
}

func (c *Client) W7ServerTransportSettingsSetCustomSrvCertificateEx(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodSrvTrspSetCustomSrvCertEx, w7EnsureMap(params))
}

func (c *Client) W7ServerTransportSettingsCheckDefaultCertificateExists(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspCheckDefaultCertExists, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7ServerTransportSettingsSetOrCreateDefaultCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodSrvTrspSetOrCreateDefaultCert, w7EnsureMap(params))
}

func (c *Client) W7ServerTransportSettingsGetDefaultConnectionSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspGetDefaultConnectionSettings, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7ServerTransportSettingsGetCurrentConnectionSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspGetCurrentConnectionSettings, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7ServerTransportSettingsGetCurrentConnectionSettingsEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodSrvTrspGetCurrentConnectionSettingsEx, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7ServerTransportSettingsResetDefaultReserveCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodSrvTrspResetDefaultReserveCert, w7EnsureMap(params))
}

func (c *Client) W7ServerTransportSettingsResetCstmReserveCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodSrvTrspResetCustomReserveCert, w7EnsureMap(params))
}

func (c *Client) W7ServerTransportSettingsResetCstmReserveCertificateEx(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodSrvTrspResetCustomReserveCertEx, w7EnsureMap(params))
}

func (c *Client) W7AdSecManagerApproveDetect(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodAdSecApproveDetect, w7EnsureMap(params))
}

func (c *Client) W7AdSecManagerDisproveDetect(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodAdSecDisproveDetect, w7EnsureMap(params))
}

func (c *Client) W7AppCtrlGetExeFileInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodAppCtrlGetExeFileInfo, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7FileCategorizer2CreateCategory(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodFileCatCreateCategory, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7FileCategorizer2GetCategory(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatGetCategory, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2GetCategoryByUUID(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatGetCategoryByUUID, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2UpdateCategory(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodFileCatUpdateCategory, w7EnsureMap(params))
}

func (c *Client) W7FileCategorizer2ForceCategoryUpdate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodFileCatForceCategoryUpdate, w7EnsureMap(params))
}

func (c *Client) W7FileCategorizer2DoStaticAnalysisAsync(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodFileCatDoStaticAnalysisAsync, w7EnsureMap(params))
}

func (c *Client) W7FileCategorizer2DoStaticAnalysisAsync2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatDoStaticAnalysisAsync2, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2DoTestStaticAnalysisAsync(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodFileCatDoTestStaticAnalysisAsync, w7EnsureMap(params))
}

func (c *Client) W7FileCategorizer2DoTestStaticAnalysisAsync2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatDoTestStaticAnalysis2, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2FinishStaticAnalysis(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodFileCatFinishStaticAnalysis, w7EnsureMap(params))
}

func (c *Client) W7FileCategorizer2GetSerializedCategoryBody(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatGetSerializedBody, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2GetSerializedCategoryBody2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatGetSerializedBody2, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2GetFileMetadata(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatGetFileMetadata, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2GetFilesMetadata(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatGetFilesMetadata, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2GetFilesMetadataFromMSI(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatGetFilesMetadataFromMSI, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2CancelFileMetadataOperations(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodFileCatCancelFileMetadataOps, w7EnsureMap(params))
}

func (c *Client) W7FileCategorizer2AddExpressions(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatAddExpressions, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2UpdateExpressions(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatUpdateExpressions, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7FileCategorizer2DeleteExpression(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodFileCatDeleteExpression, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7IOsMdmCertOpenCanInstallCertificate(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodIOsMdmCanInstallCertificate, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7IOsMdmCertOpenGenerateReserveServerCertificate(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodIOsMdmGenerateReserveServerCert, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlSetCertificateAsync2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodMdmCertSetCertificateAsync2, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlCancelSetCertificate2(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodMdmCertCancelSetCertificate2, w7EnsureMap(params))
}

func (c *Client) W7MdmCertCtrlGeneratePackageAsync2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodMdmCertGeneratePackageAsync2, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlCancelGeneratePackage2(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodMdmCertCancelGeneratePackage2, w7EnsureMap(params))
}

func (c *Client) W7MdmCertCtrlRenewCertificate(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodMdmCertRenewCertificate, w7EnsureMap(params))
}

func (c *Client) W7MdmCertCtrlSetCertificateTag(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertSetCertificateTag, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlGetRestoreData(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallRaw(ctx, budget, W7MethodMdmCertGetRestoreData, w7EnsureMap(params), func(body []byte) error {
		var derr error
		out, derr = w7DecodeRawValue(body)
		return derr
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlDeleteCertificates(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodMdmCertDeleteCertificates, w7EnsureMap(params))
}

func (c *Client) W7MdmCertCtrlGetCertificatePublic(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertGetCertificatePublic, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlCheckPkiAccount(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertCheckPkiAccount, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlGetPkiTemplates(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertGetPkiTemplates, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlGetPkiTemplatesByEKU(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertGetPkiTemplatesByEKU, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlUpdateIssuanceSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodMdmCertUpdateIssuanceSettings, w7EnsureMap(params))
}

func (c *Client) W7MdmCertCtrlGetIssuanceSettingsByType(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertGetIssuanceSettingsByType, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlGetPackagesByPackageProduct(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertGetPackagesByPackageProduct, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlCheckMailNotificationSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertCheckMailNotificationSettings, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlGetPkiAgentSettings(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodMdmCertGetPkiAgentSettings, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7MdmCertCtrlSetPkiAgentSettings(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodMdmCertSetPkiAgentSettings, w7EnsureMap(params))
}

func (c *Client) W7UserDevicesUpdateDevice(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodUserDevUpdateDevice, w7EnsureMap(params))
}

func (c *Client) W7UserDevicesGetDevice(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetDevice, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetLatestDeviceActivityDate(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetLatestActivityDate, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGlueDevices(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodUserDevGlueDevices, w7EnsureMap(params))
}

func (c *Client) W7UserDevicesCreateEnrollmentPackage(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevCreateEnrollmentPkg, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetEnrollmentPackages(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetEnrollmentPkgs, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetEnrollmentPackagesEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetEnrollmentPkgsEx, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetEnrollmentPackage(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetEnrollmentPkg, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetEnrollmentPackageEx(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetEnrollmentPkgEx, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesDeleteEnrollmentPackage(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodUserDevDeleteEnrollmentPkg, w7EnsureMap(params))
}

func (c *Client) W7UserDevicesGetEnrollmentPackageFileInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetEnrollmentPkgFileInfo, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetEnrollmentPackageFileData(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetEnrollmentPkgFileData, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesPostCommand(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodUserDevPostCommand, w7EnsureMap(params))
}

func (c *Client) W7UserDevicesPostCommand2(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodUserDevPostCommand2, w7EnsureMap(params))
}

func (c *Client) W7UserDevicesRecallCommand(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevRecallCommand, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetCommands(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetCommands, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetCommandsAll(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetCommandsAll, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesDeleteCommand(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevDeleteCommand, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetDecipheredCommandList(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetDecipheredCommandList, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGenerateQRCode(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGenerateQRCode, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetJournalRecords(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetJournalRecords, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetSyncInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetSyncInfo, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetMobileAgentSettingStorageData(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetMobileAgentSSData, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesCreateEnrollmentPackage2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevCreateEnrollmentPkg2, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesCreateEnrollmentPackage2Ex(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevCreateEnrollmentPkg2Ex, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesCreateEnrollmentPackages(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevCreateEnrollmentPkgs, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesCreateEnrollmentPackagesMulti(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevCreateEnrollmentPkgsMulti, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetDevicesExtraData(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetDevicesExtraData, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesSetSafeBrowserAutoinstallFlag(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodUserDevSetSafeBrowserAutoinstall, w7EnsureMap(params))
}

func (c *Client) W7UserDevicesSspLoginAllowed(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodUserDevSspLoginAllowed, w7EnsureMap(params))
}

func (c *Client) W7UserDevicesGenerateQRCodeMulti(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGenerateQRCodeMulti, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetJournalRecords2(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetJournalRecords2, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetJournalCommandResult(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetJournalCommandResult, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesSaveEulaAndAccept(ctx context.Context, budget *Budget, params map[string]any) error {
	return c.CallAck(ctx, budget, W7MethodUserDevSaveEulaAndAccept, w7EnsureMap(params))
}

func (c *Client) W7UserDevicesIsEulaAccepted(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevIsEulaAccepted, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}

func (c *Client) W7UserDevicesGetHostsUmdmInfo(ctx context.Context, budget *Budget, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := c.CallEnvelope(ctx, budget, W7MethodUserDevGetHostsUmdmInfo, w7EnsureMap(params), func(env Envelope) error {
		out = env.PxgRetVal
		return nil
	})
	return out, err
}
