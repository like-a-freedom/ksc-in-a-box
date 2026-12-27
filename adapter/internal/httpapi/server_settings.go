package httpapi

import (
	"context"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveAdmSharedFolderGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		path, err := h.client.Server().SharedFolder(ctx)
		return map[string]any{"path": path}, err
	})
}

func (h *Handler) serveDBSizeGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().DBSize(ctx)
		return map[string]any{"bytes": v}, err
	})
}

func (h *Handler) serveDBDataSizeGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().DBDataSize(ctx)
		return map[string]any{"bytes": v}, err
	})
}

func (h *Handler) serveDBEventsCountGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().DBEventsCount(ctx)
		return map[string]any{"count": v}, err
	})
}

func (h *Handler) serveEntraIdEnabledGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().EntraIdEnabled(ctx)
		return map[string]any{"enabled": v}, err
	})
}

func (h *Handler) serveEntraIdSettingsGet(w *responseWriter, r *http.Request, requestID string) {
	ext := r.URL.Query().Get("extended") == "true"
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().EntraIdSettings(ctx, ext)
	})
}

func (h *Handler) serveEntraIdScanningGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().EntraIdScanningEnabled(ctx)
		return map[string]any{"enabled": v}, err
	})
}

func (h *Handler) serveGcmPresentGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().GcmSettingsPresent(ctx)
		return map[string]any{"present": v}, err
	})
}

func (h *Handler) serveGcmPropagationGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().GcmPropagation2VS(ctx)
		return map[string]any{"enabled": v}, err
	})
}

func (h *Handler) serveGcmSettingsGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().GcmServerSettings(ctx)
	})
}

func (h *Handler) serveKsnSettingsGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().KsnSettings(ctx)
	})
}

func (h *Handler) serveKsnConnectionCheck(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().CheckKsnConnection(ctx)
		return map[string]any{"connected": v}, err
	})
}

func (h *Handler) serveKsnNeedStatsGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().NeedToSendKsnStatistics(ctx)
		return map[string]any{"needed": v}, err
	})
}

func (h *Handler) serveMigrationProductsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Server().KnownMigrationProducts(ctx)
		return items, err
	})
}

func (h *Handler) serveModulesIntegrityGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ModulesIntegrityInfo(ctx)
	})
}

func (h *Handler) serveOAuth2ClientsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().OAuth2Clients(ctx)
	})
}

func (h *Handler) serveDatabaseInfoCheckBackupPathGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "checkBackupPath", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().DatabaseInfoCheckBackupPathGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDatabaseInfoCheckBackupPath2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "checkBackupPath2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().DatabaseInfoCheckBackupPath2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDatabaseInfoCheckBackupCloudPathGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "checkBackupCloudPath", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().DatabaseInfoCheckBackupCloudPathGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDatabaseInfoCheckBackupCloudPath2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "checkBackupCloudPath2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().DatabaseInfoCheckBackupCloudPath2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveEntraIdSsoGetJwksGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().EntraIdSsoGetJwksGeneric(ctx, params)
	})
}

func (h *Handler) serveEntraIdSsoSetSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setEntraIdSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().EntraIdSsoSetSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveEntraIdSsoSetEntraIdEnabledGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setEntraIdEnabled", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().EntraIdSsoSetEntraIdEnabledGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveEntraIdSsoValidateSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "validateSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().EntraIdSsoValidateSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveEntraIdSsoStartScanAsyncGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "startScanAsync", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().EntraIdSsoStartScanAsyncGeneric(ctx, params)
	})
}

func (h *Handler) serveEntraIdSsoSetScanningScheduleGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setScanningSchedule", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().EntraIdSsoSetScanningScheduleGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveEntraIdSsoGetScanningScheduleGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().EntraIdSsoGetScanningScheduleGeneric(ctx, params)
	})
}

func (h *Handler) serveEntraIdSsoSetScanningEnabledFlagGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setScanningEnabledFlag", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().EntraIdSsoSetScanningEnabledFlagGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGcmSetGcmPropagation2VSGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setGcmPropagation2VS", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().GcmSetGcmPropagation2VSGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveIWebSrvRemoteSettingsGetCertificateInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().IWebSrvRemoteSettingsGetCertificateInfoGeneric(ctx, params)
	})
}

func (h *Handler) serveIWebSrvRemoteSettingsSetCustomCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setRemoteWebCustomCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().IWebSrvRemoteSettingsSetCustomCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveIWebSrvRemoteSettingsGetCustomPkgHttpFqdnGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().IWebSrvRemoteSettingsGetCustomPkgHttpFqdnGeneric(ctx, params)
	})
}

func (h *Handler) serveIWebSrvRemoteSettingsSetCustomPkgHttpFqdnGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setRemoteWebCustomPkgFqdn", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().IWebSrvRemoteSettingsSetCustomPkgHttpFqdnGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveIWebSrvRemoteSettingsSetWebSrvRemoteSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setWebSrvRemoteSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().IWebSrvRemoteSettingsSetWebSrvRemoteSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveIWebSrvRemoteSettingsGetWebSrvRemoteSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().IWebSrvRemoteSettingsGetWebSrvRemoteSettingsGeneric(ctx, params)
	})
}

func (h *Handler) serveIWebSrvSettingsGetCertificateInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().IWebSrvSettingsGetCertificateInfoGeneric(ctx, params)
	})
}

func (h *Handler) serveIWebSrvSettingsSetCustomCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setWebCustomCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().IWebSrvSettingsSetCustomCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveIWebSrvSettingsSetCustomPkgHttpFqdnGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setWebCustomPkgFqdn", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().IWebSrvSettingsSetCustomPkgHttpFqdnGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveKsnInternalVerifyNKsnSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().KsnInternalVerifyNKsnSettingsGeneric(ctx, params)
	})
}

func (h *Handler) serveKsnInternalVerifyKpsnConfigLocGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().KsnInternalVerifyKpsnConfigLocGeneric(ctx, params)
	})
}

