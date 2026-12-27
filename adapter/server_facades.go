package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (s *Server) SharedFolder(ctx context.Context) (string, error) {
	var out string
	err := s.client.runExtOp(ctx, OpGetAdmSharedFolder, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetAdmSharedFolder(ctx, b)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not get shared folder", err)
	}
	return out, nil
}

func (s *Server) DBSize(ctx context.Context) (int64, error) {
	var out int64
	err := s.client.runExtOp(ctx, OpGetDBSize, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetDBSize(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get database size", err)
	}
	return out, nil
}

func (s *Server) DBDataSize(ctx context.Context) (int64, error) {
	var out int64
	err := s.client.runExtOp(ctx, OpGetDBDataSize, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetDBDataSize(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get database data size", err)
	}
	return out, nil
}

func (s *Server) DBEventsCount(ctx context.Context) (int64, error) {
	var out int64
	err := s.client.runExtOp(ctx, OpGetDBEventsCount, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetDBEventsCount(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get database events count", err)
	}
	return out, nil
}

func (s *Server) IsCloudSQL(ctx context.Context, cloudType int) (bool, error) {
	var out bool
	err := s.client.runExtOp(ctx, OpIsCloudSQL, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.IsCloudSQL(ctx, b, cloudType)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check cloud SQL status", err)
	}
	return out, nil
}

func (s *Server) IsLinuxSQL(ctx context.Context) (bool, error) {
	var out bool
	err := s.client.runExtOp(ctx, OpIsLinuxSQL, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.IsLinuxSQL(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check Linux SQL status", err)
	}
	return out, nil
}

func (s *Server) EntraIdEnabled(ctx context.Context) (bool, error) {
	var out bool
	err := s.client.runExtOp(ctx, OpGetEntraIdEnabled, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetEntraIdEnabled(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not get Entra ID SSO status", err)
	}
	return out, nil
}

func (s *Server) EntraIdSettings(ctx context.Context, extended bool) (kscapi.EntraIdSettings, error) {
	var out kscapi.EntraIdSettings
	err := s.client.runExtOp(ctx, OpGetEntraIdSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetEntraIdSettings(ctx, b, extended)
		return rerr
	})
	if err != nil {
		return kscapi.EntraIdSettings{}, upstreamError("could not get Entra ID SSO settings", err)
	}
	return out, nil
}

func (s *Server) EntraIdScanningEnabled(ctx context.Context) (bool, error) {
	var out bool
	err := s.client.runExtOp(ctx, OpGetEntraIdScanningEnabled, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetEntraIdScanningEnabled(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not get Entra ID scanning flag", err)
	}
	return out, nil
}

func (s *Server) GcmSettingsPresent(ctx context.Context) (bool, error) {
	var out bool
	err := s.client.runExtOp(ctx, OpCheckGcmSettingsPresent, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.CheckGcmSettingsPresent(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check GCM settings presence", err)
	}
	return out, nil
}

func (s *Server) GcmPropagation2VS(ctx context.Context) (bool, error) {
	var out bool
	err := s.client.runExtOp(ctx, OpGetGcmPropagation2VS, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetGcmPropagation2VS(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not get GCM propagation flag", err)
	}
	return out, nil
}

func (s *Server) GcmServerSettings(ctx context.Context) (kscapi.GcmServerSettings, error) {
	var out kscapi.GcmServerSettings
	err := s.client.runExtOp(ctx, OpGetGcmServerSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetGcmServerSettings(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.GcmServerSettings{}, upstreamError("could not get GCM server settings", err)
	}
	return out, nil
}

func (s *Server) WebSrvCustomPkgHttpFqdn(ctx context.Context) (string, error) {
	var out string
	err := s.client.runExtOp(ctx, OpGetWebSrvCustomPkgHttpFqdn, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetWebSrvCustomPkgHttpFqdn(ctx, b)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not get custom package HTTP FQDN", err)
	}
	return out, nil
}

func (s *Server) RemoteWebServerHosts(ctx context.Context) (any, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpGetRemoteWebServerHosts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetRemoteWebServerHosts(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list remote web server hosts", err)
	}
	return decodeRawValue(out)
}

func (s *Server) KsnSettings(ctx context.Context) (kscapi.KsnProxySettings, error) {
	var out kscapi.KsnProxySettings
	err := s.client.runExtOp(ctx, OpGetKsnSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetKsnSettings(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.KsnProxySettings{}, upstreamError("could not get KSN settings", err)
	}
	return out, nil
}

func (s *Server) CheckKsnConnection(ctx context.Context) (bool, error) {
	var out bool
	err := s.client.runExtOp(ctx, OpCheckKsnConnection, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.CheckKsnConnection(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check KSN connection", err)
	}
	return out, nil
}

func (s *Server) NeedToSendKsnStatistics(ctx context.Context) (bool, error) {
	var out bool
	err := s.client.runExtOp(ctx, OpNeedToSendKsnStatistics, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.NeedToSendKsnStatistics(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check KSN statistics flag", err)
	}
	return out, nil
}

func (s *Server) KnownMigrationProducts(ctx context.Context) ([]kscapi.MigrationProduct, error) {
	var out []kscapi.MigrationProduct
	err := s.client.runExtOp(ctx, OpAcquireKnownMigrationProds, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.AcquireKnownMigrationProducts(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list known migration products", err)
	}
	return out, nil
}

func (s *Server) ModulesIntegrityInfo(ctx context.Context) (kscapi.ModulesIntegrityInfo, error) {
	var out kscapi.ModulesIntegrityInfo
	err := s.client.runExtOp(ctx, OpGetModulesIntegrityInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetModulesIntegrityInfo(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.ModulesIntegrityInfo{}, upstreamError("could not get modules integrity info", err)
	}
	return out, nil
}

func (s *Server) OAuth2Clients(ctx context.Context) (any, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpGetOAuth2Clients, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetOAuth2Clients(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list OAuth2 clients", err)
	}
	return decodeRawValue(out)
}

func (s *Server) OAuth2ResourceServers(ctx context.Context) (any, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpGetOAuth2ResServers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetOAuth2ResServers(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list OAuth2 resource servers", err)
	}
	return decodeRawValue(out)
}

func (s *Server) ManagedDevicesKSM(ctx context.Context) (int64, error) {
	var out int64
	err := s.client.runExtOp(ctx, OpGetManagedDevicesKSM, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetManagedDevicesKSM(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get KSM managed device count", err)
	}
	return out, nil
}

func (s *Server) ManagedDevicesAgentless(ctx context.Context) (int64, error) {
	var out int64
	err := s.client.runExtOp(ctx, OpGetManagedDevicesAgentless, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetManagedDevicesAgentless(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get agentless managed device count", err)
	}
	return out, nil
}

// --- Application Control ---

func (s *Server) AdfsSsoGetSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpAdfsSsoGetSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpAdfsSsoGetJwks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpAdfsSsoSetSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.AdfsSsoSetSettings(ctx, b, params)
	})
}

func (s *Server) AdfsSsoSetAdfsEnabledGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpAdfsSsoSetAdfsEnabled, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.AdfsSsoSetAdfsEnabled(ctx, b, params)
	})
}

func (s *Server) AdfsSsoGetAdfsEnabledGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpAdfsSsoGetAdfsEnabled, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpAdfsSsoCreateNonceAndStateForUserSession, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpAdmServerSettingsChangeSharedFolder, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.AdmServerSettingsChangeSharedFolder(ctx, b, params)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete AdmServerSettingsChangeSharedFolder", err)
	}
	return out, nil
}

func (s *Server) DatabaseInfoCheckBackupPathGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpDatabaseInfoCheckBackupPath, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.DatabaseInfoCheckBackupPath(ctx, b, params)
	})
}

func (s *Server) DatabaseInfoCheckBackupPath2Generic(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpDatabaseInfoCheckBackupPath2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.DatabaseInfoCheckBackupPath2(ctx, b, params)
	})
}

func (s *Server) DatabaseInfoCheckBackupCloudPathGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpDatabaseInfoCheckBackupCloudPath, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.DatabaseInfoCheckBackupCloudPath(ctx, b, params)
	})
}

