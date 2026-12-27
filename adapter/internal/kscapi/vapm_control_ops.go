package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) IsVapmBaseReady(ctx context.Context, budget *Budget) (bool, error) {
	var out bool
	err := c.CallEnvelope(ctx, budget, MethodVapmIsVapmBaseReady, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeBoolRetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetVapmAttributesSetVersionNum(ctx context.Context, budget *Budget) (int64, error) {
	var out int64
	err := c.CallEnvelope(ctx, budget, MethodVapmGetAttributesSetVersionNum, map[string]any{}, func(env Envelope) error {
		var derr error
		out, derr = DecodeInt64RetVal(env)
		return derr
	})
	return out, err
}

func (c *Client) GetEulasIDsForPatchPrerequisites(ctx context.Context, budget *Budget, patchGlobalID int64, lcid int) ([]int64, error) {
	req, err := BuildVapmPatchPrereqRequest(patchGlobalID, lcid)
	if err != nil {
		return nil, err
	}
	var out []int64
	err = c.CallRaw(ctx, budget, MethodVapmGetEulasIdsForPatchPrereqs, req, func(body []byte) error {
		var derr error
		out, derr = DecodeVapmInt64SliceOut(body, "vecEulaIds")
		return derr
	})
	return out, err
}

func (c *Client) GetSupportedLcidsForPatchPrerequisites(ctx context.Context, budget *Budget, patchGlobalID int64, originalLcid int) ([]int, error) {
	req, err := BuildVapmSupportedLcidsRequest(patchGlobalID, originalLcid)
	if err != nil {
		return nil, err
	}
	var raw []int64
	err = c.CallRaw(ctx, budget, MethodVapmGetSupportedLcidsForPrereqs, req, func(body []byte) error {
		var derr error
		raw, derr = DecodeVapmInt64SliceOut(body, "vecLcids")
		return derr
	})
	if err != nil {
		return nil, err
	}
	out := make([]int, len(raw))
	for i, v := range raw {
		out[i] = int(v)
	}
	return out, nil
}

func (c *Client) DownloadPatchAsync(ctx context.Context, budget *Budget, patchGlobalID int64, lcid int, requestID string) error {
	req, err := BuildVapmDownloadPatchAsyncRequest(patchGlobalID, lcid, requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmDownloadPatchAsync, req)
}

func (c *Client) CancelDownloadPatch(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmCancelDownloadPatch, req)
}

func (c *Client) GetDownloadPatchResult(ctx context.Context, budget *Budget, requestID string) (VapmDownloadPatchResult, error) {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return VapmDownloadPatchResult{}, err
	}
	var out VapmDownloadPatchResult
	err = c.CallRaw(ctx, budget, MethodVapmGetDownloadPatchResult, req, func(body []byte) error {
		var derr error
		out, derr = DecodeVapmDownloadPatchResult(body)
		return derr
	})
	return out, err
}

func (c *Client) GetDownloadPatchDataChunk(ctx context.Context, budget *Budget, requestID string, startPos, maxSize int) ([]byte, error) {
	req, err := BuildVapmDownloadPatchChunkRequest(requestID, startPos, maxSize)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallRaw(ctx, budget, MethodVapmGetDownloadPatchDataChunk, req, func(body []byte) error {
		obj, derr := deliveryDecodeRawObject(body)
		if derr != nil {
			return derr
		}
		out, derr = deliveryDecodeBinary(obj["pChunk"])
		return derr
	})
	return out, err
}

func (c *Client) DeleteFilesForUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmDeleteFilesForUpdates, req)
}

func (c *Client) DeleteFilesForAllMicrosoftUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmDeleteFilesForAllMicrosoft, req)
}

func (c *Client) DeleteFilesForAll3rdPartyUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmDeleteFilesForAll3rdParty, req)
}

func (c *Client) DeleteFilesForAllUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmDeleteFilesForAllUpdates, req)
}

func (c *Client) CancelDeleteFilesForUpdates(ctx context.Context, budget *Budget, requestID string) error {
	req, err := BuildVapmRequestIDRequest(requestID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmCancelDeleteFilesForUpdates, req)
}

func (c *Client) InitiateVapmDownload(ctx context.Context, budget *Budget, updateSource int) error {
	return c.CallAck(ctx, budget, MethodVapmInitiateDownload, BuildVapmUpdateLangsRequest(updateSource))
}

