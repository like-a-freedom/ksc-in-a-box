package kscapi

import (
	"fmt"
)

// SecretBytes holds sensitive binary material (certificates, private keys,
// client secrets, encrypted DPE key blobs, restore payloads, QR images) and
// prevents accidental JSON or fmt serialization.
type SecretBytes struct {
	raw []byte
}

// NewSecretBytes wraps a copy of raw sensitive bytes.

// NewSecretBytes wraps a copy of raw sensitive bytes.
func NewSecretBytes(raw []byte) SecretBytes {
	if len(raw) == 0 {
		return SecretBytes{}
	}
	cp := make([]byte, len(raw))
	copy(cp, raw)
	return SecretBytes{raw: cp}
}

// SecretString holds sensitive text values (API keys, OAuth secrets,
// nonces, states, storage keys, passwords, JWKS JSON) and prevents accidental leakage.
type SecretString struct {
	raw string
}

// NewSecretString wraps a sensitive string.

// NewSecretString wraps a sensitive string.
func NewSecretString(raw string) SecretString { return SecretString{raw: raw} }

// Bytes returns a defensive copy of the underlying sensitive bytes.
func (s SecretBytes) Bytes() []byte {
	if len(s.raw) == 0 {
		return nil
	}
	cp := make([]byte, len(s.raw))
	copy(cp, s.raw)
	return cp
}

// Len reports the byte length without exposing contents.
func (s SecretBytes) Len() int { return len(s.raw) }

// MarshalJSON always returns JSON null so secret bytes never leak.
func (s SecretBytes) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

// String redacts secret bytes for logs and formatting.
func (s SecretBytes) String() string { return redacted }

// GoString redacts secret bytes for %#v formatting.
func (s SecretBytes) GoString() string {
	return fmt.Sprintf("SecretBytes(%s, len=%d)", redacted, len(s.raw))
}

// Value returns the underlying sensitive string for explicit outbound RPC encoding.
func (s SecretString) Value() string { return s.raw }

// IsEmpty reports whether the secret string is empty.
func (s SecretString) IsEmpty() bool { return s.raw == "" }

// MarshalJSON always returns JSON null so secrets never leak.
func (s SecretString) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

// String redacts secret text for logs and formatting.
func (s SecretString) String() string { return redacted }

// GoString redacts secret text for %#v formatting.
func (s SecretString) GoString() string {
	return fmt.Sprintf("SecretString(%s, len=%d)", redacted, len(s.raw))
}
