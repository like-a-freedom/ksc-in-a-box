package httpapi

import (
	"context"
	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"net/http"
)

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

func (h *Handler) serveAddHWInvObject(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "addHWInvObject", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Inventory().AddHWInvObject(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveSetHWInvObject(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/objects/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setHWInvObject", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetHWInvObject(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDelHWInvObject(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/objects/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		ObjID int `json:"obj_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "delHWInvObject", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().DelHWInvObject(ctx, body.ObjID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSetHWInvWriteOffFlag(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/objects/{ref}/write-off", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		ObjID int  `json:"obj_id"`
		Flag  bool `json:"flag"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setWriteOffFlag", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetHWInvWriteOffFlag(ctx, body.ObjID, body.Flag); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSetHWInvProcessingRules(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setProcessingRules", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetHWInvProcessingRules(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveImportHWInvStorage(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "importHWInvStorage2", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Inventory().ImportHWInvStorage(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveImportHWInvStorageCancel(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "importHWInvStorageCancel", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().ImportHWInvStorageCancel(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDelHWInvObject2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ObjIDs []int `json:"obj_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "delHWInvObject2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().DelHWInvObject2(ctx, body.ObjIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSetHWInvCorpFlag2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/objects/{ref}/corp", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		ObjID int  `json:"obj_id"`
		Flag  bool `json:"flag"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setCorpFlag2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetHWInvCorpFlag2(ctx, body.ObjID, body.Flag); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSetHWInvWriteOffFlag2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/objects/{ref}/write-off2", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		ObjID int  `json:"obj_id"`
		Flag  bool `json:"flag"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setWriteOffFlag2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetHWInvWriteOffFlag2(ctx, body.ObjID, body.Flag); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAddHWInvDynColumn(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Name string `json:"name"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addDynColumn", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().AddHWInvDynColumn(ctx, body.Name); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveDelHWInvDynColumn(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/columns/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		ColumnID string `json:"column_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "delDynColumn", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().DelHWInvDynColumn(ctx, body.ColumnID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSetObservedApps(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Apps []string `json:"apps"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setObservedApps", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetObservedApps(ctx, body.Apps); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveExportHWInvStorage2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ExportType *int `json:"export_type"`
	}
	h.serveWriteBody(w, r, requestID, "exportHWInvStorage2", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if body.ExportType == nil {
			return nil, 0, &adapter.Error{Code: adapter.ErrInvalidRequest, Message: "export_type is required"}
		}
		asyncID, err := h.client.Inventory().ExportHWInvStorage2(ctx, adapter.HWInvExportType(*body.ExportType))
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"async_id": asyncID}, http.StatusOK, nil
	})
}

func (h *Handler) serveExportHWInvStorageGetData(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		AsyncID  string `json:"async_id"`
		MaxBytes int    `json:"max_bytes"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "exportHWInvStorageGetData", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		chunk, err := h.client.Inventory().ExportHWInvStorageGetData(ctx, body.AsyncID, body.MaxBytes)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"data": chunk.Data, "got_data_size": chunk.GotDataSize, "remaining_bytes": chunk.RemainingBytes}, http.StatusOK, nil
	})
}

func (h *Handler) serveExportHWInvStorageCancel(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		AsyncID string `json:"async_id"`
	}
	h.serveWriteBody(w, r, requestID, "exportHWInvStorageCancel", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().ExportHWInvStorageCancel(ctx, body.AsyncID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"cancelled": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAddInvLicenseProduct(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Data map[string]any `json:"data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addLicenseProduct", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().AddInvLicenseProduct(ctx, body.Data)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveUpdateInvLicenseProduct(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/licenses/inventory/products/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindKey)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Data map[string]any `json:"data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateLicenseProduct", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().UpdateInvLicenseProduct(ctx, int64(refID), body.Data); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAddInvLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Data map[string]any `json:"data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addLicenseKey", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().AddInvLicenseKey(ctx, body.Data)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveUpdateInvLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/licenses/inventory/keys/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindKey)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Data map[string]any `json:"data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateLicenseKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().UpdateInvLicenseKey(ctx, int64(refID), body.Data); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDeleteInvLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/licenses/inventory/keys/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindKey)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "deleteLicenseKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().DeleteInvLicenseKey(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}
