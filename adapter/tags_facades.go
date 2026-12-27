package kscapiadapter

import (
	"context"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
	"strings"
)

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

// --- Discovery ---

func (t *Tags) GetListTags(ctx context.Context, listID kscapi.ListTagID, stringIDs []string, intIDs []int) ([]kscapi.ListItemTags, error) {
	var out []kscapi.ListItemTags
	err := t.client.runExtOp(ctx, OpListTagsGetTags, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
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
	return t.client.runExtOp(ctx, OpListTagsSetTags, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return t.client.native.ListSetTags(ctx, b, listID, items, fullReplace)
	})
}
