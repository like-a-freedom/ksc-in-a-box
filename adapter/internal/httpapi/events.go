package httpapi

import (
	"context"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveNotificationSettingsGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) { return h.client.Events().NotificationSettings(ctx) })
}

func (h *Handler) serveNotificationLimitsGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) { return h.client.Events().NotificationLimits(ctx) })
}

func (h *Handler) serveSiemSettingsGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) { return h.client.Events().SiemSettings(ctx) })
}

func (h *Handler) serveSmsSendersAllowedGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) {
		ok, err := h.client.Events().HasAllowedSmsSenders(ctx)
		if err != nil {
			return nil, err
		}
		return map[string]any{"allowed": ok}, nil
	})
}

func (h *Handler) serveSpamListGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) { return h.client.Events().SpamList(ctx) })
}

func (h *Handler) serveIncidentDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/incidents/{ref}", "deleteIncident", adapter.RefKindIncident, h.client.Incidents().Delete)
}

func (h *Handler) serveNotificationSettingsSet(w *responseWriter, r *http.Request, requestID string) {
	var body settingsMapBody
	h.serveWriteBody(w, r, requestID, "setNotificationSettings", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Events().SetNotificationSettings(ctx, body.Settings); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveNotificationTest(w *responseWriter, r *http.Request, requestID string) {
	var body notifTestBody
	h.serveWriteBody(w, r, requestID, "testNotification", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Events().TestNotification(ctx, body.Type, body.Settings); err != nil {
			return nil, 0, err
		}
		return map[string]any{"sent": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveNotificationLimitsSet(w *responseWriter, r *http.Request, requestID string) {
	var body settingsMapBody
	h.serveWriteBody(w, r, requestID, "setNotificationLimits", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Events().SetNotificationLimits(ctx, body.Settings); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSiemSettingsSet(w *responseWriter, r *http.Request, requestID string) {
	var body settingsMapBody
	h.serveWriteBody(w, r, requestID, "setSiemSettings", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Events().SetSiemSettings(ctx, body.Settings); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSiemSettingsTest(w *responseWriter, r *http.Request, requestID string) {
	var body settingsMapBody
	h.serveWriteBody(w, r, requestID, "testSiemSettings", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Events().TestSiemSettings(ctx, body.Settings); err != nil {
			return nil, 0, err
		}
		return map[string]any{"sent": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSmsSendersAllow(w *responseWriter, r *http.Request, requestID string) {
	var body smsAllowBody
	h.serveWriteBody(w, r, requestID, "allowSmsSenders", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Events().AllowSmsSenders(ctx, body.Statuses); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSpamRemove(w *responseWriter, r *http.Request, requestID string) {
	var body spamIDsBody
	h.serveWriteBody(w, r, requestID, "removeSpamEvents", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Events().RemoveSpam(ctx, body.IDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"removed": len(body.IDs)}, http.StatusOK, nil
	})
}

func (h *Handler) serveSpamExclusionAdd(w *responseWriter, r *http.Request, requestID string) {
	var body spamIDsBody
	h.serveWriteBody(w, r, requestID, "addSpamExclusion", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Events().AddSpamExclusion(ctx, body.IDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"added": len(body.IDs)}, http.StatusOK, nil
	})
}

func (h *Handler) serveSpamExclusionRemove(w *responseWriter, r *http.Request, requestID string) {
	var body spamIDsBody
	h.serveWriteBody(w, r, requestID, "removeSpamExclusion", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Events().RemoveSpamExclusion(ctx, body.IDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"removed": len(body.IDs)}, http.StatusOK, nil
	})
}

// --- Event processing ---

func (h *Handler) serveEventProcessingCreate(w *responseWriter, r *http.Request, requestID string) {
	var body eventProcessingBody
	h.serveWriteBody(w, r, requestID, "createEventProcessing", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Events().CreateProcessing(ctx, body.Fields, body.Order, body.LifetimeSec, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"iterator": id}, http.StatusCreated, nil
	})
}

func (h *Handler) serveEventProcessingCreate2(w *responseWriter, r *http.Request, requestID string) {
	var body eventProcessingBody
	h.serveWriteBody(w, r, requestID, "createEventProcessing2", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Events().CreateProcessing2(ctx, body.Filter, body.Fields, body.Order, body.LifetimeSec, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"iterator": id}, http.StatusCreated, nil
	})
}

func (h *Handler) serveKillChainGet(w *responseWriter, r *http.Request, requestID string) {
	hostID := r.URL.Query().Get("host_id")
	elementID := r.URL.Query().Get("element_id")
	if hostID == "" || elementID == "" {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "host_id and element_id query parameters are required", requestID, "", nil)
		return
	}
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Events().KillChain(ctx, hostID, elementID)
	})
}

func (h *Handler) serveKillChainGet2(w *responseWriter, r *http.Request, requestID string) {
	hostID := r.URL.Query().Get("host_id")
	elementID := r.URL.Query().Get("element_id")
	product := r.URL.Query().Get("product")
	version := r.URL.Query().Get("version")
	if hostID == "" || elementID == "" {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "host_id and element_id query parameters are required", requestID, "", nil)
		return
	}
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Events().KillChain2(ctx, hostID, product, version, elementID)
	})
}

// --- Incidents ---

func (h *Handler) serveIncidentsFind(w *responseWriter, r *http.Request, requestID string) {
	filter := r.URL.Query().Get("filter")
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Events().FindIncidents(ctx, filter, nil, nil, 60)
	})
}

func (h *Handler) serveIncidentCreate(w *responseWriter, r *http.Request, requestID string) {
	var body dataBody
	h.serveWriteBody(w, r, requestID, "createIncident", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Events().CreateIncident(ctx, body.Data)
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindIncident, id)
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": id, "ref": ref.String()}, http.StatusCreated, nil
	})
}

