package kscapiadapter

import (
	"context"
	"encoding/json/jsontext"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (g *Groups) GroupIdSuper(ctx context.Context) (int, error) {
	var out int
	err := g.client.runExtOp(ctx, OpW1RHostGroupGroupIdSuper, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GroupIdSuper(ctx, b)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete GroupIdSuper", err)
	}
	return out, nil
}

func (g *Groups) GetGroupInfoNative(ctx context.Context, groupID int) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetGroupInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetGroupInfoNative(ctx, b, groupID)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetGroupInfoNative", err)
	}
	return out, nil
}

func (g *Groups) GetSubgroups(ctx context.Context, groupID int) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetSubgroups, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetSubgroups(ctx, b, groupID)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetSubgroups", err)
	}
	return out, nil
}

func (g *Groups) GetGroupIdByName(ctx context.Context, name string) (int, error) {
	var out int
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetGroupId, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetGroupIdByName(ctx, b, name)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete GetGroupIdByName", err)
	}
	return out, nil
}

func (g *Groups) MoveHostsFromGroupToGroup(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupMoveHostsFromGroupToGroup, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.MoveHostsFromGroupToGroup(ctx, b, params)
	})
}

func (g *Groups) ResolveAndMoveToGroup(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupResolveAndMoveToGroup, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.ResolveAndMoveToGroup(ctx, b, params)
	})
}

func (g *Groups) GetDomains(ctx context.Context) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetDomains, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetDomains(ctx, b)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetDomains", err)
	}
	return out, nil
}

func (g *Groups) GetDomainHosts(ctx context.Context, domain string) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetDomainHosts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetDomainHosts(ctx, b, domain)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetDomainHosts", err)
	}
	return out, nil
}

func (g *Groups) AddDomain(ctx context.Context, domain string, domainType int) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupAddDomain, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.AddDomain(ctx, b, domain, domainType)
	})
}

func (g *Groups) DelDomain(ctx context.Context, domain string) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupDelDomain, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.DelDomain(ctx, b, domain)
	})
}

func (g *Groups) RestartNetworkScanning(ctx context.Context) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupRestartNetworkScanning, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.RestartNetworkScanning(ctx, b)
	})
}

func (g *Groups) AddHost(ctx context.Context, params map[string]any) (string, error) {
	var out string
	err := g.client.runExtOp(ctx, OpW1RHostGroupAddHost, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.AddHost(ctx, b, params)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete AddHost", err)
	}
	return out, nil
}

func (g *Groups) UpdateHostsMultiple(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupUpdateHostsMultiple, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.UpdateHostsMultiple(ctx, b, params)
	})
}

func (g *Groups) RemoveHost(ctx context.Context, hostName string) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupRemoveHost, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.RemoveHost(ctx, b, hostName)
	})
}

func (g *Groups) FindHostsAsync(ctx context.Context, params map[string]any) (string, error) {
	var out string
	err := g.client.runExtOp(ctx, OpW1RHostGroupFindHostsAsync, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.FindHostsAsync(ctx, b, params)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete FindHostsAsync", err)
	}
	return out, nil
}

func (g *Groups) FindHostsAsyncGetAccessor(ctx context.Context, requestID string) (string, error) {
	var out string
	err := g.client.runExtOp(ctx, OpW1RHostGroupFindHostsAsyncGetAccessor, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.FindHostsAsyncGetAccessor(ctx, b, requestID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not get accessor for async host search", err)
	}
	return out, nil
}

func (g *Groups) FindHostsAsyncCancel(ctx context.Context, requestID string) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupFindHostsAsyncCancel, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.FindHostsAsyncCancel(ctx, b, requestID)
	})
}

func (g *Groups) ZeroVirusCountForGroup(ctx context.Context, groupID int) (string, error) {
	var out string
	err := g.client.runExtOp(ctx, OpW1RHostGroupZeroVirusCountForGroup, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.ZeroVirusCountForGroup(ctx, b, groupID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete ZeroVirusCountForGroup", err)
	}
	return out, nil
}

func (g *Groups) ZeroVirusCountForHosts(ctx context.Context, hostNames []string) (string, error) {
	var out string
	err := g.client.runExtOp(ctx, OpW1RHostGroupZeroVirusCountForHosts, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.ZeroVirusCountForHosts(ctx, b, hostNames)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete ZeroVirusCountForHosts", err)
	}
	return out, nil
}

func (g *Groups) AddHostsForSync(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupAddHostsForSync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.AddHostsForSync(ctx, b, params)
	})
}

