package kscapi

import (
	jsontext "encoding/json/jsontext"
	"errors"
)

const (
	MethodVapmGetEulasIdsForPatchPrereqs    = "/api/v1.0/VapmControlApi.GetEulasIdsForPatchPrerequisites"
	MethodVapmGetSupportedLcidsForPrereqs   = "/api/v1.0/VapmControlApi.GetSupportedLcidsForPatchPrerequisites"
	MethodVapmDownloadPatchAsync            = "/api/v1.0/VapmControlApi.DownloadPatchAsync"
	MethodVapmCancelDownloadPatch           = "/api/v1.0/VapmControlApi.CancelDownloadPatch"
	MethodVapmGetDownloadPatchResult        = "/api/v1.0/VapmControlApi.GetDownloadPatchResult"
	MethodVapmGetDownloadPatchDataChunk     = "/api/v1.0/VapmControlApi.GetDownloadPatchDataChunk"
	MethodVapmDeleteFilesForUpdates         = "/api/v1.0/VapmControlApi.DeleteFilesForUpdates"
	MethodVapmDeleteFilesForAllMicrosoft    = "/api/v1.0/VapmControlApi.DeleteFilesForAllMicrosoftUpdates"
	MethodVapmDeleteFilesForAll3rdParty     = "/api/v1.0/VapmControlApi.DeleteFilesForAll3rdPartyUpdates"
	MethodVapmDeleteFilesForAllUpdates      = "/api/v1.0/VapmControlApi.DeleteFilesForAllUpdates"
	MethodVapmCancelDeleteFilesForUpdates   = "/api/v1.0/VapmControlApi.CancelDeleteFilesForUpdates"
	MethodVapmGetAttributesSetVersionNum    = "/api/v1.0/VapmControlApi.GetAttributesSetVersionNum"
	MethodVapmInitiateDownload              = "/api/v1.0/VapmControlApi.InitiateDownload"
	MethodVapmGetUpdateSupportedLangFilter  = "/api/v1.0/VapmControlApi.GetUpdateSupportedLanguagesFilter"
	MethodVapmGetPendingRulesTasks          = "/api/v1.0/VapmControlApi.GetPendingRulesTasks"
	MethodVapmChangeApproval                = "/api/v1.0/VapmControlApi.ChangeApproval"
	MethodVapmGetEulasIdsForUpdates         = "/api/v1.0/VapmControlApi.GetEulasIdsForUpdates"
	MethodVapmGetEulaParams                 = "/api/v1.0/VapmControlApi.GetEulaParams"
	MethodVapmGetEulasInfo                  = "/api/v1.0/VapmControlApi.GetEulasInfo"
	MethodVapmAcceptEulas                   = "/api/v1.0/VapmControlApi.AcceptEulas"
	MethodVapmDeclineEulas                  = "/api/v1.0/VapmControlApi.DeclineEulas"
	MethodVapmChangeVulnerabilityIgnorance  = "/api/v1.0/VapmControlApi.ChangeVulnerabilityIgnorance"
	MethodVapmSetPackagesToFixVulnerability = "/api/v1.0/VapmControlApi.SetPackagesToFixVulnerability"
	MethodVapmGetEulasIdsForVulnPatches     = "/api/v1.0/VapmControlApi.GetEulasIdsForVulnerabilitiesPatches"
	MethodVapmGetEulasIdsForVulnPatches2    = "/api/v1.0/VapmControlApi.GetEulasIdsForVulnerabilitiesPatches2"
	MethodVapmIsVapmBaseReady               = "/api/v1.0/VapmControlApi.IsVapmBaseReady"
)

// --- VapmControlApi (26) ---

type VapmDownloadPatchResult struct {
	FileName string
	Size     int64
}

type VapmEulaParams struct {
	LCID   int64
	Source int64
	EULA   string
}

func BuildVapmPatchPrereqRequest(patchGlobalID int64, lcid int) (map[string]any, error) {
	if err := deliveryRequirePositive("llPatchGlobalId", patchGlobalID); err != nil {
		return nil, err
	}
	if lcid <= 0 {
		return nil, errors.New("kscapi: delivery nLCID must be positive")
	}
	return map[string]any{"llPatchGlobalId": patchGlobalID, "nLCID": lcid}, nil
}

func BuildVapmSupportedLcidsRequest(patchGlobalID int64, originalLcid int) (map[string]any, error) {
	if err := deliveryRequirePositive("llPatchGlobalId", patchGlobalID); err != nil {
		return nil, err
	}
	return map[string]any{"llPatchGlobalId": patchGlobalID, "nOriginalLcid": originalLcid}, nil
}

func BuildVapmDownloadPatchAsyncRequest(patchGlobalID int64, lcid int, requestID string) (map[string]any, error) {
	if err := deliveryRequirePositive("llPatchGlbId", patchGlobalID); err != nil {
		return nil, err
	}
	if err := deliveryRequireNonEmpty("wstrRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"llPatchGlbId": patchGlobalID, "nLcid": lcid, "wstrRequestId": requestID}, nil
}

func BuildVapmRequestIDRequest(requestID string) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrRequestId", requestID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrRequestId": requestID}, nil
}

