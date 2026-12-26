package kscapiadapter

import (
	"context"
	"encoding/json/jsontext"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (s *Server) W7AdfsSsoGetSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7AdfsSsoGetSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7AdfsSsoGetSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7AdfsSsoGetSettings", err)
	}
	return out, nil
}

func (s *Server) W7AdfsSsoGetJwksGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7AdfsSsoGetJwks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7AdfsSsoGetJwks(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7AdfsSsoGetJwks", err)
	}
	return out, nil
}

func (s *Server) W7AdfsSsoSetSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7AdfsSsoSetSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7AdfsSsoSetSettings(ctx, b, params)
	})
}

func (s *Server) W7AdfsSsoSetAdfsEnabledGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7AdfsSsoSetAdfsEnabled, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7AdfsSsoSetAdfsEnabled(ctx, b, params)
	})
}

func (s *Server) W7AdfsSsoGetAdfsEnabledGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7AdfsSsoGetAdfsEnabled, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7AdfsSsoGetAdfsEnabled(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7AdfsSsoGetAdfsEnabled", err)
	}
	return out, nil
}

func (s *Server) W7AdfsSsoCreateNonceAndStateForUserSessionGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7AdfsSsoCreateNonceAndStateForUserSession, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7AdfsSsoCreateNonceAndStateForUserSession(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7AdfsSsoCreateNonceAndStateForUserSession", err)
	}
	return out, nil
}

func (s *Server) W7AdmServerSettingsChangeSharedFolderGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7AdmServerSettingsChangeSharedFolder, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7AdmServerSettingsChangeSharedFolder(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7AdmServerSettingsChangeSharedFolder", err)
	}
	return out, nil
}

func (m *Mobile) W7CertPoolCtrlGetCertificateInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7CertPoolCtrlGetCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7CertPoolCtrlGetCertificateInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7CertPoolCtrlGetCertificateInfo", err)
	}
	return out, nil
}

func (m *Mobile) W7CertPoolCtrlSetCertificateGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7CertPoolCtrlSetCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7CertPoolCtrlSetCertificate(ctx, b, params)
	})
}

func (m *Mobile) W7CertPoolCtrl2GetCertificateInfoDetailsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7CertPoolCtrl2GetCertificateInfoDetails, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7CertPoolCtrl2GetCertificateInfoDetails(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7CertPoolCtrl2GetCertificateInfoDetails", err)
	}
	return out, nil
}

func (s *Server) W7DatabaseInfoCheckBackupPathGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7DatabaseInfoCheckBackupPath, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7DatabaseInfoCheckBackupPath(ctx, b, params)
	})
}

func (s *Server) W7DatabaseInfoCheckBackupPath2Generic(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7DatabaseInfoCheckBackupPath2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7DatabaseInfoCheckBackupPath2(ctx, b, params)
	})
}

func (s *Server) W7DatabaseInfoCheckBackupCloudPathGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7DatabaseInfoCheckBackupCloudPath, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7DatabaseInfoCheckBackupCloudPath(ctx, b, params)
	})
}

func (s *Server) W7DatabaseInfoCheckBackupCloudPath2Generic(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7DatabaseInfoCheckBackupCloudPath2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7DatabaseInfoCheckBackupCloudPath2(ctx, b, params)
	})
}

func (s *Server) W7EntraIdSsoGetJwksGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7EntraIdSsoGetJwks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7EntraIdSsoGetJwks(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7EntraIdSsoGetJwks", err)
	}
	return out, nil
}

func (s *Server) W7EntraIdSsoSetSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7EntraIdSsoSetSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7EntraIdSsoSetSettings(ctx, b, params)
	})
}

func (s *Server) W7EntraIdSsoSetEntraIdEnabledGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7EntraIdSsoSetEntraIdEnabled, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7EntraIdSsoSetEntraIdEnabled(ctx, b, params)
	})
}