func (h *Handler) serveIncidentUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/incidents/{ref}", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindIncident)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body dataBody
	h.serveWriteBody(w, r, requestID, "updateIncident", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Events().UpdateIncident(ctx, id, body.Data); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

// --- Queries ---

func eventRoutes() []route {
	return []route{
		{method: http.MethodPatch, path: "/v1/events/notifications/settings", operationID: "setNotificationSettings", serve: (*Handler).serveNotificationSettingsSet},
		{method: http.MethodPost, path: "/v1/events/notifications/test", operationID: "testNotification", serve: (*Handler).serveNotificationTest},
		{method: http.MethodPatch, path: "/v1/events/notifications/limits", operationID: "setNotificationLimits", serve: (*Handler).serveNotificationLimitsSet},
		{method: http.MethodPost, path: "/v1/events/processing", operationID: "createEventProcessing", serve: (*Handler).serveEventProcessingCreate},
		{method: http.MethodPost, path: "/v1/events/processing2", operationID: "createEventProcessing2", serve: (*Handler).serveEventProcessingCreate2},
		{method: http.MethodPost, path: "/v1/events/processing/for-host", operationID: "createEventProcessingForHost", serve: (*Handler).serveEventProcessingForHost},
		{method: http.MethodPost, path: "/v1/events/processing2/for-host", operationID: "createEventProcessingForHost2", serve: (*Handler).serveEventProcessingForHost2},
		{method: http.MethodGet, path: "/v1/events/killchain", operationID: "getKillChainByIds", acceptsQuery: true, serve: (*Handler).serveKillChainGet},
		{method: http.MethodGet, path: "/v1/events/killchain2", operationID: "getKillChainByIds2", acceptsQuery: true, serve: (*Handler).serveKillChainGet2},
		{method: http.MethodPatch, path: "/v1/events/siem/settings", operationID: "setSiemSettings", serve: (*Handler).serveSiemSettingsSet},
		{method: http.MethodPost, path: "/v1/events/siem/test", operationID: "testSiemSettings", serve: (*Handler).serveSiemSettingsTest},
		{method: http.MethodPatch, path: "/v1/events/sms/allowed", operationID: "allowSmsSenders", serve: (*Handler).serveSmsSendersAllow},
		{method: http.MethodPost, path: "/v1/events/spam/remove", operationID: "removeSpamEvents", serve: (*Handler).serveSpamRemove},
		{method: http.MethodPost, path: "/v1/events/spam/exclusion", operationID: "addSpamExclusion", serve: (*Handler).serveSpamExclusionAdd},
		{method: http.MethodDelete, path: "/v1/events/spam/exclusion", operationID: "removeSpamExclusion", serve: (*Handler).serveSpamExclusionRemove},
		{method: http.MethodGet, path: "/v1/incidents", operationID: "findIncidents", acceptsQuery: true, serve: (*Handler).serveIncidentsFind},
		{method: http.MethodPost, path: "/v1/incidents", operationID: "createIncident", serve: (*Handler).serveIncidentCreate},
		{method: http.MethodPatch, path: "/v1/incidents/{ref}", operationID: "updateIncident", serve: (*Handler).serveIncidentUpdate},
		{method: http.MethodGet, path: "/v1/queries/ids", operationID: "listQueryIds", acceptsQuery: true, serve: (*Handler).serveQueryIDsList},
		{method: http.MethodGet, path: "/v1/queries/by-type", operationID: "listQueriesByType", acceptsQuery: true, serve: (*Handler).serveQueriesByTypeList},
		{method: http.MethodPost, path: "/v1/queries", operationID: "createQuery", serve: (*Handler).serveQueryCreate},
		{method: http.MethodPatch, path: "/v1/queries/{ref}", operationID: "updateQuery", serve: (*Handler).serveQueryUpdate},
		{method: http.MethodGet, path: "/v1/queries/{ref}/export", operationID: "exportQuery", serve: (*Handler).serveQueryExport},
		{method: http.MethodPost, path: "/v1/queries/import", operationID: "importQuery", serve: (*Handler).serveQueryImport},
		{method: http.MethodGet, path: "/v1/reports/types/{ref}", operationID: "getReportTypeDetailedInfo", serve: (*Handler).serveReportTypeInfoGet},
		{method: http.MethodGet, path: "/v1/reports/default-info", operationID: "getDefaultReportInfo", acceptsQuery: true, serve: (*Handler).serveReportDefaultInfoGet},
		{method: http.MethodPost, path: "/v1/reports", operationID: "createReport", serve: (*Handler).serveReportCreate},
		{method: http.MethodPatch, path: "/v1/reports/{ref}", operationID: "updateReport", serve: (*Handler).serveReportUpdate},
		{method: http.MethodPost, path: "/v1/reports/{ref}/execute", operationID: "executeReportAsync", serve: (*Handler).serveReportExecuteAsync},
		{method: http.MethodGet, path: "/v1/reports/execute/{ref}/data", operationID: "getReportAsyncData", acceptsQuery: true, serve: (*Handler).serveReportAsyncDataGet},
		{method: http.MethodPost, path: "/v1/reports/execute/cancel", operationID: "cancelReportAsync", serve: (*Handler).serveReportAsyncCancel},
		{method: http.MethodPost, path: "/v1/reports/chart", operationID: "createReportChartPng", serve: (*Handler).serveReportChartPNG},
		{method: http.MethodGet, path: "/v1/reports/ids", operationID: "listReportIds", serve: (*Handler).serveReportIDsList},
		{method: http.MethodGet, path: "/v1/reports/{ref}/common", operationID: "getReportCommonData", serve: (*Handler).serveReportCommonGet},
		{method: http.MethodGet, path: "/v1/reports/{ref}/constant-output", operationID: "getReportConstantOutput", acceptsQuery: true, serve: (*Handler).serveReportConstantOutputGet},
		{method: http.MethodPost, path: "/v1/reports/statistics/request", operationID: "requestReportStatisticsData", serve: (*Handler).serveReportStatsRequest},
		{method: http.MethodPost, path: "/v1/reports/statistics/cancel", operationID: "cancelReportStatisticsRequest", serve: (*Handler).serveReportStatsCancel},
		{method: http.MethodGet, path: "/v1/reports/statistics/{ref}", operationID: "getReportStatisticsData", serve: (*Handler).serveReportStatsDataGet},
		{method: http.MethodPost, path: "/v1/reports/statistics/collect", operationID: "collectReportStatisticsAsync", serve: (*Handler).serveReportStatsCollect},
		{method: http.MethodPost, path: "/v1/reports/statistics/collect/cancel", operationID: "cancelCollectReportStatistics", serve: (*Handler).serveReportStatsCollectCancel},
		{method: http.MethodPost, path: "/v1/reports/statistics/collect/data", operationID: "collectStatisticsAsyncGetData", serve: (*Handler).serveReportStatsCollectGetData},
		{method: http.MethodGet, path: "/v1/reports/{ref}/filter-settings", operationID: "getReportFilterSettings", serve: (*Handler).serveReportFilterSettingsGet},
		{method: http.MethodPost, path: "/v1/reports/execute/cancel-waiting", operationID: "cancelReportWaitingForSlaves", serve: (*Handler).serveReportCancelWaiting},
		{method: http.MethodPost, path: "/v1/reports/statistics/reset", operationID: "resetReportStatisticsData", acceptsQuery: true, serve: (*Handler).serveReportStatsReset},
	}
}

type settingsMapBody struct {
	Settings map[string]any `json:"settings"`
}

type notifTestBody struct {
	Type     int            `json:"type"`
	Settings map[string]any `json:"settings"`
}

type smsAllowBody struct {
	Statuses map[string]any `json:"statuses"`
}

type spamIDsBody struct {
	IDs []int64 `json:"ids"`
}

type eventProcessingBody struct {
	Fields      []string                  `json:"fields"`
	Order       []adapter.EventOrderField `json:"order,omitempty"`
	LifetimeSec int                       `json:"lifetime_sec"`
	Params      map[string]any            `json:"params,omitempty"`
	Filter      map[string]any            `json:"filter,omitempty"`
}

type eventProcessingForHostBody struct {
	HostName    string                    `json:"host_name"`
	Product     string                    `json:"product"`
	Version     string                    `json:"version"`
	Filter      map[string]any            `json:"filter,omitempty"`
	Fields      []string                  `json:"fields"`
	Order       []adapter.EventOrderField `json:"order,omitempty"`
	LifetimeSec int                       `json:"lifetime_sec"`
}

func (h *Handler) serveEventProcessingForHost(w *responseWriter, r *http.Request, requestID string) {
	var body eventProcessingForHostBody
	h.serveWriteBody(w, r, requestID, "createEventProcessingForHost", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Events().CreateProcessingForHost(ctx, body.HostName, body.Product, body.Version, body.Fields, body.Order, body.LifetimeSec)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"iterator": id}, http.StatusCreated, nil
	})
}

func (h *Handler) serveEventProcessingForHost2(w *responseWriter, r *http.Request, requestID string) {
	var body eventProcessingForHostBody
	h.serveWriteBody(w, r, requestID, "createEventProcessingForHost2", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Events().CreateProcessingForHost2(ctx, body.HostName, body.Product, body.Version, body.Filter, body.Fields, body.Order, body.LifetimeSec)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"iterator": id}, http.StatusCreated, nil
	})
}
