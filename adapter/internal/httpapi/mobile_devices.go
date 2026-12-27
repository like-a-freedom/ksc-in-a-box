package httpapi

import (
	"context"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveMobileDevicesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().Devices(ctx)
	})
}

func (h *Handler) serveMobileDeviceDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/mobile/devices/{ref}", "deleteMobileDevice", adapter.RefKindMobileDevice, func(ctx context.Context, id int) error {
		return h.client.Mobile().DeleteDevice(ctx, id)
	})
}

func (h *Handler) serveUserDevicesUpdateDeviceGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateMobileDevice", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesUpdateDeviceGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesGetDeviceGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetDeviceGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetLatestDeviceActivityDateGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetLatestDeviceActivityDateGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGlueDevicesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "glueDevices", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesGlueDevicesGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesCreateEnrollmentPackageGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "createEnrollmentPackage", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesCreateEnrollmentPackageGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackagesGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackagesGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackagesExGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackagesExGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackageGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackageGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackageExGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackageExGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesDeleteEnrollmentPackageGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteEnrollmentPackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesDeleteEnrollmentPackageGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackageFileInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackageFileInfoGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackageFileDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackageFileDataGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesPostCommandGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "postCommand", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesPostCommandGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesPostCommand2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "postCommand2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesPostCommand2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesRecallCommandGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "recallCommand", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Mobile().UserDevicesRecallCommandGeneric(ctx, body)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesGetCommandsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetCommandsGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetCommandsAllGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetCommandsAllGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesDeleteCommandGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "deleteCommand", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesDeleteCommandGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetDecipheredCommandListGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetDecipheredCommandListGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGenerateQRCodeGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "generateQRCode", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGenerateQRCodeGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetJournalRecordsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetJournalRecordsGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetSyncInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetSyncInfoGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetMobileAgentSettingStorageDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetMobileAgentSettingStorageDataGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesCreateEnrollmentPackage2Generic(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "createEnrollmentPackage2", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesCreateEnrollmentPackage2Generic(ctx, params)
	})
}

func (h *Handler) serveUserDevicesCreateEnrollmentPackage2ExGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "createEnrollmentPackage2Ex", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesCreateEnrollmentPackage2ExGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesCreateEnrollmentPackagesGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "createEnrollmentPackages", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesCreateEnrollmentPackagesGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesCreateEnrollmentPackagesMultiGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "createEnrollmentPackagesMulti", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesCreateEnrollmentPackagesMultiGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetDevicesExtraDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetDevicesExtraDataGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesSetSafeBrowserAutoinstallFlagGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setSafeBrowserAutoinstallFlag", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesSetSafeBrowserAutoinstallFlagGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesSspLoginAllowedGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "sspLoginAllowed", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesSspLoginAllowedGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesGenerateQRCodeMultiGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "generateQRCodeMulti", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGenerateQRCodeMultiGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetJournalRecords2Generic(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetJournalRecords2Generic(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetJournalCommandResultGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetJournalCommandResultGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesSaveEulaAndAcceptGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "saveEulaAndAccept", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesSaveEulaAndAcceptGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesIsEulaAcceptedGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesIsEulaAcceptedGeneric(ctx, params)
	})
}

func (h *Handler) serveUserDevicesGetHostsUmdmInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Mobile().UserDevicesGetHostsUmdmInfoGeneric(ctx, params)
	})
}