func (s *Server) DatabaseInfoCheckBackupCloudPath2Generic(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpDatabaseInfoCheckBackupCloudPath2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.DatabaseInfoCheckBackupCloudPath2(ctx, b, params)
	})
}

func (s *Server) EntraIdSsoGetJwksGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpEntraIdSsoGetJwks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpEntraIdSsoSetSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.EntraIdSsoSetSettings(ctx, b, params)
	})
}

func (s *Server) EntraIdSsoSetEntraIdEnabledGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpEntraIdSsoSetEntraIdEnabled, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.EntraIdSsoSetEntraIdEnabled(ctx, b, params)
	})
}

func (s *Server) EntraIdSsoCreateNonceAndStateForUserSessionGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpEntraIdSsoCreateNonceAndStateForUserSession, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpEntraIdSsoValidateSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.EntraIdSsoValidateSettings(ctx, b, params)
	})
}

func (s *Server) EntraIdSsoStartScanAsyncGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpEntraIdSsoStartScanAsync, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpEntraIdSsoSetScanningSchedule, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.EntraIdSsoSetScanningSchedule(ctx, b, params)
	})
}

func (s *Server) EntraIdSsoGetScanningScheduleGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpEntraIdSsoGetScanningSchedule, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpEntraIdSsoSetScanningEnabledFlag, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.EntraIdSsoSetScanningEnabledFlag(ctx, b, params)
	})
}

