package httpapi

import (
	"context"
	"net/http"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

type etagResolver func(ctx context.Context) (any, adapter.ETag, error)

func resolveETagFrom(get func(ctx context.Context) (any, error)) etagResolver {
	return func(ctx context.Context) (any, adapter.ETag, error) {
		cur, err := get(ctx)
		if err != nil {
			return nil, adapter.ETag{}, err
		}
		tag, err := adapter.NewFingerprintETag(cur)
		if err != nil {
			return nil, adapter.ETag{}, err
		}
		return cur, tag, nil
	}
}

func (h *Handler) resolveTaskETag(ctx context.Context, taskID string) (any, adapter.ETag, error) {
	return resolveETagFrom(func(ctx context.Context) (any, error) { return h.client.Tasks().Get(ctx, taskID) })(ctx)
}

func (h *Handler) resolvePolicyETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	return resolveETagFrom(func(ctx context.Context) (any, error) { return h.client.Policies().Get(ctx, int64(id)) })(ctx)
}

func (h *Handler) resolveQueryETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	return resolveETagFrom(func(ctx context.Context) (any, error) { return h.client.Reports().GetQuery(ctx, id) })(ctx)
}

func (h *Handler) resolveReportETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	return resolveETagFrom(func(ctx context.Context) (any, error) { return h.client.Reports().Get(ctx, id) })(ctx)
}

func (h *Handler) resolvePackageETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	return resolveETagFrom(func(ctx context.Context) (any, error) { return h.client.Delivery().GetPackageInfo(ctx, int64(id)) })(ctx)
}

func (h *Handler) resolveRoleETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	return resolveETagFrom(func(ctx context.Context) (any, error) {
		return h.client.Access().GetRole(ctx, id, []string{"KLRAC_ROLE_ID", "KLRAC_ROLE_NAME", "KLRAC_ROLE_DESCRIPTION"})
	})(ctx)
}

func (h *Handler) resolveServerETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	return resolveETagFrom(func(ctx context.Context) (any, error) {
		return h.client.Topology().GetServerInfo(ctx, id, []string{"KLSRVH_SRV_ID", "KLSRVH_SRV_DN"})
	})(ctx)
}

func (h *Handler) resolveVServerETag(ctx context.Context, id int) (any, adapter.ETag, error) {
	return resolveETagFrom(func(ctx context.Context) (any, error) { return h.client.Topology().GetVServerInfo(ctx, id, nil) })(ctx)
}

func (h *Handler) serveActionByStrRef(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind, status int, fn func(context.Context, string) error) {
	h.serveActionByStrRefResolve(w, r, requestID, pattern, openAPIID, kind, status, nil, fn)
}

func (h *Handler) serveActionByStrRefResolve(w *responseWriter, r *http.Request, requestID, pattern, openAPIID string, kind adapter.RefKind, status int, resolve etagResolver, fn func(context.Context, string) error) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	raw, _ := pathRef(pattern, r.URL.Path)
	executeWritePipeline(w, r, requestID, raw, WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		VerifyMAC: func(ref string) bool { _, ok := h.client.VerifyResourceRef(ref, kind); return ok },
		Resolve: func(ctx context.Context, ref string) (adapter.ETag, error) {
			id, ok := h.client.VerifyResourceRef(ref, kind)
			if !ok {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			if resolve == nil {
				if kind != adapter.RefKindTask {
					return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
				}
				_, tag, err := h.resolveTaskETag(ctx, id)
				return tag, err
			}
			_ = id
			_, tag, err := resolve(ctx)
			return tag, err
		},
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			id, ok := h.client.VerifyResourceRef(raw, kind)
			if !ok {
				return nil, "", "", "", nil, 0, &adapter.Error{Code: adapter.ErrNotFound, Message: "resource not found"}
			}
			if err := fn(ctx, id); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			outcome := adapter.OutcomeSucceeded
			if status == http.StatusAccepted {
				outcome = adapter.OutcomeAccepted
			}
			return map[string]any{"operation": string(desc.ID), "outcome": outcome}, "", outcome, adapter.GuaranteeAccepted, nil, status, nil
		},
	})
}

func serveActionPreview(pattern, openAPIID, action string, kind adapter.RefKind, isInt bool, resolve func(*Handler, context.Context, string) (any, adapter.ETag, error), risks []adapter.RiskItem, proposedFn func(*Handler, *responseWriter, *http.Request, string, string) (map[string]any, bool)) func(*Handler, *responseWriter, *http.Request, string) {
	return func(h *Handler, w *responseWriter, r *http.Request, requestID string) {
		desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
		raw, ok := pathRef(pattern, r.URL.Path)
		if !ok {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			return
		}
		var idStr string
		if isInt {
			id, ok := h.client.VerifyIntResourceRef(raw, kind)
			if !ok {
				WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
				return
			}
			idStr = string(rune(id))
			_ = idStr
		} else {
			id, ok := h.client.VerifyResourceRef(raw, kind)
			if !ok {
				WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
				return
			}
			idStr = id
		}
		proposed := map[string]any{"ref": raw, "action": action}
		if proposedFn != nil {
			p, ok := proposedFn(h, w, r, requestID, action)
			if !ok {
				return
			}
			proposed = p
		}
		release, ok := h.acquire(w, r, requestID)
		if !ok {
			return
		}
		defer release()
		cur, tag, err := resolve(h, r.Context(), idStr)
		if err != nil {
			h.writeOperationError(w, requestID, err)
			return
		}
		count := 1
		h.writePreviewCtx(r.Context(), w, requestID, desc, tag.HeaderValue(), cur, proposed, &count, risks, []string{"endpoint_application_not_verified_by_preview"})
	}
}

func serveTaskActionPreview(pattern, openAPIID, action string) func(*Handler, *responseWriter, *http.Request, string) {
	var risks []adapter.RiskItem
	if action == "delete" {
		risks = []adapter.RiskItem{{Code: "irreversible_delete", Message: "Deleting a task removes its configuration and history"}}
	}
	return serveActionPreview(pattern, openAPIID, action, adapter.RefKindTask, false, func(h *Handler, ctx context.Context, idStr string) (any, adapter.ETag, error) {
		return h.resolveTaskETag(ctx, idStr)
	}, risks, nil)
}

func servePolicyActionPreview(pattern, openAPIID, action string) func(*Handler, *responseWriter, *http.Request, string) {
	risks := []adapter.RiskItem{{Code: "subtree_impact", Message: "Policy changes may propagate to devices in the assigned group subtree"}}
	if action == "delete" || action == "delete_profile" {
		risks = append(risks, adapter.RiskItem{Code: "irreversible_delete", Message: "Deletion cannot be undone automatically"})
	}
	return serveActionPreview(pattern, openAPIID, action, adapter.RefKindPolicy, true, func(h *Handler, ctx context.Context, idStr string) (any, adapter.ETag, error) {
		// idStr carries the int ID encoded as a single rune by serveActionPreview.
		return h.resolvePolicyETag(ctx, int([]rune(idStr)[0]))
	}, risks, func(h *Handler, w *responseWriter, r *http.Request, requestID, act string) (map[string]any, bool) {
		proposed := map[string]any{"action": act}
		if act == "activate" && r.ContentLength > 0 {
			var body policyActiveBody
			if !h.decodeStrictBody(w, r, requestID, &body) {
				return nil, false
			}
			proposed["active"] = body.Active
		} else if act == "delete_profile" && r.ContentLength > 0 {
			var body policyProfileDeleteBody
			if !h.decodeStrictBody(w, r, requestID, &body) {
				return nil, false
			}
			proposed["name"] = body.Name
		}
		return proposed, true
	})
}
