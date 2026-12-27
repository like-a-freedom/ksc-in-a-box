package httpapi

import (
	"context"
	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"net/http"
	"strconv"
)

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

var (
	defaultRoleFields   = []string{"KLRAC_ROLE_ID", "KLRAC_ROLE_NAME", "KLRAC_ROLE_DESCRIPTION"}
	defaultServerFields = []string{"KLSRVH_SRV_ID", "KLSRVH_SRV_DN"}
)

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

func (h *Handler) serveIsPackagePublished(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/published", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().IsPackagePublished(ctx, int64(refID))
	})
}

func (h *Handler) servePublishStandalonePackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/publish-standalone", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Publish bool `json:"publish"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "publishStandalonePackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PublishStandalonePackage(ctx, body.Publish, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) servePublishStandalonePackageForRemoteWebSrv(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/publish-standalone/remote", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Publish      bool   `json:"publish"`
		WebSrvHostID string `json:"web_srv_host_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "publishStandalonePackageForRemoteWebSrv", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PublishStandalonePackageForRemoteWebSrv(ctx, body.Publish, int64(refID), body.WebSrvHostID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) servePrePublishMobilePackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/prepublish-mobile", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "prePublishMobilePackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PrePublishMobilePackage(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) servePrePublishMobilePackageForRemoteWebSrv(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/prepublish-mobile/remote", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		WebSrvHostID string `json:"web_srv_host_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "prePublishMobilePackageForRemoteWebSrv", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PrePublishMobilePackageForRemoteWebSrv(ctx, int64(refID), body.WebSrvHostID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) servePublishMobilePackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/publish-mobile", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "publishMobilePackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PublishMobilePackage(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUnpublishMobilePackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/publish-mobile", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "unpublishMobilePackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().UnpublishMobilePackage(ctx, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) servePublishStandaloneIosPackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/executables/{ref}/publish-ios", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Publish bool `json:"publish"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "publishStandaloneIosPackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PublishStandaloneIosPackage(ctx, body.Publish, int64(refID)); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveCancelRecordNewPackage(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelRecordNewPackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelRecordNewPackage(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveesolvePackageLcid(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/resolve-lcid", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Lcid int `json:"lcid"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "resolvePackageLcid", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ResolvePackageLcid(ctx, int64(refID), body.Lcid); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveecordVapmPackageAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		FileID  string         `json:"file_id"`
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordVapmPackageAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordVapmPackageAsync(ctx, body.FileID, body.Options)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveGetIntranetFolderForNewPackage(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ProductName    string `json:"product_name"`
		ProductVersion string `json:"product_version"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "getIntranetFolderForNewPackage", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().GetIntranetFolderForNewPackage(ctx, body.ProductName, body.ProductVersion)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveGetIntranetFolderForPackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/intranet-folder", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetIntranetFolderForPackage(ctx, int64(refID))
	})
}

func (h *Handler) serveecordNewPackage(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PkgName  string `json:"pkg_name"`
		FileID   string `json:"file_id"`
		Folder   string `json:"folder"`
		ProdName string `json:"prod_name"`
		ProdVer  string `json:"prod_ver"`
		DispName string `json:"disp_name"`
		DispVer  string `json:"disp_ver"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordNewPackage", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordNewPackage(ctx, body.PkgName, body.FileID, body.Folder, body.ProdName, body.ProdVer, body.DispName, body.DispVer)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveecordNewPackage2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PkgName  string `json:"pkg_name"`
		FileID   string `json:"file_id"`
		Folder   string `json:"folder"`
		ProdName string `json:"prod_name"`
		ProdVer  string `json:"prod_ver"`
		DispName string `json:"disp_name"`
		DispVer  string `json:"disp_ver"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordNewPackage2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordNewPackage2(ctx, body.PkgName, body.FileID, body.Folder, body.ProdName, body.ProdVer, body.DispName, body.DispVer)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveecordNewPackageAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PkgName  string `json:"pkg_name"`
		FileID   string `json:"file_id"`
		Folder   string `json:"folder"`
		ProdName string `json:"prod_name"`
		ProdVer  string `json:"prod_ver"`
		DispName string `json:"disp_name"`
		DispVer  string `json:"disp_ver"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordNewPackageAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordNewPackageAsync(ctx, body.PkgName, body.FileID, body.Folder, body.ProdName, body.ProdVer, body.DispName, body.DispVer)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveecordNewPackage3(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		FileID  string         `json:"file_id"`
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordNewPackage3", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordNewPackage3(ctx, body.FileID, body.Options)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveecordNewPackage3Async(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		FileID  string         `json:"file_id"`
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "recordNewPackage3Async", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RecordNewPackage3Async(ctx, body.FileID, body.Options)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveemovePackage2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/remove2", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "removePackage2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().RemovePackage2(ctx, int64(refID))
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveGetPackageLoginScript(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/login-script", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageLoginScript(ctx, int64(refID))
	})
}

func (h *Handler) serveGetPackageLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/license-key", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageLicenseKey(ctx, int64(refID))
	})
}

