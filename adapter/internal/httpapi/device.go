package httpapi

import (
	"net/http"
	"strings"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveDevice(w *responseWriter, r *http.Request, id string) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		WriteProblem(w, 422, "invalid_request", "Device lookup does not accept a body", id, "", nil)
		return
	}
	rawRef, ok := strings.CutPrefix(r.URL.EscapedPath(), "/v1/devices/")
	if !ok {
		h.writeOperationError(w, id, &adapter.Error{Code: adapter.ErrInvalidReference, Message: "reference is malformed"})
		return
	}
	ref, err := adapter.ParseDeviceRef(rawRef)
	if err != nil {
		h.writeOperationError(w, id, err)
		return
	}
	release, ok := h.acquire(w, r, id)
	if !ok {
		return
	}
	defer release()
	device, err := h.client.Devices().Get(r.Context(), ref, nil)
	if err != nil {
		h.writeOperationError(w, id, err)
		return
	}
	if err := writeJSON(w, renderDevice(device)); err != nil {
		w.writeError = true
	}
}
