package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func w5To6Routes() []route {
	return []route{
		// W5 Packages & Deployment
		{method: http.MethodGet, path: "/v1/packages", operationID: "listPackages", serve: (*Handler).servePackagesList},
		{method: http.MethodGet, path: "/v1/packages/v2", operationID: "listPackages2", serve: (*Handler).servePackages2List},
		{method: http.MethodGet, path: "/v1/packages/executables", operationID: "listExecutablePackages", serve: (*Handler).serveExecPackagesList},
		{method: http.MethodDelete, path: "/v1/packages/executables/{ref}", operationID: "deleteExecutablePackage", serve: (*Handler).serveExecPackageDelete},
		{method: http.MethodDelete, path: "/v1/packages/executables/{ref}/preview", operationID: "previewDeleteExecutablePackage", serve: serveDeleteByIntRefPreviewFor("/v1/packages/executables/{ref}/preview", "deleteExecutablePackage", adapter.RefKindPackage)},
		{method: http.MethodGet, path: "/v1/packages/{ref}", operationID: "getPackageInfo", serve: (*Handler).servePackageGet},
		{method: http.MethodDelete, path: "/v1/packages/{ref}", operationID: "deletePackage", serve: (*Handler).servePackageDelete},
		{method: http.MethodDelete, path: "/v1/packages/{ref}/preview", operationID: "previewDeletePackage", serve: (*Handler).servePackageDeletePreview},

		// W5 Traffic, Update Agents, Updates, VAPM
		{method: http.MethodGet, path: "/v1/traffic/restrictions", operationID: "listTrafficRestrictions", serve: (*Handler).serveTrafficRestrictionsList},
		{method: http.MethodDelete, path: "/v1/traffic/restrictions/{id}", operationID: "deleteTrafficRestriction", serve: (*Handler).serveTrafficRestrictionDelete},
		{method: http.MethodDelete, path: "/v1/traffic/restrictions/{id}/preview", operationID: "previewDeleteTrafficRestriction", serve: (*Handler).serveTrafficRestrictionDeletePreview},
		{method: http.MethodGet, path: "/v1/update-agents", operationID: "listUpdateAgents", serve: (*Handler).serveUpdateAgentsList},
		{method: http.MethodGet, path: "/v1/update-agents/auto-assign", operationID: "getUpdateAgentsAutoAssign", serve: (*Handler).serveUpdateAgentsAutoAssignGet},
		{method: http.MethodPatch, path: "/v1/update-agents/auto-assign", operationID: "setUpdateAgentsAutoAssign", serve: (*Handler).serveUpdateAgentsAutoAssignSet},
		{method: http.MethodPatch, path: "/v1/update-agents/auto-assign/preview", operationID: "previewSetUpdateAgentsAutoAssign", serve: (*Handler).serveUpdateAgentsAutoAssignPreview},
		{method: http.MethodGet, path: "/v1/updates", operationID: "getUpdatesInfo", serve: (*Handler).serveUpdatesInfoGet},
		{method: http.MethodGet, path: "/v1/updates/available", operationID: "getAvailableUpdatesInfo", serve: (*Handler).serveAvailableUpdatesGet},
		{method: http.MethodGet, path: "/v1/vapm/base-ready", operationID: "getVapmBaseReady", serve: (*Handler).serveVapmBaseReadyGet},
		{method: http.MethodGet, path: "/v1/vapm/attributes-version", operationID: "getVapmAttributesVersion", serve: (*Handler).serveVapmAttrsVersionGet},

		// W5 Licensing
		{method: http.MethodGet, path: "/v1/licenses/products", operationID: "listLicenseProducts", serve: (*Handler).serveLicenseProductsList},
		{method: http.MethodDelete, path: "/v1/licenses/products/{ref}", operationID: "deleteLicenseProduct", serve: (*Handler).serveLicenseProductDelete},
		{method: http.MethodDelete, path: "/v1/licenses/products/{ref}/preview", operationID: "previewDeleteLicenseProduct", serve: serveDeleteByIntRefPreviewFor("/v1/licenses/products/{ref}/preview", "deleteLicenseProduct", adapter.RefKindKey)},
		{method: http.MethodGet, path: "/v1/licenses/limited-mode", operationID: "getLicenseLimitedMode", serve: (*Handler).serveLicenseLimitedModeGet},
		{method: http.MethodGet, path: "/v1/licenses/total-count", operationID: "getTotalLicenseCount", serve: (*Handler).serveLicenseTotalCountGet},
		{method: http.MethodGet, path: "/v1/licenses/free-count", operationID: "getFreeLicenseCount", serve: (*Handler).serveLicenseFreeCountGet},
		{method: http.MethodGet, path: "/v1/licenses/usage", operationID: "getLicenseUsage", serve: (*Handler).serveLicenseUsageGet},

		// W6 Access Control & TOTP
		{method: http.MethodGet, path: "/v1/access/users", operationID: "listUsers", serve: (*Handler).serveUsersList},
		{method: http.MethodDelete, path: "/v1/access/users/{ref}", operationID: "deleteUser", serve: (*Handler).serveUserDelete},
		{method: http.MethodDelete, path: "/v1/access/users/{ref}/preview", operationID: "previewDeleteUser", serve: serveDeleteByIntRefPreviewFor("/v1/access/users/{ref}/preview", "deleteUser", adapter.RefKindUser)},
		{method: http.MethodDelete, path: "/v1/access/security-groups/{ref}", operationID: "deleteSecurityGroup", serve: (*Handler).serveSecurityGroupDelete},
		{method: http.MethodDelete, path: "/v1/access/security-groups/{ref}/preview", operationID: "previewDeleteSecurityGroup", serve: serveDeleteByIntRefPreviewFor("/v1/access/security-groups/{ref}/preview", "deleteSecurityGroup", adapter.RefKindSecGroup)},
		{method: http.MethodGet, path: "/v1/access/current-user", operationID: "getCurrentUser", serve: (*Handler).serveCurrentUserGet},
		{method: http.MethodGet, path: "/v1/access/current-user/details", operationID: "getCurrentUserDetails", serve: (*Handler).serveCurrentUserDetailsGet},
		{method: http.MethodGet, path: "/v1/access/current-user/trustee-id", operationID: "getCurrentUserTrusteeId", serve: (*Handler).serveCurrentUserTrusteeIDGet},
		{method: http.MethodGet, path: "/v1/access/current-user/password-expiring", operationID: "getCurrentUserPasswordExpiring", serve: (*Handler).serveCurrentUserPwdExpiringGet},
		{method: http.MethodGet, path: "/v1/access/roles/{ref}", operationID: "getRole", serve: (*Handler).serveRoleGet},
		{method: http.MethodDelete, path: "/v1/access/roles/{ref}", operationID: "deleteRole", serve: (*Handler).serveRoleDelete},
		{method: http.MethodDelete, path: "/v1/access/roles/{ref}/preview", operationID: "previewDeleteRole", serve: (*Handler).serveRoleDeletePreview},
		{method: http.MethodGet, path: "/v1/access/acl", operationID: "getObjectAcl", serve: (*Handler).serveObjectAclGet},
		{method: http.MethodGet, path: "/v1/access/func-areas", operationID: "listAccessibleFuncAreas", serve: (*Handler).serveFuncAreasList},
		{method: http.MethodGet, path: "/v1/access/totp/required-all", operationID: "getTotpRequiredForAll", serve: (*Handler).serveTotpRequiredAllGet},
		{method: http.MethodGet, path: "/v1/access/totp/settings", operationID: "getTotpGlobalSettings", serve: (*Handler).serveTotpGlobalSettingsGet},
		{method: http.MethodGet, path: "/v1/access/totp/can-configure", operationID: "getCanConfigure2Fa", serve: (*Handler).serveTotpCanConfigureGet},

		// W6 Server Topology & Virtual Servers
		{method: http.MethodGet, path: "/v1/topology/servers", operationID: "listChildServers", serve: (*Handler).serveChildServersList},
		{method: http.MethodGet, path: "/v1/topology/servers/{ref}", operationID: "getServerInfo", serve: (*Handler).serveServerInfoGet},
		{method: http.MethodDelete, path: "/v1/topology/servers/{ref}", operationID: "deleteServer", serve: (*Handler).serveServerDelete},
		{method: http.MethodDelete, path: "/v1/topology/servers/{ref}/preview", operationID: "previewDeleteServer", serve: (*Handler).serveServerDeletePreview},
		{method: http.MethodGet, path: "/v1/topology/vservers", operationID: "listVServers", serve: (*Handler).serveVServersList},
		{method: http.MethodGet, path: "/v1/topology/vservers/{ref}", operationID: "getVServerInfo", serve: (*Handler).serveVServerInfoGet},
		{method: http.MethodGet, path: "/v1/topology/vservers/{ref}/stats", operationID: "getVServerStats", serve: (*Handler).serveVServerStatsGet},
		{method: http.MethodDelete, path: "/v1/topology/vservers/{ref}", operationID: "deleteVServer", serve: (*Handler).serveVServerDelete},
		{method: http.MethodDelete, path: "/v1/topology/vservers/{ref}/preview", operationID: "previewDeleteVServer", serve: (*Handler).serveVServerDeletePreview},
	}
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

func (h *Handler) serveMutateNoRef(w *responseWriter, r *http.Request, requestID, openAPIID string, fn func(context.Context) error) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	executeWritePipeline(w, r, requestID, "", WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			if err := fn(ctx); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"operation": string(desc.ID), "outcome": adapter.OutcomeSucceeded}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

// --- W5 Packages ---

func (h *Handler) servePackagesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Delivery().ListPackages(ctx)
		return items, err
	})
}

