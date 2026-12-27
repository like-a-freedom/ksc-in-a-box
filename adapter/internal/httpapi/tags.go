package httpapi

import (
	"context"
	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"net/http"
	"strings"
	"time"
)

func (h *Handler) serveTagRuleGet(w *responseWriter, r *http.Request, requestID string) {
	name, ok := pathRef("/v1/tag-rules/{ref}", r.URL.Path)
	if !ok || strings.TrimSpace(name) == "" {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	rule, found, err := h.client.Tags().GetRule(r.Context(), name)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	if !found {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, rule)
}

func (h *Handler) serveTagRuleUpdate(w *responseWriter, r *http.Request, requestID string) {
	name, _ := pathRef("/v1/tag-rules/{ref}", r.URL.Path)
	var body tagRuleBody
	h.serveWriteBody(w, r, requestID, "updateTagRule", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		in := adapter.TagRuleInput{TagValue: name, DisplayName: body.DisplayName, Enabled: body.Enabled, Query: body.Query, Custom: body.Custom}
		if err := h.client.Tags().UpdateRule(ctx, in); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true, "name": name}, http.StatusOK, nil
	})
}

func (h *Handler) serveTagRuleUpdatePreview(w *responseWriter, r *http.Request, requestID string) {
	name, _ := pathRef("/v1/tag-rules/{ref}/preview", r.URL.Path)
	var body tagRuleBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateTagRule")
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", map[string]any{"name": name}, body, nil, nil, nil)
}

func (h *Handler) serveTagRuleExecute(w *responseWriter, r *http.Request, requestID string) {
	name, _ := pathRef("/v1/tag-rules/{ref}/execute", r.URL.Path)
	h.serveWriteBody(w, r, requestID, "executeTagRule", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		guid, err := h.client.Tags().ExecuteRule(ctx, name)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"action_guid": guid}, http.StatusAccepted, nil
	})
}

func (h *Handler) serveTagRuleCancel(w *responseWriter, r *http.Request, requestID string) {
	var body tagRuleCancelBody
	h.serveWriteBody(w, r, requestID, "cancelTagRuleAction", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Tags().CancelRuleAction(ctx, body.ActionGUID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"cancelled": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveHostsTags(w *responseWriter, r *http.Request, requestID string) {
	var body hostsTagsBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("getHostsTags")
	_ = desc
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	refs := make([]adapter.DeviceRef, 0, len(body.DeviceRefs))
	for _, raw := range body.DeviceRefs {
		ref, ok := h.client.VerifyDeviceRef(raw)
		if !ok {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return
		}
		refs = append(refs, ref)
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Tags().GetDevicesTags(ctx, refs)
	})
}

// --- CustomParams ---

func (h *Handler) serveCustomParamsGet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/custom-params/{ref}", r.URL.Path)
	osType, ok := parseOSType(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Tags().GetCustomParams(ctx, osType)
	})
}

func (h *Handler) serveCustomParamsSet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/custom-params/{ref}", r.URL.Path)
	osType, ok := parseOSType(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body customParamsBody
	h.serveWriteBody(w, r, requestID, "setCustomParams", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		settings, params := body.toNative()
		if err := h.client.Tags().SetCustomParams(ctx, osType, settings, params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveCustomParamValuesGet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/mobile/devices/{ref}/custom-params", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindMobileDevice)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Tags().GetCustomParamValues(ctx, id)
	})
}

func (h *Handler) serveCustomParamValuesSet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/mobile/devices/{ref}/custom-params", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindMobileDevice)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Values []customParamValueBody `json:"values"`
	}
	h.serveWriteBody(w, r, requestID, "setCustomParamValues", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		values := make([]adapter.CustomParamValue, len(body.Values))
		for i, v := range body.Values {
			values[i] = adapter.CustomParamValue{CustomParamID: v.CustomParamID, TextValue: v.TextValue, SelectOptionID: v.SelectOptionID}
		}
		if err := h.client.Tags().SetCustomParamValues(ctx, id, values); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

// --- Inventory: device keys, HWInv object ---

func (h *Handler) serveTagsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Tags().List(ctx)
	})
}

func (h *Handler) serveTagCreate(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("createTag")
	if policy := h.effectivePolicy(); policy != nil {
		if err := policy.Authorize(r.Context(), adapter.Intent{Operation: desc.ID, Impact: desc.Impact, TargetGeneration: h.client.TargetGeneration(), TargetCount: 1}); err != nil {
			WriteProblem(w, http.StatusForbidden, string(adapter.ErrForbidden), "Operation is not authorized", requestID, "", nil)
			return
		}
	}
	var body tagValueBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	if strings.TrimSpace(body.Tag) == "" {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "tag is required", requestID, "tag", nil)
		return
	}
	executeWritePipeline(w, r, requestID, "", WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			if err := h.client.Tags().Create(ctx, body.Tag); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"tag": body.Tag}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusCreated, nil
		},
	})
}

