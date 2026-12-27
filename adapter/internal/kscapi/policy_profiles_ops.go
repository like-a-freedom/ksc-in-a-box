package kscapi

import (
	"context"
	jsontext "encoding/json/jsontext"
)

func (c *Client) ListPolicyProfiles(ctx context.Context, budget *Budget, policyID, revision int64) ([]string, error) {
	req, err := BuildProfileEnumRequest(policyID, revision)
	if err != nil {
		return nil, err
	}
	var out []string
	err = c.CallEnvelope(ctx, budget, MethodProfileEnum, req, func(env Envelope) error {
		var derr error
		out, derr = DecodeStringSliceRetValEnvelope(env)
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
		out, derr = DecodeStringSliceRetValEnvelope(env)
		return derr
	})
	return out, err
}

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
		out, derr = DecodeParamsRetValEnvelope(env)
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
