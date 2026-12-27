package httpapi

import (
	"context"
	"encoding/binary"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func w1ClosureRoutes() []route {
	return []route{
		{method: http.MethodPost, path: "/v1/move-rules", operationID: "createMoveRule", serve: (*Handler).serveMoveRuleCreate},
		{method: http.MethodPost, path: "/v1/move-rules/preview", operationID: "previewCreateMoveRule", serve: (*Handler).serveMoveRuleCreatePreview},
		{method: http.MethodPatch, path: "/v1/move-rules/{ref}", operationID: "updateMoveRule", serve: (*Handler).serveMoveRuleUpdate},
		{method: http.MethodPatch, path: "/v1/move-rules/{ref}/preview", operationID: "previewUpdateMoveRule", serve: (*Handler).serveMoveRuleUpdatePreview},
		{method: http.MethodPatch, path: "/v1/move-rules", operationID: "updateMoveRules", serve: (*Handler).serveMoveRulesUpdate},
		{method: http.MethodPatch, path: "/v1/move-rules/preview", operationID: "previewUpdateMoveRules", serve: (*Handler).serveMoveRulesUpdatePreview},
		{method: http.MethodPost, path: "/v1/move-rules/order", operationID: "setMoveRuleOrder", serve: (*Handler).serveMoveRuleOrder},
		{method: http.MethodPost, path: "/v1/move-rules/execute", operationID: "executeMoveRulesNow", serve: (*Handler).serveMoveRulesExecute},
		{method: http.MethodGet, path: "/v1/scan-ranges", operationID: "listScanRanges", serve: (*Handler).serveScanRangesList},
		{method: http.MethodPost, path: "/v1/scan-ranges", operationID: "createScanRange", serve: (*Handler).serveScanRangeCreate},
		{method: http.MethodPost, path: "/v1/scan-ranges/preview", operationID: "previewCreateScanRange", serve: (*Handler).serveScanRangeCreatePreview},
		{method: http.MethodPatch, path: "/v1/scan-ranges/{ref}", operationID: "updateScanRange", serve: (*Handler).serveScanRangeUpdate},
		{method: http.MethodPatch, path: "/v1/scan-ranges/{ref}/preview", operationID: "previewUpdateScanRange", serve: (*Handler).serveScanRangeUpdatePreview},
		{method: http.MethodPost, path: "/v1/scan-ranges/notify", operationID: "notifyScanTask", serve: (*Handler).serveScanRangeNotify},
		{method: http.MethodPost, path: "/v1/networks", operationID: "createNetwork", serve: (*Handler).serveNetworkCreate},
		{method: http.MethodPost, path: "/v1/networks/preview", operationID: "previewCreateNetwork", serve: (*Handler).serveNetworkCreatePreview},
		{method: http.MethodPatch, path: "/v1/networks/{ref}", operationID: "updateNetwork", serve: (*Handler).serveNetworkUpdate},
		{method: http.MethodPatch, path: "/v1/networks/{ref}/preview", operationID: "previewUpdateNetwork", serve: (*Handler).serveNetworkUpdatePreview},
		{method: http.MethodPost, path: "/v1/subnets", operationID: "createSubnet", serve: (*Handler).serveSubnetCreate},
		{method: http.MethodPost, path: "/v1/subnets/preview", operationID: "previewCreateSubnet", serve: (*Handler).serveSubnetCreatePreview},
		{method: http.MethodPatch, path: "/v1/subnets", operationID: "updateSubnet", serve: (*Handler).serveSubnetUpdate},
		{method: http.MethodDelete, path: "/v1/subnets", operationID: "deleteSubnet", serve: (*Handler).serveSubnetDelete},
		{method: http.MethodGet, path: "/v1/ad/ous/{ref}/children", operationID: "listAdChildOUs", serve: (*Handler).serveAdChildOUsList},
		{method: http.MethodGet, path: "/v1/ad/ous/{ref}/computers", operationID: "listAdChildComputers", serve: (*Handler).serveAdChildComputersList},
		{method: http.MethodGet, path: "/v1/ad/groups", operationID: "listAdGroups", serve: (*Handler).serveAdGroupsList},
		{method: http.MethodPatch, path: "/v1/ad/ous/{ref}", operationID: "updateAdOU", serve: (*Handler).serveAdOUUpdate},
		{method: http.MethodPost, path: "/v1/ad/ous", operationID: "createAdOU", serve: (*Handler).serveAdOUCreate},
		{method: http.MethodPost, path: "/v1/ad/ous/delete", operationID: "deleteAdOU", serve: (*Handler).serveAdOUDelete},
		{method: http.MethodGet, path: "/v1/tag-rules/{ref}", operationID: "getTagRule", serve: (*Handler).serveTagRuleGet},
		{method: http.MethodPatch, path: "/v1/tag-rules/{ref}", operationID: "updateTagRule", serve: (*Handler).serveTagRuleUpdate},
		{method: http.MethodPatch, path: "/v1/tag-rules/{ref}/preview", operationID: "previewUpdateTagRule", serve: (*Handler).serveTagRuleUpdatePreview},
		{method: http.MethodPost, path: "/v1/tag-rules/{ref}/execute", operationID: "executeTagRule", serve: (*Handler).serveTagRuleExecute},
		{method: http.MethodPost, path: "/v1/tag-rules/cancel", operationID: "cancelTagRuleAction", serve: (*Handler).serveTagRuleCancel},
		{method: http.MethodPost, path: "/v1/devices/tags", operationID: "getHostsTags", serve: (*Handler).serveHostsTags},
		{method: http.MethodGet, path: "/v1/custom-params/{ref}", operationID: "getCustomParams", serve: (*Handler).serveCustomParamsGet},
		{method: http.MethodPatch, path: "/v1/custom-params/{ref}", operationID: "setCustomParams", serve: (*Handler).serveCustomParamsSet},
		{method: http.MethodGet, path: "/v1/mobile/devices/{ref}/custom-params", operationID: "getCustomParamValues", serve: (*Handler).serveCustomParamValuesGet},
		{method: http.MethodPatch, path: "/v1/mobile/devices/{ref}/custom-params", operationID: "setCustomParamValues", serve: (*Handler).serveCustomParamValuesSet},
		{method: http.MethodGet, path: "/v1/devices/{ref}/keys", operationID: "getDeviceKeys", serve: (*Handler).serveDeviceKeysGet},
		{method: http.MethodGet, path: "/v1/inventory/removed-device-keys", operationID: "listRemovedDeviceKeys", serve: (*Handler).serveRemovedDeviceKeysList},
		{method: http.MethodGet, path: "/v1/inventory/hardware/objects/{ref}", operationID: "getHardwareInventoryObject", serve: (*Handler).serveHWInvObjectGet},
	}
}

func (h *Handler) authorizeWrite(w *responseWriter, r *http.Request, requestID string, desc adapter.OperationDescriptor) bool {
	if policy := h.effectivePolicy(); policy != nil {
		if err := policy.Authorize(r.Context(), adapter.Intent{Operation: desc.ID, Impact: desc.Impact, TargetGeneration: h.client.TargetGeneration(), TargetCount: 1}); err != nil {
			WriteProblem(w, http.StatusForbidden, string(adapter.ErrForbidden), "Operation is not authorized", requestID, "", nil)
			return false
		}
	}
	return true
}

func (h *Handler) serveWriteBody(w *responseWriter, r *http.Request, requestID, openAPIID string, decode func() bool, mutate func(ctx context.Context) (any, int, error)) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !decode() {
		return
	}
	// POST-body reads (ImpactRead descriptors served via serveWriteBody):
	// a failed read has no ambiguous write outcome, so surface the honest
	// mapped problem instead of the write pipeline's outcome_unknown.
	if desc.Impact == adapter.ImpactRead {
		release, ok := h.acquire(w, r, requestID)
		if !ok {
			return
		}
		payload, status, err := mutate(r.Context())
		release()
		if err != nil {
			h.writeOperationError(w, requestID, err)
			return
		}
		if status == 0 {
			status = http.StatusOK
		}
		h.writeJSONResult(w, requestID, status, payload)
		return
	}
	executeWritePipeline(w, r, requestID, "", WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			payload, status, err := mutate(ctx)
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return payload, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, status, nil
		},
	})
}