func (s *Server) W7EntraIdSsoCreateNonceAndStateForUserSessionGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7EntraIdSsoCreateNonceAndStateForUserSession, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7EntraIdSsoCreateNonceAndStateForUserSession(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7EntraIdSsoCreateNonceAndStateForUserSession", err)
	}
	return out, nil
}

func (s *Server) W7EntraIdSsoValidateSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7EntraIdSsoValidateSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7EntraIdSsoValidateSettings(ctx, b, params)
	})
}

func (s *Server) W7EntraIdSsoStartScanAsyncGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7EntraIdSsoStartScanAsync, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7EntraIdSsoStartScanAsync(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7EntraIdSsoStartScanAsync", err)
	}
	return out, nil
}

func (s *Server) W7EntraIdSsoSetScanningScheduleGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7EntraIdSsoSetScanningSchedule, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7EntraIdSsoSetScanningSchedule(ctx, b, params)
	})
}

func (s *Server) W7EntraIdSsoGetScanningScheduleGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7EntraIdSsoGetScanningSchedule, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7EntraIdSsoGetScanningSchedule(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7EntraIdSsoGetScanningSchedule", err)
	}
	return out, nil
}

func (s *Server) W7EntraIdSsoSetScanningEnabledFlagGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7EntraIdSsoSetScanningEnabledFlag, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7EntraIdSsoSetScanningEnabledFlag(ctx, b, params)
	})
}

func (s *Server) W7GcmGetGcmServerSettingsExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7GcmGetGcmServerSettingsEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7GcmGetGcmServerSettingsEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7GcmGetGcmServerSettingsEx", err)
	}
	return out, nil
}

func (s *Server) W7GcmUpdateGcmServerSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7GcmUpdateGcmServerSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7GcmUpdateGcmServerSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7GcmUpdateGcmServerSettings", err)
	}
	return out, nil
}

func (s *Server) W7GcmUpdateGcmServerSettingsExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7GcmUpdateGcmServerSettingsEx, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7GcmUpdateGcmServerSettingsEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7GcmUpdateGcmServerSettingsEx", err)
	}
	return out, nil
}

func (s *Server) W7GcmDeleteGcmServerSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7GcmDeleteGcmServerSettings, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7GcmDeleteGcmServerSettings(ctx, b, params)
	})
}

func (s *Server) W7GcmSetGcmPropagation2VSGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7GcmSetGcmPropagation2VS, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7GcmSetGcmPropagation2VS(ctx, b, params)
	})
}

func (s *Server) W7GcmCheckIfGcmServerSettingsShouldBeSetGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7GcmCheckIfGcmServerSettingsShouldBeSet, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7GcmCheckIfGcmServerSettingsShouldBeSet(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7GcmCheckIfGcmServerSettingsShouldBeSet", err)
	}
	return out, nil
}

func (s *Server) W7IWebSrvRemoteSettingsGetCertificateInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsGetCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7IWebSrvRemoteSettingsGetCertificateInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7IWebSrvRemoteSettingsGetCertificateInfo", err)
	}
	return out, nil
}

func (s *Server) W7IWebSrvRemoteSettingsSetCustomCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsSetCustomCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7IWebSrvRemoteSettingsSetCustomCertificate(ctx, b, params)
	})
}

func (s *Server) W7IWebSrvRemoteSettingsGetCustomPkgHttpFqdnGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsGetCustomPkgHttpFqdn, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7IWebSrvRemoteSettingsGetCustomPkgHttpFqdn(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7IWebSrvRemoteSettingsGetCustomPkgHttpFqdn", err)
	}
	return out, nil
}

func (s *Server) W7IWebSrvRemoteSettingsSetCustomPkgHttpFqdnGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsSetCustomPkgHttpFqdn, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7IWebSrvRemoteSettingsSetCustomPkgHttpFqdn(ctx, b, params)
	})
}

func (s *Server) W7IWebSrvRemoteSettingsIsHostWebServerGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsIsHostWebServer, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7IWebSrvRemoteSettingsIsHostWebServer(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7IWebSrvRemoteSettingsIsHostWebServer", err)
	}
	return out, nil
}

