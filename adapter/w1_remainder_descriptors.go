package kscapiadapter

// W1 remainder canonical dotted Operation IDs.
const (
	OpW1RAdHostsGetChildComputer                Operation = "ad.get_child_computer"
	OpW1RHostGroupGroupIdSuper                  Operation = "groups.group_id_super"
	OpW1RHostGroupGetGroupInfo                  Operation = "groups.get_group_info"
	OpW1RHostGroupGetSubgroups                  Operation = "groups.get_subgroups"
	OpW1RHostGroupGetGroupId                    Operation = "groups.get_group_id"
	OpW1RHostGroupMoveHostsFromGroupToGroup     Operation = "groups.move_hosts_from_group_to_group"
	OpW1RHostGroupResolveAndMoveToGroup         Operation = "groups.resolve_and_move_to_group"
	OpW1RHostGroupGetDomains                    Operation = "groups.get_domains"
	OpW1RHostGroupGetDomainHosts                Operation = "groups.get_domain_hosts"
	OpW1RHostGroupAddDomain                     Operation = "groups.add_domain"
	OpW1RHostGroupDelDomain                     Operation = "groups.del_domain"
	OpW1RHostGroupRestartNetworkScanning        Operation = "groups.restart_network_scanning"
	OpW1RListTagsGetTags                        Operation = "tags.get_tags"
	OpW1RListTagsSetTags                        Operation = "tags.set_tags"
	OpW1RHostGroupAddHost                       Operation = "groups.add_host"
	OpW1RHostGroupUpdateHostsMultiple           Operation = "groups.update_hosts_multiple"
	OpW1RHostGroupRemoveHost                    Operation = "groups.remove_host"
	OpW1RHostGroupFindHostsAsync                Operation = "groups.find_hosts_async"
	OpW1RHostGroupFindHostsAsyncCancel          Operation = "groups.find_hosts_async_cancel"
	OpW1RHostGroupFindHostsAsyncGetAccessor     Operation = "groups.find_hosts_async_get_accessor"
	OpW1RHostGroupZeroVirusCountForGroup        Operation = "groups.zero_virus_count_for_group"
	OpW1RHostGroupZeroVirusCountForHosts        Operation = "groups.zero_virus_count_for_hosts"
	OpW1RHostGroupAddHostsForSync               Operation = "groups.add_hosts_for_sync"
	OpW1RHostGroupAddGroupHostsForSync          Operation = "groups.add_group_hosts_for_sync"
	OpW1RHostGroupGetHostProducts               Operation = "groups.get_host_products"
	OpW1RHostGroupSS_Read                       Operation = "groups.ss_read"
	OpW1RHostGroupSS_Write                      Operation = "groups.ss_write"
	OpW1RHostGroupSS_CreateSection              Operation = "groups.ss_create_section"
	OpW1RHostGroupSS_DeleteSection              Operation = "groups.ss_delete_section"
	OpW1RHostGroupSS_GetNames                   Operation = "groups.ss_get_names"
	OpW1RHostGroupGetRunTimeInfo                Operation = "groups.get_run_time_info"
	OpW1RHostGroupGetStaticInfo                 Operation = "groups.get_static_info"
	OpW1RHostGroupSetNextMode                   Operation = "groups.set_next_mode"
	OpW1RHostGroupGetHostfixesForProductOnHost  Operation = "groups.get_hostfixes_for_product_on_host"
	OpW1RHostGroupGetAllHostfixes               Operation = "groups.get_all_hostfixes"
	OpW1RHostGroupFindUsers                     Operation = "groups.find_users"
	OpW1RHostGroupSetLocInfo                    Operation = "groups.set_loc_info"
	OpW1RHostGroupGetHostTasks                  Operation = "groups.get_host_tasks"
	OpW1RHostGroupGetComponentsForProductOnHost Operation = "groups.get_components_for_product_on_host"
	OpW1RHostGroupGetInstanceStatistics         Operation = "groups.get_instance_statistics"
	OpW1RHWInvStorageAddHWInvObject             Operation = "inventory.hardware.add_hw_inv_object"
	OpW1RHWInvStorageSetHWInvObject             Operation = "inventory.hardware.set_hw_inv_object"
	OpW1RHWInvStorageDelHWInvObject             Operation = "inventory.hardware.del_hw_inv_object"
	OpW1RHWInvStorageSetWriteOffFlag            Operation = "inventory.hardware.set_write_off_flag"
	OpW1RHWInvStorageSetProcessingRules         Operation = "inventory.hardware.set_processing_rules"
	OpW1RHWInvStorageExportHWInvStorage2        Operation = "inventory.hardware.export_hw_inv_storage2"
	OpW1RHWInvStorageExportHWInvStorageCancel   Operation = "inventory.hardware.export_hw_inv_storage_cancel"
	OpW1RHWInvStorageExportHWInvStorageGetData  Operation = "inventory.hardware.export_hw_inv_storage_get_data"
	OpW1RHWInvStorageImportHWInvStorage2        Operation = "inventory.hardware.import_hw_inv_storage2"
	OpW1RHWInvStorageImportHWInvStorageCancel   Operation = "inventory.hardware.import_hw_inv_storage_cancel"
	OpW1RHWInvStorageDelHWInvObject2            Operation = "inventory.hardware.del_hw_inv_object2"
	OpW1RHWInvStorageSetCorpFlag2               Operation = "inventory.hardware.set_corp_flag2"
	OpW1RHWInvStorageSetWriteOffFlag2           Operation = "inventory.hardware.set_write_off_flag2"
	OpW1RHWInvStorageAddDynColumn               Operation = "inventory.hardware.add_dyn_column"
	OpW1RHWInvStorageDelDynColumn               Operation = "inventory.hardware.del_dyn_column"
	OpW1RInventoryApiSetObservedApps            Operation = "inventory.set_observed_apps"
	OpW1RInventoryApiDeleteUninstalledApps      Operation = "inventory.delete_uninstalled_apps"
)

