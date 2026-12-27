package httpapi

import (
	"context"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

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

// --- Server Topology & Virtual Servers ---

func (h *Handler) serveModifyScObjectAcl(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ObjID               int            `json:"obj_id"`
		ObjType             int            `json:"obj_type"`
		AclParams           map[string]any `json:"acl_params"`
		CheckCurrentUserAce bool           `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "modifyScObjectAcl", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().ModifyScObjectAcl(ctx, body.ObjID, body.ObjType, body.AclParams, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveModifyScVServerAcl(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		VserverID           int            `json:"vserver_id"`
		AclParams           map[string]any `json:"acl_params"`
		CheckCurrentUserAce bool           `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "modifyScVServerAcl", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().ModifyScVServerAcl(ctx, body.VserverID, body.AclParams, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSetScObjectAcl(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ObjID               int            `json:"obj_id"`
		ObjType             int            `json:"obj_type"`
		AclParams           map[string]any `json:"acl_params"`
		CheckCurrentUserAce bool           `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setScObjectAcl", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().SetScObjectAcl(ctx, body.ObjID, body.ObjType, body.AclParams, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSetScVServerAcl(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		VserverID           int            `json:"vserver_id"`
		AclParams           map[string]any `json:"acl_params"`
		CheckCurrentUserAce bool           `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setScVServerAcl", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().SetScVServerAcl(ctx, body.VserverID, body.AclParams, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetScVServerAcl(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		VserverID int `json:"vserver_id"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetScVServerAcl(ctx, body.VserverID)
	})
}

func (h *Handler) serveDeleteScObjectAcl(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ObjID               int  `json:"obj_id"`
		ObjType             int  `json:"obj_type"`
		CheckCurrentUserAce bool `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteScObjectAcl", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().DeleteScObjectAcl(ctx, body.ObjID, body.ObjType, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDeleteScVServerAcl(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		VserverID           int  `json:"vserver_id"`
		CheckCurrentUserAce bool `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteScVServerAcl", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().DeleteScVServerAcl(ctx, body.VserverID, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAddRole(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RoleData map[string]any `json:"role_data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addRole", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Access().AddRole(ctx, body.RoleData)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveUpdateRole(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/roles/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindRole)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		RoleData   map[string]any `json:"role_data"`
		Protection bool           `json:"protection"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateRole", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().UpdateRole(ctx, refID, body.RoleData, body.Protection); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveFindRoles(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Filter         string   `json:"filter"`
		FieldsToReturn []string `json:"fields_to_return"`
		FieldsToOrder  []string `json:"fields_to_order"`
		MaxLifeTime    int      `json:"max_life_time"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().FindRoles(ctx, body.Filter, body.FieldsToReturn, body.FieldsToOrder, body.MaxLifeTime)
	})
}

func (h *Handler) serveGetTrustee(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/trustees/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Fields []string `json:"fields"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetTrustee(ctx, refID, body.Fields)
	})
}

func (h *Handler) serveFindTrustees(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Filter         string   `json:"filter"`
		FieldsToReturn []string `json:"fields_to_return"`
		FieldsToOrder  []string `json:"fields_to_order"`
		MaxLifeTime    int      `json:"max_life_time"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().FindTrustees(ctx, body.Filter, body.FieldsToReturn, body.FieldsToOrder, body.MaxLifeTime)
	})
}

