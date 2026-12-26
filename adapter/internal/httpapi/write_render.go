package httpapi

import (
	"net/http"
	"strconv"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func renderWriteOutcome(w http.ResponseWriter, status int, etag, location string, payload any) error {
	if etag != "" {
		w.Header().Set("ETag", etag)
	}
	if location != "" {
		w.Header().Set("Location", location)
	}
	return writeJSONStatus(w, status, payload)
}

func renderAccepted(w http.ResponseWriter, accepted adapter.AcceptedOperation) error {
	if accepted.Location != "" {
		w.Header().Set("Location", accepted.Location)
	}
	secs := int(accepted.RetryAfter.Seconds())
	if secs < 1 {
		secs = 1
	}
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	return writeJSONStatus(w, http.StatusAccepted, accepted)
}

func renderPreview(w http.ResponseWriter, preview any) error {
	return writeJSONStatus(w, http.StatusOK, preview)
}
