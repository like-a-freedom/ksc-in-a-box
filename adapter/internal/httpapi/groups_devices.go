package httpapi

import (
	"context"
	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"net/http"
	"strings"
)

func (h *Handler) serveGroupIdSuper(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Groups().GroupIdSuper(ctx)
	})
}

func (h *Handler) serveGetGroupInfoNative(w *responseWriter, r *http.Request, requestID string) {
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
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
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

func (h *Handler) serveHostGroupSSRead(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetHostfixesForProductOnHost(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetComponentsForProductOnHost(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveTaskGroup(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByStrRef(w, r, requestID, "/v1/tasks/{ref}/group", adapter.RefKindTask, func(ctx context.Context, id string) (any, error) {
		gid, err := h.client.Tasks().GroupID(ctx, id)
		if err != nil {
			return nil, err
		}
		return map[string]any{"group_id": gid}, nil
	})
}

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

func (h *Handler) serveTaskAddHost(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/tasks/{ref}/hosts/add", r.URL.Path)
	id, ok := h.client.VerifyResourceRef(raw, adapter.RefKindTask)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body addHostBody
	h.serveWriteBody(w, r, requestID, "addHostToTask", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Tasks().AddHost(ctx, id, body.HostName); err != nil {
			return nil, 0, err
		}
		return map[string]any{"added": true, "host_name": body.HostName}, http.StatusOK, nil
	})
}

func (h *Handler) serveDeviceTasksList(w *responseWriter, r *http.Request, requestID string) {
	raw, ok := pathRef("/v1/devices/{ref}/tasks", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	ref, ok := h.client.VerifyDeviceRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Tasks().ListForDevice(ctx, ref)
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

func (h *Handler) serveHostTaskDataGet(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/host-tasks/{ref}/data", r.URL.Path)
	srv, task, ok := parseHostTaskRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Tasks().GetHostTaskData(ctx, srv, task)
	})
}

func (h *Handler) serveHostTaskCreate(w *responseWriter, r *http.Request, requestID string) {
	var body hostTaskCreateBody
	h.serveWriteBody(w, r, requestID, "createHostTask", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		id, err := h.client.Tasks().CreateHostTask(ctx, body.ServerObjID, body.Data)
		if err != nil {
			return nil, 0, err
		}
		return map[string]any{"id": id, "ref": body.ServerObjID + "~" + id}, http.StatusCreated, nil
	})
}

func (h *Handler) serveHostTaskUpdate(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/host-tasks/{ref}", r.URL.Path)
	srv, task, ok := parseHostTaskRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body taskDataBody
	h.serveWriteBody(w, r, requestID, "updateHostTask", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Tasks().UpdateHostTask(ctx, srv, task, body.Data); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveHostTaskDelete(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/host-tasks/{ref}", r.URL.Path)
	srv, task, ok := parseHostTaskRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveWriteBody(w, r, requestID, "deleteHostTask", func() bool { return true }, func(ctx context.Context) (any, int, error) {
		if err := h.client.Tasks().DeleteHostTask(ctx, srv, task); err != nil {
			return nil, 0, err
		}
		return map[string]any{"deleted": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveHostTaskSetStartEvent(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/host-tasks/{ref}/start-event", r.URL.Path)
	srv, task, ok := parseHostTaskRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body taskDataBody
	h.serveWriteBody(w, r, requestID, "setHostTaskStartEvent", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Tasks().SetHostTaskStartEvent(ctx, srv, task, body.Data); err != nil {
			return nil, 0, err
		}
		return map[string]any{"updated": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveHostTaskGetStartEvent(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/host-tasks/{ref}/start-event", r.URL.Path)
	srv, task, ok := parseHostTaskRef(raw)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Tasks().GetHostTaskStartEvent(ctx, srv, task)
	})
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

func (h *Handler) serveGetUserAgreements(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetUserAgreements(ctx)
	})
}

func (h *Handler) serveGetUpdateAgentsDisplayInfoForHost(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		HostID string `json:"host_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetUpdateAgentsDisplayInfoForHost(ctx, body.HostID)
	})
}

func (h *Handler) serveAcquireKeysForProductOnHost(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		HostName string `json:"host_name"`
		Product  string `json:"product"`
		Version  string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().AcquireKeysForProductOnHost(ctx, body.HostName, body.Product, body.Version)
	})
}

func (h *Handler) serveAcquireKeysForProductOnHost2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		HostName string `json:"host_name"`
		Product  string `json:"product"`
		Version  string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().AcquireKeysForProductOnHost2(ctx, body.HostName, body.Product, body.Version)
	})
}

func (h *Handler) serveGetKeyDataForHost(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Serial   string `json:"serial"`
		HostName string `json:"host_name"`
		Product  string `json:"product"`
		Version  string `json:"version"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Licensing().GetKeyDataForHost(ctx, body.Serial, body.HostName, body.Product, body.Version)
	})
}

func (h *Handler) serveAcquireKeyHosts(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		InData     map[string]any `json:"in_data"`
		Fields     []string       `json:"fields"`
		Order      []string       `json:"order"`
		Options    map[string]any `json:"options"`
		TimeoutSec int            `json:"timeout_sec"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "acquireKeyHosts", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().AcquireKeyHosts(ctx, body.InData, body.Fields, body.Order, body.Options, body.TimeoutSec)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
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
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().AccessCheckToAdmGroup(ctx, body.GroupID, body.AccessMask, body.FuncArea, body.Product, body.Version)
	})
}

func (h *Handler) serveAddUser(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		User adapter.UserCredentials `json:"user"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().AddUser(ctx, body.User)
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
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Access().LoadPerUserData2(ctx, refID, body.BinUserID, body.VserverID)
	})
}

func (h *Handler) serveAddSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveUpdateSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveAddUserIntoSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveDeleteUserFromSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveDeleteTrusteeFromSecurityGroup(w *responseWriter, r *http.Request, requestID string) {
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
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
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

func (h *Handler) serveGetGroupSyncInfo(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetGroupSyncHostsInfo(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetGroupSyncDeliveryTime(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveRemoteWebHostsList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().RemoteWebServerHosts(ctx)
	})
}

func (h *Handler) serveMobileDevicesList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().Devices(ctx)
	})
}

func (h *Handler) serveMobileDeviceDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/mobile/devices/{ref}", "deleteMobileDevice", adapter.RefKindMobileDevice, func(ctx context.Context, id int) error {
		return h.client.Mobile().DeleteDevice(ctx, id)
	})
}

