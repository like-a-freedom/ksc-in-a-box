package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
	"github.com/like-a-freedom/ksc-in-a-box/adapter/internal/strictjson"
)

type searchRequest struct {
	Sort   []adapter.DeviceSort  `json:"sort"`
	Filter *adapter.DeviceFilter `json:"filter"`
	Group  string                `json:"group"`
	Fields []adapter.DeviceField `json:"fields"`
	Limit  *int                  `json:"limit"`
}

func (h *Handler) serveDeviceSearch(w *responseWriter, r *http.Request, requestID string) {
	if err := checkJSONContentType(r.Header); err != nil {
		WriteProblem(w, http.StatusUnsupportedMediaType, "unsupported_media_type", "Expected an unencoded application/json body", requestID, "", nil)
		return
	}
	// Bound concurrent body buffering and decoding as well as native work.
	release, ok := h.acquire(w, r, requestID)
	if !ok {
		return
	}
	defer release()
	var input searchRequest
	if err := h.decodeSearch(r.Context(), w.ResponseWriter, r, &input); err != nil {
		if ctxErr := r.Context().Err(); ctxErr != nil {
			h.writeOperationError(w, requestID, ctxErr)
			return
		}
		if errors.Is(err, strictjson.ErrBodyTooLarge) {
			WriteProblem(w, http.StatusRequestEntityTooLarge, "body_too_large", "Request body exceeds the configured limit", requestID, "", nil)
			return
		}
		var validationErr *strictjson.ValidationError
		path := ""
		code := "invalid_request"
		if errors.As(err, &validationErr) {
			path = operationErrorPath(validationErr)
			code = validationErr.Code
		}
		WriteProblem(w, http.StatusUnprocessableEntity, code, "Request body is invalid", requestID, path, nil)
		return
	}
	if input.Limit != nil && *input.Limit == 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid_request", "Limit must be positive", requestID, "limit", nil)
		return
	}
	group, err := adapter.ParseGroupRef(input.Group)
	if err != nil {
		h.writeOperationError(w, requestID, err)
		return
	}
	limit := 0
	if input.Limit != nil {
		limit = *input.Limit
	}
	page, searchErr := h.client.Devices().Search(r.Context(), adapter.DeviceQuery{Sort: input.Sort, Filter: input.Filter, Group: group, Fields: input.Fields, Limit: limit})
	if searchErr != nil && len(page.Items) == 0 {
		h.writeOperationErrorWithWarnings(w, requestID, searchErr, page.Warnings)
		return
	}
	if err := renderDevicePage(w, page, requestID); err != nil {
		w.writeError = true
	}
}

// Canceling a request context does not unblock a server-side body read.
// Interrupt only on cancellation so an earlier server read deadline still
// applies. Join the callback before giving the writer back to net/http.
func (h *Handler) decodeSearch(ctx context.Context, w http.ResponseWriter, r *http.Request, input *searchRequest) error {
	done := make(chan struct{})
	var interruptErr error
	stop := context.AfterFunc(ctx, func() {
		defer close(done)
		interruptErr = http.NewResponseController(w).SetReadDeadline(time.Now())
	})
	err := strictjson.Decode(ctx, r.Body, h.maxBodyBytes, input)
	if !stop() {
		<-done
		return errors.Join(ctx.Err(), interruptErr, err)
	}
	return err
}
