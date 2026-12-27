package kscapi

import (
	"errors"
	"strings"
)

type SsContentsSectionRef struct {
	ID      string
	Product string
	Version string
	Section string
}

// SrvSsRevisionSectionRef addresses one section inside an opened SrvSsRevision handle.
const (
	MethodSsGetNames      = "/api/v1.0/SsContents.SS_GetNames"
	MethodSsAdd           = "/api/v1.0/SsContents.Ss_Add"
	MethodSsClear         = "/api/v1.0/SsContents.Ss_Clear"
	MethodSsCreateSection = "/api/v1.0/SsContents.Ss_CreateSection"
	MethodSsDeleteSection = "/api/v1.0/SsContents.Ss_DeleteSection"
)

// --- SsContents builders ---

// BuildSsReadRequest builds the payload for SsContents.Ss_Read.
func BuildSsReadRequest(ref SsContentsSectionRef) (map[string]any, error) {
	return policyBuildSsSectionRef(ref)
}

// BuildSsGetNamesRequest builds the payload for SsContents.SS_GetNames.
// product and version are optional per live probe.
func BuildSsGetNamesRequest(id, product, version string) (map[string]any, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("kscapi: SsContents wstrID is required")
	}
	req := map[string]any{"wstrID": id}
	if product != "" {
		req["wstrProduct"] = product
	}
	if version != "" {
		req["wstrVersion"] = version
	}
	return req, nil
}

// BuildSsUpdateRequest builds the payload for SsContents.Ss_Update.
func BuildSsUpdateRequest(ref SsContentsSectionRef, newData map[string]any) (map[string]any, error) {
	return policyBuildSsDataMutation(ref, "pNewData", newData)
}

// BuildSsAddRequest builds the payload for SsContents.Ss_Add.
func BuildSsAddRequest(ref SsContentsSectionRef, newData map[string]any) (map[string]any, error) {
	return policyBuildSsDataMutation(ref, "pNewData", newData)
}

// BuildSsReplaceRequest builds the payload for SsContents.Ss_Replace.
func BuildSsReplaceRequest(ref SsContentsSectionRef, newData map[string]any) (map[string]any, error) {
	return policyBuildSsDataMutation(ref, "pNewData", newData)
}

// BuildSsClearRequest builds the payload for SsContents.Ss_Clear.
func BuildSsClearRequest(ref SsContentsSectionRef, newData map[string]any) (map[string]any, error) {
	return policyBuildSsDataMutation(ref, "pNewData", newData)
}

// BuildSsDeleteRequest builds the payload for SsContents.Ss_Delete (note key pData).
func BuildSsDeleteRequest(ref SsContentsSectionRef, data map[string]any) (map[string]any, error) {
	return policyBuildSsDataMutation(ref, "pData", data)
}

// BuildSsCreateSectionRequest builds the payload for SsContents.Ss_CreateSection.
func BuildSsCreateSectionRequest(ref SsContentsSectionRef) (map[string]any, error) {
	return policyBuildSsSectionRef(ref)
}

// BuildSsDeleteSectionRequest builds the payload for SsContents.Ss_DeleteSection.
func BuildSsDeleteSectionRequest(ref SsContentsSectionRef) (map[string]any, error) {
	return policyBuildSsSectionRef(ref)
}

// BuildSsApplyRequest builds the payload for SsContents.Ss_Apply.
func BuildSsApplyRequest(id string) (map[string]any, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("kscapi: SsContents wstrID is required")
	}
	return map[string]any{"wstrID": id}, nil
}

// BuildSsReleaseRequest builds the payload for SsContents.Ss_Release.
func BuildSsReleaseRequest(id string) (map[string]any, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("kscapi: SsContents wstrID is required")
	}
	return map[string]any{"wstrID": id}, nil
}

// BuildSsApplyAsyncRequest builds the payload for SsContents.Ss_ApplyAsync.
func BuildSsApplyAsyncRequest(id string) (map[string]any, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("kscapi: SsContents wstrID is required")
	}
	return map[string]any{"wstrID": id}, nil
}
