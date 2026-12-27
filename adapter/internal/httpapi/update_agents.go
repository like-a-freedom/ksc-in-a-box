package httpapi

import (
	"context"
	"net/http"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveUpdateAgentsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Delivery().ListUpdateAgents(ctx)
		return items, err
	})
}

func (h *Handler) serveUpdateAgentsAutoAssignGet(w *responseWriter, r *http.Request, requestID string) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid_request", "Read request does not accept a body", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	enabled, err := h.client.Delivery().UpdateAgentsAutoAssign(r.Context())
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONWithFingerprintETag(w, requestID, http.StatusOK, map[string]any{"enabled": enabled})
}

func (h *Handler) serveUpdateAgentsAutoAssignPreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("setUpdateAgentsAutoAssign")
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if r.ContentLength > 0 {
		if !h.decodeStrictBody(w, r, requestID, &req) {
			return
		}
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	enabled, err := h.client.Delivery().UpdateAgentsAutoAssign(r.Context())
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	cur := map[string]any{"enabled": enabled}
	tag, err := adapter.NewFingerprintETag(cur)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	proposed := map[string]any{"action": "set_auto_assign"}
	if req.Enabled != nil {
		proposed["enabled"] = *req.Enabled
	}
	risks := []adapter.RiskItem{{Code: "server_wide_setting", Message: "Changes automatic update agent assignment across the Administration Server"}}
	h.writePreviewCtx(r.Context(), w, requestID, desc, tag.HeaderValue(), cur, proposed, nil, risks, nil)
}

func (h *Handler) serveUpdateAgentsAutoAssignSet(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("setUpdateAgentsAutoAssign")
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if policy := h.effectivePolicy(); policy != nil {
		if err := policy.Authorize(r.Context(), adapter.Intent{Operation: desc.ID, Impact: desc.Impact, TargetGeneration: h.client.TargetGeneration(), TargetCount: 1}); err != nil {
			WriteProblem(w, http.StatusForbidden, string(adapter.ErrForbidden), "Operation is disabled by policy", requestID, "", nil)
			return
		}
	}
	if !h.decodeStrictBody(w, r, requestID, &req) {
		return
	}
	if req.Enabled == nil {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "enabled is required", requestID, "enabled", nil)
		return
	}
	executeWritePipeline(w, r, requestID, "", WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		Resolve: func(ctx context.Context, _ string) (adapter.ETag, error) {
			enabled, err := h.client.Delivery().UpdateAgentsAutoAssign(ctx)
			if err != nil {
				return adapter.ETag{}, err
			}
			return adapter.NewFingerprintETag(map[string]any{"enabled": enabled})
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			if err := h.client.Delivery().SetUpdateAgentsAutoAssign(ctx, *req.Enabled); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			newTag, _ := adapter.NewFingerprintETag(map[string]any{"enabled": *req.Enabled})
			return map[string]any{"operation": string(desc.ID), "outcome": adapter.OutcomeSucceeded, "enabled": *req.Enabled}, newTag.HeaderValue(), adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveGetDefaultUpdateAgentRegistrationInfo(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetDefaultUpdateAgentRegistrationInfo(ctx)
	})
}

func (h *Handler) serveRegisterUpdateAgent(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Info map[string]any `json:"info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "registerUpdateAgent", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().RegisterUpdateAgent(ctx, body.Info); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveModifyUpdateAgent(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UaHostID string         `json:"ua_host_id"`
		Info     map[string]any `json:"info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "modifyUpdateAgent", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ModifyUpdateAgent(ctx, body.UaHostID, body.Info); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUnregisterUpdateAgent(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UaHostID string `json:"ua_host_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "unregisterUpdateAgent", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().UnregisterUpdateAgent(ctx, body.UaHostID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetUpdateAgentInfoNative(w *responseWriter, r *http.Request, requestID string) {
	ref, _ := pathRef("/v1/update-agents/{ref}/info", r.URL.Path)
	var body struct {
		UaHostID string `json:"ua_host_id"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.UaHostID == "" {
		body.UaHostID = ref
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetUpdateAgentInfoNative(ctx, body.UaHostID)
	})
}

func (h *Handler) serveRegisterDmzGateway(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Info map[string]any `json:"info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "registerDmzGateway", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().RegisterDmzGateway(ctx, body.Info); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveStopComponentUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
		Wait      bool   `json:"wait"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "stop", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().StopComponentUpdates(ctx, body.RequestID, body.Wait); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveRemoveUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		BundleIDs []string `json:"bundle_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "removeUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().RemoveUpdates(ctx, body.BundleIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveCancelRemoveUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "removeUpdatesCancel", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelRemoveUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDeleteFilesForUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteFilesForUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DeleteFilesForUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDeleteFilesForAllMicrosoftUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteFilesForAllMicrosoftUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DeleteFilesForAllMicrosoftUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDeleteFilesForAll3rdPartyUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteFilesForAll3rdPartyUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DeleteFilesForAll3rdPartyUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDeleteFilesForAllUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteFilesForAllUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DeleteFilesForAllUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveCancelDeleteFilesForUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelDeleteFilesForUpdates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelDeleteFilesForUpdates(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAsyncUpdateComponents(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "asyncUpdate", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().AsyncUpdateComponents(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveGetUpdateSupportedLanguagesFilter(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UpdateSource int `json:"update_source"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetUpdateSupportedLanguagesFilter(ctx, body.UpdateSource)
	})
}

func (h *Handler) serveSetProductAutoUpdateState(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Product map[string]any `json:"product"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setProductAutoUpdateState", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetProductAutoUpdateState(ctx, body.Product); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUpdateComponentsAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params    map[string]any `json:"params"`
		RequestID string         `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().UpdateComponentsAsync(ctx, body.Params, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetUpdateAgentsDisplayInfoForHost(w *responseWriter, r *http.Request, requestID string) {
	ref, _ := pathRef("/v1/update-agents/host/{ref}/display-info", r.URL.Path)
	var body struct {
		HostID string `json:"host_id"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.HostID == "" && ref != "" {
		if hostID, ok := h.client.ResolveDeviceID(ref); ok {
			body.HostID = hostID
		} else {
			body.HostID = ref
		}
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetUpdateAgentsDisplayInfoForHost(ctx, body.HostID)
	})
}
