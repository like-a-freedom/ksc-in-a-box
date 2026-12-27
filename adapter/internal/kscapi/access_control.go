package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"strings"
)

const (
	MethodHstAccessModifyScObjectAcl        = "/api/v1.0/HstAccessControl.ModifyScObjectAcl"
	MethodHstAccessModifyScVServerAcl       = "/api/v1.0/HstAccessControl.ModifyScVServerAcl"
	MethodHstAccessSetScObjectAcl           = "/api/v1.0/HstAccessControl.SetScObjectAcl"
	MethodHstAccessSetScVServerAcl          = "/api/v1.0/HstAccessControl.SetScVServerAcl"
	MethodHstAccessGetScObjectAcl           = "/api/v1.0/HstAccessControl.GetScObjectAcl"
	MethodHstAccessGetScVServerAcl          = "/api/v1.0/HstAccessControl.GetScVServerAcl"
	MethodHstAccessDeleteScObjectAcl        = "/api/v1.0/HstAccessControl.DeleteScObjectAcl"
	MethodHstAccessDeleteScVServerAcl       = "/api/v1.0/HstAccessControl.DeleteScVServerAcl"
	MethodHstAccessGetVisualView            = "/api/v1.0/HstAccessControl.GetVisualViewForAccessRights"
	MethodHstAccessCheckToAdmGroup          = "/api/v1.0/HstAccessControl.AccessCheckToAdmGroup"
	MethodHstAccessGetAccessibleFuncAreas   = "/api/v1.0/HstAccessControl.GetAccessibleFuncAreas"
	MethodHstAccessGetMapFuncAreaToPolicies = "/api/v1.0/HstAccessControl.GetMappingFuncAreaToPolicies"
	MethodHstAccessGetMapFuncAreaToSettings = "/api/v1.0/HstAccessControl.GetMappingFuncAreaToSettings"
	MethodHstAccessGetMapFuncAreaToTasks    = "/api/v1.0/HstAccessControl.GetMappingFuncAreaToTasks"
	MethodHstAccessGetMapFuncAreaToReports  = "/api/v1.0/HstAccessControl.GetMappingFuncAreaToReports"
	MethodHstAccessAddRole                  = "/api/v1.0/HstAccessControl.AddRole"
	MethodHstAccessUpdateRole               = "/api/v1.0/HstAccessControl.UpdateRole"
	MethodHstAccessDeleteRole               = "/api/v1.0/HstAccessControl.DeleteRole"
	MethodHstAccessGetRole                  = "/api/v1.0/HstAccessControl.GetRole"
	MethodHstAccessFindRoles                = "/api/v1.0/HstAccessControl.FindRoles"
	MethodHstAccessGetTrustee               = "/api/v1.0/HstAccessControl.GetTrustee"
	MethodHstAccessFindTrustees             = "/api/v1.0/HstAccessControl.FindTrustees"
	MethodHstAccessGetPolicyReadonlyNodes   = "/api/v1.0/HstAccessControl.GetPolicyReadonlyNodes"
	MethodHstAccessGetSettingsReadonlyNodes = "/api/v1.0/HstAccessControl.GetSettingsReadonlyNodes"
	MethodHstAccessIsTaskTypeReadonly       = "/api/v1.0/HstAccessControl.IsTaskTypeReadonly"
	MethodHstAccessCheckEffectiveRights     = "/api/v1.0/HstAccessControl.CheckEffectiveRights"
)

// AclPermissionEntry represents a permission entry in allowed/denied ACL lists.
type AclPermissionEntry struct {
	Account    AccessAccount
	Inerasable bool
	ReadOnly   bool
	RawPerms   jsontext.Value
}

// AclRoleEntry represents a role assignment entry in an ACL.
type AclRoleEntry struct {
	Account    AccessAccount
	Inerasable bool
	ReadOnly   bool
	Roles      []string
}

// ObjectAcl represents the pAclParams payload returned by GetScObjectAcl / GetScVServerAcl.
type ObjectAcl struct {
	Inherited bool
	Allowed   []AclPermissionEntry
	Denied    []AclPermissionEntry
	Roles     []AclRoleEntry
}

