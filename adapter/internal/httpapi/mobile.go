package httpapi

import (
	"context"
	"net/http"
)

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
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().CertPoolCtrlGetCertificateInfoGeneric(ctx, params)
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
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().CertPoolCtrl2GetCertificateInfoDetailsGeneric(ctx, params)
	})
}

func (h *Handler) serveIOsMdmCertOpenCanInstallCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().IOsMdmCertOpenCanInstallCertificateGeneric(ctx, params)
	})
}

func (h *Handler) serveMdmCertCtrlSetCertificateAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "setCertificateAsync2", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlSetCertificateAsync2Generic(ctx, params)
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
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetRestoreDataGeneric(ctx, params)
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
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetCertificatePublicGeneric(ctx, params)
	})
}

func (h *Handler) serveMdmCertCtrlCheckPkiAccountGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlCheckPkiAccountGeneric(ctx, params)
	})
}

func (h *Handler) serveMdmCertCtrlGetPkiTemplatesGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetPkiTemplatesGeneric(ctx, params)
	})
}

func (h *Handler) serveMdmCertCtrlGetPkiTemplatesByEKUGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetPkiTemplatesByEKUGeneric(ctx, params)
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
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetIssuanceSettingsByTypeGeneric(ctx, params)
	})
}

func (h *Handler) serveMdmCertCtrlGetPkiAgentSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetPkiAgentSettingsGeneric(ctx, params)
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

func (h *Handler) serveMdmCertCtrlCheckMailNotificationSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlCheckMailNotificationSettingsGeneric(ctx, params)
	})
}

func (h *Handler) serveMobileUnacceptedEulasList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UnacceptedEulaIDs(ctx)
	})
}

func (h *Handler) serveMdmCertCtrlGeneratePackageAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "generatePackageAsync2", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlGeneratePackageAsync2Generic(ctx, params)
	})
}

func (h *Handler) serveMdmCertCtrlCancelGeneratePackage2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "cancelGeneratePackage2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().MdmCertCtrlCancelGeneratePackage2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveMdmCertCtrlGetPackagesByPackageProductGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetPackagesByPackageProductGeneric(ctx, params)
	})
}

func (h *Handler) serveMdmCertCtrlSetCertificateTagGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "setCertificateTag", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().MdmCertCtrlSetCertificateTagGeneric(ctx, params)
	})
}

func (h *Handler) serveIOsMdmCertOpenGenerateReserveServerCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "generateReserveServerCertificate", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().IOsMdmCertOpenGenerateReserveServerCertificateGeneric(ctx, params)
	})
}
