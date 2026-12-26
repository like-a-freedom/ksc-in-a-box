package kscapi

import (
	"bytes"
	"encoding/binary"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"math"
	"net/netip"
	"slices"
	"strings"
)

// KSC OpenAPI v1.0 method paths for HostMoveRules, ScanDiapasons,
// NlaDefinedNetworks, SubnetMasks, and AdHosts.
// Verified present via Limits.IsMethodPresent on KSC Linux 17.0.0.3992.
// Kept in this file so constants.go stays untouched until integration.
const (
	MethodHostMoveAddRule         = "/api/v1.0/HostMoveRules.AddRule"
	MethodHostMoveUpdateRule      = "/api/v1.0/HostMoveRules.UpdateRule"
	MethodHostMoveUpdateRules     = "/api/v1.0/HostMoveRules.UpdateRules"
	MethodHostMoveDeleteRule      = "/api/v1.0/HostMoveRules.DeleteRule"
	MethodHostMoveSetRulesOrder   = "/api/v1.0/HostMoveRules.SetRulesOrder"
	MethodHostMoveGetRule         = "/api/v1.0/HostMoveRules.GetRule"
	MethodHostMoveGetRules        = "/api/v1.0/HostMoveRules.GetRules"
	MethodHostMoveExecuteRulesNow = "/api/v1.0/HostMoveRules.ExecuteRulesNow"

	MethodScanAddDiapason    = "/api/v1.0/ScanDiapasons.AddDiapason"
	MethodScanUpdateDiapason = "/api/v1.0/ScanDiapasons.UpdateDiapason"
	MethodScanRemoveDiapason = "/api/v1.0/ScanDiapasons.RemoveDiapason"
	MethodScanGetDiapason    = "/api/v1.0/ScanDiapasons.GetDiapason"
	MethodScanGetDiapasons   = "/api/v1.0/ScanDiapasons.GetDiapasons"
	MethodScanNotifyDpnsTask = "/api/v1.0/ScanDiapasons.NotifyDpnsTask"

	MethodNlaAddNetwork      = "/api/v1.0/NlaDefinedNetworks.AddNetwork"
	MethodNlaSetNetworkInfo  = "/api/v1.0/NlaDefinedNetworks.SetNetworkInfo"
	MethodNlaGetNetworkInfo  = "/api/v1.0/NlaDefinedNetworks.GetNetworkInfo"
	MethodNlaGetNetworksList = "/api/v1.0/NlaDefinedNetworks.GetNetworksList"
	MethodNlaDeleteNetwork   = "/api/v1.0/NlaDefinedNetworks.DeleteNetwork"

	MethodSubnetCreate = "/api/v1.0/SubnetMasks.CreateSubnet"
	MethodSubnetModify = "/api/v1.0/SubnetMasks.ModifySubnet"
	MethodSubnetDelete = "/api/v1.0/SubnetMasks.DeleteSubnet"

	MethodAdHostsGetChildComputers = "/api/v1.0/AdHosts.GetChildComputers"
	MethodAdHostsGetChildOUs       = "/api/v1.0/AdHosts.GetChildOUs"
	MethodAdHostsGetOU             = "/api/v1.0/AdHosts.GetOU"
	MethodAdHostsUpdateOU          = "/api/v1.0/AdHosts.UpdateOU"
	MethodAdHostsFindAdGroups      = "/api/v1.0/AdHosts.FindAdGroups"
	MethodAdHostsGetChildComputer  = "/api/v1.0/AdHosts.GetChildComputer"
	MethodAdHostsAddOU             = "/api/v1.0/AdHosts.AddOU"
	MethodAdHostsRemoveOU          = "/api/v1.0/AdHosts.RemoveOU"
)

// Attribute names for HostMoveRules, ScanDiapasons, NlaDefinedNetworks, and AdHosts.
const (
	AttrMoveRuleID         = "KLHST_MR_ID"
	AttrMoveRuleGroup      = "KLHST_MR_Group"
	AttrMoveRuleName       = "KLHST_MR_DN"
	AttrMoveRuleEnabled    = "KLHST_MR_Enabled"
	AttrMoveRuleAutoDelete = "KLHST_MR_AutoDelete"
	AttrMoveRuleOptions    = "KLHST_MR_Options"
	AttrMoveRuleType       = "KLHST_MR_Type"
	AttrMoveRuleQuery      = "KLHST_MR_Query"
	AttrMoveRuleCustom     = "KLHST_MR_Custom"
	AttrMoveRuleSpecial    = "KLHST_MR_SPECIAL"

	AttrDiapasonID          = "KLDPNS_ID"
	AttrDiapasonName        = "KLDPNS_DN"
	AttrDiapasonLifetime    = "KLDPNS_LF"
	AttrDiapasonScanEnabled = "KLDPNS_ScanEnabled"
	AttrDiapasonIntervals   = "KLDPNS_ILS"
	AttrIntervalIsSubnet    = "KLDPNS_IL_ISSUBNET"
	AttrIntervalMaskOrLow   = "KLDPNS_IL_MASKORLOW"
	AttrIntervalSubnetOrHi  = "KLDPNS_IL_SUBNETORHI"

	AttrNlaNetworkID        = "NLANTWK_NETWORK_ID"
	AttrNlaNetworkName      = "NLANTWK_NETWORK_NAME"
	AttrNlaEnableAutoUA     = "NLANTWK_ENABLE_AUTOUA"
	AttrNlaNetworkLocations = "NLANTWK_NETWORK_LOCATIONS"

	AttrAdID                = "adhst_id"
	AttrAdParentID          = "adhst_idParent"
	AttrAdBinOU             = "adhst_binOu"
	AttrAdObjectName        = "adhst_idComputer"
	AttrAdHostsNum          = "adhst_hostsNum"
	AttrAdChildSubunitsNum  = "adhst_childSubunitsNum"
	AttrAdEnableScan        = "adhst_enable_ad_scan"
	AttrAdGroups            = "adhst_adgroups"
	AttrAdGroupID           = "adhst_adgroup_id"
	AttrAdGroupDN           = "adhst_adgroup_distinguished_name"
	AttrAdGroupName         = "adhst_adgroup_name"
	AttrAdGroupSAMName      = "adhst_adgroup_sam_name"
	maxAccessorLifetimeSecs = 7200
)

// DefaultHostMoveRuleFields lists standard HostMoveRules attributes.
var DefaultHostMoveRuleFields = []string{
	AttrMoveRuleID,
	AttrMoveRuleGroup,
	AttrMoveRuleName,
	AttrMoveRuleEnabled,
	AttrMoveRuleAutoDelete,
	AttrMoveRuleOptions,
	AttrMoveRuleType,
	AttrMoveRuleQuery,
}

// DefaultDiapasonFields lists ScanDiapasons attributes supported by GetDiapason.
// Note: KSC Linux 17.0.0.3992 silently omits KLDPNS_ILS from GetDiapasons.
var DefaultDiapasonFields = []string{
	AttrDiapasonID,
	AttrDiapasonName,
	AttrDiapasonLifetime,
	AttrDiapasonScanEnabled,
	AttrDiapasonIntervals,
}