func (h *Handler) serveTagCreatePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("createTag")
	var body tagValueBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", nil, body, nil, nil, nil)
}

func (h *Handler) serveTagRename(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("renameTag")
	if policy := h.effectivePolicy(); policy != nil {
		if err := policy.Authorize(r.Context(), adapter.Intent{Operation: desc.ID, Impact: desc.Impact, TargetGeneration: h.client.TargetGeneration(), TargetCount: 1}); err != nil {
			WriteProblem(w, http.StatusForbidden, string(adapter.ErrForbidden), "Operation is not authorized", requestID, "", nil)
			return
		}
	}
	var body tagRenameBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	if strings.TrimSpace(body.OldTag) == "" || strings.TrimSpace(body.NewTag) == "" {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "old_tag and new_tag are required", requestID, "", nil)
		return
	}
	executeWritePipeline(w, r, requestID, "", WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			if err := h.client.Tags().Rename(ctx, body.OldTag, body.NewTag); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return body, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveTagRenamePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("renameTag")
	var body tagRenameBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", nil, body, nil, nil, nil)
}

func (h *Handler) serveTagsDelete(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteTags")
	if policy := h.effectivePolicy(); policy != nil {
		if err := policy.Authorize(r.Context(), adapter.Intent{Operation: desc.ID, Impact: desc.Impact, TargetGeneration: h.client.TargetGeneration(), TargetCount: 1}); err != nil {
			WriteProblem(w, http.StatusForbidden, string(adapter.ErrForbidden), "Operation is not authorized", requestID, "", nil)
			return
		}
	}
	var body tagsDeleteBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	if len(body.Tags) == 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "tags must be non-empty", requestID, "tags", nil)
		return
	}
	executeWritePipeline(w, r, requestID, "", WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		IsBulk: true, TargetCount: len(body.Tags),
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			if err := h.client.Tags().Delete(ctx, body.Tags); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"deleted": len(body.Tags)}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveTagsDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteTags")
	var body tagsDeleteBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	count := len(body.Tags)
	h.writePreview(w, requestID, desc, "", nil, body, &count, nil, nil)
}

func (h *Handler) serveDeviceTagsGet(w *responseWriter, r *http.Request, requestID string) {
	raw, ok := pathRef("/v1/devices/{ref}/tags", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Device not found", requestID, "", nil)
		return
	}
	ref, ok := h.client.VerifyDeviceRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Device not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	items, err := h.client.Tags().GetDeviceTags(r.Context(), ref)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) serveTagRulesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Tags().ListRules(ctx)
	})
}

