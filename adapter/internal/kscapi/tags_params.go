package kscapi

import (
	"bytes"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"fmt"
	"strings"
)

// KSC OpenAPI v1.0 method paths for HostTagsApi, HostTagsRulesApi, CustomParams,
// and ListTags (instance-qualified). Kept here so constants.go and transport.go
// remain untouched until integration.
const (
	MethodGetHostTags  = "/api/v1.0/HostTagsApi.GetHostTags"
	MethodGetHostsTags = "/api/v1.0/HostTagsApi.GetHostsTags"

	MethodTagRuleUpdate       = "/api/v1.0/HostTagsRulesApi.UpdateRule"
	MethodTagRuleDelete       = "/api/v1.0/HostTagsRulesApi.DeleteRule"
	MethodTagRuleGet          = "/api/v1.0/HostTagsRulesApi.GetRule"
	MethodTagRuleList         = "/api/v1.0/HostTagsRulesApi.GetRules"
	MethodTagRuleExecute      = "/api/v1.0/HostTagsRulesApi.ExecuteRule"
	MethodTagRuleCancelAction = "/api/v1.0/HostTagsRulesApi.CancelAsyncAction"

	MethodCustomParamsGetSettings = "/api/v1.0/CustomParams.GetSettingsAndParams"
	MethodCustomParamsSetSettings = "/api/v1.0/CustomParams.SetSettingsAndParams"
	MethodCustomParamsGetValues   = "/api/v1.0/CustomParams.GetValues"
	MethodCustomParamsSetValues   = "/api/v1.0/CustomParams.SetValues"

	listTagsMethodGetTags     = "GetTags"
	listTagsMethodSetTags     = "SetTags"
	listTagsMethodGetAllTags  = "GetAllTags"
	listTagsMethodAddTag      = "AddTag"
	listTagsMethodDeleteTags2 = "DeleteTags2"
	listTagsMethodRenameTag   = "RenameTag"
)

// Wire attribute keys verified live on KSC Linux 17.0.0.3992 or documented in
// the KSC 17 Open API reference.
const (
	AttrHostTagHostID       = "KLHST_HostID"
	AttrHostTagValue        = "KLHST_TagValue"
	AttrHostTagSetByProduct = "KLHST_IS_TAG_SET_BY_PRODUCT"
	AttrHostTagSetByRule    = "KLHST_IS_TAG_SET_BY_HOSTTAGRULE"

	AttrTagIncludeVS   = "KLTAGS_INCLUDE_VS"
	AttrTagFullReplace = "KLTAGS_FULL_REPLACE"
	AttrTagItemID      = "KLTAGS_ITEM_ID"
	AttrTagTags        = "KLTAGS_TAGS"
	AttrTagValue       = "KLTAGS_VALUE"
	AttrTagSet         = "KLTAGS_SET"

	AttrTagRuleList    = "KLHST_HTR_Rules"
	AttrTagRuleDN      = "KLHST_HTR_DN"
	AttrTagRuleEnabled = "KLHST_HTR_Enabled"
	AttrTagRuleValue   = "KLHST_HTR_TagValue"
	AttrTagRuleQuery   = "KLHST_HTR_Query"
	AttrTagRuleCustom  = "KLHST_HTR_Custom"
)

// ListTagID identifies a ListTags instance. Live KSC Linux 17.0.0.3992 rejects
// bare /api/v1.0/ListTags.* calls with KLSTD 1194 and requires one of these
// instance prefixes.
type ListTagID string

const (
	ListTagHosts      ListTagID = "HostsTags"
	ListTagInventory  ListTagID = "InventoryTags"
	ListTagUmdmDevice ListTagID = "UmdmDeviceTags"
)

// Valid reports whether id is a documented KSC 17 ListTagID.
func (id ListTagID) Valid() bool {
	switch id {
	case ListTagHosts, ListTagInventory, ListTagUmdmDevice:
		return true
	default:
		return false
	}
}

// ListTagsMethodPath returns /api/v1.0/<ListTagID>.ListTags.<method> for a
// supported ListTagID and method suffix.
func ListTagsMethodPath(listID ListTagID, method string) (string, error) {
	if !listID.Valid() {
		return "", fmt.Errorf("kscapi: invalid ListTagID %q", listID)
	}
	switch method {
	case listTagsMethodGetTags, listTagsMethodSetTags, listTagsMethodGetAllTags,
		listTagsMethodAddTag, listTagsMethodDeleteTags2, listTagsMethodRenameTag:
		return "/api/v1.0/" + string(listID) + ".ListTags." + method, nil
	default:
		return "", fmt.Errorf("kscapi: invalid ListTags method %q", method)
	}
}

