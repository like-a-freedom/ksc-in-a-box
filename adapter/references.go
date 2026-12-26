package kscapiadapter

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ReferenceKey is a 32-byte random MAC key that binds a selector to this adapter.
// It is independent of login credentials, is never generated on process start,
// and its bytes are never logged, stringified or transmitted.
type ReferenceKey struct {
	value [32]byte
}

// NewReferenceKey validates that raw is exactly 32 bytes and copies it so that
// later mutation of raw does not change the key.
func NewReferenceKey(raw []byte) (ReferenceKey, error) {
	if len(raw) != 32 {
		return ReferenceKey{}, &Error{
			Code:    ErrInvalidReference,
			Message: "reference key must be 32 bytes, got " + strconv.Itoa(len(raw)),
		}
	}
	var key ReferenceKey
	copy(key.value[:], raw)
	return key, nil
}

func (k ReferenceKey) String() string   { return "[REDACTED]" }
func (k ReferenceKey) GoString() string { return "[REDACTED]" }

const (
	groupPrefix        = "grp_1_"
	childGroupPrefix   = "grp_c_1_"
	devicePrefix       = "dev_1_"
	maxReferenceLength = 1024
)

// GroupRef is an immutable reference to a root role or child group ID. Parsing
// checks syntax. Only a client with the configured key and generation can verify its tag.
type GroupRef struct {
	text    string
	role    RootRole
	childID int
	isChild bool
}

// DeviceRef identifies a device record by its host key and agent ID.
type DeviceRef struct{ text string }

func (r GroupRef) String() string  { return r.text }
func (r GroupRef) IsZero() bool    { return r.text == "" }
func (r GroupRef) IsChild() bool   { return r.isChild }
func (r DeviceRef) String() string { return r.text }
func (r DeviceRef) IsZero() bool   { return r.text == "" }

// MarshalJSON encodes GroupRef as its canonical opaque string token.
func (r GroupRef) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.text)
}

// UnmarshalJSON parses a canonical GroupRef string without checking authority.
func (r *GroupRef) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		*r = GroupRef{}
		return nil
	}
	parsed, err := ParseGroupRef(s)
	if err != nil {
		return err
	}
	*r = parsed
	return nil
}

// MarshalJSON encodes DeviceRef as its canonical opaque string token.
func (r DeviceRef) MarshalJSON() ([]byte, error) {
	return json.Marshal(r.text)
}

// UnmarshalJSON parses a canonical DeviceRef string without checking authority.
func (r *DeviceRef) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		*r = DeviceRef{}
		return nil
	}
	parsed, err := ParseDeviceRef(s)
	if err != nil {
		return err
	}
	*r = parsed
	return nil
}

func (role RootRole) valid() bool { return role == RoleManaged || role == RoleUnassigned }

// ParseGroupRef validates the canonical encoding for either a root group ref
// (grp_1_) or a child group ref (grp_c_1_) without checking authority.
func ParseGroupRef(s string) (GroupRef, error) {
	if strings.HasPrefix(s, childGroupPrefix) {
		selector, err := parseReference(s, childGroupPrefix, 1)
		if err != nil {
			return GroupRef{}, err
		}
		id, err := strconv.Atoi(selector[0])
		if err != nil || id <= 0 || strconv.Itoa(id) != selector[0] {
			return GroupRef{}, invalidReference()
		}
		return GroupRef{text: s, childID: id, isChild: true}, nil
	}
	selector, err := parseReference(s, groupPrefix, 1)
	if err != nil {
		return GroupRef{}, err
	}
	role := RootRole(selector[0])
	if !role.valid() {
		return GroupRef{}, invalidReference()
	}
	return GroupRef{text: s, role: role}, nil
}

// ParseDeviceRef validates the canonical encoding without checking authority.
func ParseDeviceRef(s string) (DeviceRef, error) {
	if _, err := parseReference(s, devicePrefix, 2); err != nil {
		return DeviceRef{}, err
	}
	return DeviceRef{text: s}, nil
}

func invalidReference() error {
	return &Error{Code: ErrInvalidReference, Message: "reference is malformed"}
}

func parseReference(s, prefix string, parts int) ([]string, error) {
	payload, ok := strings.CutPrefix(s, prefix)
	if !ok || len(s) > maxReferenceLength || strings.ContainsAny(payload, "\r\n") {
		return nil, invalidReference()
	}
	raw, err := base64.RawURLEncoding.Strict().DecodeString(payload)
	if err != nil || len(raw) <= sha256.Size {
		return nil, invalidReference()
	}
	data := raw[:len(raw)-sha256.Size]
	var selector []string
	if err := json.Unmarshal(data, &selector); err != nil || len(selector) != parts {
		return nil, invalidReference()
	}
	for _, part := range selector {
		if part == "" {
			return nil, invalidReference()
		}
	}
	canonical, err := json.Marshal(selector)
	if err != nil || !bytes.Equal(data, canonical) {
		return nil, invalidReference()
	}
	return selector, nil
}

