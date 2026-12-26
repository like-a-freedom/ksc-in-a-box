package kscapiadapter

// W1.4 canonical dotted Operation IDs.
const (
	OpListTags               Operation = "tags.list"
	OpCreateTag              Operation = "tags.create"
	OpRenameTag              Operation = "tags.rename"
	OpDeleteTags             Operation = "tags.delete"
	OpGetDeviceTags          Operation = "devices.tags.get"
	OpListTagRules           Operation = "tag_rules.list"
	OpDeleteTagRule          Operation = "tag_rules.delete"
	OpListMoveRules          Operation = "move_rules.list"
	OpGetMoveRule            Operation = "move_rules.get"
	OpDeleteMoveRule         Operation = "move_rules.delete"
	OpGetScanRange           Operation = "scan_ranges.get"
	OpDeleteScanRange        Operation = "scan_ranges.delete"
	OpListNetworks           Operation = "networks.list"
	OpGetNetwork             Operation = "networks.get"
	OpDeleteNetwork          Operation = "networks.delete"
	OpGetAdOU                Operation = "ad.ou.get"
	OpListInvProducts        Operation = "inventory.products.list"
	OpListInvPatches         Operation = "inventory.patches.list"
	OpListObservedApps       Operation = "inventory.observed_apps.list"
	OpListCompetitorInis     Operation = "inventory.competitor_ini.list"
	OpGetHWInvRules          Operation = "inventory.hardware.rules.get"
	OpListHWInvColumns       Operation = "inventory.hardware.columns.list"
	OpListDeviceInvProducts  Operation = "devices.inventory.products.list"
	OpListDeviceInvPatches   Operation = "devices.inventory.patches.list"
)

func readDesc(id Operation, openAPIID string, methods ...string) OperationDescriptor {
	return OperationDescriptor{
		ID:                 id,
		OpenAPIOperationID: openAPIID,
		Impact:             ImpactRead,
		Replay:             ReplayIdempotent,
		BlastRadius:        BlastRadiusTarget,
		Precondition:       PreconditionNone,
		Guarantee:          GuaranteeVerified,
		Duration:           DurationBounded,
		Secrets:            SecretsNone,
		Evidence:           EvidenceObserved,
		NativeMethods:      methods,
	}
}

func deleteDesc(id Operation, openAPIID string, evidence EvidenceLevel, methods ...string) OperationDescriptor {
	return OperationDescriptor{
		ID:                 id,
		OpenAPIOperationID: openAPIID,
		Impact:             ImpactDestructive,
		Replay:             ReplayUnknown,
		BlastRadius:        BlastRadiusServer,
		Precondition:       PreconditionNone,
		Guarantee:          GuaranteeAccepted,
		Duration:           DurationBounded,
		Secrets:            SecretsNone,
		Evidence:           evidence,
		NativeMethods:      methods,
	}
}

// W1ExtDescriptors returns descriptors for the live-probed W1.4 domains.
// HWInvStorage.ExportHWInvStorage2 is intentionally excluded because it fails
// asynchronously with KLSTD 1194 on KSC Linux 17.0.0.3992.
func W1ExtDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		readDesc(OpListTags, "listTags", "HostsTags.ListTags.GetAllTags"),
		{
			ID: OpCreateTag, OpenAPIOperationID: "createTag",
			Impact: ImpactUpdate, Replay: ReplayIdempotent, BlastRadius: BlastRadiusServer,
			Precondition: PreconditionNone, Guarantee: GuaranteeAccepted, Duration: DurationBounded,
			Secrets: SecretsNone, Evidence: EvidenceObserved,
			NativeMethods: []string{"HostsTags.ListTags.AddTag"},
		},
		{
			ID: OpRenameTag, OpenAPIOperationID: "renameTag",
			Impact: ImpactUpdate, Replay: ReplayNonIdempotent, BlastRadius: BlastRadiusServer,
			Precondition: PreconditionNone, Guarantee: GuaranteeAccepted, Duration: DurationBounded,
			Secrets: SecretsNone, Evidence: EvidenceObserved,
			NativeMethods: []string{"HostsTags.ListTags.RenameTag"},
		},
		deleteDesc(OpDeleteTags, "deleteTags", EvidenceObserved, "HostsTags.ListTags.DeleteTags2"),
		readDesc(OpGetDeviceTags, "getDeviceTags", "HostGroup.GetHostInfo", "HostTagsApi.GetHostTags"),
		readDesc(OpListTagRules, "listTagRules", "HostTagsRulesApi.GetRules"),
		deleteDesc(OpDeleteTagRule, "deleteTagRule", EvidenceObserved, "HostTagsRulesApi.DeleteRule"),
		readDesc(OpListMoveRules, "listMoveRules", "HostMoveRules.GetRules"),
		readDesc(OpGetMoveRule, "getMoveRule", "HostMoveRules.GetRule"),
		deleteDesc(OpDeleteMoveRule, "deleteMoveRule", EvidenceObserved, "HostMoveRules.DeleteRule"),
		readDesc(OpGetScanRange, "getScanRange", "ScanDiapasons.GetDiapason"),
		deleteDesc(OpDeleteScanRange, "deleteScanRange", EvidenceObserved, "ScanDiapasons.RemoveDiapason"),
		readDesc(OpListNetworks, "listNetworks", "NlaDefinedNetworks.GetNetworksList"),
		readDesc(OpGetNetwork, "getNetwork", "NlaDefinedNetworks.GetNetworkInfo"),
		deleteDesc(OpDeleteNetwork, "deleteNetwork", EvidenceObserved, "NlaDefinedNetworks.DeleteNetwork"),
		readDesc(OpGetAdOU, "getAdOU", "AdHosts.GetOU"),
		readDesc(OpListInvProducts, "listInventoryProducts", "InventoryApi.GetInvProductsList"),
		readDesc(OpListInvPatches, "listInventoryPatches", "InventoryApi.GetInvPatchesList"),
		readDesc(OpListObservedApps, "listObservedApps", "InventoryApi.GetObservedApps"),
		readDesc(OpListCompetitorInis, "listCompetitorInis", "InventoryApi.GetSrvCompetitorIniFileInfoList"),
		readDesc(OpGetHWInvRules, "getHardwareInventoryRules", "HWInvStorage.GetProcessingRules"),
		readDesc(OpListHWInvColumns, "listHardwareInventoryColumns", "HWInvStorage.EnumDynColumns"),
		readDesc(OpListDeviceInvProducts, "listDeviceInventoryProducts", "InventoryApi.GetHostInvProducts"),
		readDesc(OpListDeviceInvPatches, "listDeviceInventoryPatches", "InventoryApi.GetHostInvPatches"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
