package httpapi

import (
	"context"
	"encoding/base64"
	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) serveGetInstanceStatistics(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "getInstanceStatistics", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Groups().GetInstanceStatistics(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveQueryGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRefETag(w, r, requestID, "/v1/queries/{ref}", adapter.RefKindQuery, func(ctx context.Context, id int) (any, error) {
		return h.client.Reports().GetQuery(ctx, id)
	}, true)
}

func (h *Handler) serveQueryDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefWithResolve(w, r, requestID, "/v1/queries/{ref}", "deleteQuery", adapter.RefKindQuery, func(ctx context.Context, id int) (adapter.ETag, error) {
		_, tag, err := h.resolveQueryETag(ctx, id)
		return tag, err
	}, h.client.Reports().DeleteQuery)
}

func (h *Handler) serveQueryDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreviewWithResolve(w, r, requestID, "/v1/queries/{ref}/preview", "deleteQuery", adapter.RefKindQuery, h.resolveQueryETag, nil)
}

func (h *Handler) serveReportTypesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) { return h.client.Reports().ListTypes(ctx) })
}

func (h *Handler) serveDashboardsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveSingleRead(w, r, requestID, func(ctx context.Context) (any, error) { return h.client.Reports().Dashboards(ctx) })
}

func (h *Handler) serveReportsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) { return h.client.Reports().List(ctx) })
}

func (h *Handler) serveReportGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRefETag(w, r, requestID, "/v1/reports/{ref}", adapter.RefKindReport, func(ctx context.Context, id int) (any, error) {
		return h.client.Reports().Get(ctx, id)
	}, true)
}

func (h *Handler) serveReportDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefWithResolve(w, r, requestID, "/v1/reports/{ref}", "deleteReport", adapter.RefKindReport, func(ctx context.Context, id int) (adapter.ETag, error) {
		_, tag, err := h.resolveReportETag(ctx, id)
		return tag, err
	}, h.client.Reports().Delete)
}

func (h *Handler) serveReportDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreviewWithResolve(w, r, requestID, "/v1/reports/{ref}/preview", "deleteReport", adapter.RefKindReport, h.resolveReportETag, nil)
}

func extAudFromQuery(r *http.Request) (int64, adapter.ExtAudObjectType, int64, bool) {
	objID, err1 := strconv.ParseInt(r.URL.Query().Get("object_id"), 10, 64)
	objType, err2 := strconv.Atoi(r.URL.Query().Get("object_type"))
	rev, err3 := strconv.ParseInt(r.URL.Query().Get("revision"), 10, 64)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, 0, 0, false
	}
	return objID, adapter.ExtAudObjectType(objType), rev, true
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

func parseQueryInt(r *http.Request, name string, def int) (int, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, true
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return 0, false
	}
	return v, true
}

func parseQueryUint32(r *http.Request, name string, def uint32) (uint32, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return def, true
	}
	v, err := strconv.ParseUint(raw, 10, 32)
	if err != nil {
		return 0, false
	}
	return uint32(v), true
}

func (h *Handler) serveGetMappingFuncAreaToReports(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Product string `json:"product"`
		Version string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetFuncAreaMappingToReports(ctx, body.Product, body.Version)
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

func requestIDFromPath(r *http.Request, pattern string) (string, bool) {
	raw, ok := pathRef(pattern, r.URL.Path)
	if !ok || strings.TrimSpace(raw) == "" {
		return "", false
	}
	return raw, true
}

type queryCreateBody struct {
	Type int            `json:"type"`
	Data map[string]any `json:"data"`
}

type queryImportBody struct {
	RequiredType int    `json:"required_type"`
	DataB64      string `json:"data_base64"`
}

type reportBody struct {
	Info map[string]any `json:"info"`
}

type reportExecuteBody struct {
	Options map[string]any `json:"options,omitempty"`
}

type requestIDBody struct {
	RequestID string `json:"request_id"`
}

type chartBody struct {
	ChartData map[string]any `json:"chart_data"`
	Options   map[string]any `json:"options,omitempty"`
}

type statsParamsBody struct {
	Params map[string]any `json:"params"`
}
