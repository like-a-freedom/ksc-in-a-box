package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	adapter "github.com/like-a-freedom/ksc-in-a-box/adapter"
)

// checkControlHeaders validates HTTP control headers strictly before admission:
//   - Idempotency-Key is rejected with 400 unsupported_header on every route.
//   - If-None-Match is rejected with 400 on writes.
//   - If-Match is rejected on bulk routes, and must be exactly one strong quoted
//     ETag on single-target writes.
//   - Prefer: wait=<positive-int> is parsed strictly; non-wait preferences are ignored.
func checkControlHeaders(h http.Header, desc adapter.OperationDescriptor, isBulk bool) (ifMatch adapter.ETag, hasIfMatch bool, preferWait time.Duration, err *adapter.Error) {
	if len(h.Values("Idempotency-Key")) != 0 {
		return adapter.ETag{}, false, 0, &adapter.Error{
			Code:    adapter.ErrUnsupportedHeader,
			Message: "Idempotency-Key is not supported by this stateless adapter",
		}
	}
	if desc.Impact != adapter.ImpactRead && len(h.Values("If-None-Match")) != 0 {
		return adapter.ETag{}, false, 0, &adapter.Error{
			Code:    adapter.ErrInvalidHeader,
			Message: "If-None-Match is not supported on mutating operations",
		}
	}
	ifMatchVals := h.Values("If-Match")
	if len(ifMatchVals) > 0 {
		if isBulk {
			return adapter.ETag{}, false, 0, &adapter.Error{
				Code:    adapter.ErrInvalidHeader,
				Message: "Bulk operations require per-target etag fields instead of If-Match",
			}
		}
		if len(ifMatchVals) != 1 {
			return adapter.ETag{}, false, 0, &adapter.Error{
				Code:    adapter.ErrInvalidHeader,
				Message: "Expected exactly one If-Match header",
			}
		}
		tag, parseErr := adapter.ParseStrongETag(strings.TrimSpace(ifMatchVals[0]))
		if parseErr != nil {
			return adapter.ETag{}, false, 0, &adapter.Error{
				Code:    adapter.ErrInvalidHeader,
				Message: "If-Match must contain one strong quoted ETag",
			}
		}
		ifMatch = tag
		hasIfMatch = true
	}

	wait, waitErr := parsePreferWait(h.Values("Prefer"))
	if waitErr != nil {
		return adapter.ETag{}, false, 0, waitErr
	}
	return ifMatch, hasIfMatch, wait, nil
}

func parsePreferWait(values []string) (time.Duration, *adapter.Error) {
	var parsed time.Duration
	found := false
	for _, header := range values {
		for _, token := range strings.Split(header, ",") {
			token = strings.TrimSpace(token)
			if token == "" {
				continue
			}
			key, val, hasEq := strings.Cut(token, "=")
			if !strings.EqualFold(strings.TrimSpace(key), "wait") {
				continue
			}
			if !hasEq || found {
				return 0, &adapter.Error{
					Code:    adapter.ErrInvalidHeader,
					Message: "Invalid Prefer wait directive",
				}
			}
			secs, err := strconv.Atoi(strings.TrimSpace(val))
			if err != nil || secs <= 0 {
				return 0, &adapter.Error{
					Code:    adapter.ErrInvalidHeader,
					Message: "Prefer wait must be a positive integer number of seconds",
				}
			}
			parsed = time.Duration(secs) * time.Second
			found = true
		}
	}
	return parsed, nil
}

func effectiveAsyncWait(requested, descriptorMax, operatorMax time.Duration) time.Duration {
	limit := descriptorMax
	if operatorMax > 0 && (limit <= 0 || operatorMax < limit) {
		limit = operatorMax
	}
	if requested > 0 && (limit <= 0 || requested < limit) {
		limit = requested
	}
	return limit
}