func (s *Server) W7IWebSrvRemoteSettingsSetRemoteWebServerHostsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsSetRemoteWebServerHosts, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7IWebSrvRemoteSettingsSetRemoteWebServerHosts(ctx, b, params)
	})
}

func (s *Server) W7IWebSrvRemoteSettingsSetWebSrvRemoteSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsSetWebSrvRemoteSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7IWebSrvRemoteSettingsSetWebSrvRemoteSettings(ctx, b, params)
	})
}

func (s *Server) W7IWebSrvRemoteSettingsGetWebSrvRemoteSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsGetWebSrvRemoteSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7IWebSrvRemoteSettingsGetWebSrvRemoteSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7IWebSrvRemoteSettingsGetWebSrvRemoteSettings", err)
	}
	return out, nil
}

func (s *Server) W7IWebSrvSettingsGetCertificateInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7IWebSrvSettingsGetCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7IWebSrvSettingsGetCertificateInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7IWebSrvSettingsGetCertificateInfo", err)
	}
	return out, nil
}

func (s *Server) W7IWebSrvSettingsSetCustomCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvSettingsSetCustomCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7IWebSrvSettingsSetCustomCertificate(ctx, b, params)
	})
}

func (s *Server) W7IWebSrvSettingsSetCustomPkgHttpFqdnGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvSettingsSetCustomPkgHttpFqdn, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7IWebSrvSettingsSetCustomPkgHttpFqdn(ctx, b, params)
	})
}

func (s *Server) W7KeyService2ExportDpeKeysGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7KeyService2ExportDpeKeys, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7KeyService2ExportDpeKeys(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7KeyService2ExportDpeKeys", err)
	}
	return out, nil
}

func (s *Server) W7KeyService2ImportDpeKeysGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7KeyService2ImportDpeKeys, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7KeyService2ImportDpeKeys(ctx, b, params)
	})
}

func (s *Server) W7KsnInternalVerifyNKsnSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7KsnInternalVerifyNKsnSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7KsnInternalVerifyNKsnSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7KsnInternalVerifyNKsnSettings", err)
	}
	return out, nil
}

func (s *Server) W7KsnInternalGetNKsnEulaGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7KsnInternalGetNKsnEula, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7KsnInternalGetNKsnEula(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7KsnInternalGetNKsnEula", err)
	}
	return out, nil
}

func (s *Server) W7KsnInternalGetNKsnEulasGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7KsnInternalGetNKsnEulas, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7KsnInternalGetNKsnEulas(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7KsnInternalGetNKsnEulas", err)
	}
	return out, nil
}

func (s *Server) W7KsnInternalSendKsnStatisticsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7KsnInternalSendKsnStatistics, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7KsnInternalSendKsnStatistics(ctx, b, params)
	})
}

func (s *Server) W7KsnInternalVerifyKpsnConfigLocGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7KsnInternalVerifyKpsnConfigLoc, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7KsnInternalVerifyKpsnConfigLoc(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7KsnInternalVerifyKpsnConfigLoc", err)
	}
	return out, nil
}

func (s *Server) W7MigrationDataExportGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7MigrationDataExport, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7MigrationDataExport(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MigrationDataExport", err)
	}
	return out, nil
}

func (s *Server) W7MigrationDataCancelExportGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7MigrationDataCancelExport, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7MigrationDataCancelExport(ctx, b, params)
	})
}

func (s *Server) W7MigrationDataImportGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7MigrationDataImport, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7MigrationDataImport(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MigrationDataImport", err)
	}
	return out, nil
}

func (s *Server) W7OAuth2UpdateClientsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2UpdateClients, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2UpdateClients(ctx, b, params)
	})
}

func (s *Server) W7OAuth2DeleteClientsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeleteClients, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2DeleteClients(ctx, b, params)
	})
}

func (s *Server) W7OAuth2GetNewClientsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7OAuth2GetNewClients, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7OAuth2GetNewClients(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7OAuth2GetNewClients", err)
	}
	return out, nil
}