func (h *Handler) serveWritePreview(w *responseWriter, r *http.Request, requestID, openAPIID string, decode func() bool, proposed any) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	if !decode() {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", nil, proposed, nil, nil, nil)
}

// --- Move rules ---

type moveRuleBody struct {
	ID         *int           `json:"id,omitempty"`
	GroupID    *int           `json:"group_id,omitempty"`
	Name       *string        `json:"name,omitempty"`
	Enabled    *bool          `json:"enabled,omitempty"`
	AutoDelete *bool          `json:"auto_delete,omitempty"`
	Options    *int           `json:"options,omitempty"`
	Type       *int           `json:"type,omitempty"`
	Query      *string        `json:"query,omitempty"`
	Custom     map[string]any `json:"custom,omitempty"`
}

func (b moveRuleBody) toInput() adapter.MoveRuleInput {
	return adapter.MoveRuleInput{
		ID: b.ID, GroupID: b.GroupID, Name: b.Name, Enabled: b.Enabled, AutoDelete: b.AutoDelete,
		Options: b.Options, Type: b.Type, Query: b.Query, Custom: b.Custom,
	}
}

func (h *Handler) serveMoveRuleCreate(w *responseWriter, r *http.Request, requestID string) {
	var body moveRuleBody
	h.serveWriteBody(w, r, requestID, "createMoveRule", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Discovery().CreateMoveRule(ctx, body.toInput())
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindMoveRule, id)
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": id, "ref": ref.String()}, http.StatusCreated, nil
	})
}