// DefaultAdChildOUFields lists AD OU attributes accepted by AdHosts.GetChildOUs.
// Note: KSC Linux 17.0.0.3992 rejects adhst_enable_ad_scan in GetChildOUs with KLSTD 1187.
var DefaultAdChildOUFields = []string{
	AttrAdID,
	AttrAdParentID,
	AttrAdObjectName,
	AttrAdBinOU,
	AttrAdHostsNum,
	AttrAdChildSubunitsNum,
}

// DefaultAdOUFields lists AD OU attributes accepted by AdHosts.GetOU.
var DefaultAdOUFields = []string{
	AttrAdID,
	AttrAdParentID,
	AttrAdObjectName,
	AttrAdBinOU,
	AttrAdHostsNum,
	AttrAdChildSubunitsNum,
	AttrAdEnableScan,
}

// DefaultAdGroupFields lists AD group attributes returned by AdHosts.FindAdGroups.
var DefaultAdGroupFields = []string{
	AttrAdGroupID,
	AttrAdGroupDN,
	AttrAdGroupName,
	AttrAdGroupSAMName,
}

// HostMoveRule represents a decoded HostMoveRules entry.
type HostMoveRule struct {
	ID         *int
	GroupID    *int
	Name       *string
	Enabled    *bool
	AutoDelete *bool
	Options    *int
	Type       *int
	Query      *string
	Custom     jsontext.Value
	Special    jsontext.Value
}

// HostMoveRuleInput contains validated attributes for AddRule / UpdateRule.
type HostMoveRuleInput struct {
	ID         *int
	GroupID    *int
	Name       *string
	Enabled    *bool
	AutoDelete *bool
	Options    *int
	Type       *int
	Query      *string
	Custom     map[string]any
}

// ScanInterval represents one item inside KLDPNS_ILS.
// Wire IPv4 values use network byte order interpreted as a little-endian uint32
// (for example, a /24 netmask is 16777215 / 0x00ffffff).
type ScanInterval struct {
	IsSubnet   bool
	MaskOrLow  uint32
	SubnetOrHi uint32
}

// ScanDiapason represents a decoded ScanDiapasons record.
type ScanDiapason struct {
	ID          *int
	Name        *string
	LifetimeSec *int
	ScanEnabled *bool
	Intervals   []ScanInterval
}

// ScanDiapasonInput contains attributes for AddDiapason / UpdateDiapason.
type ScanDiapasonInput struct {
	Name        *string
	LifetimeSec *int
	ScanEnabled *bool
	Intervals   []ScanInterval
}

// ScanDiapasonWriteResult holds the AddDiapason or UpdateDiapason result along
// with any rejected intervals reported in pInvalidIntervals.KLDPNS_ILS.
type ScanDiapasonWriteResult struct {
	ID               int
	Updated          bool
	InvalidIntervals []ScanInterval
}

// NlaNetwork represents a decoded NlaDefinedNetworks record.
type NlaNetwork struct {
	ID           int
	Name         string
	EnableAutoUA *bool
	Locations    []string
}

// NlaNetworkInput contains validated fields for NlaDefinedNetworks.SetNetworkInfo.
type NlaNetworkInput struct {
	ID           int
	Name         *string
	EnableAutoUA *bool
	Locations    []string
}

// SubnetSettings contains validated fields for SubnetMasks.CreateSubnet / ModifySubnet.
type SubnetSettings struct {
	IPAddress *uint32
	Mask      *uint32
	Name      *string
	Comment   *string
}

// AdOU represents a decoded Active Directory OU record.
// Note: KSC Linux 17.0.0.3992 returns adhst_enable_ad_scan as a JSON bool on GetOU.
type AdOU struct {
	ID               *int
	ParentID         *int
	ObjectName       *string
	BinOU            jsontext.Value
	HostsNum         *int
	ChildSubunitsNum *int
	EnableAdScan     *bool
}

// AdComputer represents a decoded Active Directory computer record.
type AdComputer struct {
	ID         *int
	ParentID   *int
	ObjectName *string
	HostName   *string
	Display    *string
	GroupID    *int
	StatusID   *int
	AdGroups   jsontext.Value
}

// AdGroup represents a decoded Active Directory group record.
type AdGroup struct {
	ID                *int
	DistinguishedName *string
	Name              *string
	SAMName           *string
}

// AdGroupOrderField configures one sort key for AdHosts.FindAdGroups.
type AdGroupOrderField struct {
	Name string
	Asc  bool
}

// AdGroupIterator holds the dual return payload of AdHosts.FindAdGroups.
// Note: KSC Linux 17.0.0.3992 allocates a live ChunkAccessor even when Count == 0.
type AdGroupIterator struct {
	Count    int
	Accessor string
}

// EncodeIPv4LittleEndian converts an IPv4 address into KSC's wire uint32 format
// (network bytes stored as a little-endian unsigned 32-bit integer).
func EncodeIPv4LittleEndian(addr netip.Addr) (uint32, error) {
	if !addr.Is4() {
		return 0, fmt.Errorf("%w: expected IPv4 address", ErrMalformedResponse)
	}
	b := addr.As4()
	return binary.LittleEndian.Uint32(b[:]), nil
}

// DecodeIPv4LittleEndian converts KSC's wire uint32 IPv4 value back to netip.Addr.
func DecodeIPv4LittleEndian(v uint32) netip.Addr {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], v)
	return netip.AddrFrom4(b)
}

// EncodeCIDR converts an IPv4 CIDR prefix into KSC wire subnet and mask uint32 values.
func EncodeCIDR(prefix netip.Prefix) (subnet, mask uint32, err error) {
	if !prefix.IsValid() || !prefix.Addr().Is4() {
		return 0, 0, fmt.Errorf("%w: expected valid IPv4 CIDR", ErrMalformedResponse)
	}
	bits := prefix.Bits()
	var maskBE uint32
	if bits > 0 {
		maskBE = ^uint32(0) << (32 - bits)
	}
	var mb [4]byte
	binary.BigEndian.PutUint32(mb[:], maskBE)
	mask = binary.LittleEndian.Uint32(mb[:])

	masked := prefix.Masked().Addr().As4()
	subnet = binary.LittleEndian.Uint32(masked[:])
	return subnet, mask, nil
}

func isValidLifetime(sec int) bool {
	return sec >= 1 && sec <= maxAccessorLifetimeSecs
}

func nonEmptyFieldList(fields []string) ([]string, error) {
	if len(fields) == 0 {
		return nil, fmt.Errorf("%w: field list must be non-empty", ErrMalformedResponse)
	}
	out := make([]string, len(fields))
	for i, f := range fields {
		if strings.TrimSpace(f) == "" {
			return nil, fmt.Errorf("%w: empty field name", ErrMalformedResponse)
		}
		out[i] = f
	}
	return out, nil
}

// --- HostMoveRules request builders ---

func BuildHostMoveGetRulesRequest(fields []string) (map[string]any, error) {
	f, err := nonEmptyFieldList(fields)
	if err != nil {
		return nil, err
	}
	return map[string]any{"pFields": f}, nil
}