func (s *Server) W7OAuth2ApproveNewClientsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2ApproveNewClients, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2ApproveNewClients(ctx, b, params)
	})
}

func (s *Server) W7OAuth2DeclineNewClientsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeclineNewClients, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2DeclineNewClients(ctx, b, params)
	})
}

func (s *Server) W7OAuth2GetClientsToRegistrationGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7OAuth2GetClientsToRegistration, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7OAuth2GetClientsToRegistration(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7OAuth2GetClientsToRegistration", err)
	}
	return out, nil
}

func (s *Server) W7OAuth2ConfirmClientsRegistrationGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2ConfirmClientsRegistration, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2ConfirmClientsRegistration(ctx, b, params)
	})
}

func (s *Server) W7OAuth2DeclineClientsRegistrationGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeclineClientsRegistration, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2DeclineClientsRegistration(ctx, b, params)
	})
}

func (s *Server) W7OAuth2UpdateResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2UpdateResServers, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2UpdateResServers(ctx, b, params)
	})
}

func (s *Server) W7OAuth2DeleteResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeleteResServers, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2DeleteResServers(ctx, b, params)
	})
}

func (s *Server) W7OAuth2GetNewResServersGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7OAuth2GetNewResServers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7OAuth2GetNewResServers(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7OAuth2GetNewResServers", err)
	}
	return out, nil
}

func (s *Server) W7OAuth2ApproveNewResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2ApproveNewResServers, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2ApproveNewResServers(ctx, b, params)
	})
}

func (s *Server) W7OAuth2DeclineNewResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeclineNewResServers, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2DeclineNewResServers(ctx, b, params)
	})
}

func (s *Server) W7OAuth2GetResServersToRegistrationGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7OAuth2GetResServersToRegistration, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7OAuth2GetResServersToRegistration(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7OAuth2GetResServersToRegistration", err)
	}
	return out, nil
}

func (s *Server) W7OAuth2ConfirmResServersRegistrationGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2ConfirmResServersRegistration, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2ConfirmResServersRegistration(ctx, b, params)
	})
}

func (s *Server) W7OAuth2DeclineResServersRegistrationGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeclineResServersRegistration, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7OAuth2DeclineResServersRegistration(ctx, b, params)
	})
}

func (s *Server) W7RetrFilesGetInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7RetrFilesGetInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7RetrFilesGetInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7RetrFilesGetInfo", err)
	}
	return out, nil
}

func (s *Server) W7RetrFilesGetInfoAsyncGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7RetrFilesGetInfoAsync, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7RetrFilesGetInfoAsync(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7RetrFilesGetInfoAsync", err)
	}
	return out, nil
}

func (s *Server) W7RetrFilesGetInfoAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7RetrFilesGetInfoAsync2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7RetrFilesGetInfoAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7RetrFilesGetInfoAsync2", err)
	}
	return out, nil
}

func (s *Server) W7RetrFilesAddConsoleRetrRequestGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7RetrFilesAddConsoleRetrRequest, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7RetrFilesAddConsoleRetrRequest(ctx, b, params)
	})
}

func (s *Server) W7ServerTransportSettingsIsFeatureActiveGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsIsFeatureActive, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7ServerTransportSettingsIsFeatureActive(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7ServerTransportSettingsIsFeatureActive", err)
	}
	return out, nil
}

func (s *Server) W7ServerTransportSettingsIsFeatureActiveExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsIsFeatureActiveEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7ServerTransportSettingsIsFeatureActiveEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7ServerTransportSettingsIsFeatureActiveEx", err)
	}
	return out, nil
}

func (s *Server) W7ServerTransportSettingsSetFeatureActiveGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetFeatureActive, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7ServerTransportSettingsSetFeatureActive(ctx, b, params)
	})
}

func (s *Server) W7ServerTransportSettingsSetFeatureActiveExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetFeatureActiveEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7ServerTransportSettingsSetFeatureActiveEx(ctx, b, params)
	})
}

