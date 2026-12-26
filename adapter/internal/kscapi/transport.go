package kscapi

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/endpoint"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// Clock supplies the time source used for session lifetime decisions.
type Clock func() time.Time

// TransportConfig fixes the destination, trust roots, session policy and
// credential source for a native KSC client.
type TransportConfig struct {
	Endpoint       string
	RootCAs        *x509.CertPool
	IdleLimit      time.Duration
	MaxSessionAge  time.Duration
	CleanupTimeout time.Duration
	Now            Clock
	Credentials    func(context.Context) (account, password string, err error)
	TOTP           func(context.Context) (string, error)
}

type rpcResult struct {
	attempted bool
	envelope  Envelope
	sessionID string
	challenge string
}

// Client owns one verified-TLS connection pool and one explicit KSC session.
// Its owner serializes whole operations, including traversal and cleanup.
type Client struct {
	cfg        TransportConfig
	endpoint   string
	transport  *http.Transport
	httpClient *http.Client

	sessionID      string
	account        string
	createdAt      time.Time
	lastUsedAt     time.Time
	passwordReject bool

	// Only forced retirement can race the operation owner.
	cleanupMu   sync.Mutex
	stopCleanup context.CancelFunc
	retired     bool
}

// Never inspect the account or session ID when formatting a live client.
func (*Client) String() string     { return "kscapi.Client{[REDACTED]}" }
func (c *Client) GoString() string { return c.String() }

