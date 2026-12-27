package kscapiadapter

import (
	"context"
	"encoding/json/jsontext"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (s *Server) AdfsSsoGetSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7AdfsSsoGetSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.AdfsSsoGetSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete AdfsSsoGetSettings", err)
	}
	return out, nil
}

func (s *Server) AdfsSsoGetJwksGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7AdfsSsoGetJwks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.AdfsSsoGetJwks(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete AdfsSsoGetJwks", err)
	}
	return out, nil
}

func (s *Server) AdfsSsoSetSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7AdfsSsoSetSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.AdfsSsoSetSettings(ctx, b, params)
	})
}

func (s *Server) AdfsSsoSetAdfsEnabledGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7AdfsSsoSetAdfsEnabled, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.AdfsSsoSetAdfsEnabled(ctx, b, params)
	})
}

func (s *Server) AdfsSsoGetAdfsEnabledGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7AdfsSsoGetAdfsEnabled, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.AdfsSsoGetAdfsEnabled(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete AdfsSsoGetAdfsEnabled", err)
	}
	return out, nil
}

func (s *Server) AdfsSsoCreateNonceAndStateForUserSessionGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7AdfsSsoCreateNonceAndStateForUserSession, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.AdfsSsoCreateNonceAndStateForUserSession(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete AdfsSsoCreateNonceAndStateForUserSession", err)
	}
	return out, nil
}

func (s *Server) AdmServerSettingsChangeSharedFolderGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7AdmServerSettingsChangeSharedFolder, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.AdmServerSettingsChangeSharedFolder(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete AdmServerSettingsChangeSharedFolder", err)
	}
	return out, nil
}

func (m *Mobile) CertPoolCtrlGetCertificateInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7CertPoolCtrlGetCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.CertPoolCtrlGetCertificateInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete CertPoolCtrlGetCertificateInfo", err)
	}
	return out, nil
}

func (m *Mobile) CertPoolCtrlSetCertificateGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7CertPoolCtrlSetCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.CertPoolCtrlSetCertificate(ctx, b, params)
	})
}

func (m *Mobile) CertPoolCtrl2GetCertificateInfoDetailsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7CertPoolCtrl2GetCertificateInfoDetails, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.CertPoolCtrl2GetCertificateInfoDetails(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete CertPoolCtrl2GetCertificateInfoDetails", err)
	}
	return out, nil
}

func (s *Server) DatabaseInfoCheckBackupPathGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7DatabaseInfoCheckBackupPath, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.DatabaseInfoCheckBackupPath(ctx, b, params)
	})
}

func (s *Server) DatabaseInfoCheckBackupPath2Generic(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7DatabaseInfoCheckBackupPath2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.DatabaseInfoCheckBackupPath2(ctx, b, params)
	})
}

func (s *Server) DatabaseInfoCheckBackupCloudPathGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7DatabaseInfoCheckBackupCloudPath, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.DatabaseInfoCheckBackupCloudPath(ctx, b, params)
	})
}

func (s *Server) DatabaseInfoCheckBackupCloudPath2Generic(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7DatabaseInfoCheckBackupCloudPath2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.DatabaseInfoCheckBackupCloudPath2(ctx, b, params)
	})
}

func (s *Server) EntraIdSsoGetJwksGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7EntraIdSsoGetJwks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.EntraIdSsoGetJwks(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete EntraIdSsoGetJwks", err)
	}
	return out, nil
}

func (s *Server) EntraIdSsoSetSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7EntraIdSsoSetSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.EntraIdSsoSetSettings(ctx, b, params)
	})
}

func (s *Server) EntraIdSsoSetEntraIdEnabledGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7EntraIdSsoSetEntraIdEnabled, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.EntraIdSsoSetEntraIdEnabled(ctx, b, params)
	})
}

func (s *Server) EntraIdSsoCreateNonceAndStateForUserSessionGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7EntraIdSsoCreateNonceAndStateForUserSession, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.EntraIdSsoCreateNonceAndStateForUserSession(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete EntraIdSsoCreateNonceAndStateForUserSession", err)
	}
	return out, nil
}

func (s *Server) EntraIdSsoValidateSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7EntraIdSsoValidateSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.EntraIdSsoValidateSettings(ctx, b, params)
	})
}

func (s *Server) EntraIdSsoStartScanAsyncGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7EntraIdSsoStartScanAsync, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.EntraIdSsoStartScanAsync(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete EntraIdSsoStartScanAsync", err)
	}
	return out, nil
}

func (s *Server) EntraIdSsoSetScanningScheduleGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7EntraIdSsoSetScanningSchedule, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.EntraIdSsoSetScanningSchedule(ctx, b, params)
	})
}

func (s *Server) EntraIdSsoGetScanningScheduleGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7EntraIdSsoGetScanningSchedule, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.EntraIdSsoGetScanningSchedule(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete EntraIdSsoGetScanningSchedule", err)
	}
	return out, nil
}

func (s *Server) EntraIdSsoSetScanningEnabledFlagGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7EntraIdSsoSetScanningEnabledFlag, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.EntraIdSsoSetScanningEnabledFlag(ctx, b, params)
	})
}

func (s *Server) GcmGetGcmServerSettingsExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7GcmGetGcmServerSettingsEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GcmGetGcmServerSettingsEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GcmGetGcmServerSettingsEx", err)
	}
	return out, nil
}

func (s *Server) GcmUpdateGcmServerSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7GcmUpdateGcmServerSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GcmUpdateGcmServerSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GcmUpdateGcmServerSettings", err)
	}
	return out, nil
}

func (s *Server) GcmUpdateGcmServerSettingsExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7GcmUpdateGcmServerSettingsEx, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GcmUpdateGcmServerSettingsEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GcmUpdateGcmServerSettingsEx", err)
	}
	return out, nil
}

func (s *Server) GcmDeleteGcmServerSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7GcmDeleteGcmServerSettings, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.GcmDeleteGcmServerSettings(ctx, b, params)
	})
}

func (s *Server) GcmSetGcmPropagation2VSGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7GcmSetGcmPropagation2VS, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.GcmSetGcmPropagation2VS(ctx, b, params)
	})
}

func (s *Server) GcmCheckIfGcmServerSettingsShouldBeSetGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7GcmCheckIfGcmServerSettingsShouldBeSet, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GcmCheckIfGcmServerSettingsShouldBeSet(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GcmCheckIfGcmServerSettingsShouldBeSet", err)
	}
	return out, nil
}

func (s *Server) IWebSrvRemoteSettingsGetCertificateInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsGetCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.IWebSrvRemoteSettingsGetCertificateInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete IWebSrvRemoteSettingsGetCertificateInfo", err)
	}
	return out, nil
}

func (s *Server) IWebSrvRemoteSettingsSetCustomCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsSetCustomCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvRemoteSettingsSetCustomCertificate(ctx, b, params)
	})
}

func (s *Server) IWebSrvRemoteSettingsGetCustomPkgHttpFqdnGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsGetCustomPkgHttpFqdn, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.IWebSrvRemoteSettingsGetCustomPkgHttpFqdn(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete IWebSrvRemoteSettingsGetCustomPkgHttpFqdn", err)
	}
	return out, nil
}

func (s *Server) IWebSrvRemoteSettingsSetCustomPkgHttpFqdnGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsSetCustomPkgHttpFqdn, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvRemoteSettingsSetCustomPkgHttpFqdn(ctx, b, params)
	})
}

func (s *Server) IWebSrvRemoteSettingsIsHostWebServerGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsIsHostWebServer, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.IWebSrvRemoteSettingsIsHostWebServer(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete IWebSrvRemoteSettingsIsHostWebServer", err)
	}
	return out, nil
}

func (s *Server) IWebSrvRemoteSettingsSetRemoteWebServerHostsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsSetRemoteWebServerHosts, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvRemoteSettingsSetRemoteWebServerHosts(ctx, b, params)
	})
}

func (s *Server) IWebSrvRemoteSettingsSetWebSrvRemoteSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsSetWebSrvRemoteSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvRemoteSettingsSetWebSrvRemoteSettings(ctx, b, params)
	})
}