func (s *Server) W7ServerTransportSettingsSetFeatureSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetFeatureSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7ServerTransportSettingsSetFeatureSettings(ctx, b, params)
	})
}

func (s *Server) W7ServerTransportSettingsSetFeatureSettingsExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetFeatureSettingsEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7ServerTransportSettingsSetFeatureSettingsEx(ctx, b, params)
	})
}

func (s *Server) W7ServerTransportSettingsGetFeatureSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetFeatureSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7ServerTransportSettingsGetFeatureSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7ServerTransportSettingsGetFeatureSettings", err)
	}
	return out, nil
}

func (s *Server) W7ServerTransportSettingsGetFeatureSettingsExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetFeatureSettingsEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7ServerTransportSettingsGetFeatureSettingsEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7ServerTransportSettingsGetFeatureSettingsEx", err)
	}
	return out, nil
}

func (s *Server) W7ServerTransportSettingsGetCustomSrvCertificateInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetCustomSrvCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7ServerTransportSettingsGetCustomSrvCertificateInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7ServerTransportSettingsGetCustomSrvCertificateInfo", err)
	}
	return out, nil
}

func (s *Server) W7ServerTransportSettingsGetCustomSrvCertificateInfoExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetCustomSrvCertificateInfoEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7ServerTransportSettingsGetCustomSrvCertificateInfoEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7ServerTransportSettingsGetCustomSrvCertificateInfoEx", err)
	}
	return out, nil
}

func (s *Server) W7ServerTransportSettingsSetCustomSrvCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetCustomSrvCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7ServerTransportSettingsSetCustomSrvCertificate(ctx, b, params)
	})
}

func (s *Server) W7ServerTransportSettingsSetCustomSrvCertificateExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetCustomSrvCertificateEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7ServerTransportSettingsSetCustomSrvCertificateEx(ctx, b, params)
	})
}

func (s *Server) W7ServerTransportSettingsCheckDefaultCertificateExistsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsCheckDefaultCertificateExists, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7ServerTransportSettingsCheckDefaultCertificateExists(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7ServerTransportSettingsCheckDefaultCertificateExists", err)
	}
	return out, nil
}

func (s *Server) W7ServerTransportSettingsSetOrCreateDefaultCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetOrCreateDefaultCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7ServerTransportSettingsSetOrCreateDefaultCertificate(ctx, b, params)
	})
}

func (s *Server) W7ServerTransportSettingsGetDefaultConnectionSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetDefaultConnectionSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7ServerTransportSettingsGetDefaultConnectionSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7ServerTransportSettingsGetDefaultConnectionSettings", err)
	}
	return out, nil
}

func (s *Server) W7ServerTransportSettingsGetCurrentConnectionSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetCurrentConnectionSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7ServerTransportSettingsGetCurrentConnectionSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7ServerTransportSettingsGetCurrentConnectionSettings", err)
	}
	return out, nil
}

func (s *Server) W7ServerTransportSettingsGetCurrentConnectionSettingsExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetCurrentConnectionSettingsEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.W7ServerTransportSettingsGetCurrentConnectionSettingsEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7ServerTransportSettingsGetCurrentConnectionSettingsEx", err)
	}
	return out, nil
}

func (s *Server) W7ServerTransportSettingsResetDefaultReserveCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsResetDefaultReserveCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7ServerTransportSettingsResetDefaultReserveCertificate(ctx, b, params)
	})
}

func (s *Server) W7ServerTransportSettingsResetCstmReserveCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsResetCstmReserveCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7ServerTransportSettingsResetCstmReserveCertificate(ctx, b, params)
	})
}

func (s *Server) W7ServerTransportSettingsResetCstmReserveCertificateExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsResetCstmReserveCertificateEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.W7ServerTransportSettingsResetCstmReserveCertificateEx(ctx, b, params)
	})
}

