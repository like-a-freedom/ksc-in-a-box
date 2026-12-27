package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	policyMaxFinalDeleteObjects = 100
	policyMaxProfileNameRunes   = 100
)

// --- policy-prefixed private helpers ---

func policyValidatePolicyID(id int64) error {
	if id < 1 || id > math.MaxInt32 {
		return fmt.Errorf("kscapi: policy ID must be in [1, MaxInt32], got %d", id)
	}
	return nil
}

func policyValidateGroupID(id int64) error {
	if id < 0 || id > math.MaxInt32 {
		return fmt.Errorf("kscapi: group ID must be in [0, MaxInt32], got %d", id)
	}
	return nil
}

func policyValidateProfileName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("kscapi: profile name is required")
	}
	if utf8.RuneCountInString(name) > policyMaxProfileNameRunes {
		return fmt.Errorf("kscapi: profile name exceeds %d characters", policyMaxProfileNameRunes)
	}
	return nil
}

func policyBuildSsSectionRef(ref SsContentsSectionRef) (map[string]any, error) {
	if strings.TrimSpace(ref.ID) == "" || strings.TrimSpace(ref.Product) == "" || strings.TrimSpace(ref.Version) == "" || strings.TrimSpace(ref.Section) == "" {
		return nil, errors.New("kscapi: SsContents requires wstrID, wstrProduct, wstrVersion, and wstrSection")
	}
	return map[string]any{
		"wstrID":      ref.ID,
		"wstrProduct": ref.Product,
		"wstrVersion": ref.Version,
		"wstrSection": ref.Section,
	}, nil
}

func policyBuildSsDataMutation(ref SsContentsSectionRef, dataKey string, data map[string]any) (map[string]any, error) {
	req, err := policyBuildSsSectionRef(ref)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("kscapi: SsContents %s cannot be nil", dataKey)
	}
	req[dataKey] = data
	return req, nil
}

func policyUnwrapParamsMap(raw jsontext.Value) (map[string]jsontext.Value, error) {
	if len(raw) == 0 || raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(raw, &m); err != nil || m == nil {
		return nil, ErrMalformedResponse
	}
	if tRaw, ok := m["type"]; ok {
		if vRaw, hasV := m["value"]; hasV && len(m) == 2 {
			var typeTag string
			if json.Unmarshal(tRaw, &typeTag) == nil && typeTag == "params" {
				if vRaw.Kind() != '{' {
					return nil, ErrMalformedResponse
				}
				var inner map[string]jsontext.Value
				if err := json.Unmarshal(vRaw, &inner); err != nil || inner == nil {
					return nil, ErrMalformedResponse
				}
				return inner, nil
			}
		}
	}
	return m, nil
}

func policyOptString(m map[string]jsontext.Value, key string) (string, error) {
	raw, ok := m[key]
	if !ok || len(raw) == 0 || raw.Kind() == 'n' {
		return "", nil
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", ErrMalformedResponse
	}
	return s, nil
}

func policyOptInt64(m map[string]jsontext.Value, key string) (int64, bool, error) {
	raw, ok := m[key]
	if !ok || len(raw) == 0 || raw.Kind() == 'n' {
		return 0, false, nil
	}
	v, has, _, err := DecodePxgInt64(raw)
	if err != nil {
		return 0, false, err
	}
	return v, has, nil
}

func policyOptBool(m map[string]jsontext.Value, key string) (bool, bool, error) {
	raw, ok := m[key]
	if !ok || len(raw) == 0 || raw.Kind() == 'n' {
		return false, false, nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return false, false, ErrMalformedResponse
	}
	return b, true, nil
}

func policyOptTime(m map[string]jsontext.Value, key string) (time.Time, bool, error) {
	raw, ok := m[key]
	if !ok || len(raw) == 0 || raw.Kind() == 'n' {
		return time.Time{}, false, nil
	}
	var str string
	switch raw.Kind() {
	case '"':
		if err := json.Unmarshal(raw, &str); err != nil {
			return time.Time{}, false, ErrMalformedResponse
		}
	case '{':
		var wrapped struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "datetime" {
			return time.Time{}, false, ErrMalformedResponse
		}
		str = wrapped.Value
	default:
		return time.Time{}, false, ErrMalformedResponse
	}
	t, err := time.Parse(time.RFC3339, str)
	if err != nil {
		return time.Time{}, false, ErrMalformedResponse
	}
	return t, true, nil
}

