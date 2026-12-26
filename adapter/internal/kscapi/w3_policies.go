package kscapi

import (
	"encoding/base64"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"
)

// KSC OpenAPI v1.0 method paths for W3 Policies and Settings:
// ExtAud (3), Policy (18), PolicyProfiles (12), SrvSsRevision (4), and the
// 5 SsContents methods not already declared in constants.go (which defines
// MethodSsRead, MethodSsUpdate, MethodSsReplace, MethodSsDelete, MethodSsApply,
// MethodSsApplyAsync, and MethodSsRelease).
const (
	MethodExtAudGetRevision        = "/api/v1.0/ExtAud.GetRevision"
	MethodExtAudUpdateRevisionDesc = "/api/v1.0/ExtAud.UpdateRevisionDesc"
	MethodExtAudFinalDelete        = "/api/v1.0/ExtAud.FinalDelete"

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

	MethodSrvSsRevisionOpen        = "/api/v1.0/SrvSsRevision.SsRevision_Open"
	MethodSrvSsRevisionClose       = "/api/v1.0/SrvSsRevision.SsRevision_Close"
	MethodSrvSsRevisionGetNames    = "/api/v1.0/SrvSsRevision.SsRevision_GetNames"
	MethodSrvSsRevisionReadSection = "/api/v1.0/SrvSsRevision.SsRevision_ReadSection"

	// Note: KSC uses uppercase "SS_" for SS_GetNames and mixed-case "Ss_" for the other 11 methods.
	MethodSsGetNames      = "/api/v1.0/SsContents.SS_GetNames"
	MethodSsAdd           = "/api/v1.0/SsContents.Ss_Add"
	MethodSsClear         = "/api/v1.0/SsContents.Ss_Clear"
	MethodSsCreateSection = "/api/v1.0/SsContents.Ss_CreateSection"
	MethodSsDeleteSection = "/api/v1.0/SsContents.Ss_DeleteSection"
)

// Policy, PolicyProfiles, and settings-storage attribute keys from the KSC 17 Open API.
const (
	AttrPolicyID              = "KLPOL_ID"
	AttrPolicyDN              = "KLPOL_DN"
	AttrPolicyProduct         = "KLPOL_PRODUCT"
	AttrPolicyVersion         = "KLPOL_VERSION"
	AttrPolicyCreated         = "KLPOL_CREATED"
	AttrPolicyModified        = "KLPOL_MODIFIED"
	AttrPolicyGroupID         = "KLPOL_GROUP_ID"
	AttrPolicyActive          = "KLPOL_ACTIVE"
	AttrPolicyRoaming         = "KLPOL_ROAMING"
	AttrPolicyAcceptParent    = "KLPOL_ACCEPT_PARENT"
	AttrPolicyForceChildren   = "KLPOL_FORCE_DISTRIB2CHILDREN"
	AttrPolicyForced          = "KLPOL_FORCED"
	AttrPolicyInherited       = "KLPOL_INHERITED"
	AttrPolicyGsynID          = "KLPOL_GSYN_ID"
	AttrPolicyGroupName       = "KLPOL_GROUP_NAME"
	AttrPolicyVSName          = "KLPOL_VS_NAME"
	AttrPolicyProfilesNum     = "KLPOL_PROFILES_NUM"
	AttrPolicyHideOnSlaves    = "KLPOL_HIDE_ON_SLAVES"
	AttrPolicyOutbreakList    = "KLPOL_POL_OUTBREAK"
	AttrPolicyOutbreakMask    = "KLPOL_OUTBREAK_MASK"
	AttrProfileEnabled        = "KLSSPOL_PRF_ENABLED"
	AttrProfileProtected      = "KLSSPOL_PRF_PROTECTED"
	AttrProfileExpression     = "EXPRESSION"
	AttrPolicyValue           = "KLPRSS_Val"
	AttrPolicyMandatory       = "KLPRSS_Mnd"
	AttrPolicyValueLock       = "KLPRSS_ValLck"
	AttrPolicyValueLockPolicy = "KLPRSS_ValLckPolicy"
	AttrPolicyValueLockGroup  = "KLPRSS_ValLckGroup"

	// Outbreak bitmask flags per KSC 17 policy outbreak attributes (a00123.html).
	OutbreakMaskFileSystem = 1
	OutbreakMaskEmail      = 2
	OutbreakMaskPerimeter  = 4

	// Only "SS_SETTINGS" is documented as valid for SrvSsRevision.SsRevision_Open.
	SrvSsTypeSettings = "SS_SETTINGS"

	w3MaxFinalDeleteObjects = 100
	w3MaxProfileNameRunes   = 100
)

