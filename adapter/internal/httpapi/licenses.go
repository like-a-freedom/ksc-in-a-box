package httpapi

import (
	"context"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveLicenseProductsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Licensing().ListProducts(ctx)
		return items, err
	})
}

func (h *Handler) serveLicenseProductDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/licenses/products/{ref}", "deleteLicenseProduct", adapter.RefKindKey, func(ctx context.Context, id int) error {
		return h.client.Licensing().DeleteProduct(ctx, int64(id))
	})
}

func (h *Handler) serveLicenseLimitedModeGet(w *responseWriter, r *http.Request, requestID string) {
	fn, ok := parseQueryUint32(r, "functionality", 1)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid functionality", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		limited, err := h.client.Licensing().IsLimitedMode(ctx, fn)
		return map[string]any{"functionality": fn, "limited": limited}, err
	})
}

func (h *Handler) serveLicenseTotalCountGet(w *responseWriter, r *http.Request, requestID string) {
	fn, ok := parseQueryUint32(r, "functionality", 1)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid functionality", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		cnt, err := h.client.Licensing().TotalCount(ctx, fn)
		return map[string]any{"functionality": fn, "count": cnt}, err
	})
}

func (h *Handler) serveLicenseFreeCountGet(w *responseWriter, r *http.Request, requestID string) {
	fn, ok := parseQueryUint32(r, "functionality", 1)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid functionality", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		cnt, err := h.client.Licensing().FreeCount(ctx, fn)
		return map[string]any{"functionality": fn, "count": cnt}, err
	})
}

func (h *Handler) serveLicenseUsageGet(w *responseWriter, r *http.Request, requestID string) {
	serial := r.URL.Query().Get("serial")
	if serial == "" {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "serial is required", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Licensing().UsageStatistics(ctx, serial)
		return items, err
	})
}

// --- Access Control & TOTP ---

func (h *Handler) serveTryToUninstallLicense(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Current bool `json:"current"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "tryToUnistallLicense", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().TryToUninstallLicense(ctx, body.Current); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveIsPCloudKey(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/licenses/pcloud/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().IsPCloudKey(ctx, refID)
	})
}

func (h *Handler) serveIsPCloudKey2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "isPCloudKey2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().IsPCloudKey2(ctx, body.KeyInfo)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveInstallLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "installKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().InstallLicenseKey(ctx, body.KeyInfo); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUninstallLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "uninstallKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().UninstallLicenseKey(ctx, body.KeyInfo); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetLicenseKeyData(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "getKeyData", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().GetLicenseKeyData(ctx, body.KeyInfo)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveEnumLicenseKeys(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Fields     []string       `json:"fields"`
		Order      []string       `json:"order"`
		Options    map[string]any `json:"options"`
		TimeoutSec int            `json:"timeout_sec"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "enumKeys", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().EnumLicenseKeys(ctx, body.Fields, body.Order, body.Options, body.TimeoutSec)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveCheckSaasLicenseValid(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "checkIfSaasLicenseIsValid", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().CheckSaasLicenseValid(ctx, body.KeyInfo)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveSaasTryToInstallLicense(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo   map[string]any `json:"key_info"`
		AsCurrent bool           `json:"as_current"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "saasTryToInstall", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().SaasTryToInstallLicense(ctx, body.KeyInfo, body.AsCurrent); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSaasTryToUninstallLicense(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "saasTryToUninstall", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().SaasTryToUninstallLicense(ctx, body.KeyInfo); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAdjustLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "adjustKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().AdjustLicenseKey(ctx, body.KeyInfo); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDownloadLicenseKeyFiles(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ActivationCode string `json:"activation_code"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "downloadKeyFiles", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().DownloadLicenseKeyFiles(ctx, body.ActivationCode)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveAcquireKeysForProductOnHost(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		HostName string `json:"host_name"`
		Product  string `json:"product"`
		Version  string `json:"version"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().AcquireKeysForProductOnHost(ctx, body.HostName, body.Product, body.Version)
	})
}

func (h *Handler) serveAcquireKeysForProductOnHost2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		HostName string `json:"host_name"`
		Product  string `json:"product"`
		Version  string `json:"version"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().AcquireKeysForProductOnHost2(ctx, body.HostName, body.Product, body.Version)
	})
}

func (h *Handler) serveGetKeyDataForHost(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Serial   string `json:"serial"`
		HostName string `json:"host_name"`
		Product  string `json:"product"`
		Version  string `json:"version"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().GetKeyDataForHost(ctx, body.Serial, body.HostName, body.Product, body.Version)
	})
}

func (h *Handler) serveAcquireKeyHosts(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		InData     map[string]any `json:"in_data"`
		Fields     []string       `json:"fields"`
		Order      []string       `json:"order"`
		Options    map[string]any `json:"options"`
		TimeoutSec int            `json:"timeout_sec"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "acquireKeyHosts", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().AcquireKeyHosts(ctx, body.InData, body.Fields, body.Order, body.Options, body.TimeoutSec)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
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

func (h *Handler) serveIsLicForSaasValid2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "isLicForSaasValid2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().IsLicForSaasValid2(ctx, body.KeyInfo)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveSynchronizeLicInfo2(w *responseWriter, r *http.Request, requestID string) {
	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "synchronizeLicInfo2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().SynchronizeLicInfo2(ctx); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveTryToInstallLicForSaas2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo   map[string]any `json:"key_info"`
		AsCurrent bool           `json:"as_current"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "tryToInstallLicForSaas2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().TryToInstallLicForSaas2(ctx, body.KeyInfo, body.AsCurrent); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}
