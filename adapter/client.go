package kscapiadapter

import (
	"context"
	"crypto/x509"
	"errors"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// Config fixes the target and policy context for one client.
type Config struct {
	Endpoint         string
	TargetGeneration string
	ReferenceKey     ReferenceKey
	ServiceMode      bool
	VirtualServer    string
	RootCAs          *x509.CertPool
	Credentials      CredentialProvider
	TOTP             func(context.Context) (string, error)
	Authorize        Authorizer
	AuditSink        AuditSink
	AsyncMaxInFlight int
	Limits           Limits
	Clock            func() time.Time
}

// Client owns one serialized KSC session and its immutable target settings.
type Client struct {
	generation   string
	key          ReferenceKey
	limits       Limits
	policy       Authorizer
	auditSink    AuditSink
	native       *kscapi.Client
	gate         chan struct{}
	asyncGate    chan struct{}
	closed       chan struct{}
	closeDone    chan struct{}
	mu           sync.Mutex
	active       context.CancelFunc
	asyncNextID  uint64
	asyncCancels map[uint64]context.CancelFunc
	closeErr     error
}

// fmt cannot call ReferenceKey.String through an unexported field. Avoid
// reflecting into the key or reading mutable state while the client is in use.
func (*Client) String() string     { return "kscapiadapter.Client{[REDACTED]}" }
func (c *Client) GoString() string { return c.String() }

// Devices provides device operations bound to a Client.
type Devices struct{ client *Client }

// NewClient validates local configuration and opens no network connections.
func NewClient(cfg Config) (*Client, error) {
	if err := validateConfig(cfg); err != nil {
		return nil, err
	}
	cfg.Limits = cfg.Limits.WithDefaults()
	roots := cfg.RootCAs
	if roots == nil {
		var err error
		roots, err = x509.SystemCertPool()
		if err != nil {
			return nil, configError("load system certificate roots", err)
		}
	}
	provider := cfg.Credentials
	native, err := kscapi.NewClient(kscapi.TransportConfig{
		Endpoint:       cfg.Endpoint,
		RootCAs:        roots,
		IdleLimit:      14 * time.Minute,
		MaxSessionAge:  8 * time.Hour,
		CleanupTimeout: cfg.Limits.CleanupTimeout,
		Now:            cfg.Clock,
		TOTP:           cfg.TOTP,
		Credentials: func(ctx context.Context) (string, string, error) {
			credentials, err := provider(ctx)
			if err != nil {
				return "", "", err
			}
			return credentials.account, credentials.password, nil
		},
	})
	if err != nil {
		return nil, configError("create KSC transport", err)
	}
	asyncMax := cfg.AsyncMaxInFlight
	if asyncMax == 0 {
		asyncMax = 1
	}
	return &Client{
		generation: cfg.TargetGeneration, key: cfg.ReferenceKey, limits: cfg.Limits, policy: cfg.Authorize, auditSink: cfg.AuditSink,
		native:       native,
		gate:         make(chan struct{}, 1),
		asyncGate:    make(chan struct{}, asyncMax),
		closed:       make(chan struct{}),
		closeDone:    make(chan struct{}),
		asyncCancels: make(map[uint64]context.CancelFunc),
	}, nil
}

func validateConfig(cfg Config) error {
	if !utf8.ValidString(cfg.TargetGeneration) || strings.TrimSpace(cfg.TargetGeneration) == "" || cfg.ReferenceKey == (ReferenceKey{}) || cfg.Credentials == nil {
		return configError("target generation, reference key and credentials are required", nil)
	}
	if cfg.VirtualServer != "" {
		return configError("virtual server selection is not supported", nil)
	}
	if cfg.ServiceMode && cfg.Authorize == nil {
		return configError("service mode requires an authorizer", nil)
	}
	if cfg.AsyncMaxInFlight < 0 || cfg.AsyncMaxInFlight > 4 {
		return configError("async_max_in_flight must be between 1 and 4", nil)
	}
	limits := cfg.Limits
	if limits.Timeout < 0 || limits.CleanupTimeout < 0 || limits.MaxRows < 0 || limits.MaxBytes < 0 || limits.MaxRPCs < 0 {
		return configError("limits cannot be negative", nil)
	}
	return nil
}

func configError(message string, cause error) error {
	return &Error{Code: ErrInvalidConfiguration, Message: message, Err: cause}
}

// OperationTimeout is the effective ordinary time budget, including any
// admission queue maintained by a host.
func (c *Client) OperationTimeout() time.Duration { return c.limits.Timeout }

// Groups returns the group operations bound to this client.
func (c *Client) Groups() *Groups { return &Groups{client: c} }

// Devices returns the device operations bound to this client.
func (c *Client) Devices() *Devices { return &Devices{client: c} }

// Descriptors returns cloned descriptors for all registered operations.
func (c *Client) Descriptors() []OperationDescriptor { return BaselineDescriptors() }

// TargetGeneration returns the client's fixed target generation identifier.
func (c *Client) TargetGeneration() string {
	if c == nil {
		return ""
	}
	return c.generation
}

// VerifyGroupRef checks syntax and constant-time HMAC tag for a group reference.
func (c *Client) VerifyGroupRef(raw string) (GroupRef, bool) {
	if c == nil {
		return GroupRef{}, false
	}
	ref, err := ParseGroupRef(raw)
	if err != nil {
		return GroupRef{}, false
	}
	if _, _, _, err := decodeGroupRef(c.key, c.generation, ref); err != nil {
		return GroupRef{}, false
	}
	return ref, true
}

// ResolveGroupID verifies a group reference and returns its native group ID
// (managed root 0, unassigned root 1, child groups their native IDs).
func (c *Client) ResolveGroupID(raw string) (int64, bool) {
	if c == nil {
		return 0, false
	}
	ref, ok := c.VerifyGroupRef(raw)
	if !ok {
		return 0, false
	}
	role, childID, isChild, err := decodeGroupRef(c.key, c.generation, ref)
	if err != nil {
		return 0, false
	}
	if isChild {
		return int64(childID), true
	}
	switch role {
	case RoleManaged:
		return 0, true
	case RoleUnassigned:
		return 1, true
	default:
		return 0, false
	}
}

// VerifyDeviceRef checks syntax and constant-time HMAC tag for a device reference.
func (c *Client) VerifyDeviceRef(raw string) (DeviceRef, bool) {
	if c == nil {
		return DeviceRef{}, false
	}
	ref, err := ParseDeviceRef(raw)
	if err != nil {
		return DeviceRef{}, false
	}
	if _, _, err := decodeDeviceRef(c.key, c.generation, ref); err != nil {
		return DeviceRef{}, false
	}
	return ref, true
}

// ResolveDeviceID verifies a device reference and returns its native KSC host name.
func (c *Client) ResolveDeviceID(raw string) (string, bool) {
	if c == nil {
		return "", false
	}
	ref, err := ParseDeviceRef(raw)
	if err != nil {
		return "", false
	}
	host, _, err := decodeDeviceRef(c.key, c.generation, ref)
	if err != nil {
		return "", false
	}
	return host, true
}

// AuditSink returns the configured optional write audit callback.
func (c *Client) AuditSink() AuditSink {
	if c == nil {
		return nil
	}
	return c.auditSink
}

// beginAsync acquires one isolated async/transfer lane slot without blocking
// the ordinary gate lane. Closing the client cancels the returned context.
func (c *Client) beginAsync(ctx context.Context, wait time.Duration) (context.Context, func(), error) {
	if c == nil || c.asyncGate == nil || c.closed == nil {
		return nil, nil, configError("operations require a configured client", nil)
	}
	if ctx == nil {
		return nil, nil, apiError(ErrInvalidRequest, "context is required", nil)
	}
	if wait <= 0 {
		wait = c.limits.Timeout
	}
	opCtx, timeoutCancel := context.WithTimeout(ctx, wait)
	select {
	case c.asyncGate <- struct{}{}:
	case <-opCtx.Done():
		timeoutCancel()
		return nil, nil, contextError(opCtx.Err(), "async lane did not admit operation before its deadline")
	case <-c.closed:
		timeoutCancel()
		return nil, nil, ErrClosed
	}
	c.mu.Lock()
	if c.isClosed() {
		c.mu.Unlock()
		<-c.asyncGate
		timeoutCancel()
		return nil, nil, ErrClosed
	}
	c.asyncNextID++
	id := c.asyncNextID
	c.asyncCancels[id] = timeoutCancel
	c.mu.Unlock()
	finish := func() {
		timeoutCancel()
		c.mu.Lock()
		delete(c.asyncCancels, id)
		c.mu.Unlock()
		<-c.asyncGate
	}
	return opCtx, finish, nil
}

// Close stops admission, cancels active work and ends the KSC session within a
// finite cleanup deadline. Concurrent calls share the same terminal result.
func (c *Client) Close(ctx context.Context) error {
	if c == nil || c.closed == nil || c.closeDone == nil {
		return configError("cannot close an uninitialized client", nil)
	}
	if ctx == nil {
		return apiError(ErrInvalidRequest, "context is required", nil)
	}
	c.mu.Lock()
	if c.isClosed() {
		c.mu.Unlock()
		// Once available, the terminal result wins even for a canceled caller.
		select {
		case <-c.closeDone:
			return c.closeErr
		default:
		}
		select {
		case <-c.closeDone:
			return c.closeErr
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	close(c.closed)
	for _, cancelAsync := range c.asyncCancels {
		cancelAsync()
	}
	if c.active != nil {
		c.active()
	}
	c.mu.Unlock()

	defer close(c.closeDone)
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), c.limits.CleanupTimeout)
	defer cancel()
	select {
	case c.gate <- struct{}{}:
		defer func() { <-c.gate }()
		if err := c.native.Close(cleanupCtx); err != nil {
			c.closeErr = apiError(ErrCleanupFailed, "KSC session cleanup could not be confirmed", err)
		}
	case <-cleanupCtx.Done():
		c.native.Retire()
		c.closeErr = apiError(ErrTimeout, "client shutdown exceeded cleanup deadline", cleanupCtx.Err())
	}
	return c.closeErr
}

func (c *Client) begin(ctx context.Context) (context.Context, func(), error) {
	if c == nil || c.gate == nil || c.closed == nil {
		return nil, nil, configError("operations require a configured client", nil)
	}
	if ctx == nil {
		return nil, nil, apiError(ErrInvalidRequest, "context is required", nil)
	}
	opCtx, timeoutCancel := context.WithTimeout(ctx, c.limits.Timeout)
	if err := ctx.Err(); err != nil {
		timeoutCancel()
		return nil, nil, contextError(err, "operation context is canceled")
	}
	if err := c.enter(opCtx); err != nil {
		timeoutCancel()
		return nil, nil, err
	}
	c.mu.Lock()
	if c.isClosed() || opCtx.Err() != nil {
		c.mu.Unlock()
		err := opCtx.Err()
		<-c.gate
		timeoutCancel()
		if err != nil {
			return nil, nil, contextError(err, "operation context is canceled")
		}
		return nil, nil, ErrClosed
	}
	c.active = timeoutCancel
	c.mu.Unlock()
	finish := func() {
		timeoutCancel()
		c.mu.Lock()
		c.active = nil
		c.mu.Unlock()
		<-c.gate
	}
	return opCtx, finish, nil
}

// Count only contention for the session, excluding context and policy setup.
func (c *Client) enter(ctx context.Context) error {
	select {
	case c.gate <- struct{}{}:
		return nil
	default:
	}
	if trace := telemetry.From(ctx); trace != nil {
		start := time.Now()
		defer func() { trace.Queue += time.Since(start) }()
	}
	select {
	case c.gate <- struct{}{}:
		return nil
	case <-ctx.Done():
		return contextError(ctx.Err(), "operation did not enter the client before its deadline")
	case <-c.closed:
		return ErrClosed
	}
}

// A policy rejection conceals a resolved resource. Cancellation is a
// separate operation outcome, even when it interrupts a policy callback.
func (c *Client) authorize(ctx context.Context, intent Intent) error {
	if err := ctx.Err(); err != nil {
		return contextError(err, "operation stopped before authorization")
	}
	if c.policy == nil {
		return nil
	}
	err := c.policy(ctx, intent)
	if cause := ctx.Err(); cause != nil {
		return contextError(cause, "operation stopped during authorization")
	}
	if err == nil {
		return nil
	}
	if intent.ResolvedGroupID != nil {
		return apiError(ErrNotFound, "requested resource is unavailable", err)
	}
	return apiError(ErrForbidden, "operation is not authorized", err)
}

func (c *Client) isClosed() bool {
	select {
	case <-c.closed:
		return true
	default:
		return false
	}
}

func (c *Client) budget() *kscapi.Budget {
	reserveBytes := c.limits.MaxBytes / 4
	if reserveBytes > 64<<10 {
		reserveBytes = 64 << 10
	}
	return &kscapi.Budget{MaxRPCs: c.limits.MaxRPCs, MaxBytes: c.limits.MaxBytes, ReserveRPCs: 1, ReserveBytes: reserveBytes}
}

func apiError(code ErrorCode, message string, cause error) error {
	return &Error{Code: code, Message: message, Err: cause}
}

func contextError(cause error, message string) error {
	if errors.Is(cause, context.Canceled) {
		return apiError(ErrCanceled, message, cause)
	}
	return apiError(ErrTimeout, message, cause)
}
