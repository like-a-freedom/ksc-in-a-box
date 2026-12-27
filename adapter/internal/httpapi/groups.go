package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/strictjson"
)

func (h *Handler) effectivePolicy() *adapter.CapabilityPolicy {
	if h.policy != nil {
		return h.policy
	}
	// Fail closed: nil policy means read-only.
	p, _ := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{TargetGeneration: h.client.TargetGeneration()})
	return p
}

func pathParam(pattern, actual, name string) (string, bool) {
	pSegs := strings.Split(pattern, "/")
	aSegs := strings.Split(actual, "/")
	if len(pSegs) != len(aSegs) {
		return "", false
	}
	target := "{" + name + "}"
	found := ""
	matched := false
	for i, ps := range pSegs {
		as := aSegs[i]
		if len(ps) >= 3 && ps[0] == '{' && ps[len(ps)-1] == '}' {
			if as == "" {
				return "", false
			}
			if ps == target {
				found = as
				matched = true
			}
			continue
		}
		if ps != as {
			return "", false
		}
	}
	return found, matched
}

func pathRef(pattern, actual string) (string, bool) {
	if v, ok := pathParam(pattern, actual, "ref"); ok {
		return v, true
	}
	return pathParam(pattern, actual, "id")
}

func (h *Handler) decodeStrictBody(w http.ResponseWriter, r *http.Request, requestID string, dst any) bool {
	if err := checkJSONContentType(r.Header); err != nil {
		WriteProblem(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Expected application/json body", requestID, "", nil)
		return false
	}
	var err error
	if mp, ok := dst.(*map[string]any); ok {
		err = strictjson.DecodeMap(r.Context(), r.Body, h.maxBodyBytes, mp)
	} else {
		err = strictjson.Decode(r.Context(), r.Body, h.maxBodyBytes, dst)
	}
	if err != nil {
		if errors.Is(err, strictjson.ErrBodyTooLarge) {
			WriteProblem(w, http.StatusRequestEntityTooLarge, "payload_too_large", "Request body exceeds limit", requestID, "", nil)
			return false
		}
		WriteProblem(w, http.StatusBadRequest, string(adapter.ErrInvalidRequest), "Request body is invalid", requestID, "", nil)
		return false
	}
	return true
}

func (h *Handler) writeJSONWithETag(w http.ResponseWriter, status int, etag string, body any) {
	if etag != "" {
		w.Header().Set("ETag", etag)
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func (h *Handler) writePreview(w http.ResponseWriter, requestID string, desc adapter.OperationDescriptor, etag string, current, proposed any, affected *int, risks []adapter.RiskItem, unknowns []string) {
	h.writePreviewCtx(context.Background(), w, requestID, desc, etag, current, proposed, affected, risks, unknowns)
}

func (h *Handler) writePreviewCtx(ctx context.Context, w http.ResponseWriter, requestID string, desc adapter.OperationDescriptor, etag string, current, proposed any, affected *int, risks []adapter.RiskItem, unknowns []string) {
	allowed := h.effectivePolicy().Authorize(ctx, adapter.Intent{
		Operation:        desc.ID,
		Impact:           desc.Impact,
		TargetGeneration: h.client.TargetGeneration(),
		TargetCount:      1,
	}) == nil
	preview := adapter.Preview[any]{
		Operation:      desc.ID,
		WouldBeAllowed: allowed,
		ETag:           etag,
		BlastRadius:    desc.BlastRadius,
		AffectedCount:  affected,
		Risks:          risks,
		Unknowns:       unknowns,
	}
	if current != nil {
		preview.Current = &current
	}
	if proposed != nil {
		preview.Proposed = &proposed
	}
	h.writeJSONWithETag(w, http.StatusOK, etag, preview)
	_ = requestID
}

func (h *Handler) serveGroupGet(w *responseWriter, r *http.Request, requestID string) {
	rawRef, ok := pathRef("/v1/groups/{ref}", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	ref, ok := h.client.VerifyGroupRef(rawRef)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	view, err := h.client.Groups().Get(r.Context(), ref)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writeJSONWithETag(w, http.StatusOK, view.ETag, view)
}

func (h *Handler) serveGroupChildren(w *responseWriter, r *http.Request, requestID string) {
	rawRef, ok := pathRef("/v1/groups/{ref}/children", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	ref, ok := h.client.VerifyGroupRef(rawRef)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	page, err := h.client.Groups().Children(r.Context(), ref)
	if err != nil {
		h.writeOperationErrorWithWarnings(w, requestID, err, page.Warnings)
		return
	}
	h.writeJSONWithETag(w, http.StatusOK, "", page)
}

type createGroupBody struct {
	ParentRef string `json:"parent_ref"`
	Name      string `json:"name"`
}

func (h *Handler) serveGroupCreate(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("createGroup")
	if !h.precheckWrite(w, r, requestID, desc, false) {
		return
	}
	var body createGroupBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	if strings.TrimSpace(body.ParentRef) == "" || strings.TrimSpace(body.Name) == "" {
		WriteProblem(w, http.StatusBadRequest, string(adapter.ErrInvalidRequest), "parent_ref and name are required", requestID, "", nil)
		return
	}
	executeWritePipeline(w, r, requestID, body.ParentRef, WritePipelineConfig{
		TargetGeneration:   h.client.TargetGeneration(),
		KSCAccount:         h.kscAccount,
		AsyncActionMaxWait: h.asyncActionMaxWait,
		Descriptor:         desc,
		Policy:             h.effectivePolicy(),
		AuditSink:          h.auditSink,
		Logger:             h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyGroupRef(ref)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			parsed, ok := h.client.VerifyGroupRef(ref)
			if !ok {
				return adapter.ETag{}, errors.New("invalid ref")
			}
			view, err := h.client.Groups().Get(ctx, parsed)
			if err != nil {
				return adapter.ETag{}, err
			}
			return adapter.ParseStrongETag(view.ETag)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			parsed, _ := h.client.VerifyGroupRef(body.ParentRef)
			out, err := h.client.Groups().Create(ctx, adapter.CreateGroupInput{ParentRef: parsed, Name: body.Name})
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return out, out.ETag, out.Outcome, out.Guarantee, out.Reconcile, http.StatusCreated, nil
		},
	})
}

func (h *Handler) serveGroupCreatePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("createGroup")
	var body createGroupBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	if strings.TrimSpace(body.ParentRef) == "" || strings.TrimSpace(body.Name) == "" {
		WriteProblem(w, http.StatusBadRequest, string(adapter.ErrInvalidRequest), "parent_ref and name are required", requestID, "", nil)
		return
	}
	parentRef, ok := h.client.VerifyGroupRef(body.ParentRef)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Parent group not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	view, err := h.client.Groups().Get(r.Context(), parentRef)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	h.writePreview(w, requestID, desc, view.ETag, view, map[string]any{"parent_ref": body.ParentRef, "name": body.Name}, nil, nil, []string{"duplicate_name_returns_existing_group_id"})
}

func (h *Handler) serveGroupUpdate(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateGroup")
	if !h.precheckWrite(w, r, requestID, desc, false) {
		return
	}
	rawRef, ok := pathRef("/v1/groups/{ref}", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body nameBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	executeWritePipeline(w, r, requestID, rawRef, WritePipelineConfig{
		TargetGeneration:   h.client.TargetGeneration(),
		KSCAccount:         h.kscAccount,
		AsyncActionMaxWait: h.asyncActionMaxWait,
		Descriptor:         desc,
		Policy:             h.effectivePolicy(),
		AuditSink:          h.auditSink,
		Logger:             h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyGroupRef(ref)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			parsed, ok := h.client.VerifyGroupRef(ref)
			if !ok {
				return adapter.ETag{}, errors.New("invalid ref")
			}
			view, err := h.client.Groups().Get(ctx, parsed)
			if err != nil {
				return adapter.ETag{}, err
			}
			return adapter.ParseStrongETag(view.ETag)
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			parsed, _ := h.client.VerifyGroupRef(rawRef)
			ifMatch, _ := adapter.ParseStrongETag(r.Header.Get("If-Match"))
			out, err := h.client.Groups().Update(ctx, parsed, adapter.UpdateGroupInput{Name: body.Name}, adapter.WriteOptions{IfMatch: ifMatch})
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return out, out.ETag, out.Outcome, out.Guarantee, out.Reconcile, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveGroupUpdatePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("updateGroup")
	rawRef, ok := pathRef("/v1/groups/{ref}/preview", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var body nameBody
	if !h.decodeStrictBody(w, r, requestID, &body) {
		return
	}
	parsed, ok := h.client.VerifyGroupRef(rawRef)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	view, err := h.client.Groups().Get(r.Context(), parsed)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	one := 1
	h.writePreview(w, requestID, desc, view.ETag, view, map[string]any{"name": body.Name}, &one, nil, nil)
}

func (h *Handler) serveGroupDelete(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteGroup")
	rawRef, ok := pathRef("/v1/groups/{ref}", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	var resolvedView adapter.GroupView
	executeWritePipeline(w, r, requestID, rawRef, WritePipelineConfig{
		TargetGeneration:   h.client.TargetGeneration(),
		KSCAccount:         h.kscAccount,
		AsyncActionMaxWait: h.asyncActionMaxWait,
		Descriptor:         desc,
		Policy:             h.effectivePolicy(),
		AuditSink:          h.auditSink,
		Logger:             h.logger,
		VerifyMAC: func(ref string) bool {
			_, ok := h.client.VerifyGroupRef(ref)
			return ok
		},
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			parsed, ok := h.client.VerifyGroupRef(ref)
			if !ok {
				return adapter.ETag{}, errors.New("invalid ref")
			}
			view, err := h.client.Groups().Get(ctx, parsed)
			if err != nil {
				return adapter.ETag{}, err
			}
			resolvedView = view
			return adapter.ParseStrongETag(view.ETag)
		},
		CheckState: func(_ context.Context, ref string) error {
			parsed, _ := h.client.VerifyGroupRef(ref)
			if !parsed.IsChild() {
				return &adapter.Error{Code: adapter.ErrConflict, Message: "Root groups cannot be deleted"}
			}
			if (resolvedView.ChildGroupCount != nil && *resolvedView.ChildGroupCount > 0) || (resolvedView.ChildHostCount != nil && *resolvedView.ChildHostCount > 0) {
				return &adapter.Error{Code: adapter.ErrConflict, Message: "Group is not empty"}
			}
			return nil
		},
		MutateAny: func(ctx context.Context, effWait time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			parsed, _ := h.client.VerifyGroupRef(rawRef)
			ifMatch, _ := adapter.ParseStrongETag(r.Header.Get("If-Match"))
			out, err := h.client.Groups().Delete(ctx, parsed, adapter.WriteOptions{IfMatch: ifMatch, MaxWait: effWait})
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return out, out.ETag, out.Outcome, out.Guarantee, out.Reconcile, http.StatusOK, nil
		},
	})
}

func (h *Handler) serveGroupDeletePreview(w *responseWriter, r *http.Request, requestID string) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID("deleteGroup")
	rawRef, ok := pathRef("/v1/groups/{ref}/preview", r.URL.Path)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	parsed, ok := h.client.VerifyGroupRef(rawRef)
	if !ok {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	view, err := h.client.Groups().Get(r.Context(), parsed)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	var risks []adapter.RiskItem
	if !parsed.IsChild() {
		risks = append(risks, adapter.RiskItem{Code: "root_group_protected", Message: "Root groups cannot be deleted"})
	}
	if (view.ChildGroupCount != nil && *view.ChildGroupCount > 0) || (view.ChildHostCount != nil && *view.ChildHostCount > 0) {
		risks = append(risks, adapter.RiskItem{Code: "group_not_empty", Message: "Group contains child groups or devices"})
	}
	one := 1
	h.writePreview(w, requestID, desc, view.ETag, view, nil, &one, risks, nil)
}
