package httpapi

import (
	"context"
	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"net/http"
	"time"
)

func (h *Handler) serveMutateNoRef(w *responseWriter, r *http.Request, requestID, openAPIID string, fn func(context.Context) error) {
	desc, _ := adapter.LookupDescriptorByOpenAPIID(openAPIID)
	executeWritePipeline(w, r, requestID, "", WritePipelineConfig{
		TargetGeneration: h.client.TargetGeneration(), KSCAccount: h.kscAccount,
		Descriptor: desc, Policy: h.effectivePolicy(), AuditSink: h.auditSink, Logger: h.logger,
		MutateAny: func(ctx context.Context, _ time.Duration) (any, string, adapter.Outcome, adapter.Guarantee, *adapter.ReconcileHint, int, error) {
			if err := fn(ctx); err != nil {
				return nil, "", "", "", nil, 0, err
			}
			return map[string]any{"operation": string(desc.ID), "outcome": adapter.OutcomeSucceeded}, "", adapter.OutcomeSucceeded, adapter.GuaranteeAccepted, nil, http.StatusOK, nil
		},
	})
}
