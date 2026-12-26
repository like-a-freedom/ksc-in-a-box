package httpapi

import (
	"context"
	"net/http"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func w2To4Routes() []route {
	return []route{
		// W2 Tasks
		{method: http.MethodGet, path: "/v1/tasks/{ref}", operationID: "getTask", serve: (*Handler).serveTaskGet},
		{method: http.MethodGet, path: "/v1/tasks/{ref}/stats", operationID: "getTaskStats", serve: (*Handler).serveTaskStats},
		{method: http.MethodGet, path: "/v1/tasks/{ref}/group", operationID: "getTaskGroup", serve: (*Handler).serveTaskGroup},
		{method: http.MethodGet, path: "/v1/tasks/{ref}/export", operationID: "exportTask", serve: (*Handler).serveTaskExport},
		{method: http.MethodPost, path: "/v1/tasks/{ref}/run", operationID: "runTask", serve: (*Handler).serveTaskRun},
		{method: http.MethodPost, path: "/v1/tasks/{ref}/run/preview", operationID: "previewRunTask", serve: (*Handler).serveTaskActionPreview("runTask")},
		{method: http.MethodPost, path: "/v1/tasks/{ref}/suspend", operationID: "suspendTask", serve: (*Handler).serveTaskSuspend},
		{method: http.MethodPost, path: "/v1/tasks/{ref}/suspend/preview", operationID: "previewSuspendTask", serve: (*Handler).serveTaskActionPreview("suspendTask")},
		{method: http.MethodPost, path: "/v1/tasks/{ref}/resume", operationID: "resumeTask", serve: (*Handler).serveTaskResume},
		{method: http.MethodPost, path: "/v1/tasks/{ref}/resume/preview", operationID: "previewResumeTask", serve: (*Handler).serveTaskActionPreview("resumeTask")},
		{method: http.MethodPost, path: "/v1/tasks/{ref}/cancel", operationID: "cancelTask", serve: (*Handler).serveTaskCancel},
		{method: http.MethodPost, path: "/v1/tasks/{ref}/cancel/preview", operationID: "previewCancelTask", serve: (*Handler).serveTaskActionPreview("cancelTask")},
		{method: http.MethodDelete, path: "/v1/tasks/{ref}", operationID: "deleteTask", serve: (*Handler).serveTaskDelete},
		{method: http.MethodDelete, path: "/v1/tasks/{ref}/preview", operationID: "previewDeleteTask", serve: (*Handler).serveTaskActionPreview("deleteTask")},

		// W3 Policies
		{method: http.MethodGet, path: "/v1/groups/{ref}/policies", operationID: "listGroupPolicies", serve: (*Handler).serveGroupPoliciesList},
		{method: http.MethodGet, path: "/v1/groups/{ref}/policies/effective", operationID: "listEffectiveGroupPolicies", serve: (*Handler).serveGroupEffectivePoliciesList},
		{method: http.MethodGet, path: "/v1/policies/outbreak", operationID: "getOutbreakPolicies", serve: (*Handler).serveOutbreakPoliciesGet},
		{method: http.MethodGet, path: "/v1/policies/{ref}", operationID: "getPolicy", serve: (*Handler).servePolicyGet},
		{method: http.MethodDelete, path: "/v1/policies/{ref}", operationID: "deletePolicy", serve: (*Handler).servePolicyDelete},
		{method: http.MethodDelete, path: "/v1/policies/{ref}/preview", operationID: "previewDeletePolicy", serve: (*Handler).servePolicyActionPreview("deletePolicy")},
		{method: http.MethodPost, path: "/v1/policies/{ref}/activate", operationID: "setPolicyActive", serve: (*Handler).servePolicyActivate},
		{method: http.MethodPost, path: "/v1/policies/{ref}/activate/preview", operationID: "previewSetPolicyActive", serve: (*Handler).servePolicyActionPreview("setPolicyActive")},
		{method: http.MethodPost, path: "/v1/policies/{ref}/roaming", operationID: "makePolicyRoaming", serve: (*Handler).servePolicyRoaming},
		{method: http.MethodPost, path: "/v1/policies/{ref}/roaming/preview", operationID: "previewMakePolicyRoaming", serve: (*Handler).servePolicyActionPreview("makePolicyRoaming")},
		{method: http.MethodGet, path: "/v1/policies/{ref}/profiles", operationID: "listPolicyProfiles", serve: (*Handler).servePolicyProfilesList},
		{method: http.MethodDelete, path: "/v1/policies/{ref}/profiles", operationID: "deletePolicyProfile", serve: (*Handler).servePolicyProfileDelete},
		{method: http.MethodDelete, path: "/v1/policies/{ref}/profiles/preview", operationID: "previewDeletePolicyProfile", serve: (*Handler).servePolicyActionPreview("deletePolicyProfile")},

		// W4 Events, Incidents, Queries, Reports
		{method: http.MethodGet, path: "/v1/events/notifications/settings", operationID: "getNotificationSettings", serve: (*Handler).serveNotificationSettingsGet},
		{method: http.MethodGet, path: "/v1/events/notifications/limits", operationID: "getNotificationLimits", serve: (*Handler).serveNotificationLimitsGet},
		{method: http.MethodGet, path: "/v1/events/siem/settings", operationID: "getSiemSettings", serve: (*Handler).serveSiemSettingsGet},
		{method: http.MethodGet, path: "/v1/events/sms/allowed", operationID: "getSmsSendersAllowed", serve: (*Handler).serveSmsSendersAllowedGet},
		{method: http.MethodGet, path: "/v1/events/spam", operationID: "getSpamList", serve: (*Handler).serveSpamListGet},
		{method: http.MethodDelete, path: "/v1/incidents/{ref}", operationID: "deleteIncident", serve: (*Handler).serveIncidentDelete},
		{method: http.MethodDelete, path: "/v1/incidents/{ref}/preview", operationID: "previewDeleteIncident", serve: (*Handler).serveDeleteByIntRefPreviewFor("/v1/incidents/{ref}/preview", "deleteIncident", adapter.RefKindIncident)},
		{method: http.MethodGet, path: "/v1/queries/{ref}", operationID: "getQuery", serve: (*Handler).serveQueryGet},
		{method: http.MethodDelete, path: "/v1/queries/{ref}", operationID: "deleteQuery", serve: (*Handler).serveQueryDelete},
		{method: http.MethodDelete, path: "/v1/queries/{ref}/preview", operationID: "previewDeleteQuery", serve: (*Handler).serveDeleteByIntRefPreviewFor("/v1/queries/{ref}/preview", "deleteQuery", adapter.RefKindQuery)},
		{method: http.MethodGet, path: "/v1/reports/types", operationID: "listReportTypes", serve: (*Handler).serveReportTypesList},
		{method: http.MethodGet, path: "/v1/reports/dashboards", operationID: "listDashboards", serve: (*Handler).serveDashboardsList},
		{method: http.MethodGet, path: "/v1/reports", operationID: "listReports", serve: (*Handler).serveReportsList},
		{method: http.MethodGet, path: "/v1/reports/{ref}", operationID: "getReport", serve: (*Handler).serveReportGet},
		{method: http.MethodDelete, path: "/v1/reports/{ref}", operationID: "deleteReport", serve: (*Handler).serveReportDelete},
		{method: http.MethodDelete, path: "/v1/reports/{ref}/preview", operationID: "previewDeleteReport", serve: (*Handler).serveDeleteByIntRefPreviewFor("/v1/reports/{ref}/preview", "deleteReport", adapter.RefKindReport)},
	}
}

func (h *Handler) serveDeleteByIntRefPreviewFor(pattern, openAPIID string, kind adapter.RefKind) func(*Handler, *responseWriter, *http.Request, string) {
	return func(h *Handler, w *responseWriter, r *http.Request, requestID string) {
		h.serveDeleteByIntRefPreview(w, r, requestID, pattern, openAPIID, kind)
	}
}

func (h *Handler) serveReadByStrRef(w *responseWriter, r *http.Request, requestID, pattern string, kind adapter.RefKind, fn func(context.Context, string) (any, error)) {
	raw, ok := pathRef(pattern, r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	id, ok := h.client.VerifyResourceRef(raw, kind)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	out, err := fn(r.Context(), id)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, out)
}

func (h *Handler) serveActionByStrRef(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind, status int, fn func(context.Context, string) error) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	raw, _ := pathRef(pattern, r.URL.Path)
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool { _, ok := h.client.VerifyResourceRef(ref, kind); return ok },
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, ok := h.client.VerifyResourceRef(raw, kind)
			if !ok {
				return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			if err := fn(ctx, id); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			outcome := adapter.OutcomeSucceeded
			if status == http.StatusAccepted {
				outcome = adapter.OutcomeAccepted
			}
			return map[string]any{"operation": string(desc.ID), "outcome": outcome}, "", outcome, adapter.GuaranteeAccepted, nil, status, nil
		},
	})
}