func (h *Handler) servePackages2List(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Delivery().ListPackages2(ctx)
		return items, err
	})
}

func (h *Handler) serveExecPackagesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Delivery().ListExecutablePackages(ctx)
		return items, err
	})
}

func (h *Handler) resolvePackageETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	cur, err := h.client.Delivery().GetPackageInfo(ctx, int64(id))
	if err != nil {
		return nil, adapter.ETag{}, err
	}
	tag, err := adapter.NewFingerprintETag(cur)
	if err != nil {
		return nil, adapter.ETag{}, err
	}
	return cur, tag, nil
}

var (
	defaultRoleFields   = []string{"KLRAC_ROLE_ID", "KLRAC_ROLE_NAME", "KLRAC_ROLE_DESCRIPTION"}
	defaultServerFields = []string{"KLSRVH_SRV_ID", "KLSRVH_SRV_DN"}
)

func (h *Handler) resolveRoleETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	val, err := h.client.Access().GetRole(ctx, id, defaultRoleFields)
	if err != nil {
		return nil, adapter.ETag{}, err
	}
	tag, err := adapter.NewFingerprintETag(val)
	if err != nil {
		return nil, adapter.ETag{}, err
	}
	return val, tag, nil
}

func (h *Handler) resolveServerETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	val, err := h.client.Topology().GetServerInfo(ctx, id, defaultServerFields)
	if err != nil {
		return nil, adapter.ETag{}, err
	}
	tag, err := adapter.NewFingerprintETag(val)
	if err != nil {
		return nil, adapter.ETag{}, err
	}
	return val, tag, nil
}