func (h *Handler) serveAdfsSsoCreateNonceAndStateForUserSessionGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().AdfsSsoCreateNonceAndStateForUserSessionGeneric(ctx, body)
	})
}

func (h *Handler) serveEntraIdSsoCreateNonceAndStateForUserSessionGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().EntraIdSsoCreateNonceAndStateForUserSessionGeneric(ctx, body)
	})
}

func (h *Handler) serveIWebSrvRemoteSettingsIsHostWebServerGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().IWebSrvRemoteSettingsIsHostWebServerGeneric(ctx, body)
	})
}

func (h *Handler) serveIWebSrvRemoteSettingsSetRemoteWebServerHostsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setRemoteWebServerHosts", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().IWebSrvRemoteSettingsSetRemoteWebServerHostsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesUpdateDeviceGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateMobileDevice", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesUpdateDeviceGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesGetDeviceGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetDeviceGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetLatestDeviceActivityDateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetLatestDeviceActivityDateGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGlueDevicesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "glueDevices", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesGlueDevicesGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesCreateEnrollmentPackageGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesCreateEnrollmentPackageGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackagesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackagesGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackagesExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackagesExGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackageGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackageGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackageExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackageExGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesDeleteEnrollmentPackageGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "deleteEnrollmentPackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesDeleteEnrollmentPackageGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackageFileInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackageFileInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetEnrollmentPackageFileDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetEnrollmentPackageFileDataGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesPostCommandGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "postCommand", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesPostCommandGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesPostCommand2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "postCommand2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesPostCommand2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesRecallCommandGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "recallCommand", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Mobile().UserDevicesRecallCommandGeneric(ctx, body)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesGetCommandsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetCommandsGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetCommandsAllGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetCommandsAllGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesDeleteCommandGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesDeleteCommandGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetDecipheredCommandListGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetDecipheredCommandListGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGenerateQRCodeGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGenerateQRCodeGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetJournalRecordsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetJournalRecordsGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetSyncInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetSyncInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetMobileAgentSettingStorageDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetMobileAgentSettingStorageDataGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesCreateEnrollmentPackage2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesCreateEnrollmentPackage2Generic(ctx, body)
	})
}

func (h *Handler) serveUserDevicesCreateEnrollmentPackage2ExGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesCreateEnrollmentPackage2ExGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesCreateEnrollmentPackagesGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesCreateEnrollmentPackagesGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesCreateEnrollmentPackagesMultiGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesCreateEnrollmentPackagesMultiGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetDevicesExtraDataGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetDevicesExtraDataGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesSetSafeBrowserAutoinstallFlagGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setSafeBrowserAutoinstallFlag", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesSetSafeBrowserAutoinstallFlagGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesSspLoginAllowedGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "sspLoginAllowed", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesSspLoginAllowedGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesGenerateQRCodeMultiGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGenerateQRCodeMultiGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetJournalRecords2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetJournalRecords2Generic(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetJournalCommandResultGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetJournalCommandResultGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesSaveEulaAndAcceptGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "saveEulaAndAccept", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().UserDevicesSaveEulaAndAcceptGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUserDevicesIsEulaAcceptedGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesIsEulaAcceptedGeneric(ctx, body)
	})
}

func (h *Handler) serveUserDevicesGetHostsUmdmInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UserDevicesGetHostsUmdmInfoGeneric(ctx, body)
	})
}

