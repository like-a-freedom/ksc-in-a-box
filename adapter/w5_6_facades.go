package kscapiadapter

import (
	"context"
	"encoding/json"
	"encoding/json/jsontext"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func decodeRawValue(raw jsontext.Value) (any, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var out any
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, upstreamError("could not decode KSC response", err)
	}
	return out, nil
}

func decodeRawMap(raw map[string]jsontext.Value) (map[string]any, error) {
	if raw == nil {
		return nil, nil
	}
	out := make(map[string]any, len(raw))
	for k, v := range raw {
		dv, err := decodeRawValue(v)
		if err != nil {
			return nil, err
		}
		out[k] = dv
	}
	return out, nil
}

func decodeRawSlice(raw []map[string]jsontext.Value) ([]map[string]any, error) {
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		dm, err := decodeRawMap(item)
		if err != nil {
			return nil, err
		}
		out = append(out, dm)
	}
	return out, nil
}

// Facades for W5 Delivery/Licensing and W6 Access Control/Topology.
type Delivery struct{ client *Client }
type Licensing struct{ client *Client }
type Access struct{ client *Client }
type Topology struct{ client *Client }

func (c *Client) Delivery() *Delivery   { return &Delivery{client: c} }
func (c *Client) Licensing() *Licensing { return &Licensing{client: c} }
func (c *Client) Access() *Access       { return &Access{client: c} }
func (c *Client) Topology() *Topology   { return &Topology{client: c} }

// --- W5 Delivery ---

func (d *Delivery) ListPackages(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpListPackages, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.ListPackages(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list packages", err)
	}
	return decodeRawSlice(out)
}

func (d *Delivery) ListPackages2(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpListPackages2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.ListPackages2(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list packages v2", err)
	}
	return decodeRawSlice(out)
}

func (d *Delivery) GetPackageInfo(ctx context.Context, id int64) (map[string]any, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpGetPackageInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPackageInfo(ctx, b, id)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get package info", err)
	}
	return decodeRawMap(out)
}

func (d *Delivery) ListExecutablePackages(ctx context.Context) (map[string]any, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpListExecutablePackages, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.ListExecutablePackages(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list executable packages", err)
	}
	return decodeRawMap(out)
}

func (d *Delivery) GetPackageInfo2(ctx context.Context, id int64) (map[string]any, error) {
	var out map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpW5PackagesGetPackageInfo2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetPackageInfo2(ctx, b, id)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get package info", err)
	}
	return decodeRawMap(out)
}

func (d *Delivery) RenamePackage(ctx context.Context, id int64, newName string) error {
	return d.client.runExtOp(ctx, OpW5PackagesRenamePackage, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.RenamePackage(ctx, b, id, newName)
	})
}

func (d *Delivery) DeletePackage(ctx context.Context, id int64) error {
	return d.client.runExtOp(ctx, OpDeletePackage, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.DeletePackage(ctx, b, id)
	})
}

func (d *Delivery) DeleteExecutablePackage(ctx context.Context, pkgExecID int64) error {
	return d.client.runExtOp(ctx, OpDeleteExecutablePackage, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.DeleteExecutablePackage(ctx, b, pkgExecID)
	})
}

func (d *Delivery) TrafficRestrictions(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpGetTrafficRestrictions, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetTrafficRestrictions(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list traffic restrictions", err)
	}
	return decodeRawSlice(out)
}

func (d *Delivery) DeleteTrafficRestriction(ctx context.Context, id int64) error {
	return d.client.runExtOp(ctx, OpDeleteTrafficRestriction, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.DeleteTrafficRestriction(ctx, b, id)
	})
}

func (d *Delivery) UpdateAgentsAutoAssign(ctx context.Context) (bool, error) {
	var out bool
	err := d.client.runExtOp(ctx, OpGetAssignUasAutomatically, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetAssignUasAutomatically(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not get update agent auto-assign setting", err)
	}
	return out, nil
}

func (d *Delivery) SetUpdateAgentsAutoAssign(ctx context.Context, enabled bool) error {
	return d.client.runExtOp(ctx, OpSetAssignUasAutomatically, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return d.client.native.SetAssignUasAutomatically(ctx, b, enabled)
	})
}

func (d *Delivery) ListUpdateAgents(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]jsontext.Value
	err := d.client.runExtOp(ctx, OpListUpdateAgents, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetUpdateAgentsList(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list update agents", err)
	}
	return decodeRawSlice(out)
}

func (d *Delivery) UpdatesInfo(ctx context.Context) ([]kscapi.UpdateBundleInfo, error) {
	var out []kscapi.UpdateBundleInfo
	err := d.client.runExtOp(ctx, OpGetUpdatesInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetUpdatesInfo(ctx, b, nil)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get updates info", err)
	}
	return out, nil
}

