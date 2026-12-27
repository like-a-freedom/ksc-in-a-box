package kscapi

import (
	"fmt"
	"strings"
)

const (
	MethodSrvHierGetChildServers  = "/api/v1.0/ServerHierarchy.GetChildServers"
	MethodSrvHierGetServerInfo    = "/api/v1.0/ServerHierarchy.GetServerInfo"
	MethodSrvHierRegisterServer   = "/api/v1.0/ServerHierarchy.RegisterServer"
	MethodSrvHierDelServer        = "/api/v1.0/ServerHierarchy.DelServer"
	MethodSrvHierUpdateServer     = "/api/v1.0/ServerHierarchy.UpdateServer"
	MethodSrvHierFindSlaveServers = "/api/v1.0/ServerHierarchy.FindSlaveServers"
)

func BuildGetChildServers(groupID int) map[string]any {
	return map[string]any{"nGroupId": groupID}
}

// ServerRegistration holds arguments for ServerHierarchy.RegisterServer.
// Certificate bytes are excluded from JSON marshaling and formatted output.
type ServerRegistration struct {
	DisplayName    string
	GroupID        int
	CertificateB64 string `json:"-"`
	NetAddress     string
	AdditionalInfo map[string]any
}

func BuildDelServer(serverID int) (map[string]any, error) {
	if serverID <= 0 {
		return nil, fmt.Errorf("%w: lServer must be positive", errInvalidArg)
	}
	return map[string]any{"lServer": serverID}, nil
}

func BuildFindSlaveServers(filter string, fieldsToReturn, fieldsToOrder []string, params map[string]any, maxLifeTime int) (map[string]any, error) {
	if err := accessValidateNonEmptyFields("pFieldsToReturn", fieldsToReturn); err != nil {
		return nil, err
	}
	if fieldsToOrder == nil {
		fieldsToOrder = []string{}
	}
	if params == nil {
		params = map[string]any{}
	}
	return map[string]any{
		"wstrFilter":      filter,
		"pFieldsToReturn": accessCopyStrings(fieldsToReturn),
		"pFieldsToOrder":  accessCopyStrings(fieldsToOrder),
		"pParams":         params,
		"lMaxLifeTime":    maxLifeTime,
	}, nil
}

func BuildGetNagentLocation(hostName string) (map[string]any, error) {
	if strings.TrimSpace(hostName) == "" {
		return nil, fmt.Errorf("%w: wsHostName is required", errInvalidArg)
	}
	return map[string]any{"wsHostName": hostName}, nil
}

func BuildGetServerInfo(serverID int, fields []string) (map[string]any, error) {
	if serverID <= 0 {
		return nil, fmt.Errorf("%w: lServer must be positive", errInvalidArg)
	}
	if err := accessValidateNonEmptyFields("pFields", fields); err != nil {
		return nil, err
	}
	return map[string]any{"lServer": serverID, "pFields": accessCopyStrings(fields)}, nil
}

func BuildGetSlaveServerLocation(slaveServerID int) (map[string]any, error) {
	if slaveServerID <= 0 {
		return nil, fmt.Errorf("%w: nSlaveServerId must be positive", errInvalidArg)
	}
	return map[string]any{"nSlaveServerId": slaveServerID}, nil
}

func BuildGetSlaveServerVsLocation(slaveServerID int, vsDisplayName string) (map[string]any, error) {
	if slaveServerID <= 0 {
		return nil, fmt.Errorf("%w: nSlaveServerId must be positive", errInvalidArg)
	}
	if strings.TrimSpace(vsDisplayName) == "" {
		return nil, fmt.Errorf("%w: wsVirtualServerDisplayName is required", errInvalidArg)
	}
	return map[string]any{
		"nSlaveServerId":             slaveServerID,
		"wsVirtualServerDisplayName": vsDisplayName,
	}, nil
}

func BuildRegisterServer(req ServerRegistration) (map[string]any, error) {
	if strings.TrimSpace(req.DisplayName) == "" {
		return nil, fmt.Errorf("%w: wstrDisplName is required", errInvalidArg)
	}
	if req.AdditionalInfo == nil {
		req.AdditionalInfo = map[string]any{}
	}
	return map[string]any{
		"wstrDisplName":   req.DisplayName,
		"nGroupId":        req.GroupID,
		"pCertificate":    req.CertificateB64,
		"wstrNetAddress":  req.NetAddress,
		"pAdditionalInfo": req.AdditionalInfo,
	}, nil
}

func BuildUpdateServer(serverID int, info map[string]any) (map[string]any, error) {
	if serverID <= 0 {
		return nil, fmt.Errorf("%w: lServer must be positive", errInvalidArg)
	}
	if info == nil {
		return nil, fmt.Errorf("%w: pInfo is required", errInvalidArg)
	}
	return map[string]any{"lServer": serverID, "pInfo": info}, nil
}

func DecodeSlaveServersHandle(body []byte) (AccessorHandle, error) {
	var wire struct {
		Count    int64  `json:"PxgRetVal"`
		Iterator string `json:"wstrIterator"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil || wire.Iterator == "" {
		return AccessorHandle{}, ErrMalformedResponse
	}
	return AccessorHandle{Count: wire.Count, Accessor: wire.Iterator}, nil
}

func (r ServerRegistration) String() string {
	return fmt.Sprintf("ServerRegistration{DisplayName:%q GroupID:%d CertificateB64:%s NetAddress:%q}",
		r.DisplayName, r.GroupID, redacted, r.NetAddress)
}

func (r ServerRegistration) GoString() string { return r.String() }