func encodeGroupRootRef(key ReferenceKey, generation string, role RootRole) (GroupRef, error) {
	if !role.valid() {
		return GroupRef{}, invalidReference()
	}
	value, err := encodeRef(key, groupPrefix, generation, []string{string(role)})
	if err != nil {
		return GroupRef{}, err
	}
	return GroupRef{text: value, role: role}, nil
}

func encodeGroupChildRef(key ReferenceKey, generation string, id int) (GroupRef, error) {
	if id <= 0 {
		return GroupRef{}, invalidReference()
	}
	value, err := encodeRef(key, childGroupPrefix, generation, []string{strconv.Itoa(id)})
	if err != nil {
		return GroupRef{}, err
	}
	return GroupRef{text: value, childID: id, isChild: true}, nil
}

func decodeGroupRef(key ReferenceKey, generation string, r GroupRef) (role RootRole, childID int, isChild bool, err error) {
	if r.isChild {
		expected, err := encodeGroupChildRef(key, generation, r.childID)
		if err != nil {
			return "", 0, false, err
		}
		if !hmac.Equal([]byte(r.text), []byte(expected.text)) {
			return "", 0, false, apiError(ErrNotFound, "requested group is unavailable", nil)
		}
		return "", r.childID, true, nil
	}
	role, err = decodeGroupRootRef(key, generation, r)
	if err != nil {
		return "", 0, false, err
	}
	return role, 0, false, nil
}

func decodeGroupRootRef(key ReferenceKey, generation string, r GroupRef) (RootRole, error) {
	expected, err := encodeGroupRootRef(key, generation, r.role)
	if err != nil {
		return "", err
	}
	// Both representations are canonical, with the same prefix and selector.
	// Compare the entire tagged value in constant time after the policy check.
	if !hmac.Equal([]byte(r.text), []byte(expected.text)) {
		return "", apiError(ErrNotFound, "requested group is unavailable", nil)
	}
	return r.role, nil
}

func decodeDeviceRef(key ReferenceKey, generation string, ref DeviceRef) (host, instance string, err error) {
	keys, err := parseReference(ref.text, devicePrefix, 2)
	if err != nil {
		return "", "", err
	}
	expected, err := encodeDeviceRef(key, generation, keys[0], keys[1])
	if err != nil {
		return "", "", err
	}
	if !hmac.Equal([]byte(ref.text), []byte(expected.text)) {
		return "", "", apiError(ErrNotFound, "requested resource is unavailable", nil)
	}
	return keys[0], keys[1], nil
}

func encodeDeviceRef(key ReferenceKey, generation, hostName, instanceID string) (DeviceRef, error) {
	if hostName == "" || instanceID == "" || !utf8.ValidString(hostName) || !utf8.ValidString(instanceID) ||
		len(hostName) > maxReferenceLength || len(instanceID) > maxReferenceLength {
		return DeviceRef{}, apiError(ErrInvalidDeviceIdentity, "device identity is incomplete or invalid", nil)
	}
	value, err := encodeRef(key, devicePrefix, generation, []string{hostName, instanceID})
	if err != nil {
		return DeviceRef{}, err
	}
	if len(value) > maxReferenceLength {
		return DeviceRef{}, apiError(ErrInvalidDeviceIdentity, "device identity exceeds the reference size limit", nil)
	}
	return DeviceRef{text: value}, nil
}

// The signed input includes the target and scope. Only the canonical selector
// and full HMAC tag are carried by the reference.
func encodeRef(key ReferenceKey, prefix, generation string, selector []string) (string, error) {
	body, err := json.Marshal(selector)
	if err != nil {
		return "", apiError(ErrInternalError, "encode reference selector", err)
	}
	input, err := json.Marshal(append([]string{prefix, generation, "primary"}, selector...))
	if err != nil {
		return "", apiError(ErrInternalError, "encode reference scope", err)
	}
	mac := hmac.New(sha256.New, key.value[:])
	// hash.Hash.Write is specified to never return an error.
	_, _ = mac.Write(input)
	return prefix + base64.RawURLEncoding.EncodeToString(mac.Sum(body)), nil
}
