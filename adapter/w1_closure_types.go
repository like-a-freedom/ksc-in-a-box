package kscapiadapter

import "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"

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