func (c *Client) GetUpdateSupportedLanguagesFilter(ctx context.Context, budget *Budget, updateSource int) ([]string, error) {
	var out []string
	err := c.CallRaw(ctx, budget, MethodVapmGetUpdateSupportedLangFilter, BuildVapmUpdateLangsRequest(updateSource), func(body []byte) error {
		var derr error
		out, derr = DecodeVapmStringSliceOut(body, "vecLanguages")
		return derr
	})
	return out, err
}

func (c *Client) GetPendingRulesTasks(ctx context.Context, budget *Budget) ([]string, error) {
	var out []string
	err := c.CallRaw(ctx, budget, MethodVapmGetPendingRulesTasks, map[string]any{}, func(body []byte) error {
		var derr error
		out, derr = DecodeVapmStringSliceOut(body, "vecTaskIds")
		return derr
	})
	return out, err
}

func (c *Client) ChangePatchApproval(ctx context.Context, budget *Budget, updates []any, approvalState int) error {
	req, err := BuildVapmChangeApprovalRequest(updates, approvalState)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmChangeApproval, req)
}

func (c *Client) GetEulasIDsForUpdates(ctx context.Context, budget *Budget, updates []any, lcid int) ([]int64, error) {
	var out []int64
	err := c.CallRaw(ctx, budget, MethodVapmGetEulasIdsForUpdates, BuildVapmUpdatesEulaRequest(updates, lcid), func(body []byte) error {
		var derr error
		out, derr = DecodeVapmInt64SliceOut(body, "vecEulaIds")
		return derr
	})
	return out, err
}

func (c *Client) GetVapmEulaParams(ctx context.Context, budget *Budget, eulaID int64) (*VapmEulaParams, error) {
	req, err := BuildVapmEulaIDRequest(eulaID)
	if err != nil {
		return nil, err
	}
	var out *VapmEulaParams
	err = c.CallRaw(ctx, budget, MethodVapmGetEulaParams, req, func(body []byte) error {
		var derr error
		out, derr = DecodeVapmEulaParams(body)
		return derr
	})
	return out, err
}

func (c *Client) GetVapmEulasInfo(ctx context.Context, budget *Budget, eulaIDs []int64) ([]map[string]jsontext.Value, error) {
	req, err := BuildVapmEulaDecisionRequest(eulaIDs)
	if err != nil {
		return nil, err
	}
	var out []map[string]jsontext.Value
	err = c.CallRaw(ctx, budget, MethodVapmGetEulasInfo, req, func(body []byte) error {
		var derr error
		out, derr = DecodeVapmEulasInfo(body)
		return derr
	})
	return out, err
}

func (c *Client) AcceptVapmEulas(ctx context.Context, budget *Budget, eulaIDs []int64) error {
	req, err := BuildVapmEulaDecisionRequest(eulaIDs)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmAcceptEulas, req)
}

func (c *Client) DeclineVapmEulas(ctx context.Context, budget *Budget, eulaIDs []int64) error {
	req, err := BuildVapmEulaDecisionRequest(eulaIDs)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmDeclineEulas, req)
}

func (c *Client) ChangeVulnerabilityIgnorance(ctx context.Context, budget *Budget, vulnUID, hostID string, ignore bool) error {
	req, err := BuildVapmVulnIgnoranceRequest(vulnUID, hostID, ignore)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmChangeVulnerabilityIgnorance, req)
}

func (c *Client) SetPackagesToFixVulnerability(ctx context.Context, budget *Budget, vulnUID string, packages []any, params map[string]any) error {
	req, err := BuildVapmSetPackagesToFixVulnRequest(vulnUID, packages, params)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodVapmSetPackagesToFixVulnerability, req)
}

func (c *Client) GetEulasIDsForVulnerabilitiesPatches(ctx context.Context, budget *Budget, vulns []any, lcid int) ([]int64, error) {
	var out []int64
	err := c.CallRaw(ctx, budget, MethodVapmGetEulasIdsForVulnPatches, BuildVapmVulnEulasRequest(vulns, lcid), func(body []byte) error {
		var derr error
		out, derr = DecodeVapmInt64SliceOut(body, "vecEulaIds")
		return derr
	})
	return out, err
}

func (c *Client) GetEulasIDsForVulnerabilitiesPatches2(ctx context.Context, budget *Budget, vulns []any, lcid int, params map[string]any) ([]int64, error) {
	var out []int64
	err := c.CallRaw(ctx, budget, MethodVapmGetEulasIdsForVulnPatches2, BuildVapmVulnEulas2Request(vulns, lcid, params), func(body []byte) error {
		var derr error
		out, derr = DecodeVapmInt64SliceOut(body, "vecEulaIds")
		return derr
	})
	return out, err
}
