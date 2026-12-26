package httpapi

import (
	"encoding/json"
	"net/http"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

type problem struct {
	Type      string                  `json:"type"`
	Status    int                     `json:"status"`
	Code      string                  `json:"code"`
	Title     string                  `json:"title"`
	RequestID string                  `json:"request_id"`
	Path      string                  `json:"path,omitempty"`
	Outcome   adapter.Outcome         `json:"outcome,omitempty"`
	Recovery  adapter.Recovery        `json:"recovery,omitempty"`
	Reconcile *adapter.ReconcileHint  `json:"reconcile,omitempty"`
	Targets   []adapter.TargetOutcome `json:"targets,omitempty"`
	Warnings  []problemDiagnostic     `json:"warnings,omitempty"`
}

// WriteOutcomeProblem writes a post-dispatch 502/504 RFC 9457 problem carrying
// uncertain write outcome metadata so callers never mistake unknown for 200.
func WriteOutcomeProblem(w http.ResponseWriter, status int, code, title, reqID string, outcome adapter.Outcome, recovery adapter.Recovery, reconcile *adapter.ReconcileHint, targets []adapter.TargetOutcome) {
	if tracked, ok := w.(*responseWriter); ok && tracked.trace != nil {
		tracked.trace.ErrorCode = code
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/problem+json")
	if reqID != "" {
		w.Header().Set("X-Request-ID", reqID)
	}
	w.WriteHeader(status)
	body, err := json.Marshal(problem{
		Type:      "urn:ksc-api-adapter:problem:" + code,
		Status:    status,
		Code:      code,
		Title:     title,
		RequestID: reqID,
		Outcome:   outcome,
		Recovery:  recovery,
		Reconcile: reconcile,
		Targets:   targets,
	})
	if err != nil {
		return
	}
	_, _ = w.Write(append(body, '\n')) // Best-effort HTTP body write after headers.
}

// WriteProblem writes one safe RFC 9457-compatible problem response.
func WriteProblem(w http.ResponseWriter, status int, code, title, reqID, path string, extraHeaders http.Header) {
	writeProblem(w, status, code, title, reqID, path, nil, extraHeaders)
}

func writeProblem(w http.ResponseWriter, status int, code, title, reqID, path string, warnings []problemDiagnostic, extraHeaders http.Header) {
	if tracked, ok := w.(*responseWriter); ok && tracked.trace != nil {
		tracked.trace.ErrorCode = code
	}
	for key, values := range extraHeaders {
		for _, value := range values {
			w.Header().Add(key, value)
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/problem+json")
	if reqID != "" {
		w.Header().Set("X-Request-ID", reqID)
	}
	w.WriteHeader(status)
	body, err := json.Marshal(problem{
		Type:      "urn:ksc-api-adapter:problem:" + code,
		Status:    status,
		Code:      code,
		Title:     title,
		RequestID: reqID,
		Path:      path,
		Warnings:  warnings,
	})
	if err != nil {
		return
	}
	if _, err := w.Write(append(body, '\n')); err != nil {
		return
	}
}