// Exported ListTags instance-qualified path helpers for transport allowlisting.
func (id ListTagID) GetTagsPath() (string, error) {
	return ListTagsMethodPath(id, listTagsMethodGetTags)
}

func (id ListTagID) SetTagsPath() (string, error) {
	return ListTagsMethodPath(id, listTagsMethodSetTags)
}

func (id ListTagID) GetAllTagsPath() (string, error) {
	return ListTagsMethodPath(id, listTagsMethodGetAllTags)
}

func (id ListTagID) AddTagPath() (string, error) {
	return ListTagsMethodPath(id, listTagsMethodAddTag)
}

func (id ListTagID) DeleteTags2Path() (string, error) {
	return ListTagsMethodPath(id, listTagsMethodDeleteTags2)
}

func (id ListTagID) RenameTagPath() (string, error) {
	return ListTagsMethodPath(id, listTagsMethodRenameTag)
}

// AllListTagsMethodPaths returns every valid instance-qualified ListTags path
// (3 instances x 6 methods = 18 paths).
func AllListTagsMethodPaths() []string {
	instances := []ListTagID{ListTagHosts, ListTagInventory, ListTagUmdmDevice}
	methods := []string{
		listTagsMethodGetTags,
		listTagsMethodSetTags,
		listTagsMethodGetAllTags,
		listTagsMethodAddTag,
		listTagsMethodDeleteTags2,
		listTagsMethodRenameTag,
	}
	paths := make([]string, 0, len(instances)*len(methods))
	for _, id := range instances {
		for _, m := range methods {
			paths = append(paths, "/api/v1.0/"+string(id)+".ListTags."+m)
		}
	}
	return paths
}

// HostTag represents one tag assignment returned by HostTagsApi.GetHostTags.
type HostTag struct {
	Value        string
	SetByProduct bool
	SetByRule    bool
}

// HostTagEntry represents one tag assignment returned by HostTagsApi.GetHostsTags.
type HostTagEntry struct {
	HostID       string
	Value        string
	SetByProduct bool
	SetByRule    bool
}

// ListItemTags holds the tags associated with one ListTags item ID.
// For HostsTags, StringID is set. For InventoryTags and UmdmDeviceTags, IntID is set.
type ListItemTags struct {
	StringID string
	IntID    *int
	Tags     []string
}

// TagMutation describes setting or clearing one tag on a list item.
type TagMutation struct {
	Value string
	Set   bool
}

// ListItemTagMutation groups tag changes for one list item.
// Exactly one of StringID (non-empty) or IntID (non-nil) must be provided.
type ListItemTagMutation struct {
	StringID string
	IntID    *int
	Changes  []TagMutation
}

// HostTagRule represents a HostTagsRulesApi rule returned by GetRule or GetRules.
type HostTagRule struct {
	TagValue    string
	DisplayName string
	Enabled     *bool
	Query       string
	Custom      jsontext.Value
}

// HostTagRuleInput carries the fields required by HostTagsRulesApi.UpdateRule.
// Live KSC Linux 17.0.0.3992 requires both DisplayName (KLHST_HTR_DN) and a
// non-empty Query (KLHST_HTR_Query), and wraps Custom as {"type":"params","value":{...}}.
type HostTagRuleInput struct {
	TagValue    string
	DisplayName string
	Enabled     bool
	Query       string
	Custom      map[string]any
}

// CustomParamOSType matches the KSC 17 CustomParams device OS enum.
type CustomParamOSType int

const (
	CustomParamOSTypeAndroid CustomParamOSType = 1
	CustomParamOSTypeIOS     CustomParamOSType = 2
)

// CustomParamType matches the KSC 17 CustomParams parameter type enum.
type CustomParamType int

const (
	CustomParamTypeText   CustomParamType = 0
	CustomParamTypeSelect CustomParamType = 1
)

// CustomParams control_modes bitmask flags.
const (
	CustomParamControlBYOD = 1 << 0
	CustomParamControlPO   = 1 << 1
	CustomParamControlDO   = 1 << 2
)

// CustomParamsSettings represents the pSettings object of CustomParams.
type CustomParamsSettings struct {
	Enabled      bool `json:"enabled"`
	ControlModes int  `json:"control_modes"`
}

// CustomParamOption represents one select_options entry on a select-type custom parameter.
type CustomParamOption struct {
	ID       *int
	Name     string
	Priority int
}

// CustomParamDef represents one entry in CustomParams pParams.
type CustomParamDef struct {
	ID            *int
	Name          string
	IsImportant   bool
	Type          CustomParamType
	OSType        *CustomParamOSType
	SelectOptions []CustomParamOption
}

// CustomParamsConfig holds the full response of CustomParams.GetSettingsAndParams.
type CustomParamsConfig struct {
	Settings CustomParamsSettings
	Params   []CustomParamDef
}

