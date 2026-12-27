package kscapi

import (
	"encoding/base64"
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
)

type OutbreakPolicy struct {
	PolicyID int64
	Mask     int64
}

// PolicyData represents policy metadata returned by Policy.GetPolicyData,
// Policy.GetPoliciesForGroup, and Policy.GetEffectivePoliciesForGroup.
type PolicyData struct {
	ID              int64
	DisplayName     string
	Product         string
	Version         string
	GroupID         int64
	HasGroupID      bool
	Created         time.Time
	HasCreated      bool
	Modified        time.Time
	HasModified     bool
	Active          bool
	HasActive       bool
	Roaming         bool
	HasRoaming      bool
	AcceptParent    bool
	HasAcceptParent bool
	ForceChildren   bool
	HasForceChild   bool
	Forced          bool
	HasForced       bool
	Inherited       bool
	HasInherited    bool
	GsynID          int64
	HasGsynID       bool
	GroupName       string
	VSName          string
	ProfilesNum     int64
	HasProfilesNum  bool
	HideOnSlaves    bool
	HasHideOnSlaves bool
	Raw             map[string]jsontext.Value
}

// PolicyCreateInput specifies attributes for Policy.AddPolicy.
type PolicyCreateInput struct {
	DisplayName   string
	Product       string
	Version       string
	GroupID       int64
	Active        *bool
	Roaming       *bool
	AcceptParent  *bool
	ForceChildren *bool
	HideOnSlaves  *bool
}

// PolicyUpdateInput specifies attributes to update via Policy.UpdatePolicyData.
type PolicyUpdateInput struct {
	DisplayName   *string
	Active        *bool
	Roaming       *bool
	AcceptParent  *bool
	ForceChildren *bool
	HideOnSlaves  *bool
}

// PolicyCopyOptions specifies optional attributes for Policy.CopyOrMovePolicy.
type PolicyCopyOptions struct {
	DisplayName *string
	Active      *bool
}

// PolicyProfileAttrs represents policy-format profile metadata
// (KLSSPOL_PRF_ENABLED, KLSSPOL_PRF_PROTECTED, EXPRESSION).
type PolicyRevisionResult struct {
	NewRevision int64
}

// PolicyProfileImportResult holds both PxgRetVal (profile name) and top-level
// nNewRevision returned by PolicyProfiles.ImportProfile.
const (
	MethodPolicyAdd                  = "/api/v1.0/Policy.AddPolicy"
	MethodPolicyUpdateData           = "/api/v1.0/Policy.UpdatePolicyData"
	MethodPolicyDelete               = "/api/v1.0/Policy.DeletePolicy"
	MethodPolicyCopyOrMove           = "/api/v1.0/Policy.CopyOrMovePolicy"
	MethodPolicyMakeActive           = "/api/v1.0/Policy.MakePolicyActive"
	MethodPolicyMakeRoaming          = "/api/v1.0/Policy.MakePolicyRoaming"
	MethodPolicySetOutbreak          = "/api/v1.0/Policy.SetOutbreakPolicies"
	MethodPolicyGetOutbreak          = "/api/v1.0/Policy.GetOutbreakPolicies"
	MethodPolicyGetContents          = "/api/v1.0/Policy.GetPolicyContents"
	MethodPolicyRevertToRevision     = "/api/v1.0/Policy.RevertPolicyToRevision"
	MethodPolicyGetForGroup          = "/api/v1.0/Policy.GetPoliciesForGroup"
	MethodPolicyGetEffectiveForGroup = "/api/v1.0/Policy.GetEffectivePoliciesForGroup"
	MethodPolicyGetData              = "/api/v1.0/Policy.GetPolicyData"
	MethodPolicyExport               = "/api/v1.0/Policy.ExportPolicy"
	MethodPolicyImport               = "/api/v1.0/Policy.ImportPolicy"
	MethodPolicyExport2              = "/api/v1.0/Policy.ExportPolicy2"
	MethodPolicyImport2              = "/api/v1.0/Policy.ImportPolicy2"
	MethodPolicyInitFileUpload       = "/api/v1.0/Policy.InitFileUpload"
	AttrPolicyID                     = "KLPOL_ID"
	AttrPolicyDN                     = "KLPOL_DN"
	AttrPolicyProduct                = "KLPOL_PRODUCT"
	AttrPolicyVersion                = "KLPOL_VERSION"
	AttrPolicyCreated                = "KLPOL_CREATED"
	AttrPolicyModified               = "KLPOL_MODIFIED"
	AttrPolicyGroupID                = "KLPOL_GROUP_ID"
	AttrPolicyActive                 = "KLPOL_ACTIVE"
	AttrPolicyRoaming                = "KLPOL_ROAMING"
	AttrPolicyAcceptParent           = "KLPOL_ACCEPT_PARENT"
	AttrPolicyForceChildren          = "KLPOL_FORCE_DISTRIB2CHILDREN"
	AttrPolicyForced                 = "KLPOL_FORCED"
	AttrPolicyInherited              = "KLPOL_INHERITED"
	AttrPolicyGsynID                 = "KLPOL_GSYN_ID"
	AttrPolicyGroupName              = "KLPOL_GROUP_NAME"
	AttrPolicyVSName                 = "KLPOL_VS_NAME"
	AttrPolicyProfilesNum            = "KLPOL_PROFILES_NUM"
	AttrPolicyHideOnSlaves           = "KLPOL_HIDE_ON_SLAVES"
	AttrPolicyOutbreakList           = "KLPOL_POL_OUTBREAK"
	AttrPolicyOutbreakMask           = "KLPOL_OUTBREAK_MASK"
	AttrPolicyValue                  = "KLPRSS_Val"
	AttrPolicyMandatory              = "KLPRSS_Mnd"
	AttrPolicyValueLock              = "KLPRSS_ValLck"
	AttrPolicyValueLockPolicy        = "KLPRSS_ValLckPolicy"
	AttrPolicyValueLockGroup         = "KLPRSS_ValLckGroup"
	OutbreakMaskFileSystem           = 1
	OutbreakMaskEmail                = 2
	OutbreakMaskPerimeter            = 4
)