func (h *Handler) resolveVServerETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	val, err := h.client.Topology().GetVServerInfo(ctx, id, nil)
	if err != nil {
		return nil, adapter.ETag{}, err
	}
	tag, err := adapter.NewFingerprintETag(val)
	if err != nil {
		return nil, adapter.ETag{}, err
	}
	return val, tag, nil
}

func (h *Handler) servePackageGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRefETag(w, r, requestID, "/v1/packages/{ref}", adapter.RefKindPackage, func(ctx context.Context, id int) (any, error) {
		return h.client.Delivery().GetPackageInfo(ctx, int64(id))
	}, true)
}

func (h *Handler) servePackageDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefWithResolve(w, r, requestID, "/v1/packages/{ref}", "deletePackage", adapter.RefKindPackage, func(ctx context.Context, id int) (adapter.ETag, error) {
		_, tag, err := h.resolvePackageETag(ctx, id)
		return tag, err
	}, func(ctx context.Context, id int) error {
		return h.client.Delivery().DeletePackage(ctx, int64(id))
	})
}

func (h *Handler) servePackageDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreviewWithResolve(w, r, requestID, "/v1/packages/{ref}/preview", "deletePackage", adapter.RefKindPackage, h.resolvePackageETag, nil)
}

func (h *Handler) serveExecPackageDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/packages/executables/{ref}", "deleteExecutablePackage", adapter.RefKindPackage, func(ctx context.Context, id int) error {
		return h.client.Delivery().DeleteExecutablePackage(ctx, int64(id))
	})
}

// --- W5 Traffic, Update Agents, Updates, VAPM ---

func (h *Handler) serveTrafficRestrictionsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Delivery().TrafficRestrictions(ctx)
		return items, err
	})
}

