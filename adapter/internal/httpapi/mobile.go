package httpapi

import (
	"context"
	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"net/http"
)

func (h *Handler) servePublishMobileManifest(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/publish-mobile-manifest", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "publishMobileManifest", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PublishMobileManifest(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveMdmPkiEnabledGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Mobile().PkiEnabled(ctx)
		return map[string]any{"enabled": v}, err
	})
}

func (h *Handler) serveMdmIssuanceList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Mobile().IssuanceSettings(ctx)
		return items, err
	})
}

func (h *Handler) serveMobileCommandsLibList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Mobile().CommandsLibrary(ctx)
		return items, err
	})
}

func (h *Handler) serveMobileSafeBrowserGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Mobile().SafeBrowserAutoinstall(ctx)
		return map[string]any{"enabled": v}, err
	})
}

func (h *Handler) serveCertPoolCtrlGetCertificateInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().CertPoolCtrlGetCertificateInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveCertPoolCtrlSetCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().CertPoolCtrlSetCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveCertPoolCtrl2GetCertificateInfoDetailsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().CertPoolCtrl2GetCertificateInfoDetailsGeneric(ctx, body)
	})
}

func (h *Handler) serveIOsMdmCertOpenCanInstallCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().IOsMdmCertOpenCanInstallCertificateGeneric(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlSetCertificateAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlSetCertificateAsync2Generic(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlCancelSetCertificate2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "cancelSetCertificate2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().MdmCertCtrlCancelSetCertificate2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveMdmCertCtrlRenewCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "renewCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().MdmCertCtrlRenewCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveMdmCertCtrlGetRestoreDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetRestoreDataGeneric(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlDeleteCertificatesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteCertificates", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().MdmCertCtrlDeleteCertificatesGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveMdmCertCtrlGetCertificatePublicGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetCertificatePublicGeneric(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlCheckPkiAccountGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlCheckPkiAccountGeneric(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlGetPkiTemplatesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetPkiTemplatesGeneric(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlGetPkiTemplatesByEKUGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetPkiTemplatesByEKUGeneric(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlUpdateIssuanceSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateIssuanceSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().MdmCertCtrlUpdateIssuanceSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveMdmCertCtrlGetIssuanceSettingsByTypeGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetIssuanceSettingsByTypeGeneric(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlGetPkiAgentSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetPkiAgentSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlSetPkiAgentSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setPkiAgentSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().MdmCertCtrlSetPkiAgentSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}