func BuildHostMoveGetRuleRequest(ruleID int) (map[string]any, error) {
	if ruleID <= 0 {
		return nil, fmt.Errorf("%w: rule ID must be positive", ErrMalformedResponse)
	}
	return map[string]any{"nRule": ruleID}, nil
}

func encodeMoveRuleInfo(in HostMoveRuleInput, requireCreate bool) (map[string]any, error) {
	info := make(map[string]any)
	if in.ID != nil {
		if *in.ID <= 0 {
			return nil, fmt.Errorf("%w: rule ID must be positive", ErrMalformedResponse)
		}
		info[AttrMoveRuleID] = *in.ID
	}
	if in.Name != nil {
		if strings.TrimSpace(*in.Name) == "" {
			return nil, fmt.Errorf("%w: rule name must be non-empty", ErrMalformedResponse)
		}
		info[AttrMoveRuleName] = *in.Name
	} else if requireCreate {
		return nil, fmt.Errorf("%w: missing %s", ErrMalformedResponse, AttrMoveRuleName)
	}
	if in.GroupID != nil {
		if *in.GroupID < 0 {
			return nil, fmt.Errorf("%w: target group ID must be non-negative", ErrMalformedResponse)
		}
		info[AttrMoveRuleGroup] = *in.GroupID
	} else if requireCreate {
		return nil, fmt.Errorf("%w: missing %s", ErrMalformedResponse, AttrMoveRuleGroup)
	}
	if in.Options != nil {
		if *in.Options < 0 || *in.Options > 2 {
			return nil, fmt.Errorf("%w: rule options must be 0, 1, or 2", ErrMalformedResponse)
		}
		info[AttrMoveRuleOptions] = *in.Options
	} else if requireCreate {
		return nil, fmt.Errorf("%w: missing %s", ErrMalformedResponse, AttrMoveRuleOptions)
	}
	if in.Query != nil {
		if strings.TrimSpace(*in.Query) == "" {
			return nil, fmt.Errorf("%w: rule query must be non-empty", ErrMalformedResponse)
		}
		info[AttrMoveRuleQuery] = *in.Query
	} else if requireCreate {
		return nil, fmt.Errorf("%w: missing %s", ErrMalformedResponse, AttrMoveRuleQuery)
	}
	if in.Enabled != nil {
		info[AttrMoveRuleEnabled] = *in.Enabled
	}
	if in.AutoDelete != nil {
		info[AttrMoveRuleAutoDelete] = *in.AutoDelete
	}
	if in.Type != nil {
		if *in.Type < 0 || *in.Type > 3 {
			return nil, fmt.Errorf("%w: rule type must be 0..3", ErrMalformedResponse)
		}
		info[AttrMoveRuleType] = *in.Type
	}
	if in.Custom != nil {
		info[AttrMoveRuleCustom] = wrapParams(in.Custom)
	}
	if len(info) == 0 {
		return nil, fmt.Errorf("%w: empty rule update", ErrMalformedResponse)
	}
	return info, nil
}

func BuildHostMoveAddRuleRequest(in HostMoveRuleInput) (map[string]any, error) {
	info, err := encodeMoveRuleInfo(in, true)
	if err != nil {
		return nil, err
	}
	return map[string]any{"pRuleInfo": info}, nil
}

func BuildHostMoveUpdateRuleRequest(ruleID int, in HostMoveRuleInput) (map[string]any, error) {
	if ruleID <= 0 {
		return nil, fmt.Errorf("%w: rule ID must be positive", ErrMalformedResponse)
	}
	info, err := encodeMoveRuleInfo(in, false)
	if err != nil {
		return nil, err
	}
	return map[string]any{"nRule": ruleID, "pRuleInfo": info}, nil
}

func BuildHostMoveUpdateRulesRequest(rules []HostMoveRuleInput) (map[string]any, error) {
	if len(rules) == 0 {
		return nil, fmt.Errorf("%w: rules slice must be non-empty", ErrMalformedResponse)
	}
	encoded := make([]map[string]any, len(rules))
	for i, r := range rules {
		if r.ID == nil || *r.ID <= 0 {
			return nil, fmt.Errorf("%w: each rule update requires positive %s", ErrMalformedResponse, AttrMoveRuleID)
		}
		info, err := encodeMoveRuleInfo(r, false)
		if err != nil {
			return nil, err
		}
		encoded[i] = wrapParams(info)
	}
	return map[string]any{"pRulesInfo": encoded}, nil
}

func BuildHostMoveDeleteRuleRequest(ruleID int) (map[string]any, error) {
	if ruleID <= 0 {
		return nil, fmt.Errorf("%w: rule ID must be positive", ErrMalformedResponse)
	}
	return map[string]any{"nRule": ruleID}, nil
}

func BuildHostMoveSetRulesOrderRequest(ruleIDs []int) (map[string]any, error) {
	if len(ruleIDs) == 0 {
		return nil, fmt.Errorf("%w: rule ID order list must be non-empty", ErrMalformedResponse)
	}
	out := make([]int, len(ruleIDs))
	seen := make(map[int]struct{}, len(ruleIDs))
	for i, id := range ruleIDs {
		if id <= 0 {
			return nil, fmt.Errorf("%w: rule ID must be positive", ErrMalformedResponse)
		}
		if _, dup := seen[id]; dup {
			return nil, fmt.Errorf("%w: duplicate rule ID", ErrMalformedResponse)
		}
		seen[id] = struct{}{}
		out[i] = id
	}
	return map[string]any{"pRules": out}, nil
}

func BuildHostMoveExecuteRulesNowRequest(groupID int, ruleIDs []int, options int) (map[string]any, error) {
	if groupID < 0 || (options != 0 && options != 1) || len(ruleIDs) == 0 {
		return nil, fmt.Errorf("%w: invalid ExecuteRulesNow arguments", ErrMalformedResponse)
	}
	out := make([]int, len(ruleIDs))
	for i, id := range ruleIDs {
		if id <= 0 {
			return nil, fmt.Errorf("%w: rule ID must be positive", ErrMalformedResponse)
		}
		out[i] = id
	}
	return map[string]any{
		"nGroupId": groupID,
		"pRules":   out,
		"nOptions": options,
	}, nil
}

// --- ScanDiapasons request builders ---

func BuildScanGetDiapasonsRequest(fields []string, lifetimeSec int) (map[string]any, error) {
	f, err := nonEmptyFieldList(fields)
	if err != nil {
		return nil, err
	}
	if !isValidLifetime(lifetimeSec) {
		return nil, fmt.Errorf("%w: lifetimeSec must be 1..%d", ErrMalformedResponse, maxAccessorLifetimeSecs)
	}
	return map[string]any{
		"vecFieldsToReturn": f,
		"lMaxLifeTime":      lifetimeSec,
	}, nil
}

func BuildScanGetDiapasonRequest(id int, fields []string) (map[string]any, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: diapason ID must be positive", ErrMalformedResponse)
	}
	f, err := nonEmptyFieldList(fields)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"idDiapason": id,
		"pFields":    f,
	}, nil
}

