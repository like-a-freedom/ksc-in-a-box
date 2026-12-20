package httpapi

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"strings"
)

func bearerDigest(token string) [sha256.Size]byte {
	return sha256.Sum256([]byte(token))
}

// RFC 6750 section 2.1 permits token68 with trailing padding only.
func validBearerToken(token string) bool {
	core := strings.TrimRight(token, "=")
	if core == "" {
		return false
	}
	for _, c := range core {
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || strings.ContainsRune("-._~+/", c) {
			continue
		}
		return false
	}
	return true
}

func (h *Handler) authorized(r *http.Request) bool {
	values := r.Header.Values("Authorization")
	if len(values) != 1 {
		return false
	}
	scheme, token, ok := strings.Cut(values[0], " ")
	token = strings.TrimLeft(token, " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || !validBearerToken(token) {
		return false
	}
	candidate := bearerDigest(token)
	return subtle.ConstantTimeCompare(candidate[:], h.tokenDigest[:]) == 1
}