func (g *Groups) AddGroupHostsForSync(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupAddGroupHostsForSync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.AddGroupHostsForSync(ctx, b, params)
	})
}

func (g *Groups) GetHostProductsParams(ctx context.Context, hostName string) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetHostProducts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetHostProductsParams(ctx, b, hostName)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetHostProductsParams", err)
	}
	return out, nil
}

func (g *Groups) HostGroupSSRead(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupSS_Read, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.HostGroupSSRead(ctx, b, params)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete HostGroupSSRead", err)
	}
	return out, nil
}

func (g *Groups) HostGroupSSWrite(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupSS_Write, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.HostGroupSSWrite(ctx, b, params)
	})
}

func (g *Groups) HostGroupSSCreateSection(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupSS_CreateSection, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.HostGroupSSCreateSection(ctx, b, params)
	})
}

func (g *Groups) HostGroupSSDeleteSection(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupSS_DeleteSection, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.HostGroupSSDeleteSection(ctx, b, params)
	})
}

func (g *Groups) HostGroupSSGetNames(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupSS_GetNames, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.HostGroupSSGetNames(ctx, b, params)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete HostGroupSSGetNames", err)
	}
	return out, nil
}

func (g *Groups) GetRunTimeInfo(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetRunTimeInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetRunTimeInfo(ctx, b, params)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetRunTimeInfo", err)
	}
	return out, nil
}

func (g *Groups) GetStaticInfo(ctx context.Context) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetStaticInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetStaticInfo(ctx, b)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetStaticInfo", err)
	}
	return out, nil
}

func (g *Groups) SetNextMode(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupSetNextMode, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.SetNextMode(ctx, b, params)
	})
}

func (g *Groups) GetHostfixesForProductOnHost(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetHostfixesForProductOnHost, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetHostfixesForProductOnHost(ctx, b, params)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetHostfixesForProductOnHost", err)
	}
	return out, nil
}

func (g *Groups) GetAllHostfixes(ctx context.Context) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetAllHostfixes, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetAllHostfixes(ctx, b)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetAllHostfixes", err)
	}
	return out, nil
}

func (g *Groups) FindUsersParams(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupFindUsers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.FindUsersParams(ctx, b, params)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete FindUsersParams", err)
	}
	return out, nil
}

func (g *Groups) SetLocInfo(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpW1RHostGroupSetLocInfo, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.SetLocInfo(ctx, b, params)
	})
}

func (g *Groups) GetHostTasks(ctx context.Context, hostName string) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetHostTasks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetHostTasks(ctx, b, hostName)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetHostTasks", err)
	}
	return out, nil
}

func (g *Groups) GetComponentsForProductOnHost(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetComponentsForProductOnHost, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetComponentsForProductOnHost(ctx, b, params)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetComponentsForProductOnHost", err)
	}
	return out, nil
}

func (g *Groups) GetInstanceStatistics(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpW1RHostGroupGetInstanceStatistics, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetInstanceStatistics(ctx, b, params)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetInstanceStatistics", err)
	}
	return out, nil
}

func (inv *Inventory) AddHWInvObject(ctx context.Context, params map[string]any) (int, error) {
	var out int
	err := inv.client.runExtOp(ctx, OpW1RHWInvStorageAddHWInvObject, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.AddHWInvObject(ctx, b, params)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not complete AddHWInvObject", err)
	}
	return out, nil
}

func (inv *Inventory) SetHWInvObject(ctx context.Context, params map[string]any) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageSetHWInvObject, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetHWInvObject(ctx, b, params)
	})
}

func (inv *Inventory) DelHWInvObject(ctx context.Context, objID int) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageDelHWInvObject, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.DelHWInvObject(ctx, b, objID)
	})
}

func (inv *Inventory) SetHWInvWriteOffFlag(ctx context.Context, objID int, flag bool) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageSetWriteOffFlag, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetHWInvWriteOffFlag(ctx, b, objID, flag)
	})
}

func (inv *Inventory) SetHWInvProcessingRules(ctx context.Context, params map[string]any) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageSetProcessingRules, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetHWInvProcessingRules(ctx, b, params)
	})
}

