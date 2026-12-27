package httpapi

import (
	"context"
	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"net/http"
)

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

func (h *Handler) serveetranslateToVServerAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/retranslate-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		VServerID int64 `json:"v_server_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "retranslateToVServerAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RetranslateToVServerAsync(ctx, int64(refID), body.VServerID)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveesetDefaultServerSpecificSettings(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/reset-server-settings", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "resetDefaultServerSpecificSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ResetDefaultServerSpecificSettings(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveegisterServer(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Req adapter.ServerRegistration `json:"req"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Topology().RegisterServer(ctx, body.Req)
	})
}

func (h *Handler) serveUpdateServer(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveFindSlaveServers(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveAddVServerInfo(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveUpdateVServerInfo(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveMoveVServer(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveSetVServerPermissions(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetVServerPermissions(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetVServerStatistic(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveOAuth2ResServersList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().OAuth2ResourceServers(ctx)
	})
}

func (h *Handler) serveAdmServerSettingsChangeSharedFolderGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().AdmServerSettingsChangeSharedFolderGeneric(ctx, body)
	})
}

func (h *Handler) serveGcmGetGcmServerSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().GcmGetGcmServerSettingsExGeneric(ctx, body)
	})
}

func (h *Handler) serveGcmUpdateGcmServerSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().GcmUpdateGcmServerSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveGcmUpdateGcmServerSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().GcmUpdateGcmServerSettingsExGeneric(ctx, body)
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
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().GcmCheckIfGcmServerSettingsShouldBeSetGeneric(ctx, body)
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
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().OAuth2GetNewResServersGeneric(ctx, body)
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
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().OAuth2GetResServersToRegistrationGeneric(ctx, body)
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

func (h *Handler) serveServerTransportSettingsIsFeatureActiveGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ServerTransportSettingsIsFeatureActiveGeneric(ctx, body)
	})
}

func (h *Handler) serveServerTransportSettingsIsFeatureActiveExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ServerTransportSettingsIsFeatureActiveExGeneric(ctx, body)
	})
}

func (h *Handler) serveServerTransportSettingsSetFeatureActiveGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureActive", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetFeatureActiveGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsSetFeatureActiveExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureActiveEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetFeatureActiveExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsSetFeatureSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetFeatureSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsSetFeatureSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setFeatureSettingsEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetFeatureSettingsExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsGetFeatureSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ServerTransportSettingsGetFeatureSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveServerTransportSettingsGetFeatureSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ServerTransportSettingsGetFeatureSettingsExGeneric(ctx, body)
	})
}

func (h *Handler) serveServerTransportSettingsGetCustomSrvCertificateInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ServerTransportSettingsGetCustomSrvCertificateInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveServerTransportSettingsGetCustomSrvCertificateInfoExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ServerTransportSettingsGetCustomSrvCertificateInfoExGeneric(ctx, body)
	})
}

func (h *Handler) serveServerTransportSettingsSetCustomSrvCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setCustomSrvCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetCustomSrvCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsSetCustomSrvCertificateExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setCustomSrvCertificateEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetCustomSrvCertificateExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsCheckDefaultCertificateExistsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ServerTransportSettingsCheckDefaultCertificateExistsGeneric(ctx, body)
	})
}

func (h *Handler) serveServerTransportSettingsSetOrCreateDefaultCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setOrCreateDefaultCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsSetOrCreateDefaultCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsGetDefaultConnectionSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ServerTransportSettingsGetDefaultConnectionSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveServerTransportSettingsGetCurrentConnectionSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ServerTransportSettingsGetCurrentConnectionSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveServerTransportSettingsGetCurrentConnectionSettingsExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().ServerTransportSettingsGetCurrentConnectionSettingsExGeneric(ctx, body)
	})
}

func (h *Handler) serveServerTransportSettingsResetDefaultReserveCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "resetDefaultReserveCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsResetDefaultReserveCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsResetCstmReserveCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "resetCstmReserveCertificate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsResetCstmReserveCertificateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveServerTransportSettingsResetCstmReserveCertificateExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "resetCstmReserveCertificateEx", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().ServerTransportSettingsResetCstmReserveCertificateExGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveIOsMdmCertOpenGenerateReserveServerCertificateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().IOsMdmCertOpenGenerateReserveServerCertificateGeneric(ctx, body)
	})
}