func BuildGetScObjectAcl(objID, objType int) (map[string]any, error) {
	if objType <= 0 {
		return nil, fmt.Errorf("%w: nObjType must be positive", errInvalidArg)
	}
	return map[string]any{
		"nObjId":   objID,
		"nObjType": objType,
	}, nil
}

func BuildGetScVServerAcl(vserverID int) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", errInvalidArg)
	}
	return map[string]any{"nId": vserverID}, nil
}

func BuildModifyOrSetScObjectAcl(objID, objType int, aclParams map[string]any, checkCurrentUserAce bool) (map[string]any, error) {
	if objType <= 0 {
		return nil, fmt.Errorf("%w: nObjType must be positive", errInvalidArg)
	}
	if aclParams == nil {
		return nil, fmt.Errorf("%w: pAclParams is required", errInvalidArg)
	}
	return map[string]any{
		"nObjId":               objID,
		"nObjType":             objType,
		"pAclParams":           aclParams,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func BuildModifyOrSetScVServerAcl(vserverID int, aclParams map[string]any, checkCurrentUserAce bool) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", errInvalidArg)
	}
	if aclParams == nil {
		return nil, fmt.Errorf("%w: pAclParams is required", errInvalidArg)
	}
	return map[string]any{
		"nId":                  vserverID,
		"pAclParams":           aclParams,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func BuildDeleteScObjectAcl(objID, objType int, checkCurrentUserAce bool) (map[string]any, error) {
	if objType <= 0 {
		return nil, fmt.Errorf("%w: nObjType must be positive", errInvalidArg)
	}
	return map[string]any{
		"nObjId":               objID,
		"nObjType":             objType,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func BuildDeleteScVServerAcl(vserverID int, checkCurrentUserAce bool) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", errInvalidArg)
	}
	return map[string]any{
		"nId":                  vserverID,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func BuildGetVisualViewForAccessRights(langCode string, objID, objType int) (map[string]any, error) {
	if strings.TrimSpace(langCode) == "" {
		return nil, fmt.Errorf("%w: wstrLangCode is required", errInvalidArg)
	}
	if objType <= 0 {
		return nil, fmt.Errorf("%w: nObjType must be positive", errInvalidArg)
	}
	return map[string]any{
		"wstrLangCode": langCode,
		"nObjId":       objID,
		"nObjType":     objType,
	}, nil
}

func BuildGetAccessibleFuncAreas(groupID int, accessMask uint32, product, version string, invert bool) (map[string]any, error) {
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", errInvalidArg)
	}
	return map[string]any{
		"lGroupId":     groupID,
		"dwAccessMask": accessMask,
		"szwProduct":   product,
		"szwVersion":   version,
		"bInvert":      invert,
	}, nil
}

func BuildFuncAreaMapping(product, version string) (map[string]any, error) {
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", errInvalidArg)
	}
	return map[string]any{
		"szwProduct": product,
		"szwVersion": version,
	}, nil
}

func BuildAddRole(roleData map[string]any) (map[string]any, error) {
	if roleData == nil {
		return nil, fmt.Errorf("%w: pRoleData is required", errInvalidArg)
	}
	return map[string]any{"pRoleData": roleData}, nil
}

func BuildUpdateRole(roleID int, roleData map[string]any, protection bool) (map[string]any, error) {
	if roleID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", errInvalidArg)
	}
	if roleData == nil {
		return nil, fmt.Errorf("%w: pRoleData is required", errInvalidArg)
	}
	return map[string]any{
		"nId":         roleID,
		"pRoleData":   roleData,
		"bProtection": protection,
	}, nil
}

func BuildDeleteRole(roleID int, protection bool) (map[string]any, error) {
	if roleID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", errInvalidArg)
	}
	return map[string]any{
		"nId":         roleID,
		"bProtection": protection,
	}, nil
}

