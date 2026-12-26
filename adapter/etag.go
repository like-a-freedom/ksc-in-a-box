package kscapiadapter

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
)

// ETag is a strong RFC 9110 entity-tag with explicit provenance:
// either "rev:<kind>:<revision>" or "fp1:<base64url-sha256>".
type ETag struct {
	quoted string
	mode   PreconditionMode
}

// IsZero reports whether the ETag is unset.
func (e ETag) IsZero() bool { return e.quoted == "" }

// Mode returns whether this ETag came from a native revision or a fingerprint.
func (e ETag) Mode() PreconditionMode { return e.mode }

// HeaderValue returns the strong quoted RFC 9110 representation.
func (e ETag) HeaderValue() string { return e.quoted }

// String returns the quoted ETag representation.
func (e ETag) String() string { return e.quoted }

// Equal compares two strong ETags in constant time.
func (e ETag) Equal(other ETag) bool {
	if e.IsZero() || other.IsZero() || e.mode != other.mode {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(e.quoted), []byte(other.quoted)) == 1
}

// NewNativeRevisionETag constructs a strong ETag from a KSC native revision.
func NewNativeRevisionETag(kind, revision string) (ETag, error) {
	if !validRevisionToken(kind) || !validRevisionToken(revision) {
		return ETag{}, errors.New("invalid native revision ETag component")
	}
	return ETag{
		quoted: `"rev:` + kind + `:` + revision + `"`,
		mode:   PreconditionNativeRevision,
	}, nil
}

// NewFingerprintETag hashes the canonical JSON encoding of v (Go's json.Marshal
// sorts map keys lexicographically) into a strong fp1 ETag.
func NewFingerprintETag(v any) (ETag, error) {
	canonical, err := json.Marshal(v)
	if err != nil {
		return ETag{}, err
	}
	sum := sha256.Sum256(canonical)
	encoded := base64.RawURLEncoding.EncodeToString(sum[:])
	return ETag{
		quoted: `"fp1:` + encoded + `"`,
		mode:   PreconditionFingerprint,
	}, nil
}

// ParseStrongETag parses exactly one strong quoted ETag carrying a supported
// provenance prefix. Wildcards (*), weak tags (W/"..."), lists and malformed
// values are rejected.
func ParseStrongETag(raw string) (ETag, error) {
	if len(raw) < 4 || raw[0] != '"' || raw[len(raw)-1] != '"' {
		return ETag{}, errors.New("expected a single strong quoted ETag")
	}
	inner := raw[1 : len(raw)-1]
	if strings.ContainsAny(inner, "\"\\\r\n\t ") {
		return ETag{}, errors.New("ETag contains invalid characters")
	}
	if rest, ok := strings.CutPrefix(inner, "rev:"); ok {
		kind, rev, sep := strings.Cut(rest, ":")
		if !sep || !validRevisionToken(kind) || !validRevisionToken(rev) {
			return ETag{}, errors.New("invalid native revision ETag")
		}
		return ETag{quoted: raw, mode: PreconditionNativeRevision}, nil
	}
	if digest, ok := strings.CutPrefix(inner, "fp1:"); ok {
		decoded, err := base64.RawURLEncoding.Strict().DecodeString(digest)
		if err != nil || len(decoded) != sha256.Size {
			return ETag{}, errors.New("invalid fingerprint ETag")
		}
		return ETag{quoted: raw, mode: PreconditionFingerprint}, nil
	}
	return ETag{}, errors.New("unsupported ETag provenance prefix")
}

func validRevisionToken(s string) bool {
	if s == "" || len(s) > 128 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' || c == '.' {
			continue
		}
		return false
	}
	return true
}
