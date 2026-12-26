package kscapi

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"io"
	"net/http"
	"sync"
	"time"
)

// ActionOutcome describes the terminal result of a connection-bound KSC action.
type ActionOutcome string

const (
	ActionSucceeded          ActionOutcome = "succeeded"
	ActionFailed             ActionOutcome = "failed"
	ActionConfirmedCancelled ActionOutcome = "confirmed_cancelled"
	ActionUnknown            ActionOutcome = "unknown"
)

// ActionResult carries the terminal outcome and optional finalized pStateData.
type ActionResult struct {
	Outcome   ActionOutcome
	StateData jsontext.Value
}

// AsyncActionConfig configures a dedicated single-connection action poller.
type AsyncActionConfig struct {
	Endpoint       string
	RootCAs        *x509.CertPool
	HTTPClient     *http.Client
	CleanupTimeout time.Duration
	MaxResponse    int64
}

// AsyncActionRunner polls KSC AsyncActionStateChecker on a single dedicated
// connection so action state stays bound to its originating socket.
type AsyncActionRunner struct {
	endpoint       string
	httpClient     *http.Client
	cleanupTimeout time.Duration
	maxResponse    int64

	mu      sync.Mutex
	retired bool
}

// NewAsyncActionRunner creates an isolated single-connection runner.
func NewAsyncActionRunner(cfg AsyncActionConfig) *AsyncActionRunner {
	cleanup := cfg.CleanupTimeout
	if cleanup <= 0 {
		cleanup = 3 * time.Second
	}
	maxResp := cfg.MaxResponse
	if maxResp <= 0 {
		maxResp = 4 << 20
	}
	client := cfg.HTTPClient
	if client == nil {
		tlsCfg := &tls.Config{MinVersion: tls.VersionTLS12}
		if cfg.RootCAs != nil {
			tlsCfg.RootCAs = cfg.RootCAs.Clone()
		}
		tr := &http.Transport{
			Proxy:               nil,
			TLSClientConfig:     tlsCfg,
			MaxIdleConns:        1,
			MaxIdleConnsPerHost: 1,
			MaxConnsPerHost:     1,
			IdleConnTimeout:     60 * time.Second,
			TLSHandshakeTimeout: 10 * time.Second,
		}
		client = &http.Client{
			Transport: tr,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		}
	}
	return &AsyncActionRunner{
		endpoint:       cfg.Endpoint,
		httpClient:     client,
		cleanupTimeout: cleanup,
		maxResponse:    maxResp,
	}
}

// Retired reports whether the dedicated connection was retired after uncertainty.
func (r *AsyncActionRunner) Retired() bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.retired
}

// Close closes idle connections held by the dedicated runner.
func (r *AsyncActionRunner) Close() {
	r.mu.Lock()
	r.retired = true
	r.mu.Unlock()
	if tr, ok := r.httpClient.Transport.(*http.Transport); ok {
		tr.CloseIdleConnections()
	}
}

// Poll repeatedly checks wstrActionGuid on the originating connection, honoring
// lNextCheckDelay. On context expiry, it invokes cancelFn (when non-nil) within
// CleanupTimeout and retires the connection if the final state is unknown.
func (r *AsyncActionRunner) Poll(ctx context.Context, sessionID, actionGUID string, cancelFn func(context.Context) (bool, error)) (ActionResult, error) {
	if actionGUID == "" {
		return ActionResult{Outcome: ActionUnknown}, errors.New("kscapi: empty action GUID")
	}
	if r.Retired() {
		return ActionResult{Outcome: ActionUnknown}, errors.New("kscapi: action runner connection retired")
	}
	const defaultDelay = 50 * time.Millisecond
	for {
		if ctx.Err() != nil {
			return r.handleCancel(ctx, cancelFn)
		}
		body, err := json.Marshal(map[string]string{"wstrActionGuid": actionGUID})
		if err != nil {
			r.Close()
			return ActionResult{Outcome: ActionUnknown}, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.endpoint+MethodCheckActionState, bytes.NewReader(body))
		if err != nil {
			r.Close()
			return ActionResult{Outcome: ActionUnknown}, err
		}
		req.ContentLength = int64(len(body))
		req.GetBody = nil
		req.Header.Set("Content-Type", "application/json")
		if sessionID != "" {
			req.Header.Set("X-KSC-Session", sessionID)
		}
		resp, err := r.httpClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				return r.handleCancel(ctx, cancelFn)
			}
			r.Close()
			return ActionResult{Outcome: ActionUnknown}, err
		}
		raw, readErr := io.ReadAll(io.LimitReader(resp.Body, r.maxResponse+1))
		_ = resp.Body.Close()
		if readErr != nil || int64(len(raw)) > r.maxResponse {
			r.Close()
			return ActionResult{Outcome: ActionUnknown}, ErrResponseTooLarge
		}
		if resp.StatusCode != http.StatusOK {
			r.Close()
			return ActionResult{Outcome: ActionUnknown}, ErrUnexpectedStatus
		}
		var state struct {
			Error          *PxgError      `json:"PxgError"`
			Finalized      bool           `json:"bFinalized"`
			SucceededFinal bool           `json:"bSuccededFinalized"`
			StateCode      int            `json:"lStateCode"`
			NextCheckDelay int            `json:"lNextCheckDelay"`
			StateData      jsontext.Value `json:"pStateData"`
		}
		if err := json.Unmarshal(raw, &state); err != nil {
			r.Close()
			return ActionResult{Outcome: ActionUnknown}, ErrMalformedResponse
		}
		if state.Error != nil {
			// KLSTD 1195 represents temporary unavailability (polling too soon).
			if state.Error.Module == "KLSTD" && state.Error.Code == 1195 {
				if err := waitDelay(ctx, defaultDelay); err != nil {
					return r.handleCancel(ctx, cancelFn)
				}
				continue
			}
			// STDE_NOACCESS (1184), STDE_NOTFOUND (1186) or any other error ends polling safely.
			r.Close()
			return ActionResult{Outcome: ActionUnknown}, &TransportError{
				Method:       MethodCheckActionState,
				Phase:        "poll_action",
				HTTPStatus:   resp.StatusCode,
				PxgError:     state.Error,
				ReplayUnsafe: true,
			}
		}
		if state.Finalized {
			if state.SucceededFinal {
				return ActionResult{Outcome: ActionSucceeded, StateData: state.StateData}, nil
			}
			return ActionResult{Outcome: ActionFailed, StateData: state.StateData}, nil
		}
		delay := defaultDelay
		if state.NextCheckDelay > 0 {
			delay = time.Duration(state.NextCheckDelay) * time.Millisecond
		}
		if err := waitDelay(ctx, delay); err != nil {
			return r.handleCancel(ctx, cancelFn)
		}
	}
}

func (r *AsyncActionRunner) handleCancel(ctx context.Context, cancelFn func(context.Context) (bool, error)) (ActionResult, error) {
	if cancelFn != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), r.cleanupTimeout)
		defer cancel()
		confirmed, err := cancelFn(cleanupCtx)
		if err == nil && confirmed {
			return ActionResult{Outcome: ActionConfirmedCancelled}, nil
		}
		r.Close()
		if err != nil {
			return ActionResult{Outcome: ActionUnknown}, err
		}
	}
	r.Close()
	if ctx.Err() != nil {
		return ActionResult{Outcome: ActionUnknown}, ctx.Err()
	}
	return ActionResult{Outcome: ActionUnknown}, errors.New("kscapi: async action cancellation unconfirmed")
}

func waitDelay(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