func (s *Server) GcmGetGcmServerSettingsExGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpGcmGetGcmServerSettingsEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpGcmUpdateGcmServerSettings, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpGcmUpdateGcmServerSettingsEx, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpGcmDeleteGcmServerSettings, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.GcmDeleteGcmServerSettings(ctx, b, params)
	})
}

func (s *Server) GcmSetGcmPropagation2VSGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpGcmSetGcmPropagation2VS, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.GcmSetGcmPropagation2VS(ctx, b, params)
	})
}

func (s *Server) GcmCheckIfGcmServerSettingsShouldBeSetGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpGcmCheckIfGcmServerSettingsShouldBeSet, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpIWebSrvRemoteSettingsGetCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpIWebSrvRemoteSettingsSetCustomCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvRemoteSettingsSetCustomCertificate(ctx, b, params)
	})
}

func (s *Server) IWebSrvRemoteSettingsGetCustomPkgHttpFqdnGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpIWebSrvRemoteSettingsGetCustomPkgHttpFqdn, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpIWebSrvRemoteSettingsSetCustomPkgHttpFqdn, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvRemoteSettingsSetCustomPkgHttpFqdn(ctx, b, params)
	})
}

func (s *Server) IWebSrvRemoteSettingsIsHostWebServerGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpIWebSrvRemoteSettingsIsHostWebServer, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpIWebSrvRemoteSettingsSetRemoteWebServerHosts, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvRemoteSettingsSetRemoteWebServerHosts(ctx, b, params)
	})
}

func (s *Server) IWebSrvRemoteSettingsSetWebSrvRemoteSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpIWebSrvRemoteSettingsSetWebSrvRemoteSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvRemoteSettingsSetWebSrvRemoteSettings(ctx, b, params)
	})
}

func (s *Server) IWebSrvRemoteSettingsGetWebSrvRemoteSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpIWebSrvRemoteSettingsGetWebSrvRemoteSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpIWebSrvSettingsGetCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpIWebSrvSettingsSetCustomCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvSettingsSetCustomCertificate(ctx, b, params)
	})
}

func (s *Server) IWebSrvSettingsSetCustomPkgHttpFqdnGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpIWebSrvSettingsSetCustomPkgHttpFqdn, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.IWebSrvSettingsSetCustomPkgHttpFqdn(ctx, b, params)
	})
}

func (s *Server) KeyService2ExportDpeKeysGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpKeyService2ExportDpeKeys, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpKeyService2ImportDpeKeys, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.KeyService2ImportDpeKeys(ctx, b, params)
	})
}

func (s *Server) KsnInternalVerifyNKsnSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpKsnInternalVerifyNKsnSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpKsnInternalGetNKsnEula, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpKsnInternalGetNKsnEulas, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpKsnInternalSendKsnStatistics, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.KsnInternalSendKsnStatistics(ctx, b, params)
	})
}

func (s *Server) KsnInternalVerifyKpsnConfigLocGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpKsnInternalVerifyKpsnConfigLoc, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpMigrationDataExport, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpMigrationDataCancelExport, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.MigrationDataCancelExport(ctx, b, params)
	})
}

func (s *Server) MigrationDataImportGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpMigrationDataImport, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpOAuth2UpdateClients, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2UpdateClients(ctx, b, params)
	})
}

