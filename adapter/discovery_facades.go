package kscapiadapter

import (
	"context"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
	"strings"
)

func (r *Discovery) CreateMoveRule(ctx context.Context, in kscapi.HostMoveRuleInput) (int, error) {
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

func (r *Discovery) UpdateMoveRule(ctx context.Context, ruleID int, in kscapi.HostMoveRuleInput) error {
	return r.client.runExtOp(ctx, OpUpdateMoveRule, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.UpdateHostMoveRule(ctx, b, ruleID, in)
	})
}

func (r *Discovery) UpdateMoveRules(ctx context.Context, rules []kscapi.HostMoveRuleInput) error {
	return r.client.runExtOp(ctx, OpUpdateMoveRules, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.UpdateHostMoveRules(ctx, b, rules)
	})
}

func (r *Discovery) SetMoveRuleOrder(ctx context.Context, ruleIDs []int) error {
	return r.client.runExtOp(ctx, OpSetMoveRuleOrder, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.SetHostMoveRulesOrder(ctx, b, ruleIDs)
	})
}

func (r *Discovery) ExecuteMoveRulesNow(ctx context.Context, groupID int, ruleIDs []int, options int) (string, error) {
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

func (r *Discovery) ListScanRanges(ctx context.Context) ([]kscapi.ScanDiapason, error) {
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

func (r *Discovery) CreateScanRange(ctx context.Context, in kscapi.ScanDiapasonInput) (kscapi.ScanDiapasonWriteResult, error) {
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

func (r *Discovery) UpdateScanRange(ctx context.Context, id int, in kscapi.ScanDiapasonInput) (kscapi.ScanDiapasonWriteResult, error) {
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

func (r *Discovery) NotifyScanTask(ctx context.Context) error {
	return r.client.runExtOp(ctx, OpNotifyScanTask, ImpactExecute, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.NotifyDpnsTask(ctx, b)
	})
}

func (r *Discovery) CreateNetwork(ctx context.Context, name string) (int, error) {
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

func (r *Discovery) UpdateNetwork(ctx context.Context, in kscapi.NlaNetworkInput) error {
	return r.client.runExtOp(ctx, OpUpdateNetwork, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.SetNlaNetworkInfo(ctx, b, in)
	})
}

func (r *Discovery) CreateSubnet(ctx context.Context, s kscapi.SubnetSettings) (string, error) {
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

func (r *Discovery) UpdateSubnet(ctx context.Context, ipLE, maskLE uint32, s kscapi.SubnetSettings) (string, error) {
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

func (r *Discovery) DeleteSubnet(ctx context.Context, ipLE, maskLE uint32) error {
	return r.client.runExtOp(ctx, OpDeleteSubnet, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.DeleteSubnet(ctx, b, ipLE, maskLE)
	})
}

func (r *Discovery) ListAdChildOUs(ctx context.Context, idOU int) ([]kscapi.AdOU, error) {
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

func (r *Discovery) ListAdChildComputers(ctx context.Context, idOU int) ([]kscapi.AdComputer, error) {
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

func (r *Discovery) ListAdGroups(ctx context.Context) ([]kscapi.AdGroup, error) {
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

func (r *Discovery) UpdateAdOU(ctx context.Context, idOU int, enableAdScan int) error {
	return r.client.runExtOp(ctx, OpUpdateAdOU, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.UpdateAdOU(ctx, b, idOU, enableAdScan)
	})
}

func (r *Discovery) CreateAdOU(ctx context.Context, objectGUID, parentGUID string) error {
	return r.client.runExtOp(ctx, OpCreateAdOU, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.AddAdOU(ctx, b, objectGUID, parentGUID)
	})
}

func (r *Discovery) DeleteAdOU(ctx context.Context, objectGUID string) error {
	if strings.TrimSpace(objectGUID) == "" {
		return apiError(ErrInvalidRequest, "object GUID is required", nil)
	}
	return r.client.runExtOp(ctx, OpDeleteAdOU, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.RemoveAdOU(ctx, b, objectGUID)
	})
}

// --- Tags: rules get/update/execute/cancel, hosts tags ---

func (r *Discovery) ListMoveRules(ctx context.Context) ([]kscapi.HostMoveRule, error) {
	var out []kscapi.HostMoveRule
	err := r.client.runExtOp(ctx, OpListMoveRules, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ListHostMoveRules(ctx, b, nil)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list move rules", err)
	}
	return out, nil
}

func (r *Discovery) GetMoveRule(ctx context.Context, ruleID int) (kscapi.HostMoveRule, error) {
	var out kscapi.HostMoveRule
	err := r.client.runExtOp(ctx, OpGetMoveRule, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetHostMoveRule(ctx, b, ruleID)
		return rerr
	})
	if err != nil {
		return kscapi.HostMoveRule{}, upstreamError("could not get move rule", err)
	}
	return out, nil
}

func (r *Discovery) DeleteMoveRule(ctx context.Context, ruleID int) error {
	return r.client.runExtOp(ctx, OpDeleteMoveRule, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.DeleteHostMoveRule(ctx, b, ruleID)
	})
}

func (r *Discovery) GetScanRange(ctx context.Context, id int) (kscapi.ScanDiapason, error) {
	var out kscapi.ScanDiapason
	err := r.client.runExtOp(ctx, OpGetScanRange, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetScanDiapason(ctx, b, id, nil)
		return rerr
	})
	if err != nil {
		return kscapi.ScanDiapason{}, upstreamError("could not get scan range", err)
	}
	return out, nil
}

func (r *Discovery) DeleteScanRange(ctx context.Context, id int) error {
	return r.client.runExtOp(ctx, OpDeleteScanRange, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.RemoveScanDiapason(ctx, b, id)
	})
}

func (r *Discovery) ListNetworks(ctx context.Context) ([]kscapi.NlaNetwork, error) {
	var out []kscapi.NlaNetwork
	err := r.client.runExtOp(ctx, OpListNetworks, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.ListNlaNetworks(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list NLA networks", err)
	}
	return out, nil
}

func (r *Discovery) GetNetwork(ctx context.Context, id int) (*kscapi.NlaNetwork, bool, error) {
	var out *kscapi.NlaNetwork
	var found bool
	err := r.client.runExtOp(ctx, OpGetNetwork, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, found, rerr = r.client.native.GetNlaNetwork(ctx, b, id)
		return rerr
	})
	if err != nil {
		return nil, false, upstreamError("could not get NLA network", err)
	}
	return out, found, nil
}

func (r *Discovery) DeleteNetwork(ctx context.Context, id int) error {
	return r.client.runExtOp(ctx, OpDeleteNetwork, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.DeleteNlaNetwork(ctx, b, id)
	})
}

func (r *Discovery) GetAdOU(ctx context.Context, idOU int) (kscapi.AdOU, error) {
	var out kscapi.AdOU
	err := r.client.runExtOp(ctx, OpGetAdOU, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetAdOU(ctx, b, idOU, nil)
		return rerr
	})
	if err != nil {
		return kscapi.AdOU{}, upstreamError("could not get AD OU", err)
	}
	return out, nil
}

// --- Inventory ---

func (r *Discovery) GetAdChildComputer(ctx context.Context, idAdHost int) (kscapi.AdComputer, error) {
	var out kscapi.AdComputer
	err := r.client.runExtOp(ctx, OpAdHostsGetChildComputer, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = r.client.native.GetAdChildComputerNative(ctx, b, idAdHost, nil)
		return rerr
	})
	if err != nil {
		return kscapi.AdComputer{}, upstreamError("could not read AD computer", err)
	}
	return out, nil
}