func (h *Handler) serveUpdateTrustee(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/trustees/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		UserData map[string]any `json:"user_data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateTrustee", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().UpdateTrustee(ctx, int64(refID), body.UserData); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSetTotpGlobalSettings(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Cfg adapter.TotpGlobalConfig `json:"cfg"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setTotpGlobalSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().SetTotpGlobalSettings(ctx, body.Cfg); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetMappingFuncAreaToSettings(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Product string `json:"product"`
		Version string `json:"version"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetFuncAreaMappingToSettings(ctx, body.Product, body.Version)
	})
}

func accessRoutes() []route {
	return []route{
		{method: http.MethodPatch, path: "/v1/access/acl/object", operationID: "modifyScObjectAcl", serve: (*Handler).serveModifyScObjectAcl},
		{method: http.MethodPatch, path: "/v1/access/acl/vserver", operationID: "modifyScVServerAcl", serve: (*Handler).serveModifyScVServerAcl},
		{method: http.MethodPut, path: "/v1/access/acl/object", operationID: "setScObjectAcl", serve: (*Handler).serveSetScObjectAcl},
		{method: http.MethodPut, path: "/v1/access/acl/vserver", operationID: "setScVServerAcl", serve: (*Handler).serveSetScVServerAcl},
		{method: http.MethodGet, path: "/v1/access/acl/vserver", operationID: "getScVServerAcl", acceptsQuery: true, serve: (*Handler).serveGetScVServerAcl},
		{method: http.MethodDelete, path: "/v1/access/acl/object", operationID: "deleteScObjectAcl", serve: (*Handler).serveDeleteScObjectAcl},
		{method: http.MethodDelete, path: "/v1/access/acl/vserver", operationID: "deleteScVServerAcl", serve: (*Handler).serveDeleteScVServerAcl},
		{method: http.MethodGet, path: "/v1/access/visual-view", operationID: "getVisualViewForAccessRights", acceptsQuery: true, serve: (*Handler).serveGetVisualViewForAccessRights},
		{method: http.MethodPost, path: "/v1/access/check-adm-group", operationID: "accessCheckToAdmGroup", serve: (*Handler).serveAccessCheckToAdmGroup},
		{method: http.MethodGet, path: "/v1/access/func-areas/policies", operationID: "getMappingFuncAreaToPolicies", acceptsQuery: true, serve: (*Handler).serveGetMappingFuncAreaToPolicies},
		{method: http.MethodGet, path: "/v1/access/func-areas/settings", operationID: "getMappingFuncAreaToSettings", acceptsQuery: true, serve: (*Handler).serveGetMappingFuncAreaToSettings},
		{method: http.MethodGet, path: "/v1/access/func-areas/tasks", operationID: "getMappingFuncAreaToTasks", acceptsQuery: true, serve: (*Handler).serveGetMappingFuncAreaToTasks},
		{method: http.MethodGet, path: "/v1/access/func-areas/reports", operationID: "getMappingFuncAreaToReports", acceptsQuery: true, serve: (*Handler).serveGetMappingFuncAreaToReports},
		{method: http.MethodPost, path: "/v1/access/roles", operationID: "addRole", serve: (*Handler).serveAddRole},
		{method: http.MethodPatch, path: "/v1/access/roles/{ref}", operationID: "updateRole", serve: (*Handler).serveUpdateRole},
		{method: http.MethodPost, path: "/v1/access/roles/find", operationID: "findRoles", serve: (*Handler).serveFindRoles},
		{method: http.MethodGet, path: "/v1/access/trustees/{ref}", operationID: "getTrustee", acceptsQuery: true, serve: (*Handler).serveGetTrustee},
		{method: http.MethodPost, path: "/v1/access/trustees/find", operationID: "findTrustees", serve: (*Handler).serveFindTrustees},
		{method: http.MethodPost, path: "/v1/access/readonly/policy-nodes", operationID: "getPolicyReadonlyNodes", serve: (*Handler).serveGetPolicyReadonlyNodes},
		{method: http.MethodPost, path: "/v1/access/readonly/settings-nodes", operationID: "getSettingsReadonlyNodes", serve: (*Handler).serveGetSettingsReadonlyNodes},
		{method: http.MethodPost, path: "/v1/access/readonly/task-type", operationID: "isTaskTypeReadonly", serve: (*Handler).serveIsTaskTypeReadonly},
		{method: http.MethodPost, path: "/v1/access/permissions/check", operationID: "checkEffectiveRights", serve: (*Handler).serveCheckEffectiveRights},
		{method: http.MethodPost, path: "/v1/access/users", operationID: "addUser", serve: (*Handler).serveAddUser},
		{method: http.MethodPatch, path: "/v1/access/users/{ref}", operationID: "updateUser", serve: (*Handler).serveUpdateUser},
		{method: http.MethodPost, path: "/v1/access/users/password", operationID: "changeUserPassword", serve: (*Handler).serveChangeUserPassword},
		{method: http.MethodPatch, path: "/v1/access/trustees/{ref}", operationID: "updateTrustee", serve: (*Handler).serveUpdateTrustee},
		{method: http.MethodPatch, path: "/v1/access/users/me/data", operationID: "savePerUserData", serve: (*Handler).serveSavePerUserData},
		{method: http.MethodGet, path: "/v1/access/users/me/data", operationID: "loadPerUserData", serve: (*Handler).serveLoadPerUserData},
		{method: http.MethodPatch, path: "/v1/access/users/{ref}/data", operationID: "savePerUserData2", serve: (*Handler).serveSavePerUserData2},
		{method: http.MethodGet, path: "/v1/access/users/{ref}/data", operationID: "loadPerUserData2", acceptsQuery: true, serve: (*Handler).serveLoadPerUserData2},
		{method: http.MethodPost, path: "/v1/access/security-groups", operationID: "addSecurityGroup", serve: (*Handler).serveAddSecurityGroup},
		{method: http.MethodPatch, path: "/v1/access/security-groups/{ref}", operationID: "updateSecurityGroup", serve: (*Handler).serveUpdateSecurityGroup},
		{method: http.MethodPost, path: "/v1/access/security-groups/{ref}/users/{id}", operationID: "addUserIntoSecurityGroup", serve: (*Handler).serveAddUserIntoSecurityGroup},
		{method: http.MethodDelete, path: "/v1/access/security-groups/{ref}/users/{id}", operationID: "deleteUserFromSecurityGroup", serve: (*Handler).serveDeleteUserFromSecurityGroup},
		{method: http.MethodPost, path: "/v1/access/security-groups/move-user", operationID: "moveUserIntoOtherSecurityGroup", serve: (*Handler).serveMoveUserIntoOtherSecurityGroup},
		{method: http.MethodPost, path: "/v1/access/security-groups/{ref}/trustees/{id}", operationID: "addTrusteeIntoSecurityGroup", serve: (*Handler).serveAddTrusteeIntoSecurityGroup},
		{method: http.MethodDelete, path: "/v1/access/security-groups/{ref}/trustees/{id}", operationID: "deleteTrusteeFromSecurityGroup", serve: (*Handler).serveDeleteTrusteeFromSecurityGroup},
		{method: http.MethodPost, path: "/v1/access/security-groups/move-trustee", operationID: "moveTrusteeIntoOtherSecurityGroup", serve: (*Handler).serveMoveTrusteeIntoOtherSecurityGroup},
		{method: http.MethodPost, path: "/v1/access/users/{ref}/close-connections", operationID: "closeUserConnections", serve: (*Handler).serveCloseUserConnections},
		{method: http.MethodPatch, path: "/v1/access/totp/required-all", operationID: "set2FaRequiredForAll", serve: (*Handler).serveSet2FaRequiredForAll},
		{method: http.MethodPatch, path: "/v1/access/totp/settings", operationID: "setTotpGlobalSettings", serve: (*Handler).serveSetTotpGlobalSettings},
		{method: http.MethodPost, path: "/v1/access/totp/users/{ref}/clear-secret", operationID: "clearUserSecret", serve: (*Handler).serveClearUserSecret},
		{method: http.MethodGet, path: "/v1/access/totp/users/{ref}/can-clear", operationID: "ifCanClearUser2FaSecret", serve: (*Handler).serveIfCanClearUser2FaSecret},
		{method: http.MethodPost, path: "/v1/access/totp/users/{ref}/exceptions", operationID: "addUserToTotpRequrementExceptions", serve: (*Handler).serveAddUserToTotpRequrementExceptions},
		{method: http.MethodGet, path: "/v1/access/totp/users/{ref}/enabled", operationID: "ifEnabled2FaForUser", serve: (*Handler).serveIfEnabled2FaForUser},
		{method: http.MethodPost, path: "/v1/access/totp/check", operationID: "check2FaForUser", serve: (*Handler).serveCheck2FaForUser},
		{method: http.MethodPost, path: "/v1/access/totp/users/{ref}/setup-allowed", operationID: "addUserToSetupAllowedList", serve: (*Handler).serveAddUserToSetupAllowedList},
		{method: http.MethodPost, path: "/v1/access/totp/users/{ref}/clear-secret2", operationID: "clearUserSecret2", serve: (*Handler).serveClearUserSecret2},
		{method: http.MethodGet, path: "/v1/topology/group-sync/{ref}", operationID: "getSyncInfo", acceptsQuery: true, serve: (*Handler).serveGetGroupSyncInfo},
		{method: http.MethodPost, path: "/v1/topology/group-sync/{ref}/hosts/find", operationID: "getSyncHostsInfo", serve: (*Handler).serveGetGroupSyncHostsInfo},
		{method: http.MethodGet, path: "/v1/topology/group-sync/{ref}/delivery-time", operationID: "getSyncDeliveryTime", acceptsQuery: true, serve: (*Handler).serveGetGroupSyncDeliveryTime},
		{method: http.MethodPost, path: "/v1/topology/servers/register", operationID: "registerServer", serve: (*Handler).serveRegisterServer},
		{method: http.MethodPatch, path: "/v1/topology/servers/{ref}", operationID: "updateServer", serve: (*Handler).serveUpdateServer},
		{method: http.MethodPost, path: "/v1/topology/servers/find-slaves", operationID: "findSlaveServers", serve: (*Handler).serveFindSlaveServers},
		{method: http.MethodPost, path: "/v1/topology/vservers", operationID: "addVServerInfo", serve: (*Handler).serveAddVServerInfo},
		{method: http.MethodPatch, path: "/v1/topology/vservers/{ref}", operationID: "updateVServerInfo", serve: (*Handler).serveUpdateVServerInfo},
		{method: http.MethodPost, path: "/v1/topology/vservers/{ref}/move", operationID: "moveVServer", serve: (*Handler).serveMoveVServer},
		{method: http.MethodPatch, path: "/v1/topology/vservers/{ref}/permissions", operationID: "setPermissions", serve: (*Handler).serveSetVServerPermissions},
		{method: http.MethodGet, path: "/v1/topology/vservers/{ref}/permissions", operationID: "getPermissions", serve: (*Handler).serveGetVServerPermissions},
		{method: http.MethodPost, path: "/v1/topology/vservers/{ref}/recall-cert", operationID: "recallCertAndCloseConnections", serve: (*Handler).serveRecallCertAndCloseConnections},
		{method: http.MethodGet, path: "/v1/topology/vservers/{ref}/statistic", operationID: "getVServerStatistic", serve: (*Handler).serveGetVServerStatistic},
	}
}

func (h *Handler) serveGetVisualViewForAccessRights(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		LangCode string `json:"lang_code"`
		ObjID    int    `json:"obj_id"`
		ObjType  int    `json:"obj_type"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetVisualViewForAccessRights(ctx, body.LangCode, body.ObjID, body.ObjType)
	})
}

