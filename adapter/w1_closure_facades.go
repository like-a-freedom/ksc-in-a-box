package kscapiadapter

import (
	"context"
	"strings"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// --- Rules: move rules, scan ranges, networks, subnets, AD ---

func (r *Rules) CreateMoveRule(ctx context.Context, in kscapi.HostMoveRuleInput) (int, error) {
	var id int
	err := r.client.runExtOp(ctx, OpCreateMoveRule, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		id, rerr = r.client.native.AddHostMoveRule(ctx, b, in)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not create move rule", err)
	}
	return id, nil
}

func (r *Rules) UpdateMoveRule(ctx context.Context, ruleID int, in kscapi.HostMoveRuleInput) error {
	return r.client.runExtOp(ctx, OpUpdateMoveRule, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.UpdateHostMoveRule(ctx, b, ruleID, in)
	})
}

func (r *Rules) UpdateMoveRules(ctx context.Context, rules []kscapi.HostMoveRuleInput) error {
	return r.client.runExtOp(ctx, OpUpdateMoveRules, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.UpdateHostMoveRules(ctx, b, rules)
	})
}

func (r *Rules) SetMoveRuleOrder(ctx context.Context, ruleIDs []int) error {
	return r.client.runExtOp(ctx, OpSetMoveRuleOrder, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.SetHostMoveRulesOrder(ctx, b, ruleIDs)
	})
}

func (r *Rules) ExecuteMoveRulesNow(ctx context.Context, groupID int, ruleIDs []int, options int) (string, error) {
	var guid string
	err := r.client.runExtOp(ctx, OpExecuteMoveRulesNow, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		guid, rerr = r.client.native.ExecuteHostMoveRulesNow(ctx, b, groupID, ruleIDs, options)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not execute move rules", err)
	}
	return guid, nil
}

func (r *Rules) ListScanRanges(ctx context.Context) ([]kscapi.ScanDiapason, error) {
	var out []kscapi.ScanDiapason
	err := r.client.runExtOp(ctx, OpListScanRanges, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, trace *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ListScanDiapasons(ctx, b, trace.ID, nil)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list scan ranges", err)
	}
	return out, nil
}

func (r *Rules) CreateScanRange(ctx context.Context, in kscapi.ScanDiapasonInput) (kscapi.ScanDiapasonWriteResult, error) {
	var out kscapi.ScanDiapasonWriteResult
	err := r.client.runExtOp(ctx, OpCreateScanRange, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.AddScanDiapason(ctx, b, in)
		return rerr
	})
	if err != nil {
		return kscapi.ScanDiapasonWriteResult{}, upstreamError("could not create scan range", err)
	}
	return out, nil
}

func (r *Rules) UpdateScanRange(ctx context.Context, id int, in kscapi.ScanDiapasonInput) (kscapi.ScanDiapasonWriteResult, error) {
	var out kscapi.ScanDiapasonWriteResult
	err := r.client.runExtOp(ctx, OpUpdateScanRange, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.UpdateScanDiapason(ctx, b, id, in)
		return rerr
	})
	if err != nil {
		return kscapi.ScanDiapasonWriteResult{}, upstreamError("could not update scan range", err)
	}
	return out, nil
}

func (r *Rules) NotifyScanTask(ctx context.Context) error {
	return r.client.runExtOp(ctx, OpNotifyScanTask, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.NotifyDpnsTask(ctx, b)
	})
}

func (r *Rules) CreateNetwork(ctx context.Context, name string) (int, error) {
	var id int
	err := r.client.runExtOp(ctx, OpCreateNetwork, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		id, rerr = r.client.native.AddNlaNetwork(ctx, b, name)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not create network", err)
	}
	return id, nil
}

func (r *Rules) UpdateNetwork(ctx context.Context, in kscapi.NlaNetworkInput) error {
	return r.client.runExtOp(ctx, OpUpdateNetwork, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.SetNlaNetworkInfo(ctx, b, in)
	})
}

func (r *Rules) CreateSubnet(ctx context.Context, s kscapi.SubnetSettings) (string, error) {
	var name string
	err := r.client.runExtOp(ctx, OpCreateSubnet, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		name, rerr = r.client.native.CreateSubnet(ctx, b, s)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not create subnet", err)
	}
	return name, nil
}

