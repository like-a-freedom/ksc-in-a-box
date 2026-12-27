package httpapi

import (
	"context"
	"crypto/sha256"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/strictjson"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// HandlerConfig supplies the shared library client and HTTP boundary policy.
type HandlerConfig struct {
	Client             *adapter.Client
	BearerToken        string `json:"-"`
	MaxInFlight        int
	MaxQueue           int
	MaxBodyBytes       int64
	Policy             *adapter.CapabilityPolicy `json:"-"`
	AuditSink          adapter.AuditSink         `json:"-"`
	KSCAccount         string
	AsyncActionMaxWait time.Duration
	CleanupTimeout     time.Duration
	Logger             *slog.Logger
}

func (HandlerConfig) String() string     { return "httpapi.HandlerConfig{[REDACTED]}" }
func (c HandlerConfig) GoString() string { return c.String() }

// Handler serves the versioned REST API and unauthenticated process probes.
type Handler struct {
	client             *adapter.Client
	tokenDigest        [sha256.Size]byte
	inFlight           chan struct{}
	queue              chan struct{}
	maxBodyBytes       int64
	policy             *adapter.CapabilityPolicy
	auditSink          adapter.AuditSink
	kscAccount         string
	asyncActionMaxWait time.Duration
	cleanupTimeout     time.Duration
	logger             *slog.Logger
	readyMu            sync.RWMutex
	drain              chan struct{}
}

// NewHandler validates local configuration without making network calls.
func NewHandler(cfg HandlerConfig) (*Handler, error) {
	if cfg.Client == nil || cfg.Client.OperationTimeout() <= 0 || cfg.MaxInFlight < 1 || cfg.MaxQueue < 0 || cfg.MaxBodyBytes < 0 {
		return nil, errors.New("httpapi: client and valid concurrency limits are required")
	}
	if !validBearerToken(cfg.BearerToken) {
		return nil, errors.New("httpapi: invalid operator bearer token")
	}
	if cfg.MaxBodyBytes == 0 {
		cfg.MaxBodyBytes = 1 << 20
	}
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	cleanupTimeout := cfg.CleanupTimeout
	if cleanupTimeout <= 0 {
		cleanupTimeout = 3 * time.Second
	}
	h := &Handler{
		client:      cfg.Client,
		tokenDigest: bearerDigest(cfg.BearerToken),
		// These channels represent independent in-flight permits and queued admission slots.
		inFlight:           make(chan struct{}, cfg.MaxInFlight),
		queue:              make(chan struct{}, cfg.MaxQueue),
		maxBodyBytes:       cfg.MaxBodyBytes,
		policy:             cfg.Policy,
		auditSink:          cfg.AuditSink,
		kscAccount:         cfg.KSCAccount,
		asyncActionMaxWait: cfg.AsyncActionMaxWait,
		cleanupTimeout:     cleanupTimeout,
		logger:             cfg.Logger,
	}
	h.drain = make(chan struct{})
	return h, nil
}

// SetReady stops new admission and wakes every queued request on drain.
func (h *Handler) SetReady(ready bool) {
	h.readyMu.Lock()
	defer h.readyMu.Unlock()
	select {
	case <-h.drain:
		if ready {
			h.drain = make(chan struct{})
		}
	default:
		if !ready {
			close(h.drain)
		}
	}
}

func (h *Handler) drainSignal() <-chan struct{} {
	h.readyMu.RLock()
	defer h.readyMu.RUnlock()
	return h.drain
}

func (h *Handler) ready() bool {
	select {
	case <-h.drainSignal():
		return false
	default:
		return true
	}
}

type route struct {
	method, path, operationID string
	acceptsQuery              bool
	serve                     func(*Handler, *responseWriter, *http.Request, string)
}

// Use one list for dispatch, safe telemetry and OpenAPI parity tests.
func businessRoutes() []route {
	routes := []route{
		{method: http.MethodGet, path: "/v1/devices/fields", operationID: "listDeviceFields", acceptsQuery: true, serve: (*Handler).serveFields},
		{method: http.MethodGet, path: "/v1/groups/roots", operationID: "listGroupRoots", serve: (*Handler).serveRoots},
		{method: http.MethodPost, path: "/v1/devices/search", operationID: "searchDevices", serve: (*Handler).serveDeviceSearch},
		{method: http.MethodPost, path: "/v1/devices/move", operationID: "moveDevices", serve: (*Handler).serveDevicesMove},
		{method: http.MethodPost, path: "/v1/devices/move/preview", operationID: "previewMoveDevices", serve: (*Handler).serveDevicesMovePreview},
		{method: http.MethodPost, path: "/v1/groups", operationID: "createGroup", serve: (*Handler).serveGroupCreate},
		{method: http.MethodPost, path: "/v1/groups/preview", operationID: "previewCreateGroup", serve: (*Handler).serveGroupCreatePreview},
		{method: http.MethodGet, path: "/v1/groups/{ref}/children", operationID: "listGroupChildren", serve: (*Handler).serveGroupChildren},
		{method: http.MethodGet, path: "/v1/groups/{ref}", operationID: "getGroup", serve: (*Handler).serveGroupGet},
		{method: http.MethodPatch, path: "/v1/groups/{ref}", operationID: "updateGroup", serve: (*Handler).serveGroupUpdate},
		{method: http.MethodPatch, path: "/v1/groups/{ref}/preview", operationID: "previewUpdateGroup", serve: (*Handler).serveGroupUpdatePreview},
		{method: http.MethodDelete, path: "/v1/groups/{ref}", operationID: "deleteGroup", serve: (*Handler).serveGroupDelete},
		{method: http.MethodDelete, path: "/v1/groups/{ref}/preview", operationID: "previewDeleteGroup", serve: (*Handler).serveGroupDeletePreview},
		{method: http.MethodGet, path: "/v1/devices/{ref}", operationID: "getDevice", serve: (*Handler).serveDevice},
		{method: http.MethodPatch, path: "/v1/devices/{ref}", operationID: "updateDevice", serve: (*Handler).serveDeviceUpdate},
		{method: http.MethodPatch, path: "/v1/devices/{ref}/preview", operationID: "previewUpdateDevice", serve: (*Handler).serveDeviceUpdatePreview},
		{method: http.MethodDelete, path: "/v1/devices/{ref}", operationID: "deleteDevice", serve: (*Handler).serveDeviceDelete},
		{method: http.MethodDelete, path: "/v1/devices/{ref}/preview", operationID: "previewDeleteDevice", serve: (*Handler).serveDeviceDeletePreview},
		{method: http.MethodPost, path: "/v1/devices/{ref}/wol", operationID: "sendDeviceWol", serve: (*Handler).serveDeviceWOL},
		{method: http.MethodPost, path: "/v1/devices/{ref}/wol/preview", operationID: "previewSendDeviceWol", serve: (*Handler).serveDeviceWOLPreview},
	}
	routes = append(routes, w1ExtRoutes()...)
	routes = append(routes, w1ClosureRoutes()...)
	routes = append(routes, w2To4Routes()...)
	routes = append(routes, w2ClosureRoutes()...)
	routes = append(routes, w3ClosureRoutes()...)
	routes = append(routes, w4ClosureRoutes()...)
	routes = append(routes, w5ClosureRoutes()...)
	routes = append(routes, accessClosureRoutes()...)
	routes = append(routes, serverClosureRoutes()...)
	routes = append(routes, w1RemainderRoutes()...)
	routes = append(routes, w5To6Routes()...)
	routes = append(routes, serverRoutes()...)
	return routes
}

// ServeHTTP routes probes before bearer authentication and secures every /v1 path.
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx, trace := telemetry.Start(r.Context(), h.logger)
	requestID := trace.RequestID
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Request-ID", requestID)
	tracked := &responseWriter{ResponseWriter: w, trace: trace}
	matched, allowed := matchRouteFrom(businessRoutes(), r.Method, r.URL.Path)
	defer h.logCompletion(ctx, r.Method, matched, tracked, start)
	if matched.operationID == "probe" {
		status := http.StatusOK
		if r.URL.Path == "/readyz" && !h.ready() {
			status = http.StatusServiceUnavailable
		}
		if r.Method != http.MethodGet {
			w.Header().Set("Allow", http.MethodGet)
			status = http.StatusMethodNotAllowed
		}
		tracked.WriteHeader(status)
		return
	}
	if r.URL.Path != "/v1" && !strings.HasPrefix(r.URL.Path, "/v1/") {
		WriteProblem(tracked, http.StatusNotFound, "not_found", "Resource not found", requestID, "", nil)
		return
	}
	opTimeout := h.client.OperationTimeout()
	if matched.operationID == "deleteGroup" && h.asyncActionMaxWait > opTimeout {
		opTimeout = h.asyncActionMaxWait
	}
	opCtx, cancel := context.WithDeadline(ctx, start.Add(opTimeout))
	defer cancel()
	r = r.WithContext(opCtx)
	// Per-request write deadline replaces global http.Server.WriteTimeout so
	// future async actions can use Prefer: wait without breaking ordinary routes.
	_ = http.NewResponseController(w).SetWriteDeadline(start.Add(opTimeout + h.cleanupTimeout + 5*time.Second))
	if !h.authorized(r) {
		extra := make(http.Header)
		extra.Set("WWW-Authenticate", `Bearer realm="ksc-api-adapter"`)
		WriteProblem(tracked, http.StatusUnauthorized, "unauthorized", "Authentication required", requestID, "", extra)
		return
	}
	if !h.ready() {
		h.writeOperationError(tracked, requestID, errDraining)
		return
	}
	if len(allowed) == 0 {
		WriteProblem(tracked, http.StatusNotFound, "not_found", "Resource not found", requestID, "", nil)
		return
	}
	if matched.serve == nil {
		extra := make(http.Header)
		extra.Set("Allow", strings.Join(allowed, ", "))
		WriteProblem(tracked, http.StatusMethodNotAllowed, "method_not_allowed", "Method not allowed", requestID, "", extra)
		return
	}
	if len(r.Header.Values("Idempotency-Key")) != 0 {
		WriteProblem(tracked, http.StatusBadRequest, string(adapter.ErrUnsupportedHeader), "Idempotency-Key is not supported by this stateless adapter", requestID, "", nil)
		return
	}
	if !matched.acceptsQuery && validateEmptyQuery(r.URL) != nil {
		WriteProblem(tracked, http.StatusUnprocessableEntity, "invalid_query", "Query parameters are not supported", requestID, "query", nil)
		return
	}
	matched.serve(h, tracked, r, requestID)
}

