package httpapi

import (
	"context"
	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"net/http"
)

func (h *Handler) serveVapmBaseReadyGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		ready, err := h.client.Delivery().VapmBaseReady(ctx)
		return map[string]any{"ready": ready}, err
	})
}

func (h *Handler) serveVapmAttrsVersionGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		ver, err := h.client.Delivery().VapmAttributesVersion(ctx)
		return map[string]any{"version": ver}, err
	})
}

// --- Licensing ---

func (h *Handler) serveGetPatchTemplate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/patches/{ref}/template", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		LocID int `json:"loc_id"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPatchTemplate(ctx, int64(refID), body.LocID)
	})
}

func (h *Handler) serveSetPatchParameterValues(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/patches/{ref}/values", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		LocID  int            `json:"loc_id"`
		Values map[string]any `json:"values"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setValues", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetPatchParameterValues(ctx, int64(refID), body.LocID, body.Values); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetPatchParameterValues(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/patches/{ref}/values", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		LocID int `json:"loc_id"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPatchParameterValues(ctx, int64(refID), body.LocID)
	})
}

func (h *Handler) serveSetPatchParameterValuesByPkg(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/patch-values", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Values map[string]any `json:"values"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setValuesByPkg", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetPatchParameterValuesByPkg(ctx, int64(refID), body.Values); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetPatchParameterValuesByPkg(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/patch-values", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPatchParameterValuesByPkg(ctx, int64(refID))
	})
}

func (h *Handler) serveApprovePatch(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PatchID string         `json:"patch_id"`
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "approvePatch", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ApprovePatch(ctx, body.PatchID, body.Options); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveForbidPatch(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PatchID string         `json:"patch_id"`
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "forbidPatch", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ForbidPatch(ctx, body.PatchID, body.Options); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetSupportedLcidsForPatchPrerequisites(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PatchGlobalID int64 `json:"patch_global_id"`
		OriginalLcid  int   `json:"original_lcid"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetSupportedLcidsForPatchPrerequisites(ctx, body.PatchGlobalID, body.OriginalLcid)
	})
}

func (h *Handler) serveDownloadPatchAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PatchGlobalID int64  `json:"patch_global_id"`
		Lcid          int    `json:"lcid"`
		RequestID     string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "downloadPatchAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DownloadPatchAsync(ctx, body.PatchGlobalID, body.Lcid, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveCancelDownloadPatch(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelDownloadPatch", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelDownloadPatch(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetDownloadPatchResult(w *responseWriter, r *http.Request, requestID string) {
	ref, _ := pathRef("/v1/vapm/patches/{ref}/download-result", r.URL.Path)
	var body requestIDBody
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.RequestID == "" {
		body.RequestID = ref
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetDownloadPatchResult(ctx, body.RequestID)
	})
}

func (h *Handler) serveGetDownloadPatchDataChunk(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
		StartPos  int    `json:"start_pos"`
		MaxSize   int    `json:"max_size"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "getDownloadPatchDataChunk", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		data, err := h.client.Delivery().GetDownloadPatchDataChunk(ctx, body.RequestID, body.StartPos, body.MaxSize)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"data": data}, http.StatusOK, nil
	})
}

func (h *Handler) serveInitiateVapmDownload(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UpdateSource int `json:"update_source"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "initiateDownload", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().InitiateVapmDownload(ctx, body.UpdateSource); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveChangePatchApproval(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Updates       []any `json:"updates"`
		ApprovalState int   `json:"approval_state"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "changeApproval", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ChangePatchApproval(ctx, body.Updates, body.ApprovalState); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveChangeVulnerabilityIgnorance(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		VulnUID string `json:"vuln_uid"`
		HostID  string `json:"host_id"`
		Ignore  bool   `json:"ignore"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "changeVulnerabilityIgnorance", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ChangeVulnerabilityIgnorance(ctx, body.VulnUID, body.HostID, body.Ignore); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}