func (h *Handler) serveSetPackageLicenseKey(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/license-key", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		KeyFileName    string `json:"key_file_name"`
		Data           []byte `json:"data"`
		RemoveExisting bool   `json:"remove_existing"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setLicenseKey", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetPackageLicenseKey(ctx, int64(refID), body.KeyFileName, body.Data, body.RemoveExisting); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetPackageRebootOptions(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/reboot-options", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageRebootOptions(ctx, int64(refID))
	})
}

func (h *Handler) serveUpdateBasesInPackagesAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		PackageIDs []int64 `json:"package_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateBasesInPackagesAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().UpdateBasesInPackagesAsync(ctx, body.PackageIDs)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveCancelUpdateBasesInPackages(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelUpdateBasesInPackages", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelUpdateBasesInPackages(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetEulaText(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/eulas/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetEulaText(ctx, int64(refID))
	})
}

func (h *Handler) serveAcceptPackageEulas(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		EulaIDs []int64 `json:"eula_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "acceptEulas", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().AcceptPackageEulas(ctx, body.EulaIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetPackageInfoFromArchive(w *responseWriter, r *http.Request, requestID string) {
	_, _ = pathRef("/v1/packages/from-archive/{ref}", r.URL.Path)
	var body struct {
		FileID string `json:"file_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageInfoFromArchive(ctx, body.FileID)
	})
}

func (h *Handler) serveGetPackagePlugin(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/plugin", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackagePlugin(ctx, int64(refID))
	})
}

func (h *Handler) serveGetPackageInfo2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/info2", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageInfo2(ctx, int64(refID))
	})
}

func (h *Handler) serveenamePackage(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/rename", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body struct {
		NewName string `json:"new_name"`
	}
	h.serveWriteBody(w, r, requestID, "renamePackage", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().RenamePackage(ctx, int64(refID), body.NewName); err != nil {
			return nil, 0, err
		}
		return map[string]any{"renamed": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveenamePackagePreview(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/rename/preview", r.URL.Path)
	var body struct {
		NewName string `json:"new_name"`
	}
	h.serveWritePreview(w, r, requestID, "renamePackage", func() bool {
		return h.decodeStrictBody(w, r, requestID, &body)
	}, map[string]any{"ref": raw, "new_name": body.NewName})
}

func (h *Handler) serveGetPackageInfo3(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/info3", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetPackageInfo3(ctx, int64(refID))
	})
}

func (h *Handler) servePackageSSRead(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		StorageDescr string `json:"storage_descr"`
		Name         string `json:"name"`
		Version      string `json:"version"`
		Section      string `json:"section"`
		TimeoutMsec  int    `json:"timeout_msec"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().PackageSSRead(ctx, body.StorageDescr, body.Name, body.Version, body.Section, body.TimeoutMsec)
	})
}

func (h *Handler) servePackageSSWrite(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		StorageDescr string         `json:"storage_descr"`
		Name         string         `json:"name"`
		Version      string         `json:"version"`
		Section      string         `json:"section"`
		Data         map[string]any `json:"data"`
		TimeoutMsec  int            `json:"timeout_msec"`
		OpType       int            `json:"op_type"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "sS_Write", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PackageSSWrite(ctx, body.StorageDescr, body.Name, body.Version, body.Section, body.Data, body.TimeoutMsec, body.OpType); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) servePackageSSSectionOperation(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		StorageDescr string `json:"storage_descr"`
		Name         string `json:"name"`
		Version      string `json:"version"`
		Section      string `json:"section"`
		TimeoutMsec  int    `json:"timeout_msec"`
		OpType       int    `json:"op_type"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "sS_SectionOperation", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().PackageSSSectionOperation(ctx, body.StorageDescr, body.Name, body.Version, body.Section, body.TimeoutMsec, body.OpType); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) servePackageSSGetNames(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		StorageDescr string `json:"storage_descr"`
		Name         string `json:"name"`
		Version      string `json:"version"`
		TimeoutMsec  int    `json:"timeout_msec"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().PackageSSGetNames(ctx, body.StorageDescr, body.Name, body.Version, body.TimeoutMsec)
	})
}

func (h *Handler) serveDownloadDistributiveAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/distributives/{ref}/download-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		ExtendedSettings map[string]any `json:"extended_settings"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "downloadDistributiveAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().DownloadDistributiveAsync(ctx, refID, body.ExtendedSettings)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveCancelDownloadDistributive(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelDownloadDistributive", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelDownloadDistributive(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetDownloadDistributiveResult(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetDownloadDistributiveResult(ctx, body.RequestID)
	})
}

func (h *Handler) serveChangeCreatePackage(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		ToCreate    []int64        `json:"to_create"`
		NotToCreate []int64        `json:"not_to_create"`
		Params      map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "changeCreatePackage", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().ChangeCreatePackage(ctx, body.ToCreate, body.NotToCreate, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveGetEulasIDsForPatchPrerequisites(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/vapm/patches/{ref}/eula-ids", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		PatchGlobalID int64 `json:"patch_global_id"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetEulasIDsForPatchPrerequisites(ctx, body.PatchGlobalID, refID)
	})
}