func BuildGetRole(roleID int, fields []string) (map[string]any, error) {
	if roleID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive", errInvalidArg)
	}
	if err := accessValidateNonEmptyFields("pFieldsToReturn", fields); err != nil {
		return nil, err
	}
	return map[string]any{
		"nId":             roleID,
		"pFieldsToReturn": accessCopyStrings(fields),
	}, nil
}

func BuildFindRoles(filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (map[string]any, error) {
	if err := accessValidateNonEmptyFields("pFieldsToReturn", fieldsToReturn); err != nil {
		return nil, err
	}
	return accessBuildFindRequest(filter, fieldsToReturn, fieldsToOrder, maxLifeTime), nil
}

func BuildGetTrustee(trusteeID int, fields []string) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: nId must be positive int (int64 trustee IDs trigger KLSTD 1192)", errInvalidArg)
	}
	if err := accessValidateNonEmptyFields("pFieldsToReturn", fields); err != nil {
		return nil, err
	}
	return map[string]any{
		"nId":             trusteeID,
		"pFieldsToReturn": accessCopyStrings(fields),
	}, nil
}

func BuildFindTrustees(filter string, fieldsToReturn, fieldsToOrder []string, maxLifeTime int) (map[string]any, error) {
	if err := accessValidateNonEmptyFields("pFieldsToReturn", fieldsToReturn); err != nil {
		return nil, err
	}
	return accessBuildFindRequest(filter, fieldsToReturn, fieldsToOrder, maxLifeTime), nil
}

func BuildUpdateTrustee(trusteeID int64, userData map[string]any) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", errInvalidArg)
	}
	if userData == nil {
		return nil, fmt.Errorf("%w: pUserData is required", errInvalidArg)
	}
	return map[string]any{
		"llTrusteeId": trusteeID,
		"pUserData":   userData,
	}, nil
}

func BuildTrusteeSecurityGroupOp(trusteeID int64, grpID int, checkCurrentUserAce bool) (map[string]any, error) {
	if trusteeID <= 0 || grpID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId and lGrpId must be positive", errInvalidArg)
	}
	return map[string]any{
		"llTrusteeId":          trusteeID,
		"lGrpId":               grpID,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func BuildMoveTrusteeSecurityGroup(trusteeID int64, grpFrom, grpTo int, checkCurrentUserAce bool) (map[string]any, error) {
	if trusteeID <= 0 || grpFrom <= 0 || grpTo <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId, lGrpIdFrom, and lGrpIdTo must be positive", errInvalidArg)
	}
	return map[string]any{
		"llTrusteeId":          trusteeID,
		"lGrpIdFrom":           grpFrom,
		"lGrpIdTo":             grpTo,
		"bCheckCurrentUserAce": checkCurrentUserAce,
	}, nil
}

func BuildTrusteeIDRequest(trusteeID int64) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", errInvalidArg)
	}
	// Plain JSON int64 verified live; {"type":"long"} fails with KLSTD 1192.
	return map[string]any{"llTrusteeId": trusteeID}, nil
}

