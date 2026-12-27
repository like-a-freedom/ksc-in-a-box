package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"strings"
)

const (
	MethodVServersGetVServers        = "/api/v1.0/VServers.GetVServers"
	MethodVServersGetVServerInfo     = "/api/v1.0/VServers.GetVServerInfo"
	MethodVServersAddVServerInfo     = "/api/v1.0/VServers.AddVServerInfo"
	MethodVServersUpdateVServerInfo  = "/api/v1.0/VServers.UpdateVServerInfo"
	MethodVServersDelVServer         = "/api/v1.0/VServers.DelVServer"
	MethodVServersMoveVServer        = "/api/v1.0/VServers.MoveVServer"
	MethodVServersSetPermissions     = "/api/v1.0/VServers.SetPermissions"
	MethodVServersGetPermissions     = "/api/v1.0/VServers.GetPermissions"
	MethodVServersRecallCertAndClose = "/api/v1.0/VServers.RecallCertAndCloseConnections"
	MethodVServers2GetStatistic      = "/api/v1.0/VServers2.GetVServerStatistic"
	MethodVServers2GetStatistic2     = "/api/v1.0/VServers2.GetVServerStatistic2"
	AttrVServerAgents                = "KLVSRV_AGENTS"
	AttrVServerCreated               = "KLVSRV_CREATED"
	AttrVServerGroups                = "KLVSRV_GROUPS"
	AttrVServerHosts                 = "KLVSRV_HOSTS"
	AttrVServerLicenses              = "KLVSRV_LICENSES"
	AttrVServerMDMiOS                = "KLVSRV_MDMIOS"
	AttrVServerMobiles               = "KLVSRV_MOBILIES" // Vendor spelling verified live.
	AttrVServerProducts              = "KLVSRV_PRODUCTS"
	AttrVServerProducts2             = "KLVSRV_PRODUCTS_2"
	AttrVServerUsers                 = "KLVSRV_USERS"
)

// VServerStatistic represents VServers2.GetVServerStatistic / GetVServerStatistic2 output.
type VServerStatistic struct {
	Agents    int64
	Created   string
	Groups    int64
	Hosts     int64
	Licenses  jsontext.Value
	MDMiOS    int64
	Mobiles   int64
	Products  jsontext.Value
	Products2 jsontext.Value
	Users     int64
}

func BuildGetVServers(parentGroup int) map[string]any {
	return map[string]any{"lParentGroup": parentGroup}
}

func BuildGetVServerInfo(vserverID int, fields []string) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", errInvalidArg)
	}
	if fields == nil {
		fields = []string{}
	}
	return map[string]any{"lVServer": vserverID, "pFields2Return": accessCopyStrings(fields)}, nil
}

func BuildAddVServerInfo(displayName string, parentGroup int) (map[string]any, error) {
	if strings.TrimSpace(displayName) == "" {
		return nil, fmt.Errorf("%w: strDisplayName is required", errInvalidArg)
	}
	return map[string]any{"strDisplayName": displayName, "lParentGroup": parentGroup}, nil
}

func BuildUpdateVServerInfo(vserverID int, info map[string]any) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", errInvalidArg)
	}
	if info == nil {
		return nil, fmt.Errorf("%w: pInfo is required", errInvalidArg)
	}
	return map[string]any{"lVServer": vserverID, "pInfo": info}, nil
}

func BuildDelVServer(vserverID int) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", errInvalidArg)
	}
	return map[string]any{"lVServer": vserverID}, nil
}

func BuildMoveVServer(vserverID, newParentGroup int) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", errInvalidArg)
	}
	return map[string]any{"lVServer": vserverID, "lNewParentGroup": newParentGroup}, nil
}

func BuildSetVServerPermissions(vserverID int, permissions map[string]any, protection bool) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", errInvalidArg)
	}
	if permissions == nil {
		return nil, fmt.Errorf("%w: pPermissions is required", errInvalidArg)
	}
	return map[string]any{
		"lVServer":     vserverID,
		"pPermissions": permissions,
		"bProtection":  protection,
	}, nil
}

func BuildGetVServerPermissions(vserverID int) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", errInvalidArg)
	}
	return map[string]any{"lVServer": vserverID}, nil
}

// BuildGetVServerStatistic rejects negative IDs because live KSC 17 fails on lVsId=-1.
func BuildGetVServerStatistic(vserverID int) (map[string]any, error) {
	if vserverID < 0 {
		return nil, fmt.Errorf("%w: lVsId must be non-negative (use 0 for main server)", errInvalidArg)
	}
	return map[string]any{"lVsId": vserverID}, nil
}

func BuildGetVServerStatistic2(vserverID, maxAgentInactivityDays int) (map[string]any, error) {
	if maxAgentInactivityDays < 0 {
		return nil, fmt.Errorf("%w: nMaxAgentInactivityDays must be non-negative", errInvalidArg)
	}
	return map[string]any{
		"lVsId":                   vserverID,
		"nMaxAgentInactivityDays": maxAgentInactivityDays,
	}, nil
}

func DecodeVServerStatistic(raw jsontext.Value) (VServerStatistic, error) {
	unwrapped, err := accessUnwrapParams(raw)
	if err != nil {
		return VServerStatistic{}, err
	}
	var m map[string]jsontext.Value
	if err := json.Unmarshal(unwrapped, &m); err != nil {
		return VServerStatistic{}, ErrMalformedResponse
	}
	return VServerStatistic{
		Agents:    accessReadInt64(m[AttrVServerAgents]),
		Created:   accessReadDateTime(m[AttrVServerCreated]),
		Groups:    accessReadInt64(m[AttrVServerGroups]),
		Hosts:     accessReadInt64(m[AttrVServerHosts]),
		Licenses:  m[AttrVServerLicenses],
		MDMiOS:    accessReadInt64(m[AttrVServerMDMiOS]),
		Mobiles:   accessReadInt64(m[AttrVServerMobiles]),
		Products:  m[AttrVServerProducts],
		Products2: m[AttrVServerProducts2],
		Users:     accessReadInt64(m[AttrVServerUsers]),
	}, nil
}

// ActionGuidResult represents async mutation results returning strActionGuid (DelVServer, MoveVServer).
type ActionGuidResult struct {
	ActionGUID string
}

// VServerStatistic represents VServers2.GetVServerStatistic / GetVServerStatistic2 output.

func BuildRecallCertAndCloseConnections(vserverID int) (map[string]any, error) {
	if vserverID <= 0 {
		return nil, fmt.Errorf("%w: lVServer must be positive", errInvalidArg)
	}
	return map[string]any{"lVServer": vserverID}, nil
}

func DecodeActionGuid(body []byte) (ActionGuidResult, error) {
	var wire struct {
		ActionGUID string `json:"strActionGuid"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil || wire.ActionGUID == "" {
		return ActionGuidResult{}, ErrMalformedResponse
	}
	return ActionGuidResult{ActionGUID: wire.ActionGUID}, nil
}