// ExtAudObjectType identifies an object type in ExtAudit (a00489.html).
type ExtAudObjectType int

const (
	ExtAudObjectNone          ExtAudObjectType = 0
	ExtAudObjectPolicy        ExtAudObjectType = 1
	ExtAudObjectTask          ExtAudObjectType = 2
	ExtAudObjectPackage       ExtAudObjectType = 3
	ExtAudObjectServer        ExtAudObjectType = 4
	ExtAudObjectVirtualServer ExtAudObjectType = 5
	ExtAudObjectUser          ExtAudObjectType = 6
	ExtAudObjectSecurityGroup ExtAudObjectType = 7
	ExtAudObjectAdminGroup    ExtAudObjectType = 8
)

// Valid reports whether t is a documented non-zero ExtAudit object type (1..8).
func (t ExtAudObjectType) Valid() bool {
	return t >= ExtAudObjectPolicy && t <= ExtAudObjectAdminGroup
}

// ExtAudObjectRef identifies one deleted object for ExtAud.FinalDelete.
type ExtAudObjectRef struct {
	ObjectID   int64
	ObjectType ExtAudObjectType
}

// ExtAudRevision represents the raw pObjParams snapshot returned by ExtAud.GetRevision.
// Raw keys are preserved verbatim (including vendor quirks such as "KLGRP_HlfInherited ").
type ExtAudRevision struct {
	Params map[string]jsontext.Value
}

// OutbreakPolicy represents one KLPOL_POL_OUTBREAK entry.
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
type PolicyRevisionResult struct {
	NewRevision int64
}

// PolicyProfileImportResult holds both PxgRetVal (profile name) and top-level
// nNewRevision returned by PolicyProfiles.ImportProfile.
type PolicyProfileImportResult struct {
	ProfileName string
	NewRevision int64
}

// SsContentsSectionRef addresses one section inside an opened SsContents handle.
type SsContentsSectionRef struct {
	ID      string
	Product string
	Version string
	Section string
}

// SrvSsRevisionSectionRef addresses one section inside an opened SrvSsRevision handle.
type SrvSsRevisionSectionRef struct {
	ID      string
	Product string
	Version string
	Section string
}