func (s *Server) IWebSrvRemoteSettingsGetWebSrvRemoteSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7IWebSrvRemoteSettingsGetWebSrvRemoteSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.IWebSrvRemoteSettingsGetWebSrvRemoteSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete IWebSrvRemoteSettingsGetWebSrvRemoteSettings", err)
	}
	return out, nil
}

func (s *Server) IWebSrvSettingsGetCertificateInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7IWebSrvSettingsGetCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.IWebSrvSettingsGetCertificateInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete IWebSrvSettingsGetCertificateInfo", err)
	}
	return out, nil
}

func (s *Server) IWebSrvSettingsSetCustomCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvSettingsSetCustomCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvSettingsSetCustomCertificate(ctx, b, params)
	})
}

func (s *Server) IWebSrvSettingsSetCustomPkgHttpFqdnGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7IWebSrvSettingsSetCustomPkgHttpFqdn, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvSettingsSetCustomPkgHttpFqdn(ctx, b, params)
	})
}

func (s *Server) KeyService2ExportDpeKeysGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7KeyService2ExportDpeKeys, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.KeyService2ExportDpeKeys(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete KeyService2ExportDpeKeys", err)
	}
	return out, nil
}

func (s *Server) KeyService2ImportDpeKeysGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7KeyService2ImportDpeKeys, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.KeyService2ImportDpeKeys(ctx, b, params)
	})
}

func (s *Server) KsnInternalVerifyNKsnSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7KsnInternalVerifyNKsnSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.KsnInternalVerifyNKsnSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete KsnInternalVerifyNKsnSettings", err)
	}
	return out, nil
}

func (s *Server) KsnInternalGetNKsnEulaGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7KsnInternalGetNKsnEula, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.KsnInternalGetNKsnEula(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete KsnInternalGetNKsnEula", err)
	}
	return out, nil
}

func (s *Server) KsnInternalGetNKsnEulasGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7KsnInternalGetNKsnEulas, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.KsnInternalGetNKsnEulas(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete KsnInternalGetNKsnEulas", err)
	}
	return out, nil
}

func (s *Server) KsnInternalSendKsnStatisticsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7KsnInternalSendKsnStatistics, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.KsnInternalSendKsnStatistics(ctx, b, params)
	})
}

func (s *Server) KsnInternalVerifyKpsnConfigLocGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7KsnInternalVerifyKpsnConfigLoc, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.KsnInternalVerifyKpsnConfigLoc(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete KsnInternalVerifyKpsnConfigLoc", err)
	}
	return out, nil
}

func (s *Server) MigrationDataExportGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7MigrationDataExport, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.MigrationDataExport(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MigrationDataExport", err)
	}
	return out, nil
}

func (s *Server) MigrationDataCancelExportGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7MigrationDataCancelExport, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.MigrationDataCancelExport(ctx, b, params)
	})
}

func (s *Server) MigrationDataImportGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7MigrationDataImport, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.MigrationDataImport(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MigrationDataImport", err)
	}
	return out, nil
}

func (s *Server) OAuth2UpdateClientsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2UpdateClients, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2UpdateClients(ctx, b, params)
	})
}

func (s *Server) OAuth2DeleteClientsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeleteClients, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeleteClients(ctx, b, params)
	})
}

func (s *Server) OAuth2GetNewClientsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7OAuth2GetNewClients, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.OAuth2GetNewClients(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete OAuth2GetNewClients", err)
	}
	return out, nil
}

func (s *Server) OAuth2ApproveNewClientsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2ApproveNewClients, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2ApproveNewClients(ctx, b, params)
	})
}

func (s *Server) OAuth2DeclineNewClientsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeclineNewClients, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeclineNewClients(ctx, b, params)
	})
}

func (s *Server) OAuth2GetClientsToRegistrationGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7OAuth2GetClientsToRegistration, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.OAuth2GetClientsToRegistration(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete OAuth2GetClientsToRegistration", err)
	}
	return out, nil
}

func (s *Server) OAuth2ConfirmClientsRegistrationGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2ConfirmClientsRegistration, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2ConfirmClientsRegistration(ctx, b, params)
	})
}

