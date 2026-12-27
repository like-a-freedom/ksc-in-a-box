package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
)

type PolicyProfileAttrs struct {
	Enabled      bool
	HasEnabled   bool
	Protected    bool
	HasProtected bool
	Expression   jsontext.Value
	Raw          map[string]jsontext.Value
}

// PolicyProfileEntry pairs a profile name with its decoded attributes from EnumProfiles.
type PolicyProfileEntry struct {
	Name  string
	Attrs PolicyProfileAttrs
}

// PolicyRevisionResult holds the top-level nNewRevision returned by
// Policy.RevertPolicyToRevision and PolicyProfiles.DeleteProfile.
type PolicyProfileImportResult struct {
	ProfileName string
	NewRevision int64
}

// SsContentsSectionRef addresses one section inside an opened SsContents handle.
const (
	MethodProfileEnum                 = "/api/v1.0/PolicyProfiles.EnumProfiles"
	MethodProfileGet                  = "/api/v1.0/PolicyProfiles.GetProfile"
	MethodProfileAdd                  = "/api/v1.0/PolicyProfiles.AddProfile"
	MethodProfileUpdate               = "/api/v1.0/PolicyProfiles.UpdateProfile"
	MethodProfileRename               = "/api/v1.0/PolicyProfiles.RenameProfile"
	MethodProfileDelete               = "/api/v1.0/PolicyProfiles.DeleteProfile"
	MethodProfileGetSettings          = "/api/v1.0/PolicyProfiles.GetProfileSettings"
	MethodProfileGetPriorities        = "/api/v1.0/PolicyProfiles.GetPriorities"
	MethodProfilePutPriorities        = "/api/v1.0/PolicyProfiles.PutPriorities"
	MethodProfileGetEffectiveContents = "/api/v1.0/PolicyProfiles.GetEffectivePolicyContents"
	MethodProfileExport               = "/api/v1.0/PolicyProfiles.ExportProfile"
	MethodProfileImport               = "/api/v1.0/PolicyProfiles.ImportProfile"
	AttrProfileEnabled                = "KLSSPOL_PRF_ENABLED"
	AttrProfileProtected              = "KLSSPOL_PRF_PROTECTED"
	AttrProfileExpression             = "EXPRESSION"
)

// --- PolicyProfiles builders ---

// BuildProfileEnumRequest builds the payload for PolicyProfiles.EnumProfiles.
// Note: see BuildPolicyGetContentsRequest caveat regarding live nRevision=0 rejection.
func BuildProfileEnumRequest(policyID, revision int64) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if revision < 0 || revision > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: profile nRevision must be in [0, MaxInt32], got %d", revision)
	}
	return map[string]any{
		"nPolicy":   policyID,
		"nRevision": revision,
	}, nil
}

// BuildProfileGetRequest builds the payload for PolicyProfiles.GetProfile.
func BuildProfileGetRequest(policyID, revision int64, name string) (map[string]any, error) {
	req, err := BuildProfileEnumRequest(policyID, revision)
	if err != nil {
		return nil, err
	}
	if err := policyValidateProfileName(name); err != nil {
		return nil, err
	}
	req["szwName"] = name
	return req, nil
}

// BuildProfileAddRequest builds the payload for PolicyProfiles.AddProfile.
func BuildProfileAddRequest(policyID int64, name string, attrs map[string]any, lifeTimeMs int64, useApplyAsync bool) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if err := policyValidateProfileName(name); err != nil {
		return nil, err
	}
	if len(attrs) == 0 {
		return nil, errors.New("kscapi: PolicyProfiles.AddProfile pAttrs is required")
	}
	if _, ok := attrs[AttrProfileExpression]; !ok {
		return nil, fmt.Errorf("kscapi: PolicyProfiles.AddProfile requires %s in pAttrs", AttrProfileExpression)
	}
	if lifeTimeMs < 0 || lifeTimeMs > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: nLifeTime must be in [0, MaxInt32], got %d", lifeTimeMs)
	}
	return map[string]any{
		"nPolicy":        policyID,
		"szwName":        name,
		"pAttrs":         attrs,
		"nLifeTime":      lifeTimeMs,
		"bUseApplyAsync": useApplyAsync,
	}, nil
}

// BuildProfileUpdateRequest builds the payload for PolicyProfiles.UpdateProfile.
func BuildProfileUpdateRequest(policyID int64, name string, attrsToUpdate map[string]any) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if err := policyValidateProfileName(name); err != nil {
		return nil, err
	}
	if len(attrsToUpdate) == 0 {
		return nil, errors.New("kscapi: PolicyProfiles.UpdateProfile requires at least one attribute")
	}
	return map[string]any{
		"nPolicy":        policyID,
		"szwName":        name,
		"pAttrsToUpdate": attrsToUpdate,
	}, nil
}

// BuildProfileRenameRequest builds the payload for PolicyProfiles.RenameProfile.
func BuildProfileRenameRequest(policyID int64, existingName, newName string) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(existingName) == "" {
		return nil, errors.New("kscapi: profile szwExistingName is required")
	}
	if err := policyValidateProfileName(newName); err != nil {
		return nil, err
	}
	return map[string]any{
		"nPolicy":         policyID,
		"szwExistingName": existingName,
		"szwNewName":      newName,
	}, nil
}

// BuildProfileDeleteRequest builds the payload for PolicyProfiles.DeleteProfile.
func BuildProfileDeleteRequest(policyID int64, name string) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if err := policyValidateProfileName(name); err != nil {
		return nil, err
	}
	return map[string]any{
		"nPolicy": policyID,
		"szwName": name,
	}, nil
}