// CustomParamValue represents one custom parameter value entry for a user device.
type CustomParamValue struct {
	CustomParamID  int
	TextValue      string
	SelectOptionID int
}

// DefaultTagRuleFields lists all documented and live-verified HostTagsRulesApi attributes.
var DefaultTagRuleFields = []string{
	AttrTagRuleDN,
	AttrTagRuleEnabled,
	AttrTagRuleValue,
	AttrTagRuleQuery,
	AttrTagRuleCustom,
}

// --- Request builders ---

// BuildGetHostTagsRequest builds the payload for HostTagsApi.GetHostTags.
// Callers must verify hostID exists before calling KSC (see w1-4a-tags-params.md).
func BuildGetHostTagsRequest(hostID string) (map[string]any, error) {
	if strings.TrimSpace(hostID) == "" {
		return nil, fmt.Errorf("kscapi: hostID is required")
	}
	return map[string]any{
		"szwHostId": hostID,
		"pParams":   map[string]any{},
	}, nil
}

// BuildGetHostsTagsRequest builds the payload for HostTagsApi.GetHostsTags.
// Callers must verify every hostID exists before calling KSC: live KSC Linux
// 17.0.0.3992 crashes kladminserver_srv on a nonexistent host GUID.
func BuildGetHostsTagsRequest(hostIDs []string) (map[string]any, error) {
	out := make([]string, len(hostIDs))
	for i, id := range hostIDs {
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("kscapi: hostID[%d] is empty", i)
		}
		out[i] = id
	}
	return map[string]any{
		"pArrHostIds": out,
		"pParams":     map[string]any{},
	}, nil
}

// BuildListGetAllTagsRequest builds the payload for <ListTagID>.ListTags.GetAllTags.
func BuildListGetAllTagsRequest(includeVirtualServers *bool) map[string]any {
	params := map[string]any{}
	if includeVirtualServers != nil {
		params[AttrTagIncludeVS] = *includeVirtualServers
	}
	return map[string]any{"pParams": params}
}

// BuildListAddTagRequest builds the payload for <ListTagID>.ListTags.AddTag.
func BuildListAddTagRequest(tagValue string) (map[string]any, error) {
	if strings.TrimSpace(tagValue) == "" {
		return nil, fmt.Errorf("kscapi: tagValue is required")
	}
	return map[string]any{
		"szwTagValue": tagValue,
		"pParams":     map[string]any{},
	}, nil
}

// BuildListDeleteTags2Request builds the payload for <ListTagID>.ListTags.DeleteTags2.
func BuildListDeleteTags2Request(tagValues []string) (map[string]any, error) {
	out := make([]string, len(tagValues))
	for i, t := range tagValues {
		if strings.TrimSpace(t) == "" {
			return nil, fmt.Errorf("kscapi: tagValues[%d] is empty", i)
		}
		out[i] = t
	}
	return map[string]any{
		"pTagValue": out,
		"pParams":   map[string]any{},
	}, nil
}

// BuildListRenameTagRequest builds the payload for <ListTagID>.ListTags.RenameTag.
func BuildListRenameTagRequest(oldTag, newTag string) (map[string]any, error) {
	if strings.TrimSpace(oldTag) == "" || strings.TrimSpace(newTag) == "" {
		return nil, fmt.Errorf("kscapi: oldTag and newTag are required")
	}
	return map[string]any{
		"szwOldTagValue": oldTag,
		"szwNewTagValue": newTag,
		"pParams":        map[string]any{},
	}, nil
}

// BuildListGetTagsStringRequest builds the payload for HostsTags.ListTags.GetTags.
// Live KSC 17.0.0.3992 rejects an empty pIdArray with KLSTD 1187.
func BuildListGetTagsStringRequest(itemIDs []string) (map[string]any, error) {
	if len(itemIDs) == 0 {
		return nil, fmt.Errorf("kscapi: at least one itemID is required")
	}
	out := make([]string, len(itemIDs))
	for i, id := range itemIDs {
		if strings.TrimSpace(id) == "" {
			return nil, fmt.Errorf("kscapi: itemIDs[%d] is empty", i)
		}
		out[i] = id
	}
	return map[string]any{
		"pIdArray": out,
		"pParams":  map[string]any{},
	}, nil
}

// BuildListGetTagsIntRequest builds the payload for InventoryTags or UmdmDeviceTags GetTags.
// Live KSC 17.0.0.3992 rejects an empty pIdArray with KLSTD 1187.
func BuildListGetTagsIntRequest(itemIDs []int) (map[string]any, error) {
	if len(itemIDs) == 0 {
		return nil, fmt.Errorf("kscapi: at least one itemID is required")
	}
	out := make([]int, len(itemIDs))
	copy(out, itemIDs)
	return map[string]any{
		"pIdArray": out,
		"pParams":  map[string]any{},
	}, nil
}

