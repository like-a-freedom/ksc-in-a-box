package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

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

func (t *Topology) VServerStats(ctx context.Context, vserverID, maxAgentInactivityDays int) (kscapi.VServerStatistic, error) {
	var out kscapi.VServerStatistic
	err := t.client.runExtOp(ctx, OpGetVServerStatistic2, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetVServerStatistic2(ctx, b, vserverID, maxAgentInactivityDays)
		return rerr
	})
	if err != nil {
		return kscapi.VServerStatistic{}, upstreamError("could not get virtual server statistics", err)
	}
	return out, nil
}

func (t *Topology) DeleteVServer(ctx context.Context, vserverID int) error {
	return t.client.runExtOp(ctx, OpDeleteVServer, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.DeleteVServer(ctx, b, vserverID)
	})
}

func (t *Topology) GetGroupSyncInfo(ctx context.Context, syncID int, fields []string) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := t.client.runExtOp(ctx, OpGroupSyncGetSyncInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetGroupSyncInfo(ctx, b, syncID, fields)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetGroupSyncInfo", err)
	}
	return out, nil
}

func (t *Topology) GetGroupSyncHostsInfo(ctx context.Context, syncID int, fieldsToReturn, fieldsToOrder []string, lifeTime int) (AccessorHandle, error) {
	var out AccessorHandle
	err := t.client.runExtOp(ctx, OpGroupSyncGetSyncHostsInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetGroupSyncHostsInfo(ctx, b, syncID, fieldsToReturn, fieldsToOrder, lifeTime)
		return rerr
	})
	if err != nil {
		return AccessorHandle{}, upstreamError("could not complete GetGroupSyncHostsInfo", err)
	}
	return out, nil
}

func (t *Topology) GetGroupSyncDeliveryTime(ctx context.Context, syncID int, hostID string) (int64, error) {
	var out int64
	err := t.client.runExtOp(ctx, OpGroupSyncGetSyncDeliveryTime, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetGroupSyncDeliveryTime(ctx, b, syncID, hostID)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete GetGroupSyncDeliveryTime", err)
	}
	return out, nil
}

func (t *Topology) RegisterServer(ctx context.Context, req ServerRegistration) (int, error) {
	var out int
	err := t.client.runExtOp(ctx, OpServerHierarchyRegisterServer, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.RegisterServer(ctx, b, req)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete RegisterServer", err)
	}
	return out, nil
}

func (t *Topology) UpdateServer(ctx context.Context, serverID int, info map[string]any) error {
	return t.client.runExtOp(ctx, OpServerHierarchyUpdateServer, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.UpdateServer(ctx, b, serverID, info)
	})
}

func (t *Topology) FindSlaveServers(ctx context.Context, filter string, fieldsToReturn, fieldsToOrder []string, params map[string]any, maxLifeTime int) (AccessorHandle, error) {
	var out AccessorHandle
	err := t.client.runExtOp(ctx, OpServerHierarchyFindSlaveServers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.FindSlaveServers(ctx, b, filter, fieldsToReturn, fieldsToOrder, params, maxLifeTime)
		return rerr
	})
	if err != nil {
		return AccessorHandle{}, upstreamError("could not complete FindSlaveServers", err)
	}
	return out, nil
}

func (t *Topology) AddVServerInfo(ctx context.Context, displayName string, parentGroup int) (int, error) {
	var out int
	err := t.client.runExtOp(ctx, OpVServersAddVServerInfo, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.AddVServerInfo(ctx, b, displayName, parentGroup)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete AddVServerInfo", err)
	}
	return out, nil
}

func (t *Topology) UpdateVServerInfo(ctx context.Context, vserverID int, info map[string]any) error {
	return t.client.runExtOp(ctx, OpVServersUpdateVServerInfo, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.UpdateVServerInfo(ctx, b, vserverID, info)
	})
}

func (t *Topology) MoveVServer(ctx context.Context, vserverID, newParentGroup int) error {
	return t.client.runExtOp(ctx, OpVServersMoveVServer, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.MoveVServer(ctx, b, vserverID, newParentGroup)
	})
}

func (t *Topology) SetVServerPermissions(ctx context.Context, vserverID int, permissions map[string]any, protection bool) error {
	return t.client.runExtOp(ctx, OpVServersSetPermissions, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.SetVServerPermissions(ctx, b, vserverID, permissions, protection)
	})
}

func (t *Topology) GetVServerPermissions(ctx context.Context, vserverID int) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := t.client.runExtOp(ctx, OpVServersGetPermissions, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetVServerPermissions(ctx, b, vserverID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not complete GetVServerPermissions", err)
	}
	return out, nil
}

func (t *Topology) RecallCertAndCloseConnections(ctx context.Context, vserverID int) error {
	return t.client.runExtOp(ctx, OpVServersRecallCertAndCloseConnections, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.RecallCertAndCloseConnections(ctx, b, vserverID)
	})
}

func (t *Topology) GetVServerStatistic(ctx context.Context, vserverID int) (VServerStatistic, error) {
	var out VServerStatistic
	err := t.client.runExtOp(ctx, OpVServers2GetVServerStatistic, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetVServerStatistic(ctx, b, vserverID)
		return rerr
	})
	if err != nil {
		return VServerStatistic{}, upstreamError("could not complete GetVServerStatistic", err)
	}
	return out, nil
}
