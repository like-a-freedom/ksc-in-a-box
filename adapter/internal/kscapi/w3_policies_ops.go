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

func (c *Client) ListPolicyProfiles(ctx context.Context, budget *Budget, policyID, revision int64) ([]string, error) {
	req, err := BuildProfileEnumRequest(policyID, revision)
	if err != nil {
		return nil, err
	}
	var out []string
	err = c.CallEnvelope(ctx, budget, MethodProfileEnum, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2StringSliceRetValEnvelope(env)
		return derr
	})
	return out, err
}

func (c *Client) GetPolicyProfile(ctx context.Context, budget *Budget, policyID, revision int64, name string) (PolicyProfileAttrs, error) {
	req, err := BuildProfileGetRequest(policyID, revision, name)
	if err != nil {
		return PolicyProfileAttrs{}, err
	}
	var out PolicyProfileAttrs
	err = c.CallEnvelope(ctx, budget, MethodProfileGet, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeProfileAttrs(env.PxgRetVal)
		return derr
	})
	return out, err
}

func (c *Client) DeletePolicyProfile(ctx context.Context, budget *Budget, policyID int64, name string) error {
	req, err := BuildProfileDeleteRequest(policyID, name)
	if err != nil {
		return err
	}
	return c.CallRaw(ctx, budget, MethodProfileDelete, req, func([]byte) error { return nil })
}

func (c *Client) GetPolicyProfilePriorities(ctx context.Context, budget *Budget, policyID, revision int64) ([]string, error) {
	req, err := BuildProfileGetPrioritiesRequest(policyID, revision)
	if err != nil {
		return nil, err
	}
	var out []string
	err = c.CallEnvelope(ctx, budget, MethodProfileGetPriorities, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeW2StringSliceRetValEnvelope(env)
		return derr
	})
	return out, err
}