func (inv *Inventory) ImportHWInvStorage(ctx context.Context, params map[string]any) (string, error) {
	var out string
	err := inv.client.runExtOp(ctx, OpW1RHWInvStorageImportHWInvStorage2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ImportHWInvStorage(ctx, b, params)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not complete ImportHWInvStorage", err)
	}
	return out, nil
}

func (inv *Inventory) ImportHWInvStorageCancel(ctx context.Context, requestID string) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageImportHWInvStorageCancel, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.ImportHWInvStorageCancel(ctx, b, requestID)
	})
}

func (inv *Inventory) DelHWInvObject2(ctx context.Context, objIDs []int) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageDelHWInvObject2, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.DelHWInvObject2(ctx, b, objIDs)
	})
}

func (inv *Inventory) SetHWInvCorpFlag2(ctx context.Context, objID int, flag bool) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageSetCorpFlag2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetHWInvCorpFlag2(ctx, b, objID, flag)
	})
}

func (inv *Inventory) SetHWInvWriteOffFlag2(ctx context.Context, objID int, flag bool) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageSetWriteOffFlag2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetHWInvWriteOffFlag2(ctx, b, objID, flag)
	})
}

func (inv *Inventory) AddHWInvDynColumn(ctx context.Context, name string) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageAddDynColumn, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.AddHWInvDynColumn(ctx, b, name)
	})
}

func (inv *Inventory) DelHWInvDynColumn(ctx context.Context, columnID string) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageDelDynColumn, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.DelHWInvDynColumn(ctx, b, columnID)
	})
}

func (inv *Inventory) SetObservedApps(ctx context.Context, apps []string) error {
	return inv.client.runExtOp(ctx, OpW1RInventoryApiSetObservedApps, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.SetObservedApps(ctx, b, apps)
	})
}

func (inv *Inventory) DeleteUninstalledApps(ctx context.Context, apps []string) error {
	return inv.client.runExtOp(ctx, OpW1RInventoryApiDeleteUninstalledApps, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.DeleteUninstalledApps(ctx, b, apps)
	})
}

func (r *Rules) GetAdChildComputer(ctx context.Context, idAdHost int) (kscapi.AdComputer, error) {
	var out kscapi.AdComputer
	err := r.client.runExtOp(ctx, OpW1RAdHostsGetChildComputer, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetAdChildComputerNative(ctx, b, idAdHost, nil)
		return rerr
	})
	if err != nil {
		return kscapi.AdComputer{}, upstreamError("could not read AD computer", err)
	}
	return out, nil
}

func (t *Tags) GetListTags(ctx context.Context, listID kscapi.ListTagID, stringIDs []string, intIDs []int) ([]kscapi.ListItemTags, error) {
	var out []kscapi.ListItemTags
	err := t.client.runExtOp(ctx, OpW1RListTagsGetTags, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.ListGetTags(ctx, b, listID, stringIDs, intIDs)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read list tags", err)
	}
	return out, nil
}

func (t *Tags) SetListTags(ctx context.Context, listID kscapi.ListTagID, items []kscapi.ListItemTagMutation, fullReplace bool) error {
	return t.client.runExtOp(ctx, OpW1RListTagsSetTags, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.ListSetTags(ctx, b, listID, items, fullReplace)
	})
}

func (inv *Inventory) ExportHWInvStorage2(ctx context.Context, exportType kscapi.HWInvExportType) (string, error) {
	var out string
	err := inv.client.runExtOp(ctx, OpW1RHWInvStorageExportHWInvStorage2, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ExportHWInvStorage2(ctx, b, exportType)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not start hardware inventory export", err)
	}
	return out, nil
}

func (inv *Inventory) ExportHWInvStorageGetData(ctx context.Context, asyncID string, maxBytes int) (kscapi.HWInvExportChunk, error) {
	var out kscapi.HWInvExportChunk
	err := inv.client.runExtOp(ctx, OpW1RHWInvStorageExportHWInvStorageGetData, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ExportHWInvStorageGetData(ctx, b, asyncID, maxBytes)
		return rerr
	})
	if err != nil {
		return kscapi.HWInvExportChunk{}, upstreamError("could not read hardware inventory export data", err)
	}
	return out, nil
}

func (inv *Inventory) ExportHWInvStorageCancel(ctx context.Context, asyncID string) error {
	return inv.client.runExtOp(ctx, OpW1RHWInvStorageExportHWInvStorageCancel, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return inv.client.native.ExportHWInvStorageCancel(ctx, b, asyncID)
	})
}