func (h *Handler) serveGetEulasIDsForUpdates(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Updates []any `json:"updates"`
		Lcid    int   `json:"lcid"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetEulasIDsForUpdates(ctx, body.Updates, body.Lcid)
	})
}

func (h *Handler) serveGetVapmEulaParams(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/vapm/eulas/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetVapmEulaParams(ctx, int64(refID))
	})
}

func (h *Handler) serveGetVapmEulasInfo(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		EulaIDs []int64 `json:"eula_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "getEulasInfo", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().GetVapmEulasInfo(ctx, body.EulaIDs)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveAcceptVapmEulas(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		EulaIDs []int64 `json:"eula_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "acceptVapmEulas", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().AcceptVapmEulas(ctx, body.EulaIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveDeclineVapmEulas(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		EulaIDs []int64 `json:"eula_ids"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "declineEulas", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().DeclineVapmEulas(ctx, body.EulaIDs); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveSetPackagesToFixVulnerability(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		VulnUID  string         `json:"vuln_uid"`
		Packages []any          `json:"packages"`
		Params   map[string]any `json:"params"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setPackagesToFixVulnerability", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetPackagesToFixVulnerability(ctx, body.VulnUID, body.Packages, body.Params); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetEulasIDsForVulnerabilitiesPatches(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Vulns []any `json:"vulns"`
		Lcid  int   `json:"lcid"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetEulasIDsForVulnerabilitiesPatches(ctx, body.Vulns, body.Lcid)
	})
}

func (h *Handler) serveGetEulasIDsForVulnerabilitiesPatches2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Vulns  []any          `json:"vulns"`
		Lcid   int            `json:"lcid"`
		Params map[string]any `json:"params"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetEulasIDsForVulnerabilitiesPatches2(ctx, body.Vulns, body.Lcid, body.Params)
	})
}

func (h *Handler) serveMobileUnacceptedEulasList(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().UnacceptedEulaIDs(ctx)
	})
}

func (h *Handler) serveKsnInternalGetNKsnEulaGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().KsnInternalGetNKsnEulaGeneric(ctx, body)
	})
}

func (h *Handler) serveKsnInternalGetNKsnEulasGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().KsnInternalGetNKsnEulasGeneric(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlGeneratePackageAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlGeneratePackageAsync2Generic(ctx, body)
	})
}

func (h *Handler) serveMdmCertCtrlCancelGeneratePackage2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "cancelGeneratePackage2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Mobile().MdmCertCtrlCancelGeneratePackage2Generic(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveMdmCertCtrlGetPackagesByPackageProductGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Mobile().MdmCertCtrlGetPackagesByPackageProductGeneric(ctx, body)
	})
}

