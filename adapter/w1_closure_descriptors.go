package kscapiadapter

// W1 closure batch A/B canonical dotted Operation IDs.
const (
	OpCreateMoveRule        Operation = "move_rules.create"
	OpUpdateMoveRule        Operation = "move_rules.update"
	OpUpdateMoveRules       Operation = "move_rules.update_many"
	OpSetMoveRuleOrder      Operation = "move_rules.order.set"
	OpExecuteMoveRulesNow   Operation = "move_rules.execute"
	OpListScanRanges        Operation = "scan_ranges.list"
	OpCreateScanRange       Operation = "scan_ranges.create"
	OpUpdateScanRange       Operation = "scan_ranges.update"
	OpNotifyScanTask        Operation = "scan_ranges.notify"
	OpCreateNetwork         Operation = "networks.create"
	OpUpdateNetwork         Operation = "networks.update"
	OpCreateSubnet          Operation = "subnets.create"
	OpUpdateSubnet          Operation = "subnets.update"
	OpDeleteSubnet          Operation = "subnets.delete"
	OpListAdChildOUs        Operation = "ad.child_ous.list"
	OpListAdChildComputers  Operation = "ad.child_computers.list"
	OpListAdGroups          Operation = "ad.groups.list"
	OpUpdateAdOU            Operation = "ad.ou.update"
	OpCreateAdOU            Operation = "ad.ou.create"
	OpDeleteAdOU            Operation = "ad.ou.delete"
	OpGetTagRule            Operation = "tag_rules.get"
	OpUpdateTagRule         Operation = "tag_rules.update"
	OpExecuteTagRule        Operation = "tag_rules.execute"
	OpCancelTagRuleAction   Operation = "tag_rules.execute.cancel"
	OpGetHostsTags          Operation = "devices.tags.list"
	OpGetCustomParams       Operation = "custom_params.get"
	OpSetCustomParams       Operation = "custom_params.set"
	OpGetCustomParamValues  Operation = "custom_params.values.get"
	OpSetCustomParamValues  Operation = "custom_params.values.set"
	OpGetDeviceKeys         Operation = "devices.keys.list"
	OpListDeviceKeysRemoved Operation = "devices.keys.removed.list"
	OpGetHWInvObject        Operation = "inventory.hardware.object.get"
)

func updateDescW1(id Operation, openAPIID string, methods ...string) OperationDescriptor {
	return OperationDescriptor{
		ID:                 id,
		OpenAPIOperationID: openAPIID,
		Impact:             ImpactUpdate,
		Replay:             ReplayUnknown,
		BlastRadius:        BlastRadiusServer,
		Precondition:       PreconditionNone,
		Guarantee:          GuaranteeAccepted,
		Duration:           DurationBounded,
		Secrets:            SecretsNone,
		Evidence:           EvidenceObserved,
		NativeMethods:      methods,
	}
}

// NetworkRulesDescriptors returns descriptors for W1 closure batches A/B.
func NetworkRulesDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		updateDescW1(OpCreateMoveRule, "createMoveRule", "HostMoveRules.AddRule"),
		withPrecondition(updateDescW1(OpUpdateMoveRule, "updateMoveRule", "HostMoveRules.UpdateRule"), PreconditionFingerprint),
		updateDescW1(OpUpdateMoveRules, "updateMoveRules", "HostMoveRules.UpdateRules"),
		updateDescW1(OpSetMoveRuleOrder, "setMoveRuleOrder", "HostMoveRules.SetRulesOrder"),
		execDesc(OpExecuteMoveRulesNow, "executeMoveRulesNow", DurationBounded, "HostMoveRules.ExecuteRulesNow"),
		readDesc(OpListScanRanges, "listScanRanges", "ScanDiapasons.GetDiapasons", "ChunkAccessor.GetItemsCount", "ChunkAccessor.GetItemsChunk", "ChunkAccessor.Release"),
		updateDescW1(OpCreateScanRange, "createScanRange", "ScanDiapasons.AddDiapason"),
		withPrecondition(updateDescW1(OpUpdateScanRange, "updateScanRange", "ScanDiapasons.UpdateDiapason"), PreconditionFingerprint),
		execDesc(OpNotifyScanTask, "notifyScanTask", DurationBounded, "ScanDiapasons.NotifyDpnsTask"),
		updateDescW1(OpCreateNetwork, "createNetwork", "NlaDefinedNetworks.AddNetwork"),
		withPrecondition(updateDescW1(OpUpdateNetwork, "updateNetwork", "NlaDefinedNetworks.SetNetworkInfo"), PreconditionFingerprint),
		updateDescW1(OpCreateSubnet, "createSubnet", "SubnetMasks.CreateSubnet"),
		updateDescW1(OpUpdateSubnet, "updateSubnet", "SubnetMasks.ModifySubnet"),
		deleteDesc(OpDeleteSubnet, "deleteSubnet", EvidenceObserved, "SubnetMasks.DeleteSubnet"),
		readDesc(OpListAdChildOUs, "listAdChildOUs", "AdHosts.GetChildOUs", "ChunkAccessor.GetItemsCount", "ChunkAccessor.GetItemsChunk", "ChunkAccessor.Release"),
		readDesc(OpListAdChildComputers, "listAdChildComputers", "AdHosts.GetChildComputers", "ChunkAccessor.GetItemsCount", "ChunkAccessor.GetItemsChunk", "ChunkAccessor.Release"),
		readDesc(OpListAdGroups, "listAdGroups", "AdHosts.FindAdGroups", "ChunkAccessor.GetItemsChunk", "ChunkAccessor.Release"),
		withPrecondition(updateDescW1(OpUpdateAdOU, "updateAdOU", "AdHosts.UpdateOU"), PreconditionFingerprint),
		updateDescW1(OpCreateAdOU, "createAdOU", "AdHosts.AddOU"),
		deleteDesc(OpDeleteAdOU, "deleteAdOU", EvidenceObserved, "AdHosts.RemoveOU"),
		readDesc(OpGetTagRule, "getTagRule", "HostTagsRulesApi.GetRule"),
		updateDescW1(OpUpdateTagRule, "updateTagRule", "HostTagsRulesApi.UpdateRule"),
		execDesc(OpExecuteTagRule, "executeTagRule", DurationBounded, "HostTagsRulesApi.ExecuteRule"),
		execDesc(OpCancelTagRuleAction, "cancelTagRuleAction", DurationBounded, "HostTagsRulesApi.CancelAsyncAction"),
		readDesc(OpGetHostsTags, "getHostsTags", "HostTagsApi.GetHostsTags"),
		readDesc(OpGetCustomParams, "getCustomParams", "CustomParams.GetSettingsAndParams"),
		updateDescW1(OpSetCustomParams, "setCustomParams", "CustomParams.SetSettingsAndParams"),
		readDesc(OpGetCustomParamValues, "getCustomParamValues", "CustomParams.GetValues"),
		updateDescW1(OpSetCustomParamValues, "setCustomParamValues", "CustomParams.SetValues"),
		readDesc(OpGetDeviceKeys, "getDeviceKeys", "DpeKeyService.GetDeviceKeys3"),
		readDesc(OpListDeviceKeysRemoved, "listRemovedDeviceKeys", "DpeKeyService.GetDevicesInfoForRemovedHosts"),
		readDesc(OpGetHWInvObject, "getHardwareInventoryObject", "HWInvStorage.GetHWInvObject"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