func (r *Rules) UpdateSubnet(ctx context.Context, ipLE, maskLE uint32, s kscapi.SubnetSettings) (string, error) {
	var name string
	err := r.client.runExtOp(ctx, OpUpdateSubnet, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		name, rerr = r.client.native.ModifySubnet(ctx, b, ipLE, maskLE, s)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not update subnet", err)
	}
	return name, nil
}

func (r *Rules) DeleteSubnet(ctx context.Context, ipLE, maskLE uint32) error {
	return r.client.runExtOp(ctx, OpDeleteSubnet, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.DeleteSubnet(ctx, b, ipLE, maskLE)
	})
}

func (r *Rules) ListAdChildOUs(ctx context.Context, idOU int) ([]kscapi.AdOU, error) {
	var out []kscapi.AdOU
	err := r.client.runExtOp(ctx, OpListAdChildOUs, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, trace *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ListAdChildOUs(ctx, b, trace.ID, idOU, nil)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list AD child OUs", err)
	}
	return out, nil
}

func (r *Rules) ListAdChildComputers(ctx context.Context, idOU int) ([]kscapi.AdComputer, error) {
	var out []kscapi.AdComputer
	err := r.client.runExtOp(ctx, OpListAdChildComputers, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, trace *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ListAdChildComputers(ctx, b, trace.ID, idOU, nil)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list AD child computers", err)
	}
	return out, nil
}

func (r *Rules) ListAdGroups(ctx context.Context) ([]kscapi.AdGroup, error) {
	var out []kscapi.AdGroup
	err := r.client.runExtOp(ctx, OpListAdGroups, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, trace *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.FindAdGroups(ctx, b, trace.ID, nil, nil, nil)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list AD groups", err)
	}
	return out, nil
}

func (r *Rules) UpdateAdOU(ctx context.Context, idOU int, enableAdScan int) error {
	return r.client.runExtOp(ctx, OpUpdateAdOU, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.UpdateAdOU(ctx, b, idOU, enableAdScan)
	})
}

func (r *Rules) CreateAdOU(ctx context.Context, objectGUID, parentGUID string) error {
	return r.client.runExtOp(ctx, OpCreateAdOU, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.AddAdOU(ctx, b, objectGUID, parentGUID)
	})
}

func (r *Rules) DeleteAdOU(ctx context.Context, objectGUID string) error {
	if strings.TrimSpace(objectGUID) == "" {
		return apiError(ErrInvalidRequest, "object GUID is required", nil)
	}
	return r.client.runExtOp(ctx, OpDeleteAdOU, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.RemoveAdOU(ctx, b, objectGUID)
	})
}

// --- Tags: rules get/update/execute/cancel, hosts tags ---

func (t *Tags) GetRule(ctx context.Context, tagValue string) (kscapi.HostTagRule, bool, error) {
	var out kscapi.HostTagRule
	var found bool
	err := t.client.runExtOp(ctx, OpGetTagRule, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, found, rerr = t.client.native.GetTagRule(ctx, b, tagValue)
		return rerr
	})
	if err != nil {
		return kscapi.HostTagRule{}, false, upstreamError("could not get tag rule", err)
	}
	return out, found, nil
}

func (t *Tags) UpdateRule(ctx context.Context, in kscapi.HostTagRuleInput) error {
	return t.client.runExtOp(ctx, OpUpdateTagRule, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.UpdateTagRule(ctx, b, in)
	})
}

func (t *Tags) ExecuteRule(ctx context.Context, tagValue string) (string, error) {
	var guid string
	err := t.client.runExtOp(ctx, OpExecuteTagRule, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		guid, rerr = t.client.native.ExecuteTagRule(ctx, b, tagValue)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not execute tag rule", err)
	}
	return guid, nil
}

func (t *Tags) CancelRuleAction(ctx context.Context, actionGUID string) error {
	return t.client.runExtOp(ctx, OpCancelTagRuleAction, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.CancelTagRuleAction(ctx, b, actionGUID)
	})
}

