package httpapi

import (
	"context"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func w6ClosureRoutes() []route {
	return []route{
		{method: http.MethodPatch, path: "/v1/access/acl/object", operationID: "modifyScObjectAcl", serve: (*Handler).serveW6ModifyScObjectAcl},
		{method: http.MethodPatch, path: "/v1/access/acl/vserver", operationID: "modifyScVServerAcl", serve: (*Handler).serveW6ModifyScVServerAcl},
		{method: http.MethodPut, path: "/v1/access/acl/object", operationID: "setScObjectAcl", serve: (*Handler).serveW6SetScObjectAcl},
		{method: http.MethodPut, path: "/v1/access/acl/vserver", operationID: "setScVServerAcl", serve: (*Handler).serveW6SetScVServerAcl},
		{method: http.MethodGet, path: "/v1/access/acl/vserver", operationID: "getScVServerAcl", serve: (*Handler).serveW6GetScVServerAcl},
		{method: http.MethodDelete, path: "/v1/access/acl/object", operationID: "deleteScObjectAcl", serve: (*Handler).serveW6DeleteScObjectAcl},
		{method: http.MethodDelete, path: "/v1/access/acl/vserver", operationID: "deleteScVServerAcl", serve: (*Handler).serveW6DeleteScVServerAcl},
		{method: http.MethodGet, path: "/v1/access/visual-view", operationID: "getVisualViewForAccessRights", serve: (*Handler).serveW6GetVisualViewForAccessRights},
		{method: http.MethodPost, path: "/v1/access/check-adm-group", operationID: "accessCheckToAdmGroup", serve: (*Handler).serveW6AccessCheckToAdmGroup},
		{method: http.MethodGet, path: "/v1/access/func-areas/policies", operationID: "getMappingFuncAreaToPolicies", serve: (*Handler).serveW6GetMappingFuncAreaToPolicies},
		{method: http.MethodGet, path: "/v1/access/func-areas/settings", operationID: "getMappingFuncAreaToSettings", serve: (*Handler).serveW6GetMappingFuncAreaToSettings},
		{method: http.MethodGet, path: "/v1/access/func-areas/tasks", operationID: "getMappingFuncAreaToTasks", serve: (*Handler).serveW6GetMappingFuncAreaToTasks},
		{method: http.MethodGet, path: "/v1/access/func-areas/reports", operationID: "getMappingFuncAreaToReports", serve: (*Handler).serveW6GetMappingFuncAreaToReports},
		{method: http.MethodPost, path: "/v1/access/roles", operationID: "addRole", serve: (*Handler).serveW6AddRole},
		{method: http.MethodPatch, path: "/v1/access/roles/{ref}", operationID: "updateRole", serve: (*Handler).serveW6UpdateRole},
		{method: http.MethodPost, path: "/v1/access/roles/find", operationID: "findRoles", serve: (*Handler).serveW6FindRoles},
		{method: http.MethodGet, path: "/v1/access/trustees/{ref}", operationID: "getTrustee", serve: (*Handler).serveW6GetTrustee},
		{method: http.MethodPost, path: "/v1/access/trustees/find", operationID: "findTrustees", serve: (*Handler).serveW6FindTrustees},
		{method: http.MethodPost, path: "/v1/access/readonly/policy-nodes", operationID: "getPolicyReadonlyNodes", serve: (*Handler).serveW6GetPolicyReadonlyNodes},
		{method: http.MethodPost, path: "/v1/access/readonly/settings-nodes", operationID: "getSettingsReadonlyNodes", serve: (*Handler).serveW6GetSettingsReadonlyNodes},
		{method: http.MethodPost, path: "/v1/access/readonly/task-type", operationID: "isTaskTypeReadonly", serve: (*Handler).serveW6IsTaskTypeReadonly},
		{method: http.MethodPost, path: "/v1/access/permissions/check", operationID: "checkEffectiveRights", serve: (*Handler).serveW6CheckEffectiveRights},
		{method: http.MethodPost, path: "/v1/access/users", operationID: "addUser", serve: (*Handler).serveW6AddUser},
		{method: http.MethodPatch, path: "/v1/access/users/{ref}", operationID: "updateUser", serve: (*Handler).serveW6UpdateUser},
		{method: http.MethodPost, path: "/v1/access/users/password", operationID: "changeUserPassword", serve: (*Handler).serveW6ChangeUserPassword},
		{method: http.MethodPatch, path: "/v1/access/trustees/{ref}", operationID: "updateTrustee", serve: (*Handler).serveW6UpdateTrustee},
		{method: http.MethodPatch, path: "/v1/access/users/me/data", operationID: "savePerUserData", serve: (*Handler).serveW6SavePerUserData},
		{method: http.MethodGet, path: "/v1/access/users/me/data", operationID: "loadPerUserData", serve: (*Handler).serveW6LoadPerUserData},
		{method: http.MethodPatch, path: "/v1/access/users/{ref}/data", operationID: "savePerUserData2", serve: (*Handler).serveW6SavePerUserData2},
		{method: http.MethodGet, path: "/v1/access/users/{ref}/data", operationID: "loadPerUserData2", serve: (*Handler).serveW6LoadPerUserData2},
		{method: http.MethodPost, path: "/v1/access/security-groups", operationID: "addSecurityGroup", serve: (*Handler).serveW6AddSecurityGroup},
		{method: http.MethodPatch, path: "/v1/access/security-groups/{ref}", operationID: "updateSecurityGroup", serve: (*Handler).serveW6UpdateSecurityGroup},
		{method: http.MethodPost, path: "/v1/access/security-groups/{ref}/users/{id}", operationID: "addUserIntoSecurityGroup", serve: (*Handler).serveW6AddUserIntoSecurityGroup},
		{method: http.MethodDelete, path: "/v1/access/security-groups/{ref}/users/{id}", operationID: "deleteUserFromSecurityGroup", serve: (*Handler).serveW6DeleteUserFromSecurityGroup},
		{method: http.MethodPost, path: "/v1/access/security-groups/move-user", operationID: "moveUserIntoOtherSecurityGroup", serve: (*Handler).serveW6MoveUserIntoOtherSecurityGroup},
		{method: http.MethodPost, path: "/v1/access/security-groups/{ref}/trustees/{id}", operationID: "addTrusteeIntoSecurityGroup", serve: (*Handler).serveW6AddTrusteeIntoSecurityGroup},
		{method: http.MethodDelete, path: "/v1/access/security-groups/{ref}/trustees/{id}", operationID: "deleteTrusteeFromSecurityGroup", serve: (*Handler).serveW6DeleteTrusteeFromSecurityGroup},
		{method: http.MethodPost, path: "/v1/access/security-groups/move-trustee", operationID: "moveTrusteeIntoOtherSecurityGroup", serve: (*Handler).serveW6MoveTrusteeIntoOtherSecurityGroup},
		{method: http.MethodPost, path: "/v1/access/users/{ref}/close-connections", operationID: "closeUserConnections", serve: (*Handler).serveW6CloseUserConnections},
		{method: http.MethodPatch, path: "/v1/access/totp/required-all", operationID: "set2FaRequiredForAll", serve: (*Handler).serveW6Set2FaRequiredForAll},
		{method: http.MethodPatch, path: "/v1/access/totp/settings", operationID: "setTotpGlobalSettings", serve: (*Handler).serveW6SetTotpGlobalSettings},
		{method: http.MethodPost, path: "/v1/access/totp/users/{ref}/clear-secret", operationID: "clearUserSecret", serve: (*Handler).serveW6ClearUserSecret},
		{method: http.MethodGet, path: "/v1/access/totp/users/{ref}/can-clear", operationID: "ifCanClearUser2FaSecret", serve: (*Handler).serveW6IfCanClearUser2FaSecret},
		{method: http.MethodPost, path: "/v1/access/totp/users/{ref}/exceptions", operationID: "addUserToTotpRequrementExceptions", serve: (*Handler).serveW6AddUserToTotpRequrementExceptions},
		{method: http.MethodGet, path: "/v1/access/totp/users/{ref}/enabled", operationID: "ifEnabled2FaForUser", serve: (*Handler).serveW6IfEnabled2FaForUser},
		{method: http.MethodPost, path: "/v1/access/totp/check", operationID: "check2FaForUser", serve: (*Handler).serveW6Check2FaForUser},
		{method: http.MethodPost, path: "/v1/access/totp/users/{ref}/setup-allowed", operationID: "addUserToSetupAllowedList", serve: (*Handler).serveW6AddUserToSetupAllowedList},
		{method: http.MethodPost, path: "/v1/access/totp/users/{ref}/clear-secret2", operationID: "clearUserSecret2", serve: (*Handler).serveW6ClearUserSecret2},
		{method: http.MethodGet, path: "/v1/topology/group-sync/{ref}", operationID: "getSyncInfo", serve: (*Handler).serveW6GetGroupSyncInfo},
		{method: http.MethodPost, path: "/v1/topology/group-sync/{ref}/hosts/find", operationID: "getSyncHostsInfo", serve: (*Handler).serveW6GetGroupSyncHostsInfo},
		{method: http.MethodGet, path: "/v1/topology/group-sync/{ref}/delivery-time", operationID: "getSyncDeliveryTime", serve: (*Handler).serveW6GetGroupSyncDeliveryTime},
		{method: http.MethodPost, path: "/v1/topology/servers/register", operationID: "registerServer", serve: (*Handler).serveW6RegisterServer},
		{method: http.MethodPatch, path: "/v1/topology/servers/{ref}", operationID: "updateServer", serve: (*Handler).serveW6UpdateServer},
		{method: http.MethodPost, path: "/v1/topology/servers/find-slaves", operationID: "findSlaveServers", serve: (*Handler).serveW6FindSlaveServers},
		{method: http.MethodPost, path: "/v1/topology/vservers", operationID: "addVServerInfo", serve: (*Handler).serveW6AddVServerInfo},
		{method: http.MethodPatch, path: "/v1/topology/vservers/{ref}", operationID: "updateVServerInfo", serve: (*Handler).serveW6UpdateVServerInfo},
		{method: http.MethodPost, path: "/v1/topology/vservers/{ref}/move", operationID: "moveVServer", serve: (*Handler).serveW6MoveVServer},
		{method: http.MethodPatch, path: "/v1/topology/vservers/{ref}/permissions", operationID: "setPermissions", serve: (*Handler).serveW6SetVServerPermissions},
		{method: http.MethodGet, path: "/v1/topology/vservers/{ref}/permissions", operationID: "getPermissions", serve: (*Handler).serveW6GetVServerPermissions},
		{method: http.MethodPost, path: "/v1/topology/vservers/{ref}/recall-cert", operationID: "recallCertAndCloseConnections", serve: (*Handler).serveW6RecallCertAndCloseConnections},
		{method: http.MethodGet, path: "/v1/topology/vservers/{ref}/statistic", operationID: "getVServerStatistic", serve: (*Handler).serveW6GetVServerStatistic},
	}
}

func (h *Handler) serveW6ModifyScObjectAcl(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveW6ModifyScVServerAcl(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveW6SetScObjectAcl(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveW6SetScVServerAcl(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveW6GetScVServerAcl(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		VserverID int `json:"vserver_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetScVServerAcl(ctx, body.VserverID)
	})
}

func (h *Handler) serveW6DeleteScObjectAcl(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveW6DeleteScVServerAcl(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveW6GetVisualViewForAccessRights(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		LangCode string `json:"lang_code"`
		ObjID    int    `json:"obj_id"`
		ObjType  int    `json:"obj_type"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetVisualViewForAccessRights(ctx, body.LangCode, body.ObjID, body.ObjType)
	})
}

func (h *Handler) serveW6AccessCheckToAdmGroup(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		GroupID    int    `json:"group_id"`
		AccessMask uint32 `json:"access_mask"`
		FuncArea   string `json:"func_area"`
		Product    string `json:"product"`
		Version    string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().AccessCheckToAdmGroup(ctx, body.GroupID, body.AccessMask, body.FuncArea, body.Product, body.Version)
	})
}

func (h *Handler) serveW6AddRole(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RoleData map[string]any `json:"role_data"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().AddRole(ctx, body.RoleData)
	})
}

func (h *Handler) serveW6UpdateRole(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveW6FindRoles(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Filter         string   `json:"filter"`
		FieldsToReturn []string `json:"fields_to_return"`
		FieldsToOrder  []string `json:"fields_to_order"`
		MaxLifeTime    int      `json:"max_life_time"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().FindRoles(ctx, body.Filter, body.FieldsToReturn, body.FieldsToOrder, body.MaxLifeTime)
	})
}

