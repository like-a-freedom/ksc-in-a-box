package kscapiadapter

// W3 closure canonical dotted Operation IDs.
const (
	OpGetExtAudRevision          Operation = "ext_aud.revision.get"
	OpUpdateExtAudRevisionDesc   Operation = "ext_aud.revision.update_desc"
	OpFinalDeleteExtAud          Operation = "ext_aud.objects.delete"
	OpCreatePolicy               Operation = "policies.create"
	OpUpdatePolicy               Operation = "policies.update"
	OpCopyOrMovePolicy           Operation = "policies.copy_move"
	OpSetOutbreakPolicies        Operation = "policies.outbreak.set"
	OpGetPolicyContents          Operation = "policies.contents.get"
	OpRevertPolicy               Operation = "policies.revert"
	OpImportPolicy               Operation = "policies.import"
	OpExportPolicyURI            Operation = "policies.export_uri"
	OpImportPolicyByURI          Operation = "policies.import_uri"
	OpGetPolicyProfile           Operation = "policies.profiles.get"
	OpCreatePolicyProfile        Operation = "policies.profiles.create"
	OpUpdatePolicyProfile        Operation = "policies.profiles.update"
	OpRenamePolicyProfile        Operation = "policies.profiles.rename"
	OpGetPolicyProfileSettings   Operation = "policies.profiles.settings.get"
	OpSetPolicyProfilePriority   Operation = "policies.profiles.priorities.set"
	OpGetEffectiveContents       Operation = "policies.effective_contents.get"
	OpExportPolicyProfile        Operation = "policies.profiles.export"
	OpImportPolicyProfile        Operation = "policies.profiles.import"
	OpExportPolicyBlob           Operation = "policies.export"
	OpGetPolicyProfilePriorities Operation = "policies.profiles.priorities.get"
)

// PolicyClosureDescriptors returns descriptors for W3 closure methods.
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