func (h *Handler) serveMoveRuleCreatePreview(w *responseWriter, r *http.Request, requestID string) {
	var body moveRuleBody
	h.serveWritePreview(w, r, requestID, "createMoveRule", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, body)
}

func (h *Handler) serveMoveRuleUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/move-rules/{ref}", r.URL.Path)
	var body moveRuleBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateMoveRule")
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindMoveRule)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindMoveRule)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			rule, err := h.client.Discovery().GetMoveRule(ctx, id)
			if err != nil {
				return adapter.ETag{}, err
			}
			return adapter.NewFingerprintETag(rule)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindMoveRule)
			if !ok {
				return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			if err := h.client.Discovery().UpdateMoveRule(ctx, id, body.toInput()); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"updated": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveMoveRuleUpdatePreview(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/move-rules/{ref}/preview", r.URL.Path)
	var body moveRuleBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateMoveRule")
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", map[string]any{"ref": raw}, body, nil, nil, nil)
}

type moveRulesUpdateBody struct {
	Rules []moveRuleBody `json:"rules"`
}

func (h *Handler) serveMoveRulesUpdate(w *responseWriter, r *http.Request, requestID string) {
	var body moveRulesUpdateBody
	h.serveWriteBody(w, r, requestID, "updateMoveRules", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		rules := make([]adapter.MoveRuleInput, len(body.Rules))
		for i, rule := range body.Rules {
			rules[i] = rule.toInput()
		}
		if err := h.client.Discovery().UpdateMoveRules(ctx, rules); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": len(body.Rules)}, http.StatusOK, nil
	})
}

func (h *Handler) serveMoveRulesUpdatePreview(w *responseWriter, r *http.Request, requestID string) {
	var body moveRulesUpdateBody
	h.serveWritePreview(w, r, requestID, "updateMoveRules", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, body)
}

type moveRulesOrderBody struct {
	RuleIDs []int `json:"rule_ids"`
}

func (h *Handler) serveMoveRuleOrder(w *responseWriter, r *http.Request, requestID string) {
	var body moveRulesOrderBody
	h.serveWriteBody(w, r, requestID, "setMoveRuleOrder", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Discovery().SetMoveRuleOrder(ctx, body.RuleIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ordered": len(body.RuleIDs)}, http.StatusOK, nil
	})
}

type moveRulesExecuteBody struct {
	GroupID int   `json:"group_id"`
	RuleIDs []int `json:"rule_ids"`
	Options int   `json:"options,omitempty"`
}

func (h *Handler) serveMoveRulesExecute(w *responseWriter, r *http.Request, requestID string) {
	var body moveRulesExecuteBody
	h.serveWriteBody(w, r, requestID, "executeMoveRulesNow", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		guid, err := h.client.Discovery().ExecuteMoveRulesNow(ctx, body.GroupID, body.RuleIDs, body.Options)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"action_guid": guid}, http.StatusAccepted, nil
	})
}

// --- Scan ranges ---

