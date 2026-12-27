package kscapiadapter

import (
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	"time"
)

// Public aliases for W1 closure input types (httpapi must not import kscapi).
type (
	MoveRuleInput        = kscapi.HostMoveRuleInput
	ScanRangeInput       = kscapi.ScanDiapasonInput
	ScanInterval         = kscapi.ScanInterval
	NetworkInput         = kscapi.NlaNetworkInput
	SubnetSettings       = kscapi.SubnetSettings
	TagRuleInput         = kscapi.HostTagRuleInput
	CustomParamsConfig   = kscapi.CustomParamsConfig
	CustomParamOSType    = kscapi.CustomParamOSType
	CustomParamsSettings = kscapi.CustomParamsSettings
	CustomParamDef       = kscapi.CustomParamDef
	CustomParamValue     = kscapi.CustomParamValue
	CustomParamOption    = kscapi.CustomParamOption
	CustomParamType      = kscapi.CustomParamType
	ListTagID            = kscapi.ListTagID
	ListItemTags         = kscapi.ListItemTags
	ListItemTagMutation  = kscapi.ListItemTagMutation
	TagMutation          = kscapi.TagMutation
	HWInvExportType      = kscapi.HWInvExportType
	HWInvExportChunk     = kscapi.HWInvExportChunk
)

const (
	ListTagHosts        = kscapi.ListTagHosts
	ListTagInventory    = kscapi.ListTagInventory
	ListTagUmdmDevice   = kscapi.ListTagUmdmDevice
	HWInvExportXML      = kscapi.HWInvExportXML
	HWInvExportExcelXML = kscapi.HWInvExportExcelXML
)

const (
	CustomParamOSTypeAndroid = kscapi.CustomParamOSTypeAndroid
	CustomParamOSTypeIOS     = kscapi.CustomParamOSTypeIOS
	CustomParamTypeText      = kscapi.CustomParamTypeText
	CustomParamTypeSelect    = kscapi.CustomParamTypeSelect
)

// GroupView represents one KSC group returned by W1 read/write operations.
// It carries a strong fp1: fingerprint ETag over canonical writable fields.
type GroupView struct {
	Ref             GroupRef   `json:"ref"`
	ParentRef       *GroupRef  `json:"parent_ref,omitempty"`
	Name            string     `json:"name"`
	ChildGroupCount *int       `json:"child_group_count,omitempty"`
	ChildHostCount  *int       `json:"child_host_count,omitempty"`
	CreatedAt       *time.Time `json:"created_at,omitempty"`
	UpdatedAt       *time.Time `json:"updated_at,omitempty"`
	ETag            string     `json:"etag"`
}

// GroupChildrenPage holds a bounded direct-child group listing.
type GroupChildrenPage struct {
	Items    []GroupView `json:"items"`
	Coverage Coverage    `json:"coverage"`
	HasMore  *bool       `json:"has_more,omitempty"`
	Warnings []Warning   `json:"warnings,omitempty"`
}

// CreateGroupInput specifies the parent group and name for a new child group.
type CreateGroupInput struct {
	ParentRef GroupRef `json:"parent_ref"`
	Name      string   `json:"name"`
}

// UpdateGroupInput specifies the mutable group name patch.
type UpdateGroupInput struct {
	Name string `json:"name"`
}

// DeviceUpdateInput specifies writable host metadata attributes.
type DeviceUpdateInput struct {
	DisplayName string `json:"display_name,omitempty"`
}

// MoveDevicesInput moves up to 100 devices into TargetGroupRef.
// ExpectedETags optionally supplies per-ref fp1: ETags for all-or-nothing precheck.
type MoveDevicesInput struct {
	TargetGroupRef GroupRef          `json:"target_group_ref"`
	DeviceRefs     []DeviceRef       `json:"device_refs"`
	ExpectedETags  map[string]string `json:"expected_etags,omitempty"`
}

// WOLResult reports Wake-on-LAN acceptance for one device.
type WOLResult struct {
	Ref DeviceRef `json:"ref"`
}

// Public aliases for W2 closure types (httpapi must not import kscapi).
type (
	TaskHistoryRequest         = kscapi.TaskHistoryRequest
	UpdateCredPasswordsRequest = kscapi.UpdateCredPasswordsRequest
	CredUpdateAction           = kscapi.CredUpdateAction
)

// Public aliases for W3 closure types (httpapi must not import kscapi).
type (
	PolicyCreateInput = kscapi.PolicyCreateInput
	PolicyUpdateInput = kscapi.PolicyUpdateInput
	PolicyCopyOptions = kscapi.PolicyCopyOptions
	OutbreakPolicy    = kscapi.OutbreakPolicy
	ExtAudObjectType  = kscapi.ExtAudObjectType
	ExtAudObjectRef   = kscapi.ExtAudObjectRef
)

const (
	ExtAudObjectPolicy        = kscapi.ExtAudObjectPolicy
	ExtAudObjectTask          = kscapi.ExtAudObjectTask
	ExtAudObjectPackage       = kscapi.ExtAudObjectPackage
	ExtAudObjectServer        = kscapi.ExtAudObjectServer
	ExtAudObjectVirtualServer = kscapi.ExtAudObjectVirtualServer
	ExtAudObjectUser          = kscapi.ExtAudObjectUser
	ExtAudObjectSecurityGroup = kscapi.ExtAudObjectSecurityGroup
	ExtAudObjectAdminGroup    = kscapi.ExtAudObjectAdminGroup
)

// Public aliases for W4 closure types (httpapi must not import kscapi).
type (
	EventOrderField = kscapi.EventOrderField
	QueryType       = kscapi.QueryType
	ReportXMLTarget = kscapi.ReportXMLTarget
)

// Public aliases for W5 closure types (httpapi must not import kscapi).
type (
	RemovePackage2Result    = kscapi.RemovePackage2Result
	PackageLicenseKeyResult = kscapi.PackageLicenseKeyResult
	VapmDownloadPatchResult = kscapi.VapmDownloadPatchResult
	VapmEulaParams          = kscapi.VapmEulaParams
	HostProductKeys         = kscapi.HostProductKeys
	LicenseEnumResponse     = kscapi.LicenseEnumResponse
)

// Public aliases for W6 closure types (httpapi must not import kscapi).
type (
	ObjectAcl             = kscapi.ObjectAcl
	AccessorHandle        = kscapi.AccessorHandle
	UserCredentials       = kscapi.UserCredentials
	PasswordChangeRequest = kscapi.PasswordChangeRequest
	TotpGlobalConfig      = kscapi.TotpGlobalConfig
	TotpCheckRequest      = kscapi.TotpCheckRequest
	ServerRegistration    = kscapi.ServerRegistration
	VServerStatistic      = kscapi.VServerStatistic
)