func (h *Handler) serveW6GetTrustee(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/trustees/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Fields []string `json:"fields"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetTrustee(ctx, refID, body.Fields)
	})
}

func (h *Handler) serveW6FindTrustees(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Filter         string   `json:"filter"`
		FieldsToReturn []string `json:"fields_to_return"`
		FieldsToOrder  []string `json:"fields_to_order"`
		MaxLifeTime    int      `json:"max_life_time"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().FindTrustees(ctx, body.Filter, body.FieldsToReturn, body.FieldsToOrder, body.MaxLifeTime)
	})
}

func (h *Handler) serveW6GetPolicyReadonlyNodes(w *responseWriter, r *http.Request, requestID string) {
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
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetPolicyReadonlyNodes(ctx, body.GroupID, body.Product, body.Version, body.SectionName, body.PolicySection)
	})
}

func (h *Handler) serveW6GetSettingsReadonlyNodes(w *responseWriter, r *http.Request, requestID string) {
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
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetSettingsReadonlyNodes(ctx, body.GroupID, body.Product, body.Version, body.SectionName, body.SettingsSection)
	})
}

func (h *Handler) serveW6IsTaskTypeReadonly(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		GroupID      int    `json:"group_id"`
		Product      string `json:"product"`
		Version      string `json:"version"`
		TaskTypeName string `json:"task_type_name"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().IsTaskTypeReadonly(ctx, body.GroupID, body.Product, body.Version, body.TaskTypeName)
	})
}

func (h *Handler) serveW6CheckEffectiveRights(w *responseWriter, r *http.Request, requestID string) {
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
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().CheckEffectiveRights(ctx, body.VserverID, body.TrusteeID, body.Product, body.Version, body.AccessRights)
	})
}

func (h *Handler) serveW6AddUser(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		User adapter.W6UserCredentials `json:"user"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().AddUser(ctx, body.User)
	})
}