func (h *Handler) serveGetSettingsReadonlyNodes(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		GroupID         int            `json:"group_id"`
		Product         string         `json:"product"`
		Version         string         `json:"version"`
		SectionName     string         `json:"section_name"`
		SettingsSection map[string]any `json:"settings_section"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetSettingsReadonlyNodes(ctx, body.GroupID, body.Product, body.Version, body.SectionName, body.SettingsSection)
	})
}

func (h *Handler) serveCheckEffectiveRights(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		VserverID    int            `json:"vserver_id"`
		TrusteeID    int64          `json:"trustee_id"`
		Product      string         `json:"product"`
		Version      string         `json:"version"`
		AccessRights map[string]any `json:"access_rights"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().CheckEffectiveRights(ctx, body.VserverID, body.TrusteeID, body.Product, body.Version, body.AccessRights)
	})
}

func (h *Handler) serveGetPolicyReadonlyNodes(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		GroupID       int            `json:"group_id"`
		Product       string         `json:"product"`
		Version       string         `json:"version"`
		SectionName   string         `json:"section_name"`
		PolicySection map[string]any `json:"policy_section"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetPolicyReadonlyNodes(ctx, body.GroupID, body.Product, body.Version, body.SectionName, body.PolicySection)
	})
}

func (h *Handler) serveIsTaskTypeReadonly(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		GroupID      int    `json:"group_id"`
		Product      string `json:"product"`
		Version      string `json:"version"`
		TaskTypeName string `json:"task_type_name"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().IsTaskTypeReadonly(ctx, body.GroupID, body.Product, body.Version, body.TaskTypeName)
	})
}

func (h *Handler) serveGetMappingFuncAreaToPolicies(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Product string `json:"product"`
		Version string `json:"version"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetFuncAreaMappingToPolicies(ctx, body.Product, body.Version)
	})
}

func (h *Handler) serveGetMappingFuncAreaToReports(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Product string `json:"product"`
		Version string `json:"version"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetFuncAreaMappingToReports(ctx, body.Product, body.Version)
	})
}

func (h *Handler) serveGetMappingFuncAreaToTasks(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Product string `json:"product"`
		Version string `json:"version"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetFuncAreaMappingToTasks(ctx, body.Product, body.Version)
	})
}