type scanIntervalBody struct {
	IsSubnet   bool   `json:"is_subnet"`
	MaskOrLow  uint32 `json:"mask_or_low"`
	SubnetOrHi uint32 `json:"subnet_or_hi"`
}

type scanRangeBody struct {
	Name        *string            `json:"name,omitempty"`
	LifetimeSec *int               `json:"lifetime_sec,omitempty"`
	ScanEnabled *bool              `json:"scan_enabled,omitempty"`
	Intervals   []scanIntervalBody `json:"intervals,omitempty"`
}

func (b scanRangeBody) toInput() adapter.ScanRangeInput {
	in := adapter.ScanRangeInput{Name: b.Name, LifetimeSec: b.LifetimeSec, ScanEnabled: b.ScanEnabled}
	if b.Intervals != nil {
		in.Intervals = make([]adapter.ScanInterval, len(b.Intervals))
		for i, it := range b.Intervals {
			in.Intervals[i] = adapter.ScanInterval{IsSubnet: it.IsSubnet, MaskOrLow: it.MaskOrLow, SubnetOrHi: it.SubnetOrHi}
		}
	}
	return in
}

func (h *Handler) serveScanRangesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListScanRanges(ctx)
	})
}

func (h *Handler) serveScanRangeCreate(w *responseWriter, r *http.Request, requestID string) {
	var body scanRangeBody
	h.serveWriteBody(w, r, requestID, "createScanRange", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		res, err := h.client.Discovery().CreateScanRange(ctx, body.toInput())
		if err != nil {
			return nil, 0, err
		}
		payload := map[string]any{"id": res.ID}
		if len(res.InvalidIntervals) > 0 {
			payload["invalid_intervals"] = res.InvalidIntervals
		}
		return payload, http.StatusCreated, nil
	})
}

func (h *Handler) serveScanRangeCreatePreview(w *responseWriter, r *http.Request, requestID string) {
	var body scanRangeBody
	h.serveWritePreview(w, r, requestID, "createScanRange", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, body)
}

func (h *Handler) serveScanRangeUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/scan-ranges/{ref}", r.URL.Path)
	var body scanRangeBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateScanRange")
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindScanRange)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindScanRange)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			cur, err := h.client.Discovery().GetScanRange(ctx, id)
			if err != nil {
				return adapter.ETag{}, err
			}
			return adapter.NewFingerprintETag(cur)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindScanRange)
			if !ok {
				return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			res, err := h.client.Discovery().UpdateScanRange(ctx, id, body.toInput())
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			payload := map[string]any{"updated": res.Updated}
			if len(res.InvalidIntervals) > 0 {
				payload["invalid_intervals"] = res.InvalidIntervals
			}
			return payload, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveScanRangeUpdatePreview(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/scan-ranges/{ref}/preview", r.URL.Path)
	var body scanRangeBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateScanRange")
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", map[string]any{"ref": raw}, body, nil, nil, nil)
}

func (h *Handler) serveScanRangeNotify(w *responseWriter, r *http.Request, requestID string) {
	h.serveWriteBody(w, r, requestID, "notifyScanTask", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		if err := h.client.Discovery().NotifyScanTask(ctx); err != nil {
			return nil, 0, err
		}
		return map[string]any{"notified": true}, http.StatusOK, nil
	})
}

// --- Networks ---

type networkCreateBody struct {
	Name string `json:"name"`
}

type networkUpdateBody struct {
	Name         *string  `json:"name,omitempty"`
	EnableAutoUA *bool    `json:"enable_auto_ua,omitempty"`
	Locations    []string `json:"locations,omitempty"`
}

func (h *Handler) serveNetworkCreate(w *responseWriter, r *http.Request, requestID string) {
	var body networkCreateBody
	h.serveWriteBody(w, r, requestID, "createNetwork", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Discovery().CreateNetwork(ctx, body.Name)
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindNlaNetwork, id)
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": id, "ref": ref.String()}, http.StatusCreated, nil
	})
}

func (h *Handler) serveNetworkCreatePreview(w *responseWriter, r *http.Request, requestID string) {
	var body networkCreateBody
	h.serveWritePreview(w, r, requestID, "createNetwork", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, body)
}