func deliveryAccessRoutes() []route {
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

func packageRoutes() []route {
	return []route{
		{method: http.MethodGet, path: "/v1/packages/{ref}/published", operationID: "isPackagePublished", serve: (*Handler).serveIsPackagePublished},
		{method: http.MethodPost, path: "/v1/packages/{ref}/publish-standalone", operationID: "publishStandalonePackage", serve: (*Handler).servePublishStandalonePackage},
		{method: http.MethodPost, path: "/v1/packages/{ref}/publish-standalone/remote", operationID: "publishStandalonePackageForRemoteWebSrv", serve: (*Handler).servePublishStandalonePackageForRemoteWebSrv},
		{method: http.MethodPost, path: "/v1/packages/{ref}/publish-mobile-manifest", operationID: "publishMobileManifest", serve: (*Handler).servePublishMobileManifest},
		{method: http.MethodPost, path: "/v1/packages/{ref}/prepublish-mobile", operationID: "prePublishMobilePackage", serve: (*Handler).servePrePublishMobilePackage},
		{method: http.MethodPost, path: "/v1/packages/{ref}/prepublish-mobile/remote", operationID: "prePublishMobilePackageForRemoteWebSrv", serve: (*Handler).servePrePublishMobilePackageForRemoteWebSrv},
		{method: http.MethodPost, path: "/v1/packages/{ref}/publish-mobile", operationID: "publishMobilePackage", serve: (*Handler).servePublishMobilePackage},
		{method: http.MethodDelete, path: "/v1/packages/{ref}/publish-mobile", operationID: "unpublishMobilePackage", serve: (*Handler).serveUnpublishMobilePackage},
		{method: http.MethodPost, path: "/v1/packages/executables/{ref}/publish-ios", operationID: "publishStandaloneIosPackage", serve: (*Handler).servePublishStandaloneIosPackage},
		{method: http.MethodPost, path: "/v1/packages/record/cancel", operationID: "cancelRecordNewPackage", serve: (*Handler).serveCancelRecordNewPackage},
		{method: http.MethodPost, path: "/v1/packages/{ref}/allow-shared-prerequisites", operationID: "allowSharedPrerequisitesInstallation", serve: (*Handler).serveAllowSharedPrerequisitesInstallation},
		{method: http.MethodPost, path: "/v1/packages/{ref}/resolve-lcid", operationID: "resolvePackageLcid", serve: (*Handler).serveesolvePackageLcid},
		{method: http.MethodGet, path: "/v1/packages/user-agreements", operationID: "getUserAgreements", serve: (*Handler).serveGetUserAgreements},
		{method: http.MethodPost, path: "/v1/packages/record-vapm-async", operationID: "recordVapmPackageAsync", serve: (*Handler).serveecordVapmPackageAsync},
		{method: http.MethodPost, path: "/v1/packages/intranet-folder/new", operationID: "getIntranetFolderForNewPackage", serve: (*Handler).serveGetIntranetFolderForNewPackage},
		{method: http.MethodGet, path: "/v1/packages/{ref}/intranet-folder", operationID: "getIntranetFolderForPackage", serve: (*Handler).serveGetIntranetFolderForPackage},
		{method: http.MethodPost, path: "/v1/packages/record", operationID: "recordNewPackage", serve: (*Handler).serveecordNewPackage},
		{method: http.MethodPost, path: "/v1/packages/record2", operationID: "recordNewPackage2", serve: (*Handler).serveecordNewPackage2},
		{method: http.MethodPost, path: "/v1/packages/record-async", operationID: "recordNewPackageAsync", serve: (*Handler).serveecordNewPackageAsync},
		{method: http.MethodPost, path: "/v1/packages/record3", operationID: "recordNewPackage3", serve: (*Handler).serveecordNewPackage3},
		{method: http.MethodPost, path: "/v1/packages/record3-async", operationID: "recordNewPackage3Async", serve: (*Handler).serveecordNewPackage3Async},
		{method: http.MethodDelete, path: "/v1/packages/{ref}/remove2", operationID: "removePackage2", serve: (*Handler).serveemovePackage2},
		{method: http.MethodGet, path: "/v1/packages/{ref}/login-script", operationID: "getLoginScript", serve: (*Handler).serveGetPackageLoginScript},
		{method: http.MethodGet, path: "/v1/packages/{ref}/license-key", operationID: "getLicenseKey", serve: (*Handler).serveGetPackageLicenseKey},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/license-key", operationID: "setLicenseKey", serve: (*Handler).serveSetPackageLicenseKey},
		{method: http.MethodGet, path: "/v1/packages/{ref}/cfg-file", operationID: "readPkgCfgFile", serve: (*Handler).serveeadPkgCfgFile},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/cfg-file", operationID: "writePkgCfgFile", serve: (*Handler).serveWritePkgCfgFile},
		{method: http.MethodGet, path: "/v1/packages/{ref}/kpd-file", operationID: "readKpdFile", serve: (*Handler).serveeadKpdFile},
		{method: http.MethodGet, path: "/v1/packages/{ref}/kpd/profile-string", operationID: "getKpdProfileString", serve: (*Handler).serveGetKpdProfileString},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/kpd/profile-string", operationID: "writeKpdProfileString", serve: (*Handler).serveWriteKpdProfileString},
		{method: http.MethodGet, path: "/v1/packages/{ref}/reboot-options", operationID: "getRebootOptionsEx", serve: (*Handler).serveGetPackageRebootOptions},
		{method: http.MethodGet, path: "/v1/packages/{ref}/incompatible-apps", operationID: "getIncompatibleAppsInfo", serve: (*Handler).serveGetIncompatibleAppsInfo},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/incompatible-apps/remove", operationID: "setRemoveIncompatibleApps", serve: (*Handler).serveSetRemoveIncompatibleApps},
		{method: http.MethodPost, path: "/v1/packages/{ref}/executable/create-async", operationID: "createExecutablePkgAsync", serve: (*Handler).serveCreateExecutablePkgAsync},
		{method: http.MethodPost, path: "/v1/packages/executables/cancel-create", operationID: "cancelCreateExecutablePkg", serve: (*Handler).serveCancelCreateExecutablePkg},
		{method: http.MethodPost, path: "/v1/packages/update-bases-async", operationID: "updateBasesInPackagesAsync", serve: (*Handler).serveUpdateBasesInPackagesAsync},
		{method: http.MethodPost, path: "/v1/packages/update-bases/cancel", operationID: "cancelUpdateBasesInPackages", serve: (*Handler).serveCancelUpdateBasesInPackages},
		{method: http.MethodPost, path: "/v1/packages/{ref}/retranslate-async", operationID: "retranslateToVServerAsync", serve: (*Handler).serveetranslateToVServerAsync},
		{method: http.MethodGet, path: "/v1/packages/move-rules/{ref}", operationID: "getMoveRuleInfo", serve: (*Handler).serveGetPackageMoveRuleInfo},
		{method: http.MethodPost, path: "/v1/packages/executables/{ref}/file-async", operationID: "getExecutablePkgFileAsync", serve: (*Handler).serveGetExecutablePkgFileAsync},
		{method: http.MethodPost, path: "/v1/packages/executables/cancel-file", operationID: "cancelGetExecutablePkgFile", serve: (*Handler).serveCancelGetExecutablePkgFile},
		{method: http.MethodGet, path: "/v1/packages/eulas/{ref}", operationID: "getEulaText", serve: (*Handler).serveGetEulaText},
		{method: http.MethodPost, path: "/v1/packages/eulas/accept", operationID: "acceptEulas", serve: (*Handler).serveAcceptPackageEulas},
		{method: http.MethodPost, path: "/v1/packages/{ref}/reset-server-settings", operationID: "resetDefaultServerSpecificSettings", serve: (*Handler).serveesetDefaultServerSpecificSettings},
		{method: http.MethodPost, path: "/v1/packages/{ref}/extended-sign", operationID: "addExtendedSign", serve: (*Handler).serveAddExtendedSign},
		{method: http.MethodPost, path: "/v1/packages/{ref}/extended-sign-async", operationID: "addExtendedSignAsync", serve: (*Handler).serveAddExtendedSignAsync},
		{method: http.MethodGet, path: "/v1/packages/from-archive/{ref}", operationID: "getPackageInfoFromArchive", serve: (*Handler).serveGetPackageInfoFromArchive},
		{method: http.MethodGet, path: "/v1/packages/{ref}/plugin", operationID: "getPackagePlugin", serve: (*Handler).serveGetPackagePlugin},
		{method: http.MethodPost, path: "/v1/packages/{ref}/cleaner/update-async", operationID: "updateCleanerFileAsync2", serve: (*Handler).serveUpdateCleanerFileAsync2},
		{method: http.MethodPost, path: "/v1/packages/cleaner/cancel", operationID: "cancelUpdateCleanerFileAsync", serve: (*Handler).serveCancelUpdateCleanerFileAsync},
		{method: http.MethodGet, path: "/v1/packages/{ref}/info2", operationID: "getPackageInfo2", serve: (*Handler).serveGetPackageInfo2},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/rename", operationID: "renamePackage", serve: (*Handler).serveenamePackage},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/rename/preview", operationID: "previewRenamePackage", serve: (*Handler).serveenamePackagePreview},
		{method: http.MethodGet, path: "/v1/packages/{ref}/info3", operationID: "getPackageInfo3", serve: (*Handler).serveGetPackageInfo3},
		{method: http.MethodGet, path: "/v1/packages/{ref}/settings/{section}", operationID: "sS_Read", serve: (*Handler).servePackageSSRead},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/settings/{section}", operationID: "sS_Write", serve: (*Handler).servePackageSSWrite},
		{method: http.MethodPost, path: "/v1/packages/{ref}/settings/{section}/operation", operationID: "sS_SectionOperation", serve: (*Handler).servePackageSSSectionOperation},
		{method: http.MethodGet, path: "/v1/packages/{ref}/settings", operationID: "sS_GetNames", serve: (*Handler).servePackageSSGetNames},
		{method: http.MethodGet, path: "/v1/patches/{ref}/template", operationID: "getTemplate", serve: (*Handler).serveGetPatchTemplate},
		{method: http.MethodPatch, path: "/v1/patches/{ref}/values", operationID: "setValues", serve: (*Handler).serveSetPatchParameterValues},
		{method: http.MethodGet, path: "/v1/patches/{ref}/values", operationID: "getValues", serve: (*Handler).serveGetPatchParameterValues},
		{method: http.MethodPatch, path: "/v1/packages/{ref}/patch-values", operationID: "setValuesByPkg", serve: (*Handler).serveSetPatchParameterValuesByPkg},
		{method: http.MethodGet, path: "/v1/packages/{ref}/patch-values", operationID: "getValuesByPkg", serve: (*Handler).serveGetPatchParameterValuesByPkg},
		{method: http.MethodPost, path: "/v1/patches/approve", operationID: "approvePatch", serve: (*Handler).serveApprovePatch},
		{method: http.MethodPost, path: "/v1/patches/forbid", operationID: "forbidPatch", serve: (*Handler).serveForbidPatch},
		{method: http.MethodPatch, path: "/v1/vapm/products/auto-update", operationID: "setProductAutoUpdateState", serve: (*Handler).serveSetProductAutoUpdateState},
		{method: http.MethodPost, path: "/v1/traffic/restrictions", operationID: "addRestriction", serve: (*Handler).serveAddTrafficRestriction},
		{method: http.MethodPatch, path: "/v1/traffic/restrictions/{ref}", operationID: "updateRestriction", serve: (*Handler).serveUpdateTrafficRestriction},
		{method: http.MethodGet, path: "/v1/update-agents/default-registration", operationID: "getDefaultUpdateAgentRegistrationInfo", serve: (*Handler).serveGetDefaultUpdateAgentRegistrationInfo},
		{method: http.MethodPost, path: "/v1/update-agents", operationID: "registerUpdateAgent", serve: (*Handler).serveegisterUpdateAgent},
		{method: http.MethodPatch, path: "/v1/update-agents/{ref}", operationID: "modifyUpdateAgent", serve: (*Handler).serveModifyUpdateAgent},
		{method: http.MethodDelete, path: "/v1/update-agents/{ref}", operationID: "unregisterUpdateAgent", serve: (*Handler).serveUnregisterUpdateAgent},
		{method: http.MethodGet, path: "/v1/update-agents/{ref}/info", operationID: "getUpdateAgentInfo", serve: (*Handler).serveGetUpdateAgentInfoNative},
		{method: http.MethodGet, path: "/v1/update-agents/host/{ref}/display-info", operationID: "getUpdateAgentsDisplayInfoForHost", serve: (*Handler).serveGetUpdateAgentsDisplayInfoForHost},
		{method: http.MethodPost, path: "/v1/update-agents/dmz-gateways", operationID: "registerDmzGateway", serve: (*Handler).serveegisterDmzGateway},
		{method: http.MethodPost, path: "/v1/updates/remove", operationID: "removeUpdates", serve: (*Handler).serveemoveUpdates},
		{method: http.MethodPost, path: "/v1/updates/remove/cancel", operationID: "removeUpdatesCancel", serve: (*Handler).serveCancelRemoveUpdates},
		{method: http.MethodPost, path: "/v1/component-updates/update-async", operationID: "updateAsync", serve: (*Handler).serveUpdateComponentsAsync},
		{method: http.MethodPost, path: "/v1/component-updates/async-update", operationID: "asyncUpdate", serve: (*Handler).serveAsyncUpdateComponents},
		{method: http.MethodPost, path: "/v1/component-updates/stop", operationID: "stop", serve: (*Handler).serveStopComponentUpdates},
		{method: http.MethodPost, path: "/v1/distributives/{ref}/download-async", operationID: "downloadDistributiveAsync", serve: (*Handler).serveDownloadDistributiveAsync},
		{method: http.MethodPost, path: "/v1/distributives/cancel-download", operationID: "cancelDownloadDistributive", serve: (*Handler).serveCancelDownloadDistributive},
		{method: http.MethodGet, path: "/v1/distributives/{ref}/download-result", operationID: "getDownloadDistributiveResult", serve: (*Handler).serveGetDownloadDistributiveResult},
		{method: http.MethodPost, path: "/v1/distributives/change-create", operationID: "changeCreatePackage", serve: (*Handler).serveChangeCreatePackage},
		{method: http.MethodGet, path: "/v1/vapm/patches/{ref}/eula-ids", operationID: "getEulasIdsForPatchPrerequisites", serve: (*Handler).serveGetEulasIDsForPatchPrerequisites},
		{method: http.MethodGet, path: "/v1/vapm/patches/{ref}/supported-lcids", operationID: "getSupportedLcidsForPatchPrerequisites", serve: (*Handler).serveGetSupportedLcidsForPatchPrerequisites},
		{method: http.MethodPost, path: "/v1/vapm/patches/download-async", operationID: "downloadPatchAsync", serve: (*Handler).serveDownloadPatchAsync},
		{method: http.MethodPost, path: "/v1/vapm/patches/cancel-download", operationID: "cancelDownloadPatch", serve: (*Handler).serveCancelDownloadPatch},
		{method: http.MethodGet, path: "/v1/vapm/patches/{ref}/download-result", operationID: "getDownloadPatchResult", serve: (*Handler).serveGetDownloadPatchResult},
		{method: http.MethodPost, path: "/v1/vapm/patches/download-chunk", operationID: "getDownloadPatchDataChunk", serve: (*Handler).serveGetDownloadPatchDataChunk},
		{method: http.MethodPost, path: "/v1/vapm/files/delete", operationID: "deleteFilesForUpdates", serve: (*Handler).serveDeleteFilesForUpdates},
		{method: http.MethodPost, path: "/v1/vapm/files/delete-microsoft", operationID: "deleteFilesForAllMicrosoftUpdates", serve: (*Handler).serveDeleteFilesForAllMicrosoftUpdates},
		{method: http.MethodPost, path: "/v1/vapm/files/delete-thirdparty", operationID: "deleteFilesForAll3rdPartyUpdates", serve: (*Handler).serveDeleteFilesForAll3rdPartyUpdates},
		{method: http.MethodPost, path: "/v1/vapm/files/delete-all", operationID: "deleteFilesForAllUpdates", serve: (*Handler).serveDeleteFilesForAllUpdates},
		{method: http.MethodPost, path: "/v1/vapm/files/cancel-delete", operationID: "cancelDeleteFilesForUpdates", serve: (*Handler).serveCancelDeleteFilesForUpdates},
		{method: http.MethodPost, path: "/v1/vapm/download/initiate", operationID: "initiateDownload", serve: (*Handler).serveInitiateVapmDownload},
		{method: http.MethodGet, path: "/v1/vapm/languages", operationID: "getUpdateSupportedLanguagesFilter", serve: (*Handler).serveGetUpdateSupportedLanguagesFilter},
		{method: http.MethodGet, path: "/v1/vapm/pending-tasks", operationID: "getPendingRulesTasks", serve: (*Handler).serveGetPendingRulesTasks},
		{method: http.MethodPost, path: "/v1/vapm/patches/approval", operationID: "changeApproval", serve: (*Handler).serveChangePatchApproval},
		{method: http.MethodGet, path: "/v1/vapm/eulas/ids-for-updates", operationID: "getEulasIdsForUpdates", serve: (*Handler).serveGetEulasIDsForUpdates},
		{method: http.MethodGet, path: "/v1/vapm/eulas/{ref}", operationID: "getEulaParams", serve: (*Handler).serveGetVapmEulaParams},
		{method: http.MethodPost, path: "/v1/vapm/eulas/info", operationID: "getEulasInfo", serve: (*Handler).serveGetVapmEulasInfo},
		{method: http.MethodPost, path: "/v1/vapm/eulas/accept", operationID: "acceptVapmEulas", serve: (*Handler).serveAcceptVapmEulas},
		{method: http.MethodPost, path: "/v1/vapm/eulas/decline", operationID: "declineEulas", serve: (*Handler).serveDeclineVapmEulas},
		{method: http.MethodPost, path: "/v1/vapm/vulnerabilities/ignorance", operationID: "changeVulnerabilityIgnorance", serve: (*Handler).serveChangeVulnerabilityIgnorance},
		{method: http.MethodPost, path: "/v1/vapm/vulnerabilities/fix-packages", operationID: "setPackagesToFixVulnerability", serve: (*Handler).serveSetPackagesToFixVulnerability},
		{method: http.MethodGet, path: "/v1/vapm/vulnerabilities/eula-ids", operationID: "getEulasIdsForVulnerabilitiesPatches", serve: (*Handler).serveGetEulasIDsForVulnerabilitiesPatches},
		{method: http.MethodGet, path: "/v1/vapm/vulnerabilities/eula-ids2", operationID: "getEulasIdsForVulnerabilitiesPatches2", serve: (*Handler).serveGetEulasIDsForVulnerabilitiesPatches2},
		{method: http.MethodPost, path: "/v1/licenses/inventory/products", operationID: "addLicenseProduct", serve: (*Handler).serveAddInvLicenseProduct},
		{method: http.MethodPatch, path: "/v1/licenses/inventory/products/{ref}", operationID: "updateLicenseProduct", serve: (*Handler).serveUpdateInvLicenseProduct},
		{method: http.MethodPost, path: "/v1/licenses/inventory/keys", operationID: "addLicenseKey", serve: (*Handler).serveAddInvLicenseKey},
		{method: http.MethodPatch, path: "/v1/licenses/inventory/keys/{ref}", operationID: "updateLicenseKey", serve: (*Handler).serveUpdateInvLicenseKey},
		{method: http.MethodDelete, path: "/v1/licenses/inventory/keys/{ref}", operationID: "deleteLicenseKey", serve: (*Handler).serveDeleteInvLicenseKey},
		{method: http.MethodPost, path: "/v1/licenses/sync", operationID: "synchronizeLicInfo2", serve: (*Handler).serveSynchronizeLicInfo2},
		{method: http.MethodPost, path: "/v1/licenses/uninstall", operationID: "tryToUnistallLicense", serve: (*Handler).serveTryToUninstallLicense},
		{method: http.MethodPost, path: "/v1/licenses/saas/valid", operationID: "isLicForSaasValid2", serve: (*Handler).serveIsLicForSaasValid2},
		{method: http.MethodPost, path: "/v1/licenses/saas/install", operationID: "tryToInstallLicForSaas2", serve: (*Handler).serveTryToInstallLicForSaas2},
		{method: http.MethodGet, path: "/v1/licenses/pcloud/{ref}", operationID: "isPCloudKey", serve: (*Handler).serveIsPCloudKey},
		{method: http.MethodPost, path: "/v1/licenses/pcloud/check", operationID: "isPCloudKey2", serve: (*Handler).serveIsPCloudKey2},
		{method: http.MethodGet, path: "/v1/licenses/host-keys", operationID: "acquireKeysForProductOnHost", serve: (*Handler).serveAcquireKeysForProductOnHost},
		{method: http.MethodGet, path: "/v1/licenses/host-keys2", operationID: "acquireKeysForProductOnHost2", serve: (*Handler).serveAcquireKeysForProductOnHost2},
		{method: http.MethodGet, path: "/v1/licenses/host-key-data", operationID: "getKeyDataForHost", serve: (*Handler).serveGetKeyDataForHost},
		{method: http.MethodPost, path: "/v1/licenses/keys/install", operationID: "installKey", serve: (*Handler).serveInstallLicenseKey},
		{method: http.MethodPost, path: "/v1/licenses/keys/uninstall", operationID: "uninstallKey", serve: (*Handler).serveUninstallLicenseKey},
		{method: http.MethodPost, path: "/v1/licenses/keys/data", operationID: "getKeyData", serve: (*Handler).serveGetLicenseKeyData},
		{method: http.MethodPost, path: "/v1/licenses/keys/enum", operationID: "enumKeys", serve: (*Handler).serveEnumLicenseKeys},
		{method: http.MethodPost, path: "/v1/licenses/keys/hosts", operationID: "acquireKeyHosts", serve: (*Handler).serveAcquireKeyHosts},
		{method: http.MethodPost, path: "/v1/licenses/keys/saas-valid", operationID: "checkIfSaasLicenseIsValid", serve: (*Handler).serveCheckSaasLicenseValid},
		{method: http.MethodPost, path: "/v1/licenses/keys/saas-install", operationID: "saasTryToInstall", serve: (*Handler).serveSaasTryToInstallLicense},
		{method: http.MethodPost, path: "/v1/licenses/keys/saas-uninstall", operationID: "saasTryToUninstall", serve: (*Handler).serveSaasTryToUninstallLicense},
		{method: http.MethodPost, path: "/v1/licenses/keys/adjust", operationID: "adjustKey", serve: (*Handler).serveAdjustLicenseKey},
		{method: http.MethodPost, path: "/v1/licenses/keys/download-files", operationID: "downloadKeyFiles", serve: (*Handler).serveDownloadLicenseKeyFiles},
	}
}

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