func BuildVapmDownloadPatchChunkRequest(requestID string, startPos, maxSize int) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrRequestId", requestID); err != nil {
		return nil, err
	}
	if startPos < 0 || maxSize <= 0 {
		return nil, errors.New("kscapi: delivery GetDownloadPatchDataChunk requires startPos >= 0 and maxSize > 0")
	}
	return map[string]any{"wstrRequestId": requestID, "nStartPos": startPos, "nSizeMax": maxSize}, nil
}

func BuildVapmUpdateLangsRequest(updateSource int) map[string]any {
	return map[string]any{"nUpdateSource": updateSource}
}

func BuildVapmChangeApprovalRequest(updates []any, approvalState int) (map[string]any, error) {
	if len(updates) == 0 {
		return nil, errors.New("kscapi: delivery pUpdates must not be empty")
	}
	return map[string]any{"pUpdates": updates, "nApprovementState": approvalState}, nil
}

func BuildVapmUpdatesEulaRequest(updates []any, lcid int) map[string]any {
	if updates == nil {
		updates = []any{}
	}
	return map[string]any{"pUpdates": updates, "nLcid": lcid}
}

func BuildVapmEulaIDRequest(eulaID int64) (map[string]any, error) {
	if err := deliveryRequirePositive("nEulaId", eulaID); err != nil {
		return nil, err
	}
	return map[string]any{"nEulaId": eulaID}, nil
}

func BuildVapmEulaDecisionRequest(eulaIDs []int64) (map[string]any, error) {
	if len(eulaIDs) == 0 {
		return nil, errors.New("kscapi: delivery pEulaIDs must not be empty")
	}
	return map[string]any{"pEulaIDs": eulaIDs}, nil
}

func BuildVapmVulnIgnoranceRequest(vulnUID, hostID string, ignore bool) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrVulnerabilityUid", vulnUID); err != nil {
		return nil, err
	}
	if err := deliveryRequireNonEmpty("wstrHostId", hostID); err != nil {
		return nil, err
	}
	return map[string]any{"wstrVulnerabilityUid": vulnUID, "wstrHostId": hostID, "bIgnore": ignore}, nil
}

func BuildVapmSetPackagesToFixVulnRequest(vulnUID string, packages []any, params map[string]any) (map[string]any, error) {
	if err := deliveryRequireNonEmpty("wstrVulnerabilityUid", vulnUID); err != nil {
		return nil, err
	}
	if packages == nil {
		packages = []any{}
	}
	return map[string]any{"wstrVulnerabilityUid": vulnUID, "pPackages": packages, "pParams": deliveryEnsureMap(params)}, nil
}

func BuildVapmVulnEulasRequest(vulns []any, lcid int) map[string]any {
	if vulns == nil {
		vulns = []any{}
	}
	return map[string]any{"pVulnerabilities": vulns, "nLCID": lcid}
}

func BuildVapmVulnEulas2Request(vulns []any, lcid int, params map[string]any) map[string]any {
	if vulns == nil {
		vulns = []any{}
	}
	return map[string]any{"pVulnerabilities": vulns, "nLCID": lcid, "pParams": deliveryEnsureMap(params)}
}

func DecodeVapmInt64SliceOut(body []byte, key string) ([]int64, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	return deliveryOptInt64Slice(obj[key])
}

func DecodeVapmStringSliceOut(body []byte, key string) ([]string, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	return deliveryOptStringSlice(obj[key])
}

func DecodeVapmDownloadPatchResult(body []byte) (VapmDownloadPatchResult, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return VapmDownloadPatchResult{}, err
	}
	name, _, err := deliveryOptString(obj["wstrFileName"])
	if err != nil {
		return VapmDownloadPatchResult{}, ErrMalformedResponse
	}
	size, _, err := deliveryOptInt64(obj["nSize"])
	if err != nil {
		return VapmDownloadPatchResult{}, ErrMalformedResponse
	}
	return VapmDownloadPatchResult{FileName: name, Size: size}, nil
}

func DecodeVapmEulaParams(body []byte) (*VapmEulaParams, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	m, err := deliveryDecodeParamsMap(obj["pEulaParams"])
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, nil
	}
	var out VapmEulaParams
	if out.LCID, _, err = deliveryOptInt64(m["nLCID"]); err != nil {
		return nil, err
	}
	if out.Source, _, err = deliveryOptInt64(m["nSource"]); err != nil {
		return nil, err
	}
	if out.EULA, _, err = deliveryOptString(m["strEULA"]); err != nil {
		return nil, err
	}
	return &out, nil
}

func DecodeVapmEulasInfo(body []byte) ([]map[string]jsontext.Value, error) {
	obj, err := deliveryDecodeRawObject(body)
	if err != nil {
		return nil, err
	}
	return deliveryDecodeParamsSlice(obj["pEulasInfo"])
}