// GroupRemainderDescriptors returns descriptors for remaining W1 methods.
func GroupRemainderDescriptors() []OperationDescriptor {
	raw := []OperationDescriptor{
		readDesc(OpW1RAdHostsGetChildComputer, "getChildComputer", "AdHosts.GetChildComputer"),
		readDesc(OpW1RHostGroupGroupIdSuper, "groupIdSuper", "HostGroup.GroupIdSuper"),
		readDesc(OpW1RHostGroupGetGroupInfo, "getGroupInfo", "HostGroup.GetGroupInfo"),
		readDesc(OpW1RHostGroupGetSubgroups, "getSubgroups", "HostGroup.GetSubgroups"),
		readDesc(OpW1RHostGroupGetGroupId, "getGroupId", "HostGroup.GetGroupId"),
		execDesc(OpW1RHostGroupMoveHostsFromGroupToGroup, "moveHostsFromGroupToGroup", DurationBounded, "HostGroup.MoveHostsFromGroupToGroup"),
		execDesc(OpW1RHostGroupResolveAndMoveToGroup, "resolveAndMoveToGroup", DurationBounded, "HostGroup.ResolveAndMoveToGroup"),
		readDesc(OpW1RHostGroupGetDomains, "getDomains", "HostGroup.GetDomains"),
		readDesc(OpW1RHostGroupGetDomainHosts, "getDomainHosts", "HostGroup.GetDomainHosts"),
		updateDesc(OpW1RHostGroupAddDomain, "addDomain", BlastRadiusTarget, "HostGroup.AddDomain"),
		deleteDesc(OpW1RHostGroupDelDomain, "delDomain", EvidenceDocumented, "HostGroup.DelDomain"),
		execDesc(OpW1RHostGroupRestartNetworkScanning, "restartNetworkScanning", DurationBounded, "HostGroup.RestartNetworkScanning"),
		readDesc(OpW1RListTagsGetTags, "getTags", "ListTags.GetTags"),
		updateDesc(OpW1RListTagsSetTags, "setTags", BlastRadiusTarget, "ListTags.SetTags"),
		updateDesc(OpW1RHostGroupAddHost, "addHost", BlastRadiusTarget, "HostGroup.AddHost"),
		updateDesc(OpW1RHostGroupUpdateHostsMultiple, "updateHostsMultiple", BlastRadiusTarget, "HostGroup.UpdateHostsMultiple"),
		deleteDesc(OpW1RHostGroupRemoveHost, "removeHost", EvidenceDocumented, "HostGroup.RemoveHost"),
		readDesc(OpW1RHostGroupFindHostsAsync, "findHostsAsync", "HostGroup.FindHostsAsync"),
		readDesc(OpW1RHostGroupFindHostsAsyncCancel, "findHostsAsyncCancel", "HostGroup.FindHostsAsyncCancel"),
		readDesc(OpW1RHostGroupFindHostsAsyncGetAccessor, "findHostsAsyncGetAccessor", "HostGroup.FindHostsAsyncGetAccessor"),
		execDesc(OpW1RHostGroupZeroVirusCountForGroup, "zeroVirusCountForGroup", DurationBounded, "HostGroup.ZeroVirusCountForGroup"),
		execDesc(OpW1RHostGroupZeroVirusCountForHosts, "zeroVirusCountForHosts", DurationBounded, "HostGroup.ZeroVirusCountForHosts"),
		updateDesc(OpW1RHostGroupAddHostsForSync, "addHostsForSync", BlastRadiusTarget, "HostGroup.AddHostsForSync"),
		updateDesc(OpW1RHostGroupAddGroupHostsForSync, "addGroupHostsForSync", BlastRadiusTarget, "HostGroup.AddGroupHostsForSync"),
		readDesc(OpW1RHostGroupGetHostProducts, "getHostProducts", "HostGroup.GetHostProducts"),
		readDesc(OpW1RHostGroupSS_Read, "groupSettingsRead", "HostGroup.SS_Read"),
		updateDesc(OpW1RHostGroupSS_Write, "groupSettingsWrite", BlastRadiusTarget, "HostGroup.SS_Write"),
		updateDesc(OpW1RHostGroupSS_CreateSection, "groupSettingsCreateSection", BlastRadiusTarget, "HostGroup.SS_CreateSection"),
		updateDesc(OpW1RHostGroupSS_DeleteSection, "groupSettingsDeleteSection", BlastRadiusTarget, "HostGroup.SS_DeleteSection"),
		readDesc(OpW1RHostGroupSS_GetNames, "groupSettingsGetNames", "HostGroup.SS_GetNames"),
		readDesc(OpW1RHostGroupGetRunTimeInfo, "getRunTimeInfo", "HostGroup.GetRunTimeInfo"),
		readDesc(OpW1RHostGroupGetStaticInfo, "getStaticInfo", "HostGroup.GetStaticInfo"),
		updateDesc(OpW1RHostGroupSetNextMode, "setNextMode", BlastRadiusTarget, "HostGroup.SetNextMode"),
		readDesc(OpW1RHostGroupGetHostfixesForProductOnHost, "getHostfixesForProductOnHost", "HostGroup.GetHostfixesForProductOnHost"),
		readDesc(OpW1RHostGroupGetAllHostfixes, "getAllHostfixes", "HostGroup.GetAllHostfixes"),
		readDesc(OpW1RHostGroupFindUsers, "findUsers", "HostGroup.FindUsers"),
		updateDesc(OpW1RHostGroupSetLocInfo, "setLocInfo", BlastRadiusTarget, "HostGroup.SetLocInfo"),
		readDesc(OpW1RHostGroupGetHostTasks, "getHostTasks", "HostGroup.GetHostTasks"),
		readDesc(OpW1RHostGroupGetComponentsForProductOnHost, "getComponentsForProductOnHost", "HostGroup.GetComponentsForProductOnHost"),
		readDesc(OpW1RHostGroupGetInstanceStatistics, "getInstanceStatistics", "HostGroup.GetInstanceStatistics"),
		updateDesc(OpW1RHWInvStorageAddHWInvObject, "addHWInvObject", BlastRadiusTarget, "HWInvStorage.AddHWInvObject"),
		updateDesc(OpW1RHWInvStorageSetHWInvObject, "setHWInvObject", BlastRadiusTarget, "HWInvStorage.SetHWInvObject"),
		deleteDesc(OpW1RHWInvStorageDelHWInvObject, "delHWInvObject", EvidenceDocumented, "HWInvStorage.DelHWInvObject"),
		updateDesc(OpW1RHWInvStorageSetWriteOffFlag, "setWriteOffFlag", BlastRadiusTarget, "HWInvStorage.SetWriteOffFlag"),
		updateDesc(OpW1RHWInvStorageSetProcessingRules, "setProcessingRules", BlastRadiusTarget, "HWInvStorage.SetProcessingRules"),
		updateDesc(OpW1RHWInvStorageExportHWInvStorage2, "exportHWInvStorage2", BlastRadiusTarget, "HWInvStorage.ExportHWInvStorage2"),
		updateDesc(OpW1RHWInvStorageExportHWInvStorageCancel, "exportHWInvStorageCancel", BlastRadiusTarget, "HWInvStorage.ExportHWInvStorageCancel"),
		readDesc(OpW1RHWInvStorageExportHWInvStorageGetData, "exportHWInvStorageGetData", "HWInvStorage.ExportHWInvStorageGetData"),
		updateDesc(OpW1RHWInvStorageImportHWInvStorage2, "importHWInvStorage2", BlastRadiusTarget, "HWInvStorage.ImportHWInvStorage2"),
		updateDesc(OpW1RHWInvStorageImportHWInvStorageCancel, "importHWInvStorageCancel", BlastRadiusTarget, "HWInvStorage.ImportHWInvStorageCancel"),
		deleteDesc(OpW1RHWInvStorageDelHWInvObject2, "delHWInvObject2", EvidenceDocumented, "HWInvStorage.DelHWInvObject2"),
		updateDesc(OpW1RHWInvStorageSetCorpFlag2, "setCorpFlag2", BlastRadiusTarget, "HWInvStorage.SetCorpFlag2"),
		updateDesc(OpW1RHWInvStorageSetWriteOffFlag2, "setWriteOffFlag2", BlastRadiusTarget, "HWInvStorage.SetWriteOffFlag2"),
		updateDesc(OpW1RHWInvStorageAddDynColumn, "addDynColumn", BlastRadiusTarget, "HWInvStorage.AddDynColumn"),
		deleteDesc(OpW1RHWInvStorageDelDynColumn, "delDynColumn", EvidenceDocumented, "HWInvStorage.DelDynColumn"),
		updateDesc(OpW1RInventoryApiSetObservedApps, "setObservedApps", BlastRadiusTarget, "InventoryApi.SetObservedApps"),
		deleteDesc(OpW1RInventoryApiDeleteUninstalledApps, "deleteUninstalledApps", EvidenceDocumented, "InventoryApi.DeleteUninstalledApps"),
	}
	out := make([]OperationDescriptor, len(raw))
	for i, d := range raw {
		out[i] = d.Clone()
	}
	return out
}