// BuildListSetTagsRequest builds the payload for <ListTagID>.ListTags.SetTags,
// wrapping both item entries and tag entries in {"type":"params","value":{...}}
// as required by live KSC Linux 17.0.0.3992 (otherwise KLSTD 1192).
func BuildListSetTagsRequest(listID ListTagID, items []ListItemTagMutation, fullReplace bool) (map[string]any, error) {
	if !listID.Valid() {
		return nil, fmt.Errorf("kscapi: invalid ListTagID %q", listID)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("kscapi: at least one item mutation is required")
	}
	wireItems := make([]map[string]any, len(items))
	for i, item := range items {
		var wireID any
		if listID == ListTagHosts {
			if strings.TrimSpace(item.StringID) == "" || item.IntID != nil {
				return nil, fmt.Errorf("kscapi: item[%d] for %s requires non-empty StringID", i, listID)
			}
			wireID = item.StringID
		} else {
			if item.IntID == nil || item.StringID != "" {
				return nil, fmt.Errorf("kscapi: item[%d] for %s requires IntID", i, listID)
			}
			wireID = *item.IntID
		}
		wireTags := make([]map[string]any, len(item.Changes))
		for j, ch := range item.Changes {
			if strings.TrimSpace(ch.Value) == "" {
				return nil, fmt.Errorf("kscapi: item[%d].Changes[%d].Value is required", i, j)
			}
			wireTags[j] = wrapParams(map[string]any{
				AttrTagValue: ch.Value,
				AttrTagSet:   ch.Set,
			})
		}
		wireItems[i] = wrapParams(map[string]any{
			AttrTagItemID: wireID,
			AttrTagTags:   wireTags,
		})
	}
	return map[string]any{
		"pListItemsTags": wireItems,
		"pParams": map[string]any{
			AttrTagFullReplace: fullReplace,
		},
	}, nil
}

// BuildTagRuleUpdateRequest builds the payload for HostTagsRulesApi.UpdateRule.
// Rejects empty TagValue, DisplayName, or Query (live returns KLSTD 1187 / KLPAR 1044).
func BuildTagRuleUpdateRequest(in HostTagRuleInput) (map[string]any, error) {
	if strings.TrimSpace(in.TagValue) == "" {
		return nil, fmt.Errorf("kscapi: TagValue is required")
	}
	if strings.TrimSpace(in.DisplayName) == "" {
		return nil, fmt.Errorf("kscapi: DisplayName is required")
	}
	if strings.TrimSpace(in.Query) == "" {
		return nil, fmt.Errorf("kscapi: Query is required")
	}
	info := map[string]any{
		AttrTagRuleDN:      in.DisplayName,
		AttrTagRuleEnabled: in.Enabled,
		AttrTagRuleQuery:   in.Query,
	}
	if in.Custom != nil {
		info[AttrTagRuleCustom] = wrapParams(in.Custom)
	}
	return map[string]any{
		"szwTagValue": in.TagValue,
		"pRuleInfo":   info,
	}, nil
}

// BuildTagRuleGetRequest builds the payload for HostTagsRulesApi.GetRule.
func BuildTagRuleGetRequest(tagValue string) (map[string]any, error) {
	if strings.TrimSpace(tagValue) == "" {
		return nil, fmt.Errorf("kscapi: tagValue is required")
	}
	return map[string]any{"szwTagValue": tagValue}, nil
}

// BuildTagRuleDeleteRequest builds the payload for HostTagsRulesApi.DeleteRule.
func BuildTagRuleDeleteRequest(tagValue string) (map[string]any, error) {
	if strings.TrimSpace(tagValue) == "" {
		return nil, fmt.Errorf("kscapi: tagValue is required")
	}
	return map[string]any{"szwTagValue": tagValue}, nil
}

// BuildTagRuleListRequest builds the payload for HostTagsRulesApi.GetRules.
// Passing nil or empty fields returns all rule attributes on KSC Linux 17.0.0.3992.
func BuildTagRuleListRequest(fields []string) map[string]any {
	if fields == nil {
		fields = []string{}
	} else {
		cp := make([]string, len(fields))
		copy(cp, fields)
		fields = cp
	}
	return map[string]any{"pFields2ReturnArray": fields}
}

// BuildTagRuleExecuteRequest builds the payload for HostTagsRulesApi.ExecuteRule.
func BuildTagRuleExecuteRequest(tagValue string) (map[string]any, error) {
	if strings.TrimSpace(tagValue) == "" {
		return nil, fmt.Errorf("kscapi: tagValue is required")
	}
	return map[string]any{"szwTagValue": tagValue}, nil
}