func encodeScanIntervals(intervals []ScanInterval) ([]map[string]any, error) {
	out := make([]map[string]any, len(intervals))
	for i, it := range intervals {
		if it.IsSubnet {
			if err := validateSubnetMaskPair(it.SubnetOrHi, it.MaskOrLow); err != nil {
				return nil, err
			}
		}
		out[i] = wrapParams(map[string]any{
			AttrIntervalIsSubnet:   it.IsSubnet,
			AttrIntervalMaskOrLow:  int64(it.MaskOrLow),
			AttrIntervalSubnetOrHi: int64(it.SubnetOrHi),
		})
	}
	return out, nil
}

func encodeDiapasonInfo(in ScanDiapasonInput, requireCreate bool) (map[string]any, error) {
	info := make(map[string]any)
	if in.Name != nil {
		if strings.TrimSpace(*in.Name) == "" {
			return nil, fmt.Errorf("%w: diapason name must be non-empty", ErrMalformedResponse)
		}
		info[AttrDiapasonName] = *in.Name
	} else if requireCreate {
		return nil, fmt.Errorf("%w: missing %s", ErrMalformedResponse, AttrDiapasonName)
	}
	if in.LifetimeSec != nil {
		if *in.LifetimeSec <= 0 {
			return nil, fmt.Errorf("%w: %s must be positive", ErrMalformedResponse, AttrDiapasonLifetime)
		}
		info[AttrDiapasonLifetime] = *in.LifetimeSec
	} else if requireCreate {
		return nil, fmt.Errorf("%w: missing %s", ErrMalformedResponse, AttrDiapasonLifetime)
	}
	if in.ScanEnabled != nil {
		info[AttrDiapasonScanEnabled] = *in.ScanEnabled
	} else if requireCreate {
		return nil, fmt.Errorf("%w: missing %s", ErrMalformedResponse, AttrDiapasonScanEnabled)
	}
	if in.Intervals != nil {
		if len(in.Intervals) == 0 && requireCreate {
			return nil, fmt.Errorf("%w: %s must be non-empty", ErrMalformedResponse, AttrDiapasonIntervals)
		}
		encoded, err := encodeScanIntervals(in.Intervals)
		if err != nil {
			return nil, err
		}
		info[AttrDiapasonIntervals] = encoded
	} else if requireCreate {
		return nil, fmt.Errorf("%w: missing %s", ErrMalformedResponse, AttrDiapasonIntervals)
	}
	if len(info) == 0 {
		return nil, fmt.Errorf("%w: empty diapason update", ErrMalformedResponse)
	}
	return info, nil
}

func BuildScanAddDiapasonRequest(in ScanDiapasonInput) (map[string]any, error) {
	info, err := encodeDiapasonInfo(in, true)
	if err != nil {
		return nil, err
	}
	return map[string]any{"pInfo": info}, nil
}

func BuildScanUpdateDiapasonRequest(id int, in ScanDiapasonInput) (map[string]any, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: diapason ID must be positive", ErrMalformedResponse)
	}
	info, err := encodeDiapasonInfo(in, false)
	if err != nil {
		return nil, err
	}
	return map[string]any{"idDiapason": id, "pInfo": info}, nil
}

func BuildScanRemoveDiapasonRequest(id int) (map[string]any, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: diapason ID must be positive", ErrMalformedResponse)
	}
	return map[string]any{"idDiapason": id}, nil
}

func BuildScanNotifyDpnsTaskRequest() map[string]any {
	return map[string]any{}
}

// --- NlaDefinedNetworks request builders ---

func BuildNlaGetNetworksListRequest() map[string]any {
	return map[string]any{}
}

func BuildNlaGetNetworkInfoRequest(networkID int) (map[string]any, error) {
	if networkID <= 0 {
		return nil, fmt.Errorf("%w: network ID must be positive", ErrMalformedResponse)
	}
	return map[string]any{"nNetworkId": networkID}, nil
}

func BuildNlaAddNetworkRequest(name string) (map[string]any, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("%w: network name must be non-empty", ErrMalformedResponse)
	}
	return map[string]any{"wstrNetworkName": name}, nil
}

func BuildNlaSetNetworkInfoRequest(in NlaNetworkInput) (map[string]any, error) {
	if in.ID <= 0 {
		return nil, fmt.Errorf("%w: network ID must be positive", ErrMalformedResponse)
	}
	net := map[string]any{AttrNlaNetworkID: in.ID}
	if in.Name != nil {
		if strings.TrimSpace(*in.Name) == "" {
			return nil, fmt.Errorf("%w: network name must be non-empty", ErrMalformedResponse)
		}
		net[AttrNlaNetworkName] = *in.Name
	}
	if in.EnableAutoUA != nil {
		net[AttrNlaEnableAutoUA] = *in.EnableAutoUA
	}
	if in.Locations != nil {
		locs := make([]string, len(in.Locations))
		copy(locs, in.Locations)
		net[AttrNlaNetworkLocations] = locs
	}
	return map[string]any{"pNetwork": net}, nil
}

func BuildNlaDeleteNetworkRequest(networkID int) (map[string]any, error) {
	if networkID <= 0 {
		return nil, fmt.Errorf("%w: network ID must be positive", ErrMalformedResponse)
	}
	return map[string]any{"nNetworkId": networkID}, nil
}

// --- SubnetMasks request builders ---

// subnetWireValue converts a little-endian wire uint32 to the typed-long
// network-byte-order value KSC expects inside pSubnetSettings (verified
// live: LE values return KLSTD 1199; BE plain numbers above int32 range
// return KLSTD 1192 demanding paramLong; BE typed-long succeeds).
// Top-level nIpAddress/nMask parameters (Modify/Delete) instead take plain
// BE int64 (typed-long there fails with KLSTD 1192 "Impossible convert").
func subnetWireValue(le uint32) map[string]any {
	return map[string]any{"type": "long", "value": int64(subnetBE(le))}
}

func subnetBE(le uint32) uint32 {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], le)
	return binary.BigEndian.Uint32(b[:])
}

func validateSubnetMaskPair(ipLE, maskLE uint32) error {
	var mb [4]byte
	binary.LittleEndian.PutUint32(mb[:], maskLE)
	maskBE := binary.BigEndian.Uint32(mb[:])
	// Contiguous mask check in big-endian bit order: inverted bits + 1 is a power of two.
	inv := ^maskBE
	if inv&(inv+1) != 0 {
		return fmt.Errorf("%w: subnet mask must be contiguous", ErrMalformedResponse)
	}
	if ipLE&maskLE != ipLE {
		return fmt.Errorf("%w: subnet address has host bits set", ErrMalformedResponse)
	}
	return nil
}

func BuildSubnetCreateRequest(s SubnetSettings) (map[string]any, error) {
	if s.IPAddress == nil || s.Mask == nil || s.Name == nil {
		return nil, fmt.Errorf("%w: subnet IP, mask, and name are required", ErrMalformedResponse)
	}
	if err := validateSubnetMaskPair(*s.IPAddress, *s.Mask); err != nil {
		return nil, err
	}
	name := *s.Name
	if strings.TrimSpace(name) == "" || len([]rune(name)) > 100 {
		return nil, fmt.Errorf("%w: subnet name must be 1..100 characters", ErrMalformedResponse)
	}
	settings := map[string]any{
		"nIpAddress":     subnetWireValue(*s.IPAddress),
		"nMask":          subnetWireValue(*s.Mask),
		"wstrSubnetName": name,
	}
	if s.Comment != nil {
		settings["wstrComment"] = *s.Comment
	}
	return map[string]any{"pSubnetSettings": settings}, nil
}