func (h *Handler) serveTrafficRestrictionDelete(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/traffic/restrictions/{id}", r.URL.Path)
	h.serveMutateNoRef(w, r, requestID, "deleteTrafficRestriction", func(ctx context.Context) error {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return &adapter.Error{Code: adapter.ErrInvalidRequest, Message: "invalid traffic restriction id"}
		}
		return h.client.Delivery().DeleteTrafficRestriction(ctx, id)
	})
}

func (h *Handler) serveTrafficRestrictionDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteTrafficRestriction")
	raw, ok := pathRef("/v1/traffic/restrictions/{id}/preview", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid traffic restriction id", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	items, err := h.client.Delivery().TrafficRestrictions(r.Context())
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	count := 1
	h.writePreviewCtx(r.Context(), w, requestID, desc, "", map[string]any{"restriction_count": len(items)}, map[string]any{"id": id, "action": "delete"}, &count, nil, []string{"single_restriction_lookup_not_supported_by_native_api"})
}

func (h *Handler) serveUpdateAgentsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Delivery().ListUpdateAgents(ctx)
		return items, err
	})
}

func (h *Handler) serveUpdateAgentsAutoAssignGet(w *responseWriter, r *http.Request, requestID string) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid_request", "Read request does not accept a body", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	enabled, err := h.client.Delivery().UpdateAgentsAutoAssign(r.Context())
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONWithFingerprintETag(w, requestID, http.StatusOK, map[string]any{"enabled": enabled})
}

func (h *Handler) serveUpdateAgentsAutoAssignPreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("setUpdateAgentsAutoAssign")
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if r.ContentLength > 0 {
		if !h.decodeStrictBody(w, r, requestID, &req) {
			return
		}
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	enabled, err := h.client.Delivery().UpdateAgentsAutoAssign(r.Context())
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	cur := map[string]any{"enabled": enabled}
	tag, err := adapter.NewFingerprintETag(cur)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	proposed := map[string]any{"action": "set_auto_assign"}
	if req.Enabled != nil {
		proposed["enabled"] = *req.Enabled
	}
	risks := []adapter.RiskItem{{Code: "server_wide_setting", Message: "Changes automatic update agent assignment across the Administration Server"}}
	h.writePreviewCtx(r.Context(), w, requestID, desc, tag.HeaderValue(), cur, proposed, nil, risks, nil)
}

func (h *Handler) serveUpdateAgentsAutoAssignSet(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("setUpdateAgentsAutoAssign")
	var req struct {
		Enabled *bool `json:"enabled"`
	}
	if policy := h.effectivePolicy(); policy != nil {
		if err := policy.Authorize(r.Context(), adapter.Intent{Operation: desc.ID, Impact: desc.Impact, TargetGeneration: h.client.TargetGeneration(), TargetCount: 1}); err != nil {
			WriteProblem(w, http.StatusForbidden, string(adapter.ErrForbidden), "Operation is disabled by policy", requestID, "", nil)
			return
		}
	}
	if !h.decodeStrictBody(w, r, requestID, &req) {
		return
	}
	if req.Enabled == nil {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "enabled is required", requestID, "enabled", nil)
		return
	}
	executeWritePipeline(w, r, requestID, "", WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		Resolve: func(ctx context.Context, _ string) (adapter.ETag, error) {
			enabled, err := h.client.Delivery().UpdateAgentsAutoAssign(ctx)
			if err != nil {
				return adapter.ETag{}, err
			}
			return adapter.NewFingerprintETag(map[string]any{"enabled": enabled})
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			if err := h.client.Delivery().SetUpdateAgentsAutoAssign(ctx, *req.Enabled); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			newTag, _ := adapter.NewFingerprintETag(map[string]any{"enabled": *req.Enabled})
			return map[string]any{"operation": string(desc.ID), "outcome": adapter.OutcomeSucceeded, "enabled": *req.Enabled}, newTag.HeaderValue(), adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveUpdatesInfoGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Delivery().UpdatesInfo(ctx)
		return items, err
	})
}

func (h *Handler) serveAvailableUpdatesGet(w *responseWriter, r *http.Request, requestID string) {
	loc := r.URL.Query().Get("localization")
	if loc == "" {
		loc = "en"
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Delivery().AvailableUpdatesInfo(ctx, loc)
		return items, err
	})
}

func (h *Handler) serveVapmBaseReadyGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		ready, err := h.client.Delivery().VapmBaseReady(ctx)
		return map[string]any{"ready": ready}, err
	})
}

func (h *Handler) serveVapmAttrsVersionGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		ver, err := h.client.Delivery().VapmAttributesVersion(ctx)
		return map[string]any{"version": ver}, err
	})
}

