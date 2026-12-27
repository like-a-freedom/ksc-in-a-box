package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"strings"
)

var (
	errInvalidArg = errors.New("kscapi: invalid argument")
	redacted      = "[REDACTED]"
)

// --- Private access* helpers ---

func accessValidateNonEmptyFields(param string, fields []string) error {
	if len(fields) == 0 {
		return fmt.Errorf("%w: %s must be non-empty", errInvalidArg, param)
	}
	for _, f := range fields {
		if strings.TrimSpace(f) == "" {
			return fmt.Errorf("%w: %s contains empty field name", errInvalidArg, param)
		}
	}
	return nil
}

func accessCopyStrings(src []string) []string {
	out := make([]string, len(src))
	copy(out, src)
	return out
}

func accessBuildFindRequest(filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) map[string]any {
	if fieldsToOrder == nil {
		fieldsToOrder = []string{}
	}
	return map[string]any{
		"strFilter":       filter,
		"pFieldsToReturn": accessCopyStrings(fieldsToReturn),
		"pFieldsToOrder":  accessCopyStrings(fieldsToOrder),
		"lMaxLifeTime":    maxLifeTime,
	}
}

func accessUnmarshalRaw(body []byte, dst any) error {
	if err := json.Unmarshal(body, dst); err != nil {
		return ErrMalformedResponse
	}
	return nil
}

func accessUnwrapParams(raw jsontext.Value) (jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var wrap struct {
		Type  string         `json:"type"`
		Value jsontext.Value `json:"value"`
	}
	if err := json.Unmarshal(raw, &wrap); err == nil && wrap.Type == "params" {
		if len(wrap.Value) == 0 || wrap.Value.Kind() == 'n' {
			return jsontext.Value("{}"), nil
		}
		return wrap.Value, nil
	}
	return raw, nil
}

func accessReadString(raw jsontext.Value) string {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return ""
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return ""
	}
	return s
}

func accessReadBool(raw jsontext.Value) bool {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return false
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return false
	}
	return b
}

func accessReadInt64(raw jsontext.Value) int64 {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return 0
	}
	v, _, _, err := DecodePxgInt64(raw)
	if err != nil {
		return 0
	}
	return v
}

func accessReadDateTime(raw jsontext.Value) string {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return ""
	}
	if raw.Kind() == '{' {
		var dt struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &dt); err == nil && dt.Type == "datetime" {
			return dt.Value
		}
	}
	return accessReadString(raw)
}

func accessDecodeAccount(raw jsontext.Value) (AccessAccount, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return AccessAccount{}, nil
	}
	unwrapped, err := accessUnwrapParams(raw)
	if err != nil {
		return AccessAccount{}, err
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(unwrapped, &m); err != nil {
		return AccessAccount{}, ErrMalformedResponse
	}
	return AccessAccount{
		DN:               accessReadString(m["dn"]),
		InternalUserID:   int(accessReadInt64(m["kscInternalUserId"])),
		IsGlobalOperator: accessReadBool(m["bUserGloper"]),
		IsServiceAccount: accessReadBool(m["bUserService"]),
		SystemID:         accessReadString(m["systemId"]),
	}, nil
}

func accessDecodeAclPermList(items []jsontext.Value) ([]AclPermissionEntry, error) {
	out := make([]AclPermissionEntry, 0, len(items))
	for _, item := range items {
		unwrapped, err := accessUnwrapParams(item)
		if err != nil {
			return nil, err
		}
		var m map[string]jsontext.Value
		if err := json.Unmarshal(unwrapped, &m); err != nil {
			return nil, ErrMalformedResponse
		}
		acct, err := accessDecodeAccount(m["account"])
		if err != nil {
			return nil, err
		}
		out = append(out, AclPermissionEntry{
			Account:    acct,
			Inerasable: accessReadBool(m["inerasable"]),
			ReadOnly:   accessReadBool(m["read_only"]),
			RawPerms:   m["permissions"],
		})
	}
	return out, nil
}

func accessDecodeAclRoleList(items []jsontext.Value) ([]AclRoleEntry, error) {
	out := make([]AclRoleEntry, 0, len(items))
	for _, item := range items {
		unwrapped, err := accessUnwrapParams(item)
		if err != nil {
			return nil, err
		}
		var m map[string]jsontext.Value
		if err := json.Unmarshal(unwrapped, &m); err != nil {
			return nil, ErrMalformedResponse
		}
		acct, err := accessDecodeAccount(m["account"])
		if err != nil {
			return nil, err
		}
		var roles []string
		if len(m["roles"]) > 0 {
			if err := json.Unmarshal(m["roles"], &roles); err != nil {
				return nil, ErrMalformedResponse
			}
		}
		out = append(out, AclRoleEntry{
			Account:    acct,
			Inerasable: accessReadBool(m["inerasable"]),
			ReadOnly:   accessReadBool(m["read_only"]),
			Roles:      roles,
		})
	}
	return out, nil
}