// --- Policy builders ---

// BuildPolicyAddRequest builds the payload for Policy.AddPolicy.
func BuildPolicyAddRequest(in PolicyCreateInput) (map[string]any, error) {
	if strings.TrimSpace(in.DisplayName) == "" {
		return nil, errors.New("kscapi: policy DisplayName is required")
	}
	if strings.TrimSpace(in.Product) == "" {
		return nil, errors.New("kscapi: policy Product is required")
	}
	if strings.TrimSpace(in.Version) == "" {
		return nil, errors.New("kscapi: policy Version is required")
	}
	if err := policyValidateGroupID(in.GroupID); err != nil {
		return nil, err
	}
	data := map[string]any{
		AttrPolicyDN:      in.DisplayName,
		AttrPolicyProduct: in.Product,
		AttrPolicyVersion: in.Version,
		AttrPolicyGroupID: in.GroupID,
	}
	if in.Active != nil {
		data[AttrPolicyActive] = *in.Active
	}
	if in.Roaming != nil {
		data[AttrPolicyRoaming] = *in.Roaming
	}
	if in.AcceptParent != nil {
		data[AttrPolicyAcceptParent] = *in.AcceptParent
	}
	if in.ForceChildren != nil {
		data[AttrPolicyForceChildren] = *in.ForceChildren
	}
	if in.HideOnSlaves != nil {
		data[AttrPolicyHideOnSlaves] = *in.HideOnSlaves
	}
	return map[string]any{"pPolicyData": data}, nil
}

// BuildPolicyUpdateDataRequest builds the payload for Policy.UpdatePolicyData.
func BuildPolicyUpdateDataRequest(policyID int64, in PolicyUpdateInput) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	data := map[string]any{}
	if in.DisplayName != nil {
		if strings.TrimSpace(*in.DisplayName) == "" {
			return nil, errors.New("kscapi: policy DisplayName cannot be empty")
		}
		data[AttrPolicyDN] = *in.DisplayName
	}
	if in.Active != nil {
		data[AttrPolicyActive] = *in.Active
	}
	if in.Roaming != nil {
		data[AttrPolicyRoaming] = *in.Roaming
	}
	if in.AcceptParent != nil {
		data[AttrPolicyAcceptParent] = *in.AcceptParent
	}
	if in.ForceChildren != nil {
		data[AttrPolicyForceChildren] = *in.ForceChildren
	}
	if in.HideOnSlaves != nil {
		data[AttrPolicyHideOnSlaves] = *in.HideOnSlaves
	}
	if len(data) == 0 {
		return nil, errors.New("kscapi: Policy.UpdatePolicyData requires at least one attribute")
	}
	return map[string]any{
		"nPolicy":     policyID,
		"pPolicyData": data,
	}, nil
}

