package httpapi

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// WritePipelineConfig defines the domain callbacks for one mutating HTTP operation.
type WritePipelineConfig struct {
	TargetGeneration   string
	KSCAccount         string
	CallerIdentity     string
	IsBulk             bool
	AsyncActionMaxWait time.Duration
	Descriptor         adapter.OperationDescriptor
	Policy             *adapter.CapabilityPolicy
	AuditSink          adapter.AuditSink
	Logger             *slog.Logger
	VerifyMAC          func(ref string) bool
	Resolve            func(ctx context.Context, ref string) (adapter.ETag, error)
	CheckState         func(ctx context.Context, ref string) error
	// TargetCountOverride allows bulk routes to set the real target count.
	TargetCount int
	// ResolveErrorStatus overrides the status returned when Mutate fails with a
	// domain error (for example 409 Conflict for non-empty group delete).
	Mutate func(ctx context.Context) (adapter.WriteOutcome[struct{}], int, error)
	// MutateAny supports typed WriteOutcome[T] and BulkWriteOutcome payloads.
	MutateAny func(ctx context.Context, effectiveWait time.Duration) (payload any, etag string, outcome adapter.Outcome, guarantee adapter.Guarantee, reconcile *adapter.ReconcileHint, status int, err error)
}

// matchRouteFrom matches exact static paths (including /preview and /search)
// ahead of dynamic {ref} patterns, and collects every HTTP method sharing the
// winning path pattern.
func matchRouteFrom(routes []route, method, path string) (matched route, allowed []string) {
	if m, methods, ok := matchByKind(routes, method, path, false); ok {
		return m, methods
	}
	if m, methods, ok := matchByKind(routes, method, path, true); ok {
		return m, methods
	}
	if path == "/livez" || path == "/readyz" {
		return route{method: http.MethodGet, path: path, operationID: "probe"}, []string{http.MethodGet}
	}
	return route{path: "unmatched", operationID: "unmatched"}, nil
}

func isDynamicPattern(pattern string) bool {
	return strings.Contains(pattern, "{")
}

func placeholderCount(pattern string) int {
	return strings.Count(pattern, "{")
}

func matchByKind(routes []route, method, path string, wantDynamic bool) (route, []string, bool) {
	var firstPathMatch route
	var exactMatch route
	bestPlaceholders := -1
	hasPath := false
	hasExact := false
	var allowed []string
	for _, r := range routes {
		isDynamic := isDynamicPattern(r.path)
		if isDynamic != wantDynamic || !pathMatches(r.path, path) {
			continue
		}
		ph := placeholderCount(r.path)
		if !hasPath || ph < bestPlaceholders {
			bestPlaceholders = ph
			firstPathMatch = r
			hasPath = true
			allowed = []string{r.method}
			hasExact = false
			if r.method == method {
				exactMatch = r
				hasExact = true
			}
			continue
		}
		if ph > bestPlaceholders {
			continue
		}
		allowed = append(allowed, r.method)
		if r.method == method && !hasExact {
			exactMatch = r
			hasExact = true
		}
	}
	if !hasPath {
		return route{}, nil, false
	}
	if hasExact {
		return exactMatch, allowed, true
	}
	// Clear serve so callers emit 405 with Allow.
	firstPathMatch.serve = nil
	return firstPathMatch, allowed, true
}

func pathMatches(pattern, actual string) bool {
	if pattern == actual {
		return true
	}
	if !isDynamicPattern(pattern) {
		return false
	}
	pSegs := strings.Split(pattern, "/")
	aSegs := strings.Split(actual, "/")
	if len(pSegs) != len(aSegs) {
		return false
	}
	for i, ps := range pSegs {
		as := aSegs[i]
		if len(ps) >= 3 && ps[0] == '{' && ps[len(ps)-1] == '}' {
			if as == "" {
				return false
			}
			// Static /preview segments must never be captured as a trailing dynamic param.
			if i == len(pSegs)-1 && as == "preview" {
				return false
			}
			continue
		}
		if ps != as {
			return false
		}
	}
	return true
}