// w3PolicyMethodPolicies returns the transport allowlist entries for all 49 W3
// Policies and Settings methods (ExtAud 3, Policy 18, PolicyProfiles 12,
// SrvSsRevision 4, SsContents 12).
//
// Handle-scoped reads (Ss_Read, SS_GetNames, SsRevision_GetNames,
// SsRevision_ReadSection) are marked replayUnsafe so session-expiry recovery
// never replays against a stale or cross-session handle.
func w3PolicyMethodPolicies() map[string]methodPolicy {
	return map[string]methodPolicy{
		// ExtAud (3)
		MethodExtAudGetRevision:        {rawDecode: true},
		MethodExtAudUpdateRevisionDesc: {replayUnsafe: true, ackOnly: true},
		MethodExtAudFinalDelete:        {replayUnsafe: true, ackOnly: true},

		// Policy (18)
		MethodPolicyAdd:                  {replayUnsafe: true},
		MethodPolicyUpdateData:           {replayUnsafe: true, ackOnly: true},
		MethodPolicyDelete:               {replayUnsafe: true, ackOnly: true},
		MethodPolicyCopyOrMove:           {replayUnsafe: true},
		MethodPolicyMakeActive:           {replayUnsafe: true},
		MethodPolicyMakeRoaming:          {replayUnsafe: true},
		MethodPolicySetOutbreak:          {replayUnsafe: true, ackOnly: true},
		MethodPolicyGetOutbreak:          {},
		MethodPolicyGetContents:          {replayUnsafe: true},
		MethodPolicyRevertToRevision:     {replayUnsafe: true, rawDecode: true},
		MethodPolicyGetForGroup:          {},
		MethodPolicyGetEffectiveForGroup: {},
		MethodPolicyGetData:              {},
		MethodPolicyExport:               {},
		MethodPolicyImport:               {replayUnsafe: true},
		MethodPolicyExport2:              {replayUnsafe: true},
		MethodPolicyImport2:              {replayUnsafe: true},
		MethodPolicyInitFileUpload:       {replayUnsafe: true},

		// PolicyProfiles (12)
		MethodProfileEnum:                 {},
		MethodProfileGet:                  {},
		MethodProfileAdd:                  {replayUnsafe: true},
		MethodProfileUpdate:               {replayUnsafe: true, ackOnly: true},
		MethodProfileRename:               {replayUnsafe: true, ackOnly: true},
		MethodProfileDelete:               {replayUnsafe: true, rawDecode: true},
		MethodProfileGetSettings:          {replayUnsafe: true},
		MethodProfileGetPriorities:        {},
		MethodProfilePutPriorities:        {replayUnsafe: true, ackOnly: true},
		MethodProfileGetEffectiveContents: {replayUnsafe: true},
		MethodProfileExport:               {},
		MethodProfileImport:               {replayUnsafe: true, rawDecode: true},

		// SrvSsRevision (4, internal)
		MethodSrvSsRevisionOpen:        {replayUnsafe: true},
		MethodSrvSsRevisionClose:       {replayUnsafe: true, ackOnly: true},
		MethodSrvSsRevisionGetNames:    {replayUnsafe: true},
		MethodSrvSsRevisionReadSection: {replayUnsafe: true},

		// SsContents (12, internal)
		MethodSsRead:          {replayUnsafe: true},
		MethodSsGetNames:      {replayUnsafe: true},
		MethodSsUpdate:        {replayUnsafe: true, ackOnly: true},
		MethodSsAdd:           {replayUnsafe: true, ackOnly: true},
		MethodSsReplace:       {replayUnsafe: true, ackOnly: true},
		MethodSsClear:         {replayUnsafe: true, ackOnly: true},
		MethodSsDelete:        {replayUnsafe: true, ackOnly: true},
		MethodSsCreateSection: {replayUnsafe: true, ackOnly: true},
		MethodSsDeleteSection: {replayUnsafe: true, ackOnly: true},
		MethodSsApply:         {replayUnsafe: true, ackOnly: true},
		MethodSsRelease:       {replayUnsafe: true, ackOnly: true},
		MethodSsApplyAsync:    {replayUnsafe: true},
	}
}

// --- ExtAud builders & decoders ---

// BuildExtAudGetRevisionRequest builds the payload for ExtAud.GetRevision.
func BuildExtAudGetRevisionRequest(objID int64, objType ExtAudObjectType, revision int64) (map[string]any, error) {
	if objID < 0 {
		return nil, fmt.Errorf("kscapi: ExtAud nObjId must be >= 0, got %d", objID)
	}
	if !objType.Valid() {
		return nil, fmt.Errorf("kscapi: invalid ExtAud nObjType %d", objType)
	}
	if revision < 1 || revision > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: ExtAud nObjRevision must be in [1, MaxInt32], got %d", revision)
	}
	return map[string]any{
		"nObjId":       objID,
		"nObjType":     int(objType),
		"nObjRevision": revision,
	}, nil
}

