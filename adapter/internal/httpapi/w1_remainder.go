package httpapi

import (
	"context"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func w1RemainderRoutes() []route {
	return []route{
		{method: http.MethodGet, path: "/v1/ad/ous/{ref}/computer", operationID: "getChildComputer", serve: (*Handler).serveW1RGetChildComputer},
		{method: http.MethodGet, path: "/v1/groups/super-id", operationID: "groupIdSuper", serve: (*Handler).serveW1RGroupIdSuper},
		{method: http.MethodGet, path: "/v1/groups/{ref}/info", operationID: "getGroupInfo", serve: (*Handler).serveW1RGetGroupInfoNative},
		{method: http.MethodGet, path: "/v1/groups/{ref}/subgroups", operationID: "getSubgroups", serve: (*Handler).serveW1RGetSubgroups},
		{method: http.MethodPost, path: "/v1/groups/resolve", operationID: "getGroupId", serve: (*Handler).serveW1RGetGroupIdByName},
		{method: http.MethodPost, path: "/v1/groups/move-hosts", operationID: "moveHostsFromGroupToGroup", serve: (*Handler).serveW1RMoveHostsFromGroupToGroup},
		{method: http.MethodPost, path: "/v1/groups/resolve-move", operationID: "resolveAndMoveToGroup", serve: (*Handler).serveW1RResolveAndMoveToGroup},
		{method: http.MethodGet, path: "/v1/groups/domains", operationID: "getDomains", serve: (*Handler).serveW1RGetDomains},
		{method: http.MethodGet, path: "/v1/groups/domain-hosts", operationID: "getDomainHosts", serve: (*Handler).serveW1RGetDomainHosts},
		{method: http.MethodPost, path: "/v1/groups/domains", operationID: "addDomain", serve: (*Handler).serveW1RAddDomain},
		{method: http.MethodDelete, path: "/v1/groups/domains", operationID: "delDomain", serve: (*Handler).serveW1RDelDomain},
		{method: http.MethodPost, path: "/v1/groups/restart-scanning", operationID: "restartNetworkScanning", serve: (*Handler).serveW1RRestartNetworkScanning},
		{method: http.MethodPost, path: "/v1/devices", operationID: "addHost", serve: (*Handler).serveW1RAddHost},
		{method: http.MethodPatch, path: "/v1/devices/multiple", operationID: "updateHostsMultiple", serve: (*Handler).serveW1RUpdateHostsMultiple},
		{method: http.MethodDelete, path: "/v1/devices/{ref}/host", operationID: "removeHost", serve: (*Handler).serveW1RRemoveHost},
		{method: http.MethodPost, path: "/v1/devices/search-async", operationID: "findHostsAsync", serve: (*Handler).serveW1RFindHostsAsync},
		{method: http.MethodPost, path: "/v1/devices/search-async/cancel", operationID: "findHostsAsyncCancel", serve: (*Handler).serveW1RFindHostsAsyncCancel},
		{method: http.MethodPost, path: "/v1/groups/{ref}/zero-virus-count", operationID: "zeroVirusCountForGroup", serve: (*Handler).serveW1RZeroVirusCountForGroup},
		{method: http.MethodPost, path: "/v1/devices/zero-virus-count", operationID: "zeroVirusCountForHosts", serve: (*Handler).serveW1RZeroVirusCountForHosts},
		{method: http.MethodPost, path: "/v1/devices/sync", operationID: "addHostsForSync", serve: (*Handler).serveW1RAddHostsForSync},
		{method: http.MethodPost, path: "/v1/groups/{ref}/sync-hosts", operationID: "addGroupHostsForSync", serve: (*Handler).serveW1RAddGroupHostsForSync},
		{method: http.MethodGet, path: "/v1/devices/{ref}/products", operationID: "getHostProducts", serve: (*Handler).serveW1RGetHostProductsParams},
		{method: http.MethodGet, path: "/v1/groups/{ref}/settings", operationID: "groupSettingsRead", serve: (*Handler).serveW1RHostGroupSSRead},
		{method: http.MethodPatch, path: "/v1/groups/{ref}/settings", operationID: "groupSettingsWrite", serve: (*Handler).serveW1RHostGroupSSWrite},
		{method: http.MethodPost, path: "/v1/groups/{ref}/settings/sections", operationID: "groupSettingsCreateSection", serve: (*Handler).serveW1RHostGroupSSCreateSection},
		{method: http.MethodDelete, path: "/v1/groups/{ref}/settings/sections", operationID: "groupSettingsDeleteSection", serve: (*Handler).serveW1RHostGroupSSDeleteSection},
		{method: http.MethodGet, path: "/v1/groups/{ref}/settings/names", operationID: "groupSettingsGetNames", serve: (*Handler).serveW1RHostGroupSSGetNames},
		{method: http.MethodPost, path: "/v1/devices/runtime-info", operationID: "getRunTimeInfo", serve: (*Handler).serveW1RGetRunTimeInfo},
		{method: http.MethodGet, path: "/v1/server/static-info", operationID: "getStaticInfo", serve: (*Handler).serveW1RGetStaticInfo},
		{method: http.MethodPost, path: "/v1/devices/next-mode", operationID: "setNextMode", serve: (*Handler).serveW1RSetNextMode},
		{method: http.MethodGet, path: "/v1/devices/{ref}/hostfixes/product", operationID: "getHostfixesForProductOnHost", serve: (*Handler).serveW1RGetHostfixesForProductOnHost},
		{method: http.MethodGet, path: "/v1/devices/hostfixes", operationID: "getAllHostfixes", serve: (*Handler).serveW1RGetAllHostfixes},
		{method: http.MethodPost, path: "/v1/groups/users/find", operationID: "findUsers", serve: (*Handler).serveW1RFindUsersParams},
		{method: http.MethodPatch, path: "/v1/devices/{ref}/loc-info", operationID: "setLocInfo", serve: (*Handler).serveW1RSetLocInfo},
		{method: http.MethodGet, path: "/v1/devices/{ref}/host-tasks", operationID: "getHostTasks", serve: (*Handler).serveW1RGetHostTasks},
		{method: http.MethodGet, path: "/v1/devices/{ref}/components", operationID: "getComponentsForProductOnHost", serve: (*Handler).serveW1RGetComponentsForProductOnHost},
		{method: http.MethodPost, path: "/v1/devices/instance-stats", operationID: "getInstanceStatistics", serve: (*Handler).serveW1RGetInstanceStatistics},
		{method: http.MethodPost, path: "/v1/inventory/hardware/objects", operationID: "addHWInvObject", serve: (*Handler).serveW1RAddHWInvObject},
		{method: http.MethodPatch, path: "/v1/inventory/hardware/objects/{ref}", operationID: "setHWInvObject", serve: (*Handler).serveW1RSetHWInvObject},
		{method: http.MethodDelete, path: "/v1/inventory/hardware/objects/{ref}", operationID: "delHWInvObject", serve: (*Handler).serveW1RDelHWInvObject},
		{method: http.MethodPost, path: "/v1/inventory/hardware/objects/{ref}/write-off", operationID: "setWriteOffFlag", serve: (*Handler).serveW1RSetHWInvWriteOffFlag},
		{method: http.MethodPatch, path: "/v1/inventory/hardware/rules", operationID: "setProcessingRules", serve: (*Handler).serveW1RSetHWInvProcessingRules},
		{method: http.MethodPost, path: "/v1/inventory/hardware/export/cancel", operationID: "exportHWInvStorageCancel", serve: (*Handler).serveW1RExportHWInvStorageCancel},
		{method: http.MethodPost, path: "/v1/inventory/hardware/import", operationID: "importHWInvStorage2", serve: (*Handler).serveW1RImportHWInvStorage},
		{method: http.MethodPost, path: "/v1/inventory/hardware/import/cancel", operationID: "importHWInvStorageCancel", serve: (*Handler).serveW1RImportHWInvStorageCancel},
		{method: http.MethodPost, path: "/v1/inventory/hardware/objects/delete-many", operationID: "delHWInvObject2", serve: (*Handler).serveW1RDelHWInvObject2},
		{method: http.MethodPost, path: "/v1/inventory/hardware/objects/{ref}/corp", operationID: "setCorpFlag2", serve: (*Handler).serveW1RSetHWInvCorpFlag2},
		{method: http.MethodPost, path: "/v1/inventory/hardware/objects/{ref}/write-off2", operationID: "setWriteOffFlag2", serve: (*Handler).serveW1RSetHWInvWriteOffFlag2},
		{method: http.MethodPost, path: "/v1/inventory/hardware/columns", operationID: "addDynColumn", serve: (*Handler).serveW1RAddHWInvDynColumn},
		{method: http.MethodDelete, path: "/v1/inventory/hardware/columns/{ref}", operationID: "delDynColumn", serve: (*Handler).serveW1RDelHWInvDynColumn},
		{method: http.MethodPatch, path: "/v1/inventory/observed-apps", operationID: "setObservedApps", serve: (*Handler).serveW1RSetObservedApps},
		{method: http.MethodPost, path: "/v1/inventory/uninstalled-apps/delete", operationID: "deleteUninstalledApps", serve: (*Handler).serveW1RDeleteUninstalledApps},
	}
}

func (h *Handler) serveW1RGroupIdSuper(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GroupIdSuper(ctx)
	})
}

