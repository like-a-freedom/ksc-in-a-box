package httpapi

import (
	"context"
	"net/http"
	"strconv"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveSet2FaRequiredForAll(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveAccessCheckToAdmGroup(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		GroupID    int    `json:"group_id"`
		AccessMask uint32 `json:"access_mask"`
		FuncArea   string `json:"func_area"`
		Product    string `json:"product"`
		Version    string `json:"version"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "accessCheckToAdmGroup", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Access().AccessCheckToAdmGroup(ctx, body.GroupID, body.AccessMask, body.FuncArea, body.Product, body.Version)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveAddUser(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		User adapter.UserCredentials `json:"user"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addUser", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Access().AddUser(ctx, body.User)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveUpdateUser(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveChangeUserPassword(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Req adapter.PasswordChangeRequest `json:"req"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "changeUserPassword", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().ChangeUserPassword(ctx, body.Req); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSavePerUserData(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveLoadPerUserData(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().LoadPerUserData(ctx)
	})
}

func (h *Handler) serveSavePerUserData2(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveLoadPerUserData2(w *responseWriter, r *http.Request, requestID string) {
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
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().LoadPerUserData2(ctx, refID, body.BinUserID, body.VserverID)
	})
}

func (h *Handler) serveAddSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		GrpParams map[string]any `json:"grp_params"`
		VserverID int            `json:"vserver_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Access().AddSecurityGroup(ctx, body.GrpParams, body.VserverID)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveUpdateSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	var (
		refID int
		body  struct {
			GrpParams map[string]any `json:"grp_params"`
		}
	)
	decode := func() bool {
		raw, _ := pathRef("/v1/access/security-groups/{ref}", r.URL.Path)
		var ok bool
		refID, ok = h.client.VerifyIntResourceRef(raw, adapter.RefKindSecGroup)
		if !ok {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return false
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().UpdateSecurityGroup(ctx, refID, body.GrpParams); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) resolveSecGroupMemberIDs(r *http.Request, pattern string, bodyGrpID int) (memberID, grpID int, ok bool) {
	rawRef, hasRef := pathParam(pattern, r.URL.Path, "ref")
	rawID, hasID := pathParam(pattern, r.URL.Path, "id")
	if !hasRef || !hasID {
		return 0, 0, false
	}
	if sgID, isSG := h.client.VerifyIntResourceRef(rawRef, adapter.RefKindSecGroup); isSG {
		if bodyGrpID == 0 {
			bodyGrpID = sgID
		}
		if uid, isUser := h.client.VerifyIntResourceRef(rawID, adapter.RefKindUser); isUser {
			return uid, bodyGrpID, true
		}
		if parsed, err := strconv.Atoi(rawID); err == nil {
			return parsed, bodyGrpID, true
		}
		return 0, 0, false
	}
	if uid, isUser := h.client.VerifyIntResourceRef(rawRef, adapter.RefKindUser); isUser {
		if bodyGrpID == 0 {
			if parsed, err := strconv.Atoi(rawID); err == nil {
				bodyGrpID = parsed
			}
		}
		return uid, bodyGrpID, true
	}
	return 0, 0, false
}

func (h *Handler) serveAddUserIntoSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	const pat = "/v1/access/security-groups/{ref}/users/{id}"
	var (
		userID int
		grpID  int
		body   struct {
			GrpID               int  `json:"grp_id"`
			CheckCurrentUserAce bool `json:"check_current_user_ace"`
		}
	)
	decode := func() bool {
		if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
			if !h.decodeStrictBody(w, r, requestID, &body) {
				return false
			}
		}
		var ok bool
		userID, grpID, ok = h.resolveSecGroupMemberIDs(r, pat, body.GrpID)
		if !ok {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return false
		}
		return true
	}
	h.serveWriteBody(w, r, requestID, "addUserIntoSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().AddUserIntoSecurityGroup(ctx, userID, grpID, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveDeleteUserFromSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	const pat = "/v1/access/security-groups/{ref}/users/{id}"
	var (
		userID int
		grpID  int
		body   struct {
			GrpID               int  `json:"grp_id"`
			CheckCurrentUserAce bool `json:"check_current_user_ace"`
		}
	)
	decode := func() bool {
		if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
			if !h.decodeStrictBody(w, r, requestID, &body) {
				return false
			}
		}
		var ok bool
		userID, grpID, ok = h.resolveSecGroupMemberIDs(r, pat, body.GrpID)
		if !ok {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return false
		}
		return true
	}
	h.serveWriteBody(w, r, requestID, "deleteUserFromSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().DeleteUserFromSecurityGroup(ctx, userID, grpID, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveMoveUserIntoOtherSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveAddTrusteeIntoSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	const pat = "/v1/access/security-groups/{ref}/trustees/{id}"
	var (
		trusteeID int
		grpID     int
		body      struct {
			GrpID               int  `json:"grp_id"`
			CheckCurrentUserAce bool `json:"check_current_user_ace"`
		}
	)
	decode := func() bool {
		if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
			if !h.decodeStrictBody(w, r, requestID, &body) {
				return false
			}
		}
		var ok bool
		trusteeID, grpID, ok = h.resolveSecGroupMemberIDs(r, pat, body.GrpID)
		if !ok {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return false
		}
		return true
	}
	h.serveWriteBody(w, r, requestID, "addTrusteeIntoSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().AddTrusteeIntoSecurityGroup(ctx, int64(trusteeID), grpID, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveDeleteTrusteeFromSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
	const pat = "/v1/access/security-groups/{ref}/trustees/{id}"
	var (
		trusteeID int
		grpID     int
		body      struct {
			GrpID               int  `json:"grp_id"`
			CheckCurrentUserAce bool `json:"check_current_user_ace"`
		}
	)
	decode := func() bool {
		if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
			if !h.decodeStrictBody(w, r, requestID, &body) {
				return false
			}
		}
		var ok bool
		trusteeID, grpID, ok = h.resolveSecGroupMemberIDs(r, pat, body.GrpID)
		if !ok {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return false
		}
		return true
	}
	h.serveWriteBody(w, r, requestID, "deleteTrusteeFromSecurityGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Access().DeleteTrusteeFromSecurityGroup(ctx, int64(trusteeID), grpID, body.CheckCurrentUserAce); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveMoveTrusteeIntoOtherSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveCloseUserConnections(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveClearUserSecret(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveIfCanClearUser2FaSecret(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveAddUserToTotpRequrementExceptions(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveIfEnabled2FaForUser(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveCheck2FaForUser(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Req adapter.TotpCheckRequest `json:"req"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().Check2FaForUser(ctx, body.Req)
	})
}

func (h *Handler) serveAddUserToSetupAllowedList(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveClearUserSecret2(w *responseWriter, r *http.Request, requestID string) {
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
