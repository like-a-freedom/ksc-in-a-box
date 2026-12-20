package httpapi

import (
	"errors"
	"mime"
	"net/http"
	"strings"
)

var errUnsupportedMediaType = errors.New("expected application/json with optional UTF-8 charset")

func checkJSONContentType(h http.Header) error {
	values := h.Values("Content-Type")
	if len(values) != 1 || len(h.Values("Content-Encoding")) != 0 {
		return errUnsupportedMediaType
	}
	media, params, err := mime.ParseMediaType(values[0])
	if err != nil || !strings.EqualFold(media, "application/json") {
		return errUnsupportedMediaType
	}
	_, param, hasParam := strings.Cut(values[0], ";")
	if !hasParam {
		return nil
	}
	// ParseMediaType also accepts MIME continuations and merges equal
	// duplicates. The HTTP contract permits exactly one literal charset.
	name, _, ok := strings.Cut(param, "=")
	if !ok || strings.Contains(param, ";") || !strings.EqualFold(strings.TrimSpace(name), "charset") ||
		len(params) != 1 || !strings.EqualFold(params["charset"], "utf-8") {
		return errUnsupportedMediaType
	}
	return nil
}