// BuildPolicyDeleteRequest builds the payload for Policy.DeletePolicy.
func BuildPolicyDeleteRequest(policyID int64) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{"nPolicy": policyID}, nil
}

// BuildPolicyCopyOrMoveRequest builds the payload for Policy.CopyOrMovePolicy.
func BuildPolicyCopyOrMoveRequest(policyID, newGroupID int64, deleteOrigin bool, opts PolicyCopyOptions) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if err := policyValidateGroupID(newGroupID); err != nil {
		return nil, err
	}
	extra := map[string]any{}
	if opts.DisplayName != nil {
		if strings.TrimSpace(*opts.DisplayName) == "" {
			return nil, errors.New("kscapi: CopyOrMovePolicy DisplayName cannot be empty")
		}
		extra[AttrPolicyDN] = *opts.DisplayName
	}
	if opts.Active != nil {
		extra[AttrPolicyActive] = *opts.Active
	}
	return map[string]any{
		"nPolicy":       policyID,
		"nNewGroupId":   newGroupID,
		"bDeleteOrigin": deleteOrigin,
		"pExtraData":    extra,
	}, nil
}

// BuildPolicyMakeActiveRequest builds the payload for Policy.MakePolicyActive.
func BuildPolicyMakeActiveRequest(policyID int64, active bool) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{
		"nPolicy": policyID,
		"bActive": active,
	}, nil
}

// BuildPolicyMakeRoamingRequest builds the payload for Policy.MakePolicyRoaming.
func BuildPolicyMakeRoamingRequest(policyID int64) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{"nPolicy": policyID}, nil
}

// BuildPolicySetOutbreakRequest builds the payload for Policy.SetOutbreakPolicies.
func BuildPolicySetOutbreakRequest(entries []OutbreakPolicy) (map[string]any, error) {
	arr := make([]map[string]any, 0, len(entries))
	for i, e := range entries {
		if err := policyValidatePolicyID(e.PolicyID); err != nil {
			return nil, fmt.Errorf("kscapi: outbreak[%d]: %w", i, err)
		}
		if e.Mask < 0 || e.Mask > math.MaxInt32 {
			return nil, fmt.Errorf("kscapi: outbreak[%d] mask out of range: %d", i, e.Mask)
		}
		arr = append(arr, map[string]any{
			"type": "params",
			"value": map[string]any{
				AttrPolicyID:           e.PolicyID,
				AttrPolicyOutbreakMask: e.Mask,
			},
		})
	}
	return map[string]any{
		"pData": map[string]any{
			AttrPolicyOutbreakList: arr,
		},
	}, nil
}

// BuildPolicyGetOutbreakRequest builds the empty payload for Policy.GetOutbreakPolicies.
func BuildPolicyGetOutbreakRequest() map[string]any {
	return map[string]any{}
}

// BuildPolicyGetContentsRequest builds the payload for Policy.GetPolicyContents.
// Note: KSC docs state revisionID=0 means current policy, but live KSC Linux
// 17.0.0.3992 returned KLSTD 1187 (Bad parameter "nRevision") for revisionID=0.
// Callers may pass 0 only if probing a server that supports it; negative values are rejected.
func BuildPolicyGetContentsRequest(policyID, revisionID, lifeTimeMs int64, useApplyAsync bool) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if revisionID < 0 || revisionID > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: policy nRevisionId must be in [0, MaxInt32], got %d", revisionID)
	}
	if lifeTimeMs < 0 || lifeTimeMs > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: nLifeTime must be in [0, MaxInt32], got %d", lifeTimeMs)
	}
	return map[string]any{
		"nPolicy":        policyID,
		"nRevisionId":    revisionID,
		"nLifeTime":      lifeTimeMs,
		"bUseApplyAsync": useApplyAsync,
	}, nil
}

// BuildPolicyRevertToRevisionRequest builds the payload for Policy.RevertPolicyToRevision.
func BuildPolicyRevertToRevisionRequest(policyID, revisionID int64) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if revisionID < 1 || revisionID > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: policy nRevisionId must be in [1, MaxInt32], got %d", revisionID)
	}
	return map[string]any{
		"nPolicy":     policyID,
		"nRevisionId": revisionID,
	}, nil
}

