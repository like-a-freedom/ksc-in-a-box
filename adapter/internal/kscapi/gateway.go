package kscapi

import (
	jsontext "encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"strings"
)

const (
	MethodCgwGetSlaveServerLocation      = "/api/v1.0/CgwHelper.GetSlaveServerLocation"
	MethodCgwGetSlaveServerVsLocation    = "/api/v1.0/CgwHelper.GetSlaveServerVsLocation"
	MethodCgwGetNagentLocation           = "/api/v1.0/CgwHelper.GetNagentLocation"
	MethodGwPrepareConnection            = "/api/v1.0/GatewayConnection.PrepareGatewayConnection"
	MethodGwPrepareToSecondaryServer     = "/api/v1.0/GatewayConnection.PrepareGatewayConnectionToSecondaryServer"
	MethodGwPrepareTunnelConnection      = "/api/v1.0/GatewayConnection.PrepareTunnelConnection"
	MethodGwPrepareHybridToSecondaryPort = "/api/v1.0/GatewayConnection.PrepareHybridGatewayConnectionToSecondaryServerPort"
	MethodGwCloseHybridToSecondaryPort   = "/api/v1.0/GatewayConnection.CloseHybridGatewayConnectionToSecondaryServerPort"
)

// GatewayAuthTicket wraps an opaque connection gateway authentication key.
// It is redacted from JSON encoding and string formatting.
type GatewayAuthTicket struct {
	AuthKey string `json:"-"`
}

func (t GatewayAuthTicket) String() string {
	return fmt.Sprintf("GatewayAuthTicket{AuthKey:%s}", redacted)
}

func (t GatewayAuthTicket) GoString() string { return t.String() }

// HybridGatewaySession wraps an opaque hybrid gateway tunnel session ID.
type HybridGatewaySession struct {
	TSessionID string `json:"-"`
}

func (s HybridGatewaySession) String() string {
	return fmt.Sprintf("HybridGatewaySession{TSessionID:%s}", redacted)
}

func (s HybridGatewaySession) GoString() string { return s.String() }

func BuildPrepareGatewayConnection(locations []map[string]any) (map[string]any, error) {
	if len(locations) == 0 {
		return nil, fmt.Errorf("%w: pLocations must be non-empty", errInvalidArg)
	}
	return map[string]any{"pLocations": locations}, nil
}

func BuildPrepareGatewayToSecondaryServer(srvInstanceID string) (map[string]any, error) {
	if strings.TrimSpace(srvInstanceID) == "" {
		return nil, fmt.Errorf("%w: srvInstanceId is required", errInvalidArg)
	}
	return map[string]any{"srvInstanceId": srvInstanceID}, nil
}

func BuildPrepareHybridGateway(slaveInstanceID, targetHostID, targetCertPubB64 string, targetPort int) (map[string]any, error) {
	if strings.TrimSpace(slaveInstanceID) == "" || strings.TrimSpace(targetHostID) == "" {
		return nil, fmt.Errorf("%w: server instance ID and target host ID are required", errInvalidArg)
	}
	if targetPort <= 0 || targetPort > 65535 {
		return nil, fmt.Errorf("%w: nTargetPort must be 1..65535", errInvalidArg)
	}
	return map[string]any{
		"wstrTargetSlaveServerInstanceId": slaveInstanceID,
		"wstrTargetHostId":                targetHostID,
		"pTargetCertPub":                  targetCertPubB64,
		"nTargetPort":                     targetPort,
	}, nil
}

func BuildCloseHybridGateway(session HybridGatewaySession) (map[string]any, error) {
	if strings.TrimSpace(session.TSessionID) == "" {
		return nil, fmt.Errorf("%w: szwTSessionId is required", errInvalidArg)
	}
	return map[string]any{"szwTSessionId": session.TSessionID}, nil
}

func DecodeGatewayAuthTicket(body []byte) (GatewayAuthTicket, error) {
	var wire struct {
		AuthKey string `json:"wstrAuthKey"`
	}
	if err := accessUnmarshalRaw(body, &wire); err != nil || wire.AuthKey == "" {
		return GatewayAuthTicket{}, ErrMalformedResponse
	}
	return GatewayAuthTicket{AuthKey: wire.AuthKey}, nil
}

func DecodeHybridGatewaySession(raw jsontext.Value) (HybridGatewaySession, error) {
	var sid string
	if err := json.Unmarshal(raw, &sid); err != nil || sid == "" {
		return HybridGatewaySession{}, ErrMalformedResponse
	}
	return HybridGatewaySession{TSessionID: sid}, nil
}

func BuildPrepareTunnelConnection(locations []map[string]any, targetHostName string, targetPort int) (map[string]any, error) {
	if len(locations) == 0 {
		return nil, fmt.Errorf("%w: pLocations must be non-empty", errInvalidArg)
	}
	if strings.TrimSpace(targetHostName) == "" {
		return nil, fmt.Errorf("%w: szwTargetHostName is required", errInvalidArg)
	}
	if targetPort <= 0 || targetPort > 65535 {
		return nil, fmt.Errorf("%w: nTargetPort must be 1..65535", errInvalidArg)
	}
	return map[string]any{
		"pLocations":        locations,
		"szwTargetHostName": targetHostName,
		"nTargetPort":       targetPort,
	}, nil
}
