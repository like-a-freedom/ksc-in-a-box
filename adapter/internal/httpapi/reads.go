package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) writeJSONResult(w *responseWriter, requestID string, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		w.writeError = true
	}
}

func (h *Handler) serveReadNoBody(w *responseWriter, r *http.Request, requestID string, fn func(context.Context) (any, error)) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid_request", "Read request does not accept a body", requestID, "", nil)
		return
	}
	h.serveReadResult(w, r, requestID, fn)
}

func (h *Handler) serveReadResult(w *responseWriter, r *http.Request, requestID string, fn func(context.Context) (any, error)) {
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	out, err := fn(r.Context())
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, map[string]any{"items": out})
}

// decodeOptionalParams reads optional JSON params when a body is present, or
// builds a params map from URL query parameters for body-less GET requests.
func (h *Handler) decodeOptionalParams(w *responseWriter, r *http.Request, requestID string) (map[string]any, bool) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		var body map[string]any
		if !h.decodeStrictBody(w, r, requestID, &body) {
			return nil, false
		}
		return body, true
	}
	q := r.URL.Query()
	if len(q) == 0 {
		return nil, true
	}
	params := make(map[string]any, len(q))
	for k, vals := range q {
		if len(vals) == 1 {
			params[k] = vals[0]
		} else {
			params[k] = vals
		}
	}
	return params, true
}

func (h *Handler) serveGenericRead(w *responseWriter, r *http.Request, requestID string, fn func(context.Context, map[string]any) (any, error)) {
	params, ok := h.decodeOptionalParams(w, r, requestID)
	if !ok {
		return
	}
	h.serveReadResult(w, r, requestID, func(ctx context.Context) (any, error) {
		return fn(ctx, params)
	})
}

// decodeReadInput populates dst from a strict JSON body if present, otherwise
// from URL query parameters matching struct json tags.
func (h *Handler) decodeReadInput(w *responseWriter, r *http.Request, requestID string, dst any) bool {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		return h.decodeStrictBody(w, r, requestID, dst)
	}
	q := r.URL.Query()
	if len(q) == 0 {
		return true
	}
	rv := reflect.ValueOf(dst)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return true
	}
	sv := rv.Elem()
	st := sv.Type()
	for i := 0; i < st.NumField(); i++ {
		sf := st.Field(i)
		fv := sv.Field(i)
		if !fv.CanSet() {
			continue
		}
		tag := strings.Split(sf.Tag.Get("json"), ",")[0]
		if tag == "" || tag == "-" {
			continue
		}
		vals, exists := q[tag]
		if !exists {
			if fv.Kind() == reflect.Map && tag == "params" && len(q) > 0 {
				m := make(map[string]any, len(q))
				for k, vs := range q {
					if len(vs) == 1 {
						m[k] = vs[0]
					} else {
						m[k] = vs
					}
				}
				fv.Set(reflect.ValueOf(m))
			}
			continue
		}
		raw := ""
		if len(vals) > 0 {
			raw = vals[0]
		}
		switch fv.Kind() {
		case reflect.String:
			fv.SetString(raw)
		case reflect.Int, reflect.Int64:
			if raw == "" {
				continue
			}
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				WriteProblem(w, http.StatusUnprocessableEntity, "invalid_query", "Query parameter must be an integer", requestID, tag, nil)
				return false
			}
			fv.SetInt(n)
		case reflect.Bool:
			if raw == "" {
				continue
			}
			b, err := strconv.ParseBool(raw)
			if err != nil {
				WriteProblem(w, http.StatusUnprocessableEntity, "invalid_query", "Query parameter must be a boolean", requestID, tag, nil)
				return false
			}
			fv.SetBool(b)
		case reflect.Slice:
			if fv.Type().Elem().Kind() == reflect.String {
				var items []string
				for _, v := range vals {
					if v == "" {
						continue
					}
					for _, part := range strings.Split(v, ",") {
						if part != "" {
							items = append(items, part)
						}
					}
				}
				fv.Set(reflect.ValueOf(items))
			} else if raw != "" {
				target := reflect.New(fv.Type())
				if err := json.Unmarshal([]byte(raw), target.Interface()); err != nil {
					WriteProblem(w, http.StatusUnprocessableEntity, "invalid_query", "Query parameter must be valid JSON", requestID, tag, nil)
					return false
				}
				fv.Set(target.Elem())
			}
		case reflect.Map:
			if raw != "" {
				target := reflect.New(fv.Type())
				if err := json.Unmarshal([]byte(raw), target.Interface()); err != nil {
					WriteProblem(w, http.StatusUnprocessableEntity, "invalid_query", "Query parameter must be a JSON object", requestID, tag, nil)
					return false
				}
				fv.Set(target.Elem())
			}
		}
	}
	return true
}