func (h *Handler) serveW6UpdateUser(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/users/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		User map[string]any `json:"user"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateUser", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().UpdateUser(ctx, refID, body.User); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6ChangeUserPassword(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Req adapter.W6PasswordChangeRequest `json:"req"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "changeUserPassword", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().ChangeUserPassword(ctx, body.Req); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6UpdateTrustee(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveW6SavePerUserData(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UserData map[string]any `json:"user_data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "savePerUserData", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().SavePerUserData(ctx, body.UserData); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6LoadPerUserData(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().LoadPerUserData(ctx)
	})
}

func (h *Handler) serveW6SavePerUserData2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/users/{ref}/data", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		BinUserID string         `json:"bin_user_id"`
		VserverID int            `json:"vserver_id"`
		UserData  map[string]any `json:"user_data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "savePerUserData2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().SavePerUserData2(ctx, refID, body.BinUserID, body.VserverID, body.UserData); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6LoadPerUserData2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/users/{ref}/data", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		BinUserID string `json:"bin_user_id"`
		VserverID int    `json:"vserver_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().LoadPerUserData2(ctx, refID, body.BinUserID, body.VserverID)
	})
}

func (h *Handler) serveW6AddSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		GrpParams map[string]any `json:"grp_params"`
		VserverID int            `json:"vserver_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().AddSecurityGroup(ctx, body.GrpParams, body.VserverID)
	})
}