func (s *Server) OAuth2DeclineClientsRegistrationGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeclineClientsRegistration, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeclineClientsRegistration(ctx, b, params)
	})
}

func (s *Server) OAuth2UpdateResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2UpdateResServers, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2UpdateResServers(ctx, b, params)
	})
}

func (s *Server) OAuth2DeleteResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeleteResServers, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeleteResServers(ctx, b, params)
	})
}

func (s *Server) OAuth2GetNewResServersGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7OAuth2GetNewResServers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.OAuth2GetNewResServers(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete OAuth2GetNewResServers", err)
	}
	return out, nil
}

func (s *Server) OAuth2ApproveNewResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2ApproveNewResServers, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2ApproveNewResServers(ctx, b, params)
	})
}

func (s *Server) OAuth2DeclineNewResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeclineNewResServers, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeclineNewResServers(ctx, b, params)
	})
}

func (s *Server) OAuth2GetResServersToRegistrationGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7OAuth2GetResServersToRegistration, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.OAuth2GetResServersToRegistration(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete OAuth2GetResServersToRegistration", err)
	}
	return out, nil
}

func (s *Server) OAuth2ConfirmResServersRegistrationGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2ConfirmResServersRegistration, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2ConfirmResServersRegistration(ctx, b, params)
	})
}

func (s *Server) OAuth2DeclineResServersRegistrationGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7OAuth2DeclineResServersRegistration, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeclineResServersRegistration(ctx, b, params)
	})
}

func (s *Server) RetrFilesGetInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7RetrFilesGetInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.RetrFilesGetInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete RetrFilesGetInfo", err)
	}
	return out, nil
}

func (s *Server) RetrFilesGetInfoAsyncGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7RetrFilesGetInfoAsync, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.RetrFilesGetInfoAsync(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete RetrFilesGetInfoAsync", err)
	}
	return out, nil
}

func (s *Server) RetrFilesGetInfoAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7RetrFilesGetInfoAsync2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.RetrFilesGetInfoAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete RetrFilesGetInfoAsync2", err)
	}
	return out, nil
}

func (s *Server) RetrFilesAddConsoleRetrRequestGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7RetrFilesAddConsoleRetrRequest, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.RetrFilesAddConsoleRetrRequest(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsIsFeatureActiveGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsIsFeatureActive, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.ServerTransportSettingsIsFeatureActive(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ServerTransportSettingsIsFeatureActive", err)
	}
	return out, nil
}

func (s *Server) ServerTransportSettingsIsFeatureActiveExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsIsFeatureActiveEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.ServerTransportSettingsIsFeatureActiveEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ServerTransportSettingsIsFeatureActiveEx", err)
	}
	return out, nil
}

func (s *Server) ServerTransportSettingsSetFeatureActiveGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetFeatureActive, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetFeatureActive(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsSetFeatureActiveExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetFeatureActiveEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetFeatureActiveEx(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsSetFeatureSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetFeatureSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetFeatureSettings(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsSetFeatureSettingsExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetFeatureSettingsEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetFeatureSettingsEx(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsGetFeatureSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetFeatureSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.ServerTransportSettingsGetFeatureSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ServerTransportSettingsGetFeatureSettings", err)
	}
	return out, nil
}

func (s *Server) ServerTransportSettingsGetFeatureSettingsExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetFeatureSettingsEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.ServerTransportSettingsGetFeatureSettingsEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ServerTransportSettingsGetFeatureSettingsEx", err)
	}
	return out, nil
}

func (s *Server) ServerTransportSettingsGetCustomSrvCertificateInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetCustomSrvCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.ServerTransportSettingsGetCustomSrvCertificateInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ServerTransportSettingsGetCustomSrvCertificateInfo", err)
	}
	return out, nil
}

func (s *Server) ServerTransportSettingsGetCustomSrvCertificateInfoExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetCustomSrvCertificateInfoEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.ServerTransportSettingsGetCustomSrvCertificateInfoEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ServerTransportSettingsGetCustomSrvCertificateInfoEx", err)
	}
	return out, nil
}

