package kscapi

import "fmt"

import (
	"encoding/base64"
	json "encoding/json/v2"
	"strings"
)

const (
	MethodKillChainGetByIDs  = "/api/v1.0/KillChain.GetByIDs"
	MethodKillChainGetByIDs2 = "/api/v1.0/KillChain.GetByIDs2"
)

// KillChainResult holds KillChain.GetByIDs / GetByIDs2 output.
type KillChainResult struct {
	Data   []byte `json:"-"`
	Status int
}

func BuildKillChainGetByIDsRequest(hostID, elementID string) (map[string]any, error) {
	if strings.TrimSpace(hostID) == "" || strings.TrimSpace(elementID) == "" {
		return nil, ErrInvalidTransportCfg
	}
	return map[string]any{"wstrHostID": hostID, "wstrElementID": elementID}, nil
}

func BuildKillChainGetByIDs2Request(hostID, productName, productVersion, elementID string) (map[string]any, error) {
	req, err := BuildKillChainGetByIDsRequest(hostID, elementID)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(productName) == "" || strings.TrimSpace(productVersion) == "" {
		return nil, ErrInvalidTransportCfg
	}
	req["wstrProductName"] = productName
	req["wstrProductVersion"] = productVersion
	return req, nil
}

func DecodeKillChainResponse(body []byte) (KillChainResult, error) {
	m, err := eventDecodeTopObject(body)
	if err != nil {
		return KillChainResult{}, err
	}
	status, err := eventReqInt(m, "nResStatus")
	if err != nil {
		return KillChainResult{}, err
	}
	rawData, ok := m["PxgRetVal"]
	if !ok {
		return KillChainResult{}, ErrMalformedResponse
	}
	var b64 string
	if rawData.Kind() != 'n' {
		if err := json.Unmarshal(rawData, &b64); err != nil {
			return KillChainResult{}, ErrMalformedResponse
		}
	}
	var decoded []byte
	if b64 != "" {
		decoded, err = base64.StdEncoding.DecodeString(b64)
		if err != nil {
			return KillChainResult{}, ErrMalformedResponse
		}
	}
	return KillChainResult{Data: decoded, Status: status}, nil
}

func (k KillChainResult) String() string {
	return fmt.Sprintf("kscapi.KillChainResult{status:%d,bytes:%d}", k.Status, len(k.Data))
}

func (k KillChainResult) GoString() string { return k.String() }