func (h *Handler) serveW6UpdateSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/security-groups/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindSecGroup)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		GrpParams map[string]any `json:"grp_params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().UpdateSecurityGroup(ctx, refID, body.GrpParams); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6AddUserIntoSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/security-groups/{ref}/users/{id}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		GrpID               int  `json:"grp_id"`
		CheckCurrentUserAce bool `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addUserIntoSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().AddUserIntoSecurityGroup(ctx, refID, body.GrpID, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW6DeleteUserFromSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/security-groups/{ref}/users/{id}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		GrpID               int  `json:"grp_id"`
		CheckCurrentUserAce bool `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteUserFromSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().DeleteUserFromSecurityGroup(ctx, refID, body.GrpID, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6MoveUserIntoOtherSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		UserID              int  `json:"user_id"`
		GrpFrom             int  `json:"grp_from"`
		GrpTo               int  `json:"grp_to"`
		CheckCurrentUserAce bool `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "moveUserIntoOtherSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().MoveUserIntoOtherSecurityGroup(ctx, body.UserID, body.GrpFrom, body.GrpTo, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6AddTrusteeIntoSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/security-groups/{ref}/trustees/{id}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		GrpID               int  `json:"grp_id"`
		CheckCurrentUserAce bool `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addTrusteeIntoSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().AddTrusteeIntoSecurityGroup(ctx, int64(refID), body.GrpID, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW6DeleteTrusteeFromSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/security-groups/{ref}/trustees/{id}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		GrpID               int  `json:"grp_id"`
		CheckCurrentUserAce bool `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteTrusteeFromSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().DeleteTrusteeFromSecurityGroup(ctx, int64(refID), body.GrpID, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6MoveTrusteeIntoOtherSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		TrusteeID           int64 `json:"trustee_id"`
		GrpFrom             int   `json:"grp_from"`
		GrpTo               int   `json:"grp_to"`
		CheckCurrentUserAce bool  `json:"check_current_user_ace"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "moveTrusteeIntoOtherSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().MoveTrusteeIntoOtherSecurityGroup(ctx, body.TrusteeID, body.GrpFrom, body.GrpTo, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6CloseUserConnections(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/users/{ref}/close-connections", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "closeUserConnections", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().CloseUserConnections(ctx, refID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6Set2FaRequiredForAll(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Required bool `json:"required"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "set2FaRequiredForAll", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().Set2FaRequiredForAll(ctx, body.Required); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6SetTotpGlobalSettings(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Cfg adapter.W6TotpGlobalConfig `json:"cfg"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setTotpGlobalSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().SetTotpGlobalSettings(ctx, body.Cfg); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6ClearUserSecret(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/totp/users/{ref}/clear-secret", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "clearUserSecret", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().ClearUserSecret(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6IfCanClearUser2FaSecret(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/totp/users/{ref}/can-clear", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().IfCanClearUser2FaSecret(ctx, int64(refID))
	})
}

func (h *Handler) serveW6AddUserToTotpRequrementExceptions(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/totp/users/{ref}/exceptions", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		InExceptions bool `json:"in_exceptions"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addUserToTotpRequrementExceptions", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().AddUserToTotpRequrementExceptions(ctx, int64(refID), body.InExceptions); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW6IfEnabled2FaForUser(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/totp/users/{ref}/enabled", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().IfEnabled2FaForUser(ctx, int64(refID))
	})
}