// --- W5 Licensing ---

func (h *Handler) serveLicenseProductsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Licensing().ListProducts(ctx)
		return items, err
	})
}

func (h *Handler) serveLicenseProductDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/licenses/products/{ref}", "deleteLicenseProduct", adapter.RefKindKey, func(ctx context.Context, id int) error {
		return h.client.Licensing().DeleteProduct(ctx, int64(id))
	})
}

func (h *Handler) serveLicenseLimitedModeGet(w *responseWriter, r *http.Request, requestID string) {
	fn, ok := parseQueryUint32(r, "functionality", 1)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid functionality", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		limited, err := h.client.Licensing().IsLimitedMode(ctx, fn)
		return map[string]any{"functionality": fn, "limited": limited}, err
	})
}

func (h *Handler) serveLicenseTotalCountGet(w *responseWriter, r *http.Request, requestID string) {
	fn, ok := parseQueryUint32(r, "functionality", 1)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid functionality", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		cnt, err := h.client.Licensing().TotalCount(ctx, fn)
		return map[string]any{"functionality": fn, "count": cnt}, err
	})
}

func (h *Handler) serveLicenseFreeCountGet(w *responseWriter, r *http.Request, requestID string) {
	fn, ok := parseQueryUint32(r, "functionality", 1)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid functionality", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		cnt, err := h.client.Licensing().FreeCount(ctx, fn)
		return map[string]any{"functionality": fn, "count": cnt}, err
	})
}

func (h *Handler) serveLicenseUsageGet(w *responseWriter, r *http.Request, requestID string) {
	serial := r.URL.Query().Get("serial")
	if serial == "" {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "serial is required", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Licensing().UsageStatistics(ctx, serial)
		return items, err
	})
}

// --- W6 Access Control & TOTP ---

func (h *Handler) serveUsersList(w *responseWriter, r *http.Request, requestID string) {
	userID, ok := parseQueryInt(r, "user_id", -1)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid user_id", requestID, "", nil)
		return
	}
	vserverID, ok := parseQueryInt(r, "vserver_id", 0)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid vserver_id", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Access().ListUsers(ctx, userID, vserverID)
		return items, err
	})
}

func (h *Handler) serveUserDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/access/users/{ref}", "deleteUser", adapter.RefKindUser, func(ctx context.Context, id int) error {
		return h.client.Access().DeleteUser(ctx, id)
	})
}

func (h *Handler) serveSecurityGroupDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/access/security-groups/{ref}", "deleteSecurityGroup", adapter.RefKindSecGroup, func(ctx context.Context, id int) error {
		return h.client.Access().DeleteSecurityGroup(ctx, id, true)
	})
}

func (h *Handler) serveCurrentUserGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().CurrentUser(ctx)
	})
}

func (h *Handler) serveCurrentUserDetailsGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().CurrentUserDetails(ctx)
	})
}

func (h *Handler) serveCurrentUserTrusteeIDGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		id, err := h.client.Access().CurrentUserTrusteeID(ctx)
		return map[string]any{"trustee_id": id}, err
	})
}

func (h *Handler) serveCurrentUserPwdExpiringGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		expiring, err := h.client.Access().IsCurrentUserPasswordExpiring(ctx)
		return map[string]any{"expiring": expiring}, err
	})
}

func (h *Handler) serveRoleGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRefETag(w, r, requestID, "/v1/access/roles/{ref}", adapter.RefKindRole, func(ctx context.Context, id int) (any, error) {
		return h.client.Access().GetRole(ctx, id, defaultRoleFields)
	}, true)
}

func (h *Handler) serveRoleDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefWithResolve(w, r, requestID, "/v1/access/roles/{ref}", "deleteRole", adapter.RefKindRole, func(ctx context.Context, id int) (adapter.ETag, error) {
		_, tag, err := h.resolveRoleETag(ctx, id)
		return tag, err
	}, func(ctx context.Context, id int) error {
		return h.client.Access().DeleteRole(ctx, id, true)
	})
}

func (h *Handler) serveRoleDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreviewWithResolve(w, r, requestID, "/v1/access/roles/{ref}/preview", "deleteRole", adapter.RefKindRole, h.resolveRoleETag, []adapter.RiskItem{{Code: "server_wide_acl", Message: "Deleting a role affects access control assignments on the Administration Server"}})
}

