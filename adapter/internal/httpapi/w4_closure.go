package httpapi

import (
	"context"
	"encoding/base64"
	"net/http"
	"strconv"
	"strings"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func w4ClosureRoutes() []route {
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
		{method: http.MethodGet, path: "/v1/reports/execute/{ref}/data", operationID: "getReportAsyncData", serve: (*Handler).serveReportAsyncDataGet},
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
		{method: http.MethodPost, path: "/v1/reports/statistics/reset", operationID: "resetReportStatisticsData", serve: (*Handler).serveReportStatsReset},
	}
}

func parseQueryTypeParam(r *http.Request) (adapter.QueryType, bool) {
	v := r.URL.Query().Get("type")
	if v == "" {
		return 0, false
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, false
	}
	return adapter.QueryType(n), true
}

// --- Notifications / SIEM / SMS / Spam ---

type settingsMapBody struct {
	Settings map[string]any `json:"settings"`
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

type notifTestBody struct {
	Type     int            `json:"type"`
	Settings map[string]any `json:"settings"`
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

type smsAllowBody struct {
	Statuses map[string]any `json:"statuses"`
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

type spamIDsBody struct {
	IDs []int64 `json:"ids"`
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

type eventProcessingBody struct {
	Fields      []string                  `json:"fields"`
	Order       []adapter.EventOrderField `json:"order,omitempty"`
	LifetimeSec int                       `json:"lifetime_sec"`
	Params      map[string]any            `json:"params,omitempty"`
	Filter      map[string]any            `json:"filter,omitempty"`
}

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

type incidentBody struct {
	Data map[string]any `json:"data"`
}

func (h *Handler) serveIncidentCreate(w *responseWriter, r *http.Request, requestID string) {
	var body incidentBody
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
	var body incidentBody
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

func (h *Handler) serveQueryIDsList(w *responseWriter, r *http.Request, requestID string) {
	qType, ok := parseQueryTypeParam(r)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "type query parameter is required", requestID, "type", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Reports().ListQueryIDs(ctx, qType)
	})
}

func (h *Handler) serveQueriesByTypeList(w *responseWriter, r *http.Request, requestID string) {
	qType, ok := parseQueryTypeParam(r)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "type query parameter is required", requestID, "type", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Reports().ListQueriesByType(ctx, qType)
	})
}

type queryCreateBody struct {
	Type int            `json:"type"`
	Data map[string]any `json:"data"`
}

func (h *Handler) serveQueryCreate(w *responseWriter, r *http.Request, requestID string) {
	var body queryCreateBody
	h.serveWriteBody(w, r, requestID, "createQuery", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Reports().CreateQuery(ctx, adapter.QueryType(body.Type), body.Data)
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindQuery, id)
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": id, "ref": ref.String()}, http.StatusCreated, nil
	})
}

func (h *Handler) serveQueryUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/queries/{ref}", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindQuery)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body incidentBody
	h.serveWriteBody(w, r, requestID, "updateQuery", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Reports().UpdateQuery(ctx, id, body.Data); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveQueryExport(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/queries/{ref}/export", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindQuery)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		blob, err := h.client.Reports().ExportQuery(ctx, id)
		if err != nil {
			return nil, err
		}
		return map[string]any{"size_bytes": len(blob), "data_base64": base64.StdEncoding.EncodeToString(blob)}, nil
	})
}

type queryImportBody struct {
	RequiredType int    `json:"required_type"`
	DataB64      string `json:"data_base64"`
}

func (h *Handler) serveQueryImport(w *responseWriter, r *http.Request, requestID string) {
	var body queryImportBody
	h.serveWriteBody(w, r, requestID, "importQuery", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		data, err := base64.StdEncoding.DecodeString(body.DataB64)
		if err != nil {
			return nil, 0, &adapter.Error{Code: adapter.ErrInvalidRequest, Message: "data_base64 must be valid base64"}
		}
		id, err := h.client.Reports().ImportQuery(ctx, adapter.QueryType(body.RequiredType), data)
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindQuery, id)
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": id, "ref": ref.String()}, http.StatusCreated, nil
	})
}

// --- Reports ---

func (h *Handler) serveReportTypeInfoGet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/reports/types/{ref}", r.URL.Path)
	id, err := strconv.Atoi(raw)
	if err != nil {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Reports().TypeDetailedInfo(ctx, id)
	})
}

func (h *Handler) serveReportDefaultInfoGet(w *responseWriter, r *http.Request, requestID string) {
	v := r.URL.Query().Get("type")
	reportType, err := strconv.Atoi(v)
	if err != nil {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "type query parameter is required", requestID, "type", nil)
		return
	}
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Reports().DefaultInfo(ctx, reportType)
	})
}

type reportBody struct {
	Info map[string]any `json:"info"`
}

func (h *Handler) serveReportCreate(w *responseWriter, r *http.Request, requestID string) {
	var body reportBody
	h.serveWriteBody(w, r, requestID, "createReport", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Reports().Create(ctx, body.Info)
		if err != nil {
			return nil, 0, err
		}
		ref, rerr := h.client.EncodeIntResourceRef(adapter.RefKindReport, id)
		if rerr != nil {
			return nil, 0, rerr
		}
		return map[string]any{"id": id, "ref": ref.String()}, http.StatusCreated, nil
	})
}