func BuildSubnetModifyRequest(ipLE, maskLE uint32, s SubnetSettings) (map[string]any, error) {
	if err := validateSubnetMaskPair(ipLE, maskLE); err != nil {
		return nil, err
	}
	settings := make(map[string]any)
	if s.Name != nil {
		if strings.TrimSpace(*s.Name) == "" || len([]rune(*s.Name)) > 100 {
			return nil, fmt.Errorf("%w: subnet name must be 1..100 characters", ErrMalformedResponse)
		}
		settings["wstrSubnetName"] = *s.Name
	}
	if s.Comment != nil {
		settings["wstrComment"] = *s.Comment
	}
	if len(settings) == 0 {
		return nil, fmt.Errorf("%w: empty subnet modification", ErrMalformedResponse)
	}
	return map[string]any{
		"nIpAddress":      int64(subnetBE(ipLE)),
		"nMask":           int64(subnetBE(maskLE)),
		"pSubnetSettings": settings,
	}, nil
}

func BuildSubnetDeleteRequest(ipLE, maskLE uint32) (map[string]any, error) {
	if err := validateSubnetMaskPair(ipLE, maskLE); err != nil {
		return nil, err
	}
	return map[string]any{
		"nIpAddress": int64(subnetBE(ipLE)),
		"nMask":      int64(subnetBE(maskLE)),
	}, nil
}

// --- AdHosts request builders ---

func BuildAdHostsGetChildOUsRequest(idOU int, fields []string, lifetimeSec int) (map[string]any, error) {
	if idOU < 0 {
		return nil, fmt.Errorf("%w: OU ID must be non-negative", ErrMalformedResponse)
	}
	if !isValidLifetime(lifetimeSec) {
		return nil, fmt.Errorf("%w: lifetimeSec must be 1..%d", ErrMalformedResponse, maxAccessorLifetimeSecs)
	}
	f, err := nonEmptyFieldList(fields)
	if err != nil {
		return nil, err
	}
	if slices.Contains(f, AttrAdEnableScan) {
		return nil, fmt.Errorf("%w: %s is rejected by AdHosts.GetChildOUs on KSC 17", ErrMalformedResponse, AttrAdEnableScan)
	}
	return map[string]any{
		"idOU":         idOU,
		"pFields":      f,
		"lMaxLifeTime": lifetimeSec,
	}, nil
}

func BuildAdHostsGetChildComputersRequest(idOU int, fields []string, lifetimeSec int) (map[string]any, error) {
	if idOU < 0 {
		return nil, fmt.Errorf("%w: OU ID must be non-negative", ErrMalformedResponse)
	}
	if !isValidLifetime(lifetimeSec) {
		return nil, fmt.Errorf("%w: lifetimeSec must be 1..%d", ErrMalformedResponse, maxAccessorLifetimeSecs)
	}
	f, err := nonEmptyFieldList(fields)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"idOU":              idOU,
		"vecFieldsToReturn": f,
		"lMaxLifeTime":      lifetimeSec,
	}, nil
}

func BuildAdHostsGetOURequest(idOU int, fields []string) (map[string]any, error) {
	if idOU < 0 {
		return nil, fmt.Errorf("%w: OU ID must be non-negative", ErrMalformedResponse)
	}
	f, err := nonEmptyFieldList(fields)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"idOU":    idOU,
		"pFields": f,
	}, nil
}

func BuildAdHostsGetChildComputerRequest(idAdHost int, fields []string) (map[string]any, error) {
	if idAdHost <= 0 {
		return nil, fmt.Errorf("%w: AD host ID must be positive", ErrMalformedResponse)
	}
	f, err := nonEmptyFieldList(fields)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"idAdhst":           idAdHost,
		"vecFieldsToReturn": f,
	}, nil
}

func BuildAdHostsUpdateOURequest(idOU int, enableAdScan int) (map[string]any, error) {
	if idOU < 0 || (enableAdScan != 0 && enableAdScan != 1) {
		return nil, fmt.Errorf("%w: invalid UpdateOU arguments", ErrMalformedResponse)
	}
	return map[string]any{
		"idOU":  idOU,
		"pData": map[string]any{AttrAdEnableScan: enableAdScan},
	}, nil
}

func BuildAdHostsFindAdGroupsRequest(fields []string, order []AdGroupOrderField, adHostID *int, lifetimeSec int) (map[string]any, error) {
	f, err := nonEmptyFieldList(fields)
	if err != nil {
		return nil, err
	}
	if !isValidLifetime(lifetimeSec) {
		return nil, fmt.Errorf("%w: lifetimeSec must be 1..%d", ErrMalformedResponse, maxAccessorLifetimeSecs)
	}
	vecOrder := make([]map[string]any, len(order))
	for i, o := range order {
		if strings.TrimSpace(o.Name) == "" {
			return nil, fmt.Errorf("%w: empty order field name", ErrMalformedResponse)
		}
		vecOrder[i] = wrapParams(map[string]any{"Name": o.Name, "Asc": o.Asc})
	}
	opts := map[string]any{}
	if adHostID != nil {
		if *adHostID <= 0 {
			return nil, fmt.Errorf("%w: AD host ID must be positive", ErrMalformedResponse)
		}
		opts[AttrAdID] = *adHostID
	}
	return map[string]any{
		"vecFieldsToReturn": f,
		"vecFieldsToOrder":  vecOrder,
		"pOptions":          opts,
		"lMaxLifeTime":      lifetimeSec,
	}, nil
}

func BuildAdHostsAddOURequest(objectGUID, parentGUID string) (map[string]any, error) {
	if strings.TrimSpace(objectGUID) == "" {
		return nil, fmt.Errorf("%w: strObjectGUID must be non-empty", ErrMalformedResponse)
	}
	return map[string]any{
		"strObjectGUID": objectGUID,
		"strParentGUID": parentGUID,
	}, nil
}

func BuildAdHostsRemoveOURequest(objectGUID string) (map[string]any, error) {
	if strings.TrimSpace(objectGUID) == "" {
		return nil, fmt.Errorf("%w: strObjectGUID must be non-empty", ErrMalformedResponse)
	}
	return map[string]any{"strObjectGUID": objectGUID}, nil
}

// --- Shared JSON param helpers ---

func wrapParams(v map[string]any) map[string]any {
	return map[string]any{"type": "params", "value": v}
}

func optionalBool(raw jsontext.Value) (*bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	var b bool
	if err := json.Unmarshal(raw, &b); err != nil {
		return nil, errors.Join(ErrMalformedResponse, err)
	}
	return &b, nil
}