func (s *Server) ServerTransportSettingsSetCustomSrvCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetCustomSrvCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetCustomSrvCertificate(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsSetCustomSrvCertificateExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetCustomSrvCertificateEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetCustomSrvCertificateEx(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsCheckDefaultCertificateExistsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsCheckDefaultCertificateExists, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.ServerTransportSettingsCheckDefaultCertificateExists(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ServerTransportSettingsCheckDefaultCertificateExists", err)
	}
	return out, nil
}

func (s *Server) ServerTransportSettingsSetOrCreateDefaultCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsSetOrCreateDefaultCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetOrCreateDefaultCertificate(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsGetDefaultConnectionSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetDefaultConnectionSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.ServerTransportSettingsGetDefaultConnectionSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ServerTransportSettingsGetDefaultConnectionSettings", err)
	}
	return out, nil
}

func (s *Server) ServerTransportSettingsGetCurrentConnectionSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetCurrentConnectionSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.ServerTransportSettingsGetCurrentConnectionSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ServerTransportSettingsGetCurrentConnectionSettings", err)
	}
	return out, nil
}

func (s *Server) ServerTransportSettingsGetCurrentConnectionSettingsExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpW7ServerTransportSettingsGetCurrentConnectionSettingsEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.ServerTransportSettingsGetCurrentConnectionSettingsEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete ServerTransportSettingsGetCurrentConnectionSettingsEx", err)
	}
	return out, nil
}

func (s *Server) ServerTransportSettingsResetDefaultReserveCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsResetDefaultReserveCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsResetDefaultReserveCertificate(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsResetCstmReserveCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsResetCstmReserveCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsResetCstmReserveCertificate(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsResetCstmReserveCertificateExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpW7ServerTransportSettingsResetCstmReserveCertificateEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsResetCstmReserveCertificateEx(ctx, b, params)
	})
}

func (a *AppControl) AdSecManagerApproveDetectGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7AdSecManagerApproveDetect, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AdSecManagerApproveDetect(ctx, b, params)
	})
}

func (a *AppControl) AdSecManagerDisproveDetectGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7AdSecManagerDisproveDetect, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.AdSecManagerDisproveDetect(ctx, b, params)
	})
}

func (a *AppControl) AppCtrlGetExeFileInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7AppCtrlApiGetExeFileInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.AppCtrlGetExeFileInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete AppCtrlGetExeFileInfo", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2CreateCategoryGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2CreateCategory, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2CreateCategory(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2CreateCategory", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetCategoryGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetCategory, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetCategory(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetCategory", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetCategoryByUUIDGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetCategoryByUUID, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetCategoryByUUID(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetCategoryByUUID", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2UpdateCategoryGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2UpdateCategory, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2UpdateCategory(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2ForceCategoryUpdateGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2ForceCategoryUpdate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2ForceCategoryUpdate(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2DoStaticAnalysisAsyncGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2DoStaticAnalysisAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2DoStaticAnalysisAsync(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2DoStaticAnalysisAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2DoStaticAnalysisAsync2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2DoStaticAnalysisAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2DoStaticAnalysisAsync2", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2DoTestStaticAnalysisAsyncGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2DoTestStaticAnalysisAsync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2DoTestStaticAnalysisAsync(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2DoTestStaticAnalysisAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2DoTestStaticAnalysisAsync2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2DoTestStaticAnalysisAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2DoTestStaticAnalysisAsync2", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2FinishStaticAnalysisGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2FinishStaticAnalysis, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2FinishStaticAnalysis(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2GetSerializedCategoryBodyGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetSerializedCategoryBody, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetSerializedCategoryBody(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetSerializedCategoryBody", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetSerializedCategoryBody2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetSerializedCategoryBody2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetSerializedCategoryBody2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetSerializedCategoryBody2", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetFileMetadataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetFileMetadata, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetFileMetadata(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetFileMetadata", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetFilesMetadataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetFilesMetadata, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetFilesMetadata(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetFilesMetadata", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2GetFilesMetadataFromMSIGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2GetFilesMetadataFromMSI, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2GetFilesMetadataFromMSI(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2GetFilesMetadataFromMSI", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2CancelFileMetadataOperationsGeneric(ctx context.Context, params map[string]any) error {
	return a.client.runExtOp(ctx, OpW7FileCategorizer2CancelFileMetadataOperations, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.FileCategorizer2CancelFileMetadataOperations(ctx, b, params)
	})
}

func (a *AppControl) FileCategorizer2AddExpressionsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2AddExpressions, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2AddExpressions(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2AddExpressions", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2UpdateExpressionsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2UpdateExpressions, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2UpdateExpressions(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2UpdateExpressions", err)
	}
	return out, nil
}

func (a *AppControl) FileCategorizer2DeleteExpressionGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpW7FileCategorizer2DeleteExpression, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.FileCategorizer2DeleteExpression(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete FileCategorizer2DeleteExpression", err)
	}
	return out, nil
}

func (m *Mobile) IOsMdmCertOpenCanInstallCertificateGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7IOsMdmCertOpenApiCanInstallCertificate, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.IOsMdmCertOpenCanInstallCertificate(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete IOsMdmCertOpenCanInstallCertificate", err)
	}
	return out, nil
}

func (m *Mobile) IOsMdmCertOpenGenerateReserveServerCertificateGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7IOsMdmCertOpenApiGenerateReserveServerCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.IOsMdmCertOpenGenerateReserveServerCertificate(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete IOsMdmCertOpenGenerateReserveServerCertificate", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlSetCertificateAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiSetCertificateAsync2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlSetCertificateAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlSetCertificateAsync2", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlCancelSetCertificate2Generic(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiCancelSetCertificate2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlCancelSetCertificate2(ctx, b, params)
	})
}

func (m *Mobile) MdmCertCtrlGeneratePackageAsync2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGeneratePackageAsync2, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGeneratePackageAsync2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGeneratePackageAsync2", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlCancelGeneratePackage2Generic(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiCancelGeneratePackage2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlCancelGeneratePackage2(ctx, b, params)
	})
}