// BuildExtAudUpdateRevisionDescRequest builds the payload for ExtAud.UpdateRevisionDesc.
func BuildExtAudUpdateRevisionDescRequest(objID int64, objType ExtAudObjectType, revision int64, description string) (map[string]any, error) {
	req, err := BuildExtAudGetRevisionRequest(objID, objType, revision)
	if err != nil {
		return nil, err
	}
	req["wstrNewDescription"] = description
	return req, nil
}

// BuildExtAudFinalDeleteRequest builds the payload for ExtAud.FinalDelete (max 100 items).
func BuildExtAudFinalDeleteRequest(objects []ExtAudObjectRef) (map[string]any, error) {
	if len(objects) == 0 || len(objects) > w3MaxFinalDeleteObjects {
		return nil, fmt.Errorf("kscapi: ExtAud FinalDelete requires 1..%d objects, got %d", w3MaxFinalDeleteObjects, len(objects))
	}
	items := make([]map[string]any, 0, len(objects))
	for i, obj := range objects {
		if obj.ObjectID < 0 {
			return nil, fmt.Errorf("kscapi: ExtAud FinalDelete objects[%d].ObjectID must be >= 0", i)
		}
		if !obj.ObjectType.Valid() {
			return nil, fmt.Errorf("kscapi: ExtAud FinalDelete objects[%d].ObjectType %d is invalid", i, obj.ObjectType)
		}
		items = append(items, map[string]any{
			"type": "params",
			"value": map[string]any{
				"nObjId":   obj.ObjectID,
				"nObjType": int(obj.ObjectType),
			},
		})
	}
	return map[string]any{"arrObjects": items}, nil
}

// DecodeExtAudGetRevisionResponse decodes the raw non-PxgRetVal {"pObjParams": {...}} envelope.
func DecodeExtAudGetRevisionResponse(body []byte) (ExtAudRevision, error) {
	var wire *struct {
		Error  jsontext.Value            `json:"PxgError"`
		Params map[string]jsontext.Value `json:"pObjParams"`
	}
	if err := json.Unmarshal(body, &wire); err != nil || wire == nil {
		return ExtAudRevision{}, ErrMalformedResponse
	}
	if len(wire.Error) != 0 {
		return ExtAudRevision{}, ErrMalformedResponse
	}
	if wire.Params == nil {
		return ExtAudRevision{}, ErrMalformedResponse
	}
	return ExtAudRevision{Params: wire.Params}, nil
}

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
	if err := w3ValidateGroupID(in.GroupID); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{"nPolicy": policyID}, nil
}

// BuildPolicyCopyOrMoveRequest builds the payload for Policy.CopyOrMovePolicy.
func BuildPolicyCopyOrMoveRequest(policyID, newGroupID int64, deleteOrigin bool, opts PolicyCopyOptions) (map[string]any, error) {
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if err := w3ValidateGroupID(newGroupID); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{
		"nPolicy": policyID,
		"bActive": active,
	}, nil
}

// BuildPolicyMakeRoamingRequest builds the payload for Policy.MakePolicyRoaming.
func BuildPolicyMakeRoamingRequest(policyID int64) (map[string]any, error) {
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{"nPolicy": policyID}, nil
}