// BuildPolicyGetForGroupRequest builds the payload for Policy.GetPoliciesForGroup.
func BuildPolicyGetForGroupRequest(groupID int64) (map[string]any, error) {
	if err := policyValidateGroupID(groupID); err != nil {
		return nil, err
	}
	return map[string]any{"nGroupId": groupID}, nil
}

// BuildPolicyGetEffectiveForGroupRequest builds the payload for Policy.GetEffectivePoliciesForGroup.
func BuildPolicyGetEffectiveForGroupRequest(groupID int64) (map[string]any, error) {
	if err := policyValidateGroupID(groupID); err != nil {
		return nil, err
	}
	return map[string]any{"nGroupId": groupID}, nil
}

// BuildPolicyGetDataRequest builds the payload for Policy.GetPolicyData.
func BuildPolicyGetDataRequest(policyID int64) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{"nPolicy": policyID}, nil
}

// BuildPolicyExportRequest builds the payload for Policy.ExportPolicy (note key lPolicy).
func BuildPolicyExportRequest(policyID int64) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{"lPolicy": policyID}, nil
}

// BuildPolicyImportRequest builds the payload for Policy.ImportPolicy (note keys lGroup, pData).
func BuildPolicyImportRequest(groupID int64, data []byte) (map[string]any, error) {
	if err := policyValidateGroupID(groupID); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, errors.New("kscapi: Policy.ImportPolicy data cannot be empty")
	}
	return map[string]any{
		"lGroup": groupID,
		"pData": map[string]any{
			"type":  "binary",
			"value": base64.StdEncoding.EncodeToString(data),
		},
	}, nil
}

// BuildPolicyExport2Request builds the payload for Policy.ExportPolicy2 (note key lPolicy).
func BuildPolicyExport2Request(policyID int64) (map[string]any, error) {
	if err := policyValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{"lPolicy": policyID}, nil
}

// BuildPolicyImport2Request builds the payload for Policy.ImportPolicy2.
func BuildPolicyImport2Request(fileURL string, groupID int64, importAsInactive bool) (map[string]any, error) {
	if strings.TrimSpace(fileURL) == "" {
		return nil, errors.New("kscapi: Policy.ImportPolicy2 wstrFileUrl is required")
	}
	if err := policyValidateGroupID(groupID); err != nil {
		return nil, err
	}
	return map[string]any{
		"wstrFileUrl":       fileURL,
		"nGroupId":          groupID,
		"bImportAsInactive": importAsInactive,
	}, nil
}

// BuildPolicyInitFileUploadRequest builds the empty payload for Policy.InitFileUpload.
func BuildPolicyInitFileUploadRequest() map[string]any {
	return map[string]any{}
}

// DecodePolicyIDResult decodes an integer policy ID from PxgRetVal.
func DecodePolicyIDResult(raw jsontext.Value) (int64, error) {
	v, ok, _, err := DecodePxgInt64(raw)
	if err != nil || !ok || v <= 0 {
		return 0, ErrMalformedResponse
	}
	return v, nil
}

// DecodePolicyBoolResult decodes a boolean from PxgRetVal (MakePolicyActive/MakePolicyRoaming).
func DecodePolicyBoolResult(raw jsontext.Value) (bool, error) {
	var b bool
	if len(raw) == 0 || raw.Kind() == 'n' || json.Unmarshal(raw, &b) != nil {
		return false, ErrMalformedResponse
	}
	return b, nil
}

// DecodePolicyStringResult decodes a non-empty string handle or URL from PxgRetVal.
func DecodePolicyStringResult(raw jsontext.Value) (string, error) {
	s, ok, _, err := decodeAttribute[string](raw)
	if err != nil || !ok || s == "" {
		return "", ErrMalformedResponse
	}
	return s, nil
}

// DecodePolicyData decodes one KSC policy params object from PxgRetVal.
func DecodePolicyData(raw jsontext.Value) (PolicyData, error) {
	m, err := policyUnwrapParamsMap(raw)
	if err != nil {
		return PolicyData{}, err
	}
	return policyDecodePolicyDataMap(m)
}

// DecodePolicyList decodes PxgRetVal array of policy objects (GetPoliciesForGroup / GetEffectivePoliciesForGroup).
func DecodePolicyList(raw jsontext.Value) ([]PolicyData, error) {
	if len(raw) == 0 || raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var items []jsontext.Value
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]PolicyData, 0, len(items))
	for _, item := range items {
		pd, err := DecodePolicyData(item)
		if err != nil {
			return nil, err
		}
		out = append(out, pd)
	}
	return out, nil
}