func (h *Handler) serveMigrationDataExportGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "export", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Server().MigrationDataExportGeneric(ctx, body)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveMigrationDataCancelExportGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "cancelExport", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().MigrationDataCancelExportGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveMigrationDataImportGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "import", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Server().MigrationDataImportGeneric(ctx, body)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2UpdateClientsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateClients", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2UpdateClientsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2DeleteClientsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteClients", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2DeleteClientsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2GetNewClientsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().OAuth2GetNewClientsGeneric(ctx, params)
	})
}

func (h *Handler) serveOAuth2ApproveNewClientsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "approveNewClients", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2ApproveNewClientsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2DeclineNewClientsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "declineNewClients", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2DeclineNewClientsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2GetClientsToRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().OAuth2GetClientsToRegistrationGeneric(ctx, params)
	})
}

func (h *Handler) serveOAuth2ConfirmClientsRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "confirmClientsRegistration", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2ConfirmClientsRegistrationGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2DeclineClientsRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "declineClientsRegistration", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2DeclineClientsRegistrationGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func serverSettingsRoutes() []route {
	return []route{
		// Server Settings
		{method: http.MethodGet, path: "/v1/server/shared-folder", operationID: "getAdmSharedFolder", serve: (*Handler).serveAdmSharedFolderGet},
		{method: http.MethodGet, path: "/v1/server/database/size", operationID: "getDatabaseSize", serve: (*Handler).serveDBSizeGet},
		{method: http.MethodGet, path: "/v1/server/database/data-size", operationID: "getDatabaseDataSize", serve: (*Handler).serveDBDataSizeGet},
		{method: http.MethodGet, path: "/v1/server/database/events-count", operationID: "getDatabaseEventsCount", serve: (*Handler).serveDBEventsCountGet},
		{method: http.MethodGet, path: "/v1/server/database/is-cloud-sql", operationID: "getDatabaseIsCloudSql", serve: (*Handler).serveIsCloudSQLGet},
		{method: http.MethodGet, path: "/v1/server/database/is-linux-sql", operationID: "getDatabaseIsLinuxSql", serve: (*Handler).serveIsLinuxSQLGet},
		{method: http.MethodGet, path: "/v1/server/sso/entra-id/enabled", operationID: "getEntraIdEnabled", serve: (*Handler).serveEntraIdEnabledGet},
		{method: http.MethodGet, path: "/v1/server/sso/entra-id/settings", operationID: "getEntraIdSettings", acceptsQuery: true, serve: (*Handler).serveEntraIdSettingsGet},
		{method: http.MethodGet, path: "/v1/server/sso/entra-id/scanning-enabled", operationID: "getEntraIdScanningEnabled", serve: (*Handler).serveEntraIdScanningGet},
		{method: http.MethodGet, path: "/v1/server/gcm/present", operationID: "getGcmSettingsPresent", serve: (*Handler).serveGcmPresentGet},
		{method: http.MethodGet, path: "/v1/server/gcm/propagation-2vs", operationID: "getGcmPropagation2Vs", serve: (*Handler).serveGcmPropagationGet},
		{method: http.MethodGet, path: "/v1/server/gcm/settings", operationID: "getGcmServerSettings", serve: (*Handler).serveGcmSettingsGet},
		{method: http.MethodGet, path: "/v1/server/web/custom-pkg-fqdn", operationID: "getWebServerCustomPkgFqdn", serve: (*Handler).serveWebCustomPkgFqdnGet},
		{method: http.MethodGet, path: "/v1/server/web/remote-hosts", operationID: "listRemoteWebServerHosts", serve: (*Handler).serveRemoteWebHostsList},
		{method: http.MethodGet, path: "/v1/server/ksn/settings", operationID: "getKsnSettings", serve: (*Handler).serveKsnSettingsGet},
		{method: http.MethodGet, path: "/v1/server/ksn/connection", operationID: "checkKsnConnection", serve: (*Handler).serveKsnConnectionCheck},
		{method: http.MethodGet, path: "/v1/server/ksn/stats-needed", operationID: "getKsnNeedToSendStats", serve: (*Handler).serveKsnNeedStatsGet},
		{method: http.MethodGet, path: "/v1/server/migration/products", operationID: "listMigrationProducts", serve: (*Handler).serveMigrationProductsList},
		{method: http.MethodGet, path: "/v1/server/integrity", operationID: "getModulesIntegrityInfo", serve: (*Handler).serveModulesIntegrityGet},
		{method: http.MethodGet, path: "/v1/server/oauth2/clients", operationID: "listOAuth2Clients", serve: (*Handler).serveOAuth2ClientsList},
		{method: http.MethodGet, path: "/v1/server/oauth2/resource-servers", operationID: "listOAuth2ResourceServers", serve: (*Handler).serveOAuth2ResServersList},
		{method: http.MethodGet, path: "/v1/server/transport/managed-ksm", operationID: "getManagedDevicesKsm", serve: (*Handler).serveManagedKSMGet},
		{method: http.MethodGet, path: "/v1/server/transport/managed-agentless", operationID: "getManagedDevicesAgentless", serve: (*Handler).serveManagedAgentlessGet},

		// Application Control
		{method: http.MethodGet, path: "/v1/app-control/categories/mod-counter", operationID: "getFileCategoriesModCounter", serve: (*Handler).serveFileCatModCounterGet},
		{method: http.MethodGet, path: "/v1/app-control/categories/sync-id", operationID: "getFileCategoriesSyncId", serve: (*Handler).serveFileCatSyncIDGet},
		{method: http.MethodGet, path: "/v1/app-control/categories/{ref}/ref-policies", operationID: "getFileCategoryRefPolicies", serve: (*Handler).serveFileCatRefPoliciesGet},
		{method: http.MethodDelete, path: "/v1/app-control/categories/{ref}", operationID: "deleteFileCategory", serve: (*Handler).serveFileCatDelete},
		{method: http.MethodDelete, path: "/v1/app-control/categories/{ref}/preview", operationID: "previewDeleteFileCategory", serve: serveDeleteByIntRefPreviewFor("/v1/app-control/categories/{ref}/preview", "deleteFileCategory", adapter.RefKindCategory)},

		// Mobile Devices
		{method: http.MethodGet, path: "/v1/mobile/pki/enabled", operationID: "getMdmPkiEnabled", serve: (*Handler).serveMdmPkiEnabledGet},
		{method: http.MethodGet, path: "/v1/mobile/pki/issuance-settings", operationID: "listMdmIssuanceSettings", serve: (*Handler).serveMdmIssuanceList},
		{method: http.MethodGet, path: "/v1/mobile/commands/library", operationID: "listMobileCommandsLibrary", serve: (*Handler).serveMobileCommandsLibList},
		{method: http.MethodGet, path: "/v1/mobile/safe-browser-autoinstall", operationID: "getMobileSafeBrowserAutoinstall", serve: (*Handler).serveMobileSafeBrowserGet},
		{method: http.MethodGet, path: "/v1/mobile/eulas/unaccepted", operationID: "listMobileUnacceptedEulas", serve: (*Handler).serveMobileUnacceptedEulasList},
		{method: http.MethodGet, path: "/v1/mobile/devices", operationID: "listMobileDevices", serve: (*Handler).serveMobileDevicesList},
		{method: http.MethodDelete, path: "/v1/mobile/devices/{ref}", operationID: "deleteMobileDevice", serve: (*Handler).serveMobileDeviceDelete},
		{method: http.MethodDelete, path: "/v1/mobile/devices/{ref}/preview", operationID: "previewDeleteMobileDevice", serve: serveDeleteByIntRefPreviewFor("/v1/mobile/devices/{ref}/preview", "deleteMobileDevice", adapter.RefKindMobileDevice)},
	}
}