// BuildTagRuleCancelActionRequest builds the payload for HostTagsRulesApi.CancelAsyncAction.
func BuildTagRuleCancelActionRequest(actionGUID string) (map[string]any, error) {
	if strings.TrimSpace(actionGUID) == "" {
		return nil, fmt.Errorf("kscapi: actionGUID is required")
	}
	return map[string]any{"wstrActionGuid": actionGUID}, nil
}

// BuildCustomParamsGetSettingsRequest builds the payload for CustomParams.GetSettingsAndParams.
func BuildCustomParamsGetSettingsRequest(osType CustomParamOSType) (map[string]any, error) {
	if osType != CustomParamOSTypeAndroid && osType != CustomParamOSTypeIOS {
		return nil, fmt.Errorf("kscapi: invalid CustomParams OS type %d", osType)
	}
	return map[string]any{"nOsType": int(osType)}, nil
}

// BuildCustomParamsSetSettingsRequest builds the payload for CustomParams.SetSettingsAndParams,
// wrapping each parameter definition and select option in {"type":"params","value":{...}}.
func BuildCustomParamsSetSettingsRequest(osType CustomParamOSType, settings CustomParamsSettings, params []CustomParamDef) (map[string]any, error) {
	if osType != CustomParamOSTypeAndroid && osType != CustomParamOSTypeIOS {
		return nil, fmt.Errorf("kscapi: invalid CustomParams OS type %d", osType)
	}
	if settings.ControlModes < 0 || settings.ControlModes > (CustomParamControlBYOD|CustomParamControlPO|CustomParamControlDO) {
		return nil, fmt.Errorf("kscapi: invalid control_modes bitmask %d", settings.ControlModes)
	}
	wireParams := make([]map[string]any, len(params))
	for i, p := range params {
		if strings.TrimSpace(p.Name) == "" {
			return nil, fmt.Errorf("kscapi: params[%d].Name is required", i)
		}
		if p.Type != CustomParamTypeText && p.Type != CustomParamTypeSelect {
			return nil, fmt.Errorf("kscapi: params[%d] invalid type %d", i, p.Type)
		}
		val := map[string]any{
			"name":         p.Name,
			"is_important": p.IsImportant,
			"type":         int(p.Type),
		}
		if p.ID != nil {
			val["id"] = *p.ID
		}
		if p.Type == CustomParamTypeSelect {
			opts := make([]map[string]any, len(p.SelectOptions))
			for j, opt := range p.SelectOptions {
				if strings.TrimSpace(opt.Name) == "" {
					return nil, fmt.Errorf("kscapi: params[%d].SelectOptions[%d].Name is required", i, j)
				}
				oval := map[string]any{
					"name":     opt.Name,
					"priority": opt.Priority,
				}
				if opt.ID != nil {
					oval["id"] = *opt.ID
				}
				opts[j] = wrapParams(oval)
			}
			val["select_options"] = opts
		}
		wireParams[i] = wrapParams(val)
	}
	return map[string]any{
		"nOsType":   int(osType),
		"pSettings": settings,
		"pParams":   wireParams,
	}, nil
}

// BuildCustomParamsGetValuesRequest builds the payload for CustomParams.GetValues.
// Live KSC Linux 17.0.0.3992 rejects deviceID <= 0 with KLSTD 1187.
func BuildCustomParamsGetValuesRequest(deviceID int) (map[string]any, error) {
	if deviceID <= 0 {
		return nil, fmt.Errorf("kscapi: deviceID must be positive")
	}
	return map[string]any{"nDeviceId": deviceID}, nil
}

// BuildCustomParamsSetValuesRequest builds the payload for CustomParams.SetValues.
func BuildCustomParamsSetValuesRequest(deviceID int, values []CustomParamValue) (map[string]any, error) {
	if deviceID <= 0 {
		return nil, fmt.Errorf("kscapi: deviceID must be positive")
	}
	wireValues := make([]map[string]any, len(values))
	for i, v := range values {
		if v.CustomParamID <= 0 {
			return nil, fmt.Errorf("kscapi: values[%d].CustomParamID must be positive", i)
		}
		wireValues[i] = wrapParams(map[string]any{
			"custom_param_id":  v.CustomParamID,
			"text_value":       v.TextValue,
			"select_option_id": v.SelectOptionID,
		})
	}
	return map[string]any{
		"nDeviceId": deviceID,
		"pValues":   wireValues,
	}, nil
}

// --- Response decoders ---

