package kscapi

import (
	"context"
	"encoding/json/jsontext"
)

// --- ExtAud ---

func (c *Client) GetExtAudRevision(ctx context.Context, budget *Budget, objID int64, objType ExtAudObjectType, revision int64) (ExtAudRevision, error) {
	req, err := BuildExtAudGetRevisionRequest(objID, objType, revision)
	if err != nil {
		return ExtAudRevision{}, err
	}
	var out ExtAudRevision
	err = c.CallRaw(ctx, budget, MethodExtAudGetRevision, req, func(body []byte) error {
		var derr error
		out, derr = DecodeExtAudGetRevisionResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) UpdateExtAudRevisionDesc(ctx context.Context, budget *Budget, objID int64, objType ExtAudObjectType, revision int64, description string) error {
	req, err := BuildExtAudUpdateRevisionDescRequest(objID, objType, revision, description)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodExtAudUpdateRevisionDesc, req)
}

func (c *Client) FinalDeleteExtAud(ctx context.Context, budget *Budget, objects []ExtAudObjectRef) error {
	req, err := BuildExtAudFinalDeleteRequest(objects)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodExtAudFinalDelete, req)
}

// --- Policy mutations ---

func (c *Client) AddPolicy(ctx context.Context, budget *Budget, in PolicyCreateInput) (int64, error) {
	req, err := BuildPolicyAddRequest(in)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodPolicyAdd, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyIDResult(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) UpdatePolicyDataNative(ctx context.Context, budget *Budget, policyID int64, in PolicyUpdateInput) error {
	req, err := BuildPolicyUpdateDataRequest(policyID, in)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPolicyUpdateData, req)
}

func (c *Client) CopyOrMovePolicy(ctx context.Context, budget *Budget, policyID, newGroupID int64, deleteOrigin bool, opts PolicyCopyOptions) (int64, error) {
	req, err := BuildPolicyCopyOrMoveRequest(policyID, newGroupID, deleteOrigin, opts)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodPolicyCopyOrMove, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyIDResult(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) SetOutbreakPolicies(ctx context.Context, budget *Budget, entries []OutbreakPolicy) error {
	req, err := BuildPolicySetOutbreakRequest(entries)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPolicySetOutbreak, req)
}

func (c *Client) GetPolicyContents(ctx context.Context, budget *Budget, policyID, revisionID, lifeTimeMs int64, useApplyAsync bool) (string, error) {
	req, err := BuildPolicyGetContentsRequest(policyID, revisionID, lifeTimeMs, useApplyAsync)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPolicyGetContents, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyStringResult(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) RevertPolicyToRevision(ctx context.Context, budget *Budget, policyID, revisionID int64) (PolicyRevisionResult, error) {
	req, err := BuildPolicyRevertToRevisionRequest(policyID, revisionID)
	if err != nil {
		return PolicyRevisionResult{}, err
	}
	var out PolicyRevisionResult
	err = c.CallRaw(ctx, budget, MethodPolicyRevertToRevision, req, func(body []byte) error {
		var derr error
		out, derr = DecodePolicyNewRevisionResponse(body)
		return derr
	})
	return out, err
}

func (c *Client) ImportPolicy(ctx context.Context, budget *Budget, groupID int64, data []byte) (int64, error) {
	req, err := BuildPolicyImportRequest(groupID, data)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodPolicyImport, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyIDResult(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ExportPolicy2(ctx context.Context, budget *Budget, policyID int64) (string, error) {
	req, err := BuildPolicyExport2Request(policyID)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodPolicyExport2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyStringResult(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ImportPolicy2(ctx context.Context, budget *Budget, fileURL string, groupID int64, importAsInactive bool) (int64, error) {
	req, err := BuildPolicyImport2Request(fileURL, groupID, importAsInactive)
	if err != nil {
		return 0, err
	}
	var out int64
	err = c.CallEnvelope(ctx, budget, MethodPolicyImport2, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyIDResult(env.PxgRetVal)
		return derr
	})
	return out, err
}

// --- PolicyProfiles ---

func (c *Client) AddPolicyProfile(ctx context.Context, budget *Budget, policyID int64, name string, attrs map[string]any, lifeTimeMs int64, useApplyAsync bool) (string, error) {
	req, err := BuildProfileAddRequest(policyID, name, attrs, lifeTimeMs, useApplyAsync)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodProfileAdd, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyStringResult(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) UpdatePolicyProfile(ctx context.Context, budget *Budget, policyID int64, name string, attrsToUpdate map[string]any) error {
	req, err := BuildProfileUpdateRequest(policyID, name, attrsToUpdate)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodProfileUpdate, req)
}

func (c *Client) RenamePolicyProfile(ctx context.Context, budget *Budget, policyID int64, existingName, newName string) error {
	req, err := BuildProfileRenameRequest(policyID, existingName, newName)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodProfileRename, req)
}

func (c *Client) GetPolicyProfileSettings(ctx context.Context, budget *Budget, policyID, revision int64, name string, lifeTimeMs int64, useApplyAsync bool) (string, error) {
	req, err := BuildProfileGetSettingsRequest(policyID, revision, name, lifeTimeMs, useApplyAsync)
	if err != nil {
		return "", err
	}
	var out string
	err = c.CallEnvelope(ctx, budget, MethodProfileGetSettings, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyStringResult(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) PutPolicyProfilePriorities(ctx context.Context, budget *Budget, policyID int64, names []string) error {
	req, err := BuildProfilePutPrioritiesRequest(policyID, names)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodProfilePutPriorities, req)
}

func (c *Client) GetEffectivePolicyContents(ctx context.Context, budget *Budget, policyID int64, hostID string, lifeTimeMs int64) (map[string]jsontext.Value, error) {
	req, err := BuildProfileGetEffectiveContentsRequest(policyID, hostID, lifeTimeMs)
	if err != nil {
		return nil, err
	}
	var out map[string]jsontext.Value
	err = c.CallEnvelope(ctx, budget, MethodProfileGetEffectiveContents, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2ParamsRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) ExportPolicyProfile(ctx context.Context, budget *Budget, policyID int64, name string) ([]byte, error) {
	req, err := BuildProfileExportRequest(policyID, name)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallEnvelope(ctx, budget, MethodProfileExport, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyBinaryBlob(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ImportPolicyProfile(ctx context.Context, budget *Budget, policyID int64, data []byte) (PolicyProfileImportResult, error) {
	req, err := BuildProfileImportRequest(policyID, data)
	if err != nil {
		return PolicyProfileImportResult{}, err
	}
	var out PolicyProfileImportResult
	err = c.CallRaw(ctx, budget, MethodProfileImport, req, func(body []byte) error {
		var derr error
		out, derr = DecodeProfileImportResponse(body)
		return derr
	})
	return out, err
}