func serverRoutes() []route {
	return []route{
		{method: http.MethodGet, path: "/v1/server/sso/adfs/get_settings", operationID: "getSettings", acceptsQuery: true, serve: (*Handler).serveAdfsSsoGetSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/sso/adfs/get_jwks", operationID: "getJwks", acceptsQuery: true, serve: (*Handler).serveAdfsSsoGetJwksGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/adfs/set_settings", operationID: "setAdfsSettings", serve: (*Handler).serveAdfsSsoSetSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/adfs/set_adfs_enabled", operationID: "setAdfsEnabled", serve: (*Handler).serveAdfsSsoSetAdfsEnabledGeneric},
		{method: http.MethodGet, path: "/v1/server/sso/adfs/get_adfs_enabled", operationID: "getAdfsEnabled", acceptsQuery: true, serve: (*Handler).serveAdfsSsoGetAdfsEnabledGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/adfs/create_nonce_and_state_for_user_session", operationID: "createAdfsNonceAndState", serve: (*Handler).serveAdfsSsoCreateNonceAndStateForUserSessionGeneric},
		{method: http.MethodPost, path: "/v1/server/change_shared_folder", operationID: "changeSharedFolder", serve: (*Handler).serveAdmServerSettingsChangeSharedFolderGeneric},
		{method: http.MethodGet, path: "/v1/server/cert-pool/get_certificate_info", operationID: "getCertPoolCertificateInfo", acceptsQuery: true, serve: (*Handler).serveCertPoolCtrlGetCertificateInfoGeneric},
		{method: http.MethodPost, path: "/v1/server/cert-pool/set_certificate", operationID: "setCertificate", serve: (*Handler).serveCertPoolCtrlSetCertificateGeneric},
		{method: http.MethodGet, path: "/v1/server/cert-pool/details/get_certificate_info_details", operationID: "getCertificateInfoDetails", acceptsQuery: true, serve: (*Handler).serveCertPoolCtrl2GetCertificateInfoDetailsGeneric},
		{method: http.MethodPost, path: "/v1/server/database/check_backup_path", operationID: "checkBackupPath", serve: (*Handler).serveDatabaseInfoCheckBackupPathGeneric},
		{method: http.MethodPost, path: "/v1/server/database/check_backup_path2", operationID: "checkBackupPath2", serve: (*Handler).serveDatabaseInfoCheckBackupPath2Generic},
		{method: http.MethodPost, path: "/v1/server/database/check_backup_cloud_path", operationID: "checkBackupCloudPath", serve: (*Handler).serveDatabaseInfoCheckBackupCloudPathGeneric},
		{method: http.MethodPost, path: "/v1/server/database/check_backup_cloud_path2", operationID: "checkBackupCloudPath2", serve: (*Handler).serveDatabaseInfoCheckBackupCloudPath2Generic},
		{method: http.MethodGet, path: "/v1/server/sso/entra-id/get_jwks", operationID: "getEntraIdJwks", acceptsQuery: true, serve: (*Handler).serveEntraIdSsoGetJwksGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/set_settings", operationID: "setEntraIdSettings", serve: (*Handler).serveEntraIdSsoSetSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/set_entra_id_enabled", operationID: "setEntraIdEnabled", serve: (*Handler).serveEntraIdSsoSetEntraIdEnabledGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/create_nonce_and_state_for_user_session", operationID: "createEntraIdNonceAndState", serve: (*Handler).serveEntraIdSsoCreateNonceAndStateForUserSessionGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/validate_settings", operationID: "validateSettings", serve: (*Handler).serveEntraIdSsoValidateSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/start_scan_async", operationID: "startScanAsync", serve: (*Handler).serveEntraIdSsoStartScanAsyncGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/set_scanning_schedule", operationID: "setScanningSchedule", serve: (*Handler).serveEntraIdSsoSetScanningScheduleGeneric},
		{method: http.MethodGet, path: "/v1/server/sso/entra-id/get_scanning_schedule", operationID: "getScanningSchedule", acceptsQuery: true, serve: (*Handler).serveEntraIdSsoGetScanningScheduleGeneric},
		{method: http.MethodPost, path: "/v1/server/sso/entra-id/set_scanning_enabled_flag", operationID: "setScanningEnabledFlag", serve: (*Handler).serveEntraIdSsoSetScanningEnabledFlagGeneric},
		{method: http.MethodGet, path: "/v1/server/gcm/get_gcm_server_settings_ex", operationID: "getGcmServerSettingsEx", acceptsQuery: true, serve: (*Handler).serveGcmGetGcmServerSettingsExGeneric},
		{method: http.MethodPost, path: "/v1/server/gcm/update_gcm_server_settings", operationID: "updateGcmServerSettings", serve: (*Handler).serveGcmUpdateGcmServerSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/gcm/update_gcm_server_settings_ex", operationID: "updateGcmServerSettingsEx", serve: (*Handler).serveGcmUpdateGcmServerSettingsExGeneric},
		{method: http.MethodDelete, path: "/v1/server/gcm/delete_gcm_server_settings", operationID: "deleteGcmServerSettings", serve: (*Handler).serveGcmDeleteGcmServerSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/gcm/set_gcm_propagation2_vs", operationID: "setGcmPropagation2VS", serve: (*Handler).serveGcmSetGcmPropagation2VSGeneric},
		{method: http.MethodGet, path: "/v1/server/gcm/check_if_gcm_server_settings_should_be_set", operationID: "checkIfGcmServerSettingsShouldBeSet", acceptsQuery: true, serve: (*Handler).serveGcmCheckIfGcmServerSettingsShouldBeSetGeneric},
		{method: http.MethodGet, path: "/v1/server/web/remote/get_certificate_info", operationID: "getRemoteWebCertificateInfo", acceptsQuery: true, serve: (*Handler).serveIWebSrvRemoteSettingsGetCertificateInfoGeneric},
		{method: http.MethodPost, path: "/v1/server/web/remote/set_custom_certificate", operationID: "setRemoteWebCustomCertificate", serve: (*Handler).serveIWebSrvRemoteSettingsSetCustomCertificateGeneric},
		{method: http.MethodGet, path: "/v1/server/web/remote/get_custom_pkg_http_fqdn", operationID: "getCustomPkgHttpFqdn", acceptsQuery: true, serve: (*Handler).serveIWebSrvRemoteSettingsGetCustomPkgHttpFqdnGeneric},
		{method: http.MethodPost, path: "/v1/server/web/remote/set_custom_pkg_http_fqdn", operationID: "setRemoteWebCustomPkgFqdn", serve: (*Handler).serveIWebSrvRemoteSettingsSetCustomPkgHttpFqdnGeneric},
		{method: http.MethodGet, path: "/v1/server/web/remote/is_host_web_server", operationID: "isHostWebServer", acceptsQuery: true, serve: (*Handler).serveIWebSrvRemoteSettingsIsHostWebServerGeneric},
		{method: http.MethodPost, path: "/v1/server/web/remote/set_remote_web_server_hosts", operationID: "setRemoteWebServerHosts", serve: (*Handler).serveIWebSrvRemoteSettingsSetRemoteWebServerHostsGeneric},
		{method: http.MethodPost, path: "/v1/server/web/remote/set_web_srv_remote_settings", operationID: "setWebSrvRemoteSettings", serve: (*Handler).serveIWebSrvRemoteSettingsSetWebSrvRemoteSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/web/remote/get_web_srv_remote_settings", operationID: "getWebSrvRemoteSettings", acceptsQuery: true, serve: (*Handler).serveIWebSrvRemoteSettingsGetWebSrvRemoteSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/web/get_certificate_info", operationID: "getCertificateInfo", acceptsQuery: true, serve: (*Handler).serveIWebSrvSettingsGetCertificateInfoGeneric},
		{method: http.MethodPost, path: "/v1/server/web/set_custom_certificate", operationID: "setWebCustomCertificate", serve: (*Handler).serveIWebSrvSettingsSetCustomCertificateGeneric},
		{method: http.MethodPost, path: "/v1/server/web/set_custom_pkg_http_fqdn", operationID: "setWebCustomPkgFqdn", serve: (*Handler).serveIWebSrvSettingsSetCustomPkgHttpFqdnGeneric},
		{method: http.MethodGet, path: "/v1/server/keys/export_dpe_keys", operationID: "exportDpeKeys", acceptsQuery: true, serve: (*Handler).serveKeyService2ExportDpeKeysGeneric},
		{method: http.MethodPost, path: "/v1/server/keys/import_dpe_keys", operationID: "importDpeKeys", serve: (*Handler).serveKeyService2ImportDpeKeysGeneric},
		{method: http.MethodGet, path: "/v1/server/ksn/verify_n_ksn_settings", operationID: "verifyNKsnSettings", acceptsQuery: true, serve: (*Handler).serveKsnInternalVerifyNKsnSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/ksn/get_n_ksn_eula", operationID: "getNKsnEula", acceptsQuery: true, serve: (*Handler).serveKsnInternalGetNKsnEulaGeneric},
		{method: http.MethodGet, path: "/v1/server/ksn/get_n_ksn_eulas", operationID: "getNKsnEulas", acceptsQuery: true, serve: (*Handler).serveKsnInternalGetNKsnEulasGeneric},
		{method: http.MethodPost, path: "/v1/server/ksn/send_ksn_statistics", operationID: "sendKsnStatistics", serve: (*Handler).serveKsnInternalSendKsnStatisticsGeneric},
		{method: http.MethodGet, path: "/v1/server/ksn/verify_kpsn_config_loc", operationID: "verifyKpsnConfigLoc", acceptsQuery: true, serve: (*Handler).serveKsnInternalVerifyKpsnConfigLocGeneric},
		{method: http.MethodPost, path: "/v1/server/migration/export", operationID: "export", serve: (*Handler).serveMigrationDataExportGeneric},
		{method: http.MethodPost, path: "/v1/server/migration/cancel_export", operationID: "cancelExport", serve: (*Handler).serveMigrationDataCancelExportGeneric},
		{method: http.MethodPost, path: "/v1/server/migration/import", operationID: "import", serve: (*Handler).serveMigrationDataImportGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/update_clients", operationID: "updateClients", serve: (*Handler).serveOAuth2UpdateClientsGeneric},
		{method: http.MethodDelete, path: "/v1/server/oauth2/delete_clients", operationID: "deleteClients", serve: (*Handler).serveOAuth2DeleteClientsGeneric},
		{method: http.MethodGet, path: "/v1/server/oauth2/get_new_clients", operationID: "getNewClients", acceptsQuery: true, serve: (*Handler).serveOAuth2GetNewClientsGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/approve_new_clients", operationID: "approveNewClients", serve: (*Handler).serveOAuth2ApproveNewClientsGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/decline_new_clients", operationID: "declineNewClients", serve: (*Handler).serveOAuth2DeclineNewClientsGeneric},
		{method: http.MethodGet, path: "/v1/server/oauth2/get_clients_to_registration", operationID: "getClientsToRegistration", acceptsQuery: true, serve: (*Handler).serveOAuth2GetClientsToRegistrationGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/confirm_clients_registration", operationID: "confirmClientsRegistration", serve: (*Handler).serveOAuth2ConfirmClientsRegistrationGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/decline_clients_registration", operationID: "declineClientsRegistration", serve: (*Handler).serveOAuth2DeclineClientsRegistrationGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/update_res_servers", operationID: "updateResServers", serve: (*Handler).serveOAuth2UpdateResServersGeneric},
		{method: http.MethodDelete, path: "/v1/server/oauth2/delete_res_servers", operationID: "deleteResServers", serve: (*Handler).serveOAuth2DeleteResServersGeneric},
		{method: http.MethodGet, path: "/v1/server/oauth2/get_new_res_servers", operationID: "getNewResServers", acceptsQuery: true, serve: (*Handler).serveOAuth2GetNewResServersGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/approve_new_res_servers", operationID: "approveNewResServers", serve: (*Handler).serveOAuth2ApproveNewResServersGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/decline_new_res_servers", operationID: "declineNewResServers", serve: (*Handler).serveOAuth2DeclineNewResServersGeneric},
		{method: http.MethodGet, path: "/v1/server/oauth2/get_res_servers_to_registration", operationID: "getResServersToRegistration", acceptsQuery: true, serve: (*Handler).serveOAuth2GetResServersToRegistrationGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/confirm_res_servers_registration", operationID: "confirmResServersRegistration", serve: (*Handler).serveOAuth2ConfirmResServersRegistrationGeneric},
		{method: http.MethodPost, path: "/v1/server/oauth2/decline_res_servers_registration", operationID: "declineResServersRegistration", serve: (*Handler).serveOAuth2DeclineResServersRegistrationGeneric},
		{method: http.MethodGet, path: "/v1/server/retrieved-files/get_info", operationID: "getInfo", acceptsQuery: true, serve: (*Handler).serveRetrFilesGetInfoGeneric},
		{method: http.MethodGet, path: "/v1/server/retrieved-files/get_info_async", operationID: "getInfoAsync", acceptsQuery: true, serve: (*Handler).serveRetrFilesGetInfoAsyncGeneric},
		{method: http.MethodGet, path: "/v1/server/retrieved-files/get_info_async2", operationID: "getInfoAsync2", acceptsQuery: true, serve: (*Handler).serveRetrFilesGetInfoAsync2Generic},
		{method: http.MethodPost, path: "/v1/server/retrieved-files/add_console_retr_request", operationID: "addConsoleRetrRequest", serve: (*Handler).serveRetrFilesAddConsoleRetrRequestGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/is_feature_active", operationID: "isFeatureActive", acceptsQuery: true, serve: (*Handler).serveServerTransportSettingsIsFeatureActiveGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/is_feature_active_ex", operationID: "isFeatureActiveEx", acceptsQuery: true, serve: (*Handler).serveServerTransportSettingsIsFeatureActiveExGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_feature_active", operationID: "setFeatureActive", serve: (*Handler).serveServerTransportSettingsSetFeatureActiveGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_feature_active_ex", operationID: "setFeatureActiveEx", serve: (*Handler).serveServerTransportSettingsSetFeatureActiveExGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_feature_settings", operationID: "setFeatureSettings", serve: (*Handler).serveServerTransportSettingsSetFeatureSettingsGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_feature_settings_ex", operationID: "setFeatureSettingsEx", serve: (*Handler).serveServerTransportSettingsSetFeatureSettingsExGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_feature_settings", operationID: "getFeatureSettings", acceptsQuery: true, serve: (*Handler).serveServerTransportSettingsGetFeatureSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_feature_settings_ex", operationID: "getFeatureSettingsEx", acceptsQuery: true, serve: (*Handler).serveServerTransportSettingsGetFeatureSettingsExGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_custom_srv_certificate_info", operationID: "getCustomSrvCertificateInfo", acceptsQuery: true, serve: (*Handler).serveServerTransportSettingsGetCustomSrvCertificateInfoGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_custom_srv_certificate_info_ex", operationID: "getCustomSrvCertificateInfoEx", acceptsQuery: true, serve: (*Handler).serveServerTransportSettingsGetCustomSrvCertificateInfoExGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_custom_srv_certificate", operationID: "setCustomSrvCertificate", serve: (*Handler).serveServerTransportSettingsSetCustomSrvCertificateGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_custom_srv_certificate_ex", operationID: "setCustomSrvCertificateEx", serve: (*Handler).serveServerTransportSettingsSetCustomSrvCertificateExGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/check_default_certificate_exists", operationID: "checkDefaultCertificateExists", acceptsQuery: true, serve: (*Handler).serveServerTransportSettingsCheckDefaultCertificateExistsGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/set_or_create_default_certificate", operationID: "setOrCreateDefaultCertificate", serve: (*Handler).serveServerTransportSettingsSetOrCreateDefaultCertificateGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_default_connection_settings", operationID: "getDefaultConnectionSettings", acceptsQuery: true, serve: (*Handler).serveServerTransportSettingsGetDefaultConnectionSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_current_connection_settings", operationID: "getCurrentConnectionSettings", acceptsQuery: true, serve: (*Handler).serveServerTransportSettingsGetCurrentConnectionSettingsGeneric},
		{method: http.MethodGet, path: "/v1/server/transport/get_current_connection_settings_ex", operationID: "getCurrentConnectionSettingsEx", acceptsQuery: true, serve: (*Handler).serveServerTransportSettingsGetCurrentConnectionSettingsExGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/reset_default_reserve_certificate", operationID: "resetDefaultReserveCertificate", serve: (*Handler).serveServerTransportSettingsResetDefaultReserveCertificateGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/reset_cstm_reserve_certificate", operationID: "resetCstmReserveCertificate", serve: (*Handler).serveServerTransportSettingsResetCstmReserveCertificateGeneric},
		{method: http.MethodPost, path: "/v1/server/transport/reset_cstm_reserve_certificate_ex", operationID: "resetCstmReserveCertificateEx", serve: (*Handler).serveServerTransportSettingsResetCstmReserveCertificateExGeneric},
		{method: http.MethodPost, path: "/v1/app-control/adsec/approve_detect", operationID: "approveDetect", serve: (*Handler).serveAdSecManagerApproveDetectGeneric},
		{method: http.MethodPost, path: "/v1/app-control/adsec/disprove_detect", operationID: "disproveDetect", serve: (*Handler).serveAdSecManagerDisproveDetectGeneric},
		{method: http.MethodGet, path: "/v1/app-control/exe/get_exe_file_info", operationID: "getExeFileInfo", acceptsQuery: true, serve: (*Handler).serveAppCtrlGetExeFileInfoGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/create_category", operationID: "createCategory", serve: (*Handler).serveFileCategorizer2CreateCategoryGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_category", operationID: "getCategory", acceptsQuery: true, serve: (*Handler).serveFileCategorizer2GetCategoryGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_category_by_uuid", operationID: "getCategoryByUUID", acceptsQuery: true, serve: (*Handler).serveFileCategorizer2GetCategoryByUUIDGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/update_category", operationID: "updateCategory", serve: (*Handler).serveFileCategorizer2UpdateCategoryGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/force_category_update", operationID: "forceCategoryUpdate", serve: (*Handler).serveFileCategorizer2ForceCategoryUpdateGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/do_static_analysis_async", operationID: "doStaticAnalysisAsync", serve: (*Handler).serveFileCategorizer2DoStaticAnalysisAsyncGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/do_static_analysis_async2", operationID: "doStaticAnalysisAsync2", serve: (*Handler).serveFileCategorizer2DoStaticAnalysisAsync2Generic},
		{method: http.MethodPost, path: "/v1/app-control/categories/do_test_static_analysis_async", operationID: "doTestStaticAnalysisAsync", serve: (*Handler).serveFileCategorizer2DoTestStaticAnalysisAsyncGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/do_test_static_analysis_async2", operationID: "doTestStaticAnalysisAsync2", serve: (*Handler).serveFileCategorizer2DoTestStaticAnalysisAsync2Generic},
		{method: http.MethodPost, path: "/v1/app-control/categories/finish_static_analysis", operationID: "finishStaticAnalysis", serve: (*Handler).serveFileCategorizer2FinishStaticAnalysisGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_serialized_category_body", operationID: "getSerializedCategoryBody", acceptsQuery: true, serve: (*Handler).serveFileCategorizer2GetSerializedCategoryBodyGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_serialized_category_body2", operationID: "getSerializedCategoryBody2", acceptsQuery: true, serve: (*Handler).serveFileCategorizer2GetSerializedCategoryBody2Generic},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_file_metadata", operationID: "getFileMetadata", acceptsQuery: true, serve: (*Handler).serveFileCategorizer2GetFileMetadataGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_files_metadata", operationID: "getFilesMetadata", acceptsQuery: true, serve: (*Handler).serveFileCategorizer2GetFilesMetadataGeneric},
		{method: http.MethodGet, path: "/v1/app-control/categories/get_files_metadata_from_msi", operationID: "getFilesMetadataFromMSI", acceptsQuery: true, serve: (*Handler).serveFileCategorizer2GetFilesMetadataFromMSIGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/cancel_file_metadata_operations", operationID: "cancelFileMetadataOperations", serve: (*Handler).serveFileCategorizer2CancelFileMetadataOperationsGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/add_expressions", operationID: "addExpressions", serve: (*Handler).serveFileCategorizer2AddExpressionsGeneric},
		{method: http.MethodPost, path: "/v1/app-control/categories/update_expressions", operationID: "updateExpressions", serve: (*Handler).serveFileCategorizer2UpdateExpressionsGeneric},
		{method: http.MethodDelete, path: "/v1/app-control/categories/delete_expression", operationID: "deleteExpression", serve: (*Handler).serveFileCategorizer2DeleteExpressionGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/can_install_certificate", operationID: "canInstallCertificate", acceptsQuery: true, serve: (*Handler).serveIOsMdmCertOpenCanInstallCertificateGeneric},
		{method: http.MethodPost, path: "/v1/mobile/certs/generate_reserve_server_certificate", operationID: "generateReserveServerCertificate", serve: (*Handler).serveIOsMdmCertOpenGenerateReserveServerCertificateGeneric},
		{method: http.MethodPost, path: "/v1/mobile/certs/set_certificate_async2", operationID: "setCertificateAsync2", serve: (*Handler).serveMdmCertCtrlSetCertificateAsync2Generic},
		{method: http.MethodPost, path: "/v1/mobile/certs/cancel_set_certificate2", operationID: "cancelSetCertificate2", serve: (*Handler).serveMdmCertCtrlCancelSetCertificate2Generic},
		{method: http.MethodPost, path: "/v1/mobile/certs/generate_package_async2", operationID: "generatePackageAsync2", serve: (*Handler).serveMdmCertCtrlGeneratePackageAsync2Generic},
		{method: http.MethodPost, path: "/v1/mobile/certs/cancel_generate_package2", operationID: "cancelGeneratePackage2", serve: (*Handler).serveMdmCertCtrlCancelGeneratePackage2Generic},
		{method: http.MethodPost, path: "/v1/mobile/certs/renew_certificate", operationID: "renewCertificate", serve: (*Handler).serveMdmCertCtrlRenewCertificateGeneric},
		{method: http.MethodPost, path: "/v1/mobile/certs/set_certificate_tag", operationID: "setCertificateTag", serve: (*Handler).serveMdmCertCtrlSetCertificateTagGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_restore_data", operationID: "getRestoreData", acceptsQuery: true, serve: (*Handler).serveMdmCertCtrlGetRestoreDataGeneric},
		{method: http.MethodDelete, path: "/v1/mobile/certs/delete_certificates", operationID: "deleteCertificates", serve: (*Handler).serveMdmCertCtrlDeleteCertificatesGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_certificate_public", operationID: "getCertificatePublic", acceptsQuery: true, serve: (*Handler).serveMdmCertCtrlGetCertificatePublicGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/check_pki_account", operationID: "checkPkiAccount", acceptsQuery: true, serve: (*Handler).serveMdmCertCtrlCheckPkiAccountGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_pki_templates", operationID: "getPkiTemplates", acceptsQuery: true, serve: (*Handler).serveMdmCertCtrlGetPkiTemplatesGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_pki_templates_by_eku", operationID: "getPkiTemplatesByEKU", acceptsQuery: true, serve: (*Handler).serveMdmCertCtrlGetPkiTemplatesByEKUGeneric},
		{method: http.MethodPost, path: "/v1/mobile/certs/update_issuance_settings", operationID: "updateIssuanceSettings", serve: (*Handler).serveMdmCertCtrlUpdateIssuanceSettingsGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_issuance_settings_by_type", operationID: "getIssuanceSettingsByType", acceptsQuery: true, serve: (*Handler).serveMdmCertCtrlGetIssuanceSettingsByTypeGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_packages_by_package_product", operationID: "getPackagesByPackageProduct", acceptsQuery: true, serve: (*Handler).serveMdmCertCtrlGetPackagesByPackageProductGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/check_mail_notification_settings", operationID: "checkMailNotificationSettings", acceptsQuery: true, serve: (*Handler).serveMdmCertCtrlCheckMailNotificationSettingsGeneric},
		{method: http.MethodGet, path: "/v1/mobile/certs/get_pki_agent_settings", operationID: "getPkiAgentSettings", acceptsQuery: true, serve: (*Handler).serveMdmCertCtrlGetPkiAgentSettingsGeneric},
		{method: http.MethodPost, path: "/v1/mobile/certs/set_pki_agent_settings", operationID: "setPkiAgentSettings", serve: (*Handler).serveMdmCertCtrlSetPkiAgentSettingsGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/update_device", operationID: "updateMobileDevice", serve: (*Handler).serveUserDevicesUpdateDeviceGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_device", operationID: "getMobileDevice", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetDeviceGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_latest_device_activity_date", operationID: "getLatestDeviceActivityDate", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetLatestDeviceActivityDateGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/glue_devices", operationID: "glueDevices", serve: (*Handler).serveUserDevicesGlueDevicesGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/create_enrollment_package", operationID: "createEnrollmentPackage", serve: (*Handler).serveUserDevicesCreateEnrollmentPackageGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_packages", operationID: "getEnrollmentPackages", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetEnrollmentPackagesGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_packages_ex", operationID: "getEnrollmentPackagesEx", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetEnrollmentPackagesExGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_package", operationID: "getEnrollmentPackage", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetEnrollmentPackageGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_package_ex", operationID: "getEnrollmentPackageEx", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetEnrollmentPackageExGeneric},
		{method: http.MethodDelete, path: "/v1/mobile/devices/delete_enrollment_package", operationID: "deleteEnrollmentPackage", serve: (*Handler).serveUserDevicesDeleteEnrollmentPackageGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_package_file_info", operationID: "getEnrollmentPackageFileInfo", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetEnrollmentPackageFileInfoGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_enrollment_package_file_data", operationID: "getEnrollmentPackageFileData", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetEnrollmentPackageFileDataGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/post_command", operationID: "postCommand", serve: (*Handler).serveUserDevicesPostCommandGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/post_command2", operationID: "postCommand2", serve: (*Handler).serveUserDevicesPostCommand2Generic},
		{method: http.MethodPost, path: "/v1/mobile/devices/recall_command", operationID: "recallCommand", serve: (*Handler).serveUserDevicesRecallCommandGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_commands", operationID: "getCommands", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetCommandsGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_commands_all", operationID: "getCommandsAll", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetCommandsAllGeneric},
		{method: http.MethodDelete, path: "/v1/mobile/devices/delete_command", operationID: "deleteCommand", serve: (*Handler).serveUserDevicesDeleteCommandGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_deciphered_command_list", operationID: "getDecipheredCommandList", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetDecipheredCommandListGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/generate_qr_code", operationID: "generateQRCode", serve: (*Handler).serveUserDevicesGenerateQRCodeGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_journal_records", operationID: "getJournalRecords", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetJournalRecordsGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_sync_info", operationID: "getMobileSyncInfo", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetSyncInfoGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_mobile_agent_setting_storage_data", operationID: "getMobileAgentSettingStorageData", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetMobileAgentSettingStorageDataGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/create_enrollment_package2", operationID: "createEnrollmentPackage2", serve: (*Handler).serveUserDevicesCreateEnrollmentPackage2Generic},
		{method: http.MethodPost, path: "/v1/mobile/devices/create_enrollment_package2_ex", operationID: "createEnrollmentPackage2Ex", serve: (*Handler).serveUserDevicesCreateEnrollmentPackage2ExGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/create_enrollment_packages", operationID: "createEnrollmentPackages", serve: (*Handler).serveUserDevicesCreateEnrollmentPackagesGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/create_enrollment_packages_multi", operationID: "createEnrollmentPackagesMulti", serve: (*Handler).serveUserDevicesCreateEnrollmentPackagesMultiGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_devices_extra_data", operationID: "getDevicesExtraData", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetDevicesExtraDataGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/set_safe_browser_autoinstall_flag", operationID: "setSafeBrowserAutoinstallFlag", serve: (*Handler).serveUserDevicesSetSafeBrowserAutoinstallFlagGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/ssp_login_allowed", operationID: "sspLoginAllowed", serve: (*Handler).serveUserDevicesSspLoginAllowedGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/generate_qr_code_multi", operationID: "generateQRCodeMulti", serve: (*Handler).serveUserDevicesGenerateQRCodeMultiGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_journal_records2", operationID: "getJournalRecords2", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetJournalRecords2Generic},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_journal_command_result", operationID: "getJournalCommandResult", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetJournalCommandResultGeneric},
		{method: http.MethodPost, path: "/v1/mobile/devices/save_eula_and_accept", operationID: "saveEulaAndAccept", serve: (*Handler).serveUserDevicesSaveEulaAndAcceptGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/is_eula_accepted", operationID: "isEulaAccepted", acceptsQuery: true, serve: (*Handler).serveUserDevicesIsEulaAcceptedGeneric},
		{method: http.MethodGet, path: "/v1/mobile/devices/get_hosts_umdm_info", operationID: "getHostsUmdmInfo", acceptsQuery: true, serve: (*Handler).serveUserDevicesGetHostsUmdmInfoGeneric},
	}
}

func (h *Handler) serveRemoteWebHostsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().RemoteWebServerHosts(ctx)
	})
}

func (h *Handler) serveAdfsSsoCreateNonceAndStateForUserSessionGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "createAdfsNonceAndState", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().AdfsSsoCreateNonceAndStateForUserSessionGeneric(ctx, params)
	})
}

func (h *Handler) serveEntraIdSsoCreateNonceAndStateForUserSessionGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "createEntraIdNonceAndState", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().EntraIdSsoCreateNonceAndStateForUserSessionGeneric(ctx, params)
	})
}

func (h *Handler) serveIWebSrvRemoteSettingsIsHostWebServerGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().IWebSrvRemoteSettingsIsHostWebServerGeneric(ctx, params)
	})
}

func (h *Handler) serveIWebSrvRemoteSettingsSetRemoteWebServerHostsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setRemoteWebServerHosts", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().IWebSrvRemoteSettingsSetRemoteWebServerHostsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveKeyService2ExportDpeKeysGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().KeyService2ExportDpeKeysGeneric(ctx, params)
	})
}

