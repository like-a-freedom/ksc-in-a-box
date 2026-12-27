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

// W1 remainder canonical dotted Operation IDs.
const (
	OpAdHostsGetChildComputer                Operation = "ad.get_child_computer"
	OpHostGroupGroupIdSuper                  Operation = "groups.group_id_super"
	OpHostGroupGetGroupInfo                  Operation = "groups.get_group_info"
	OpHostGroupGetSubgroups                  Operation = "groups.get_subgroups"
	OpHostGroupGetGroupId                    Operation = "groups.get_group_id"
	OpHostGroupMoveHostsFromGroupToGroup     Operation = "groups.move_hosts_from_group_to_group"
	OpHostGroupResolveAndMoveToGroup         Operation = "groups.resolve_and_move_to_group"
	OpHostGroupGetDomains                    Operation = "groups.get_domains"
	OpHostGroupGetDomainHosts                Operation = "groups.get_domain_hosts"
	OpHostGroupAddDomain                     Operation = "groups.add_domain"
	OpHostGroupDelDomain                     Operation = "groups.del_domain"
	OpHostGroupRestartNetworkScanning        Operation = "groups.restart_network_scanning"
	OpListTagsGetTags                        Operation = "tags.get_tags"
	OpListTagsSetTags                        Operation = "tags.set_tags"
	OpHostGroupAddHost                       Operation = "groups.add_host"
	OpHostGroupUpdateHostsMultiple           Operation = "groups.update_hosts_multiple"
	OpHostGroupRemoveHost                    Operation = "groups.remove_host"
	OpHostGroupFindHostsAsync                Operation = "groups.find_hosts_async"
	OpHostGroupFindHostsAsyncCancel          Operation = "groups.find_hosts_async_cancel"
	OpHostGroupFindHostsAsyncGetAccessor     Operation = "groups.find_hosts_async_get_accessor"
	OpHostGroupZeroVirusCountForGroup        Operation = "groups.zero_virus_count_for_group"
	OpHostGroupZeroVirusCountForHosts        Operation = "groups.zero_virus_count_for_hosts"
	OpHostGroupAddHostsForSync               Operation = "groups.add_hosts_for_sync"
	OpHostGroupAddGroupHostsForSync          Operation = "groups.add_group_hosts_for_sync"
	OpHostGroupGetHostProducts               Operation = "groups.get_host_products"
	OpHostGroupSS_Read                       Operation = "groups.ss_read"
	OpHostGroupSS_Write                      Operation = "groups.ss_write"
	OpHostGroupSS_CreateSection              Operation = "groups.ss_create_section"
	OpHostGroupSS_DeleteSection              Operation = "groups.ss_delete_section"
	OpHostGroupSS_GetNames                   Operation = "groups.ss_get_names"
	OpHostGroupGetRunTimeInfo                Operation = "groups.get_run_time_info"
	OpHostGroupGetStaticInfo                 Operation = "groups.get_static_info"
	OpHostGroupSetNextMode                   Operation = "groups.set_next_mode"
	OpHostGroupGetHostfixesForProductOnHost  Operation = "groups.get_hostfixes_for_product_on_host"
	OpHostGroupGetAllHostfixes               Operation = "groups.get_all_hostfixes"
	OpHostGroupFindUsers                     Operation = "groups.find_users"
	OpHostGroupSetLocInfo                    Operation = "groups.set_loc_info"
	OpHostGroupGetHostTasks                  Operation = "groups.get_host_tasks"
	OpHostGroupGetComponentsForProductOnHost Operation = "groups.get_components_for_product_on_host"
	OpHostGroupGetInstanceStatistics         Operation = "groups.get_instance_statistics"
	OpHWInvStorageAddHWInvObject             Operation = "inventory.hardware.add_hw_inv_object"
	OpHWInvStorageSetHWInvObject             Operation = "inventory.hardware.set_hw_inv_object"
	OpHWInvStorageDelHWInvObject             Operation = "inventory.hardware.del_hw_inv_object"
	OpHWInvStorageSetWriteOffFlag            Operation = "inventory.hardware.set_write_off_flag"
	OpHWInvStorageSetProcessingRules         Operation = "inventory.hardware.set_processing_rules"
	OpHWInvStorageExportHWInvStorage2        Operation = "inventory.hardware.export_hw_inv_storage2"
	OpHWInvStorageExportHWInvStorageCancel   Operation = "inventory.hardware.export_hw_inv_storage_cancel"
	OpHWInvStorageExportHWInvStorageGetData  Operation = "inventory.hardware.export_hw_inv_storage_get_data"
	OpHWInvStorageImportHWInvStorage2        Operation = "inventory.hardware.import_hw_inv_storage2"
	OpHWInvStorageImportHWInvStorageCancel   Operation = "inventory.hardware.import_hw_inv_storage_cancel"
	OpHWInvStorageDelHWInvObject2            Operation = "inventory.hardware.del_hw_inv_object2"
	OpHWInvStorageSetCorpFlag2               Operation = "inventory.hardware.set_corp_flag2"
	OpHWInvStorageSetWriteOffFlag2           Operation = "inventory.hardware.set_write_off_flag2"
	OpHWInvStorageAddDynColumn               Operation = "inventory.hardware.add_dyn_column"
	OpHWInvStorageDelDynColumn               Operation = "inventory.hardware.del_dyn_column"
	OpInventoryApiSetObservedApps            Operation = "inventory.set_observed_apps"
	OpInventoryApiDeleteUninstalledApps      Operation = "inventory.delete_uninstalled_apps"
)
