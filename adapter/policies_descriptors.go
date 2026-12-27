package kscapiadapter

// PolicyClosureDescriptors returns descriptors for policy closure methods.
const (
	OpCopyOrMovePolicy           Operation = "policies.copy_move"
	OpCreatePolicy               Operation = "policies.create"
	OpCreatePolicyProfile        Operation = "policies.profiles.create"
	OpExportPolicyBlob           Operation = "policies.export"
	OpExportPolicyProfile        Operation = "policies.profiles.export"
	OpExportPolicyURI            Operation = "policies.export_uri"
	OpGetEffectiveContents       Operation = "policies.effective_contents.get"
	OpGetPolicyContents          Operation = "policies.contents.get"
	OpGetPolicyProfile           Operation = "policies.profiles.get"
	OpGetPolicyProfilePriorities Operation = "policies.profiles.priorities.get"
	OpGetPolicyProfileSettings   Operation = "policies.profiles.settings.get"
	OpImportPolicy               Operation = "policies.import"
	OpImportPolicyByURI          Operation = "policies.import_uri"
	OpImportPolicyProfile        Operation = "policies.profiles.import"
	OpRenamePolicyProfile        Operation = "policies.profiles.rename"
	OpRevertPolicy               Operation = "policies.revert"
	OpSetOutbreakPolicies        Operation = "policies.outbreak.set"
	OpSetPolicyProfilePriority   Operation = "policies.profiles.priorities.set"
	OpUpdatePolicy               Operation = "policies.update"
	OpUpdatePolicyProfile        Operation = "policies.profiles.update"
)

func PolicyClosureDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		readDesc(OpGetExtAudRevision, "getExtAudRevision", "ExtAud.GetRevision"),
		updateDesc(OpUpdateExtAudRevisionDesc, "updateExtAudRevisionDesc", BlastRadiusServer, "ExtAud.UpdateRevisionDesc"),
		deleteDesc(OpFinalDeleteExtAud, "finalDeleteExtAudObjects", EvidenceDocumented, "ExtAud.FinalDelete"),
		updateDesc(OpCreatePolicy, "createPolicy", BlastRadiusGroupSubtree, "Policy.AddPolicy"),
		withPrecondition(updateDesc(OpUpdatePolicy, "updatePolicy", BlastRadiusGroupSubtree, "Policy.UpdatePolicyData"), PreconditionFingerprint),
		withPrecondition(updateDesc(OpCopyOrMovePolicy, "copyOrMovePolicy", BlastRadiusGroupSubtree, "Policy.CopyOrMovePolicy"), PreconditionFingerprint),
		updateDesc(OpSetOutbreakPolicies, "setOutbreakPolicies", BlastRadiusServer, "Policy.SetOutbreakPolicies"),
		readDesc(OpGetPolicyContents, "getPolicyContents", "Policy.GetPolicyContents"),
		withPrecondition(updateDesc(OpRevertPolicy, "revertPolicy", BlastRadiusGroupSubtree, "Policy.RevertPolicyToRevision"), PreconditionNativeRevision),
		updateDesc(OpImportPolicy, "importPolicy", BlastRadiusGroupSubtree, "Policy.ImportPolicy"),
		readDesc(OpExportPolicyURI, "exportPolicyUri", "Policy.ExportPolicy2"),
		updateDesc(OpImportPolicyByURI, "importPolicyByUri", BlastRadiusGroupSubtree, "Policy.ImportPolicy2"),
		readDesc(OpGetPolicyProfile, "getPolicyProfile", "PolicyProfiles.GetProfile"),
		updateDesc(OpCreatePolicyProfile, "createPolicyProfile", BlastRadiusGroupSubtree, "PolicyProfiles.AddProfile"),
		withPrecondition(updateDesc(OpUpdatePolicyProfile, "updatePolicyProfile", BlastRadiusGroupSubtree, "PolicyProfiles.UpdateProfile"), PreconditionFingerprint),
		updateDesc(OpRenamePolicyProfile, "renamePolicyProfile", BlastRadiusGroupSubtree, "PolicyProfiles.RenameProfile"),
		readDesc(OpGetPolicyProfileSettings, "getPolicyProfileSettings", "PolicyProfiles.GetProfileSettings"),
		updateDesc(OpSetPolicyProfilePriority, "setPolicyProfilePriorities", BlastRadiusGroupSubtree, "PolicyProfiles.PutPriorities"),
		readDesc(OpGetEffectiveContents, "getEffectivePolicyContents", "PolicyProfiles.GetEffectivePolicyContents"),
		readDesc(OpExportPolicyProfile, "exportPolicyProfile", "PolicyProfiles.ExportProfile"),
		updateDesc(OpImportPolicyProfile, "importPolicyProfile", BlastRadiusGroupSubtree, "PolicyProfiles.ImportProfile"),
		readDesc(OpExportPolicyBlob, "exportPolicy", "Policy.ExportPolicy"),
		readDesc(OpGetPolicyProfilePriorities, "getPolicyProfilePriorities", "PolicyProfiles.GetPriorities"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