func (m *Mobile) MdmCertCtrlRenewCertificateGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiRenewCertificate, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlRenewCertificate(ctx, b, params)
	})
}

func (m *Mobile) MdmCertCtrlSetCertificateTagGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiSetCertificateTag, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlSetCertificateTag(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlSetCertificateTag", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlGetRestoreDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetRestoreData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetRestoreData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetRestoreData", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlDeleteCertificatesGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiDeleteCertificates, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlDeleteCertificates(ctx, b, params)
	})
}

func (m *Mobile) MdmCertCtrlGetCertificatePublicGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetCertificatePublic, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetCertificatePublic(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetCertificatePublic", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlCheckPkiAccountGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiCheckPkiAccount, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlCheckPkiAccount(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlCheckPkiAccount", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlGetPkiTemplatesGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetPkiTemplates, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetPkiTemplates(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetPkiTemplates", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlGetPkiTemplatesByEKUGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetPkiTemplatesByEKU, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetPkiTemplatesByEKU(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetPkiTemplatesByEKU", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlUpdateIssuanceSettingsGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiUpdateIssuanceSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlUpdateIssuanceSettings(ctx, b, params)
	})
}

func (m *Mobile) MdmCertCtrlGetIssuanceSettingsByTypeGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetIssuanceSettingsByType, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetIssuanceSettingsByType(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetIssuanceSettingsByType", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlGetPackagesByPackageProductGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetPackagesByPackageProduct, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetPackagesByPackageProduct(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetPackagesByPackageProduct", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlCheckMailNotificationSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiCheckMailNotificationSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlCheckMailNotificationSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlCheckMailNotificationSettings", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlGetPkiAgentSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7MdmCertCtrlApiGetPkiAgentSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.MdmCertCtrlGetPkiAgentSettings(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete MdmCertCtrlGetPkiAgentSettings", err)
	}
	return out, nil
}

