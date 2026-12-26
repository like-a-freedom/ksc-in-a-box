// Package telemetry correlates one operation with its native attempts using
// in-process records only. It never accepts a request body or a raw error.
package telemetry

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"sync/atomic"
	"time"
)

type traceKey struct{}

// Trace is owned by a single operation. HTTP reads the accumulated evidence
// after the operation returns. Detached cleanup retains the same trace.
type Trace struct {
	ID               [16]byte
	RequestID        string
	Queue            time.Duration
	RPCs             int
	Coverage         string
	Returned         int
	Cleanup          string
	ErrorCode        string
	Impact           string
	Guarantee        string
	PreconditionMode string
	Outcome          string
	TargetCount      int

	claimed atomic.Bool
	logger  *slog.Logger
}

// SetWriteMeta records non-inventory write metadata for stderr completion logs.
// It never accepts references, hostnames, credentials or KSC payload strings.
func (t *Trace) SetWriteMeta(impact, guarantee, preconditionMode, outcome string, targetCount int) {
	if t == nil {
		return
	}
	t.Impact = impact
	t.Guarantee = guarantee
	t.PreconditionMode = preconditionMode
	t.Outcome = outcome
	t.TargetCount = targetCount
}

// Start always creates a local ID. Caller-supplied headers are not consulted.
func Start(ctx context.Context, logger *slog.Logger) (context.Context, *Trace) {
	t := &Trace{logger: logger, Cleanup: "none"}
	if _, err := rand.Read(t.ID[:]); err != nil {
		// A logging failure must never change execution or cleanup decisions.
		t.RequestID = "req_unavailable"
	} else {
		t.RequestID = "req_" + hex.EncodeToString(t.ID[:8])
	}
	return context.WithValue(ctx, traceKey{}, t), t
}

// Operation adopts an HTTP trace once. A direct or nested call owns a fresh one.
func Operation(ctx context.Context) (context.Context, *Trace) {
	t := From(ctx)
	if t == nil || !t.claimed.CompareAndSwap(false, true) {
		ctx, t = Start(ctx, nil)
		t.claimed.Store(true)
	}
	return ctx, t
}

func From(ctx context.Context) *Trace {
	t, _ := ctx.Value(traceKey{}).(*Trace)
	return t
}

func (t *Trace) TraceID() string { return hex.EncodeToString(t.ID[:]) }

type Attempt struct {
	Method, Phase, RequestID string
	Status                   int
	Failed, Cleanup          bool
	Module                   string
	Code, Subcode            int
	Elapsed                  time.Duration
	AccessorAcquired         *bool
}

func (t *Trace) Record(ctx context.Context, a Attempt) {
	t.RPCs++
	outcome := "success"
	if a.Failed {
		outcome = "failed"
	}
	if a.Cleanup && t.Cleanup != "unconfirmed" {
		t.Cleanup = "confirmed"
		if a.Failed {
			t.Cleanup = "unconfirmed"
		}
	}
	if t.logger == nil || !t.logger.Enabled(ctx, slog.LevelDebug) {
		return
	}
	var ownership slog.Attr
	if a.AccessorAcquired != nil {
		ownership = slog.Bool("accessor_acquired", *a.AccessorAcquired)
	}
	t.logger.DebugContext(ctx, "ksc_rpc",
		"request_id", t.RequestID, "trace_id", t.TraceID(), "ksc_request_id", a.RequestID,
		"method", a.Method, "phase", a.Phase, "status", a.Status, "duration_ms", a.Elapsed.Milliseconds(),
		"outcome", outcome, "module", a.Module, "code", a.Code, "subcode", a.Subcode, ownership)
}