func groupsDevicesRoutes() []route {
	return []route{
		{method: http.MethodGet, path: "/v1/ad/ous/{ref}/computer", operationID: "getChildComputer", serve: (*Handler).serveGetChildComputer},
		{method: http.MethodGet, path: "/v1/groups/super-id", operationID: "groupIdSuper", serve: (*Handler).serveGroupIdSuper},
		{method: http.MethodGet, path: "/v1/groups/{ref}/info", operationID: "getGroupInfo", serve: (*Handler).serveGetGroupInfoNative},
		{method: http.MethodGet, path: "/v1/groups/{ref}/subgroups", operationID: "getSubgroups", serve: (*Handler).serveGetSubgroups},
		{method: http.MethodPost, path: "/v1/groups/resolve", operationID: "getGroupId", serve: (*Handler).serveGetGroupIdByName},
		{method: http.MethodPost, path: "/v1/groups/move-hosts", operationID: "moveHostsFromGroupToGroup", serve: (*Handler).serveMoveHostsFromGroupToGroup},
		{method: http.MethodPost, path: "/v1/groups/resolve-move", operationID: "resolveAndMoveToGroup", serve: (*Handler).serveResolveAndMoveToGroup},
		{method: http.MethodGet, path: "/v1/groups/domains", operationID: "getDomains", serve: (*Handler).serveGetDomains},
		{method: http.MethodGet, path: "/v1/groups/domain-hosts", operationID: "getDomainHosts", serve: (*Handler).serveGetDomainHosts},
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
		{method: http.MethodGet, path: "/v1/devices/{ref}/products", operationID: "getHostProducts", serve: (*Handler).serveGetHostProductsParams},
		{method: http.MethodGet, path: "/v1/groups/{ref}/settings", operationID: "groupSettingsRead", serve: (*Handler).serveHostGroupSSRead},
		{method: http.MethodPatch, path: "/v1/groups/{ref}/settings", operationID: "groupSettingsWrite", serve: (*Handler).serveHostGroupSSWrite},
		{method: http.MethodPost, path: "/v1/groups/{ref}/settings/sections", operationID: "groupSettingsCreateSection", serve: (*Handler).serveHostGroupSSCreateSection},
		{method: http.MethodDelete, path: "/v1/groups/{ref}/settings/sections", operationID: "groupSettingsDeleteSection", serve: (*Handler).serveHostGroupSSDeleteSection},
		{method: http.MethodGet, path: "/v1/groups/{ref}/settings/names", operationID: "groupSettingsGetNames", serve: (*Handler).serveHostGroupSSGetNames},
		{method: http.MethodPost, path: "/v1/devices/runtime-info", operationID: "getRunTimeInfo", serve: (*Handler).serveGetRunTimeInfo},
		{method: http.MethodGet, path: "/v1/server/static-info", operationID: "getStaticInfo", serve: (*Handler).serveGetStaticInfo},
		{method: http.MethodPost, path: "/v1/devices/next-mode", operationID: "setNextMode", serve: (*Handler).serveSetNextMode},
		{method: http.MethodGet, path: "/v1/devices/{ref}/hostfixes/product", operationID: "getHostfixesForProductOnHost", serve: (*Handler).serveGetHostfixesForProductOnHost},
		{method: http.MethodGet, path: "/v1/devices/hostfixes", operationID: "getAllHostfixes", serve: (*Handler).serveGetAllHostfixes},
		{method: http.MethodPost, path: "/v1/groups/users/find", operationID: "findUsers", serve: (*Handler).serveFindUsersParams},
		{method: http.MethodPatch, path: "/v1/devices/{ref}/loc-info", operationID: "setLocInfo", serve: (*Handler).serveSetLocInfo},
		{method: http.MethodGet, path: "/v1/devices/{ref}/host-tasks", operationID: "getHostTasks", serve: (*Handler).serveGetHostTasks},
		{method: http.MethodGet, path: "/v1/devices/{ref}/components", operationID: "getComponentsForProductOnHost", serve: (*Handler).serveGetComponentsForProductOnHost},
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

func (h *Handler) serveAdChildComputersList(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/ad/ous/{ref}/computers", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindAdOU)
	if !ok {
		if raw != "0" {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return
		}
		id = 0
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().ListAdChildComputers(ctx, id)
	})
}

func (h *Handler) serveGetSubgroups(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveDeleteUninstalledApps(w *responseWriter, r *http.Request, requestID string) {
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

func (h *Handler) serveGetChildComputer(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/ad/ous/{ref}/computer", r.URL.Path)
	id, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindAdOU)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Discovery().GetAdChildComputer(ctx, id)
	})
}

type addHostBody struct {
	HostName string `json:"host_name"`
}

type hostTaskCreateBody struct {
	ServerObjID string         `json:"server_obj_id"`
	Data        map[string]any `json:"data"`
}

type taskDataBody struct {
	Data map[string]any `json:"data"`
}
