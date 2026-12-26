package kscapiadapter

import (
	"context"
	"encoding/json/jsontext"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// Facades for W7 Server Settings, Application Control, and Mobile Devices.
type Server struct{ client *Client }
type AppControl struct{ client *Client }
type Mobile struct{ client *Client }

func (c *Client) Server() *Server         { return &Server{client: c} }
func (c *Client) AppControl() *AppControl { return &AppControl{client: c} }
func (c *Client) Mobile() *Mobile         { return &Mobile{client: c} }

// --- W7 Server Settings ---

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

func (s *Server) EntraIdSettings(ctx context.Context, extended bool) (kscapi.W7EntraIdSettings, error) {
	var out kscapi.W7EntraIdSettings
	err := s.client.runExtOp(ctx, OpGetEntraIdSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetEntraIdSettings(ctx, b, extended)
		return rerr
	})
	if err != nil {
		return kscapi.W7EntraIdSettings{}, upstreamError("could not get Entra ID SSO settings", err)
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

func (s *Server) GcmServerSettings(ctx context.Context) (kscapi.W7GcmServerSettings, error) {
	var out kscapi.W7GcmServerSettings
	err := s.client.runExtOp(ctx, OpGetGcmServerSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetGcmServerSettings(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.W7GcmServerSettings{}, upstreamError("could not get GCM server settings", err)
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

func (s *Server) RemoteWebServerHosts(ctx context.Context) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpGetRemoteWebServerHosts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetRemoteWebServerHosts(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list remote web server hosts", err)
	}
	return out, nil
}

func (s *Server) KsnSettings(ctx context.Context) (kscapi.W7KsnProxySettings, error) {
	var out kscapi.W7KsnProxySettings
	err := s.client.runExtOp(ctx, OpGetKsnSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetKsnSettings(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.W7KsnProxySettings{}, upstreamError("could not get KSN settings", err)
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

func (s *Server) KnownMigrationProducts(ctx context.Context) ([]kscapi.W7MigrationProduct, error) {
	var out []kscapi.W7MigrationProduct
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

func (s *Server) ModulesIntegrityInfo(ctx context.Context) (kscapi.W7ModulesIntegrityInfo, error) {
	var out kscapi.W7ModulesIntegrityInfo
	err := s.client.runExtOp(ctx, OpGetModulesIntegrityInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetModulesIntegrityInfo(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.W7ModulesIntegrityInfo{}, upstreamError("could not get modules integrity info", err)
	}
	return out, nil
}

func (s *Server) OAuth2Clients(ctx context.Context) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpGetOAuth2Clients, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetOAuth2Clients(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list OAuth2 clients", err)
	}
	return out, nil
}

func (s *Server) OAuth2ResourceServers(ctx context.Context) (jsontext.Value, error) {
	var out jsontext.Value
	err := s.client.runExtOp(ctx, OpGetOAuth2ResServers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = s.client.native.GetOAuth2ResServers(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list OAuth2 resource servers", err)
	}
	return out, nil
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

// --- W7 Application Control ---

func (a *AppControl) CategoriesModificationCounter(ctx context.Context) (int64, error) {
	var out int64
	err := a.client.runExtOp(ctx, OpGetFileCatModCounter, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetCategoriesModificationCounter(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get categories modification counter", err)
	}
	return out, nil
}

func (a *AppControl) CategoriesSyncID(ctx context.Context) (int64, error) {
	var out int64
	err := a.client.runExtOp(ctx, OpGetFileCatSyncID, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetFileCategorizerSyncID(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get file categorizer sync ID", err)
	}
	return out, nil
}

func (a *AppControl) CategoryRefPolicies(ctx context.Context, catID int) ([]int64, error) {
	var out []int64
	err := a.client.runExtOp(ctx, OpGetFileCatRefPolicies, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetFileCategoryRefPolicies(ctx, b, catID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get category referencing policies", err)
	}
	return out, nil
}

func (a *AppControl) DeleteCategory(ctx context.Context, catID int) error {
	return a.client.runExtOp(ctx, OpDeleteFileCategory, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteFileCategory(ctx, b, catID)
	})
}

// --- W7 Mobile Devices ---

func (m *Mobile) PkiEnabled(ctx context.Context) (bool, error) {
	var out bool
	err := m.client.runExtOp(ctx, OpCheckMdmPkiEnabled, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.CheckMdmPkiEnabled(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check MDM PKI status", err)
	}
	return out, nil
}

func (m *Mobile) IssuanceSettings(ctx context.Context) ([]kscapi.W7MdmIssuanceSettings, error) {
	var out []kscapi.W7MdmIssuanceSettings
	err := m.client.runExtOp(ctx, OpGetMdmIssuanceSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.GetMdmIssuanceSettings(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get MDM issuance settings", err)
	}
	return out, nil
}

func (m *Mobile) CommandsLibrary(ctx context.Context) ([]kscapi.W7MobileCommandDef, error) {
	var out []kscapi.W7MobileCommandDef
	err := m.client.runExtOp(ctx, OpGetMobileCommandsLibrary, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.GetMobileCommandsLibrary(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list mobile commands library", err)
	}
	return out, nil
}

func (m *Mobile) SafeBrowserAutoinstall(ctx context.Context) (bool, error) {
	var out bool
	err := m.client.runExtOp(ctx, OpGetMobileSafeBrowserAutoinst, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.GetMobileSafeBrowserAutoinstall(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not get safe browser autoinstall flag", err)
	}
	return out, nil
}

func (m *Mobile) UnacceptedEulaIDs(ctx context.Context) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpGetMobileNotAcceptedEulaIDs, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.GetMobileNotAcceptedEulaIDs(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list unaccepted mobile EULAs", err)
	}
	return out, nil
}

func (m *Mobile) Devices(ctx context.Context) (jsontext.Value, error) {
	var out jsontext.Value
	err := m.client.runExtOp(ctx, OpGetMobileDevices, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = m.client.native.GetMobileDevices(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list mobile devices", err)
	}
	return out, nil
}

func (m *Mobile) DeleteDevice(ctx context.Context, deviceID int) error {
	return m.client.runExtOp(ctx, OpDeleteMobileDevice, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return m.client.native.DeleteMobileDevice(ctx, b, deviceID)
	})
}
