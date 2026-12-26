package kscapi

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// AuthErrorKind classifies authentication failures that affect recovery.
type AuthErrorKind int

const (
	AuthNone AuthErrorKind = iota
	AuthPasswordRejected
	AuthMFARequired
	AuthEnrollmentRequired
	AuthSessionExpired
)

// TransportError describes one failed KSC transport phase. Error text is
// sanitized; the server message is never exposed.
type TransportError struct {
	Method       string
	Phase        string
	HTTPStatus   int
	PxgError     *PxgError `json:"-"`
	AuthKind     AuthErrorKind
	ReplayUnsafe bool
	CleanupErr   error `json:"-"`
	Err          error `json:"-"`
}

func (e *TransportError) Error() string {
	if e == nil {
		return "kscapi: transport error"
	}
	message := "kscapi: " + e.Phase + " failed"
	if e.Method != "" {
		message += " for " + e.Method
	}
	if e.HTTPStatus != 0 {
		message += fmt.Sprintf(" (HTTP %d)", e.HTTPStatus)
	}
	if e.PxgError != nil {
		message += fmt.Sprintf(" (KSC code %d/%d)", e.PxgError.Code, e.PxgError.Subcode)
	}
	if e.ReplayUnsafe {
		message += "; outcome may be unknown"
	}
	return message
}

// Even a caller inspecting the unwrapped cause should not accidentally
// print the original provider error or a server-supplied module string.
func (e TransportError) String() string   { return e.Error() }
func (e TransportError) GoString() string { return e.Error() }
func (e *TransportError) Unwrap() error   { return e.Err }

var (
	ErrBudgetExceeded      = errors.New("kscapi: request budget exhausted")
	ErrInvalidBudget       = errors.New("kscapi: invalid request budget")
	ErrAccountChanged      = errors.New("kscapi: credential account changed; create a new client")
	ErrUnconfirmedAccessor = errors.New("kscapi: accessor creation could not be confirmed")
	ErrResponseTooLarge    = errors.New("kscapi: response exceeds request budget")
	ErrUnexpectedStatus    = errors.New("kscapi: unexpected HTTP status")
	ErrMalformedResponse   = errors.New("kscapi: malformed response")
	ErrMissingSessionID    = errors.New("kscapi: StartSession returned no session ID")
	ErrInvalidTransportCfg = errors.New("kscapi: invalid transport configuration")
)

func headerError(h http.Header) *PxgError {
	module := h.Get("X-KSC-ErrorModule")
	code, err := strconv.Atoi(h.Get("X-KSC-ErrorId"))
	if err != nil || module == "" {
		return nil
	}
	return &PxgError{Module: module, Code: code}
}

func classifyAuth(method string, status int, challenge, sessionID string, native *PxgError) AuthErrorKind {
	scheme, _, _ := strings.Cut(strings.TrimSpace(challenge), " ")
	if status == http.StatusUnauthorized {
		if method == MethodStartSession && strings.EqualFold(scheme, "KSCMFA") {
			if challengeType(challenge) == "totpreg" {
				return AuthEnrollmentRequired
			}
			return AuthMFARequired
		}
		if method != MethodStartSession && sessionID != "" && strings.EqualFold(scheme, "KSCBasic") {
			return AuthSessionExpired
		}
	}
	if method == MethodStartSession && sessionID == "" && native != nil &&
		(status == http.StatusUnauthorized || status == http.StatusOK) {
		switch native.Module {
		case "SPL":
			if native.Code == 2011 || native.Code == 2013 || native.Code == 2014 {
				return AuthPasswordRejected
			}
		case "KLSTD":
			if native.Code == 1184 && native.Subcode == 5 {
				return AuthPasswordRejected
			}
		case "KLWAT":
			if native.Code == 1453 {
				return AuthPasswordRejected
			}
		}
	}
	return AuthNone
}

func transportAuthKind(err error) AuthErrorKind {
	var transportErr *TransportError
	if errors.As(err, &transportErr) {
		return transportErr.AuthKind
	}
	return AuthNone
}

func transportErr(method, phase string, replayUnsafe bool, err error) *TransportError {
	return &TransportError{Method: method, Phase: phase, ReplayUnsafe: replayUnsafe, Err: err}
}

// Unavailable reports a transient upstream capacity failure, distinct from
// the local caller exhausting an operation budget.
func (e *TransportError) Unavailable() bool {
	return e.HTTPStatus == http.StatusServiceUnavailable || e.HTTPStatus == http.StatusTooManyRequests ||
		(e.PxgError != nil && e.PxgError.Module == "KLSTD" && e.PxgError.Code == 1195)
}

// IsUnsupportedMethod reports an unimplemented native OpenAPI method.
// Live KSC Linux 17.0.0.3992 returns HTTP 200 with KLSTD 1194 (rather than
// HTTP 404 as documented) for unknown methods on authenticated calls.
func (e *TransportError) IsUnsupportedMethod() bool {
	return e.HTTPStatus == http.StatusNotFound ||
		(e.PxgError != nil && e.PxgError.Module == "KLSTD" && e.PxgError.Code == 1194)
}

// ResourceUnavailable identifies missing or inaccessible groups and devices.
// A missing native method or an invalid chunk accessor is not a missing group.
func (e *TransportError) ResourceUnavailable() bool {
	switch e.Method {
	case MethodGetDeviceKeys3:
		return e.HTTPStatus == http.StatusForbidden || (e.PxgError != nil && e.PxgError.Code == 1186 &&
			(e.PxgError.Module == "KLDPE" || e.PxgError.Module == "KLSTD"))
	case MethodGetHostInfo, MethodGetGroupInfoEx, MethodGroupIdGroups, MethodGroupIdUnassigned, MethodFindHosts,
		MethodFindGroups, MethodUpdateGroup, MethodRemoveGroup, MethodUpdateHost, MethodMoveHostsToGroup, MethodRemoveHosts,
		MethodTagRuleGet, MethodHostMoveGetRule, MethodHostMoveUpdateRule, MethodScanGetDiapason,
		MethodAdHostsGetOU, MethodAdHostsGetChildComputer, MethodGetHWInvObject,
		MethodGetHostInvProducts, MethodGetHostInvPatches:
		return e.HTTPStatus == http.StatusForbidden || (e.PxgError != nil && e.PxgError.Module == "KLSTD" &&
			(e.PxgError.Code == 1184 || e.PxgError.Code == 1186))
	default:
		return false
	}
}