func (h *Handler) serveTaskActionPreview(openAPIID string) func(*Handler, *responseWriter, *http.Request, string) {
	return func(h *Handler, w *responseWriter, r *http.Request, requestID string) {
		desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
		release, ok := h.acquire(w, r, requestID)
		if !ok {
			return
		}
		defer release()
		h.writePreview(w, requestID, desc, "", nil, map[string]any{"operation": string(desc.ID)}, nil, nil, nil)
	}
}

func (h *Handler) servePolicyActionPreview(openAPIID string) func(*Handler, *responseWriter, *http.Request, string) {
	return h.serveTaskActionPreview(openAPIID)
}

// --- W2 Task handlers ---

func (h *Handler) serveTaskGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByStrRef(w, r, requestID, "/v1/tasks/{ref}", adapter.RefKindTask, func(ctx context.Context, id string) (any, error) {
		return h.client.Tasks().Get(ctx, id)
	})
}

func (h *Handler) serveTaskStats(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByStrRef(w, r, requestID, "/v1/tasks/{ref}/stats", adapter.RefKindTask, func(ctx context.Context, id string) (any, error) {
		return h.client.Tasks().Stats(ctx, id)
	})
}

func (h *Handler) serveTaskGroup(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByStrRef(w, r, requestID, "/v1/tasks/{ref}/group", adapter.RefKindTask, func(ctx context.Context, id string) (any, error) {
		gid, err := h.client.Tasks().GroupID(ctx, id)
		if err != nil {
			return nil, err
		}
		return map[string]any{"group_id": gid}, nil
	})
}