func (h *Handler) serveKeyService2ImportDpeKeysGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "importDpeKeys", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().KeyService2ImportDpeKeysGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveKsnInternalGetNKsnEulaGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().KsnInternalGetNKsnEulaGeneric(ctx, params)
	})
}

func (h *Handler) serveKsnInternalGetNKsnEulasGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().KsnInternalGetNKsnEulasGeneric(ctx, params)
	})
}

func (h *Handler) serveAdfsSsoGetAdfsEnabledGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().AdfsSsoGetAdfsEnabledGeneric(ctx, params)
	})
}

func (h *Handler) serveAdfsSsoGetJwksGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().AdfsSsoGetJwksGeneric(ctx, params)
	})
}

func (h *Handler) serveAdfsSsoGetSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().AdfsSsoGetSettingsGeneric(ctx, params)
	})
}

func (h *Handler) serveAdfsSsoSetAdfsEnabledGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setAdfsEnabled", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().AdfsSsoSetAdfsEnabledGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAdfsSsoSetSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setAdfsSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().AdfsSsoSetSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveIsCloudSQLGet(w *responseWriter, r *http.Request, requestID string) {
	ct, ok := parseQueryInt(r, "cloud_type", 0)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid cloud_type", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().IsCloudSQL(ctx, ct)
		return map[string]any{"cloud_type": ct, "is_cloud_sql": v}, err
	})
}

func (h *Handler) serveIsLinuxSQLGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().IsLinuxSQL(ctx)
		return map[string]any{"is_linux_sql": v}, err
	})
}

func (h *Handler) serveManagedAgentlessGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().ManagedDevicesAgentless(ctx)
		return map[string]any{"count": v}, err
	})
}

func (h *Handler) serveManagedKSMGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().ManagedDevicesKSM(ctx)
		return map[string]any{"count": v}, err
	})
}

func (h *Handler) serveRetrFilesAddConsoleRetrRequestGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "addConsoleRetrRequest", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().RetrFilesAddConsoleRetrRequestGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveRetrFilesGetInfoAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().RetrFilesGetInfoAsync2Generic(ctx, params)
	})
}

func (h *Handler) serveRetrFilesGetInfoAsyncGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().RetrFilesGetInfoAsyncGeneric(ctx, params)
	})
}

func (h *Handler) serveRetrFilesGetInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().RetrFilesGetInfoGeneric(ctx, params)
	})
}

func (h *Handler) serveWebCustomPkgFqdnGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().WebSrvCustomPkgHttpFqdn(ctx)
		return map[string]any{"fqdn": v}, err
	})
}

func (h *Handler) serveKsnInternalSendKsnStatisticsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "sendKsnStatistics", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().KsnInternalSendKsnStatisticsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2ResServersList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().OAuth2ResourceServers(ctx)
	})
}

