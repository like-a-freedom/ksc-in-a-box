package httpapi

import (
	"net/http"
	"net/url"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

func (h *Handler) serveFields(w *responseWriter, r *http.Request, id string) {
	if r.ContentLength != 0 || len(r.TransferEncoding) != 0 {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid_request", "Field discovery does not accept a body", id, "", nil)
		return
	}
	values, err := url.ParseQuery(r.URL.RawQuery)
	if err != nil || !validFieldParams(values) {
		WriteProblem(w, http.StatusUnprocessableEntity, "invalid_query", "Invalid field discovery parameters", id, "query", nil)
		return
	}
	release, ok := h.acquire(w, r, id)
	if !ok {
		return
	}
	defer release()
	page, err := h.client.Devices().DescribeFields(r.Context(), adapter.FieldQuery{IncludeConstraints: values.Get("include") == "constraints", Name: adapter.DeviceField(values.Get("name")), Use: values.Get("use")})
	if err != nil {
		h.writeOperationError(w, id, err)
		return
	}
	type item struct {
		Constraints *adapter.StringConstraints `json:"constraints,omitempty"`
		ID          adapter.DeviceField        `json:"id"`
		Type        string                     `json:"type"`
		Operators   []string                   `json:"operators"`
		Sortable    bool                       `json:"sortable"`
	}
	items := make([]item, 0, len(page.Items))
	for _, f := range page.Items {
		items = append(items, item{Constraints: f.Constraints, ID: f.ID, Type: f.Type, Operators: f.Operators, Sortable: f.Sortable})
	}
	response := struct {
		Items    []item           `json:"items"`
		Returned int              `json:"returned"`
		Coverage adapter.Coverage `json:"coverage"`
		HasMore  *bool            `json:"has_more"`
	}{Items: items, Returned: len(items), Coverage: page.Coverage, HasMore: page.HasMore}
	if err := writeJSON(w, response); err != nil {
		w.writeError = true
	}
}

func validFieldParams(values url.Values) bool {
	for key, v := range values {
		if key == "include" && len(v) == 1 && v[0] == "constraints" && values.Get("name") != "" {
			continue
		}
		if len(v) != 1 || v[0] == "" || key != "name" && key != "use" {
			return false
		}
	}
	return true
}