func (h *Handler) serveTaskExport(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByStrRef(w, r, requestID, "/v1/tasks/{ref}/export", adapter.RefKindTask, func(ctx context.Context, id string) (any, error) {
		blob, err := h.client.Tasks().Export(ctx, id)
		if err != nil {
			return nil, err
		}
		return map[string]any{"size_bytes": len(blob)}, nil
	})
}

func (h *Handler) serveTaskRun(w *responseWriter, r *http.Request, requestID string) {
	h.serveActionByStrRef(w, r, requestID, "/v1/tasks/{ref}/run", "runTask", adapter.RefKindTask, http.StatusAccepted, h.client.Tasks().Run)
}

func (h *Handler) serveTaskSuspend(w *responseWriter, r *http.Request, requestID string) {
	h.serveActionByStrRef(w, r, requestID, "/v1/tasks/{ref}/suspend", "suspendTask", adapter.RefKindTask, http.StatusOK, h.client.Tasks().Suspend)
}

func (h *Handler) serveTaskResume(w *responseWriter, r *http.Request, requestID string) {
	h.serveActionByStrRef(w, r, requestID, "/v1/tasks/{ref}/resume", "resumeTask", adapter.RefKindTask, http.StatusOK, h.client.Tasks().Resume)
}

func (h *Handler) serveTaskCancel(w *responseWriter, r *http.Request, requestID string) {
	h.serveActionByStrRef(w, r, requestID, "/v1/tasks/{ref}/cancel", "cancelTask", adapter.RefKindTask, http.StatusOK, h.client.Tasks().Cancel)
}

