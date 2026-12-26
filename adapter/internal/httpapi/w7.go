package httpapi

import (
	"context"
	"encoding/json/jsontext"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func w7Routes() []route {
	return []route{
		// W7 Server Settings
		{method: http.MethodGet, path: "/v1/server/shared-folder", operationID: "getAdmSharedFolder", serve: (*Handler).serveAdmSharedFolderGet},
		{method: http.MethodGet, path: "/v1/server/database/size", operationID: "getDatabaseSize", serve: (*Handler).serveDBSizeGet},
		{method: http.MethodGet, path: "/v1/server/database/data-size", operationID: "getDatabaseDataSize", serve: (*Handler).serveDBDataSizeGet},
		{method: http.MethodGet, path: "/v1/server/database/events-count", operationID: "getDatabaseEventsCount", serve: (*Handler).serveDBEventsCountGet},
		{method: http.MethodGet, path: "/v1/server/database/is-cloud-sql", operationID: "getDatabaseIsCloudSql", serve: (*Handler).serveIsCloudSQLGet},
		{method: http.MethodGet, path: "/v1/server/database/is-linux-sql", operationID: "getDatabaseIsLinuxSql", serve: (*Handler).serveIsLinuxSQLGet},
		{method: http.MethodGet, path: "/v1/server/sso/entra-id/enabled", operationID: "getEntraIdEnabled", serve: (*Handler).serveEntraIdEnabledGet},
		{method: http.MethodGet, path: "/v1/server/sso/entra-id/settings", operationID: "getEntraIdSettings", serve: (*Handler).serveEntraIdSettingsGet},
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

		// W7 Application Control
		{method: http.MethodGet, path: "/v1/app-control/categories/mod-counter", operationID: "getFileCategoriesModCounter", serve: (*Handler).serveFileCatModCounterGet},
		{method: http.MethodGet, path: "/v1/app-control/categories/sync-id", operationID: "getFileCategoriesSyncId", serve: (*Handler).serveFileCatSyncIDGet},
		{method: http.MethodGet, path: "/v1/app-control/categories/{ref}/ref-policies", operationID: "getFileCategoryRefPolicies", serve: (*Handler).serveFileCatRefPoliciesGet},
		{method: http.MethodDelete, path: "/v1/app-control/categories/{ref}", operationID: "deleteFileCategory", serve: (*Handler).serveFileCatDelete},
		{method: http.MethodDelete, path: "/v1/app-control/categories/{ref}/preview", operationID: "previewDeleteFileCategory", serve: serveDeleteByIntRefPreviewFor("/v1/app-control/categories/{ref}/preview", "deleteFileCategory", adapter.RefKindCategory)},

		// W7 Mobile Devices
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

func (h *Handler) serveWebCustomPkgFqdnGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().WebSrvCustomPkgHttpFqdn(ctx)
		return map[string]any{"fqdn": v}, err
	})
}

func (h *Handler) serveRemoteWebHostsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		raw, err := h.client.Server().RemoteWebServerHosts(ctx)
		return map[string]any{"items": jsontext.Value(raw)}, err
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
		return map[string]any{"items": items}, err
	})
}

func (h *Handler) serveModulesIntegrityGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ModulesIntegrityInfo(ctx)
	})
}

func (h *Handler) serveOAuth2ClientsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		raw, err := h.client.Server().OAuth2Clients(ctx)
		return map[string]any{"items": jsontext.Value(raw)}, err
	})
}

func (h *Handler) serveOAuth2ResServersList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		raw, err := h.client.Server().OAuth2ResourceServers(ctx)
		return map[string]any{"items": jsontext.Value(raw)}, err
	})
}

func (h *Handler) serveManagedKSMGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().ManagedDevicesKSM(ctx)
		return map[string]any{"count": v}, err
	})
}

func (h *Handler) serveManagedAgentlessGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().ManagedDevicesAgentless(ctx)
		return map[string]any{"count": v}, err
	})
}

func (h *Handler) serveFileCatModCounterGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.AppControl().CategoriesModificationCounter(ctx)
		return map[string]any{"counter": v}, err
	})
}

func (h *Handler) serveFileCatSyncIDGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.AppControl().CategoriesSyncID(ctx)
		return map[string]any{"sync_id": v}, err
	})
}

func (h *Handler) serveFileCatRefPoliciesGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/app-control/categories/{ref}/ref-policies", adapter.RefKindCategory, func(ctx context.Context, id int) (any, error) {
		items, err := h.client.AppControl().CategoryRefPolicies(ctx, id)
		return map[string]any{"items": items}, err
	})
}

func (h *Handler) serveFileCatDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/app-control/categories/{ref}", "deleteFileCategory", adapter.RefKindCategory, func(ctx context.Context, id int) error {
		return h.client.AppControl().DeleteCategory(ctx, id)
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
		return map[string]any{"items": items}, err
	})
}

func (h *Handler) serveMobileCommandsLibList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Mobile().CommandsLibrary(ctx)
		return map[string]any{"items": items}, err
	})
}

func (h *Handler) serveMobileSafeBrowserGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Mobile().SafeBrowserAutoinstall(ctx)
		return map[string]any{"enabled": v}, err
	})
}

func (h *Handler) serveMobileUnacceptedEulasList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		raw, err := h.client.Mobile().UnacceptedEulaIDs(ctx)
		return map[string]any{"items": jsontext.Value(raw)}, err
	})
}

func (h *Handler) serveMobileDevicesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		raw, err := h.client.Mobile().Devices(ctx)
		return map[string]any{"items": jsontext.Value(raw)}, err
	})
}

func (h *Handler) serveMobileDeviceDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/mobile/devices/{ref}", "deleteMobileDevice", adapter.RefKindMobileDevice, func(ctx context.Context, id int) error {
		return h.client.Mobile().DeleteDevice(ctx, id)
	})
}
