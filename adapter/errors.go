package kscapiadapter

import (
	"context"
	"errors"
	"time"

	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

// ErrorCode identifies a class of failure. It maps to an HTTP status at the
// boundary (see internal/httpapi) but carries no transport semantics itself.
type ErrorCode string

// Outcome describes the effect of the failure from the caller's point of view.
type Outcome string

// Recovery is a human-readable hint about how to proceed.
type Recovery string

// Error carries a stable classification and a safe message. The wrapped cause
// supports errors.Is and errors.As and is excluded from serialization.
type Error struct {
	Code       ErrorCode
	Outcome    Outcome
	Recovery   Recovery
	Message    string
	RequestID  string
	Path       string
	RetryAfter time.Duration
	Warnings   []Warning `json:"-"`
	Err        error     `json:"-"`
}

func (e *Error) Error() string {
	switch {
	case e.Message != "":
		return string(e.Code) + ": " + e.Message
	default:
		return string(e.Code)
	}
}

// Copies passed to fmt or slog must also hide the wrapped cause. Only *Error
// implements error, so errors.As and Unwrap keep their pointer semantics.
func (e Error) String() string   { return e.Error() }
func (e Error) GoString() string { return e.Error() }

// Unwrap exposes the wrapped cause for errors.Is / errors.As.
func (e *Error) Unwrap() error { return e.Err }

// Warning is a non-fatal, surfaced condition attached to a page.
type Warning struct {
	Code      ErrorCode
	Title     string
	RequestID string
	Recovery  Recovery
}

// ErrClosed is returned by operations on a closed client.
var ErrClosed = errors.New("kscapiadapter: client closed")

// ErrPolicyDenied is returned by CapabilityPolicy when an operation is disabled
// or outside the configured target generation.
var ErrPolicyDenied = errors.New("kscapiadapter: operation denied by policy")

// Error codes used across the root package. HTTP status mapping lives in
// internal/httpapi, not here.
const (
	ErrInvalidReference      ErrorCode = "invalid_reference"
	ErrInvalidRequest        ErrorCode = "invalid_request"
	ErrInvalidConfiguration  ErrorCode = "invalid_configuration"
	ErrInvalidDeviceIdentity ErrorCode = "invalid_device_identity"
	ErrUnsupportedField      ErrorCode = "unsupported_field"
	ErrUnsupportedHeader     ErrorCode = "unsupported_header"
	ErrInvalidHeader         ErrorCode = "invalid_precondition_header"
	ErrForbidden             ErrorCode = "forbidden"
	ErrNotFound              ErrorCode = "not_found"
	ErrConflict              ErrorCode = "conflict"
	ErrPreconditionFailed    ErrorCode = "precondition_failed"
	ErrPreconditionRequired  ErrorCode = "precondition_required"
	ErrBudgetExceeded        ErrorCode = "budget_exceeded"
	ErrCanceled              ErrorCode = "request_canceled"
	ErrTimeout               ErrorCode = "timeout"
	ErrUpstreamError         ErrorCode = "upstream_error"
	ErrOutcomeUnknown        ErrorCode = "outcome_unknown"
	ErrUnavailable           ErrorCode = "upstream_unavailable"
	ErrAuthentication        ErrorCode = "authentication_failed"
	ErrMFARequired           ErrorCode = "mfa_required"
	ErrEnrollmentRequired    ErrorCode = "enrollment_required"
	ErrInternalError         ErrorCode = "internal_error"
	ErrCleanupFailed         ErrorCode = "cleanup_failed"
)

// upstreamError gives direct and HTTP callers the same primary classification.
// A cleanup failure never replaces a confirmed read or its original error.
func upstreamError(message string, err error) *Error {
	var existing *Error
	if errors.As(err, &existing) && existing != nil {
		return existing
	}
	e := &Error{Code: ErrUpstreamError, Message: message, Err: err}
	var native *kscapi.TransportError
	switch {
	case errors.Is(err, context.Canceled):
		e.Code = ErrCanceled
	case errors.Is(err, context.DeadlineExceeded):
		e.Code = ErrTimeout
	case errors.Is(err, kscapi.ErrBudgetExceeded), errors.Is(err, kscapi.ErrResponseTooLarge):
		e.Code = ErrBudgetExceeded
	case errors.As(err, &native):
		switch {
		case native.Unavailable():
			e.Code = ErrUnavailable
		case native.ResourceUnavailable():
			e.Code = ErrNotFound
			e.Message = "requested resource is unavailable"
		case native.AuthKind == kscapi.AuthEnrollmentRequired:
			e.Code = ErrEnrollmentRequired
			e.Message = "KSC account requires second-factor enrollment"
		case native.AuthKind == kscapi.AuthMFARequired:
			e.Code = ErrMFARequired
			e.Message = "KSC requires a second factor"
		case native.Method == kscapi.MethodStartSession:
			e.Code = ErrAuthentication
			e.Message = "could not establish a KSC session"
		}
	}
	return e
}

const (
	OutcomeRejected           Outcome = "rejected"
	OutcomeFailed             Outcome = "failed"
	OutcomePartial            Outcome = "partial"
	OutcomeSucceeded          Outcome = "succeeded"
	OutcomeAccepted           Outcome = "accepted"
	OutcomeInProgress         Outcome = "in_progress"
	OutcomePartiallySucceeded Outcome = "partially_succeeded"
	OutcomeConfirmedCancelled Outcome = "confirmed_cancelled"
	OutcomeUnknown            Outcome = "unknown"
)

// completeRead records the public outcome only after all resource handling.
func completeRead(trace *telemetry.Trace, coverage Coverage, returned int, err error, warnings []Warning) []Warning {
	trace.Coverage = string(coverage)
	trace.Returned = returned
	var failure *kscapi.TransportError
	if errors.As(err, &failure) && failure.CleanupErr != nil {
		warnings = append(warnings, Warning{Code: ErrCleanupFailed, Title: "KSC session cleanup could not be confirmed", Recovery: "Check the session on the server."})
	}
	for i := range warnings {
		warnings[i].RequestID = trace.RequestID
		trace.Cleanup = "unconfirmed"
	}
	var e *Error
	if !errors.As(err, &e) {
		return warnings
	}
	trace.ErrorCode = string(e.Code)
	e.RequestID = trace.RequestID
	e.Outcome = OutcomeFailed
	switch e.Code {
	case ErrInvalidRequest, ErrInvalidReference, ErrUnsupportedField, ErrInvalidConfiguration:
		e.Outcome = OutcomeRejected
		e.Recovery = "Check the request and configured limits."
	case ErrForbidden, ErrNotFound:
		e.Outcome = OutcomeRejected
		e.Recovery = "Check the requested scope and permissions."
	case ErrAuthentication, ErrMFARequired, ErrEnrollmentRequired:
		e.Recovery = "Check the configured account and authentication requirements."
	case ErrUnavailable, ErrBudgetExceeded:
		e.RetryAfter = time.Second
		e.Recovery = "Check the request limits and server availability."
	default:
		e.Recovery = "Check the operation diagnostics before trying again."
	}
	if coverage == CoveragePartial {
		e.Outcome = OutcomePartial
		e.Recovery = "Treat the returned rows as incomplete."
	}
	return warnings
}