func (h *Handler) serveAllowSharedPrerequisitesInstallation(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/allow-shared-prerequisites", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Allow bool `json:"allow"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "allowSharedPrerequisitesInstallation", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().AllowSharedPrerequisitesInstallation(ctx, int64(refID), body.Allow); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveeadPkgCfgFile(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/cfg-file", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		FileName string `json:"file_name"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().ReadPkgCfgFile(ctx, int64(refID), body.FileName)
	})
}

func (h *Handler) serveWritePkgCfgFile(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/cfg-file", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		FileName string `json:"file_name"`
		Data     []byte `json:"data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "writePkgCfgFile", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().WritePkgCfgFile(ctx, int64(refID), body.FileName, body.Data); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveeadKpdFile(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/kpd-file", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().ReadKpdFile(ctx, int64(refID))
	})
}

func (h *Handler) serveGetKpdProfileString(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/kpd/profile-string", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Profile string `json:"profile"`
		Key     string `json:"key"`
	}
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetKpdProfileString(ctx, int64(refID), body.Profile, body.Key)
	})
}

func (h *Handler) serveWriteKpdProfileString(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/kpd/profile-string", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Profile string `json:"profile"`
		Key     string `json:"key"`
		Value   string `json:"value"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "writeKpdProfileString", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().WriteKpdProfileString(ctx, int64(refID), body.Profile, body.Key, body.Value); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAddTrafficRestriction(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		Restriction map[string]any `json:"restriction"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addRestriction", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().AddTrafficRestriction(ctx, body.Restriction)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveUpdateTrafficRestriction(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/traffic/restrictions/{ref}", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Restriction map[string]any `json:"restriction"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "updateRestriction", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().UpdateTrafficRestriction(ctx, int64(refID), body.Restriction); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetIncompatibleAppsInfo(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/incompatible-apps", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Delivery().GetIncompatibleAppsInfo(ctx, int64(refID))
	})
}

func (h *Handler) serveSetRemoveIncompatibleApps(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/incompatible-apps/remove", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Remove bool `json:"remove"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "setRemoveIncompatibleApps", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().SetRemoveIncompatibleApps(ctx, int64(refID), body.Remove); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveCreateExecutablePkgAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/executable/create-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		Options map[string]any `json:"options"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "createExecutablePkgAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().CreateExecutablePkgAsync(ctx, int64(refID), body.Options)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusCreated, nil
	})
}

func (h *Handler) serveCancelCreateExecutablePkg(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelCreateExecutablePkg", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelCreateExecutablePkg(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveAddExtendedSign(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/extended-sign", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		SignData []byte `json:"sign_data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addExtendedSign", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().AddExtendedSign(ctx, int64(refID), body.SignData); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveAddExtendedSignAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/extended-sign-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	var body struct {
		SignData []byte `json:"sign_data"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "addExtendedSignAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().AddExtendedSignAsync(ctx, int64(refID), body.SignData); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusCreated, nil
	})
}

func (h *Handler) serveAdfsSsoGetAdfsEnabledGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().AdfsSsoGetAdfsEnabledGeneric(ctx, body)
	})
}

func (h *Handler) serveAdfsSsoGetJwksGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().AdfsSsoGetJwksGeneric(ctx, body)
	})
}

func (h *Handler) serveAdfsSsoGetSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().AdfsSsoGetSettingsGeneric(ctx, body)
	})
}

func (h *Handler) serveAdfsSsoSetAdfsEnabledGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setAdfsEnabled", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().AdfsSsoSetAdfsEnabledGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAdfsSsoSetSettingsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "setAdfsSettings", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().AdfsSsoSetSettingsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveCancelGetExecutablePkgFile(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelGetExecutablePkgFile", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelGetExecutablePkgFile(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveCancelUpdateCleanerFileAsync(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		RequestID string `json:"request_id"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "cancelUpdateCleanerFileAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Delivery().CancelUpdateCleanerFileAsync(ctx, body.RequestID); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveGetExecutablePkgFileAsync(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/executables/{ref}/file-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "getExecutablePkgFileAsync", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().GetExecutablePkgFileAsync(ctx, int64(refID))
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveIsCloudSQLGet(w *responseWriter, r *http.Request, requestID string) {
	ct, ok := parseQueryInt(r, "cloud_type", 0)
	if !ok {
		WriteProblem(w, http.StatusUnprocessableEntity, string(adapter.ErrInvalidRequest), "invalid cloud_type", requestID, "", nil)
		return
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().IsCloudSQL(ctx, ct)
		return map[string]any{"cloud_type": ct, "is_cloud_sql": v}, err
	})
}

func (h *Handler) serveIsLicForSaasValid2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo map[string]any `json:"key_info"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "isLicForSaasValid2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Licensing().IsLicForSaasValid2(ctx, body.KeyInfo)
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveIsLinuxSQLGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().IsLinuxSQL(ctx)
		return map[string]any{"is_linux_sql": v}, err
	})
}

func (h *Handler) serveManagedAgentlessGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().ManagedDevicesAgentless(ctx)
		return map[string]any{"count": v}, err
	})
}

func (h *Handler) serveManagedKSMGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().ManagedDevicesKSM(ctx)
		return map[string]any{"count": v}, err
	})
}

func (h *Handler) serveRetrFilesAddConsoleRetrRequestGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "addConsoleRetrRequest", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Server().RetrFilesAddConsoleRetrRequestGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveRetrFilesGetInfoAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().RetrFilesGetInfoAsync2Generic(ctx, body)
	})
}

func (h *Handler) serveRetrFilesGetInfoAsyncGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().RetrFilesGetInfoAsyncGeneric(ctx, body)
	})
}

func (h *Handler) serveRetrFilesGetInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return
		}
	}
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		return h.client.Server().RetrFilesGetInfoGeneric(ctx, body)
	})
}

func (h *Handler) serveSynchronizeLicInfo2(w *responseWriter, r *http.Request, requestID string) {
	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "synchronizeLicInfo2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().SynchronizeLicInfo2(ctx); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveTryToInstallLicForSaas2(w *responseWriter, r *http.Request, requestID string) {
	var body struct {
		KeyInfo   map[string]any `json:"key_info"`
		AsCurrent bool           `json:"as_current"`
	}
	decode := func() bool { return h.decodeStrictBody(w, r, requestID, &body) }
	h.serveWriteBody(w, r, requestID, "tryToInstallLicForSaas2", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.Licensing().TryToInstallLicForSaas2(ctx, body.KeyInfo, body.AsCurrent); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveUpdateCleanerFileAsync2(w *responseWriter, r *http.Request, requestID string) {
	raw, _ := pathRef("/v1/packages/{ref}/cleaner/update-async", r.URL.Path)
	refID, ok := h.client.VerifyIntResourceRef(raw, adapter.RefKindPackage)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}

	decode := func() bool { return true }
	h.serveWriteBody(w, r, requestID, "updateCleanerFileAsync2", decode, func(ctx context.Context) (any, int, error) {
		out, err := h.client.Delivery().UpdateCleanerFileAsync2(ctx, int64(refID))
		if err != nil {
			return nil, 0, err
		}
		return out, http.StatusOK, nil
	})
}

func (h *Handler) serveWebCustomPkgFqdnGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.Server().WebSrvCustomPkgHttpFqdn(ctx)
		return map[string]any{"fqdn": v}, err
	})
}