func (m *Mobile) MdmCertCtrlSetPkiAgentSettingsGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7MdmCertCtrlApiSetPkiAgentSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.MdmCertCtrlSetPkiAgentSettings(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesUpdateDeviceGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiUpdateDevice, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesUpdateDevice(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesGetDeviceGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetDevice, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetDevice(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetDevice", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetLatestDeviceActivityDateGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetLatestDeviceActivityDate, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetLatestDeviceActivityDate(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetLatestDeviceActivityDate", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGlueDevicesGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiGlueDevices, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesGlueDevices(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesCreateEnrollmentPackageGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiCreateEnrollmentPackage, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesCreateEnrollmentPackage(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesCreateEnrollmentPackage", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetEnrollmentPackagesGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackages, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackages(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackages", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetEnrollmentPackagesExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackagesEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackagesEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackagesEx", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetEnrollmentPackageGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackage, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackage(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackage", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetEnrollmentPackageExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackageEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackageEx(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackageEx", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesDeleteEnrollmentPackageGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiDeleteEnrollmentPackage, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesDeleteEnrollmentPackage(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesGetEnrollmentPackageFileInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackageFileInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackageFileInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackageFileInfo", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetEnrollmentPackageFileDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetEnrollmentPackageFileData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetEnrollmentPackageFileData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetEnrollmentPackageFileData", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesPostCommandGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiPostCommand, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesPostCommand(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesPostCommand2Generic(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiPostCommand2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesPostCommand2(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesRecallCommandGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiRecallCommand, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesRecallCommand(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesRecallCommand", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetCommandsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetCommands, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetCommands(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetCommands", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetCommandsAllGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetCommandsAll, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetCommandsAll(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetCommandsAll", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesDeleteCommandGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiDeleteCommand, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesDeleteCommand(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesDeleteCommand", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetDecipheredCommandListGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetDecipheredCommandList, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetDecipheredCommandList(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetDecipheredCommandList", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGenerateQRCodeGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGenerateQRCode, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGenerateQRCode(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGenerateQRCode", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetJournalRecordsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetJournalRecords, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetJournalRecords(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetJournalRecords", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetSyncInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetSyncInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetSyncInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetSyncInfo", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetMobileAgentSettingStorageDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetMobileAgentSettingStorageData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetMobileAgentSettingStorageData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetMobileAgentSettingStorageData", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesCreateEnrollmentPackage2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiCreateEnrollmentPackage2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesCreateEnrollmentPackage2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesCreateEnrollmentPackage2", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesCreateEnrollmentPackage2ExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiCreateEnrollmentPackage2Ex, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesCreateEnrollmentPackage2Ex(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesCreateEnrollmentPackage2Ex", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesCreateEnrollmentPackagesGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiCreateEnrollmentPackages, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesCreateEnrollmentPackages(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesCreateEnrollmentPackages", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesCreateEnrollmentPackagesMultiGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiCreateEnrollmentPackagesMulti, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesCreateEnrollmentPackagesMulti(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesCreateEnrollmentPackagesMulti", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetDevicesExtraDataGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetDevicesExtraData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetDevicesExtraData(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetDevicesExtraData", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesSetSafeBrowserAutoinstallFlagGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiSetSafeBrowserAutoinstallFlag, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesSetSafeBrowserAutoinstallFlag(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesSspLoginAllowedGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiSspLoginAllowed, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesSspLoginAllowed(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesGenerateQRCodeMultiGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGenerateQRCodeMulti, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGenerateQRCodeMulti(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGenerateQRCodeMulti", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetJournalRecords2Generic(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetJournalRecords2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetJournalRecords2(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetJournalRecords2", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetJournalCommandResultGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetJournalCommandResult, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetJournalCommandResult(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetJournalCommandResult", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesSaveEulaAndAcceptGeneric(ctx context.Context, params map[string]any) error {
	return m.client.runExtOp(ctx, OpW7UserDevicesApiSaveEulaAndAccept, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.UserDevicesSaveEulaAndAccept(ctx, b, params)
	})
}

func (m *Mobile) UserDevicesIsEulaAcceptedGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiIsEulaAccepted, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesIsEulaAccepted(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesIsEulaAccepted", err)
	}
	return out, nil
}

func (m *Mobile) UserDevicesGetHostsUmdmInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpW7UserDevicesApiGetHostsUmdmInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.UserDevicesGetHostsUmdmInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete UserDevicesGetHostsUmdmInfo", err)
	}
	return out, nil
}