// BuildPolicySetOutbreakRequest builds the payload for Policy.SetOutbreakPolicies.
func BuildPolicySetOutbreakRequest(entries []OutbreakPolicy) (map[string]any, error) {
	arr := make([]map[string]any, 0, len(entries))
	for i, e := range entries {
		if err := w3ValidatePolicyID(e.PolicyID); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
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
	if err := w3ValidateGroupID(groupID); err != nil {
		return nil, err
	}
	return map[string]any{"nGroupId": groupID}, nil
}

// BuildPolicyGetEffectiveForGroupRequest builds the payload for Policy.GetEffectivePoliciesForGroup.
func BuildPolicyGetEffectiveForGroupRequest(groupID int64) (map[string]any, error) {
	if err := w3ValidateGroupID(groupID); err != nil {
		return nil, err
	}
	return map[string]any{"nGroupId": groupID}, nil
}

// BuildPolicyGetDataRequest builds the payload for Policy.GetPolicyData.
func BuildPolicyGetDataRequest(policyID int64) (map[string]any, error) {
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{"nPolicy": policyID}, nil
}

// BuildPolicyExportRequest builds the payload for Policy.ExportPolicy (note key lPolicy).
func BuildPolicyExportRequest(policyID int64) (map[string]any, error) {
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{"lPolicy": policyID}, nil
}

// BuildPolicyImportRequest builds the payload for Policy.ImportPolicy (note keys lGroup, pData).
func BuildPolicyImportRequest(groupID int64, data []byte) (map[string]any, error) {
	if err := w3ValidateGroupID(groupID); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	return map[string]any{"lPolicy": policyID}, nil
}

// BuildPolicyImport2Request builds the payload for Policy.ImportPolicy2.
func BuildPolicyImport2Request(fileURL string, groupID int64, importAsInactive bool) (map[string]any, error) {
	if strings.TrimSpace(fileURL) == "" {
		return nil, errors.New("kscapi: Policy.ImportPolicy2 wstrFileUrl is required")
	}
	if err := w3ValidateGroupID(groupID); err != nil {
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

// --- PolicyProfiles builders ---

// BuildProfileEnumRequest builds the payload for PolicyProfiles.EnumProfiles.
// Note: see BuildPolicyGetContentsRequest caveat regarding live nRevision=0 rejection.
func BuildProfileEnumRequest(policyID, revision int64) (map[string]any, error) {
	if err := w3ValidatePolicyID(policyID); err != nil {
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
	if err := w3ValidateProfileName(name); err != nil {
		return nil, err
	}
	req["szwName"] = name
	return req, nil
}

// BuildProfileAddRequest builds the payload for PolicyProfiles.AddProfile.
func BuildProfileAddRequest(policyID int64, name string, attrs map[string]any, lifeTimeMs int64, useApplyAsync bool) (map[string]any, error) {
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if err := w3ValidateProfileName(name); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if err := w3ValidateProfileName(name); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(existingName) == "" {
		return nil, errors.New("kscapi: profile szwExistingName is required")
	}
	if err := w3ValidateProfileName(newName); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if err := w3ValidateProfileName(name); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(names))
	out := make([]string, 0, len(names))
	for i, name := range names {
		if err := w3ValidateProfileName(name); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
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
	if err := w3ValidatePolicyID(policyID); err != nil {
		return nil, err
	}
	if err := w3ValidateProfileName(name); err != nil {
		return nil, err
	}
	return map[string]any{
		"lPolicy": policyID,
		"szwName": name,
	}, nil
}

// BuildProfileImportRequest builds the payload for PolicyProfiles.ImportProfile (note key lPolicy).
func BuildProfileImportRequest(policyID int64, data []byte) (map[string]any, error) {
	if err := w3ValidatePolicyID(policyID); err != nil {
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

// --- SrvSsRevision builders ---

// BuildSrvSsRevisionOpenRequest builds the payload for SrvSsRevision.SsRevision_Open.
// vServerID=0 means main server, revision=0 means current version.
// Only szwType="SS_SETTINGS" is documented; empty defaults to SrvSsTypeSettings.
func BuildSrvSsRevisionOpenRequest(vServerID, revision int64, ssType string) (map[string]any, error) {
	if vServerID < 0 || vServerID > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: SrvSsRevision nVServer must be in [0, MaxInt32], got %d", vServerID)
	}
	if revision < 0 || revision > math.MaxInt32 {
		return nil, fmt.Errorf("kscapi: SrvSsRevision nRevision must be in [0, MaxInt32], got %d", revision)
	}
	if ssType == "" {
		ssType = SrvSsTypeSettings
	}
	if ssType != SrvSsTypeSettings {
		return nil, fmt.Errorf("kscapi: SrvSsRevision szwType must be %q, got %q", SrvSsTypeSettings, ssType)
	}
	return map[string]any{
		"nVServer":  vServerID,
		"nRevision": revision,
		"szwType":   ssType,
	}, nil
}

// BuildSrvSsRevisionCloseRequest builds the payload for SrvSsRevision.SsRevision_Close.
func BuildSrvSsRevisionCloseRequest(id string) (map[string]any, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("kscapi: SrvSsRevision szwId is required")
	}
	return map[string]any{"szwId": id}, nil
}

// BuildSrvSsRevisionGetNamesRequest builds the payload for SrvSsRevision.SsRevision_GetNames.
// product and version are optional per live probe.
func BuildSrvSsRevisionGetNamesRequest(id, product, version string) (map[string]any, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("kscapi: SrvSsRevision szwId is required")
	}
	req := map[string]any{"szwId": id}
	if product != "" {
		req["product"] = product
	}
	if version != "" {
		req["version"] = version
	}
	return req, nil
}

// BuildSrvSsRevisionReadSectionRequest builds the payload for SrvSsRevision.SsRevision_ReadSection.
func BuildSrvSsRevisionReadSectionRequest(ref SrvSsRevisionSectionRef) (map[string]any, error) {
	if strings.TrimSpace(ref.ID) == "" || strings.TrimSpace(ref.Product) == "" || strings.TrimSpace(ref.Version) == "" || strings.TrimSpace(ref.Section) == "" {
		return nil, errors.New("kscapi: SrvSsRevision ReadSection requires szwId, product, version, and section")
	}
	return map[string]any{
		"szwId":   ref.ID,
		"product": ref.Product,
		"version": ref.Version,
		"section": ref.Section,
	}, nil
}

// --- SsContents builders ---

// BuildSsReadRequest builds the payload for SsContents.Ss_Read.
func BuildSsReadRequest(ref SsContentsSectionRef) (map[string]any, error) {
	return w3BuildSsSectionRef(ref)
}

// BuildSsGetNamesRequest builds the payload for SsContents.SS_GetNames.
// product and version are optional per live probe.
func BuildSsGetNamesRequest(id, product, version string) (map[string]any, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("kscapi: SsContents wstrID is required")
	}
	req := map[string]any{"wstrID": id}
	if product != "" {
		req["wstrProduct"] = product
	}
	if version != "" {
		req["wstrVersion"] = version
	}
	return req, nil
}

// BuildSsUpdateRequest builds the payload for SsContents.Ss_Update.
func BuildSsUpdateRequest(ref SsContentsSectionRef, newData map[string]any) (map[string]any, error) {
	return w3BuildSsDataMutation(ref, "pNewData", newData)
}

// BuildSsAddRequest builds the payload for SsContents.Ss_Add.
func BuildSsAddRequest(ref SsContentsSectionRef, newData map[string]any) (map[string]any, error) {
	return w3BuildSsDataMutation(ref, "pNewData", newData)
}

// BuildSsReplaceRequest builds the payload for SsContents.Ss_Replace.
func BuildSsReplaceRequest(ref SsContentsSectionRef, newData map[string]any) (map[string]any, error) {
	return w3BuildSsDataMutation(ref, "pNewData", newData)
}

// BuildSsClearRequest builds the payload for SsContents.Ss_Clear.
func BuildSsClearRequest(ref SsContentsSectionRef, newData map[string]any) (map[string]any, error) {
	return w3BuildSsDataMutation(ref, "pNewData", newData)
}

// BuildSsDeleteRequest builds the payload for SsContents.Ss_Delete (note key pData).
func BuildSsDeleteRequest(ref SsContentsSectionRef, data map[string]any) (map[string]any, error) {
	return w3BuildSsDataMutation(ref, "pData", data)
}

// BuildSsCreateSectionRequest builds the payload for SsContents.Ss_CreateSection.
func BuildSsCreateSectionRequest(ref SsContentsSectionRef) (map[string]any, error) {
	return w3BuildSsSectionRef(ref)
}

// BuildSsDeleteSectionRequest builds the payload for SsContents.Ss_DeleteSection.
func BuildSsDeleteSectionRequest(ref SsContentsSectionRef) (map[string]any, error) {
	return w3BuildSsSectionRef(ref)
}

// BuildSsApplyRequest builds the payload for SsContents.Ss_Apply.
func BuildSsApplyRequest(id string) (map[string]any, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("kscapi: SsContents wstrID is required")
	}
	return map[string]any{"wstrID": id}, nil
}

// BuildSsReleaseRequest builds the payload for SsContents.Ss_Release.
func BuildSsReleaseRequest(id string) (map[string]any, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("kscapi: SsContents wstrID is required")
	}
	return map[string]any{"wstrID": id}, nil
}