func (a *AppControl) W7AdSecManagerApproveDetectGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7AdSecManagerApproveDetect, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.W7AdSecManagerApproveDetect(ctx, b, params)
	})
}

func (a *AppControl) W7AdSecManagerDisproveDetectGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7AdSecManagerDisproveDetect, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.W7AdSecManagerDisproveDetect(ctx, b, params)
	})
}

func (a *AppControl) W7AppCtrlGetExeFileInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7AppCtrlApiGetExeFileInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7AppCtrlGetExeFileInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7AppCtrlGetExeFileInfo", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2CreateCategoryGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2CreateCategory, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2CreateCategory(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2CreateCategory", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2GetCategoryGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetCategory, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2GetCategory(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2GetCategory", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2GetCategoryByUUIDGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetCategoryByUUID, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2GetCategoryByUUID(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2GetCategoryByUUID", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2UpdateCategoryGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2UpdateCategory, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.W7FileCategorizer2UpdateCategory(ctx, b, params)
	})
}

func (a *AppControl) W7FileCategorizer2ForceCategoryUpdateGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2ForceCategoryUpdate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.W7FileCategorizer2ForceCategoryUpdate(ctx, b, params)
	})
}

func (a *AppControl) W7FileCategorizer2DoStaticAnalysisAsyncGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2DoStaticAnalysisAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.W7FileCategorizer2DoStaticAnalysisAsync(ctx, b, params)
	})
}

func (a *AppControl) W7FileCategorizer2DoStaticAnalysisAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2DoStaticAnalysisAsync2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2DoStaticAnalysisAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2DoStaticAnalysisAsync2", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2DoTestStaticAnalysisAsyncGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2DoTestStaticAnalysisAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.W7FileCategorizer2DoTestStaticAnalysisAsync(ctx, b, params)
	})
}

func (a *AppControl) W7FileCategorizer2DoTestStaticAnalysisAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2DoTestStaticAnalysisAsync2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2DoTestStaticAnalysisAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2DoTestStaticAnalysisAsync2", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2FinishStaticAnalysisGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2FinishStaticAnalysis, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.W7FileCategorizer2FinishStaticAnalysis(ctx, b, params)
	})
}

func (a *AppControl) W7FileCategorizer2GetSerializedCategoryBodyGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetSerializedCategoryBody, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2GetSerializedCategoryBody(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2GetSerializedCategoryBody", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2GetSerializedCategoryBody2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetSerializedCategoryBody2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2GetSerializedCategoryBody2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2GetSerializedCategoryBody2", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2GetFileMetadataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetFileMetadata, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2GetFileMetadata(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2GetFileMetadata", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2GetFilesMetadataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetFilesMetadata, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2GetFilesMetadata(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2GetFilesMetadata", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2GetFilesMetadataFromMSIGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetFilesMetadataFromMSI, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2GetFilesMetadataFromMSI(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2GetFilesMetadataFromMSI", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2CancelFileMetadataOperationsGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2CancelFileMetadataOperations, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.W7FileCategorizer2CancelFileMetadataOperations(ctx, b, params)
	})
}

func (a *AppControl) W7FileCategorizer2AddExpressionsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2AddExpressions, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2AddExpressions(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2AddExpressions", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2UpdateExpressionsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2UpdateExpressions, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2UpdateExpressions(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2UpdateExpressions", err)
	}
	return out, nil
}

func (a *AppControl) W7FileCategorizer2DeleteExpressionGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2DeleteExpression, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.W7FileCategorizer2DeleteExpression(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7FileCategorizer2DeleteExpression", err)
	}
	return out, nil
}

func (m *Mobile) W7IOsMdmCertOpenCanInstallCertificateGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7IOsMdmCertOpenApiCanInstallCertificate, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7IOsMdmCertOpenCanInstallCertificate(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7IOsMdmCertOpenCanInstallCertificate", err)
	}
	return out, nil
}