func (h *Handler) serveObjectAclGet(w *responseWriter, r *http.Request, requestID string) {
	objID, ok := parseQueryInt(r, "object_id", 0)
	if !ok || objID <= 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "object_id must be a positive integer", requestID, "", nil)
		return
	}
	objType, ok := parseQueryInt(r, "object_type", 0)
	if !ok || objType <= 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "object_type must be a positive integer", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetObjectAcl(ctx, objID, objType)
	})
}

func (h *Handler) serveFuncAreasList(w *responseWriter, r *http.Request, requestID string) {
	groupID, ok := parseQueryInt(r, "group_id", 0)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid group_id", requestID, "", nil)
		return
	}
	mask, ok := parseQueryUint32(r, "access_mask", 1)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid access_mask", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		items, err := h.client.Access().AccessibleFuncAreas(ctx, groupID, mask, r.URL.Query().Get("product"), r.URL.Query().Get("version"), false)
		return items, err
	})
}

func (h *Handler) serveTotpRequiredAllGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		req, err := h.client.Access().TotpRequiredForAll(ctx)
		return map[string]any{"required": req}, err
	})
}

func (h *Handler) serveTotpGlobalSettingsGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().TotpGlobalSettings(ctx)
	})
}

func (h *Handler) serveTotpCanConfigureGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().CanConfigure2Fa(ctx)
	})
}

// --- W6 Server Topology & Virtual Servers ---

func (h *Handler) serveChildServersList(w *responseWriter, r *http.Request, requestID string) {
	groupID, ok := parseQueryInt(r, "group_id", 0)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid group_id", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().ListChildServers(ctx, groupID)
	})
}

func (h *Handler) serveServerInfoGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRefETag(w, r, requestID, "/v1/topology/servers/{ref}", adapter.RefKindServer, func(ctx context.Context, id int) (any, error) {
		return h.client.Topology().GetServerInfo(ctx, id, defaultServerFields)
	}, true)
}

func (h *Handler) serveServerDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefWithResolve(w, r, requestID, "/v1/topology/servers/{ref}", "deleteServer", adapter.RefKindServer, func(ctx context.Context, id int) (adapter.ETag, error) {
		_, tag, err := h.resolveServerETag(ctx, id)
		return tag, err
	}, func(ctx context.Context, id int) error {
		return h.client.Topology().DeleteServer(ctx, id)
	})
}

func (h *Handler) serveServerDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreviewWithResolve(w, r, requestID, "/v1/topology/servers/{ref}/preview", "deleteServer", adapter.RefKindServer, h.resolveServerETag, []adapter.RiskItem{{Code: "topology_impact", Message: "Removes secondary Administration Server registration"}})
}

func (h *Handler) serveVServersList(w *responseWriter, r *http.Request, requestID string) {
	parentGroup, ok := parseQueryInt(r, "parent_group_id", 0)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid parent_group_id", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().ListVServers(ctx, parentGroup)
	})
}

func (h *Handler) serveVServerInfoGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRefETag(w, r, requestID, "/v1/topology/vservers/{ref}", adapter.RefKindVServer, func(ctx context.Context, id int) (any, error) {
		return h.client.Topology().GetVServerInfo(ctx, id, nil)
	}, true)
}

func (h *Handler) serveVServerStatsGet(w *responseWriter, r *http.Request, requestID string) {
	days, ok := parseQueryInt(r, "max_agent_inactivity_days", 30)
	if !ok || days <= 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "max_agent_inactivity_days must be positive", requestID, "", nil)
		return
	}
	h.serveReadByIntRef(w, r, requestID, "/v1/topology/vservers/{ref}/stats", adapter.RefKindVServer, func(ctx context.Context, id int) (any, error) {
		return h.client.Topology().VServerStats(ctx, id, days)
	})
}

func (h *Handler) serveVServerDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefWithResolve(w, r, requestID, "/v1/topology/vservers/{ref}", "deleteVServer", adapter.RefKindVServer, func(ctx context.Context, id int) (adapter.ETag, error) {
		_, tag, err := h.resolveVServerETag(ctx, id)
		return tag, err
	}, func(ctx context.Context, id int) error {
		return h.client.Topology().DeleteVServer(ctx, id)
	})
}

func (h *Handler) serveVServerDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRefPreviewWithResolve(w, r, requestID, "/v1/topology/vservers/{ref}/preview", "deleteVServer", adapter.RefKindVServer, h.resolveVServerETag, []adapter.RiskItem{{Code: "topology_impact", Message: "Removes virtual Administration Server and its scoped context"}})
}