func (s *Server) OAuth2DeleteClientsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpOAuth2DeleteClients, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeleteClients(ctx, b, params)
	})
}

func (s *Server) OAuth2GetNewClientsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpOAuth2GetNewClients, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpOAuth2ApproveNewClients, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2ApproveNewClients(ctx, b, params)
	})
}

func (s *Server) OAuth2DeclineNewClientsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpOAuth2DeclineNewClients, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeclineNewClients(ctx, b, params)
	})
}

func (s *Server) OAuth2GetClientsToRegistrationGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpOAuth2GetClientsToRegistration, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpOAuth2ConfirmClientsRegistration, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2ConfirmClientsRegistration(ctx, b, params)
	})
}

func (s *Server) OAuth2DeclineClientsRegistrationGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpOAuth2DeclineClientsRegistration, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeclineClientsRegistration(ctx, b, params)
	})
}

func (s *Server) OAuth2UpdateResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpOAuth2UpdateResServers, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2UpdateResServers(ctx, b, params)
	})
}

func (s *Server) OAuth2DeleteResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpOAuth2DeleteResServers, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeleteResServers(ctx, b, params)
	})
}

func (s *Server) OAuth2GetNewResServersGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpOAuth2GetNewResServers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpOAuth2ApproveNewResServers, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2ApproveNewResServers(ctx, b, params)
	})
}

func (s *Server) OAuth2DeclineNewResServersGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpOAuth2DeclineNewResServers, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeclineNewResServers(ctx, b, params)
	})
}

func (s *Server) OAuth2GetResServersToRegistrationGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpOAuth2GetResServersToRegistration, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpOAuth2ConfirmResServersRegistration, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2ConfirmResServersRegistration(ctx, b, params)
	})
}

func (s *Server) OAuth2DeclineResServersRegistrationGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpOAuth2DeclineResServersRegistration, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.OAuth2DeclineResServersRegistration(ctx, b, params)
	})
}

func (s *Server) RetrFilesGetInfoGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpRetrFilesGetInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpRetrFilesGetInfoAsync, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpRetrFilesGetInfoAsync2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpRetrFilesAddConsoleRetrRequest, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.RetrFilesAddConsoleRetrRequest(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsIsFeatureActiveGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpServerTransportSettingsIsFeatureActive, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpServerTransportSettingsIsFeatureActiveEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpServerTransportSettingsSetFeatureActive, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetFeatureActive(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsSetFeatureActiveExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpServerTransportSettingsSetFeatureActiveEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetFeatureActiveEx(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsSetFeatureSettingsGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpServerTransportSettingsSetFeatureSettings, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetFeatureSettings(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsSetFeatureSettingsExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpServerTransportSettingsSetFeatureSettingsEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetFeatureSettingsEx(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsGetFeatureSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpServerTransportSettingsGetFeatureSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpServerTransportSettingsGetFeatureSettingsEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpServerTransportSettingsGetCustomSrvCertificateInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpServerTransportSettingsGetCustomSrvCertificateInfoEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpServerTransportSettingsSetCustomSrvCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetCustomSrvCertificate(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsSetCustomSrvCertificateExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpServerTransportSettingsSetCustomSrvCertificateEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetCustomSrvCertificateEx(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsCheckDefaultCertificateExistsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpServerTransportSettingsCheckDefaultCertificateExists, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpServerTransportSettingsSetOrCreateDefaultCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsSetOrCreateDefaultCertificate(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsGetDefaultConnectionSettingsGeneric(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpServerTransportSettingsGetDefaultConnectionSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpServerTransportSettingsGetCurrentConnectionSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := s.client.runExtOp(ctx, OpServerTransportSettingsGetCurrentConnectionSettingsEx, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return s.client.runExtOp(ctx, OpServerTransportSettingsResetDefaultReserveCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsResetDefaultReserveCertificate(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsResetCstmReserveCertificateGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpServerTransportSettingsResetCstmReserveCertificate, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsResetCstmReserveCertificate(ctx, b, params)
	})
}

func (s *Server) ServerTransportSettingsResetCstmReserveCertificateExGeneric(ctx context.Context, params map[string]any) error {
	return s.client.runExtOp(ctx, OpServerTransportSettingsResetCstmReserveCertificateEx, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return s.client.native.ServerTransportSettingsResetCstmReserveCertificateEx(ctx, b, params)
	})
}