// NewClient creates a transport that verifies both the KSC certificate chain
// and hostname, refuses proxy environment settings, and never follows redirects.
func NewClient(cfg TransportConfig) (*Client, error) {
	origin, err := endpoint.Origin(cfg.Endpoint)
	if err != nil || cfg.RootCAs == nil || cfg.IdleLimit <= 0 || cfg.MaxSessionAge <= 0 || cfg.CleanupTimeout <= 0 || cfg.Credentials == nil {
		return nil, ErrInvalidTransportCfg
	}
	if cfg.Now == nil {
		cfg.Now = time.Now
	}
	cfg.RootCAs = cfg.RootCAs.Clone()
	transport := &http.Transport{
		Proxy:                 nil,
		TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: cfg.RootCAs},
		MaxIdleConns:          1,
		MaxIdleConnsPerHost:   1,
		MaxConnsPerHost:       1,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}
	return &Client{
		cfg:        cfg,
		endpoint:   origin,
		transport:  transport,
		httpClient: &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

// NewAsyncActionRunner returns an isolated single-connection action poller
// targeting the client's verified KSC origin and trust roots.
func (c *Client) NewAsyncActionRunner() *AsyncActionRunner {
	return NewAsyncActionRunner(AsyncActionConfig{
		Endpoint:       c.endpoint,
		RootCAs:        c.cfg.RootCAs,
		CleanupTimeout: c.cfg.CleanupTimeout,
	})
}

// call starts or reuses a session only before an accessor has been acquired.
// Only explicit scalar and metadata reads may be replayed after expiry.
func (c *Client) call(ctx context.Context, budget *Budget, traceID [16]byte, rpc rpcRequest) (rpcResult, error) {
	policy, ok := lookupMethodPolicy(rpc.method)
	if !ok {
		return rpcResult{}, transportErr(rpc.method, "validation", false, ErrInvalidTransportCfg)
	}
	if policy.replayUnsafe {
		rpc.replayUnsafe = true
	}
	if !budget.valid() {
		return rpcResult{}, transportErr(rpc.method, "budget", false, ErrInvalidBudget)
	}
	if c.passwordReject {
		return rpcResult{}, &TransportError{Method: MethodStartSession, Phase: "authentication", AuthKind: AuthPasswordRejected, Err: ErrUnexpectedStatus}
	}
	rpc.phase = "request"
	for {
		if err := ctx.Err(); err != nil {
			return rpcResult{}, transportErr(rpc.method, "admission", false, err)
		}
		if err := c.ensureSession(ctx, budget, traceID); err != nil {
			return rpcResult{}, err
		}
		rpc.sessionID = c.sessionID
		result, err := c.doRPC(ctx, budget, traceID, rpc)
		if err == nil {
			c.lastUsedAt = c.cfg.Now()
			return result, nil
		}
		if rpc.replayUnsafe || transportAuthKind(err) != AuthSessionExpired {
			// SearchHosts owns any returned handle until release, even on error.
			return result, err
		}
		c.discardSession()
		if budget.reauthenticated {
			return result, err
		}
		budget.reauthenticated = true
	}
}

// Decode the method result before completing its attempt record. The raw
// envelope stays available on error so the owner can release a known handle.
type rpcRequest struct {
	method, phase            string
	payload                  any
	sessionID, authorization string
	replayUnsafe, reserve    bool
	decode                   func(Envelope) error
	decodeRaw                func([]byte) error
}

func (rpc rpcRequest) failure(status int, err error) *TransportError {
	return &TransportError{Method: rpc.method, Phase: rpc.phase, HTTPStatus: status, ReplayUnsafe: rpc.replayUnsafe, Err: err}
}

func (c *Client) doRPC(ctx context.Context, budget *Budget, traceID [16]byte, rpc rpcRequest) (result rpcResult, retErr error) {
	if err := ctx.Err(); err != nil {
		return rpcResult{}, rpc.failure(0, err)
	}
	body, err := json.Marshal(rpc.payload)
	if err != nil {
		return rpcResult{}, rpc.failure(0, err)
	}
	requestID, err := makeRequestID(traceID)
	if err != nil {
		return rpcResult{}, rpc.failure(0, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+rpc.method, bytes.NewReader(body))
	if err != nil {
		return rpcResult{}, rpc.failure(0, err)
	}
	// Explicit safe recovery rebuilds a fresh request after confirmed expiry.
	req.GetBody = nil
	req.ContentLength = int64(len(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-KSC-RequestId", requestID)
	if rpc.sessionID != "" {
		req.Header.Set("X-KSC-Session", rpc.sessionID)
	}
	if rpc.authorization != "" {
		req.Header.Set("Authorization", rpc.authorization)
	}
	if err := budget.acquireRPC(rpc.reserve); err != nil {
		return rpcResult{}, rpc.failure(0, err)
	}
	var status int
	if trace := telemetry.From(ctx); trace != nil {
		started := time.Now()
		defer func() {
			attempt := rpc.attempt(requestID, status, time.Since(started), retErr)
			if rpc.method == MethodFindHosts {
				raw := result.envelope.Accessor
				// jsontext.Value contains one validated token. Only the fact
				// of obtaining a nonempty string can cross the logging boundary.
				attempt.AccessorAcquired = new(raw.Kind() == '"' && len(raw) > 2)
			}
			trace.Record(ctx, attempt)
		}()
	}

	result.attempted = true
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return result, rpc.failure(0, err)
	}
	status = resp.StatusCode
	defer func() {
		if closeErr := resp.Body.Close(); closeErr != nil && retErr == nil {
			retErr = rpc.failure(status, closeErr)
		}
	}()
	// Register provisional ownership before any size, read or decode failure.
	if rpc.method == MethodStartSession {
		ids := resp.Header.Values("X-KSC-Session")
		if len(ids) == 1 && validSessionID(ids[0]) {
			result.sessionID = ids[0]
		} else if len(ids) > 0 && status == http.StatusUnauthorized {
			// No trustworthy ID to use for either the factor or EndSession.
			failure := rpc.failure(status, ErrMalformedResponse)
			failure.CleanupErr = ErrMissingSessionID
			return result, failure
		}
	}
	if challenges := resp.Header.Values("WWW-Authenticate"); len(challenges) == 1 {
		result.challenge = challenges[0]
	}
	responseBody, err := readResponseBody(ctx, resp, budget, rpc.reserve)
	if err != nil {
		return result, rpc.failure(status, err)
	}
	err = rpc.decodeResponse(resp, responseBody, &result)
	return result, err
}

func (rpc rpcRequest) attempt(id string, status int, elapsed time.Duration, err error) telemetry.Attempt {
	attempt := telemetry.Attempt{
		Method: strings.TrimPrefix(rpc.method, "/api/v1.0/"), RequestID: id, Phase: rpc.phase,
		Status: status, Elapsed: elapsed, Failed: err != nil, Cleanup: rpc.reserve || rpc.method == MethodEndSession,
	}
	var failure *TransportError
	if !errors.As(err, &failure) {
		return attempt
	}
	attempt.Phase = failure.Phase
	if native := failure.PxgError; native != nil {
		attempt.Code, attempt.Subcode = native.Code, native.Subcode
		switch native.Module {
		case "KLSTD", "KLCONN", "SPL", "KLWAT":
			attempt.Module = native.Module
		default:
			attempt.Module = "other"
		}
	}
	return attempt
}

func readResponseBody(ctx context.Context, resp *http.Response, budget *Budget, reserve bool) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	limit, err := budget.remainingBytes(reserve)
	if err != nil {
		return nil, err
	}
	if resp.ContentLength > limit {
		return nil, ErrResponseTooLarge
	}
	readLimit := limit
	if readLimit < math.MaxInt64 {
		readLimit++
	}
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, readLimit))
	if err := budget.consumeBytes(min(int64(len(body)), limit), reserve); err != nil {
		return nil, err
	}
	if int64(len(body)) > limit {
		return nil, ErrResponseTooLarge
	}
	return body, readErr
}

