package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func w1ExtRoutes() []route {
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

func (h *Handler) writeJSONResult(w *responseWriter, requestID string, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		w.writeError = true
	}
}

func (h *Handler) serveReadNoBody(w *responseWriter, r *http.Request, requestID string, fn func(context.Context) (any, error)) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid_request", "Read request does not accept a body", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	out, err := fn(r.Context())
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, map[string]any{"items": out})
}

func (h *Handler) serveReadByIntRef(w *responseWriter, r *http.Request, requestID, pattern string, kind adapter.RefKind, fn func(context.Context, int) (any, error)) {
	h.serveReadByIntRefETag(w, r, requestID, pattern, kind, fn, false)
}

func (h *Handler) serveReadByIntRefETag(w *responseWriter, r *http.Request, requestID, pattern string, kind adapter.RefKind, fn func(context.Context, int) (any, error), emitETag bool) {
	raw, ok := pathRef(pattern, r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	id, ok := h.client.VerifyIntResourceRef(raw, kind)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	out, err := fn(r.Context(), id)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	if emitETag {
		h.writeJSONWithFingerprintETag(w, requestID, http.StatusOK, out)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, out)
}

func (h *Handler) writeJSONWithFingerprintETag(w *responseWriter, requestID string, status int, payload any) {
	tag, err := adapter.NewFingerprintETag(payload)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	out := enrichWithETag(payload, tag.HeaderValue())
	h.writeJSONWithETag(w, status, tag.HeaderValue(), out)
}

func enrichWithETag(payload any, etag string) any {
	raw, err := json.Marshal(payload)
	if err != nil {
		return payload
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return payload
	}
	m["etag"] = etag
	return m
}

func (h *Handler) serveDeleteByIntRef(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind, fn func(context.Context, int) error) {
	h.serveDeleteByIntRefWithResolve(w, r, requestID, pattern, openAPIID, kind, nil, fn)
}

func (h *Handler) serveDeleteByIntRefWithResolve(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind, resolve func(context.Context, int) (adapter.ETag, error), fn func(context.Context, int) error) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	raw, _ := pathRef(pattern, r.URL.Path)
	var resolveFn func(context.Context, string) (adapter.ETag, error)
	if resolve != nil {
		resolveFn = func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, kind)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			return resolve(ctx, id)
		}
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration:   h.client.TargetGeneration(),
		KSCAccount:         h.kscAccount,
		AsyncActionMaxWait: h.asyncActionMaxWait,
		Descriptor:         desc,
		Policy:             h.effectivePolicy(),
		AuditSink:          h.auditSink,
		Logger:             h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyIntResourceRef(ref, kind)
			return ok
		},
		Resolve: resolveFn,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, ok := h.client.VerifyIntResourceRef(raw, kind)
			if !ok {
				return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			if err := fn(ctx, id); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"deleted": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveDeleteByIntRefPreview(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind) {
	h.serveDeleteByIntRefPreviewWithResolve(w, r, requestID, pattern, openAPIID, kind, nil, nil)
}

func (h *Handler) serveDeleteByIntRefPreviewWithResolve(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind, resolve func(context.Context, int) (any, adapter.ETag, error), risks []adapter.RiskItem) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	raw, ok := pathRef(pattern, r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	id, ok := h.client.VerifyIntResourceRef(raw, kind)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	var (
		current  any
		etag     string
		unknowns []string
	)
	if resolve != nil {
		cur, tag, err := resolve(r.Context(), id)
		if err != nil {
			h.writeOperationError(w, requestID, err)
			return
		}
		current = cur
		etag = tag.HeaderValue()
	} else {
		unknowns = []string{"delete_may_no_op_on_missing_native_id"}
	}
	count := 1
	h.writePreviewCtx(r.Context(), w, requestID, desc, etag, current, map[string]any{"ref": raw, "action": "delete"}, &count, risks, unknowns)
}

// --- Tags handlers ---

func (h *Handler) serveTagsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Tags().List(ctx)
	})
}