func policyUnwrapPolicyBool(raw jsontext.Value) (bool, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return false, false, nil
	}
	if raw.Kind() == '{' {
		m, err := policyUnwrapParamsMap(raw)
		if err != nil {
			return false, false, err
		}
		return policyOptBool(m, AttrPolicyValue)
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return false, false, ErrMalformedResponse
	}
	return b, true, nil
}

func policyDecodePolicyDataMap(m map[string]jsontext.Value) (PolicyData, error) {
	id, okID, err := policyOptInt64(m, AttrPolicyID)
	if err != nil || !okID || id <= 0 {
		return PolicyData{}, ErrMalformedResponse
	}
	dn, err := policyOptString(m, AttrPolicyDN)
	if err != nil {
		return PolicyData{}, err
	}
	prod, err := policyOptString(m, AttrPolicyProduct)
	if err != nil {
		return PolicyData{}, err
	}
	ver, err := policyOptString(m, AttrPolicyVersion)
	if err != nil {
		return PolicyData{}, err
	}
	groupName, err := policyOptString(m, AttrPolicyGroupName)
	if err != nil {
		return PolicyData{}, err
	}
	vsName, err := policyOptString(m, AttrPolicyVSName)
	if err != nil {
		return PolicyData{}, err
	}
	gid, hasGID, err := policyOptInt64(m, AttrPolicyGroupID)
	if err != nil {
		return PolicyData{}, err
	}
	created, hasCreated, err := policyOptTime(m, AttrPolicyCreated)
	if err != nil {
		return PolicyData{}, err
	}
	modified, hasModified, err := policyOptTime(m, AttrPolicyModified)
	if err != nil {
		return PolicyData{}, err
	}
	active, hasActive, err := policyOptBool(m, AttrPolicyActive)
	if err != nil {
		return PolicyData{}, err
	}
	roaming, hasRoaming, err := policyOptBool(m, AttrPolicyRoaming)
	if err != nil {
		return PolicyData{}, err
	}
	acceptParent, hasAcceptParent, err := policyOptBool(m, AttrPolicyAcceptParent)
	if err != nil {
		return PolicyData{}, err
	}
	forceChildren, hasForceChild, err := policyOptBool(m, AttrPolicyForceChildren)
	if err != nil {
		return PolicyData{}, err
	}
	forced, hasForced, err := policyOptBool(m, AttrPolicyForced)
	if err != nil {
		return PolicyData{}, err
	}
	inherited, hasInherited, err := policyOptBool(m, AttrPolicyInherited)
	if err != nil {
		return PolicyData{}, err
	}
	gsynID, hasGsynID, err := policyOptInt64(m, AttrPolicyGsynID)
	if err != nil {
		return PolicyData{}, err
	}
	profilesNum, hasProfilesNum, err := policyOptInt64(m, AttrPolicyProfilesNum)
	if err != nil {
		return PolicyData{}, err
	}
	hideOnSlaves, hasHideOnSlaves, err := policyOptBool(m, AttrPolicyHideOnSlaves)
	if err != nil {
		return PolicyData{}, err
	}
	return PolicyData{
		ID:              id,
		DisplayName:     dn,
		Product:         prod,
		Version:         ver,
		GroupID:         gid,
		HasGroupID:      hasGID,
		Created:         created,
		HasCreated:      hasCreated,
		Modified:        modified,
		HasModified:     hasModified,
		Active:          active,
		HasActive:       hasActive,
		Roaming:         roaming,
		HasRoaming:      hasRoaming,
		AcceptParent:    acceptParent,
		HasAcceptParent: hasAcceptParent,
		ForceChildren:   forceChildren,
		HasForceChild:   hasForceChild,
		Forced:          forced,
		HasForced:       hasForced,
		Inherited:       inherited,
		HasInherited:    hasInherited,
		GsynID:          gsynID,
		HasGsynID:       hasGsynID,
		GroupName:       groupName,
		VSName:          vsName,
		ProfilesNum:     profilesNum,
		HasProfilesNum:  hasProfilesNum,
		HideOnSlaves:    hideOnSlaves,
		HasHideOnSlaves: hasHideOnSlaves,
		Raw:             m,
	}, nil
}