func (h *Handler) serveAdmServerSettingsChangeSharedFolderGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "changeSharedFolder", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().AdmServerSettingsChangeSharedFolderGeneric(ctx, params)
	})
}

func (h *Handler) serveGcmGetGcmServerSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().GcmGetGcmServerSettingsExGeneric(ctx, params)
	})
}

func (h *Handler) serveGcmUpdateGcmServerSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "updateGcmServerSettings", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().GcmUpdateGcmServerSettingsGeneric(ctx, params)
	})
}

func (h *Handler) serveGcmUpdateGcmServerSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "updateGcmServerSettingsEx", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().GcmUpdateGcmServerSettingsExGeneric(ctx, params)
	})
}

func (h *Handler) serveGcmDeleteGcmServerSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteGcmServerSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().GcmDeleteGcmServerSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGcmCheckIfGcmServerSettingsShouldBeSetGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().GcmCheckIfGcmServerSettingsShouldBeSetGeneric(ctx, params)
	})
}

func (h *Handler) serveOAuth2UpdateResServersGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateResServers", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2UpdateResServersGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2DeleteResServersGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteResServers", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2DeleteResServersGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2GetNewResServersGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().OAuth2GetNewResServersGeneric(ctx, params)
	})
}

func (h *Handler) serveOAuth2ApproveNewResServersGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "approveNewResServers", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2ApproveNewResServersGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2DeclineNewResServersGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "declineNewResServers", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2DeclineNewResServersGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2GetResServersToRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.Server().OAuth2GetResServersToRegistrationGeneric(ctx, params)
	})
}

func (h *Handler) serveOAuth2ConfirmResServersRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "confirmResServersRegistration", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2ConfirmResServersRegistrationGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveOAuth2DeclineResServersRegistrationGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "declineResServersRegistration", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().OAuth2DeclineResServersRegistrationGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}