func (d *Delivery) AvailableUpdatesInfo(ctx context.Context, localization string) ([]kscapi.AvailableUpdateComponent, error) {
	var out []kscapi.AvailableUpdateComponent
	err := d.client.runExtOp(ctx, OpGetAvailableUpdatesInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetAvailableUpdatesInfo(ctx, b, localization)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get available updates info", err)
	}
	return out, nil
}

func (d *Delivery) VapmBaseReady(ctx context.Context) (bool, error) {
	var out bool
	err := d.client.runExtOp(ctx, OpIsVapmBaseReady, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.IsVapmBaseReady(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check VAPM base readiness", err)
	}
	return out, nil
}

func (d *Delivery) VapmAttributesVersion(ctx context.Context) (int64, error) {
	var out int64
	err := d.client.runExtOp(ctx, OpGetVapmAttributesVersion, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = d.client.native.GetVapmAttributesSetVersionNum(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get VAPM attributes version", err)
	}
	return out, nil
}

// --- W5 Licensing ---

func (l *Licensing) ListProducts(ctx context.Context) ([]map[string]any, error) {
	var out []map[string]jsontext.Value
	err := l.client.runExtOp(ctx, OpListLicenseProducts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.GetLicenseProducts(ctx, b, nil)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list license products", err)
	}
	return decodeRawSlice(out)
}

func (l *Licensing) DeleteProduct(ctx context.Context, id int64) error {
	return l.client.runExtOp(ctx, OpDeleteLicenseProduct, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return l.client.native.DeleteLicenseProduct(ctx, b, id)
	})
}

func (l *Licensing) IsLimitedMode(ctx context.Context, functionality uint32) (bool, error) {
	var out bool
	err := l.client.runExtOp(ctx, OpGetLicenseLimitedMode, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.IsLicenseLimitedMode(ctx, b, functionality)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check license limited mode", err)
	}
	return out, nil
}

func (l *Licensing) TotalCount(ctx context.Context, functionality uint32) (uint32, error) {
	var out uint32
	err := l.client.runExtOp(ctx, OpGetTotalLicenseCount, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.GetTotalLicenseCount(ctx, b, functionality)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get total license count", err)
	}
	return out, nil
}

func (l *Licensing) FreeCount(ctx context.Context, functionality uint32) (uint32, error) {
	var out uint32
	err := l.client.runExtOp(ctx, OpGetFreeLicenseCount, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.GetFreeLicenseCount(ctx, b, functionality)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get free license count", err)
	}
	return out, nil
}

func (l *Licensing) UsageStatistics(ctx context.Context, serial string) ([]kscapi.LicenseUsageStat, error) {
	var out []kscapi.LicenseUsageStat
	err := l.client.runExtOp(ctx, OpGetLicenseUsageBySerial, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = l.client.native.GetLicenseUsageStatistics(ctx, b, serial)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get license usage statistics", err)
	}
	return out, nil
}

// --- W6 Access Control & TOTP ---

func (a *Access) ListUsers(ctx context.Context, userID, vserverID int) ([]kscapi.W6UserInfo, error) {
	var out []kscapi.W6UserInfo
	err := a.client.runExtOp(ctx, OpListUsers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetUsers(ctx, b, userID, vserverID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list users", err)
	}
	return out, nil
}

func (a *Access) CurrentUser(ctx context.Context) (kscapi.W6CurrentUser, error) {
	var out kscapi.W6CurrentUser
	err := a.client.runExtOp(ctx, OpGetCurrentUser, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetCurrentUser(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.W6CurrentUser{}, upstreamError("could not get current user", err)
	}
	return out, nil
}

func (a *Access) CurrentUserDetails(ctx context.Context) (kscapi.W6CurrentUserDetails, error) {
	var out kscapi.W6CurrentUserDetails
	err := a.client.runExtOp(ctx, OpGetCurrentUserDetails, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetCurrentUserDetails(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.W6CurrentUserDetails{}, upstreamError("could not get current user details", err)
	}
	return out, nil
}

func (a *Access) CurrentUserTrusteeID(ctx context.Context) (int64, error) {
	var out int64
	err := a.client.runExtOp(ctx, OpGetCurrentUserTrusteeID, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetCurrentUserTrusteeID(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not get current user trustee ID", err)
	}
	return out, nil
}

func (a *Access) IsCurrentUserPasswordExpiring(ctx context.Context) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpIsCurrentUserPwdExpire, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.IsCurrentUserPasswordExpiring(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not check current user password expiration", err)
	}
	return out, nil
}

func (a *Access) DeleteUser(ctx context.Context, userID int) error {
	return a.client.runExtOp(ctx, OpDeleteUser, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteUser(ctx, b, userID)
	})
}

func (a *Access) DeleteSecurityGroup(ctx context.Context, grpID int, checkCurrentUserAce bool) error {
	return a.client.runExtOp(ctx, OpDeleteSecurityGroup, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteSecurityGroup(ctx, b, grpID, checkCurrentUserAce)
	})
}

func (a *Access) GetRole(ctx context.Context, roleID int, fields []string) (any, error) {
	var out jsontext.Value
	err := a.client.runExtOp(ctx, OpGetRole, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetRole(ctx, b, roleID, fields)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get role", err)
	}
	return decodeRawValue(out)
}

func (a *Access) DeleteRole(ctx context.Context, roleID int, protection bool) error {
	return a.client.runExtOp(ctx, OpDeleteRole, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return a.client.native.DeleteRole(ctx, b, roleID, protection)
	})
}

func (a *Access) GetObjectAcl(ctx context.Context, objID, objType int) (kscapi.W6ObjectAcl, error) {
	var out kscapi.W6ObjectAcl
	err := a.client.runExtOp(ctx, OpGetObjectAcl, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetObjectAcl(ctx, b, objID, objType)
		return rerr
	})
	if err != nil {
		return kscapi.W6ObjectAcl{}, upstreamError("could not get object ACL", err)
	}
	return out, nil
}