func (h *Handler) serveW1RGetGroupInfoNative(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/info", r.URL.Path)
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = gref
	var body struct {
		GroupID int `json:"group_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetGroupInfoNative(ctx, body.GroupID)
	})
}

func (h *Handler) serveW1RGetSubgroups(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/subgroups", r.URL.Path)
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = gref
	var body struct {
		GroupID int `json:"group_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetSubgroups(ctx, body.GroupID)
	})
}

func (h *Handler) serveW1RGetGroupIdByName(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Name string `json:"name"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "getGroupId", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Groups().GetGroupIdByName(ctx, body.Name)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RMoveHostsFromGroupToGroup(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "moveHostsFromGroupToGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().MoveHostsFromGroupToGroup(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RResolveAndMoveToGroup(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "resolveAndMoveToGroup", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().ResolveAndMoveToGroup(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RGetDomains(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetDomains(ctx)
	})
}

func (h *Handler) serveW1RGetDomainHosts(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Domain string `json:"domain"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetDomainHosts(ctx, body.Domain)
	})
}

func (h *Handler) serveW1RAddDomain(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Domain     string `json:"domain"`
		DomainType int    `json:"domain_type"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addDomain", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().AddDomain(ctx, body.Domain, body.DomainType); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW1RDelDomain(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Domain string `json:"domain"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "delDomain", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().DelDomain(ctx, body.Domain); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RRestartNetworkScanning(w *responseWriter, r *http.Request, requestID string) {
	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "restartNetworkScanning", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().RestartNetworkScanning(ctx); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RAddHost(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "addHost", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Groups().AddHost(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RUpdateHostsMultiple(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateHostsMultiple", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().UpdateHostsMultiple(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RRemoveHost(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/devices/{ref}/host", r.URL.Path)
	ref, ok := h.client.VerifyDeviceRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = ref
	var body struct {
		HostName string `json:"host_name"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "removeHost", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().RemoveHost(ctx, body.HostName); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RFindHostsAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "findHostsAsync", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Groups().FindHostsAsync(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RFindHostsAsyncCancel(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "findHostsAsyncCancel", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().FindHostsAsyncCancel(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RZeroVirusCountForGroup(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/zero-virus-count", r.URL.Path)
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = gref
	var body struct {
		GroupID int `json:"group_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "zeroVirusCountForGroup", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Groups().ZeroVirusCountForGroup(ctx, body.GroupID)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RZeroVirusCountForHosts(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		HostNames []string `json:"host_names"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "zeroVirusCountForHosts", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Groups().ZeroVirusCountForHosts(ctx, body.HostNames)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RAddHostsForSync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addHostsForSync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().AddHostsForSync(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW1RAddGroupHostsForSync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/sync-hosts", r.URL.Path)
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = gref
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addGroupHostsForSync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().AddGroupHostsForSync(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW1RGetHostProductsParams(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/devices/{ref}/products", r.URL.Path)
	ref, ok := h.client.VerifyDeviceRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = ref
	var body struct {
		HostName string `json:"host_name"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetHostProductsParams(ctx, body.HostName)
	})
}

func (h *Handler) serveW1RHostGroupSSRead(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/settings", r.URL.Path)
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = gref
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().HostGroupSSRead(ctx, body.Params)
	})
}

func (h *Handler) serveW1RHostGroupSSWrite(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/settings", r.URL.Path)
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = gref
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "groupSettingsWrite", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().HostGroupSSWrite(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RHostGroupSSCreateSection(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/settings/sections", r.URL.Path)
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = gref
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "groupSettingsCreateSection", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().HostGroupSSCreateSection(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW1RHostGroupSSDeleteSection(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/settings/sections", r.URL.Path)
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = gref
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "groupSettingsDeleteSection", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().HostGroupSSDeleteSection(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RHostGroupSSGetNames(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/settings/names", r.URL.Path)
	gref, ok := h.client.VerifyGroupRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = gref
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().HostGroupSSGetNames(ctx, body.Params)
	})
}

func (h *Handler) serveW1RGetRunTimeInfo(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "getRunTimeInfo", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Groups().GetRunTimeInfo(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RGetStaticInfo(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetStaticInfo(ctx)
	})
}

func (h *Handler) serveW1RSetNextMode(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setNextMode", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().SetNextMode(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RGetHostfixesForProductOnHost(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/devices/{ref}/hostfixes/product", r.URL.Path)
	ref, ok := h.client.VerifyDeviceRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = ref
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetHostfixesForProductOnHost(ctx, body.Params)
	})
}

func (h *Handler) serveW1RGetAllHostfixes(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetAllHostfixes(ctx)
	})
}

func (h *Handler) serveW1RFindUsersParams(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "findUsers", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Groups().FindUsersParams(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RSetLocInfo(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/devices/{ref}/loc-info", r.URL.Path)
	ref, ok := h.client.VerifyDeviceRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = ref
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setLocInfo", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().SetLocInfo(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RGetHostTasks(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/devices/{ref}/host-tasks", r.URL.Path)
	ref, ok := h.client.VerifyDeviceRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = ref
	var body struct {
		HostName string `json:"host_name"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetHostTasks(ctx, body.HostName)
	})
}

func (h *Handler) serveW1RGetComponentsForProductOnHost(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/devices/{ref}/components", r.URL.Path)
	ref, ok := h.client.VerifyDeviceRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = ref
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetComponentsForProductOnHost(ctx, body.Params)
	})
}

func (h *Handler) serveW1RGetInstanceStatistics(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveW1RAddHWInvObject(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "addHWInvObject", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Inventory().AddHWInvObject(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RSetHWInvObject(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/objects/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setHWInvObject", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetHWInvObject(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RDelHWInvObject(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/objects/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		ObjID int `json:"obj_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "delHWInvObject", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().DelHWInvObject(ctx, body.ObjID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RSetHWInvWriteOffFlag(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/objects/{ref}/write-off", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		ObjID int  `json:"obj_id"`
		Flag  bool `json:"flag"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setWriteOffFlag", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetHWInvWriteOffFlag(ctx, body.ObjID, body.Flag); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RSetHWInvProcessingRules(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setProcessingRules", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetHWInvProcessingRules(ctx, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RImportHWInvStorage(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "importHWInvStorage2", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Inventory().ImportHWInvStorage(ctx, body.Params)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RImportHWInvStorageCancel(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "importHWInvStorageCancel", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().ImportHWInvStorageCancel(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RDelHWInvObject2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ObjIDs []int `json:"obj_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "delHWInvObject2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().DelHWInvObject2(ctx, body.ObjIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RSetHWInvCorpFlag2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/objects/{ref}/corp", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		ObjID int  `json:"obj_id"`
		Flag  bool `json:"flag"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setCorpFlag2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetHWInvCorpFlag2(ctx, body.ObjID, body.Flag); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RSetHWInvWriteOffFlag2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/objects/{ref}/write-off2", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		ObjID int  `json:"obj_id"`
		Flag  bool `json:"flag"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setWriteOffFlag2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetHWInvWriteOffFlag2(ctx, body.ObjID, body.Flag); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RAddHWInvDynColumn(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Name string `json:"name"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addDynColumn", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().AddHWInvDynColumn(ctx, body.Name); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveW1RDelHWInvDynColumn(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/inventory/hardware/columns/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindHWInvObj)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	_ = refID
	var body struct {
		ColumnID string `json:"column_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "delDynColumn", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().DelHWInvDynColumn(ctx, body.ColumnID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RSetObservedApps(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Apps []string `json:"apps"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setObservedApps", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().SetObservedApps(ctx, body.Apps); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RDeleteUninstalledApps(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Apps []string `json:"apps"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "deleteUninstalledApps", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().DeleteUninstalledApps(ctx, body.Apps); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveW1RGetChildComputer(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/ad/ous/{ref}/computer", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindAdOU)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Rules().GetAdChildComputer(ctx, id)
	})
}

func (h *Handler) serveW1RExportHWInvStorageCancel(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		AsyncID string `json:"async_id"`
	}
	h.serveWriteBody(w, r, requestID, "exportHWInvStorageCancel", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Inventory().ExportHWInvStorageCancel(ctx, body.AsyncID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"cancelled": true}, http.StatusOK, nil
	})
}