func (h *Handler) serveReadByIntRef(w *responseWriter, r *http.Request, requestID, pattern string, kind adapter.RefKind, fn func(context.Context, int) (any, error)) {
	h.serveReadByIntRefETag(w, r, requestID, pattern, kind, fn, false)
}

func (h *Handler) serveReadByIntRefETag(w *responseWriter, r *http.Request, requestID, pattern string, kind adapter.RefKind, fn func(context.Context, int) (any, error), emitETag bool) {
	raw, ok := pathRef(pattern, r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	id, ok := h.client.VerifyIntResourceRef(raw, kind)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	out, err := fn(r.Context(), id)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	if emitETag {
		h.writeJSONWithFingerprintETag(w, requestID, http.StatusOK, out)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, out)
}

func (h *Handler) writeJSONWithFingerprintETag(w *responseWriter, requestID string, status int, payload any) {
	tag, err := adapter.NewFingerprintETag(payload)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	out := enrichWithETag(payload, tag.HeaderValue())
	h.writeJSONWithETag(w, status, tag.HeaderValue(), out)
}

func enrichWithETag(payload any, etag string) any {
	raw, err := json.Marshal(payload)
	if err != nil {
		return payload
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return payload
	}
	m["etag"] = etag
	return m
}

func (h *Handler) serveDeleteByIntRef(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind, fn func(context.Context, int) error) {
	h.serveDeleteByIntRefWithResolve(w, r, requestID, pattern, openAPIID, kind, nil, fn)
}

func (h *Handler) serveDeleteByIntRefWithResolve(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind, resolve func(context.Context, int) (adapter.ETag, error), fn func(context.Context, int) error) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	raw, _ := pathRef(pattern, r.URL.Path)
	var resolveFn func(context.Context, string) (adapter.ETag, error)
	if resolve != nil {
		resolveFn = func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyIntResourceRef(ref, kind)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			return resolve(ctx, id)
		}
	}
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration:   h.client.TargetGeneration(),
		KSCAccount:         h.kscAccount,
		AsyncActionMaxWait: h.asyncActionMaxWait,
		Descriptor:         desc,
		Policy:             h.effectivePolicy(),
		AuditSink:          h.auditSink,
		Logger:             h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyIntResourceRef(ref, kind)
			return ok
		},
		Resolve: resolveFn,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, ok := h.client.VerifyIntResourceRef(raw, kind)
			if !ok {
				return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			if err := fn(ctx, id); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"deleted": true}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveDeleteByIntRefPreview(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind) {
	h.serveDeleteByIntRefPreviewWithResolve(w, r, requestID, pattern, openAPIID, kind, nil, nil)
}

func serveDeleteByIntRefPreviewFor(pattern, openAPIID string, kind adapter.RefKind) func(*Handler, *responseWriter, *http.Request, string) {
	return func(h *Handler, w *responseWriter, r *http.Request, requestID string) {
		h.serveDeleteByIntRefPreview(w, r, requestID, pattern, openAPIID, kind)
	}
}

func (h *Handler) serveReadByStrRef(w *responseWriter, r *http.Request, requestID, pattern string, kind adapter.RefKind, fn func(context.Context, string) (any, error)) {
	h.serveReadByStrRefETag(w, r, requestID, pattern, kind, fn, false)
}

func (h *Handler) serveReadByStrRefETag(w *responseWriter, r *http.Request, requestID, pattern string, kind adapter.RefKind, fn func(context.Context, string) (any, error), emitETag bool) {
	raw, ok := pathRef(pattern, r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	id, ok := h.client.VerifyResourceRef(raw, kind)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	out, err := fn(r.Context(), id)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	if emitETag {
		h.writeJSONWithFingerprintETag(w, requestID, http.StatusOK, out)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, out)
}

func (h *Handler) serveSingleRead(w *responseWriter, r *http.Request, requestID string, fn func(context.Context) (any, error)) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid_request", "Read request does not accept a body", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	out, err := fn(r.Context())
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONResult(w, requestID, http.StatusOK, out)
}

func (h *Handler) serveDeleteByIntRefPreviewWithResolve(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind, resolve func(context.Context, int) (any, adapter.ETag, error), risks []adapter.RiskItem) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	raw, ok := pathRef(pattern, r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	id, ok := h.client.VerifyIntResourceRef(raw, kind)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	var (
		current  any
		etag     string
		unknowns []string
	)
	if resolve != nil {
		cur, tag, err := resolve(r.Context(), id)
		if err != nil {
			h.writeOperationError(w, requestID, err)
			return
		}
		current = cur
		etag = tag.HeaderValue()
	} else {
		unknowns = []string{"delete_may_no_op_on_missing_native_id"}
	}
	count := 1
	h.writePreviewCtx(r.Context(), w, requestID, desc, etag, current, map[string]any{"ref": raw, "action": "delete"}, &count, risks, unknowns)
}