func (h *Handler) serveW6Check2FaForUser(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Req adapter.W6TotpCheckRequest `json:"req"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().Check2FaForUser(ctx, body.Req)
	})
}

func (h *Handler) serveW6AddUserToSetupAllowedList(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/totp/users/{ref}/setup-allowed", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Add bool `json:"add"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addUserToSetupAllowedList", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().AddUserToSetupAllowedList(ctx, int64(refID), body.Add); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW6ClearUserSecret2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/access/totp/users/{ref}/clear-secret2", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindUser)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		AddToSetupAllowed bool `json:"add_to_setup_allowed"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "clearUserSecret2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().ClearUserSecret2(ctx, int64(refID), body.AddToSetupAllowed); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6GetGroupSyncInfo(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/topology/group-sync/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindServer)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Fields []string `json:"fields"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().GetGroupSyncInfo(ctx, refID, body.Fields)
	})
}

func (h *Handler) serveW6GetGroupSyncHostsInfo(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/topology/group-sync/{ref}/hosts/find", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindServer)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		FieldsToReturn []string `json:"fields_to_return"`
		FieldsToOrder  []string `json:"fields_to_order"`
		LifeTime       int      `json:"life_time"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().GetGroupSyncHostsInfo(ctx, refID, body.FieldsToReturn, body.FieldsToOrder, body.LifeTime)
	})
}

func (h *Handler) serveW6GetGroupSyncDeliveryTime(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/topology/group-sync/{ref}/delivery-time", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindServer)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		HostID string `json:"host_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().GetGroupSyncDeliveryTime(ctx, refID, body.HostID)
	})
}