// optionalBoolOrInt handles attributes like adhst_enable_ad_scan where KSC 17
// documentation says paramInt but live KSC Linux 17.0.0.3992 returns JSON bool.
func optionalBoolOrInt(raw jsontext.Value) (*bool, error) {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil, nil
	}
	if raw.Kind() == 't' || raw.Kind() == 'f' {
		return optionalBool(raw)
	}
	v, present, isNull, err := DecodePxgInt64(raw)
	if err != nil {
		return nil, errors.Join(ErrMalformedResponse, err)
	}
	if !present || isNull {
		return nil, nil
	}
	if v != 0 && v != 1 {
		return nil, fmt.Errorf("%w: expected bool or 0/1", ErrMalformedResponse)
	}
	b := v == 1
	return &b, nil
}

func optionalUint32(raw jsontext.Value) (*uint32, error) {
	v, present, isNull, err := DecodePxgInt64(raw)
	if err != nil {
		return nil, errors.Join(ErrMalformedResponse, err)
	}
	if !present || isNull {
		return nil, nil
	}
	if v < 0 || v > math.MaxUint32 {
		return nil, ErrMalformedResponse
	}
	u := uint32(v)
	return &u, nil
}

func unwrapParamsItem(raw jsontext.Value) (map[string]jsontext.Value, error) {
	if raw.Kind() != '{' {
		return nil, ErrMalformedResponse
	}
	var wrapped struct {
		Type  string                    `json:"type"`
		Value map[string]jsontext.Value `json:"value"`
	}
	if err := json.Unmarshal(raw, &wrapped); err == nil && wrapped.Type == "params" && wrapped.Value != nil {
		return wrapped.Value, nil
	}
	var plain map[string]jsontext.Value
	if err := json.Unmarshal(raw, &plain); err != nil || plain == nil {
		return nil, ErrMalformedResponse
	}
	return plain, nil
}

func decodeParamArray(raw jsontext.Value, fn func(map[string]jsontext.Value) error) error {
	if len(raw) == 0 || raw.Kind() == 'n' {
		return nil
	}
	dec := jsontext.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.ReadToken()
	if err != nil || tok.Kind() != '[' {
		return ErrMalformedResponse
	}
	for dec.PeekKind() != ']' {
		var item jsontext.Value
		if err := json.UnmarshalDecode(dec, &item); err != nil {
			return ErrMalformedResponse
		}
		params, err := unwrapParamsItem(item)
		if err != nil {
			return err
		}
		if err := fn(params); err != nil {
			return err
		}
	}
	return nil
}

// --- Response decoders ---

// DecodeHostMoveRules decodes HostMoveRules.GetRules PxgRetVal.
// Live KSC Linux 17.0.0.3992 returns null when no rules exist.
func DecodeHostMoveRules(env Envelope) ([]HostMoveRule, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return []HostMoveRule{}, nil
	}
	out := []HostMoveRule{}
	err := decodeParamArray(env.PxgRetVal, func(m map[string]jsontext.Value) error {
		r, err := decodeHostMoveRuleParams(m)
		if err != nil {
			return err
		}
		out = append(out, r)
		return nil
	})
	return out, err
}

// DecodeHostMoveRule decodes HostMoveRules.GetRule PxgRetVal.
func DecodeHostMoveRule(env Envelope) (HostMoveRule, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return HostMoveRule{}, ErrMalformedResponse
	}
	params, err := unwrapParamsItem(env.PxgRetVal)
	if err != nil {
		return HostMoveRule{}, err
	}
	return decodeHostMoveRuleParams(params)
}

func decodeHostMoveRuleParams(params map[string]jsontext.Value) (HostMoveRule, error) {
	var r HostMoveRule
	var err error
	if r.ID, err = optionalInt(params[AttrMoveRuleID]); err != nil {
		return HostMoveRule{}, err
	}
	if r.GroupID, err = optionalInt(params[AttrMoveRuleGroup]); err != nil {
		return HostMoveRule{}, err
	}
	if r.Name, _, err = optionalString(params[AttrMoveRuleName]); err != nil {
		return HostMoveRule{}, err
	}
	if r.Enabled, err = optionalBool(params[AttrMoveRuleEnabled]); err != nil {
		return HostMoveRule{}, err
	}
	if r.AutoDelete, err = optionalBool(params[AttrMoveRuleAutoDelete]); err != nil {
		return HostMoveRule{}, err
	}
	if r.Options, err = optionalInt(params[AttrMoveRuleOptions]); err != nil {
		return HostMoveRule{}, err
	}
	if r.Type, err = optionalInt(params[AttrMoveRuleType]); err != nil {
		return HostMoveRule{}, err
	}
	if r.Query, _, err = optionalString(params[AttrMoveRuleQuery]); err != nil {
		return HostMoveRule{}, err
	}
	r.Custom = params[AttrMoveRuleCustom]
	r.Special = params[AttrMoveRuleSpecial]
	return r, nil
}

// DecodeIntRetVal extracts a required integer PxgRetVal (AddRule, AddNetwork).
func DecodeIntRetVal(env Envelope) (int, error) {
	v, present, isNull, err := DecodePxgInt64(env.PxgRetVal)
	if err != nil || !present || isNull || v < math.MinInt32 || v > math.MaxInt32 {
		return 0, ErrMalformedResponse
	}
	return int(v), nil
}

// DecodeActionGUID extracts strActionGuid from ExecuteRulesNow responses.
func DecodeActionGUID(env Envelope) (string, error) {
	guid, present, isNull, err := decodeAttribute[string](env.ActionGUID)
	if err != nil || !present || isNull || guid == "" {
		return "", ErrMalformedResponse
	}
	return guid, nil
}

// DecodeRetValAccessor extracts a ChunkAccessor handle returned in PxgRetVal
// (used by ScanDiapasons.GetDiapasons, AdHosts.GetChildOUs, AdHosts.GetChildComputers).
func DecodeRetValAccessor(env Envelope) (string, error) {
	acc, present, isNull, err := decodeAttribute[string](env.PxgRetVal)
	if err != nil || !present || isNull || acc == "" {
		return "", ErrMalformedResponse
	}
	return acc, nil
}

// DecodeScanDiapason decodes ScanDiapasons.GetDiapason PxgRetVal.
func DecodeScanDiapason(env Envelope) (ScanDiapason, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return ScanDiapason{}, ErrMalformedResponse
	}
	params, err := unwrapParamsItem(env.PxgRetVal)
	if err != nil {
		return ScanDiapason{}, err
	}
	return decodeScanDiapasonParams(params)
}

