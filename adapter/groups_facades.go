package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (g *Groups) GroupIdSuper(ctx context.Context) (int, error) {
	var out int
	err := g.client.runExtOp(ctx, OpHostGroupGroupIdSuper, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupGetGroupInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupGetSubgroups, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupGetGroupId, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return g.client.runExtOp(ctx, OpHostGroupMoveHostsFromGroupToGroup, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.MoveHostsFromGroupToGroup(ctx, b, params)
	})
}

func (g *Groups) ResolveAndMoveToGroup(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpHostGroupResolveAndMoveToGroup, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.ResolveAndMoveToGroup(ctx, b, params)
	})
}

func (g *Groups) GetDomains(ctx context.Context) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpHostGroupGetDomains, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupGetDomainHosts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return g.client.runExtOp(ctx, OpHostGroupAddDomain, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.AddDomain(ctx, b, domain, domainType)
	})
}

func (g *Groups) DelDomain(ctx context.Context, domain string) error {
	return g.client.runExtOp(ctx, OpHostGroupDelDomain, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.DelDomain(ctx, b, domain)
	})
}

func (g *Groups) RestartNetworkScanning(ctx context.Context) error {
	return g.client.runExtOp(ctx, OpHostGroupRestartNetworkScanning, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.RestartNetworkScanning(ctx, b)
	})
}

func (g *Groups) AddHost(ctx context.Context, params map[string]any) (string, error) {
	var out string
	err := g.client.runExtOp(ctx, OpHostGroupAddHost, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return g.client.runExtOp(ctx, OpHostGroupUpdateHostsMultiple, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.UpdateHostsMultiple(ctx, b, params)
	})
}

func (g *Groups) RemoveHost(ctx context.Context, hostName string) error {
	return g.client.runExtOp(ctx, OpHostGroupRemoveHost, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.RemoveHost(ctx, b, hostName)
	})
}

func (g *Groups) FindHostsAsync(ctx context.Context, params map[string]any) (string, error) {
	var out string
	err := g.client.runExtOp(ctx, OpHostGroupFindHostsAsync, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupFindHostsAsyncGetAccessor, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return g.client.runExtOp(ctx, OpHostGroupFindHostsAsyncCancel, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.FindHostsAsyncCancel(ctx, b, requestID)
	})
}

func (g *Groups) ZeroVirusCountForGroup(ctx context.Context, groupID int) (string, error) {
	var out string
	err := g.client.runExtOp(ctx, OpHostGroupZeroVirusCountForGroup, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupZeroVirusCountForHosts, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return g.client.runExtOp(ctx, OpHostGroupAddHostsForSync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.AddHostsForSync(ctx, b, params)
	})
}

func (g *Groups) AddGroupHostsForSync(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpHostGroupAddGroupHostsForSync, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.AddGroupHostsForSync(ctx, b, params)
	})
}

func (g *Groups) GetHostProductsParams(ctx context.Context, hostName string) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpHostGroupGetHostProducts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupSS_Read, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return g.client.runExtOp(ctx, OpHostGroupSS_Write, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.HostGroupSSWrite(ctx, b, params)
	})
}

func (g *Groups) HostGroupSSCreateSection(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpHostGroupSS_CreateSection, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.HostGroupSSCreateSection(ctx, b, params)
	})
}

func (g *Groups) HostGroupSSDeleteSection(ctx context.Context, params map[string]any) error {
	return g.client.runExtOp(ctx, OpHostGroupSS_DeleteSection, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.HostGroupSSDeleteSection(ctx, b, params)
	})
}

func (g *Groups) HostGroupSSGetNames(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpHostGroupSS_GetNames, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupGetRunTimeInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupGetStaticInfo, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return g.client.runExtOp(ctx, OpHostGroupSetNextMode, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.SetNextMode(ctx, b, params)
	})
}

func (g *Groups) GetHostfixesForProductOnHost(ctx context.Context, params map[string]any) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpHostGroupGetHostfixesForProductOnHost, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupGetAllHostfixes, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupFindUsers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return g.client.runExtOp(ctx, OpHostGroupSetLocInfo, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return g.client.native.SetLocInfo(ctx, b, params)
	})
}

func (g *Groups) GetHostTasks(ctx context.Context, hostName string) (jsontext.Value, error) {
	var out jsontext.Value
	err := g.client.runExtOp(ctx, OpHostGroupGetHostTasks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupGetComponentsForProductOnHost, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	err := g.client.runExtOp(ctx, OpHostGroupGetInstanceStatistics, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = g.client.native.GetInstanceStatistics(ctx, b, params)
		return rerr
	})
	if err != nil {
		return jsontext.Value{}, upstreamError("could not complete GetInstanceStatistics", err)
	}
	return out, nil
}
