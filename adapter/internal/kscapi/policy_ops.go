package kscapi

import "context"

func (c *Client) ListPoliciesForGroup(ctx context.Context, budget *Budget, groupID int64) ([]PolicyData, error) {
	req, err := BuildPolicyGetForGroupRequest(groupID)
	if err != nil {
		return nil, err
	}
	var out []PolicyData
	err = c.CallEnvelope(ctx, budget, MethodPolicyGetForGroup, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyList(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ListEffectivePoliciesForGroup(ctx context.Context, budget *Budget, groupID int64) ([]PolicyData, error) {
	req, err := BuildPolicyGetEffectiveForGroupRequest(groupID)
	if err != nil {
		return nil, err
	}
	var out []PolicyData
	err = c.CallEnvelope(ctx, budget, MethodPolicyGetEffectiveForGroup, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyList(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) GetPolicyData(ctx context.Context, budget *Budget, policyID int64) (PolicyData, error) {
	req, err := BuildPolicyGetDataRequest(policyID)
	if err != nil {
		return PolicyData{}, err
	}
	var out PolicyData
	err = c.CallEnvelope(ctx, budget, MethodPolicyGetData, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyData(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) DeletePolicy(ctx context.Context, budget *Budget, policyID int64) error {
	req, err := BuildPolicyDeleteRequest(policyID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPolicyDelete, req)
}

func (c *Client) MakePolicyActive(ctx context.Context, budget *Budget, policyID int64, active bool) error {
	req, err := BuildPolicyMakeActiveRequest(policyID, active)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPolicyMakeActive, req)
}

func (c *Client) MakePolicyRoaming(ctx context.Context, budget *Budget, policyID int64) error {
	req, err := BuildPolicyMakeRoamingRequest(policyID)
	if err != nil {
		return err
	}
	return c.CallAck(ctx, budget, MethodPolicyMakeRoaming, req)
}

func (c *Client) GetOutbreakPolicies(ctx context.Context, budget *Budget) ([]OutbreakPolicy, error) {
	var out []OutbreakPolicy
	err := c.CallEnvelope(ctx, budget, MethodPolicyGetOutbreak, BuildPolicyGetOutbreakRequest(), func(env Envelope) error {
		var derr error
		out, derr = DecodeOutbreakPolicies(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) ExportPolicy(ctx context.Context, budget *Budget, policyID int64) ([]byte, error) {
	req, err := BuildPolicyExportRequest(policyID)
	if err != nil {
		return nil, err
	}
	var out []byte
	err = c.CallEnvelope(ctx, budget, MethodPolicyExport, req, func(env Envelope) error {
		var derr error
		out, derr = DecodePolicyBinaryBlob(env.PxgRetVal)
		return derr
	})
	return out, err
}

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