func (h *Handler) serveNetworkUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/networks/{ref}", r.URL.Path)
	var body networkUpdateBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateNetwork")
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindNlaNetwork)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindNlaNetwork)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			net, found, err := h.client.Discovery().GetNetwork(ctx, id)
			if err != nil {
				return adapter.ETag{}, err
			}
			if !found {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			return adapter.NewFingerprintETag(net)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindNlaNetwork)
			if !ok {
				return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			in := adapter.NetworkInput{ID: id, Name: body.Name, EnableAutoUA: body.EnableAutoUA, Locations: body.Locations}
			if err := h.client.Discovery().UpdateNetwork(ctx, in); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"updated": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveNetworkUpdatePreview(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/networks/{ref}/preview", r.URL.Path)
	var body networkUpdateBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateNetwork")
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", map[string]any{"ref": raw}, body, nil, nil, nil)
}

// --- Subnets ---

type subnetBody struct {
	CIDR    string  `json:"cidr"`
	Name    *string `json:"name,omitempty"`
	Comment *string `json:"comment,omitempty"`
}

func encodeCIDR(prefix netip.Prefix) (subnet, mask uint32, err error) {
	if !prefix.IsValid() || !prefix.Addr().Is4() {
		return 0, 0, fmt.Errorf("expected valid IPv4 CIDR")
	}
	bits := prefix.Bits()
	var maskBE uint32
	if bits > 0 {
		maskBE = ^uint32(0) << (32 - bits)
	}
	var mb [4]byte
	binary.BigEndian.PutUint32(mb[:], maskBE)
	mask = binary.LittleEndian.Uint32(mb[:])
	masked := prefix.Masked().Addr().As4()
	subnet = binary.LittleEndian.Uint32(masked[:])
	return subnet, mask, nil
}

func subnetFromBody(b subnetBody) (uint32, uint32, adapter.SubnetSettings, error) {
	prefix, err := netip.ParsePrefix(b.CIDR)
	if err != nil {
		return 0, 0, adapter.SubnetSettings{}, &adapter.Error{Code: adapter.ErrInvalidRequest, Message: "cidr must be an IPv4 CIDR"}
	}
	subnet, mask, err := encodeCIDR(prefix)
	if err != nil {
		return 0, 0, adapter.SubnetSettings{}, &adapter.Error{Code: adapter.ErrInvalidRequest, Message: "cidr must be an IPv4 CIDR"}
	}
	return subnet, mask, adapter.SubnetSettings{IPAddress: &subnet, Mask: &mask, Name: b.Name, Comment: b.Comment}, nil
}

func (h *Handler) serveSubnetCreate(w *responseWriter, r *http.Request, requestID string) {
	var body subnetBody
	h.serveWriteBody(w, r, requestID, "createSubnet", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		_, _, settings, err := subnetFromBody(body)
		if err != nil {
			return nil, 0, err
		}
		name, err := h.client.Discovery().CreateSubnet(ctx, settings)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"name": name}, http.StatusCreated, nil
	})
}

func (h *Handler) serveSubnetCreatePreview(w *responseWriter, r *http.Request, requestID string) {
	var body subnetBody
	h.serveWritePreview(w, r, requestID, "createSubnet", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, body)
}

func (h *Handler) serveSubnetUpdate(w *responseWriter, r *http.Request, requestID string) {
	var body subnetBody
	h.serveWriteBody(w, r, requestID, "updateSubnet", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		ipLE, maskLE, settings, err := subnetFromBody(body)
		if err != nil {
			return nil, 0, err
		}
		settings.IPAddress = nil
		settings.Mask = nil
		name, err := h.client.Discovery().UpdateSubnet(ctx, ipLE, maskLE, settings)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"name": name}, http.StatusOK, nil
	})
}

func (h *Handler) serveSubnetDelete(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		CIDR string `json:"cidr"`
	}
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteSubnet")
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	ipLE, maskLE, _, err := subnetFromBody(subnetBody{CIDR: body.CIDR})
	if err != nil {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), err.Error(), requestID, "cidr", nil)
		return
	}
	executeWritePipeline(w, r, requestID, body.CIDR, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			if err := h.client.Discovery().DeleteSubnet(ctx, ipLE, maskLE); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"deleted": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

// --- AD ---

func (h *Handler) serveAdChildOUsList(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/ad/ous/{ref}/children", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindAdOU)
	if !ok {
		// Root OU id 0 is encoded as plain "0" for listing convenience.
		if raw != "0" {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return
		}
		id = 0
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListAdChildOUs(ctx, id)
	})
}