// executeWritePipeline enforces the oracle-safe precedence from full-contract.md §4:
// control headers (400) -> CapabilityPolicy (403) -> mandatory If-Match (428) ->
// MAC verification (404) -> resolve + object scope (404) -> If-Match check (412) ->
// domain state check (409) -> mutate -> audit (logging audit_write_failed on error
// without altering a confirmed KSC outcome).
func executeWritePipeline(w http.ResponseWriter, r *http.Request, requestID, ref string, cfg WritePipelineConfig) {
	ctx := r.Context()
	tr := telemetry.From(ctx)
	traceID := ""
	if tr != nil {
		traceID = tr.TraceID()
	}
	targetCount := 0
	if ref != "" {
		targetCount = 1
	}
	if cfg.TargetCount > 0 {
		targetCount = cfg.TargetCount
	}
	emitAudit := func(outcome adapter.Outcome, guarantee adapter.Guarantee, status int, code adapter.ErrorCode) {
		if tr != nil {
			tr.SetWriteMeta(string(cfg.Descriptor.Impact), string(guarantee), string(cfg.Descriptor.Precondition), string(outcome), targetCount)
		}
		if cfg.AuditSink == nil {
			return
		}
		ev := adapter.AuditEvent{
			Time:           time.Now().UTC(),
			RequestID:      requestID,
			TraceID:        traceID,
			OperationID:    cfg.Descriptor.ID,
			Impact:         cfg.Descriptor.Impact,
			KSCAccount:     cfg.KSCAccount,
			CallerIdentity: cfg.CallerIdentity,
			TargetRefs:     nonEmptySlice(ref),
			Outcome:        outcome,
			Guarantee:      guarantee,
			HTTPStatus:     status,
			ErrorCode:      code,
		}
		if err := cfg.AuditSink(context.WithoutCancel(ctx), ev); err != nil && cfg.Logger != nil {
			cfg.Logger.WarnContext(ctx, "audit_write_failed", "request_id", requestID, "operation_id", string(cfg.Descriptor.ID))
		}
	}

	// Step 4: control headers (400).
	ifMatch, hasIfMatch, requestedWait, hdrErr := checkControlHeaders(r.Header, cfg.Descriptor, cfg.IsBulk)
	if hdrErr != nil {
		status := http.StatusBadRequest
		WriteProblem(w, status, string(hdrErr.Code), hdrErr.Message, requestID, "", nil)
		emitAudit(adapter.OutcomeRejected, "", status, hdrErr.Code)
		return
	}

	// Step 5: operation-level CapabilityPolicy (403) BEFORE 428 and MAC verification.
	intent := adapter.Intent{
		Operation:        cfg.Descriptor.ID,
		Impact:           cfg.Descriptor.Impact,
		TargetGeneration: cfg.TargetGeneration,
		TargetCount:      1,
	}
	if cfg.Policy == nil || cfg.Policy.Authorize(ctx, intent) != nil {
		WriteProblem(w, http.StatusForbidden, string(adapter.ErrForbidden), "Operation is not authorized", requestID, "", nil)
		emitAudit(adapter.OutcomeRejected, "", http.StatusForbidden, adapter.ErrForbidden)
		return
	}

	// Step 6: mandatory If-Match policy (428) on single-target routes.
	if !cfg.IsBulk && cfg.Policy.RequiresIfMatch(cfg.Descriptor) && !hasIfMatch {
		WriteProblem(w, http.StatusPreconditionRequired, string(adapter.ErrPreconditionRequired), "If-Match header is required for this operation", requestID, "", nil)
		emitAudit(adapter.OutcomeRejected, "", http.StatusPreconditionRequired, adapter.ErrPreconditionRequired)
		return
	}

	// Step 9: MAC verification (404 conceals invalid tags behind missing/inaccessible status).
	if cfg.VerifyMAC != nil && !cfg.VerifyMAC(ref) {
		WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
		emitAudit(adapter.OutcomeRejected, "", http.StatusNotFound, adapter.ErrNotFound)
		return
	}

	// Step 10: resolve target and verify object scope (404).
	var currentETag adapter.ETag
	if cfg.Resolve != nil {
		var err error
		currentETag, err = cfg.Resolve(ctx, ref)
		if err != nil {
			WriteProblem(w, http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found", requestID, "", nil)
			emitAudit(adapter.OutcomeRejected, "", http.StatusNotFound, adapter.ErrNotFound)
			return
		}
	} else if hasIfMatch {
		WriteProblem(w, http.StatusPreconditionFailed, string(adapter.ErrPreconditionFailed), "Precondition cannot be evaluated for this resource", requestID, "", nil)
		emitAudit(adapter.OutcomeRejected, "", http.StatusPreconditionFailed, adapter.ErrPreconditionFailed)
		return
	} else if cfg.Descriptor.Precondition != adapter.PreconditionNone {
		WriteProblem(w, http.StatusInternalServerError, string(adapter.ErrInternalError), "Missing target resolver for precondition check", requestID, "", nil)
		emitAudit(adapter.OutcomeRejected, "", http.StatusInternalServerError, adapter.ErrInternalError)
		return
	}

	// Step 11: evaluate If-Match strictly AFTER step 10 (no 412 existence oracle).
	if hasIfMatch && !currentETag.Equal(ifMatch) {
		WriteProblem(w, http.StatusPreconditionFailed, string(adapter.ErrPreconditionFailed), "Resource changed since it was read", requestID, "", nil)
		emitAudit(adapter.OutcomeRejected, "", http.StatusPreconditionFailed, adapter.ErrPreconditionFailed)
		return
	}

	// Step 12: domain state precondition check (409).
	if cfg.CheckState != nil {
		if err := cfg.CheckState(ctx, ref); err != nil {
			msg := "Operation conflicts with current resource state"
			var apiErr *adapter.Error
			if errors.As(err, &apiErr) && apiErr.Message != "" {
				msg = apiErr.Message
			}
			WriteProblem(w, http.StatusConflict, string(adapter.ErrConflict), msg, requestID, "", nil)
			emitAudit(adapter.OutcomeRejected, "", http.StatusConflict, adapter.ErrConflict)
			return
		}
	}

	// Apply Preference-Applied header for async_action operations.
	var effWait time.Duration
	if cfg.Descriptor.Duration == adapter.DurationAsyncAction {
		effWait = effectiveAsyncWait(requestedWait, cfg.Descriptor.MaxWait, cfg.AsyncActionMaxWait)
		if effWait > 0 {
			secs := int(effWait.Seconds())
			if secs > 0 {
				w.Header().Set("Preference-Applied", "wait="+strconv.Itoa(secs))
			}
		}
	}

	// Step 13: dispatch mutation and report honest outcome.
	var (
		payload   any
		etag      string
		resOut    adapter.Outcome
		guarantee adapter.Guarantee
		reconcile *adapter.ReconcileHint
		status    int
		err       error
	)
	if cfg.MutateAny != nil {
		payload, etag, resOut, guarantee, reconcile, status, err = cfg.MutateAny(ctx, effWait)
	} else {
		var outcome adapter.WriteOutcome[struct{}]
		outcome, status, err = cfg.Mutate(ctx)
		payload = outcome
		etag = outcome.ETag
		resOut = outcome.Outcome
		guarantee = outcome.Guarantee
		reconcile = outcome.Reconcile
	}
	if err != nil {
		var apiErr *adapter.Error
		if errors.As(err, &apiErr) {
			switch apiErr.Code {
			case adapter.ErrConflict:
				WriteProblem(w, http.StatusConflict, string(apiErr.Code), apiErr.Message, requestID, "", nil)
				emitAudit(adapter.OutcomeRejected, "", http.StatusConflict, apiErr.Code)
				return
			case adapter.ErrPreconditionFailed:
				WriteProblem(w, http.StatusPreconditionFailed, string(apiErr.Code), apiErr.Message, requestID, "", nil)
				emitAudit(adapter.OutcomeRejected, "", http.StatusPreconditionFailed, apiErr.Code)
				return
			case adapter.ErrNotFound:
				WriteProblem(w, http.StatusNotFound, string(apiErr.Code), apiErr.Message, requestID, "", nil)
				emitAudit(adapter.OutcomeRejected, "", http.StatusNotFound, apiErr.Code)
				return
			case adapter.ErrInvalidRequest, adapter.ErrInvalidReference:
				WriteProblem(w, http.StatusBadRequest, string(apiErr.Code), apiErr.Message, requestID, "", nil)
				emitAudit(adapter.OutcomeRejected, "", http.StatusBadRequest, apiErr.Code)
				return
			case adapter.ErrForbidden:
				WriteProblem(w, http.StatusForbidden, string(apiErr.Code), apiErr.Message, requestID, "", nil)
				emitAudit(adapter.OutcomeRejected, "", http.StatusForbidden, apiErr.Code)
				return
			}
		}
		code := adapter.ErrOutcomeUnknown
		httpStatus := http.StatusBadGateway
		if errors.Is(err, context.DeadlineExceeded) {
			httpStatus = http.StatusGatewayTimeout
		}
		WriteOutcomeProblem(w, httpStatus, string(code), "Write outcome could not be confirmed", requestID, adapter.OutcomeUnknown, "reconcile", reconcile, nil)
		emitAudit(adapter.OutcomeUnknown, "", httpStatus, code)
		return
	}
	if resOut == adapter.OutcomeUnknown {
		WriteOutcomeProblem(w, http.StatusBadGateway, string(adapter.ErrOutcomeUnknown), "Write outcome is unknown", requestID, adapter.OutcomeUnknown, "reconcile", reconcile, nil)
		emitAudit(adapter.OutcomeUnknown, "", http.StatusBadGateway, adapter.ErrOutcomeUnknown)
		return
	}
	if status == 0 {
		status = http.StatusOK
	}
	if err := renderWriteOutcome(w, status, etag, "", payload); err != nil {
		if tracked, ok := w.(*responseWriter); ok {
			tracked.writeError = true
		}
	}
	emitAudit(resOut, guarantee, status, "")
}

func nonEmptySlice(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}
