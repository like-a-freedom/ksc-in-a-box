package httpapi

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func TestVerbPreservingPreviewMatching(t *testing.T) {
	dummy := func(*Handler, *responseWriter, *http.Request, string) {}
	routes := []route{
		{method: http.MethodPatch, path: "/v1/groups/{ref}", operationID: "updateGroup", serve: dummy},
		{method: http.MethodPatch, path: "/v1/groups/{ref}/preview", operationID: "previewUpdateGroup", serve: dummy},
		{method: http.MethodDelete, path: "/v1/groups/{ref}", operationID: "deleteGroup", serve: dummy},
		{method: http.MethodDelete, path: "/v1/groups/{ref}/preview", operationID: "previewDeleteGroup", serve: dummy},
	}

	patchExec, allowed := matchRouteFrom(routes, http.MethodPatch, "/v1/groups/grp_1_abc")
	if patchExec.operationID != "updateGroup" || patchExec.serve == nil || len(allowed) != 2 {
		t.Fatalf("PATCH exec got %+v allow=%v", patchExec, allowed)
	}
	patchPrev, _ := matchRouteFrom(routes, http.MethodPatch, "/v1/groups/grp_1_abc/preview")
	if patchPrev.operationID != "previewUpdateGroup" || patchPrev.serve == nil {
		t.Fatalf("PATCH preview got %+v", patchPrev)
	}
	delPrev, _ := matchRouteFrom(routes, http.MethodDelete, "/v1/groups/grp_1_abc/preview")
	if delPrev.operationID != "previewDeleteGroup" || delPrev.serve == nil {
		t.Fatalf("DELETE preview got %+v", delPrev)
	}
	wrong, allowed := matchRouteFrom(routes, http.MethodPost, "/v1/groups/grp_1_abc/preview")
	if wrong.serve != nil || len(allowed) != 2 {
		t.Fatalf("expected 405 with 2 allowed verbs for preview path, got %v (route=%+v)", allowed, wrong)
	}
}

func TestWritePipelineOracleSafePrecedenceAndAuditFailure(t *testing.T) {
	desc := adapter.OperationDescriptor{
		ID:                 "groups.update",
		OpenAPIOperationID: "updateGroup",
		Impact:             adapter.ImpactUpdate,
		Replay:             adapter.ReplayIdempotent,
		BlastRadius:        adapter.BlastRadiusTarget,
		Precondition:       adapter.PreconditionNativeRevision,
		Guarantee:          adapter.GuaranteePersisted,
		Duration:           adapter.DurationBounded,
		Secrets:            adapter.SecretsNone,
		Evidence:           adapter.EvidenceObserved,
	}
	currentETag, err := adapter.NewNativeRevisionETag("grp", "5")
	if err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&stderr, nil))

	newPol := func(allowUpdate bool, requireIfMatch bool) *adapter.CapabilityPolicy {
		impacts := []adapter.Impact{adapter.ImpactRead}
		var req []adapter.Impact
		if allowUpdate {
			impacts = append(impacts, adapter.ImpactUpdate)
		}
		if requireIfMatch {
			req = []adapter.Impact{adapter.ImpactUpdate}
		}
		p, err := adapter.NewCapabilityPolicy(adapter.CapabilityPolicyConfig{
			TargetGeneration:  "gen-1",
			AllowedImpacts:    impacts,
			RequireIfMatchFor: req,
		})
		if err != nil {
			t.Fatal(err)
		}
		return p
	}

	var mutateCalls atomic.Int32
	var auditCalls atomic.Int32
	var failAudit atomic.Bool

	exec := WritePipelineConfig{
		TargetGeneration: "gen-1",
		KSCAccount:       "lab-writer",
		Descriptor:       desc,
		Policy:           newPol(false, true),
		Logger:           logger,
		AuditSink: func(context.Context, adapter.AuditEvent) error {
			auditCalls.Add(1)
			if failAudit.Load() {
				return errors.New("disk full")
			}
			return nil
		},
		VerifyMAC: func(ref string) bool { return ref == "grp_1_valid" },
		Resolve: func(_ context.Context, ref string) (adapter.ETag, error) {
			if ref != "grp_1_valid" {
				return adapter.ETag{}, &adapter.Error{Code: adapter.ErrNotFound}
			}
			return currentETag, nil
		},
		Mutate: func(context.Context) (adapter.WriteOutcome[struct{}], int, error) {
			mutateCalls.Add(1)
			return adapter.WriteOutcome[struct{}]{
				Operation: desc.ID,
				Outcome:   adapter.OutcomeSucceeded,
				Guarantee: adapter.GuaranteePersisted,
				ETag:      `"rev:grp:6"`,
			}, http.StatusOK, nil
		},
	}

	run := func(cfg WritePipelineConfig, ref string, hdrs http.Header) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPatch, "/v1/groups/"+ref, nil)
		req.Header.Set("Content-Type", "application/json")
		for k, vals := range hdrs {
			for _, v := range vals {
				req.Header.Add(k, v)
			}
		}
		rec := httptest.NewRecorder()
		executeWritePipeline(rec, req, "req_test", ref, cfg)
		return rec
	}

	// 1. Disabled operation returns 403 BEFORE 428 even when If-Match is absent.
	if rec := run(exec, "grp_1_bad", http.Header{}); rec.Code != http.StatusForbidden {
		t.Fatalf("disabled op without If-Match: got %d, want 403", rec.Code)
	}

	// 2. Enabled op with mandatory If-Match returns 428 when header is missing.
	exec.Policy = newPol(true, true)
	if rec := run(exec, "grp_1_valid", http.Header{}); rec.Code != http.StatusPreconditionRequired {
		t.Fatalf("missing mandatory If-Match: got %d, want 428", rec.Code)
	}

	// 3. Invalid MAC with stale If-Match returns 404 (no 412 existence oracle!).
	if rec := run(exec, "grp_1_bad", http.Header{"If-Match": {`"rev:grp:1"`}}); rec.Code != http.StatusNotFound {
		t.Fatalf("bad MAC with stale If-Match: got %d, want 404", rec.Code)
	}

	// 4. Valid target with stale If-Match returns 412 and zero mutations.
	if rec := run(exec, "grp_1_valid", http.Header{"If-Match": {`"rev:grp:1"`}}); rec.Code != http.StatusPreconditionFailed {
		t.Fatalf("stale If-Match: got %d, want 412", rec.Code)
	}
	if mutateCalls.Load() != 0 {
		t.Fatal("mutate must not run on 412")
	}

	// 5. Idempotency-Key returns 400 before dispatch.
	if rec := run(exec, "grp_1_valid", http.Header{"Idempotency-Key": {"k1"}, "If-Match": {currentETag.HeaderValue()}}); rec.Code != http.StatusBadRequest {
		t.Fatalf("Idempotency-Key: got %d, want 400", rec.Code)
	}

	// 6. Valid If-Match succeeds even if post-dispatch AuditSink fails (logs audit_write_failed to stderr).
	failAudit.Store(true)
	rec := run(exec, "grp_1_valid", http.Header{"If-Match": {currentETag.HeaderValue()}})
	if rec.Code != http.StatusOK || mutateCalls.Load() != 1 {
		t.Fatalf("valid write with failed audit: code=%d mutate=%d", rec.Code, mutateCalls.Load())
	}
	if !strings.Contains(stderr.String(), "audit_write_failed") {
		t.Fatalf("expected audit_write_failed warning in stderr, got %s", stderr.String())
	}
}