func (h *Handler) serveW6RegisterServer(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Req adapter.W6ServerRegistration `json:"req"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().RegisterServer(ctx, body.Req)
	})
}

func (h *Handler) serveW6UpdateServer(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/topology/servers/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindServer)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Info map[string]any `json:"info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateServer", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Topology().UpdateServer(ctx, refID, body.Info); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6FindSlaveServers(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Filter         string         `json:"filter"`
		FieldsToReturn []string       `json:"fields_to_return"`
		FieldsToOrder  []string       `json:"fields_to_order"`
		Params         map[string]any `json:"params"`
		MaxLifeTime    int            `json:"max_life_time"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().FindSlaveServers(ctx, body.Filter, body.FieldsToReturn, body.FieldsToOrder, body.Params, body.MaxLifeTime)
	})
}

func (h *Handler) serveW6AddVServerInfo(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		DisplayName string `json:"display_name"`
		ParentGroup int    `json:"parent_group"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().AddVServerInfo(ctx, body.DisplayName, body.ParentGroup)
	})
}

func (h *Handler) serveW6UpdateVServerInfo(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/topology/vservers/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindVServer)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Info map[string]any `json:"info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateVServerInfo", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Topology().UpdateVServerInfo(ctx, refID, body.Info); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6MoveVServer(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/topology/vservers/{ref}/move", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindVServer)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		NewParentGroup int `json:"new_parent_group"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "moveVServer", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Topology().MoveVServer(ctx, refID, body.NewParentGroup); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6SetVServerPermissions(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/topology/vservers/{ref}/permissions", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindVServer)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Permissions map[string]any `json:"permissions"`
		Protection  bool           `json:"protection"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setPermissions", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Topology().SetVServerPermissions(ctx, refID, body.Permissions, body.Protection); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6GetVServerPermissions(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/topology/vservers/{ref}/permissions", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindVServer)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().GetVServerPermissions(ctx, refID)
	})
}

func (h *Handler) serveW6RecallCertAndCloseConnections(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/topology/vservers/{ref}/recall-cert", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindVServer)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "recallCertAndCloseConnections", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Topology().RecallCertAndCloseConnections(ctx, refID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW6GetVServerStatistic(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/topology/vservers/{ref}/statistic", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindVServer)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().GetVServerStatistic(ctx, refID)
	})
}

func (h *Handler) serveW6GetMappingFuncAreaToPolicies(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Product string `json:"product"`
		Version string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetFuncAreaMappingToPolicies(ctx, body.Product, body.Version)
	})
}

func (h *Handler) serveW6GetMappingFuncAreaToSettings(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Product string `json:"product"`
		Version string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetFuncAreaMappingToSettings(ctx, body.Product, body.Version)
	})
}

func (h *Handler) serveW6GetMappingFuncAreaToTasks(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Product string `json:"product"`
		Version string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().GetFuncAreaMappingToTasks(ctx, body.Product, body.Version)
	})
}

func (h *Handler) serveW6GetMappingFuncAreaToReports(w *responseWriter, r *http.Request, requestID string) {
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
