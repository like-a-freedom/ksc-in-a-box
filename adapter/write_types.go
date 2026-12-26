package kscapiadapter

import (
	"context"
	"slices"
	"time"
)

// WriteOptions carries optional caller-controlled write preconditions and wait caps.
type WriteOptions struct {
	IfMatch ETag
	MaxWait time.Duration
}

// ReconcileHint directs callers to an independent read to verify an unknown outcome.
type ReconcileHint struct {
	Method string `json:"method"`
	Href   string `json:"href"`
}

// OutcomeCounts summarizes per-target outcomes on a bulk write.
type OutcomeCounts struct {
	Succeeded int `json:"succeeded"`
	Failed    int `json:"failed"`
	Unknown   int `json:"unknown"`
}

// TargetDiagnostic is a sanitized per-target failure diagnostic.
type TargetDiagnostic struct {
	Code      ErrorCode `json:"code"`
	Title     string    `json:"title"`
	RequestID string    `json:"request_id"`
	Recovery  Recovery  `json:"recovery,omitempty"`
}

// TargetOutcome reports the verified or uncertain result for one bulk target.
type TargetOutcome struct {
	Ref       string            `json:"ref"`
	Outcome   Outcome           `json:"outcome"`
	ETag      string            `json:"etag,omitempty"`
	Recovery  Recovery          `json:"recovery,omitempty"`
	Reconcile *ReconcileHint    `json:"reconcile,omitempty"`
	Error     *TargetDiagnostic `json:"error,omitempty"`
}

// WriteOutcome is the typed final result of a single-target mutation.
// Absent optional fields are omitted rather than encoded as JSON null.
type WriteOutcome[T any] struct {
	Operation Operation      `json:"operation"`
	Outcome   Outcome        `json:"outcome"`
	Guarantee Guarantee      `json:"guarantee"`
	Race      string         `json:"race,omitempty"`
	ETag      string         `json:"etag,omitempty"`
	Resource  *T             `json:"resource,omitempty"`
	Reconcile *ReconcileHint `json:"reconcile,omitempty"`
	Warnings  []Warning      `json:"warnings,omitempty"`
}

// BulkWriteOutcome is the result of a bounded multi-target mutation.
type BulkWriteOutcome struct {
	Operation Operation       `json:"operation"`
	Outcome   Outcome         `json:"outcome"`
	Guarantee Guarantee       `json:"guarantee"`
	Race      string          `json:"race,omitempty"`
	Targets   []TargetOutcome `json:"targets"`
	Counts    OutcomeCounts   `json:"counts"`
	Warnings  []Warning       `json:"warnings,omitempty"`
}

// AcceptedOperation describes a 202 Accepted KSC task launch or verified async resource.
type AcceptedOperation struct {
	Operation  Operation     `json:"operation"`
	Outcome    Outcome       `json:"outcome"`
	Guarantee  Guarantee     `json:"guarantee"`
	Location   string        `json:"location"`
	RunRef     string        `json:"run_ref,omitempty"`
	RetryAfter time.Duration `json:"-"`
	Warnings   []Warning     `json:"warnings,omitempty"`
}

// RiskItem describes one risk surfaced by a side-effect-free preview.
type RiskItem struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Preview is the side-effect-free inspection response for a mutating request.
type Preview[T any] struct {
	Operation      Operation   `json:"operation"`
	WouldBeAllowed bool        `json:"would_be_allowed"`
	ETag           string      `json:"etag,omitempty"`
	Current        *T          `json:"current,omitempty"`
	Proposed       *T          `json:"proposed,omitempty"`
	BlastRadius    BlastRadius `json:"blast_radius"`
	AffectedCount  *int        `json:"affected_count,omitempty"`
	Risks          []RiskItem  `json:"risks,omitempty"`
	Unknowns       []string    `json:"unknowns,omitempty"`
}

// AuditEvent is the dedicated write-audit record, kept separate from strict
// no-reference stderr telemetry. It never carries passwords, tokens or blobs.
type AuditEvent struct {
	Time           time.Time `json:"time"`
	RequestID      string    `json:"request_id"`
	TraceID        string    `json:"trace_id"`
	OperationID    Operation `json:"operation_id"`
	Impact         Impact    `json:"impact"`
	KSCAccount     string    `json:"ksc_account"`
	CallerIdentity string    `json:"caller_identity,omitempty"`
	TargetRefs     []string  `json:"target_refs,omitempty"`
	Outcome        Outcome   `json:"outcome"`
	Guarantee      Guarantee `json:"guarantee,omitempty"`
	HTTPStatus     int       `json:"http_status"`
	ErrorCode      ErrorCode `json:"error_code,omitempty"`
}

// Clone returns a copy of AuditEvent with an independent TargetRefs slice.
func (e AuditEvent) Clone() AuditEvent {
	e.TargetRefs = slices.Clone(e.TargetRefs)
	return e
}

// AuditSink records one write audit event outside stderr telemetry.
type AuditSink func(context.Context, AuditEvent) error
