package kscapiadapter

import (
	"context"
	"errors"
	"strings"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// Tags provides tag and host-tagging rule operations bound to a Client.
type Tags struct{ client *Client }

// Rules provides move rule, scan range, NLA network and AD OU operations.
type Rules struct{ client *Client }

// Inventory provides software/hardware inventory read operations.
type Inventory struct{ client *Client }

// Tags returns the tag operations facade.
func (c *Client) Tags() *Tags { return &Tags{client: c} }

// Rules returns the network/move-rule/AD operations facade.
func (c *Client) Rules() *Rules { return &Rules{client: c} }

// Inventory returns the inventory read facade.
func (c *Client) Inventory() *Inventory { return &Inventory{client: c} }

// TagItem is a public view of one tag assigned to a device.
type TagItem struct {
	Value     string `json:"value"`
	ByProduct bool   `json:"by_product,omitempty"`
	ByRule    bool   `json:"by_rule,omitempty"`
}

func (c *Client) runExtOp(ctx context.Context, op Operation, impact Impact, maxBytes int64, fn func(context.Context, *kscapi.Budget, *telemetry.Trace) error) error {
	if c == nil {
		return configError("operation requires a configured client", nil)
	}
	if err := c.authorize(ctx, Intent{Operation: op, Impact: impact, TargetGeneration: c.generation}); err != nil {
		return err
	}
	opCtx, finish, err := c.begin(ctx)
	if err != nil {
		return err
	}
	defer finish()
	opCtx, trace := telemetry.Operation(opCtx)
	budget := c.budget()
	if maxBytes > budget.MaxBytes {
		budget.MaxBytes = maxBytes
	}
	err = fn(opCtx, budget, trace)
	if impact != ImpactRead {
		outcome := OutcomeSucceeded
		var code ErrorCode
		status := 200
		if err != nil {
			outcome = OutcomeFailed
			var aerr *Error
			if errors.As(err, &aerr) {
				code = aerr.Code
			} else {
				code = ErrUpstreamError
			}
			status = 502
		}
		c.emitAudit(opCtx, trace, op, impact, nil, outcome, GuaranteeAccepted, status, code)
	}
	return err
}

// --- Tags ---

func (t *Tags) List(ctx context.Context) ([]string, error) {
	var out []string
	err := t.client.runExtOp(ctx, OpListTags, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.ListAllTags(ctx, b, kscapi.ListTagHosts, nil)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list tags", err)
	}
	return out, nil
}

func (t *Tags) Create(ctx context.Context, tag string) error {
	if strings.TrimSpace(tag) == "" {
		return apiError(ErrInvalidRequest, "tag value is required", nil)
	}
	return t.client.runExtOp(ctx, OpCreateTag, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.ListAddTag(ctx, b, kscapi.ListTagHosts, tag)
	})
}

func (t *Tags) Rename(ctx context.Context, oldTag, newTag string) error {
	if strings.TrimSpace(oldTag) == "" || strings.TrimSpace(newTag) == "" {
		return apiError(ErrInvalidRequest, "old_tag and new_tag are required", nil)
	}
	return t.client.runExtOp(ctx, OpRenameTag, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.ListRenameTag(ctx, b, kscapi.ListTagHosts, oldTag, newTag)
	})
}

func (t *Tags) Delete(ctx context.Context, tags []string) error {
	if len(tags) == 0 {
		return apiError(ErrInvalidRequest, "at least one tag is required", nil)
	}
	return t.client.runExtOp(ctx, OpDeleteTags, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.ListDeleteTags(ctx, b, kscapi.ListTagHosts, tags)
	})
}

// GetDeviceTags verifies host existence via GetHostInfo BEFORE calling
// HostTagsApi.GetHostTags to avoid KLSTD 1198 / server crash hazards.
func (t *Tags) GetDeviceTags(ctx context.Context, ref DeviceRef) ([]TagItem, error) {
	if t == nil || t.client == nil {
		return nil, configError("tag operations require a configured client", nil)
	}
	hostName, _, err := decodeDeviceRef(t.client.key, t.client.generation, ref)
	if err != nil {
		return nil, err
	}
	var out []TagItem
	err = t.client.runExtOp(ctx, OpGetDeviceTags, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, trace *telemetry.Trace) error {
		if _, gerr := t.client.native.GetHostInfo(ctx, b, trace.ID, hostName, []string{kscapi.AttrHostName}); gerr != nil {
			return gerr
		}
		raw, terr := t.client.native.GetHostTags(ctx, b, hostName)
		if terr != nil {
			return terr
		}
		out = make([]TagItem, 0, len(raw))
		for _, item := range raw {
			out = append(out, TagItem{Value: item.Value, ByProduct: item.SetByProduct, ByRule: item.SetByRule})
		}
		return nil
	})
	if err != nil {
		return nil, upstreamError("could not read device tags", err)
	}
	return out, nil
}

func (t *Tags) ListRules(ctx context.Context) ([]kscapi.HostTagRule, error) {
	var out []kscapi.HostTagRule
	err := t.client.runExtOp(ctx, OpListTagRules, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = t.client.native.ListTagRules(ctx, b, nil)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list tag rules", err)
	}
	return out, nil
}