// GetDevicesTags verifies every host GUID exists before calling
// HostTagsApi.GetHostsTags (live KSC crashes kladminserver_srv on unknown GUIDs).
func (t *Tags) GetDevicesTags(ctx context.Context, refs []DeviceRef) ([]kscapi.HostTagEntry, error) {
	if t == nil || t.client == nil {
		return nil, configError("tag operations require a configured client", nil)
	}
	hostIDs := make([]string, 0, len(refs))
	for _, ref := range refs {
		hostName, _, err := decodeDeviceRef(t.client.key, t.client.generation, ref)
		if err != nil {
			return nil, err
		}
		hostIDs = append(hostIDs, hostName)
	}
	var out []kscapi.HostTagEntry
	err := t.client.runExtOp(ctx, OpGetHostsTags, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, trace *telemetry.Trace) error {
		for _, hostID := range hostIDs {
			if _, gerr := t.client.native.GetHostInfo(ctx, b, trace.ID, hostID, []string{kscapi.AttrHostName}); gerr != nil {
				return gerr
			}
		}
		var rerr error
		out, rerr = t.client.native.GetHostsTags(ctx, b, hostIDs)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read device tags", err)
	}
	return out, nil
}

// --- CustomParams ---

func (t *Tags) GetCustomParams(ctx context.Context, osType kscapi.CustomParamOSType) (kscapi.CustomParamsConfig, error) {
	var out kscapi.CustomParamsConfig
	err := t.client.runExtOp(ctx, OpGetCustomParams, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetCustomParamsSettings(ctx, b, osType)
		return rerr
	})
	if err != nil {
		return kscapi.CustomParamsConfig{}, upstreamError("could not read custom params", err)
	}
	return out, nil
}

func (t *Tags) SetCustomParams(ctx context.Context, osType kscapi.CustomParamOSType, settings kscapi.CustomParamsSettings, params []kscapi.CustomParamDef) error {
	return t.client.runExtOp(ctx, OpSetCustomParams, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.SetCustomParamsSettings(ctx, b, osType, settings, params)
	})
}

func (t *Tags) GetCustomParamValues(ctx context.Context, deviceID int) ([]kscapi.CustomParamValue, error) {
	var out []kscapi.CustomParamValue
	err := t.client.runExtOp(ctx, OpGetCustomParamValues, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.GetCustomParamValues(ctx, b, deviceID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read custom param values", err)
	}
	return out, nil
}

func (t *Tags) SetCustomParamValues(ctx context.Context, deviceID int, values []kscapi.CustomParamValue) error {
	return t.client.runExtOp(ctx, OpSetCustomParamValues, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.SetCustomParamValues(ctx, b, deviceID, values)
	})
}

// --- Inventory: device keys, HWInv object ---

func (inv *Inventory) DeviceKeys(ctx context.Context, ref DeviceRef) ([]kscapi.FDEHostDeviceKey, error) {
	if inv == nil || inv.client == nil {
		return nil, configError("inventory operations require a configured client", nil)
	}
	hostName, _, err := decodeDeviceRef(inv.client.key, inv.client.generation, ref)
	if err != nil {
		return nil, err
	}
	var out []kscapi.FDEHostDeviceKey
	err = inv.client.runExtOp(ctx, OpGetDeviceKeys, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetDeviceKeys3(ctx, b, hostName)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read device keys", err)
	}
	return out, nil
}

func (inv *Inventory) RemovedDeviceKeys(ctx context.Context) ([]kscapi.FDERemovedHostDevice, error) {
	var out []kscapi.FDERemovedHostDevice
	err := inv.client.runExtOp(ctx, OpListDeviceKeysRemoved, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetDevicesInfoForRemovedHosts(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list removed device keys", err)
	}
	return out, nil
}

func (inv *Inventory) HardwareObject(ctx context.Context, objID int) (kscapi.HWInvObject, error) {
	var out kscapi.HWInvObject
	err := inv.client.runExtOp(ctx, OpGetHWInvObject, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetHWInvObject(ctx, b, objID)
		return rerr
	})
	if err != nil {
		return kscapi.HWInvObject{}, upstreamError("could not read hardware inventory object", err)
	}
	return out, nil
}