func (m *Mobile) W7IOsMdmCertOpenGenerateReserveServerCertificateGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7IOsMdmCertOpenApiGenerateReserveServerCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7IOsMdmCertOpenGenerateReserveServerCertificate(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7IOsMdmCertOpenGenerateReserveServerCertificate", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlSetCertificateAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiSetCertificateAsync2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlSetCertificateAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlSetCertificateAsync2", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlCancelSetCertificate2Generic(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiCancelSetCertificate2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7MdmCertCtrlCancelSetCertificate2(ctx, b, params)
	})
}

func (m *Mobile) W7MdmCertCtrlGeneratePackageAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGeneratePackageAsync2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlGeneratePackageAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlGeneratePackageAsync2", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlCancelGeneratePackage2Generic(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiCancelGeneratePackage2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7MdmCertCtrlCancelGeneratePackage2(ctx, b, params)
	})
}

func (m *Mobile) W7MdmCertCtrlRenewCertificateGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiRenewCertificate, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7MdmCertCtrlRenewCertificate(ctx, b, params)
	})
}

func (m *Mobile) W7MdmCertCtrlSetCertificateTagGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiSetCertificateTag, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlSetCertificateTag(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlSetCertificateTag", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlGetRestoreDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetRestoreData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlGetRestoreData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlGetRestoreData", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlDeleteCertificatesGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiDeleteCertificates, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7MdmCertCtrlDeleteCertificates(ctx, b, params)
	})
}

func (m *Mobile) W7MdmCertCtrlGetCertificatePublicGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetCertificatePublic, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlGetCertificatePublic(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlGetCertificatePublic", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlCheckPkiAccountGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiCheckPkiAccount, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlCheckPkiAccount(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlCheckPkiAccount", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlGetPkiTemplatesGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetPkiTemplates, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlGetPkiTemplates(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlGetPkiTemplates", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlGetPkiTemplatesByEKUGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetPkiTemplatesByEKU, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlGetPkiTemplatesByEKU(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlGetPkiTemplatesByEKU", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlUpdateIssuanceSettingsGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiUpdateIssuanceSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7MdmCertCtrlUpdateIssuanceSettings(ctx, b, params)
	})
}

func (m *Mobile) W7MdmCertCtrlGetIssuanceSettingsByTypeGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetIssuanceSettingsByType, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlGetIssuanceSettingsByType(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlGetIssuanceSettingsByType", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlGetPackagesByPackageProductGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetPackagesByPackageProduct, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlGetPackagesByPackageProduct(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlGetPackagesByPackageProduct", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlCheckMailNotificationSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiCheckMailNotificationSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlCheckMailNotificationSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlCheckMailNotificationSettings", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlGetPkiAgentSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetPkiAgentSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7MdmCertCtrlGetPkiAgentSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7MdmCertCtrlGetPkiAgentSettings", err)
	}
	return out, nil
}

func (m *Mobile) W7MdmCertCtrlSetPkiAgentSettingsGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiSetPkiAgentSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7MdmCertCtrlSetPkiAgentSettings(ctx, b, params)
	})
}

func (m *Mobile) W7UserDevicesUpdateDeviceGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiUpdateDevice, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7UserDevicesUpdateDevice(ctx, b, params)
	})
}

func (m *Mobile) W7UserDevicesGetDeviceGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetDevice, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetDevice(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetDevice", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetLatestDeviceActivityDateGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetLatestDeviceActivityDate, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetLatestDeviceActivityDate(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetLatestDeviceActivityDate", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGlueDevicesGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiGlueDevices, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7UserDevicesGlueDevices(ctx, b, params)
	})
}

func (m *Mobile) W7UserDevicesCreateEnrollmentPackageGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiCreateEnrollmentPackage, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesCreateEnrollmentPackage(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesCreateEnrollmentPackage", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetEnrollmentPackagesGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackages, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetEnrollmentPackages(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetEnrollmentPackages", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetEnrollmentPackagesExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackagesEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetEnrollmentPackagesEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetEnrollmentPackagesEx", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetEnrollmentPackageGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackage, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetEnrollmentPackage(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetEnrollmentPackage", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetEnrollmentPackageExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackageEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetEnrollmentPackageEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetEnrollmentPackageEx", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesDeleteEnrollmentPackageGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiDeleteEnrollmentPackage, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7UserDevicesDeleteEnrollmentPackage(ctx, b, params)
	})
}