func DecodeObjectAcl(body []byte) (ObjectAcl, error) {
	var wire struct {
		ACL jsontext.Value `json:"pAclParams"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil || len(wire.ACL) == 0 {
		return ObjectAcl{}, ErrMalformedResponse
	}
	var m struct {
		Inherited bool             `json:"inherited"`
		Allowed   []jsontext.Value `json:"allowed"`
		Denied    []jsontext.Value `json:"denied"`
		Roles     []jsontext.Value `json:"roles"`
	}
	if err := json.Unmarshal(wire.ACL, &m); err != nil {
		return ObjectAcl{}, ErrMalformedResponse
	}
	res := ObjectAcl{Inherited: m.Inherited}
	var err error
	if res.Allowed, err = accessDecodeAclPermList(m.Allowed); err != nil {
		return ObjectAcl{}, err
	}
	if res.Denied, err = accessDecodeAclPermList(m.Denied); err != nil {
		return ObjectAcl{}, err
	}
	if res.Roles, err = accessDecodeAclRoleList(m.Roles); err != nil {
		return ObjectAcl{}, err
	}
	return res, nil
}

func DecodeAccessibleFuncAreas(body []byte) ([]string, error) {
	var wire struct {
		Areas []string `json:"pFuncAreasArray"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil {
		return nil, err
	}
	if wire.Areas == nil {
		wire.Areas = []string{}
	}
	return wire.Areas, nil
}

// AccessAccount identifies the trustee inside an ACL entry.
type AccessAccount struct {
	DN                string
	InternalUserID    int
	IsGlobalOperator  bool
	IsServiceAccount  bool
	SystemID          string
	TrusteeIDRawBytes string
}

// AclPermissionEntry represents a permission entry in allowed/denied ACL lists.

// AccessorHandle represents an accessor handle returned by FindRoles / FindTrustees / FindSlaveServers.
type AccessorHandle struct {
	Count    int64
	Accessor string
}

// TotpGlobalConfig represents TotpGlobalSettings.GetTotpGlobalSettings output.

func BuildAccessCheckToAdmGroup(groupID int, accessMask uint32, funcArea, product, version string) (map[string]any, error) {
	if strings.TrimSpace(funcArea) == "" {
		return nil, fmt.Errorf("%w: szwFuncArea is required", errInvalidArg)
	}
	return map[string]any{
		"lGroupId":     groupID,
		"dwAccessMask": accessMask,
		"szwFuncArea":  funcArea,
		"szwProduct":   product,
		"szwVersion":   version,
	}, nil
}

func BuildGetPolicyReadonlyNodes(groupID int, product, version, sectionName string, policySection map[string]any) (map[string]any, error) {
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", errInvalidArg)
	}
	if policySection == nil {
		policySection = map[string]any{}
	}
	return map[string]any{
		"lGroupId":       groupID,
		"szwProduct":     product,
		"szwVersion":     version,
		"szwSectionName": sectionName,
		"pPolicySection": policySection,
	}, nil
}

func BuildGetSettingsReadonlyNodes(groupID int, product, version, sectionName string, settingsSection map[string]any) (map[string]any, error) {
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", errInvalidArg)
	}
	if settingsSection == nil {
		settingsSection = map[string]any{}
	}
	return map[string]any{
		"lGroupId":         groupID,
		"szwProduct":       product,
		"szwVersion":       version,
		"szwSectionName":   sectionName,
		"pSettingsSection": settingsSection,
	}, nil
}

func BuildCheckEffectiveRights(vserverID int, trusteeID int64, product, version string, accessRights map[string]any) (map[string]any, error) {
	if trusteeID <= 0 {
		return nil, fmt.Errorf("%w: llTrusteeId must be positive", errInvalidArg)
	}
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", errInvalidArg)
	}
	if accessRights == nil {
		accessRights = map[string]any{}
	}
	return map[string]any{
		"nVServerId":    vserverID,
		"llTrusteeId":   trusteeID, // Plain JSON int64 verified live.
		"szwProduct":    product,
		"szwVersion":    version,
		"pAccessRights": accessRights,
	}, nil
}

func BuildIsTaskTypeReadonly(groupID int, product, version, taskTypeName string) (map[string]any, error) {
	if strings.TrimSpace(product) == "" {
		return nil, fmt.Errorf("%w: szwProduct is required", errInvalidArg)
	}
	return map[string]any{
		"lGroupId":        groupID,
		"szwProduct":      product,
		"szwVersion":      version,
		"szwTaskTypeName": taskTypeName,
	}, nil
}

func DecodeAccessorHandle(body []byte) (AccessorHandle, error) {
	var wire struct {
		Count    int64  `json:"PxgRetVal"`
		Accessor string `json:"strAccessor"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil || wire.Accessor == "" {
		return AccessorHandle{}, ErrMalformedResponse
	}
	return AccessorHandle{Count: wire.Count, Accessor: wire.Accessor}, nil
}

func DecodeVisualView(body []byte) (jsontext.Value, error) {
	var wire struct {
		View jsontext.Value `json:"pViewParams"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil || len(wire.View) == 0 {
		return nil, ErrMalformedResponse
	}
	return wire.View, nil
}
