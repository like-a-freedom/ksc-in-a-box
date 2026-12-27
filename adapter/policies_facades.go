package kscapiadapter

import (
	"context"
	jsontext "encoding/json/jsontext"
	kscapi "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/kscapi"
	telemetry "github.com/like-a-freedom/ksc-in-a-box/adapter/internal/telemetry"
)

func (p *Policies) ListForGroup(ctx context.Context, groupRef GroupRef) ([]kscapi.PolicyData, error) {
	if p == nil || p.client == nil {
		return nil, configError("policy operations require a configured client", nil)
	}
	var out []kscapi.PolicyData
	err := p.client.runExtOp(ctx, OpListGroupPolicies, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, trace *telemetry.Trace) error {
		gid, rerr := p.client.resolveGroupID(ctx, b, trace.ID, groupRef)
		if rerr != nil {
			return rerr
		}
		out, rerr = p.client.native.ListPoliciesForGroup(ctx, b, int64(gid))
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list group policies", err)
	}
	return out, nil
}

func (p *Policies) ListEffectiveForGroup(ctx context.Context, groupRef GroupRef) ([]kscapi.PolicyData, error) {
	if p == nil || p.client == nil {
		return nil, configError("policy operations require a configured client", nil)
	}
	var out []kscapi.PolicyData
	err := p.client.runExtOp(ctx, OpListEffectiveGroupPolicies, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, trace *telemetry.Trace) error {
		gid, rerr := p.client.resolveGroupID(ctx, b, trace.ID, groupRef)
		if rerr != nil {
			return rerr
		}
		out, rerr = p.client.native.ListEffectivePoliciesForGroup(ctx, b, int64(gid))
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list effective group policies", err)
	}
	return out, nil
}

func (p *Policies) Get(ctx context.Context, policyID int64) (kscapi.PolicyData, error) {
	var out kscapi.PolicyData
	err := p.client.runExtOp(ctx, OpGetPolicy, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.GetPolicyData(ctx, b, policyID)
		return rerr
	})
	if err != nil {
		return kscapi.PolicyData{}, upstreamError("could not get policy", err)
	}
	return out, nil
}

func (p *Policies) Delete(ctx context.Context, policyID int64) error {
	return p.client.runExtOp(ctx, OpDeletePolicy, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.DeletePolicy(ctx, b, policyID)
	})
}

func (p *Policies) SetActive(ctx context.Context, policyID int64, active bool) error {
	return p.client.runExtOp(ctx, OpSetPolicyActive, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.MakePolicyActive(ctx, b, policyID, active)
	})
}

func (p *Policies) MakeRoaming(ctx context.Context, policyID int64) error {
	return p.client.runExtOp(ctx, OpMakePolicyRoaming, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.MakePolicyRoaming(ctx, b, policyID)
	})
}

func (p *Policies) Outbreak(ctx context.Context) ([]kscapi.OutbreakPolicy, error) {
	var out []kscapi.OutbreakPolicy
	err := p.client.runExtOp(ctx, OpGetOutbreakPolicies, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.GetOutbreakPolicies(ctx, b)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read outbreak policies", err)
	}
	return out, nil
}

func (p *Policies) ListProfiles(ctx context.Context, policyID, revision int64) ([]string, error) {
	var out []string
	err := p.client.runExtOp(ctx, OpListPolicyProfiles, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.ListPolicyProfiles(ctx, b, policyID, revision)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not list policy profiles", err)
	}
	return out, nil
}

func (p *Policies) DeleteProfile(ctx context.Context, policyID int64, name string) error {
	return p.client.runExtOp(ctx, OpDeletePolicyProfile, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.DeletePolicyProfile(ctx, b, policyID, name)
	})
}

// --- W4 Events / Incidents / Reports ---

func (p *Policies) GetExtAudRevision(ctx context.Context, objID int64, objType kscapi.ExtAudObjectType, revision int64) (kscapi.ExtAudRevision, error) {
	var out kscapi.ExtAudRevision
	err := p.client.runExtOp(ctx, OpGetExtAudRevision, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.GetExtAudRevision(ctx, b, objID, objType, revision)
		return rerr
	})
	if err != nil {
		return kscapi.ExtAudRevision{}, upstreamError("could not read audit revision", err)
	}
	return out, nil
}

