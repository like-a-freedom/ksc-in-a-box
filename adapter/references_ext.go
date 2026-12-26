package kscapiadapter

import (
	"crypto/hmac"
	"encoding/json"
	"strconv"
	"strings"
)

// RefKind identifies the versioned reference prefix for every resource kind in
// full-contract.md section 3.
type RefKind string

const (
	RefKindTask         RefKind = "tsk_1_"
	RefKindPolicy       RefKind = "pol_1_"
	RefKindProfile      RefKind = "prf_1_"
	RefKindPackage      RefKind = "pkg_1_"
	RefKindReport       RefKind = "rpt_1_"
	RefKindQuery        RefKind = "qry_1_"
	RefKindIncident     RefKind = "inc_1_"
	RefKindUser         RefKind = "usr_1_"
	RefKindSecGroup     RefKind = "sgr_1_"
	RefKindRole         RefKind = "rol_1_"
	RefKindServer       RefKind = "srv_1_"
	RefKindVServer      RefKind = "vsr_1_"
	RefKindKey          RefKind = "key_1_"
	RefKindCategory     RefKind = "cat_1_"
	RefKindMoveRule     RefKind = "mvr_1_"
	RefKindScanRange    RefKind = "rng_1_"
	RefKindNlaNetwork   RefKind = "net_1_"
	RefKindAdOU         RefKind = "ou_1_"
	RefKindHWInvObj     RefKind = "hwi_1_"
	RefKindMobileDevice RefKind = "mdev_1_"
)

func (k RefKind) valid() bool {
	switch k {
	case RefKindTask, RefKindPolicy, RefKindProfile, RefKindPackage, RefKindReport,
		RefKindQuery, RefKindIncident, RefKindUser, RefKindSecGroup, RefKindRole,
		RefKindServer, RefKindVServer, RefKindKey, RefKindCategory,
		RefKindMoveRule, RefKindScanRange, RefKindNlaNetwork, RefKindAdOU, RefKindHWInvObj,
		RefKindMobileDevice:
		return true
	default:
		return false
	}
}

// ResourceRef is an immutable, self-contained, HMAC-SHA-256-tagged reference
// for any non-group, non-device domain resource.
type ResourceRef struct {
	kind RefKind
	text string
}

func (r ResourceRef) Kind() RefKind  { return r.kind }
func (r ResourceRef) String() string { return r.text }
func (r ResourceRef) IsZero() bool   { return r.text == "" }

// MarshalJSON encodes ResourceRef as its opaque string token.
func (r ResourceRef) MarshalJSON() ([]byte, error) { return json.Marshal(r.text) }

// UnmarshalJSON parses a canonical ResourceRef string without checking authority.
func (r *ResourceRef) UnmarshalJSON(data []byte) error {
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	if s == "" {
		*r = ResourceRef{}
		return nil
	}
	parsed, err := ParseResourceRef(s)
	if err != nil {
		return err
	}
	*r = parsed
	return nil
}

// ParseResourceRef detects the versioned prefix and validates canonical encoding
// without checking HMAC authority.
func ParseResourceRef(s string) (ResourceRef, error) {
	for _, kind := range []RefKind{
		RefKindTask, RefKindPolicy, RefKindProfile, RefKindPackage, RefKindReport,
		RefKindQuery, RefKindIncident, RefKindUser, RefKindSecGroup, RefKindRole,
		RefKindServer, RefKindVServer, RefKindKey, RefKindCategory,
		RefKindMoveRule, RefKindScanRange, RefKindNlaNetwork, RefKindAdOU, RefKindHWInvObj,
		RefKindMobileDevice,
	} {
		if strings.HasPrefix(s, string(kind)) {
			if _, err := parseReference(s, string(kind), 1); err != nil {
				return ResourceRef{}, err
			}
			return ResourceRef{kind: kind, text: s}, nil
		}
	}
	return ResourceRef{}, invalidReference()
}

// EncodeResourceRef signs a single canonical selector string under kind.
func (c *Client) EncodeResourceRef(kind RefKind, id string) (ResourceRef, error) {
	if c == nil || !kind.valid() || strings.TrimSpace(id) == "" {
		return ResourceRef{}, invalidReference()
	}
	value, err := encodeRef(c.key, string(kind), c.generation, []string{id})
	if err != nil {
		return ResourceRef{}, err
	}
	return ResourceRef{kind: kind, text: value}, nil
}

// EncodeIntResourceRef signs a positive integer native ID under kind.
func (c *Client) EncodeIntResourceRef(kind RefKind, id int) (ResourceRef, error) {
	if id <= 0 {
		return ResourceRef{}, invalidReference()
	}
	return c.EncodeResourceRef(kind, strconv.Itoa(id))
}

// VerifyResourceRef checks prefix, canonical syntax, and constant-time HMAC tag.
func (c *Client) VerifyResourceRef(raw string, wantKind RefKind) (string, bool) {
	if c == nil || !wantKind.valid() || !strings.HasPrefix(raw, string(wantKind)) {
		return "", false
	}
	selector, err := parseReference(raw, string(wantKind), 1)
	if err != nil {
		return "", false
	}
	expected, err := encodeRef(c.key, string(wantKind), c.generation, selector)
	if err != nil {
		return "", false
	}
	if !hmac.Equal([]byte(raw), []byte(expected)) {
		return "", false
	}
	return selector[0], true
}

// VerifyIntResourceRef checks a signed integer reference under wantKind.
func (c *Client) VerifyIntResourceRef(raw string, wantKind RefKind) (int, bool) {
	s, ok := c.VerifyResourceRef(raw, wantKind)
	if !ok {
		return 0, false
	}
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 || strconv.Itoa(id) != s {
		return 0, false
	}
	return id, true
}