// BuildProfileGetSettingsRequest builds the payload for PolicyProfiles.GetProfileSettings.
func BuildProfileGetSettingsRequest(policyID, revision int64, name string, lifeTimeMs int64, useApplyAsync bool) (map[string]any, error) {
	req, err := BuildProfileGetRequest(policyID, revision, name)
	if err != nil {
		return nil, err
	}
	if lifeTimeMs < 0 || lifeTimeMs > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: nLifeTime must be in [0, MaxInt32], got %d", lifeTimeMs)
	}
	req["nLifeTime"] = lifeTimeMs
	req["bUseApplyAsync"] = useApplyAsync
	return req, nil
}

// BuildProfileGetPrioritiesRequest builds the payload for PolicyProfiles.GetPriorities.
func BuildProfileGetPrioritiesRequest(policyID, revision int64) (map[string]any, error) {
	return BuildProfileEnumRequest(policyID, revision)
}

// BuildProfilePutPrioritiesRequest builds the payload for PolicyProfiles.PutPriorities.
func BuildProfilePutPrioritiesRequest(policyID int64, names []string) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(names))
	out := make([]string, 0, len(names))
	for i, name := range names {
		if err := policyValidateProfileName(name); err != nil {
			return nil, fmt.Errorf("kscapi: pArrayOfNames[%d]: %w", i, err)
		}
		if _, dup := seen[name]; dup {
			return nil, fmt.Errorf("kscapi: duplicate profile name %q in pArrayOfNames", name)
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	return map[string]any{
		"nPolicy":       policyID,
		"pArrayOfNames": out,
	}, nil
}

// BuildProfileGetEffectiveContentsRequest builds the payload for PolicyProfiles.GetEffectivePolicyContents.
func BuildProfileGetEffectiveContentsRequest(policyID int64, hostID string, lifeTimeMs int64) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(hostID) == "" {
		return nil, errors.New("kscapi: szwHostId is required")
	}
	if lifeTimeMs < 0 || lifeTimeMs > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: nLifeTime must be in [0, MaxInt32], got %d", lifeTimeMs)
	}
	return map[string]any{
		"nPolicy":   policyID,
		"szwHostId": hostID,
		"nLifeTime": lifeTimeMs,
	}, nil
}

// BuildProfileExportRequest builds the payload for PolicyProfiles.ExportProfile (note key lPolicy).
func BuildProfileExportRequest(policyID int64, name string) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if err := policyValidateProfileName(name); err != nil {
		return nil, err
	}
	return map[string]any{
		"lPolicy": policyID,
		"szwName": name,
	}, nil
}

// BuildProfileImportRequest builds the payload for PolicyProfiles.ImportProfile (note key lPolicy).
func BuildProfileImportRequest(policyID int64, data []byte) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("kscapi: PolicyProfiles.ImportProfile data cannot be empty")
	}
	return map[string]any{
		"lPolicy": policyID,
		"pData": map[string]any{
			"type":  "binary",
			"value": base64.StdEncoding.EncodeToString(data),
		},
	}, nil
}

// DecodeProfileImportResponse decodes the raw mixed envelope
// {"PxgRetVal": "<profileName>", "nNewRevision": <int>} returned by PolicyProfiles.ImportProfile.
func DecodeProfileImportResponse(body []byte) (PolicyProfileImportResult, error) {
	var wire *struct {
		Error       jsontext.Value `json:"PxgError"`
		RetVal      jsontext.Value `json:"PxgRetVal"`
		NewRevision jsontext.Value `json:"nNewRevision"`
	}
	if err := json.Unmarshal(body, &wire); err != nil || wire == nil || len(wire.Error) != 0 {
		return PolicyProfileImportResult{}, ErrMalformedResponse
	}
	name, err := DecodePolicyStringResult(wire.RetVal)
	if err != nil {
		return PolicyProfileImportResult{}, err
	}
	rev, ok, _, err := DecodePxgInt64(wire.NewRevision)
	if err != nil || !ok || rev < 0 {
		return PolicyProfileImportResult{}, ErrMalformedResponse
	}
	return PolicyProfileImportResult{ProfileName: name, NewRevision: rev}, nil
}

// DecodeProfileAttrs decodes policy-format profile metadata from PolicyProfiles.GetProfile
// or one entry of PolicyProfiles.EnumProfiles.
func DecodeProfileAttrs(raw jsontext.Value) (PolicyProfileAttrs, error) {
	m, err := policyUnwrapParamsMap(raw)
	if err != nil {
		return PolicyProfileAttrs{}, err
	}
	out := PolicyProfileAttrs{Raw: m}
	if v, ok := m[AttrProfileEnabled]; ok {
		b, has, err := policyUnwrapPolicyBool(v)
		if err != nil {
			return PolicyProfileAttrs{}, err
		}
		out.Enabled = b
		out.HasEnabled = has
	}
	if v, ok := m[AttrProfileProtected]; ok {
		b, has, err := policyUnwrapPolicyBool(v)
		if err != nil {
			return PolicyProfileAttrs{}, err
		}
		out.Protected = b
		out.HasProtected = has
	}
	if v, ok := m[AttrProfileExpression]; ok {
		out.Expression = v
	}
	return out, nil
}

// DecodeProfileEnum decodes the PxgRetVal map returned by PolicyProfiles.EnumProfiles.
func DecodeProfileEnum(raw jsontext.Value) ([]PolicyProfileEntry, error) {
	m, err := policyUnwrapParamsMap(raw)
	if err != nil {
		return nil, err
	}
	out := make([]PolicyProfileEntry, 0, len(m))
	for name, val := range m {
		attrs, err := DecodeProfileAttrs(val)
		if err != nil {
			return nil, err
		}
		out = append(out, PolicyProfileEntry{Name: name, Attrs: attrs})
	}
	return out, nil
}
