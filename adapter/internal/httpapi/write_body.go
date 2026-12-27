package httpapi

import (
	"context"
	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"net/http"
	"time"
)

func (h *Handler) authorizeWrite(w *responseWriter, r *http.Request, requestID string, desc adapter.OperationDescriptor) bool {
	if policy := h.effectivePolicy(); policy != nil {
		if err := policy.Authorize(r.Context(), adapter.Intent{Operation: desc.ID, Impact: desc.Impact, TargetGeneration: h.client.TargetGeneration(), TargetCount: 1}); err != nil {
			WriteProblem(w, http.StatusForbidden, string(adapter.ErrForbidden), "Operation is not authorized", requestID, "", nil)
			return false
		}
	}
	return true
}

func (h *Handler) serveWriteBody(w *responseWriter, r *http.Request, requestID, openAPIID string, decode func() bool, mutate func(ctx context.Context) (any, int, error)) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	if !h.authorizeWrite(w, r, requestID, desc) {
		return
	}
	if !decode() {
		return
	}
	// POST-body reads (ImpactRead descriptors served via serveWriteBody):
	// a failed read has no ambiguous write outcome, so surface the honest
	// mapped problem instead of the write pipeline's outcome_unknown.
	if desc.Impact == adapter.ImpactRead {
		release, ok := h.acquire(w, r, requestID)
		if !ok {
			return
		}
		payload, status, err := mutate(r.Context())
		release()
		if err != nil {
			h.writeOperationError(w, requestID, err)
			return
		}
		if status == 0 {
			status = http.StatusOK
		}
		h.writeJSONResult(w, requestID, status, payload)
		return
	}
	executeWritePipeline(w, r, requestID, "", WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			payload, status, err := mutate(ctx)
			if err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return payload, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, status, nil
		},
	})
}

func (h *Handler) serveWritePreview(w *responseWriter, r *http.Request, requestID, openAPIID string, decode func() bool, proposed any) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	if !decode() {
		return
	}
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	h.writePreview(w, requestID, desc, "", nil, proposed, nil, nil, nil)
}
