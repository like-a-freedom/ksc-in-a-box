package httpapi

import (
	"context"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveFileCatModCounterGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.AppControl().CategoriesModificationCounter(ctx)
		return map[string]any{"counter": v}, err
	})
}

func (h *Handler) serveFileCatSyncIDGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadNoBody(w, r, requestID, func(ctx context.Context) (any, error) {
		v, err := h.client.AppControl().CategoriesSyncID(ctx)
		return map[string]any{"sync_id": v}, err
	})
}

func (h *Handler) serveFileCatDelete(w *responseWriter, r *http.Request, requestID string) {
	h.serveDeleteByIntRef(w, r, requestID, "/v1/app-control/categories/{ref}", "deleteFileCategory", adapter.RefKindCategory, func(ctx context.Context, id int) error {
		return h.client.AppControl().DeleteCategory(ctx, id)
	})
}

func (h *Handler) serveAdSecManagerApproveDetectGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "approveDetect", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().AdSecManagerApproveDetectGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAdSecManagerDisproveDetectGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "disproveDetect", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().AdSecManagerDisproveDetectGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveAppCtrlGetExeFileInfoGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().AppCtrlGetExeFileInfoGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2CreateCategoryGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "createCategory", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2CreateCategoryGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2GetCategoryGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2GetCategoryGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2GetCategoryByUUIDGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2GetCategoryByUUIDGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2UpdateCategoryGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "updateCategory", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().FileCategorizer2UpdateCategoryGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveFileCategorizer2ForceCategoryUpdateGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "forceCategoryUpdate", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().FileCategorizer2ForceCategoryUpdateGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveFileCategorizer2DoStaticAnalysisAsyncGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "doStaticAnalysisAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().FileCategorizer2DoStaticAnalysisAsyncGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveFileCategorizer2DoStaticAnalysisAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "doStaticAnalysisAsync2", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2DoStaticAnalysisAsync2Generic(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2DoTestStaticAnalysisAsyncGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "doTestStaticAnalysisAsync", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().FileCategorizer2DoTestStaticAnalysisAsyncGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveFileCategorizer2DoTestStaticAnalysisAsync2Generic(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "doTestStaticAnalysisAsync2", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2DoTestStaticAnalysisAsync2Generic(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2FinishStaticAnalysisGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "finishStaticAnalysis", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().FileCategorizer2FinishStaticAnalysisGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveFileCategorizer2GetSerializedCategoryBodyGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2GetSerializedCategoryBodyGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2GetSerializedCategoryBody2Generic(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2GetSerializedCategoryBody2Generic(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2GetFileMetadataGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2GetFileMetadataGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2GetFilesMetadataGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2GetFilesMetadataGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2GetFilesMetadataFromMSIGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericRead(w, r, requestID, func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2GetFilesMetadataFromMSIGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2CancelFileMetadataOperationsGeneric(w *responseWriter, r *http.Request, requestID string) {
	var body map[string]any
	decode := func() bool {
		if r.ContentLength == 0 {
			body = map[string]any{}
			return true
		}
		return h.decodeStrictBody(w, r, requestID, &body)
	}
	h.serveWriteBody(w, r, requestID, "cancelFileMetadataOperations", decode, func(ctx context.Context) (any, int, error) {
		if err := h.client.AppControl().FileCategorizer2CancelFileMetadataOperationsGeneric(ctx, body); err != nil {
			return nil, 0, err
		}
		return map[string]any{"ok": true}, http.StatusOK, nil
	})
}

func (h *Handler) serveFileCategorizer2AddExpressionsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "addExpressions", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2AddExpressionsGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2UpdateExpressionsGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "updateExpressions", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2UpdateExpressionsGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCategorizer2DeleteExpressionGeneric(w *responseWriter, r *http.Request, requestID string) {
	h.serveGenericWrite(w, r, requestID, "deleteExpression", func(ctx context.Context, params map[string]any) (any, error) {
		return h.client.AppControl().FileCategorizer2DeleteExpressionGeneric(ctx, params)
	})
}

func (h *Handler) serveFileCatRefPoliciesGet(w *responseWriter, r *http.Request, requestID string) {
	h.serveReadByIntRef(w, r, requestID, "/v1/app-control/categories/{ref}/ref-policies", adapter.RefKindCategory, func(ctx context.Context, id int) (any, error) {
		items, err := h.client.AppControl().CategoryRefPolicies(ctx, id)
		return map[string]any{"items": items}, err
	})
}