func (h *Handler) serveReportUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/reports/{ref}", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindReport)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body reportBody
	h.serveWriteBody(w, r, requestID, "updateReport", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Reports().Update(ctx, id, body.Info); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

type reportExecuteBody struct {
	Options map[string]any `json:"options,omitempty"`
}

func (h *Handler) serveReportExecuteAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/reports/{ref}/execute", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindReport)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body reportExecuteBody
	h.serveWriteBody(w, r, requestID, "executeReportAsync", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		reqID, err := h.client.Reports().ExecuteAsync(ctx, id, body.Options)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"request_id": reqID}, http.StatusAccepted, nil
	})
}

func requestIDFromPath(r *http.Request, pattern string) (string, bool) {
	raw, ok := pathRef(pattern, r.URL.Path)
	if !ok || strings.TrimSpace(raw) == "" {
		return "", false
	}
	return raw, true
}

func (h *Handler) serveReportAsyncDataGet(w *responseWriter, r *http.Request, requestID string) {
	reqID, ok := requestIDFromPath(r, "/v1/reports/execute/{ref}/data")
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	chunk := 65536
	if v := r.URL.Query().Get("chunk_size"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			chunk = parsed
		}
	}
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) {
		chunkData, err := h.client.Reports().AsyncData(ctx, reqID, chunk)
		if err != nil {
			return nil, err
		}
		return map[string]any{"size_bytes": len(chunkData.XMLData), "data_base64": base64.StdEncoding.EncodeToString(chunkData.XMLData)}, nil
	})
}

type requestIDBody struct {
	RequestID string `json:"request_id"`
}

func (h *Handler) serveReportAsyncCancel(w *responseWriter, r *http.Request, requestID string) {
	var body requestIDBody
	h.serveWriteBody(w, r, requestID, "cancelReportAsync", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Reports().CancelAsync(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"cancelled": true}, http.StatusOK, nil
	})
}

type chartBody struct {
	ChartData map[string]any `json:"chart_data"`
	Options   map[string]any `json:"options,omitempty"`
}

func (h *Handler) serveReportChartPNG(w *responseWriter, r *http.Request, requestID string) {
	var body chartBody
	desc, _ := adapter.LookupDescriptorByOpenAPIID("createReportChartPng")
	_ = desc
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	png, err := h.client.Reports().CreateChartPNG(r.Context(), body.ChartData, body.Options)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, map[string]any{"size_bytes": len(png), "data_base64": base64.StdEncoding.EncodeToString(png)})
}

func (h *Handler) serveReportIDsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Reports().ListIDs(ctx)
	})
}

func (h *Handler) serveReportCommonGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/reports/{ref}/common", adapter.RefKindReport, func(ctx context.Context, id int) (any, error) {
		return h.client.Reports().CommonData(ctx, id)
	})
}

func (h *Handler) serveReportConstantOutputGet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/reports/{ref}/constant-output", r.URL.Path)
	reportType, err := strconv.Atoi(raw)
	if err != nil {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	target := int64(0)
	if v := r.URL.Query().Get("target"); v != "" {
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil {
			target = parsed
		}
	}
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Reports().ConstantOutput(ctx, reportType, adapter.ReportXMLTarget(int(target)))
	})
}

type statsParamsBody struct {
	Params map[string]any `json:"params"`
}

func (h *Handler) serveReportStatsRequest(w *responseWriter, r *http.Request, requestID string) {
	var body statsParamsBody
	h.serveWriteBody(w, r, requestID, "requestReportStatisticsData", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		reqID, err := h.client.Reports().RequestStatisticsData(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"request_id": reqID}, http.StatusAccepted, nil
	})
}

func (h *Handler) serveReportStatsCancel(w *responseWriter, r *http.Request, requestID string) {
	var body requestIDBody
	h.serveWriteBody(w, r, requestID, "cancelReportStatisticsRequest", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Reports().CancelStatisticsRequest(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"cancelled": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveReportStatsDataGet(w *responseWriter, r *http.Request, requestID string) {
	reqID, ok := requestIDFromPath(r, "/v1/reports/statistics/{ref}")
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Reports().StatisticsData(ctx, reqID)
	})
}

func (h *Handler) serveReportStatsCollect(w *responseWriter, r *http.Request, requestID string) {
	var body statsParamsBody
	h.serveWriteBody(w, r, requestID, "collectReportStatisticsAsync", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		reqID, err := h.client.Reports().CollectStatisticsAsync(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"request_id": reqID}, http.StatusAccepted, nil
	})
}

func (h *Handler) serveReportStatsCollectGetData(w *responseWriter, r *http.Request, requestID string) {
	var body requestIDBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "collectStatisticsAsyncGetData", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Reports().CollectStatisticsAsyncGetData(ctx, body.RequestID)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveReportStatsCollectCancel(w *responseWriter, r *http.Request, requestID string) {
	var body requestIDBody
	h.serveWriteBody(w, r, requestID, "cancelCollectReportStatistics", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Reports().CancelCollectStatistics(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"cancelled": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveReportFilterSettingsGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/reports/{ref}/filter-settings", adapter.RefKindReport, func(ctx context.Context, id int) (any, error) {
		return h.client.Reports().FilterSettings(ctx, id)
	})
}

func (h *Handler) serveReportCancelWaiting(w *responseWriter, r *http.Request, requestID string) {
	var body requestIDBody
	h.serveWriteBody(w, r, requestID, "cancelReportWaitingForSlaves", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Reports().CancelWaitingForSlaves(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"cancelled": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveReportStatsReset(w *responseWriter, r *http.Request, requestID string) {
	h.serveWriteBody(w, r, requestID, "resetReportStatisticsData", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		if err := h.client.Reports().ResetStatisticsData(ctx); err != nil {
			return nil, 0, err
		}
		return map[string]any{"reset": true}, http.StatusOK, nil
	})
}