func (h *Handler) serveTagRuleDelete(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteTagRule")
	name, _ := pathRef("/v1/tag-rules/{ref}", r.URL.Path)
	executeWritePipeline(w, r, requestID, name, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			if err := h.client.Tags().DeleteRule(ctx, name); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"deleted": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveTagRuleDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteTagRule")
	name, ok := pathRef("/v1/tag-rules/{ref}/preview", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Tag rule not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", nil, map[string]any{"name": name}, nil, nil, []string{"delete_is_idempotent_on_missing_rule"})
}

// --- Rules / Networks / AD handlers ---

func parseListTagID(s string) (adapter.ListTagID, bool) {
	switch s {
	case string(adapter.ListTagHosts):
		return adapter.ListTagHosts, true
	case string(adapter.ListTagInventory):
		return adapter.ListTagInventory, true
	case string(adapter.ListTagUmdmDevice):
		return adapter.ListTagUmdmDevice, true
	default:
		return "", false
	}
}

func (h *Handler) serveGetTags(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ListID    string   `json:"list_id"`
		StringIDs []string `json:"string_ids,omitempty"`
		IntIDs    []int    `json:"int_ids,omitempty"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	listID, ok := parseListTagID(body.ListID)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid list_id", requestID, "", nil)
		return
	}
	h.serveWriteBody(w, r, requestID, "getTags", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Tags().GetListTags(ctx, listID, body.StringIDs, body.IntIDs)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveSetTags(w *responseWriter, r *http.Request, requestID string) {
	var body setListTagsBody
	h.serveWriteBody(w, r, requestID, "setTags", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		listID, ok := parseListTagID(body.ListID)
		if !ok {
			return nil, 0, &adapter.Error{Code: adapter.ErrInvalidRequest, Message: "invalid list_id"}
		}
		items := body.toMutations()
		if err := h.client.Tags().SetListTags(ctx, listID, items, body.FullReplace); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": len(items)}, http.StatusOK, nil
	})
}

func (h *Handler) serveSetTagsPreview(w *responseWriter, r *http.Request, requestID string) {
	var body setListTagsBody
	h.serveWritePreview(w, r, requestID, "setTags", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, body)
}

func (h *Handler) serveMdmCertCtrlSetCertificateTagGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlSetCertificateTagGeneric(ctx, body)
	})
}

func tagsRoutes() []route {
	return []route{
		// Tags
		{method: http.MethodGet, path: "/v1/tags", operationID: "listTags", serve: (*Handler).serveTagsList},
		{method: http.MethodPost, path: "/v1/tags", operationID: "createTag", serve: (*Handler).serveTagCreate},
		{method: http.MethodPost, path: "/v1/tags/preview", operationID: "previewCreateTag", serve: (*Handler).serveTagCreatePreview},
		{method: http.MethodPost, path: "/v1/tags/rename", operationID: "renameTag", serve: (*Handler).serveTagRename},
		{method: http.MethodPost, path: "/v1/tags/rename/preview", operationID: "previewRenameTag", serve: (*Handler).serveTagRenamePreview},
		{method: http.MethodPost, path: "/v1/tags/delete", operationID: "deleteTags", serve: (*Handler).serveTagsDelete},
		{method: http.MethodPost, path: "/v1/tags/delete/preview", operationID: "previewDeleteTags", serve: (*Handler).serveTagsDeletePreview},
		{method: http.MethodGet, path: "/v1/devices/{ref}/tags", operationID: "getDeviceTags", serve: (*Handler).serveDeviceTagsGet},
		{method: http.MethodGet, path: "/v1/tag-rules", operationID: "listTagRules", serve: (*Handler).serveTagRulesList},
		{method: http.MethodDelete, path: "/v1/tag-rules/{ref}", operationID: "deleteTagRule", serve: (*Handler).serveTagRuleDelete},
		{method: http.MethodDelete, path: "/v1/tag-rules/{ref}/preview", operationID: "previewDeleteTagRule", serve: (*Handler).serveTagRuleDeletePreview},

		// Rules / Networks / AD
		{method: http.MethodGet, path: "/v1/move-rules", operationID: "listMoveRules", serve: (*Handler).serveMoveRulesList},
		{method: http.MethodGet, path: "/v1/move-rules/{ref}", operationID: "getMoveRule", serve: (*Handler).serveMoveRuleGet},
		{method: http.MethodDelete, path: "/v1/move-rules/{ref}", operationID: "deleteMoveRule", serve: (*Handler).serveMoveRuleDelete},
		{method: http.MethodDelete, path: "/v1/move-rules/{ref}/preview", operationID: "previewDeleteMoveRule", serve: (*Handler).serveMoveRuleDeletePreview},
		{method: http.MethodGet, path: "/v1/scan-ranges/{ref}", operationID: "getScanRange", serve: (*Handler).serveScanRangeGet},
		{method: http.MethodDelete, path: "/v1/scan-ranges/{ref}", operationID: "deleteScanRange", serve: (*Handler).serveScanRangeDelete},
		{method: http.MethodDelete, path: "/v1/scan-ranges/{ref}/preview", operationID: "previewDeleteScanRange", serve: (*Handler).serveScanRangeDeletePreview},
		{method: http.MethodGet, path: "/v1/networks", operationID: "listNetworks", serve: (*Handler).serveNetworksList},
		{method: http.MethodGet, path: "/v1/networks/{ref}", operationID: "getNetwork", serve: (*Handler).serveNetworkGet},
		{method: http.MethodDelete, path: "/v1/networks/{ref}", operationID: "deleteNetwork", serve: (*Handler).serveNetworkDelete},
		{method: http.MethodDelete, path: "/v1/networks/{ref}/preview", operationID: "previewDeleteNetwork", serve: (*Handler).serveNetworkDeletePreview},
		{method: http.MethodGet, path: "/v1/ad/ous/{ref}", operationID: "getAdOU", serve: (*Handler).serveAdOUGet},

		// Inventory
		{method: http.MethodGet, path: "/v1/inventory/products", operationID: "listInventoryProducts", serve: (*Handler).serveInvProductsList},
		{method: http.MethodGet, path: "/v1/inventory/patches", operationID: "listInventoryPatches", serve: (*Handler).serveInvPatchesList},
		{method: http.MethodGet, path: "/v1/inventory/observed-apps", operationID: "listObservedApps", serve: (*Handler).serveObservedAppsList},
		{method: http.MethodGet, path: "/v1/inventory/competitor-inis", operationID: "listCompetitorInis", serve: (*Handler).serveCompetitorInisList},
		{method: http.MethodGet, path: "/v1/inventory/hardware/rules", operationID: "getHardwareInventoryRules", serve: (*Handler).serveHWInvRulesGet},
		{method: http.MethodGet, path: "/v1/inventory/hardware/columns", operationID: "listHardwareInventoryColumns", serve: (*Handler).serveHWInvColumnsList},
		{method: http.MethodGet, path: "/v1/devices/{ref}/inventory/products", operationID: "listDeviceInventoryProducts", serve: (*Handler).serveDeviceInvProductsList},
		{method: http.MethodGet, path: "/v1/devices/{ref}/inventory/patches", operationID: "listDeviceInventoryPatches", serve: (*Handler).serveDeviceInvPatchesList},
	}
}

func parseOSType(s string) (adapter.CustomParamOSType, bool) {
	switch s {
	case "android":
		return adapter.CustomParamOSTypeAndroid, true
	case "ios":
		return adapter.CustomParamOSTypeIOS, true
	default:
		return 0, false
	}
}

func (b setListTagsBody) toMutations() []adapter.ListItemTagMutation {
	items := make([]adapter.ListItemTagMutation, 0, len(b.Items))
	for _, item := range b.Items {
		mutation := adapter.ListItemTagMutation{}
		if item.StringID != nil {
			mutation.StringID = *item.StringID
		}
		if item.IntID != nil {
			id := *item.IntID
			mutation.IntID = &id
		}
		for _, change := range item.Changes {
			set := true
			if change.Set != nil {
				set = *change.Set
			}
			mutation.Changes = append(mutation.Changes, adapter.TagMutation{Value: change.Value, Set: set})
		}
		if len(item.Tags) > 0 {
			for _, tag := range item.Tags {
				mutation.Changes = append(mutation.Changes, adapter.TagMutation{Value: tag, Set: true})
			}
		}
		items = append(items, mutation)
	}
	return items
}

type setListTagsBody struct {
	ListID      string            `json:"list_id"`
	FullReplace bool              `json:"full_replace,omitempty"`
	Items       []listItemTagBody `json:"items"`
}

type tagChangeBody struct {
	Value string `json:"value"`
	Set   *bool  `json:"set,omitempty"`
}

type listItemTagBody struct {
	StringID *string         `json:"string_id,omitempty"`
	IntID    *int            `json:"int_id,omitempty"`
	Changes  []tagChangeBody `json:"changes,omitempty"`
	Tags     []string        `json:"tags,omitempty"`
}

type tagRuleBody struct {
	DisplayName string         `json:"display_name"`
	Enabled     bool           `json:"enabled"`
	Query       string         `json:"query"`
	Custom      map[string]any `json:"custom,omitempty"`
}

type tagRuleCancelBody struct {
	ActionGUID string `json:"action_guid"`
}

type hostsTagsBody struct {
	DeviceRefs []string `json:"device_refs"`
}

type customParamsBody struct {
	Enabled      bool                 `json:"enabled"`
	ControlModes int                  `json:"control_modes"`
	Params       []customParamDefBody `json:"params"`
}

type customParamValueBody struct {
	CustomParamID  int    `json:"custom_param_id"`
	TextValue      string `json:"text_value"`
	SelectOptionID int    `json:"select_option_id"`
}

type tagValueBody struct {
	Tag string `json:"tag"`
}

type tagRenameBody struct {
	OldTag string `json:"old_tag"`
	NewTag string `json:"new_tag"`
}

func (b customParamsBody) toNative() (adapter.CustomParamsSettings, []adapter.CustomParamDef) {
	settings := adapter.CustomParamsSettings{Enabled: b.Enabled, ControlModes: b.ControlModes}
	params := make([]adapter.CustomParamDef, len(b.Params))
	for i, p := range b.Params {
		def := adapter.CustomParamDef{ID: p.ID, Name: p.Name, IsImportant: p.IsImportant, Type: adapter.CustomParamType(p.Type)}
		for _, o := range p.SelectOptions {
			def.SelectOptions = append(def.SelectOptions, adapter.CustomParamOption{ID: o.ID, Name: o.Name, Priority: o.Priority})
		}
		params[i] = def
	}
	return settings, params
}

type tagsDeleteBody struct {
	Tags []string `json:"tags"`
}

type customParamDefBody struct {
	ID            *int                    `json:"id,omitempty"`
	Name          string                  `json:"name"`
	IsImportant   bool                    `json:"is_important"`
	Type          int                     `json:"type"`
	SelectOptions []customParamOptionBody `json:"select_options,omitempty"`
}

type customParamOptionBody struct {
	ID       *int   `json:"id,omitempty"`
	Name     string `json:"name"`
	Priority int    `json:"priority"`
}