func (h *Handler) serveRoots(tracked *responseWriter, r *http.Request, requestID string) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		WriteProblem(tracked, http.StatusUnprocessableEntity, "invalid_request", "Root discovery does not accept a body", requestID, "", nil)
		return
	}
	release, ok := h.acquire(tracked, r, requestID)
	if !ok {
		return
	}
	defer release()
	page, err := h.client.Groups().Roots(r.Context())
	if err != nil {
		h.writeOperationErrorWithWarnings(tracked, requestID, err, page.Warnings)
		return
	}
	if err := renderRoots(tracked, page, requestID); err != nil {
		tracked.writeError = true
	}
}

var (
	errDraining  = errors.New("httpapi: service draining")
	errSaturated = errors.New("httpapi: service saturated")
)

func (h *Handler) acquire(w http.ResponseWriter, r *http.Request, requestID string) (func(), bool) {
	if err := h.admit(r.Context()); err != nil {
		h.writeOperationError(w, requestID, err)
		return nil, false
	}
	return func() { <-h.inFlight }, true
}

// Finish waiting and return the queue slot before writing any HTTP response.
func (h *Handler) admit(ctx context.Context) error {
	drain := h.drainSignal()
	check := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		select {
		case <-drain:
			return errDraining
		default:
			return nil
		}
	}
	if err := check(); err != nil {
		return err
	}
	select {
	case h.inFlight <- struct{}{}:
	default:
		select {
		case h.queue <- struct{}{}:
		default:
			return errSaturated
		}
		start := time.Now()
		defer func() {
			<-h.queue
			if trace := telemetry.From(ctx); trace != nil {
				trace.Queue += time.Since(start)
			}
		}()
		select {
		case h.inFlight <- struct{}{}:
		case <-ctx.Done():
			return ctx.Err()
		case <-drain:
			return errDraining
		}
	}
	// A permit can become available at the same instant as cancellation.
	if err := check(); err != nil {
		<-h.inFlight
		return err
	}
	return nil
}

