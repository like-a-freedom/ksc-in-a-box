package httpapi

import (
	"context"
	"net/http"
	"strings"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveGroupIdSuper(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GroupIdSuper(ctx)
	})
}

func (h *Handler) serveGetGroupInfoNative(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/info", r.URL.Path)
	gid, ok := h.client.ResolveGroupID(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		GroupID int `json:"group_id"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.GroupID == 0 {
		body.GroupID = int(gid)
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetGroupInfoNative(ctx, body.GroupID)
	})
}

func (h *Handler) serveGetGroupIdByName(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveMoveHostsFromGroupToGroup(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveResolveAndMoveToGroup(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetDomains(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetDomains(ctx)
	})
}

func (h *Handler) serveGetDomainHosts(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Domain string `json:"domain"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetDomainHosts(ctx, body.Domain)
	})
}

func (h *Handler) serveAddDomain(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveDelDomain(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveAddHost(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveUpdateHostsMultiple(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveRemoveHost(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveFindHostsAsync(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveFindHostsAsyncGetAccessor(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveWriteBody(w, r, requestID, "findHostsAsyncGetAccessor", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		accessor, err := h.client.Groups().FindHostsAsyncGetAccessor(ctx, body.RequestID)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"accessor": accessor}, http.StatusOK, nil
	})
}

func (h *Handler) serveFindHostsAsyncCancel(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveZeroVirusCountForGroup(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveZeroVirusCountForHosts(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveAddHostsForSync(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveAddGroupHostsForSync(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetHostProductsParams(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/devices/{ref}/products", r.URL.Path)
	hostID, ok := h.client.ResolveDeviceID(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		HostName string `json:"host_name"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.HostName == "" {
		body.HostName = hostID
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetHostProductsParams(ctx, body.HostName)
	})
}

func (h *Handler) serveHostGroupSSRead(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/settings", r.URL.Path)
	gid, ok := h.client.ResolveGroupID(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.Params == nil {
		body.Params = map[string]any{}
	}
	if _, exists := body.Params["group_id"]; !exists {
		body.Params["group_id"] = int(gid)
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().HostGroupSSRead(ctx, body.Params)
	})
}

func (h *Handler) serveHostGroupSSWrite(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveHostGroupSSCreateSection(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveHostGroupSSDeleteSection(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveHostGroupSSGetNames(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/settings/names", r.URL.Path)
	gid, ok := h.client.ResolveGroupID(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.Params == nil {
		body.Params = map[string]any{}
	}
	if _, exists := body.Params["group_id"]; !exists {
		body.Params["group_id"] = int(gid)
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().HostGroupSSGetNames(ctx, body.Params)
	})
}

func (h *Handler) serveGetHostfixesForProductOnHost(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/devices/{ref}/hostfixes/product", r.URL.Path)
	hostID, ok := h.client.ResolveDeviceID(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.Params == nil {
		body.Params = map[string]any{}
	}
	if _, exists := body.Params["host_name"]; !exists {
		body.Params["host_name"] = hostID
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetHostfixesForProductOnHost(ctx, body.Params)
	})
}

func (h *Handler) serveGetAllHostfixes(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetAllHostfixes(ctx)
	})
}

func (h *Handler) serveFindUsersParams(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetHostTasks(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/devices/{ref}/host-tasks", r.URL.Path)
	hostID, ok := h.client.ResolveDeviceID(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		HostName string `json:"host_name"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.HostName == "" {
		body.HostName = hostID
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetHostTasks(ctx, body.HostName)
	})
}

func (h *Handler) serveGetComponentsForProductOnHost(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/devices/{ref}/components", r.URL.Path)
	hostID, ok := h.client.ResolveDeviceID(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		Params map[string]any `json:"params"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.Params == nil {
		body.Params = map[string]any{}
	}
	if _, exists := body.Params["host_name"]; !exists {
		body.Params["host_name"] = hostID
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetComponentsForProductOnHost(ctx, body.Params)
	})
}

// --- Host tasks ---
// Host task addressing: {ref} carries "<serverObjID>/<taskID>" (URL-escaped slash
// avoided by using "~" separator in path: serverObjID~taskID).

func parseHostTaskRef(raw string) (string, string, bool) {
	srv, task, ok := strings.Cut(raw, "~")
	if !ok || srv == "" || task == "" {
		return "", "", false
	}
	return srv, task, true
}

func groupsDevicesRoutes() []route {
	return []route{
		{method: http.MethodGet, path: "/v1/ad/ous/{ref}/computer", operationID: "getChildComputer", serve: (*Handler).serveGetChildComputer},
		{method: http.MethodGet, path: "/v1/groups/super-id", operationID: "groupIdSuper", serve: (*Handler).serveGroupIdSuper},
		{method: http.MethodGet, path: "/v1/groups/{ref}/info", operationID: "getGroupInfo", acceptsQuery: true, serve: (*Handler).serveGetGroupInfoNative},
		{method: http.MethodGet, path: "/v1/groups/{ref}/subgroups", operationID: "getSubgroups", acceptsQuery: true, serve: (*Handler).serveGetSubgroups},
		{method: http.MethodPost, path: "/v1/groups/resolve", operationID: "getGroupId", serve: (*Handler).serveGetGroupIdByName},
		{method: http.MethodPost, path: "/v1/groups/move-hosts", operationID: "moveHostsFromGroupToGroup", serve: (*Handler).serveMoveHostsFromGroupToGroup},
		{method: http.MethodPost, path: "/v1/groups/resolve-move", operationID: "resolveAndMoveToGroup", serve: (*Handler).serveResolveAndMoveToGroup},
		{method: http.MethodGet, path: "/v1/groups/domains", operationID: "getDomains", serve: (*Handler).serveGetDomains},
		{method: http.MethodGet, path: "/v1/groups/domain-hosts", operationID: "getDomainHosts", acceptsQuery: true, serve: (*Handler).serveGetDomainHosts},
		{method: http.MethodPost, path: "/v1/groups/domains", operationID: "addDomain", serve: (*Handler).serveAddDomain},
		{method: http.MethodDelete, path: "/v1/groups/domains", operationID: "delDomain", serve: (*Handler).serveDelDomain},
		{method: http.MethodPost, path: "/v1/groups/restart-scanning", operationID: "restartNetworkScanning", serve: (*Handler).serveRestartNetworkScanning},
		{method: http.MethodPost, path: "/v1/devices", operationID: "addHost", serve: (*Handler).serveAddHost},
		{method: http.MethodPatch, path: "/v1/devices/multiple", operationID: "updateHostsMultiple", serve: (*Handler).serveUpdateHostsMultiple},
		{method: http.MethodDelete, path: "/v1/devices/{ref}/host", operationID: "removeHost", serve: (*Handler).serveRemoveHost},
		{method: http.MethodPost, path: "/v1/devices/search-async", operationID: "findHostsAsync", serve: (*Handler).serveFindHostsAsync},
		{method: http.MethodPost, path: "/v1/devices/search-async/cancel", operationID: "findHostsAsyncCancel", serve: (*Handler).serveFindHostsAsyncCancel},
		{method: http.MethodPost, path: "/v1/devices/search-async/accessor", operationID: "findHostsAsyncGetAccessor", serve: (*Handler).serveFindHostsAsyncGetAccessor},
		{method: http.MethodPost, path: "/v1/groups/{ref}/zero-virus-count", operationID: "zeroVirusCountForGroup", serve: (*Handler).serveZeroVirusCountForGroup},
		{method: http.MethodPost, path: "/v1/devices/zero-virus-count", operationID: "zeroVirusCountForHosts", serve: (*Handler).serveZeroVirusCountForHosts},
		{method: http.MethodPost, path: "/v1/devices/sync", operationID: "addHostsForSync", serve: (*Handler).serveAddHostsForSync},
		{method: http.MethodPost, path: "/v1/groups/{ref}/sync-hosts", operationID: "addGroupHostsForSync", serve: (*Handler).serveAddGroupHostsForSync},
		{method: http.MethodGet, path: "/v1/devices/{ref}/products", operationID: "getHostProducts", acceptsQuery: true, serve: (*Handler).serveGetHostProductsParams},
		{method: http.MethodGet, path: "/v1/groups/{ref}/settings", operationID: "groupSettingsRead", acceptsQuery: true, serve: (*Handler).serveHostGroupSSRead},
		{method: http.MethodPatch, path: "/v1/groups/{ref}/settings", operationID: "groupSettingsWrite", serve: (*Handler).serveHostGroupSSWrite},
		{method: http.MethodPost, path: "/v1/groups/{ref}/settings/sections", operationID: "groupSettingsCreateSection", serve: (*Handler).serveHostGroupSSCreateSection},
		{method: http.MethodDelete, path: "/v1/groups/{ref}/settings/sections", operationID: "groupSettingsDeleteSection", serve: (*Handler).serveHostGroupSSDeleteSection},
		{method: http.MethodGet, path: "/v1/groups/{ref}/settings/names", operationID: "groupSettingsGetNames", acceptsQuery: true, serve: (*Handler).serveHostGroupSSGetNames},
		{method: http.MethodPost, path: "/v1/devices/runtime-info", operationID: "getRunTimeInfo", serve: (*Handler).serveGetRunTimeInfo},
		{method: http.MethodGet, path: "/v1/server/static-info", operationID: "getStaticInfo", serve: (*Handler).serveGetStaticInfo},
		{method: http.MethodPost, path: "/v1/devices/next-mode", operationID: "setNextMode", serve: (*Handler).serveSetNextMode},
		{method: http.MethodGet, path: "/v1/devices/{ref}/hostfixes/product", operationID: "getHostfixesForProductOnHost", acceptsQuery: true, serve: (*Handler).serveGetHostfixesForProductOnHost},
		{method: http.MethodGet, path: "/v1/devices/hostfixes", operationID: "getAllHostfixes", serve: (*Handler).serveGetAllHostfixes},
		{method: http.MethodPost, path: "/v1/groups/users/find", operationID: "findUsers", serve: (*Handler).serveFindUsersParams},
		{method: http.MethodPatch, path: "/v1/devices/{ref}/loc-info", operationID: "setLocInfo", serve: (*Handler).serveSetLocInfo},
		{method: http.MethodGet, path: "/v1/devices/{ref}/host-tasks", operationID: "getHostTasks", acceptsQuery: true, serve: (*Handler).serveGetHostTasks},
		{method: http.MethodGet, path: "/v1/devices/{ref}/components", operationID: "getComponentsForProductOnHost", acceptsQuery: true, serve: (*Handler).serveGetComponentsForProductOnHost},
		{method: http.MethodPost, path: "/v1/devices/instance-stats", operationID: "getInstanceStatistics", serve: (*Handler).serveGetInstanceStatistics},
		{method: http.MethodPost, path: "/v1/inventory/hardware/objects", operationID: "addHWInvObject", serve: (*Handler).serveAddHWInvObject},
		{method: http.MethodPatch, path: "/v1/inventory/hardware/objects/{ref}", operationID: "setHWInvObject", serve: (*Handler).serveSetHWInvObject},
		{method: http.MethodDelete, path: "/v1/inventory/hardware/objects/{ref}", operationID: "delHWInvObject", serve: (*Handler).serveDelHWInvObject},
		{method: http.MethodPost, path: "/v1/inventory/hardware/objects/{ref}/write-off", operationID: "setWriteOffFlag", serve: (*Handler).serveSetHWInvWriteOffFlag},
		{method: http.MethodPatch, path: "/v1/inventory/hardware/rules", operationID: "setProcessingRules", serve: (*Handler).serveSetHWInvProcessingRules},
		{method: http.MethodPost, path: "/v1/tags/list-tags", operationID: "getTags", serve: (*Handler).serveGetTags},
		{method: http.MethodPatch, path: "/v1/tags/list-tags", operationID: "setTags", serve: (*Handler).serveSetTags},
		{method: http.MethodPatch, path: "/v1/tags/list-tags/preview", operationID: "previewSetTags", serve: (*Handler).serveSetTagsPreview},
		{method: http.MethodPost, path: "/v1/inventory/hardware/export", operationID: "exportHWInvStorage2", serve: (*Handler).serveExportHWInvStorage2},
		{method: http.MethodPost, path: "/v1/inventory/hardware/export/data", operationID: "exportHWInvStorageGetData", serve: (*Handler).serveExportHWInvStorageGetData},
		{method: http.MethodPost, path: "/v1/inventory/hardware/export/cancel", operationID: "exportHWInvStorageCancel", serve: (*Handler).serveExportHWInvStorageCancel},
		{method: http.MethodPost, path: "/v1/inventory/hardware/import", operationID: "importHWInvStorage2", serve: (*Handler).serveImportHWInvStorage},
		{method: http.MethodPost, path: "/v1/inventory/hardware/import/cancel", operationID: "importHWInvStorageCancel", serve: (*Handler).serveImportHWInvStorageCancel},
		{method: http.MethodPost, path: "/v1/inventory/hardware/objects/delete-many", operationID: "delHWInvObject2", serve: (*Handler).serveDelHWInvObject2},
		{method: http.MethodPost, path: "/v1/inventory/hardware/objects/{ref}/corp", operationID: "setCorpFlag2", serve: (*Handler).serveSetHWInvCorpFlag2},
		{method: http.MethodPost, path: "/v1/inventory/hardware/objects/{ref}/write-off2", operationID: "setWriteOffFlag2", serve: (*Handler).serveSetHWInvWriteOffFlag2},
		{method: http.MethodPost, path: "/v1/inventory/hardware/columns", operationID: "addDynColumn", serve: (*Handler).serveAddHWInvDynColumn},
		{method: http.MethodDelete, path: "/v1/inventory/hardware/columns/{ref}", operationID: "delDynColumn", serve: (*Handler).serveDelHWInvDynColumn},
		{method: http.MethodPatch, path: "/v1/inventory/observed-apps", operationID: "setObservedApps", serve: (*Handler).serveSetObservedApps},
		{method: http.MethodPost, path: "/v1/inventory/uninstalled-apps/delete", operationID: "deleteUninstalledApps", serve: (*Handler).serveDeleteUninstalledApps},
	}
}

func (h *Handler) serveGetSubgroups(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/groups/{ref}/subgroups", r.URL.Path)
	gid, ok := h.client.ResolveGroupID(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		GroupID int `json:"group_id"`
	}
	if !h.decodeReadInput(w, r, requestID, &body) {
		return
	}
	if body.GroupID == 0 {
		body.GroupID = int(gid)
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetSubgroups(ctx, body.GroupID)
	})
}

func (h *Handler) serveGetRunTimeInfo(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetStaticInfo(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GetStaticInfo(ctx)
	})
}

func (h *Handler) serveSetNextMode(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveSetLocInfo(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveRestartNetworkScanning(w *responseWriter, r *http.Request, requestID string) {
	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "restartNetworkScanning", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Groups().RestartNetworkScanning(ctx); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}
