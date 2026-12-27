package kscapi

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

type SrvSsRevisionSectionRef struct {
	ID      string
	Product string
	Version string
	Section string
}

const (
	MethodSrvSsRevisionOpen        = "/api/v1.0/SrvSsRevision.SsRevision_Open"
	MethodSrvSsRevisionClose       = "/api/v1.0/SrvSsRevision.SsRevision_Close"
	MethodSrvSsRevisionGetNames    = "/api/v1.0/SrvSsRevision.SsRevision_GetNames"
	MethodSrvSsRevisionReadSection = "/api/v1.0/SrvSsRevision.SsRevision_ReadSection"
	SrvSsTypeSettings              = "SS_SETTINGS"
)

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