func (h *Handler) writeOperationError(w http.ResponseWriter, requestID string, err error) {
	h.writeOperationErrorWithWarnings(w, requestID, err, nil)
}

func (h *Handler) writeOperationErrorWithWarnings(w http.ResponseWriter, requestID string, err error, warnings []adapter.Warning) {
	var operationError *adapter.Error
	hasAPIError := errors.As(err, &operationError)
	if len(warnings) == 0 && hasAPIError {
		warnings = operationError.Warnings
	}
	status, code, title := operationProblem(err)
	extra := http.Header(nil)
	if (status == http.StatusServiceUnavailable && code != string(adapter.ErrCanceled)) || status == http.StatusTooManyRequests {
		delay := time.Second
		if hasAPIError && operationError.RetryAfter > 0 {
			delay = operationError.RetryAfter
		}
		extra = retryAfter(delay)
	}
	writeProblem(w, status, code, title, requestID, operationErrorPath(err), renderWarningsWithRequestID(warnings, requestID), extra)
}

func operationProblem(err error) (int, string, string) {
	var apiErr *adapter.Error
	if errors.As(err, &apiErr) {
		switch apiErr.Code {
		case adapter.ErrUnsupportedHeader, adapter.ErrInvalidHeader:
			return http.StatusBadRequest, string(apiErr.Code), "Request header is invalid or unsupported"
		case adapter.ErrConflict:
			return http.StatusConflict, string(apiErr.Code), "Operation conflicts with current resource state"
		case adapter.ErrPreconditionFailed:
			return http.StatusPreconditionFailed, string(apiErr.Code), "Resource changed since it was read"
		case adapter.ErrPreconditionRequired:
			return http.StatusPreconditionRequired, string(apiErr.Code), "If-Match header is required for this operation"
		case adapter.ErrOutcomeUnknown:
			return http.StatusBadGateway, string(apiErr.Code), "Write outcome could not be confirmed"
		case adapter.ErrForbidden:
			return http.StatusForbidden, string(adapter.ErrForbidden), "Operation is not authorized"
		case adapter.ErrNotFound:
			return http.StatusNotFound, string(adapter.ErrNotFound), "Resource not found"
		case adapter.ErrInvalidRequest, adapter.ErrInvalidReference, adapter.ErrUnsupportedField:
			return http.StatusUnprocessableEntity, string(apiErr.Code), "Request is invalid"
		case adapter.ErrInternalError, adapter.ErrInvalidConfiguration:
			return http.StatusInternalServerError, string(adapter.ErrInternalError), "The operation failed"
		case adapter.ErrUnavailable:
			return http.StatusServiceUnavailable, string(adapter.ErrUnavailable), "KSC is temporarily unavailable"
		case adapter.ErrBudgetExceeded:
			return http.StatusTooManyRequests, string(adapter.ErrBudgetExceeded), "Operation budget exceeded"
		case adapter.ErrCanceled:
			return http.StatusServiceUnavailable, string(adapter.ErrCanceled), "Request was canceled"
		case adapter.ErrTimeout:
			return http.StatusGatewayTimeout, "upstream_timeout", "Operation deadline exceeded"
		default:
			return http.StatusBadGateway, string(adapter.ErrUpstreamError), "The KSC operation failed"
		}
	}
	if errors.Is(err, errSaturated) {
		return http.StatusServiceUnavailable, "service_saturated", "Service is temporarily at capacity"
	}
	if errors.Is(err, errDraining) || errors.Is(err, adapter.ErrClosed) {
		return http.StatusServiceUnavailable, "service_draining", "Service is shutting down"
	}
	if errors.Is(err, context.Canceled) {
		return http.StatusServiceUnavailable, string(adapter.ErrCanceled), "Request was canceled"
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return http.StatusGatewayTimeout, "upstream_timeout", "Operation deadline exceeded"
	}
	return http.StatusInternalServerError, string(adapter.ErrInternalError), "The operation failed"
}