func (h *Handler) serveTaskDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveActionByStrRef(w, r, requestID, "/v1/tasks/{ref}", "deleteTask", adapter.RefKindTask, http.StatusOK, h.client.Tasks().Delete)
}

// --- W3 Policy handlers ---

func (h *Handler) serveGroupPoliciesList(w *responseWriter, r *http.Request, requestID string) {
	raw, ok := pathRef("/v1/groups/{ref}/policies", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Group not found", requestID, "", nil)
		return
	}
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Group not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	items, err := h.client.Policies().ListForGroup(r.Context(), gref)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) serveGroupEffectivePoliciesList(w *responseWriter, r *http.Request, requestID string) {
	raw, ok := pathRef("/v1/groups/{ref}/policies/effective", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Group not found", requestID, "", nil)
		return
	}
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Group not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	items, err := h.client.Policies().ListEffectiveForGroup(r.Context(), gref)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) serveOutbreakPoliciesGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Policies().Outbreak(ctx)
	})
}

func (h *Handler) servePolicyGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/policies/{ref}", adapter.RefKindPolicy, func(ctx context.Context, id int) (any, error) {
		return h.client.Policies().Get(ctx, int64(id))
	})
}

func (h *Handler) servePolicyDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/policies/{ref}", "deletePolicy", adapter.RefKindPolicy, func(ctx context.Context, id int) error {
		return h.client.Policies().Delete(ctx, int64(id))
	})
}

type policyActiveBody struct {
	Active bool `json:"active"`
}

func (h *Handler) servePolicyActivate(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("setPolicyActive")
	raw, _ := pathRef("/v1/policies/{ref}/activate", r.URL.Path)
	var body policyActiveBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool { _, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy); return ok },
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, _ := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
			if err := h.client.Policies().SetActive(ctx, int64(id), body.Active); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return body, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) servePolicyRoaming(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("makePolicyRoaming")
	raw, _ := pathRef("/v1/policies/{ref}/roaming", r.URL.Path)
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool { _, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy); return ok },
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, _ := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
			if err := h.client.Policies().MakeRoaming(ctx, int64(id)); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"roaming": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) servePolicyProfilesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/policies/{ref}/profiles", adapter.RefKindPolicy, func(ctx context.Context, id int) (any, error) {
		return h.client.Policies().ListProfiles(ctx, int64(id), 1)
	})
}

type policyProfileDeleteBody struct {
	Name string `json:"name"`
}

func (h *Handler) servePolicyProfileDelete(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deletePolicyProfile")
	raw, _ := pathRef("/v1/policies/{ref}/profiles", r.URL.Path)
	var body policyProfileDeleteBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool { _, ok := h.client.VerifyIntResourceRef(ref, adapter.RefKindPolicy); return ok },
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, _ := h.client.VerifyIntResourceRef(raw, adapter.RefKindPolicy)
			if err := h.client.Policies().DeleteProfile(ctx, int64(id), body.Name); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"deleted": true, "name": body.Name}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

// --- W4 Event / Incident / Query / Report handlers ---

func (h *Handler) serveSingleRead(w *responseWriter, r *http.Request, requestID string, fn func(context.Context) (any, error)) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid_request", "Read request does not accept a body", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	out, err := fn(r.Context())
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, out)
}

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

func (h *Handler) serveQueryGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/queries/{ref}", adapter.RefKindQuery, func(ctx context.Context, id int) (any, error) {
		return h.client.Reports().GetQuery(ctx, id)
	})
}

func (h *Handler) serveQueryDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/queries/{ref}", "deleteQuery", adapter.RefKindQuery, h.client.Reports().DeleteQuery)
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
	h.serveReadByIntRef(w, r, requestID, "/v1/reports/{ref}", adapter.RefKindReport, func(ctx context.Context, id int) (any, error) {
		return h.client.Reports().Get(ctx, id)
	})
}

func (h *Handler) serveReportDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/reports/{ref}", "deleteReport", adapter.RefKindReport, h.client.Reports().Delete)
}