// DecodeScanDiapasonChunk decodes pChunk.KLCSP_ITERATOR_ARRAY from GetItemsChunk
// for a ScanDiapasons.GetDiapasons accessor.
func DecodeScanDiapasonChunk(env Envelope, expected int) ([]ScanDiapason, error) {
	rowsRaw, err := extractChunkIterator(env, expected)
	if err != nil {
		return nil, err
	}
	out := make([]ScanDiapason, 0, expected)
	if err := decodeParamArray(rowsRaw, func(m map[string]jsontext.Value) error {
		d, err := decodeScanDiapasonParams(m)
		if err != nil {
			return err
		}
		out = append(out, d)
		return nil
	}); err != nil {
		return nil, err
	}
	if len(out) != expected {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

func decodeScanDiapasonParams(params map[string]jsontext.Value) (ScanDiapason, error) {
	var d ScanDiapason
	var err error
	if d.ID, err = optionalInt(params[AttrDiapasonID]); err != nil {
		return ScanDiapason{}, err
	}
	if d.Name, _, err = optionalString(params[AttrDiapasonName]); err != nil {
		return ScanDiapason{}, err
	}
	if d.LifetimeSec, err = optionalInt(params[AttrDiapasonLifetime]); err != nil {
		return ScanDiapason{}, err
	}
	if d.ScanEnabled, err = optionalBool(params[AttrDiapasonScanEnabled]); err != nil {
		return ScanDiapason{}, err
	}
	if raw := params[AttrDiapasonIntervals]; len(raw) != 0 && raw.Kind() != 'n' {
		d.Intervals, err = decodeScanIntervals(raw)
		if err != nil {
			return ScanDiapason{}, err
		}
	}
	return d, nil
}

func decodeScanIntervals(raw jsontext.Value) ([]ScanInterval, error) {
	out := []ScanInterval{}
	err := decodeParamArray(raw, func(m map[string]jsontext.Value) error {
		isSub, err := optionalBool(m[AttrIntervalIsSubnet])
		if err != nil || isSub == nil {
			return ErrMalformedResponse
		}
		maskOrLow, err := optionalUint32(m[AttrIntervalMaskOrLow])
		if err != nil || maskOrLow == nil {
			return ErrMalformedResponse
		}
		subnetOrHi, err := optionalUint32(m[AttrIntervalSubnetOrHi])
		if err != nil || subnetOrHi == nil {
			return ErrMalformedResponse
		}
		out = append(out, ScanInterval{
			IsSubnet:   *isSub,
			MaskOrLow:  *maskOrLow,
			SubnetOrHi: *subnetOrHi,
		})
		return nil
	})
	return out, err
}

func decodeInvalidIntervals(body []byte) ([]ScanInterval, error) {
	var wire struct {
		Invalid jsontext.Value `json:"pInvalidIntervals"`
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		return nil, ErrMalformedResponse
	}
	if len(wire.Invalid) == 0 || wire.Invalid.Kind() == 'n' {
		return nil, nil
	}
	params, err := unwrapParamsItem(wire.Invalid)
	if err != nil {
		return nil, err
	}
	return decodeScanIntervals(params[AttrDiapasonIntervals])
}

// DecodeAddDiapasonResponse decodes ScanDiapasons.AddDiapason output (PxgRetVal + pInvalidIntervals).
func DecodeAddDiapasonResponse(body []byte) (ScanDiapasonWriteResult, error) {
	env, err := DecodeEnvelope(body)
	if err != nil {
		return ScanDiapasonWriteResult{}, err
	}
	id, err := DecodeIntRetVal(env)
	if err != nil {
		return ScanDiapasonWriteResult{}, err
	}
	invalid, err := decodeInvalidIntervals(body)
	if err != nil {
		return ScanDiapasonWriteResult{}, err
	}
	return ScanDiapasonWriteResult{ID: id, InvalidIntervals: invalid}, nil
}

// DecodeUpdateDiapasonResponse decodes ScanDiapasons.UpdateDiapason output (bool PxgRetVal + pInvalidIntervals).
func DecodeUpdateDiapasonResponse(body []byte) (ScanDiapasonWriteResult, error) {
	env, err := DecodeEnvelope(body)
	if err != nil {
		return ScanDiapasonWriteResult{}, err
	}
	updated, err := optionalBool(env.PxgRetVal)
	if err != nil || updated == nil {
		return ScanDiapasonWriteResult{}, ErrMalformedResponse
	}
	invalid, err := decodeInvalidIntervals(body)
	if err != nil {
		return ScanDiapasonWriteResult{}, err
	}
	return ScanDiapasonWriteResult{Updated: *updated, InvalidIntervals: invalid}, nil
}

// DecodeNlaNetworksList decodes NlaDefinedNetworks.GetNetworksList raw body.
// Live KSC Linux 17.0.0.3992 returns {"pNetworks": null} (not PxgRetVal) when empty.
func DecodeNlaNetworksList(body []byte) ([]NlaNetwork, error) {
	var wire struct {
		Networks jsontext.Value `json:"pNetworks"`
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		return nil, ErrMalformedResponse
	}
	if len(wire.Networks) == 0 || wire.Networks.Kind() == 'n' {
		return []NlaNetwork{}, nil
	}
	out := []NlaNetwork{}
	err := decodeParamArray(wire.Networks, func(m map[string]jsontext.Value) error {
		n, err := decodeNlaNetworkParams(m)
		if err != nil {
			return err
		}
		out = append(out, n)
		return nil
	})
	return out, err
}

// DecodeNlaNetworkInfo decodes NlaDefinedNetworks.GetNetworkInfo raw body.
// Live KSC Linux 17.0.0.3992 returns {"pNetwork": null} with no PxgError for missing IDs.
func DecodeNlaNetworkInfo(body []byte) (*NlaNetwork, bool, error) {
	var wire struct {
		Network jsontext.Value `json:"pNetwork"`
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		return nil, false, ErrMalformedResponse
	}
	if len(wire.Network) == 0 || wire.Network.Kind() == 'n' {
		return nil, false, nil
	}
	params, err := unwrapParamsItem(wire.Network)
	if err != nil {
		return nil, false, err
	}
	n, err := decodeNlaNetworkParams(params)
	if err != nil {
		return nil, false, err
	}
	return &n, true, nil
}

func decodeNlaNetworkParams(params map[string]jsontext.Value) (NlaNetwork, error) {
	id, err := optionalInt(params[AttrNlaNetworkID])
	if err != nil || id == nil {
		return NlaNetwork{}, ErrMalformedResponse
	}
	name, _, err := optionalString(params[AttrNlaNetworkName])
	if err != nil || name == nil {
		return NlaNetwork{}, ErrMalformedResponse
	}
	enableAutoUA, err := optionalBool(params[AttrNlaEnableAutoUA])
	if err != nil {
		return NlaNetwork{}, err
	}
	var locs []string
	if raw := params[AttrNlaNetworkLocations]; len(raw) != 0 && raw.Kind() != 'n' {
		if err := json.Unmarshal(raw, &locs); err != nil {
			return NlaNetwork{}, ErrMalformedResponse
		}
	}
	return NlaNetwork{
		ID:           *id,
		Name:         *name,
		EnableAutoUA: enableAutoUA,
		Locations:    locs,
	}, nil
}

// DecodeSubnetName extracts the string PxgRetVal from CreateSubnet / ModifySubnet.
func DecodeSubnetName(env Envelope) (string, error) {
	name, present, isNull, err := decodeAttribute[string](env.PxgRetVal)
	if err != nil || !present || isNull {
		return "", ErrMalformedResponse
	}
	return name, nil
}

// DecodeAdOU decodes AdHosts.GetOU PxgRetVal.
func DecodeAdOU(env Envelope) (AdOU, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return AdOU{}, ErrMalformedResponse
	}
	params, err := unwrapParamsItem(env.PxgRetVal)
	if err != nil {
		return AdOU{}, err
	}
	return decodeAdOUParams(params)
}

// DecodeAdOUChunk decodes pChunk.KLCSP_ITERATOR_ARRAY for AdHosts.GetChildOUs.
func DecodeAdOUChunk(env Envelope, expected int) ([]AdOU, error) {
	rowsRaw, err := extractChunkIterator(env, expected)
	if err != nil {
		return nil, err
	}
	out := make([]AdOU, 0, expected)
	if err := decodeParamArray(rowsRaw, func(m map[string]jsontext.Value) error {
		ou, err := decodeAdOUParams(m)
		if err != nil {
			return err
		}
		out = append(out, ou)
		return nil
	}); err != nil {
		return nil, err
	}
	if len(out) != expected {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

func decodeAdOUParams(params map[string]jsontext.Value) (AdOU, error) {
	var ou AdOU
	var err error
	if ou.ID, err = optionalInt(params[AttrAdID]); err != nil {
		return AdOU{}, err
	}
	if ou.ParentID, err = optionalInt(params[AttrAdParentID]); err != nil {
		return AdOU{}, err
	}
	if ou.ObjectName, _, err = optionalString(params[AttrAdObjectName]); err != nil {
		return AdOU{}, err
	}
	ou.BinOU = params[AttrAdBinOU]
	if ou.HostsNum, err = optionalInt(params[AttrAdHostsNum]); err != nil {
		return AdOU{}, err
	}
	if ou.ChildSubunitsNum, err = optionalInt(params[AttrAdChildSubunitsNum]); err != nil {
		return AdOU{}, err
	}
	if ou.EnableAdScan, err = optionalBoolOrInt(params[AttrAdEnableScan]); err != nil {
		return AdOU{}, err
	}
	return ou, nil
}

// DecodeAdComputer decodes AdHosts.GetChildComputer PxgRetVal.
func DecodeAdComputer(env Envelope) (AdComputer, error) {
	if len(env.PxgRetVal) == 0 || env.PxgRetVal.Kind() == 'n' {
		return AdComputer{}, ErrMalformedResponse
	}
	params, err := unwrapParamsItem(env.PxgRetVal)
	if err != nil {
		return AdComputer{}, err
	}
	return decodeAdComputerParams(params)
}

// DecodeAdComputerChunk decodes pChunk.KLCSP_ITERATOR_ARRAY for AdHosts.GetChildComputers.
func DecodeAdComputerChunk(env Envelope, expected int) ([]AdComputer, error) {
	rowsRaw, err := extractChunkIterator(env, expected)
	if err != nil {
		return nil, err
	}
	out := make([]AdComputer, 0, expected)
	if err := decodeParamArray(rowsRaw, func(m map[string]jsontext.Value) error {
		c, err := decodeAdComputerParams(m)
		if err != nil {
			return err
		}
		out = append(out, c)
		return nil
	}); err != nil {
		return nil, err
	}
	if len(out) != expected {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

func decodeAdComputerParams(params map[string]jsontext.Value) (AdComputer, error) {
	var c AdComputer
	var err error
	if c.ID, err = optionalInt(params[AttrAdID]); err != nil {
		return AdComputer{}, err
	}
	if c.ParentID, err = optionalInt(params[AttrAdParentID]); err != nil {
		return AdComputer{}, err
	}
	if c.ObjectName, _, err = optionalString(params[AttrAdObjectName]); err != nil {
		return AdComputer{}, err
	}
	if c.HostName, _, err = optionalString(params[AttrHostName]); err != nil {
		return AdComputer{}, err
	}
	if c.Display, _, err = optionalString(params[AttrDisplayName]); err != nil {
		return AdComputer{}, err
	}
	if c.GroupID, err = optionalInt(params[AttrGroupID]); err != nil {
		return AdComputer{}, err
	}
	if c.StatusID, err = optionalInt(params[AttrStatusID]); err != nil {
		return AdComputer{}, err
	}
	c.AdGroups = params[AttrAdGroups]
	return c, nil
}

// DecodeAdGroupIterator decodes the dual return of AdHosts.FindAdGroups
// (PxgRetVal count + wstrIterator ChunkAccessor handle).
func DecodeAdGroupIterator(body []byte) (AdGroupIterator, error) {
	var wire struct {
		Count    jsontext.Value `json:"PxgRetVal"`
		Iterator jsontext.Value `json:"wstrIterator"`
	}
	if err := json.Unmarshal(body, &wire); err != nil {
		return AdGroupIterator{}, ErrMalformedResponse
	}
	count, present, isNull, err := DecodePxgInt64(wire.Count)
	if err != nil || !present || isNull || count < 0 || count > math.MaxInt32 {
		return AdGroupIterator{}, ErrMalformedResponse
	}
	acc, present, isNull, err := decodeAttribute[string](wire.Iterator)
	if err != nil || !present || isNull || acc == "" {
		return AdGroupIterator{}, ErrMalformedResponse
	}
	return AdGroupIterator{Count: int(count), Accessor: acc}, nil
}

// DecodeAdGroupChunk decodes pChunk.KLCSP_ITERATOR_ARRAY for AdHosts.FindAdGroups.
func DecodeAdGroupChunk(env Envelope, expected int) ([]AdGroup, error) {
	rowsRaw, err := extractChunkIterator(env, expected)
	if err != nil {
		return nil, err
	}
	out := make([]AdGroup, 0, expected)
	if err := decodeParamArray(rowsRaw, func(m map[string]jsontext.Value) error {
		g, err := decodeAdGroupParams(m)
		if err != nil {
			return err
		}
		out = append(out, g)
		return nil
	}); err != nil {
		return nil, err
	}
	if len(out) != expected {
		return nil, ErrMalformedResponse
	}
	return out, nil
}

func decodeAdGroupParams(params map[string]jsontext.Value) (AdGroup, error) {
	var g AdGroup
	var err error
	if g.ID, err = optionalInt(params[AttrAdGroupID]); err != nil {
		return AdGroup{}, err
	}
	if g.DistinguishedName, _, err = optionalString(params[AttrAdGroupDN]); err != nil {
		return AdGroup{}, err
	}
	if g.Name, _, err = optionalString(params[AttrAdGroupName]); err != nil {
		return AdGroup{}, err
	}
	if g.SAMName, _, err = optionalString(params[AttrAdGroupSAMName]); err != nil {
		return AdGroup{}, err
	}
	return g, nil
}

func extractChunkIterator(env Envelope, expected int) (jsontext.Value, error) {
	if expected < 0 {
		return nil, ErrMalformedResponse
	}
	actual, present, isNull, err := DecodePxgInt64(env.PxgRetVal)
	if err != nil || !present || isNull || actual != int64(expected) {
		return nil, ErrMalformedResponse
	}
	var chunk struct {
		Rows jsontext.Value `json:"KLCSP_ITERATOR_ARRAY"`
	}
	if err := json.Unmarshal(env.Chunk, &chunk); err != nil {
		return nil, ErrMalformedResponse
	}
	return chunk.Rows, nil
}