// DecodeOutbreakPolicies decodes PxgRetVal from Policy.GetOutbreakPolicies.
func DecodeOutbreakPolicies(raw jsontext.Value) ([]OutbreakPolicy, error) {
	m, err := policyUnwrapParamsMap(raw)
	if err != nil {
		return nil, err
	}
	arrRaw, ok := m[AttrPolicyOutbreakList]
	if !ok || len(arrRaw) == 0 || arrRaw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var items []jsontext.Value
	if err := json.Unmarshal(arrRaw, &items); err != nil {
		return nil, ErrMalformedResponse
	}
	out := make([]OutbreakPolicy, 0, len(items))
	for _, item := range items {
		em, err := policyUnwrapParamsMap(item)
		if err != nil {
			return nil, err
		}
		id, okID, err := policyOptInt64(em, AttrPolicyID)
		if err != nil || !okID || id <= 0 {
			return nil, ErrMalformedResponse
		}
		mask, okMask, err := policyOptInt64(em, AttrPolicyOutbreakMask)
		if err != nil || !okMask || mask < 0 {
			return nil, ErrMalformedResponse
		}
		out = append(out, OutbreakPolicy{PolicyID: id, Mask: mask})
	}
	return out, nil
}

// DecodePolicyBinaryBlob decodes a KSC binary PxgRetVal (either bare base64 string
// or {"type":"binary","value":"<base64>"}).
func DecodePolicyBinaryBlob(raw jsontext.Value) ([]byte, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, ErrMalformedResponse
	}
	var encoded string
	switch raw.Kind() {
	case '"':
		if err := json.Unmarshal(raw, &encoded); err != nil {
			return nil, ErrMalformedResponse
		}
	case '{':
		var wrapped struct {
			Type  string `json:"type"`
			Value string `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "binary" {
			return nil, ErrMalformedResponse
		}
		encoded = wrapped.Value
	default:
		return nil, ErrMalformedResponse
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, ErrMalformedResponse
	}
	return decoded, nil
}

// DecodePolicyNewRevisionResponse decodes the raw non-PxgRetVal {"nNewRevision": <int>}
// envelope returned by Policy.RevertPolicyToRevision and PolicyProfiles.DeleteProfile.
func DecodePolicyNewRevisionResponse(body []byte) (PolicyRevisionResult, error) {
	var wire *struct {
		Error       jsontext.Value `json:"PxgError"`
		NewRevision jsontext.Value `json:"nNewRevision"`
	}
	if err := json.Unmarshal(body, &wire); err != nil || wire == nil || len(wire.Error) != 0 {
		return PolicyRevisionResult{}, ErrMalformedResponse
	}
	rev, ok, _, err := DecodePxgInt64(wire.NewRevision)
	if err != nil || !ok || rev < 0 {
		return PolicyRevisionResult{}, ErrMalformedResponse
	}
	return PolicyRevisionResult{NewRevision: rev}, nil
}

// DecodeStringListResult decodes a string array PxgRetVal
// (PolicyProfiles.GetPriorities, SsContents.SS_GetNames, SrvSsRevision.SsRevision_GetNames).
func DecodeStringListResult(raw jsontext.Value) ([]string, error) {
	if len(raw) == 0 || raw.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var out []string
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

// DecodeSectionParamsResult decodes a params map PxgRetVal
// (SsContents.Ss_Read, SrvSsRevision.SsRevision_ReadSection).
func DecodeSectionParamsResult(raw jsontext.Value) (map[string]jsontext.Value, error) {
	return policyUnwrapParamsMap(raw)
}

// DecodeApplyAsyncRevision extracts KLEXTAUD_OBJ_REVISION from CheckActionState pStateData.
// present=false means Ss_ApplyAsync succeeded with no persisted changes.
func DecodeApplyAsyncRevision(stateData jsontext.Value) (revision int64, present bool, err error) {
	if len(stateData) == 0 || stateData.Kind() == 'n' {
		return 0, false, nil
	}
	m, err := policyUnwrapParamsMap(stateData)
	if err != nil {
		return 0, false, err
	}
	v, ok := m[AttrObjRevision]
	if !ok || len(v) == 0 || v.Kind() == 'n' {
		return 0, false, nil
	}
	rev, has, _, err := DecodePxgInt64(v)
	if err != nil || !has {
		return 0, false, ErrMalformedResponse
	}
	return rev, true, nil
}