func operationErrorPath(err error) string {
	var apiErr *adapter.Error
	if errors.As(err, &apiErr) {
		return apiErr.Path
	}
	var validationErr *strictjson.ValidationError
	if errors.As(err, &validationErr) {
		return validationErr.Path
	}
	return ""
}

func validateEmptyQuery(u *url.URL) error {
	if u.RawQuery == "" && !u.ForceQuery {
		return nil
	}
	values, err := url.ParseQuery(u.RawQuery)
	if err != nil || len(values) != 0 {
		return errors.New("httpapi: query parameters are not supported")
	}
	return nil
}

func retryAfter(delay time.Duration) http.Header {
	header := make(http.Header)
	seconds := delay / time.Second
	if delay%time.Second != 0 {
		seconds++
	}
	header.Set("Retry-After", strconv.FormatInt(max(1, int64(seconds)), 10))
	return header
}

func (h *Handler) logCompletion(ctx context.Context, method string, matched route, w *responseWriter, started time.Time) {
	trace := w.trace
	switch method {
	case "GET", "POST", "HEAD", "OPTIONS", "PUT", "PATCH", "DELETE":
	default:
		method = "other"
	}
	outcome := "success"
	switch {
	case w.writeError || w.status == 0 || w.status >= 500:
		outcome = "failed"
	case w.status >= 400:
		outcome = "rejected"
	case trace.Coverage == string(adapter.CoveragePartial):
		outcome = "partial"
	}
	logger := h.logger.With("request_id", trace.RequestID, "trace_id", trace.TraceID(), "operation", matched.operationID)
	if trace.Cleanup == "unconfirmed" {
		logger.WarnContext(ctx, "ksc_cleanup_unconfirmed", "cleanup", trace.Cleanup)
	}
	if w.status == 401 || w.status == 403 {
		logger.WarnContext(ctx, "access_denied", "status", w.status)
	}
	logger.InfoContext(ctx, "http_request_completed",
		"method", method, "route", matched.path, "status", w.status, "outcome", outcome, "coverage", trace.Coverage, "returned", trace.Returned,
		"duration_ms", time.Since(started).Milliseconds(), "queue_ms", trace.Queue.Milliseconds(), "rpc_count", trace.RPCs,
		"cleanup", trace.Cleanup, "error_code", trace.ErrorCode, "response_write_error", w.writeError)
}

type responseWriter struct {
	http.ResponseWriter
	trace      *telemetry.Trace
	status     int
	writeError bool
}

func (w *responseWriter) WriteHeader(status int) {
	if w.status == 0 {
		w.status = status
		w.ResponseWriter.WriteHeader(status)
	}
}

func (w *responseWriter) Write(body []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	n, err := w.ResponseWriter.Write(body)
	if err != nil {
		w.writeError = true
	}
	return n, err
}