func (m *Mobile) W7UserDevicesGetEnrollmentPackageFileInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackageFileInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetEnrollmentPackageFileInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetEnrollmentPackageFileInfo", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetEnrollmentPackageFileDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackageFileData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetEnrollmentPackageFileData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetEnrollmentPackageFileData", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesPostCommandGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiPostCommand, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7UserDevicesPostCommand(ctx, b, params)
	})
}

func (m *Mobile) W7UserDevicesPostCommand2Generic(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiPostCommand2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7UserDevicesPostCommand2(ctx, b, params)
	})
}

func (m *Mobile) W7UserDevicesRecallCommandGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiRecallCommand, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesRecallCommand(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesRecallCommand", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetCommandsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetCommands, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetCommands(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetCommands", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetCommandsAllGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetCommandsAll, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetCommandsAll(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetCommandsAll", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesDeleteCommandGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiDeleteCommand, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesDeleteCommand(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesDeleteCommand", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetDecipheredCommandListGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetDecipheredCommandList, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetDecipheredCommandList(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetDecipheredCommandList", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGenerateQRCodeGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGenerateQRCode, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGenerateQRCode(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGenerateQRCode", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetJournalRecordsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetJournalRecords, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetJournalRecords(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetJournalRecords", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetSyncInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetSyncInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetSyncInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetSyncInfo", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetMobileAgentSettingStorageDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetMobileAgentSettingStorageData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetMobileAgentSettingStorageData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetMobileAgentSettingStorageData", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesCreateEnrollmentPackage2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiCreateEnrollmentPackage2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesCreateEnrollmentPackage2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesCreateEnrollmentPackage2", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesCreateEnrollmentPackage2ExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiCreateEnrollmentPackage2Ex, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesCreateEnrollmentPackage2Ex(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesCreateEnrollmentPackage2Ex", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesCreateEnrollmentPackagesGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiCreateEnrollmentPackages, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesCreateEnrollmentPackages(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesCreateEnrollmentPackages", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesCreateEnrollmentPackagesMultiGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiCreateEnrollmentPackagesMulti, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesCreateEnrollmentPackagesMulti(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesCreateEnrollmentPackagesMulti", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetDevicesExtraDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetDevicesExtraData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetDevicesExtraData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetDevicesExtraData", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesSetSafeBrowserAutoinstallFlagGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiSetSafeBrowserAutoinstallFlag, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7UserDevicesSetSafeBrowserAutoinstallFlag(ctx, b, params)
	})
}

func (m *Mobile) W7UserDevicesSspLoginAllowedGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiSspLoginAllowed, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7UserDevicesSspLoginAllowed(ctx, b, params)
	})
}

func (m *Mobile) W7UserDevicesGenerateQRCodeMultiGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGenerateQRCodeMulti, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGenerateQRCodeMulti(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGenerateQRCodeMulti", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetJournalRecords2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetJournalRecords2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetJournalRecords2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetJournalRecords2", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetJournalCommandResultGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetJournalCommandResult, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetJournalCommandResult(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetJournalCommandResult", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesSaveEulaAndAcceptGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiSaveEulaAndAccept, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.W7UserDevicesSaveEulaAndAccept(ctx, b, params)
	})
}

func (m *Mobile) W7UserDevicesIsEulaAcceptedGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiIsEulaAccepted, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesIsEulaAccepted(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesIsEulaAccepted", err)
	}
	return out, nil
}

func (m *Mobile) W7UserDevicesGetHostsUmdmInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetHostsUmdmInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.W7UserDevicesGetHostsUmdmInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete W7UserDevicesGetHostsUmdmInfo", err)
	}
	return out, nil
}