// BuildSsApplyAsyncRequest builds the payload for SsContents.Ss_ApplyAsync.
func BuildSsApplyAsyncRequest(id string) (map[string]any, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("kscapi: SsContents wstrID is required")
	}
	return map[string]any{"wstrID": id}, nil
}

// --- Policy, PolicyProfiles, SrvSsRevision, and SsContents decoders ---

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
	m, err := w3UnwrapParamsMap(raw)
	if err != nil {
		return PolicyData{}, err
	}
	return w3DecodePolicyDataMap(m)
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
	m, err := w3UnwrapParamsMap(raw)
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
		em, err := w3UnwrapParamsMap(item)
		if err != nil {
			return nil, err
		}
		id, okID, err := w3OptInt64(em, AttrPolicyID)
		if err != nil || !okID || id <= 0 {
			return nil, ErrMalformedResponse
		}
		mask, okMask, err := w3OptInt64(em, AttrPolicyOutbreakMask)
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
	m, err := w3UnwrapParamsMap(raw)
	if err != nil {
		return PolicyProfileAttrs{}, err
	}
	out := PolicyProfileAttrs{Raw: m}
	if v, ok := m[AttrProfileEnabled]; ok {
		b, has, err := w3UnwrapPolicyBool(v)
		if err != nil {
			return PolicyProfileAttrs{}, err
		}
		out.Enabled = b
		out.HasEnabled = has
	}
	if v, ok := m[AttrProfileProtected]; ok {
		b, has, err := w3UnwrapPolicyBool(v)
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
	m, err := w3UnwrapParamsMap(raw)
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
	return w3UnwrapParamsMap(raw)
}