// DecodeHostTags decodes the PxgRetVal of HostTagsApi.GetHostTags.
func DecodeHostTags(pxgRetVal jsontext.Value) ([]HostTag, error) {
	items, err := decodeWrappedParamsArray(pxgRetVal)
	if err != nil {
		return nil, err
	}
	tags := make([]HostTag, 0, len(items))
	for _, m := range items {
		val, _, err := optionalString(m[AttrHostTagValue])
		if err != nil || val == nil {
			return nil, ErrMalformedResponse
		}
		byProduct, err := optionalBool(m[AttrHostTagSetByProduct])
		if err != nil {
			return nil, err
		}
		byRule, err := optionalBool(m[AttrHostTagSetByRule])
		if err != nil {
			return nil, err
		}
		tags = append(tags, HostTag{
			Value:        *val,
			SetByProduct: byProduct != nil && *byProduct,
			SetByRule:    byRule != nil && *byRule,
		})
	}
	return tags, nil
}

// DecodeHostsTags decodes the PxgRetVal of HostTagsApi.GetHostsTags.
func DecodeHostsTags(pxgRetVal jsontext.Value) ([]HostTagEntry, error) {
	items, err := decodeWrappedParamsArray(pxgRetVal)
	if err != nil {
		return nil, err
	}
	entries := make([]HostTagEntry, 0, len(items))
	for _, m := range items {
		hostID, _, err := optionalString(m[AttrHostTagHostID])
		if err != nil || hostID == nil || *hostID == "" {
			return nil, ErrMalformedResponse
		}
		val, _, err := optionalString(m[AttrHostTagValue])
		if err != nil || val == nil {
			return nil, ErrMalformedResponse
		}
		byProduct, err := optionalBool(m[AttrHostTagSetByProduct])
		if err != nil {
			return nil, err
		}
		byRule, err := optionalBool(m[AttrHostTagSetByRule])
		if err != nil {
			return nil, err
		}
		entries = append(entries, HostTagEntry{
			HostID:       *hostID,
			Value:        *val,
			SetByProduct: byProduct != nil && *byProduct,
			SetByRule:    byRule != nil && *byRule,
		})
	}
	return entries, nil
}

// DecodeListAllTags decodes the PxgRetVal of <ListTagID>.ListTags.GetAllTags.
func DecodeListAllTags(pxgRetVal jsontext.Value) ([]string, error) {
	if len(pxgRetVal) == 0 {
		return nil, ErrMissingPxgRetVal
	}
	if pxgRetVal.Kind() == 'n' {
		return []string{}, nil
	}
	var tags []string
	if err := json.Unmarshal(pxgRetVal, &tags); err != nil {
		return nil, ErrMalformedResponse
	}
	if tags == nil {
		return []string{}, nil
	}
	return tags, nil
}

// DecodeListTags decodes the PxgRetVal of <ListTagID>.ListTags.GetTags.
// For HostsTags, KLTAGS_ITEM_ID must be a string; for InventoryTags and
// UmdmDeviceTags, KLTAGS_ITEM_ID must be an integer.
func DecodeListTags(listID ListTagID, pxgRetVal jsontext.Value) ([]ListItemTags, error) {
	if !listID.Valid() {
		return nil, fmt.Errorf("kscapi: invalid ListTagID %q", listID)
	}
	items, err := decodeWrappedParamsArray(pxgRetVal)
	if err != nil {
		return nil, err
	}
	out := make([]ListItemTags, 0, len(items))
	for _, m := range items {
		var entry ListItemTags
		if listID == ListTagHosts {
			id, _, err := optionalString(m[AttrTagItemID])
			if err != nil || id == nil || *id == "" {
				return nil, ErrMalformedResponse
			}
			entry.StringID = *id
		} else {
			id, err := optionalInt(m[AttrTagItemID])
			if err != nil || id == nil {
				return nil, ErrMalformedResponse
			}
			entry.IntID = id
		}
		rawTags := m[AttrTagTags]
		if len(rawTags) == 0 || rawTags.Kind() == 'n' {
			entry.Tags = []string{}
		} else {
			var tags []string
			if err := json.Unmarshal(rawTags, &tags); err != nil {
				return nil, ErrMalformedResponse
			}
			if tags == nil {
				tags = []string{}
			}
			entry.Tags = tags
		}
		out = append(out, entry)
	}
	return out, nil
}