func (t *Tags) DeleteRule(ctx context.Context, tagValue string) error {
	if strings.TrimSpace(tagValue) == "" {
		return apiError(ErrInvalidRequest, "tag rule name is required", nil)
	}
	return t.client.runExtOp(ctx, OpDeleteTagRule, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.DeleteTagRule(ctx, b, tagValue)
	})
}

// --- Rules ---

func (r *Rules) ListMoveRules(ctx context.Context) ([]kscapi.HostMoveRule, error) {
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

func (r *Rules) GetMoveRule(ctx context.Context, ruleID int) (kscapi.HostMoveRule, error) {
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

func (r *Rules) DeleteMoveRule(ctx context.Context, ruleID int) error {
	return r.client.runExtOp(ctx, OpDeleteMoveRule, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.DeleteHostMoveRule(ctx, b, ruleID)
	})
}

func (r *Rules) GetScanRange(ctx context.Context, id int) (kscapi.ScanDiapason, error) {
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

func (r *Rules) DeleteScanRange(ctx context.Context, id int) error {
	return r.client.runExtOp(ctx, OpDeleteScanRange, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.RemoveScanDiapason(ctx, b, id)
	})
}

func (r *Rules) ListNetworks(ctx context.Context) ([]kscapi.NlaNetwork, error) {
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

func (r *Rules) GetNetwork(ctx context.Context, id int) (*kscapi.NlaNetwork, bool, error) {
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

func (r *Rules) DeleteNetwork(ctx context.Context, id int) error {
	return r.client.runExtOp(ctx, OpDeleteNetwork, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return r.client.native.DeleteNlaNetwork(ctx, b, id)
	})
}

func (r *Rules) GetAdOU(ctx context.Context, idOU int) (kscapi.AdOU, error) {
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

func (inv *Inventory) Products(ctx context.Context) ([]kscapi.InvProduct, error) {
	var out []kscapi.InvProduct
	err := inv.client.runExtOp(ctx, OpListInvProducts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ListInvProducts(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list inventory products", err)
	}
	return out, nil
}

func (inv *Inventory) Patches(ctx context.Context) ([]kscapi.InvPatch, error) {
	var out []kscapi.InvPatch
	err := inv.client.runExtOp(ctx, OpListInvPatches, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ListInvPatches(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list inventory patches", err)
	}
	return out, nil
}

func (inv *Inventory) ObservedApps(ctx context.Context) ([]string, error) {
	var out []string
	err := inv.client.runExtOp(ctx, OpListObservedApps, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ListObservedApps(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list observed apps", err)
	}
	return out, nil
}

// CompetitorIniFiles uses a 2 MiB byte budget because the unfiltered live
// KSC Linux 17.0.0.3992 response is ~624 KB (2,363 entries).
func (inv *Inventory) CompetitorIniFiles(ctx context.Context, filter kscapi.CompetitorIniFilter) ([]kscapi.CompetitorIniFileInfo, error) {
	var out []kscapi.CompetitorIniFileInfo
	err := inv.client.runExtOp(ctx, OpListCompetitorInis, ImpactRead, 2<<20, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.ListCompetitorIniFiles(ctx, b, filter)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list competitor INI files", err)
	}
	return out, nil
}

func (inv *Inventory) HardwareRules(ctx context.Context) (kscapi.HWInvProcessingRules, error) {
	var out kscapi.HWInvProcessingRules
	err := inv.client.runExtOp(ctx, OpGetHWInvRules, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetHWInvProcessingRules(ctx, b)
		return rerr
	})
	if err != nil {
		return kscapi.HWInvProcessingRules{}, upstreamError("could not read hardware inventory rules", err)
	}
	return out, nil
}

func (inv *Inventory) HardwareColumns(ctx context.Context) ([]kscapi.HWInvDynColumn, error) {
	var out []kscapi.HWInvDynColumn
	err := inv.client.runExtOp(ctx, OpListHWInvColumns, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.EnumHWInvDynColumns(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list hardware inventory columns", err)
	}
	return out, nil
}

func (inv *Inventory) DeviceProducts(ctx context.Context, ref DeviceRef) ([]kscapi.InvProduct, error) {
	if inv == nil || inv.client == nil {
		return nil, configError("inventory operations require a configured client", nil)
	}
	hostName, _, err := decodeDeviceRef(inv.client.key, inv.client.generation, ref)
	if err != nil {
		return nil, err
	}
	var out []kscapi.InvProduct
	err = inv.client.runExtOp(ctx, OpListDeviceInvProducts, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetHostInvProducts(ctx, b, hostName)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list device inventory products", err)
	}
	return out, nil
}

func (inv *Inventory) DevicePatches(ctx context.Context, ref DeviceRef) ([]kscapi.InvPatch, error) {
	if inv == nil || inv.client == nil {
		return nil, configError("inventory operations require a configured client", nil)
	}
	hostName, _, err := decodeDeviceRef(inv.client.key, inv.client.generation, ref)
	if err != nil {
		return nil, err
	}
	var out []kscapi.InvPatch
	err = inv.client.runExtOp(ctx, OpListDeviceInvPatches, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = inv.client.native.GetHostInvPatches(ctx, b, hostName)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list device inventory patches", err)
	}
	return out, nil
}