func (rpc rpcRequest) decodeResponse(resp *http.Response, body []byte, result *rpcResult) error {
	envelope, err := DecodeEnvelope(body)
	result.envelope = envelope
	if resp.StatusCode != http.StatusOK || envelope.PxgError != nil {
		// Challenges may contain plain text, including on an MFA login.
		failure := rpc.failure(resp.StatusCode, ErrUnexpectedStatus)
		failure.PxgError = envelope.PxgError
		if failure.PxgError == nil {
			failure.PxgError = headerError(resp.Header)
		}
		failure.AuthKind = classifyAuth(rpc.method, resp.StatusCode, result.challenge, rpc.sessionID, failure.PxgError)
		if (failure.AuthKind == AuthMFARequired || failure.AuthKind == AuthEnrollmentRequired) && result.sessionID == "" && rpc.sessionID == "" {
			failure.CleanupErr = ErrMissingSessionID
		}
		return failure
	}
	rpc.phase = "decode"
	if err != nil {
		return rpc.failure(resp.StatusCode, err)
	}
	if rpc.method == MethodStartSession {
		id, ok, _, decodeErr := decodeAttribute[string](envelope.PxgRetVal)
		if decodeErr != nil || !ok || !validSessionID(id) {
			return rpc.failure(resp.StatusCode, ErrMissingSessionID)
		}
		result.sessionID = id
		return nil
	}
	if rpc.method == MethodChunkRelease || rpc.method == MethodEndSession {
		if !emptyAcknowledgement(body) {
			return rpc.failure(resp.StatusCode, ErrMalformedResponse)
		}
		return nil
	}
	policy, _ := lookupMethodPolicy(rpc.method)
	switch {
	case policy.ackOnly:
		if !emptyAcknowledgement(body) {
			return rpc.failure(resp.StatusCode, ErrMalformedResponse)
		}
	case policy.rawDecode:
		if rpc.decodeRaw == nil {
			return rpc.failure(resp.StatusCode, ErrInvalidTransportCfg)
		}
		if err := rpc.decodeRaw(body); err != nil {
			return rpc.failure(resp.StatusCode, err)
		}
	case policy.allowNull:
		if rpc.decode == nil {
			return rpc.failure(resp.StatusCode, ErrInvalidTransportCfg)
		}
		if err := rpc.decode(envelope); err != nil {
			return rpc.failure(resp.StatusCode, err)
		}
	case rpc.decode == nil:
		return rpc.failure(resp.StatusCode, ErrInvalidTransportCfg)
	case len(envelope.PxgRetVal) == 0:
		return rpc.failure(resp.StatusCode, ErrMissingPxgRetVal)
	default:
		if err := rpc.decode(envelope); err != nil {
			return rpc.failure(resp.StatusCode, err)
		}
	}
	return nil
}

func validSessionID(id string) bool {
	if len(id) == 0 || len(id) > 4096 {
		return false
	}
	for i := range len(id) {
		if id[i] < '!' || id[i] > '~' {
			return false
		}
	}
	return true
}

// Close ends the active session after the owner has stopped admission and
// waited for any accessor cleanup to finish.
func (c *Client) Close(ctx context.Context) error {
	defer c.discardSession()
	cleanupCtx, cancel := context.WithTimeout(ctx, c.cfg.CleanupTimeout)
	defer cancel()
	budget := &Budget{MaxRPCs: 1, MaxBytes: 64 << 10}
	cleanupCtx, trace := telemetry.Operation(cleanupCtx)
	return c.endSession(cleanupCtx, budget, trace.ID, c.sessionID, false)
}

// Retire prevents detached cleanup from outliving the owner's shutdown
// deadline, even when a host callback returns late. It never starts an RPC.
func (c *Client) Retire() {
	c.cleanupMu.Lock()
	c.retired = true
	if c.stopCleanup != nil {
		c.stopCleanup()
	}
	c.cleanupMu.Unlock()
	c.transport.CloseIdleConnections()
}

func (c *Client) cleanupContext(ctx context.Context) (context.Context, context.CancelFunc) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), c.cfg.CleanupTimeout)
	c.cleanupMu.Lock()
	if c.retired {
		cancel()
	}
	c.stopCleanup = cancel
	c.cleanupMu.Unlock()
	return cleanupCtx, func() {
		cancel()
		c.cleanupMu.Lock()
		c.stopCleanup = nil
		c.cleanupMu.Unlock()
	}
}

func makeRequestID(traceID [16]byte) (string, error) {
	var span [8]byte
	if _, err := rand.Read(span[:]); err != nil {
		return "", err
	}
	var id [33]byte
	hex.Encode(id[:16], traceID[8:])
	id[16] = '_'
	hex.Encode(id[17:], span[:])
	return strings.ToUpper(string(id[:])), nil
}