// DecodeHostTagRules decodes the PxgRetVal of HostTagsRulesApi.GetRules.
// Live KSC Linux 17.0.0.3992 returns {"PxgRetVal": null} when no rules exist.
func DecodeHostTagRules(pxgRetVal jsontext.Value) ([]HostTagRule, error) {
	if len(pxgRetVal) == 0 {
		return nil, ErrMissingPxgRetVal
	}
	if pxgRetVal.Kind() == 'n' {
		return []HostTagRule{}, nil
	}
	var container struct {
		Rules jsontext.Value `json:"KLHST_HTR_Rules"`
	}
	if err := json.Unmarshal(pxgRetVal, &container); err != nil {
		return nil, ErrMalformedResponse
	}
	if len(container.Rules) == 0 || container.Rules.Kind() == 'n' {
		return []HostTagRule{}, nil
	}
	items, err := decodeWrappedParamsArray(container.Rules)
	if err != nil {
		return nil, err
	}
	rules := make([]HostTagRule, 0, len(items))
	for _, m := range items {
		rule, err := decodeHostTagRuleMap(m)
		if err != nil {
			return nil, err
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

// DecodeHostTagRule decodes the PxgRetVal of HostTagsRulesApi.GetRule.
// Returns found=false without error when KSC returns {"PxgRetVal": null}.
func DecodeHostTagRule(pxgRetVal jsontext.Value) (rule HostTagRule, found bool, err error) {
	if len(pxgRetVal) == 0 {
		return HostTagRule{}, false, ErrMissingPxgRetVal
	}
	if pxgRetVal.Kind() == 'n' {
		return HostTagRule{}, false, nil
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(pxgRetVal, &m); err != nil || m == nil {
		return HostTagRule{}, false, ErrMalformedResponse
	}
	rule, err = decodeHostTagRuleMap(m)
	if err != nil {
		return HostTagRule{}, false, err
	}
	return rule, true, nil
}

// DecodeExecuteRuleActionGUID decodes the raw HTTP body of HostTagsRulesApi.ExecuteRule.
// Unlike HostGroup.RemoveGroup (strActionGuid), ExecuteRule returns top-level wstrActionGuid.
func DecodeExecuteRuleActionGUID(body []byte) (string, error) {
	var wire *struct {
		Error      jsontext.Value `json:"PxgError"`
		ActionGUID jsontext.Value `json:"wstrActionGuid"`
	}
	if err := json.Unmarshal(body, &wire); err != nil || wire == nil {
		return "", ErrMalformedResponse
	}
	if len(wire.Error) != 0 {
		var native *PxgError
		if err := json.Unmarshal(wire.Error, &native); err != nil || native == nil {
			return "", ErrMalformedResponse
		}
		return "", &TransportError{Method: MethodTagRuleExecute, Phase: "request", PxgError: native, Err: ErrUnexpectedStatus}
	}
	guid, present, isNull, err := decodeAttribute[string](wire.ActionGUID)
	if err != nil || !present || isNull || guid == "" {
		return "", ErrMalformedResponse
	}
	return guid, nil
}

// DecodeCustomParamsSettingsAndParams decodes the raw HTTP body of
// CustomParams.GetSettingsAndParams, which returns top-level pSettings and pParams
// with no PxgRetVal wrapper.
func DecodeCustomParamsSettingsAndParams(body []byte) (CustomParamsConfig, error) {
	var wire *struct {
		Error    jsontext.Value `json:"PxgError"`
		Settings jsontext.Value `json:"pSettings"`
		Params   jsontext.Value `json:"pParams"`
	}
	if err := json.Unmarshal(body, &wire); err != nil || wire == nil {
		return CustomParamsConfig{}, ErrMalformedResponse
	}
	if len(wire.Error) != 0 {
		var native *PxgError
		if err := json.Unmarshal(wire.Error, &native); err != nil || native == nil {
			return CustomParamsConfig{}, ErrMalformedResponse
		}
		return CustomParamsConfig{}, &TransportError{Method: MethodCustomParamsGetSettings, Phase: "request", PxgError: native, Err: ErrUnexpectedStatus}
	}
	if len(wire.Settings) == 0 || wire.Settings.Kind() != '{' {
		return CustomParamsConfig{}, ErrMalformedResponse
	}
	var cfg CustomParamsConfig
	if err := json.Unmarshal(wire.Settings, &cfg.Settings); err != nil {
		return CustomParamsConfig{}, ErrMalformedResponse
	}
	if len(wire.Params) == 0 || wire.Params.Kind() == 'n' {
		cfg.Params = []CustomParamDef{}
		return cfg, nil
	}
	rawItems, err := decodeWrappedParamsArray(wire.Params)
	if err != nil {
		return CustomParamsConfig{}, err
	}
	cfg.Params = make([]CustomParamDef, 0, len(rawItems))
	for _, m := range rawItems {
		def, err := decodeCustomParamDef(m)
		if err != nil {
			return CustomParamsConfig{}, err
		}
		cfg.Params = append(cfg.Params, def)
	}
	return cfg, nil
}

// DecodeCustomParamValues decodes the PxgRetVal of CustomParams.GetValues.
func DecodeCustomParamValues(pxgRetVal jsontext.Value) ([]CustomParamValue, error) {
	items, err := decodeWrappedParamsArray(pxgRetVal)
	if err != nil {
		return nil, err
	}
	values := make([]CustomParamValue, 0, len(items))
	for _, m := range items {
		paramID, err := optionalInt(m["custom_param_id"])
		if err != nil || paramID == nil {
			return nil, ErrMalformedResponse
		}
		textVal, _, err := optionalString(m["text_value"])
		if err != nil {
			return nil, err
		}
		optID, err := optionalInt(m["select_option_id"])
		if err != nil {
			return nil, err
		}
		v := CustomParamValue{
			CustomParamID:  *paramID,
			SelectOptionID: -1,
		}
		if textVal != nil {
			v.TextValue = *textVal
		}
		if optID != nil {
			v.SelectOptionID = *optID
		}
		values = append(values, v)
	}
	return values, nil
}

// --- internal helpers ---

func decodeWrappedParamsArray(raw jsontext.Value) ([]map[string]jsontext.Value, error) {
	if len(raw) == 0 {
		return nil, ErrMissingPxgRetVal
	}
	if raw.Kind() == 'n' {
		return []map[string]jsontext.Value{}, nil
	}
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	if tok, err := dec.ReadToken(); err != nil || tok.Kind() != '[' {
		return nil, ErrMalformedResponse
	}
	var out []map[string]jsontext.Value
	for dec.PeekKind() != ']' {
		var item struct {
			Type  string                    `json:"type"`
			Value map[string]jsontext.Value `json:"value"`
		}
		if err := json.UnmarshalDecode(dec, &item); err != nil || item.Type != "params" || item.Value == nil {
			return nil, ErrMalformedResponse
		}
		out = append(out, item.Value)
	}
	if out == nil {
		out = []map[string]jsontext.Value{}
	}
	return out, nil
}

func decodeHostTagRuleMap(m map[string]jsontext.Value) (HostTagRule, error) {
	var r HostTagRule
	if s, _, err := optionalString(m[AttrTagRuleValue]); err != nil {
		return HostTagRule{}, err
	} else if s != nil {
		r.TagValue = *s
	}
	if s, _, err := optionalString(m[AttrTagRuleDN]); err != nil {
		return HostTagRule{}, err
	} else if s != nil {
		r.DisplayName = *s
	}
	if b, err := optionalBool(m[AttrTagRuleEnabled]); err != nil {
		return HostTagRule{}, err
	} else {
		r.Enabled = b
	}
	if s, _, err := optionalString(m[AttrTagRuleQuery]); err != nil {
		return HostTagRule{}, err
	} else if s != nil {
		r.Query = *s
	}
	if raw := m[AttrTagRuleCustom]; len(raw) != 0 && raw.Kind() != 'n' {
		var wrapped struct {
			Type  string         `json:"type"`
			Value jsontext.Value `json:"value"`
		}
		if err := json.Unmarshal(raw, &wrapped); err != nil || wrapped.Type != "params" || len(wrapped.Value) == 0 || wrapped.Value.Kind() != '{' {
			return HostTagRule{}, ErrMalformedResponse
		}
		r.Custom = wrapped.Value
	}
	return r, nil
}

func decodeCustomParamDef(m map[string]jsontext.Value) (CustomParamDef, error) {
	var def CustomParamDef
	var err error
	if def.ID, err = optionalInt(m["id"]); err != nil {
		return CustomParamDef{}, err
	}
	name, _, err := optionalString(m["name"])
	if err != nil || name == nil {
		return CustomParamDef{}, ErrMalformedResponse
	}
	def.Name = *name
	if imp, err := optionalBool(m["is_important"]); err != nil {
		return CustomParamDef{}, err
	} else if imp != nil {
		def.IsImportant = *imp
	}
	typ, err := optionalInt(m["type"])
	if err != nil || typ == nil {
		return CustomParamDef{}, ErrMalformedResponse
	}
	def.Type = CustomParamType(*typ)
	if osTyp, err := optionalInt(m["os_type"]); err != nil {
		return CustomParamDef{}, err
	} else if osTyp != nil {
		v := CustomParamOSType(*osTyp)
		def.OSType = &v
	}
	if rawOpts := m["select_options"]; len(rawOpts) != 0 && rawOpts.Kind() != 'n' {
		optMaps, err := decodeWrappedParamsArray(rawOpts)
		if err != nil {
			return CustomParamDef{}, err
		}
		def.SelectOptions = make([]CustomParamOption, 0, len(optMaps))
		for _, om := range optMaps {
			var opt CustomParamOption
			if opt.ID, err = optionalInt(om["id"]); err != nil {
				return CustomParamDef{}, err
			}
			oname, _, err := optionalString(om["name"])
			if err != nil || oname == nil {
				return CustomParamDef{}, ErrMalformedResponse
			}
			opt.Name = *oname
			if prio, err := optionalInt(om["priority"]); err != nil {
				return CustomParamDef{}, err
			} else if prio != nil {
				opt.Priority = *prio
			}
			def.SelectOptions = append(def.SelectOptions, opt)
		}
	}
	return def, nil
}
