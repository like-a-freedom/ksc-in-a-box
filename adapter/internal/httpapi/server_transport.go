package httpapi

import (
	"context"
	"net/http"
)

func (h *Handler) serveServerTransportSettingsIsFeatureActiveGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().ServerTransportSettingsIsFeatureActiveGeneric(ctx, params)
	})
}

func (h *Handler) serveServerTransportSettingsIsFeatureActiveExGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().ServerTransportSettingsIsFeatureActiveExGeneric(ctx, params)
	})
}

func (h *Handler) serveServerTransportSettingsSetFeatureActiveGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureActive", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetFeatureActiveGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsSetFeatureActiveExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureActiveEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetFeatureActiveExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsSetFeatureSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetFeatureSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsSetFeatureSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureSettingsEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetFeatureSettingsExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsGetFeatureSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().ServerTransportSettingsGetFeatureSettingsGeneric(ctx, params)
	})
}

func (h *Handler) serveServerTransportSettingsGetFeatureSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().ServerTransportSettingsGetFeatureSettingsExGeneric(ctx, params)
	})
}

func (h *Handler) serveServerTransportSettingsGetCustomSrvCertificateInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().ServerTransportSettingsGetCustomSrvCertificateInfoGeneric(ctx, params)
	})
}

func (h *Handler) serveServerTransportSettingsGetCustomSrvCertificateInfoExGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().ServerTransportSettingsGetCustomSrvCertificateInfoExGeneric(ctx, params)
	})
}

func (h *Handler) serveServerTransportSettingsSetCustomSrvCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setCustomSrvCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetCustomSrvCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsSetCustomSrvCertificateExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setCustomSrvCertificateEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetCustomSrvCertificateExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsCheckDefaultCertificateExistsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().ServerTransportSettingsCheckDefaultCertificateExistsGeneric(ctx, params)
	})
}

func (h *Handler) serveServerTransportSettingsSetOrCreateDefaultCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setOrCreateDefaultCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetOrCreateDefaultCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsGetDefaultConnectionSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().ServerTransportSettingsGetDefaultConnectionSettingsGeneric(ctx, params)
	})
}

func (h *Handler) serveServerTransportSettingsGetCurrentConnectionSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().ServerTransportSettingsGetCurrentConnectionSettingsGeneric(ctx, params)
	})
}

func (h *Handler) serveServerTransportSettingsGetCurrentConnectionSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().ServerTransportSettingsGetCurrentConnectionSettingsExGeneric(ctx, params)
	})
}

func (h *Handler) serveServerTransportSettingsResetDefaultReserveCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "resetDefaultReserveCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsResetDefaultReserveCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsResetCstmReserveCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "resetCstmReserveCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsResetCstmReserveCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsResetCstmReserveCertificateExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "resetCstmReserveCertificateEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsResetCstmReserveCertificateExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}