type tagValueBody struct {
	Tag string `json:"tag"`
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

type tagRenameBody struct {
	OldTag string `json:"old_tag"`
	NewTag string `json:"new_tag"`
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

type tagsDeleteBody struct {
	Tags []string `json:"tags"`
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

func (h *Handler) serveMoveRulesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListMoveRules(ctx)
	})
}

func (h *Handler) serveMoveRuleGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/move-rules/{ref}", adapter.RefKindMoveRule, func(ctx context.Context, id int) (any, error) {
		return h.client.Discovery().GetMoveRule(ctx, id)
	})
}

func (h *Handler) serveMoveRuleDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/move-rules/{ref}", "deleteMoveRule", adapter.RefKindMoveRule, h.client.Discovery().DeleteMoveRule)
}

func (h *Handler) serveMoveRuleDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreview(w, r, requestID, "/v1/move-rules/{ref}/preview", "deleteMoveRule", adapter.RefKindMoveRule)
}

func (h *Handler) serveScanRangeGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/scan-ranges/{ref}", adapter.RefKindScanRange, func(ctx context.Context, id int) (any, error) {
		return h.client.Discovery().GetScanRange(ctx, id)
	})
}

func (h *Handler) serveScanRangeDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/scan-ranges/{ref}", "deleteScanRange", adapter.RefKindScanRange, h.client.Discovery().DeleteScanRange)
}

func (h *Handler) serveScanRangeDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreview(w, r, requestID, "/v1/scan-ranges/{ref}/preview", "deleteScanRange", adapter.RefKindScanRange)
}

func (h *Handler) serveNetworksList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListNetworks(ctx)
	})
}

func (h *Handler) serveNetworkGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/networks/{ref}", adapter.RefKindNlaNetwork, func(ctx context.Context, id int) (any, error) {
		net, found, err := h.client.Discovery().GetNetwork(ctx, id)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, &adapter.Error{Code: adapter.ErrNotFound, Message: "network not found"}
		}
		return net, nil
	})
}

func (h *Handler) serveNetworkDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/networks/{ref}", "deleteNetwork", adapter.RefKindNlaNetwork, h.client.Discovery().DeleteNetwork)
}

func (h *Handler) serveNetworkDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreview(w, r, requestID, "/v1/networks/{ref}/preview", "deleteNetwork", adapter.RefKindNlaNetwork)
}

func (h *Handler) serveAdOUGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/ad/ous/{ref}", adapter.RefKindAdOU, func(ctx context.Context, id int) (any, error) {
		return h.client.Discovery().GetAdOU(ctx, id)
	})
}

// --- Inventory handlers ---

func (h *Handler) serveInvProductsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Inventory().Products(ctx)
	})
}

func (h *Handler) serveInvPatchesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Inventory().Patches(ctx)
	})
}

func (h *Handler) serveObservedAppsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Inventory().ObservedApps(ctx)
	})
}

func (h *Handler) serveCompetitorInisList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Inventory().CompetitorIniFiles(ctx, "")
	})
}

func (h *Handler) serveHWInvRulesGet(w *responseWriter, r *http.Request, requestID string) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid_request", "Read request does not accept a body", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	out, err := h.client.Inventory().HardwareRules(r.Context())
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, out)
}

func (h *Handler) serveHWInvColumnsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Inventory().HardwareColumns(ctx)
	})
}

func (h *Handler) serveDeviceInvProductsList(w *responseWriter, r *http.Request, requestID string) {
	raw, ok := pathRef("/v1/devices/{ref}/inventory/products", r.URL.Path)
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
	items, err := h.client.Inventory().DeviceProducts(r.Context(), ref)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) serveDeviceInvPatchesList(w *responseWriter, r *http.Request, requestID string) {
	raw, ok := pathRef("/v1/devices/{ref}/inventory/patches", r.URL.Path)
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
	items, err := h.client.Inventory().DevicePatches(r.Context(), ref)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, map[string]any{"items": items})
}