func (p *Policies) UpdateExtAudRevisionDesc(ctx context.Context, objID int64, objType kscapi.ExtAudObjectType, revision int64, description string) error {
	return p.client.runExtOp(ctx, OpUpdateExtAudRevisionDesc, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.UpdateExtAudRevisionDesc(ctx, b, objID, objType, revision, description)
	})
}

func (p *Policies) FinalDeleteExtAudObjects(ctx context.Context, objects []kscapi.ExtAudObjectRef) error {
	return p.client.runExtOp(ctx, OpFinalDeleteExtAud, ImpactDestructive, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.FinalDeleteExtAud(ctx, b, objects)
	})
}

func (p *Policies) Create(ctx context.Context, in kscapi.PolicyCreateInput) (int64, error) {
	var out int64
	err := p.client.runExtOp(ctx, OpCreatePolicy, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.AddPolicy(ctx, b, in)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not create policy", err)
	}
	return out, nil
}

func (p *Policies) UpdateData(ctx context.Context, policyID int64, in kscapi.PolicyUpdateInput) error {
	return p.client.runExtOp(ctx, OpUpdatePolicy, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.UpdatePolicyDataNative(ctx, b, policyID, in)
	})
}

func (p *Policies) CopyOrMove(ctx context.Context, policyID, newGroupID int64, deleteOrigin bool, opts kscapi.PolicyCopyOptions) (int64, error) {
	var out int64
	err := p.client.runExtOp(ctx, OpCopyOrMovePolicy, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.CopyOrMovePolicy(ctx, b, policyID, newGroupID, deleteOrigin, opts)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not copy or move policy", err)
	}
	return out, nil
}

func (p *Policies) SetOutbreak(ctx context.Context, entries []kscapi.OutbreakPolicy) error {
	return p.client.runExtOp(ctx, OpSetOutbreakPolicies, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.SetOutbreakPolicies(ctx, b, entries)
	})
}

func (p *Policies) Contents(ctx context.Context, policyID, revisionID, lifeTimeMs int64, useApplyAsync bool) (string, error) {
	var out string
	err := p.client.runExtOp(ctx, OpGetPolicyContents, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.GetPolicyContents(ctx, b, policyID, revisionID, lifeTimeMs, useApplyAsync)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not read policy contents", err)
	}
	return out, nil
}

func (p *Policies) RevertToRevision(ctx context.Context, policyID, revisionID int64) (kscapi.PolicyRevisionResult, error) {
	var out kscapi.PolicyRevisionResult
	err := p.client.runExtOp(ctx, OpRevertPolicy, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.RevertPolicyToRevision(ctx, b, policyID, revisionID)
		return rerr
	})
	if err != nil {
		return kscapi.PolicyRevisionResult{}, upstreamError("could not revert policy", err)
	}
	return out, nil
}

func (p *Policies) Import(ctx context.Context, groupID int64, data []byte) (int64, error) {
	var out int64
	err := p.client.runExtOp(ctx, OpImportPolicy, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.ImportPolicy(ctx, b, groupID, data)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not import policy", err)
	}
	return out, nil
}

func (p *Policies) ExportURI(ctx context.Context, policyID int64) (string, error) {
	var out string
	err := p.client.runExtOp(ctx, OpExportPolicyURI, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.ExportPolicy2(ctx, b, policyID)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not export policy", err)
	}
	return out, nil
}

func (p *Policies) ImportByURI(ctx context.Context, fileURL string, groupID int64, importAsInactive bool) (int64, error) {
	var out int64
	err := p.client.runExtOp(ctx, OpImportPolicyByURI, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.ImportPolicy2(ctx, b, fileURL, groupID, importAsInactive)
		return rerr
	})
	if err != nil {
		return 0, upstreamError("could not import policy by URI", err)
	}
	return out, nil
}