func (a *Access) AccessibleFuncAreas(ctx context.Context, groupID int, accessMask uint32, product, version string, invert bool) ([]string, error) {
	var out []string
	err := a.client.runExtOp(ctx, OpGetAccessibleFuncAreas, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetAccessibleFuncAreas(ctx, b, groupID, accessMask, product, version, invert)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list accessible functional areas", err)
	}
	return out, nil
}

func (a *Access) TotpRequiredForAll(ctx context.Context) (bool, error) {
	var out bool
	err := a.client.runExtOp(ctx, OpGetTotpRequiredForAll, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetTotpRequiredForAll(ctx, b)
		return rerr
	})
	if err != nil {
		return false, upstreamError("could not get global TOTP requirement", err)
	}
	return out, nil
}

func (a *Access) TotpGlobalSettings(ctx context.Context) (kscapi.W6TotpGlobalConfig, error) {
	var out kscapi.W6TotpGlobalConfig
	err := a.client.runExtOp(ctx, OpGetTotpGlobalSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.GetTotpGlobalSettings(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.W6TotpGlobalConfig{}, upstreamError("could not get TOTP global settings", err)
	}
	return out, nil
}

func (a *Access) CanConfigure2Fa(ctx context.Context) (kscapi.W6TotpCapability, error) {
	var out kscapi.W6TotpCapability
	err := a.client.runExtOp(ctx, OpCanConfigure2Fa, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = a.client.native.CanConfigure2Fa(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.W6TotpCapability{}, upstreamError("could not check 2FA configuration capability", err)
	}
	return out, nil
}

// --- W6 Topology ---

func (t *Topology) ListChildServers(ctx context.Context, groupID int) (any, error) {
	var out jsontext.Value
	err := t.client.runExtOp(ctx, OpGetChildServers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetChildServers(ctx, b, groupID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list child servers", err)
	}
	return decodeRawValue(out)
}

func (t *Topology) GetServerInfo(ctx context.Context, serverID int, fields []string) (any, error) {
	var out jsontext.Value
	err := t.client.runExtOp(ctx, OpGetServerInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetServerInfo(ctx, b, serverID, fields)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get server info", err)
	}
	return decodeRawValue(out)
}

func (t *Topology) DeleteServer(ctx context.Context, serverID int) error {
	return t.client.runExtOp(ctx, OpDeleteServer, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.DeleteServer(ctx, b, serverID)
	})
}

func (t *Topology) ListVServers(ctx context.Context, parentGroup int) (any, error) {
	var out jsontext.Value
	err := t.client.runExtOp(ctx, OpGetVServers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetVServers(ctx, b, parentGroup)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list virtual servers", err)
	}
	return decodeRawValue(out)
}

func (t *Topology) GetVServerInfo(ctx context.Context, vserverID int, fields []string) (any, error) {
	var out jsontext.Value
	err := t.client.runExtOp(ctx, OpGetVServerInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetVServerInfo(ctx, b, vserverID, fields)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not get virtual server info", err)
	}
	return decodeRawValue(out)
}

func (t *Topology) VServerStats(ctx context.Context, vserverID, maxAgentInactivityDays int) (kscapi.W6VServerStatistic, error) {
	var out kscapi.W6VServerStatistic
	err := t.client.runExtOp(ctx, OpGetVServerStatistic2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetVServerStatistic2(ctx, b, vserverID, maxAgentInactivityDays)
		return rerr
	})
	if err != nil {
		return kscapi.W6VServerStatistic{}, upstreamError("could not get virtual server statistics", err)
	}
	return out, nil
}

func (t *Topology) DeleteVServer(ctx context.Context, vserverID int) error {
	return t.client.runExtOp(ctx, OpDeleteVServer, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.DeleteVServer(ctx, b, vserverID)
	})
}