func (h *Handler) serveAdChildComputersList(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/ad/ous/{ref}/computers", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindAdOU)
	if !ok {
		if raw != "0" {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return
		}
		id = 0
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListAdChildComputers(ctx, id)
	})
}

func (h *Handler) serveAdGroupsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListAdGroups(ctx)
	})
}

type adOUUpdateBody struct {
	EnableAdScan *int `json:"enable_ad_scan,omitempty"`
}

func (h *Handler) serveAdOUUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/ad/ous/{ref}", r.URL.Path)
	var body adOUUpdateBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateAdOU")
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	if body.EnableAdScan == nil {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "enable_ad_scan is required", requestID, "enable_ad_scan", nil)
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool {
			if ref == "0" {
				return true
			}
			_, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindAdOU)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id := 0
			if ref != "0" {
				v, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindAdOU)
				if !ok {
					return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
				}
				id = v
			}
			ou, err := h.client.Discovery().GetAdOU(ctx, id)
			if err != nil {
				return adapter.ETag{}, err
			}
			return adapter.NewFingerprintETag(ou)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id := 0
			if raw != "0" {
				v, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindAdOU)
				if !ok {
					return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
				}
				id = v
			}
			if err := h.client.Discovery().UpdateAdOU(ctx, id, *body.EnableAdScan); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"updated": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

type adOUCreateBody struct {
	ObjectGUID string `json:"object_guid"`
	ParentGUID string `json:"parent_guid,omitempty"`
}

func (h *Handler) serveAdOUCreate(w *responseWriter, r *http.Request, requestID string) {
	var body adOUCreateBody
	h.serveWriteBody(w, r, requestID, "createAdOU", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Discovery().CreateAdOU(ctx, body.ObjectGUID, body.ParentGUID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"created": true, "object_guid": body.ObjectGUID}, http.StatusCreated, nil
	})
}

type adOUDeleteBody struct {
	ObjectGUID string `json:"object_guid"`
}

func (h *Handler) serveAdOUDelete(w *responseWriter, r *http.Request, requestID string) {
	var body adOUDeleteBody
	h.serveWriteBody(w, r, requestID, "deleteAdOU", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Discovery().DeleteAdOU(ctx, body.ObjectGUID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"deleted": true}, http.StatusOK, nil
	})
}

// --- Tag rules: get/update/execute/cancel, hosts tags ---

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

type tagRuleBody struct {
	DisplayName string         `json:"display_name"`
	Enabled     bool           `json:"enabled"`
	Query       string         `json:"query"`
	Custom      map[string]any `json:"custom,omitempty"`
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

type tagRuleCancelBody struct {
	ActionGUID string `json:"action_guid"`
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

type hostsTagsBody struct {
	DeviceRefs []string `json:"device_refs"`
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

type customParamOptionBody struct {
	ID       *int   `json:"id,omitempty"`
	Name     string `json:"name"`
	Priority int    `json:"priority"`
}

type customParamDefBody struct {
	ID            *int                    `json:"id,omitempty"`
	Name          string                  `json:"name"`
	IsImportant   bool                    `json:"is_important"`
	Type          int                     `json:"type"`
	SelectOptions []customParamOptionBody `json:"select_options,omitempty"`
}

type customParamsBody struct {
	Enabled      bool                 `json:"enabled"`
	ControlModes int                  `json:"control_modes"`
	Params       []customParamDefBody `json:"params"`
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

type customParamValueBody struct {
	CustomParamID  int    `json:"custom_param_id"`
	TextValue      string `json:"text_value"`
	SelectOptionID int    `json:"select_option_id"`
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

func (h *Handler) serveDeviceKeysGet(w *responseWriter, r *http.Request, requestID string) {
	raw, ok := pathRef("/v1/devices/{ref}/keys", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	ref, ok := h.client.VerifyDeviceRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Inventory().DeviceKeys(ctx, ref)
	})
}

func (h *Handler) serveRemovedDeviceKeysList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Inventory().RemovedDeviceKeys(ctx)
	})
}

func (h *Handler) serveHWInvObjectGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/inventory/hardware/objects/{ref}", adapter.RefKindHWInvObj, func(ctx context.Context, id int) (any, error) {
		return h.client.Inventory().HardwareObject(ctx, id)
	})
}