func (p *Policies) GetProfile(ctx context.Context, policyID, revision int64, name string) (kscapi.PolicyProfileAttrs, error) {
	var out kscapi.PolicyProfileAttrs
	err := p.client.runExtOp(ctx, OpGetPolicyProfile, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.GetPolicyProfile(ctx, b, policyID, revision, name)
		return rerr
	})
	if err != nil {
		return kscapi.PolicyProfileAttrs{}, upstreamError("could not read policy profile", err)
	}
	return out, nil
}

func (p *Policies) CreateProfile(ctx context.Context, policyID int64, name string, attrs map[string]any, lifeTimeMs int64, useApplyAsync bool) (string, error) {
	var out string
	err := p.client.runExtOp(ctx, OpCreatePolicyProfile, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.AddPolicyProfile(ctx, b, policyID, name, attrs, lifeTimeMs, useApplyAsync)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not create policy profile", err)
	}
	return out, nil
}

func (p *Policies) UpdateProfile(ctx context.Context, policyID int64, name string, attrsToUpdate map[string]any) error {
	return p.client.runExtOp(ctx, OpUpdatePolicyProfile, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.UpdatePolicyProfile(ctx, b, policyID, name, attrsToUpdate)
	})
}

func (p *Policies) RenameProfile(ctx context.Context, policyID int64, existingName, newName string) error {
	return p.client.runExtOp(ctx, OpRenamePolicyProfile, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.RenamePolicyProfile(ctx, b, policyID, existingName, newName)
	})
}

func (p *Policies) ProfileSettings(ctx context.Context, policyID, revision int64, name string, lifeTimeMs int64, useApplyAsync bool) (string, error) {
	var out string
	err := p.client.runExtOp(ctx, OpGetPolicyProfileSettings, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.GetPolicyProfileSettings(ctx, b, policyID, revision, name, lifeTimeMs, useApplyAsync)
		return rerr
	})
	if err != nil {
		return "", upstreamError("could not read policy profile settings", err)
	}
	return out, nil
}

func (p *Policies) SetProfilePriorities(ctx context.Context, policyID int64, names []string) error {
	return p.client.runExtOp(ctx, OpSetPolicyProfilePriority, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		return p.client.native.PutPolicyProfilePriorities(ctx, b, policyID, names)
	})
}

func (p *Policies) EffectiveContents(ctx context.Context, policyID int64, hostID string, lifeTimeMs int64) (map[string]jsontext.Value, error) {
	var out map[string]jsontext.Value
	err := p.client.runExtOp(ctx, OpGetEffectiveContents, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.GetEffectivePolicyContents(ctx, b, policyID, hostID, lifeTimeMs)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read effective policy contents", err)
	}
	return out, nil
}

func (p *Policies) ExportProfile(ctx context.Context, policyID int64, name string) ([]byte, error) {
	var out []byte
	err := p.client.runExtOp(ctx, OpExportPolicyProfile, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.ExportPolicyProfile(ctx, b, policyID, name)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not export policy profile", err)
	}
	return out, nil
}

func (p *Policies) ImportProfile(ctx context.Context, policyID int64, data []byte) (kscapi.PolicyProfileImportResult, error) {
	var out kscapi.PolicyProfileImportResult
	err := p.client.runExtOp(ctx, OpImportPolicyProfile, ImpactUpdate, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.ImportPolicyProfile(ctx, b, policyID, data)
		return rerr
	})
	if err != nil {
		return kscapi.PolicyProfileImportResult{}, upstreamError("could not import policy profile", err)
	}
	return out, nil
}

func (p *Policies) Export(ctx context.Context, policyID int64) ([]byte, error) {
	var out []byte
	err := p.client.runExtOp(ctx, OpExportPolicyBlob, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.ExportPolicy(ctx, b, policyID)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not export policy", err)
	}
	return out, nil
}

func (p *Policies) ProfilePriorities(ctx context.Context, policyID, revision int64) ([]string, error) {
	var out []string
	err := p.client.runExtOp(ctx, OpGetPolicyProfilePriorities, ImpactRead, 0, func(ctx context.Context, b *kscapi.Budget, _ *telemetry.Trace) error {
		var rerr error
		out, rerr = p.client.native.GetPolicyProfilePriorities(ctx, b, policyID, revision)
		return rerr
	})
	if err != nil {
		return nil, upstreamError("could not read profile priorities", err)
	}
	return out, nil
}