// DecodeApplyAsyncRevision extracts KLEXTAUD_OBJ_REVISION from CheckActionState pStateData.
// present=false means Ss_ApplyAsync succeeded with no persisted changes.
func DecodeApplyAsyncRevision(stateData jsontext.Value) (revision int64, present bool, err error) {
	if len(stateData) == 0 || stateData.Kind() == 'n' {
		return 0, false, nil
	}
	m, err := w3UnwrapParamsMap(stateData)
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

// --- w3-prefixed private helpers ---

func w3ValidatePolicyID(id int64) error {
	if id < 1 || id > math.MaxInt32 {
		return fmt.Errorf("kscapi: policy ID must be in [1, MaxInt32], got %d", id)
	}
	return nil
}

func w3ValidateGroupID(id int64) error {
	if id < 0 || id > math.MaxInt32 {
		return fmt.Errorf("kscapi: group ID must be in [0, MaxInt32], got %d", id)
	}
	return nil
}

func w3ValidateProfileName(name string) error {
	if strings.TrimSpace(name) == "" {
		return errors.New("kscapi: profile name is required")
	}
	if utf8.RuneCountInString(name) > w3MaxProfileNameRunes {
		return fmt.Errorf("kscapi: profile name exceeds %d characters", w3MaxProfileNameRunes)
	}
	return nil
}

func w3BuildSsSectionRef(ref SsContentsSectionRef) (map[string]any, error) {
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

func w3BuildSsDataMutation(ref SsContentsSectionRef, dataKey string, data map[string]any) (map[string]any, error) {
	req, err := w3BuildSsSectionRef(ref)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, fmt.Errorf("kscapi: SsContents %s cannot be nil", dataKey)
	}
	req[dataKey] = data
	return req, nil
}

func w3UnwrapParamsMap(raw jsontext.Value) (map[string]jsontext.Value, error) {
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

func w3OptString(m map[string]jsontext.Value, key string) (string, error) {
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

func w3OptInt64(m map[string]jsontext.Value, key string) (int64, bool, error) {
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

func w3OptBool(m map[string]jsontext.Value, key string) (bool, bool, error) {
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

func w3OptTime(m map[string]jsontext.Value, key string) (time.Time, bool, error) {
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

func w3UnwrapPolicyBool(raw jsontext.Value) (bool, bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return false, false, nil
	}
	if raw.Kind() == '{' {
		m, err := w3UnwrapParamsMap(raw)
		if err != nil {
			return false, false, err
		}
		return w3OptBool(m, AttrPolicyValue)
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return false, false, ErrMalformedResponse
	}
	return b, true, nil
}

func w3DecodePolicyDataMap(m map[string]jsontext.Value) (PolicyData, error) {
	id, okID, err := w3OptInt64(m, AttrPolicyID)
	if err != nil || !okID || id <= 0 {
		return PolicyData{}, ErrMalformedResponse
	}
	dn, err := w3OptString(m, AttrPolicyDN)
	if err != nil {
		return PolicyData{}, err
	}
	prod, err := w3OptString(m, AttrPolicyProduct)
	if err != nil {
		return PolicyData{}, err
	}
	ver, err := w3OptString(m, AttrPolicyVersion)
	if err != nil {
		return PolicyData{}, err
	}
	groupName, err := w3OptString(m, AttrPolicyGroupName)
	if err != nil {
		return PolicyData{}, err
	}
	vsName, err := w3OptString(m, AttrPolicyVSName)
	if err != nil {
		return PolicyData{}, err
	}
	gid, hasGID, err := w3OptInt64(m, AttrPolicyGroupID)
	if err != nil {
		return PolicyData{}, err
	}
	created, hasCreated, err := w3OptTime(m, AttrPolicyCreated)
	if err != nil {
		return PolicyData{}, err
	}
	modified, hasModified, err := w3OptTime(m, AttrPolicyModified)
	if err != nil {
		return PolicyData{}, err
	}
	active, hasActive, err := w3OptBool(m, AttrPolicyActive)
	if err != nil {
		return PolicyData{}, err
	}
	roaming, hasRoaming, err := w3OptBool(m, AttrPolicyRoaming)
	if err != nil {
		return PolicyData{}, err
	}
	acceptParent, hasAcceptParent, err := w3OptBool(m, AttrPolicyAcceptParent)
	if err != nil {
		return PolicyData{}, err
	}
	forceChildren, hasForceChild, err := w3OptBool(m, AttrPolicyForceChildren)
	if err != nil {
		return PolicyData{}, err
	}
	forced, hasForced, err := w3OptBool(m, AttrPolicyForced)
	if err != nil {
		return PolicyData{}, err
	}
	inherited, hasInherited, err := w3OptBool(m, AttrPolicyInherited)
	if err != nil {
		return PolicyData{}, err
	}
	gsynID, hasGsynID, err := w3OptInt64(m, AttrPolicyGsynID)
	if err != nil {
		return PolicyData{}, err
	}
	profilesNum, hasProfilesNum, err := w3OptInt64(m, AttrPolicyProfilesNum)
	if err != nil {
		return PolicyData{}, err
	}
	hideOnSlaves, hasHideOnSlaves, err := w3OptBool(m, AttrPolicyHideOnSlaves)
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
