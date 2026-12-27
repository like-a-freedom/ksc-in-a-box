# KSC 17 Open API coverage map

26 December 2026 · Reviewed coverage map for the [full contract](full-contract.md) · Source: [KSC Open API class list](https://support.kaspersky.com/help/KSC/17/KSCAPI/annotated.html)

Every public class and method of the KSC 17 Open API reference has exactly one disposition. The list is generated from the public reference and is not a statement of live behavior. The `HostGroup` class is split by subject. Mixed classes marked `expose` may contain iterator, upload-initializer or password-protection helper methods that are mapped as `internal_helper` in the machine-readable coverage manifest rather than exposed as standalone admin endpoints. As of the batch-14 audit, user-facing data reads were promoted out of that bucket (HWInvStorage.ExportHWInvStorageGetData; HostGroup.FindHostsAsyncGetAccessor; ReportManager.CollectStatisticsAsyncGetData; VapmControlApi.GetDownloadPatchDataChunk); the 18 remaining expose internal helpers are plumbing only: task/host-status iterator reset/next/release pairs, upload initializers (Policy/MigrationData/FileCategorizer2 InitFileUpload, FileCategorizer2.CancelFileUpload), Tasks.ProtectPassword, and HWInvStorage.ImportHWInvStorageSetData (data-push leg of the already exposed importHWInvStorage2 flow). Batch-15 audit: six exact-duplicate native ops with no caller (ListTrafficRestrictions, ListUpdateAgentsNative, ListInvLicenseProducts, DeleteInvLicenseProduct, GetUpdateAgentInfo, ListQueries) were deleted; their live counterparts (GetTrafficRestrictions, GetUpdateAgentsList, GetLicenseProducts, DeleteLicenseProduct, GetUpdateAgentInfoNative, ListQueriesByType) already serve the exposed routes. The 49 `/preview` routes intentionally carry no descriptor: each is a dry-run projection of its mutating sibling, whose descriptor the handler resolves by the sibling operationID (see TestPreviewRoutesHaveNoDescriptor); every non-preview business route resolves to exactly one descriptor.

| Disposition | Meaning | Methods |
| --- | --- | --- |
| expose | Belongs to an exposed domain in the listed phase (or `internal_helper` within a mixed class) | 704 |
| internal | Used by the adapter to implement operations, never exposed as such | 69 |
| exclude | Out of scope, with the reason stated in the section heading or note | 126 |
| **total** | 127 classes | **899** |

Method classes: **R** reads state. **C** changes state or launches work and needs a [write semantics](full-contract.md#2-operation-descriptor) entry before exposure. The split is a naming heuristic. Each method is reclassified from its reference page when its domain is designed.

## Adapter mechanics

Session, iterator, async action and secret protection used by every phase.

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [AsyncActionStateChecker](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00530.html) | internal | mechanics | 1 | 0 | `CheckActionState` |
| [ChunkAccessor](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00537.html) | internal | mechanics | 2 | 1 | `GetItemsCount`, `GetItemsChunk`, `Release` |
| [DataProtectionApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00542.html) | internal | mechanics | 1 | 6 | `ProtectDataForHost`, `ProtectDataGlobally`, `CheckPasswordSplPpc`, `ProtectUtf8StringForHost`, `ProtectUtf8StringGlobally`, `ProtectUtf16StringForHost`, `ProtectUtf16StringGlobally` |
| [Limits](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00583.html) | internal | mechanics | 2 | 0 | `GetLimits`, `IsMethodPresent` |
| [Session](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00622.html) | internal | mechanics | 0 | 5 | `StartSession`, `EndSession`, `Ping`, `CreateToken`, `CreateBlob` |
| [SrvView](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00634.html) | internal | mechanics | 2 | 5 | `ResetIterator`, `GetRecordCount`, `GetRecordRange`, `ReleaseIterator`, `ResetIteratorAsync`, `ResetIteratorAsyncGetData`, `ResetIteratorAsyncCancel` |

## Groups and membership

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [AdHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00524.html) | expose | groups-devices | 5 | 3 | `GetChildComputers`, `GetChildOUs`, `GetOU`, `UpdateOU`, `FindAdGroups`, `GetChildComputer`, `AddOU`, `RemoveOU` |
| [HostGroup](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560.html) | expose | groups-devices | 11 | 8 | `GroupIdGroups`, `GroupIdUnassigned`, `GroupIdSuper`, `AddGroup`, `UpdateGroup`, `RemoveGroup`, `GetGroupInfo`, `GetGroupInfoEx`, `GetSubgroups`, `GetGroupId`, `FindGroups`, `MoveHostsToGroup`, `MoveHostsFromGroupToGroup`, `ResolveAndMoveToGroup`, `GetDomains`, `GetDomainHosts`, `AddDomain`, `DelDomain`, `RestartNetworkScanning` |
| [HostMoveRules](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00561.html) | expose | groups-devices | 2 | 6 | `AddRule`, `UpdateRule`, `UpdateRules`, `DeleteRule`, `SetRulesOrder`, `GetRule`, `GetRules`, `ExecuteRulesNow` |
| [HostTagsApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00562.html) | expose | groups-devices | 2 | 0 | `GetHostTags`, `GetHostsTags` |
| [HostTagsRulesApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00563.html) | expose | groups-devices | 3 | 3 | `UpdateRule`, `DeleteRule`, `GetRule`, `GetRules`, `ExecuteRule`, `CancelAsyncAction` |
| [ListTags](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00584.html) | expose | groups-devices | 2 | 4 | `GetTags`, `SetTags`, `GetAllTags`, `AddTag`, `DeleteTags2`, `RenameTag` |
| [NlaDefinedNetworks](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00597.html) | expose | groups-devices | 2 | 3 | `AddNetwork`, `SetNetworkInfo`, `GetNetworkInfo`, `GetNetworksList`, `DeleteNetwork` |
| [ScanDiapasons](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00615.html) | expose | groups-devices | 2 | 4 | `AddDiapason`, `UpdateDiapason`, `RemoveDiapason`, `GetDiapason`, `GetDiapasons`, `NotifyDpnsTask` |
| [SubnetMasks](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00636.html) | expose | groups-devices | 0 | 3 | `CreateSubnet`, `ModifySubnet`, `DeleteSubnet` |

## Devices

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [CustomParams](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00540.html) | expose | groups-devices | 2 | 2 | `GetSettingsAndParams`, `SetSettingsAndParams`, `GetValues`, `SetValues` |
| [DpeKeyService](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00543.html) | expose | groups-devices | 2 | 0 | `GetDeviceKeys3`, `GetDevicesInfoForRemovedHosts` |
| [HostGroup](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560.html) | expose | groups-devices | 14 | 16 | `AddHost`, `UpdateHost`, `UpdateHostsMultiple`, `RemoveHost`, `RemoveHosts`, `GetHostInfo`, `FindHosts`, `FindHostsAsync`, `FindHostsAsyncCancel`, `FindHostsAsyncGetAccessor`, `ZeroVirusCountForGroup`, `ZeroVirusCountForHosts`, `AddHostsForSync`, `AddGroupHostsForSync`, `GetHostProducts`, `SS_Read`, `SS_Write`, `SS_CreateSection`, `SS_DeleteSection`, `SS_GetNames`, `GetRunTimeInfo`, `GetStaticInfo`, `SetNextMode`, `GetHostfixesForProductOnHost`, `GetAllHostfixes`, `FindUsers`, `SetLocInfo`, `GetHostTasks`, `GetComponentsForProductOnHost`, `GetInstanceStatistics` |
| [HWInvStorage](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00566.html) | expose | groups-devices | 6 | 13 | `GetHWInvObject`, `AddHWInvObject`, `SetHWInvObject`, `DelHWInvObject`, `SetWriteOffFlag`, `GetProcessingRules`, `SetProcessingRules`, `ExportHWInvStorage2`, `ExportHWInvStorageCancel`, `ExportHWInvStorageGetData`, `ImportHWInvStorage2`, `ImportHWInvStorageCancel`, `ImportHWInvStorageSetData`, `DelHWInvObject2`, `SetCorpFlag2`, `SetWriteOffFlag2`, `AddDynColumn`, `DelDynColumn`, `EnumDynColumns` |
| [InventoryApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00568.html) | expose | groups-devices | 6 | 2 | `GetInvProductsList`, `GetInvPatchesList`, `GetSrvCompetitorIniFileInfoList`, `SetObservedApps`, `GetObservedApps`, `DeleteUninstalledApps`, `GetHostInvProducts`, `GetHostInvPatches` |
| [WolSender](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00649.html) | expose | groups-devices | 0 | 1 | `SendWolSignal` |

## Tasks

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [GroupTaskControlApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00558.html) | expose | tasks | 3 | 4 | `ResetTasksIteratorForCluster`, `RequestStatistics`, `GetTaskByRevision`, `RestoreTaskFromRevision`, `ExportTask`, `ImportTask`, `CommitImportedTask` |
| [HostTasks](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00564.html) | expose | tasks | 3 | 5 | `ResetTasksIterator`, `GetNextTask`, `GetTaskData`, `AddTask`, `UpdateTask`, `DeleteTask`, `SetTaskStartEvent`, `GetTaskStartEvent` |
| [Tasks](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00637.html) | expose | tasks | 15 | 15 | `GetTask`, `RunTask`, `SuspendTask`, `ResumeTask`, `CancelTask`, `GetTaskStatistics`, `GetTaskStatistics2`, `GetTaskHistory`, `DeleteTask`, `GetTaskData`, `AddTask`, `UpdateTask`, `AddHostToTask`, `ProtectPassword`, `SetTaskStartEvent`, `GetTaskStartEvent`, `ResetHostIteratorForTaskStatus`, `GetNextHostStatus`, `ResetHostIteratorForTaskStatusEx`, `GetHostStatusRecordsCount`, `GetHostStatusRecordRange`, `ReleaseHostStatusIterator`, `GetAllTasksOfHost`, `GetTaskGroup`, `ResolveTaskId`, `ResetTasksIterator`, `GetNextTask`, `ReleaseTasksIterator`, `UpdateCredPasswords`, `CancelUpdateCredPasswords` |

## Policies and settings

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [ExtAud](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00549.html) | expose | policies | 1 | 2 | `GetRevision`, `UpdateRevisionDesc`, `FinalDelete` |
| [Policy](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00605.html) | expose | policies | 7 | 11 | `AddPolicy`, `UpdatePolicyData`, `DeletePolicy`, `CopyOrMovePolicy`, `MakePolicyActive`, `MakePolicyRoaming`, `SetOutbreakPolicies`, `GetOutbreakPolicies`, `GetPolicyContents`, `RevertPolicyToRevision`, `GetPoliciesForGroup`, `GetEffectivePoliciesForGroup`, `GetPolicyData`, `ExportPolicy`, `ImportPolicy`, `ExportPolicy2`, `ImportPolicy2`, `InitFileUpload` |
| [PolicyProfiles](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00606.html) | expose | policies | 6 | 6 | `EnumProfiles`, `GetProfile`, `AddProfile`, `UpdateProfile`, `RenameProfile`, `DeleteProfile`, `GetProfileSettings`, `GetPriorities`, `PutPriorities`, `GetEffectivePolicyContents`, `ExportProfile`, `ImportProfile` |
| [SrvSsRevision](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00633.html) | internal | policies | 0 | 4 | `SsRevision_Open`, `SsRevision_Close`, `SsRevision_GetNames`, `SsRevision_ReadSection` |
| [SsContents](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00635.html) | internal | policies | 0 | 12 | `Ss_Read`, `SS_GetNames`, `Ss_Update`, `Ss_Add`, `Ss_Replace`, `Ss_Clear`, `Ss_Delete`, `Ss_CreateSection`, `Ss_DeleteSection`, `Ss_Apply`, `Ss_Release`, `Ss_ApplyAsync` |

## Events and notifications

Excluded in this section: `EventNotificationsApi` (`PublishEvent` is internal product event publication, not an admin action) and `SmsQueue` (internal SMS delivery queue plumbing). `EventProcessing` is `internal` because its iterator handle backs both event search and event deletion (`InitiateDelete`, `CancelDelete`) created through `EventProcessingFactory`.

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [ConEvents](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00539.html) | internal | events-incidents-reports | 2 | 3 | `Subscribe`, `UnSubscribe`, `Retrieve`, `IsServiceConsoleAvailable`, `IsAnyServiceConsoleAvailable` |
| [EventNotificationProperties](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00545.html) | expose | events-incidents-reports | 3 | 2 | `GetDefaultSettings`, `SetDefaultSettings`, `TestNotification`, `GetNotificationLimits`, `SetNotificationLimits` |
| [EventNotificationsApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00546.html) | exclude | - | 0 | 1 | `PublishEvent` |
| [EventProcessing](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00547.html) | internal | events-incidents-reports | 3 | 2 | `GetRecordCount`, `GetRecordRange`, `InitiateDelete`, `CancelDelete`, `ReleaseIterator` |
| [EventProcessingFactory](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00548.html) | expose | events-incidents-reports | 0 | 4 | `CreateEventProcessing`, `CreateEventProcessing2`, `CreateEventProcessingForHost`, `CreateEventProcessingForHost2` |
| [KillChain](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00577.html) | expose | events-incidents-reports | 2 | 0 | `GetByIDs`, `GetByIDs2` |
| [SiemExport](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00624.html) | expose | events-incidents-reports | 2 | 1 | `SetSiemSettings`, `GetSiemSettings`, `TestSiemSettings` |
| [SmsQueue](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00626.html) | exclude | - | 1 | 2 | `Enqueue`, `Cancel`, `Clear` |
| [SmsSenders](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00627.html) | expose | events-incidents-reports | 1 | 1 | `AllowSenders`, `HasAllowedSenders` |
| [SpamEvents](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00628.html) | expose | events-incidents-reports | 1 | 3 | `GetSpamList`, `RemoveFromSpamList`, `AddToExclusion`, `RemoveFromExclusion` |

## Incidents

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [HostGroup](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560.html) | expose | events-incidents-reports | 1 | 3 | `FindIncidents`, `AddIncident`, `UpdateIncident`, `DeleteIncident` |

## Reports and queries

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [QueriesStorage](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00611.html) | expose | events-incidents-reports | 4 | 4 | `GetQueryIds`, `GetQueries`, `GetQuery`, `AddQuery`, `UpdateQuery`, `DeleteQuery`, `ExportQuery`, `ImportQuery` |
| [ReportManager](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00612.html) | expose | events-incidents-reports | 16 | 9 | `EnumReportTypes`, `GetReportTypeDetailedInfo`, `EnumReports`, `GetReportInfo`, `GetDefaultReportInfo`, `AddReport`, `UpdateReport`, `RemoveReport`, `ExecuteReportAsync`, `ExecuteReportAsyncGetData`, `ExecuteReportAsyncCancel`, `CreateChartPNG`, `GetReportIds`, `GetReportCommonData`, `GetConstantOutputForReportType`, `RequestStatisticsData`, `CancelStatisticsRequest`, `GetStatisticsData`, `CollectStatisticsAsync`, `CollectStatisticsAsyncCancel`, `CollectStatisticsAsyncGetData`, `GetFilterSettings`, `ExecuteReportAsyncCancelWaitingForSlaves`, `ResetStatisticsData`, `GetAvailableDashboards` |

## Packages and deployment

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [FileManager](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00552.html) | internal | delivery | 3 | 3 | `SaveFile`, `SetFileAttributes`, `DeleteFile`, `GetFiles`, `GetFileData`, `GetFileData2` |
| [FilesAcceptor](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00553.html) | internal | delivery | 1 | 1 | `InitiateFileUpload`, `CancelFileUpload` |
| [KLEVerControl](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00578.html) | expose | delivery | 2 | 2 | `ChangeCreatePackage`, `DownloadDistributiveAsync`, `CancelDownloadDistributive`, `GetDownloadDistributiveResult` |
| [PackagesApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00600.html) | expose | delivery | 28 | 35 | `IsPackagePublished`, `PublishStandalonePackage`, `PublishStandalonePackageForRemoteWebSrv`, `PublishMobileManifest`, `PrePublishMobilePackage`, `PrePublishMobilePackageForRemoteWebSrv`, `PublishMobilePackage`, `UnpublishMobilePackage`, `CancelRecordNewPackage`, `AllowSharedPrerequisitesInstallation`, `ResolvePackageLcid`, `GetUserAgreements`, `RecordVapmPackageAsync`, `GetPackages`, `RenamePackage`, `GetIntranetFolderForNewPackage`, `RecordNewPackage`, `RecordNewPackage2`, `RemovePackage`, `GetIntranetFolderForPackage`, `SS_Read`, `SS_Write`, `SS_SectionOperation`, `SS_GetNames`, `RemovePackage2`, `GetLoginScript`, `GetLicenseKey`, `SetLicenseKey`, `ReadPkgCfgFile`, `WritePkgCfgFile`, `ReadKpdFile`, `GetKpdProfileString`, `WriteKpdProfileString`, `GetRebootOptionsEx`, `RecordNewPackageAsync`, `GetPackageInfo`, `GetIncompatibleAppsInfo`, `SetRemoveIncompatibleApps`, `CreateExecutablePkgAsync`, `CancelCreateExecutablePkg`, `GetExecutablePackages`, `DeleteExecutablePkg`, `GetPackages2`, `GetPackageInfo2`, `UpdateBasesInPackagesAsync`, `CancelUpdateBasesInPackages`, `RetranslateToVServerAsync`, `GetMoveRuleInfo`, `GetExecutablePkgFileAsync`, `CancelGetExecutablePkgFile`, `GetEulaText`, `AcceptEulas`, `ResetDefaultServerSpecificSettings`, `AddExtendedSign`, `AddExtendedSignAsync`, `GetPackageInfoFromArchive`, `RecordNewPackage3`, `RecordNewPackage3Async`, `GetPackagePlugin`, `UpdateCleanerFileAsync2`, `CancelUpdateCleanerFileAsync`, `GetPackageInfo3`, `PublishStandaloneIosPackage` |
| [PatchParameters](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00601.html) | expose | delivery | 3 | 2 | `GetTemplate`, `SetValues`, `GetValues`, `SetValuesByPkg`, `GetValuesByPkg` |

## Updates and vulnerabilities

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [AKPatches](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00528.html) | expose | delivery | 0 | 2 | `ApprovePatch`, `ForbidPatch` |
| [IVapmSrvService](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00571.html) | expose | delivery | 0 | 1 | `SetProductAutoUpdateState` |
| [TrafficManager](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00641.html) | expose | delivery | 1 | 3 | `AddRestriction`, `UpdateRestriction`, `DeleteRestriction`, `GetRestrictions` |
| [UaControl](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00642.html) | expose | delivery | 5 | 5 | `GetAssignUasAutomatically`, `SetAssignUasAutomatically`, `GetDefaultUpdateAgentRegistrationInfo`, `RegisterUpdateAgent`, `ModifyUpdateAgent`, `UnregisterUpdateAgent`, `GetUpdateAgentInfo`, `GetUpdateAgentsDisplayInfoForHost`, `GetUpdateAgentsList`, `RegisterDmzGateway` |
| [Updates](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00643.html) | expose | delivery | 2 | 2 | `GetUpdatesInfo`, `GetAvailableUpdatesInfo`, `RemoveUpdates`, `RemoveUpdatesCancel` |
| [UpdComps](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00644.html) | expose | delivery | 0 | 3 | `UpdateAsync`, `AsyncUpdate`, `Stop` |
| [VapmControlApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00646.html) | expose | delivery | 15 | 11 | `GetEulasIdsForPatchPrerequisites`, `GetSupportedLcidsForPatchPrerequisites`, `DownloadPatchAsync`, `CancelDownloadPatch`, `GetDownloadPatchResult`, `GetDownloadPatchDataChunk`, `DeleteFilesForUpdates`, `DeleteFilesForAllMicrosoftUpdates`, `DeleteFilesForAll3rdPartyUpdates`, `DeleteFilesForAllUpdates`, `CancelDeleteFilesForUpdates`, `GetAttributesSetVersionNum`, `InitiateDownload`, `GetUpdateSupportedLanguagesFilter`, `GetPendingRulesTasks`, `ChangeApproval`, `GetEulasIdsForUpdates`, `GetEulaParams`, `GetEulasInfo`, `AcceptEulas`, `DeclineEulas`, `ChangeVulnerabilityIgnorance`, `SetPackagesToFixVulnerability`, `GetEulasIdsForVulnerabilitiesPatches`, `GetEulasIdsForVulnerabilitiesPatches2`, `IsVapmBaseReady` |

## Licensing

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [InvLicenseProducts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00569.html) | expose | delivery | 1 | 6 | `GetLicenseProducts`, `AddLicenseProduct`, `UpdateLicenseProduct`, `DeleteLicenseProduct`, `AddLicenseKey`, `UpdateLicenseKey`, `DeleteLicenseKey` |
| [LicenseInfoSync](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00580.html) | expose | delivery | 6 | 3 | `SynchronizeLicInfo2`, `TryToUnistallLicense`, `IsLicForSaasValid2`, `TryToInstallLicForSaas2`, `IsPCloudKey`, `IsPCloudKey2`, `AcquireKeysForProductOnHost`, `AcquireKeysForProductOnHost2`, `GetKeyDataForHost` |
| [LicenseKeys](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00581.html) | expose | delivery | 5 | 6 | `InstallKey`, `UninstallKey`, `GetKeyData`, `EnumKeys`, `AcquireKeyHosts`, `AcquireKeyUsageStatistics`, `CheckIfSaasLicenseIsValid`, `SaasTryToInstall`, `SaasTryToUninstall`, `AdjustKey`, `DownloadKeyFiles` |
| [LicensePolicy](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00582.html) | expose | delivery | 3 | 0 | `IsLimitedMode`, `GetTotalLicenseCount`, `GetFreeLicenseCount` |

## Access control

Excluded in this section: `TotpRegistration` (self-service TOTP secret generation and enrollment for the logged-in user must not be delegated through a shared service API).

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [HstAccessControl](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00565.html) | expose | access-topology | 16 | 10 | `ModifyScObjectAcl`, `ModifyScVServerAcl`, `SetScObjectAcl`, `SetScVServerAcl`, `GetScObjectAcl`, `GetScVServerAcl`, `DeleteScObjectAcl`, `DeleteScVServerAcl`, `GetVisualViewForAccessRights`, `AccessCheckToAdmGroup`, `GetAccessibleFuncAreas`, `GetMappingFuncAreaToPolicies`, `GetMappingFuncAreaToSettings`, `GetMappingFuncAreaToTasks`, `GetMappingFuncAreaToReports`, `AddRole`, `UpdateRole`, `DeleteRole`, `GetRole`, `FindRoles`, `GetTrustee`, `FindTrustees`, `GetPolicyReadonlyNodes`, `GetSettingsReadonlyNodes`, `IsTaskTypeReadonly`, `CheckEffectiveRights` |
| [SecurityPolicy](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00616.html) | expose | access-topology | 7 | 7 | `AddUser`, `DeleteUser`, `UpdateUser`, `GetUsers`, `ChangeUserPassword`, `GetCurrentUserId`, `GetCurrentUserTrusteeId`, `GetCurrentUserId2`, `UpdateTrustee`, `SavePerUserData`, `LoadPerUserData`, `SavePerUserData2`, `LoadPerUserData2`, `IsCurrentUserPassExpiration` |
| [SecurityPolicy3](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00617.html) | expose | access-topology | 0 | 10 | `AddSecurityGroup`, `UpdateSecurityGroup`, `DeleteSecurityGroup`, `AddUserIntoSecurityGroup`, `DeleteUserFromSecurityGroup`, `MoveUserIntoOtherSecurityGroup`, `AddTrusteeIntoSecurityGroup`, `DeleteTrusteeFromSecurityGroup`, `MoveTrusteeIntoOtherSecurityGroup`, `CloseUserConnections` |
| [TotpGlobalSettings](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00638.html) | expose | access-topology | 3 | 2 | `Set2FaRequiredForAll`, `Get2FaRequiredForAll`, `SetTotpGlobalSettings`, `GetTotpGlobalSettings`, `IfCanConfigure2FaSettings` |
| [TotpRegistration](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00639.html) | exclude | - | 1 | 4 | `GenerateSecret`, `DeleteSecret`, `SaveSecretForCurrentUser`, `IfCurrentUserMayClearSecret`, `ClearSecretForCurrentUser` |
| [TotpUserSettings](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00640.html) | expose | access-topology | 3 | 4 | `ClearUserSecret`, `IfCanClearUser2FaSecret`, `AddUserToTotpRequrementExceptions`, `IfEnabled2FaForUser`, `Check2FaForUser`, `AddUserToSetupAllowedList`, `ClearUserSecret2` |

## Server topology

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [CgwHelper](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00536.html) | internal | access-topology | 3 | 0 | `GetSlaveServerLocation`, `GetSlaveServerVsLocation`, `GetNagentLocation` |
| [GatewayConnection](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00554.html) | internal | access-topology | 0 | 5 | `PrepareGatewayConnection`, `PrepareGatewayConnectionToSecondaryServer`, `PrepareTunnelConnection`, `PrepareHybridGatewayConnectionToSecondaryServerPort`, `CloseHybridGatewayConnectionToSecondaryServerPort` |
| [GroupSync](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00556.html) | expose | access-topology | 3 | 0 | `GetSyncInfo`, `GetSyncHostsInfo`, `GetSyncDeliveryTime` |
| [GroupSyncIterator](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00557.html) | internal | access-topology | 1 | 1 | `GetNextItems`, `ReleaseIterator` |
| [ServerHierarchy](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00618.html) | expose | access-topology | 3 | 3 | `GetChildServers`, `GetServerInfo`, `RegisterServer`, `DelServer`, `UpdateServer`, `FindSlaveServers` |
| [VServers](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00647.html) | expose | access-topology | 3 | 6 | `GetVServers`, `GetVServerInfo`, `AddVServerInfo`, `UpdateVServerInfo`, `DelVServer`, `MoveVServer`, `SetPermissions`, `GetPermissions`, `RecallCertAndCloseConnections` |
| [VServers2](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00648.html) | expose | access-topology | 2 | 0 | `GetVServerStatistic`, `GetVServerStatistic2` |

## Server settings

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [AdfsSso](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00523.html) | expose | server-specialist | 3 | 3 | `GetSettings`, `GetJwks`, `SetSettings`, `SetAdfsEnabled`, `GetAdfsEnabled`, `CreateNonceAndStateForUserSession` |
| [AdmServerSettings](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00525.html) | expose | server-specialist | 1 | 1 | `GetSharedFolder`, `ChangeSharedFolder` |
| [CertPoolCtrl](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00532.html) | expose | server-specialist | 1 | 1 | `GetCertificateInfo`, `SetCertificate` |
| [CertPoolCtrl2](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00533.html) | expose | server-specialist | 1 | 0 | `GetCertificateInfoDetails` |
| [DatabaseInfo](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00541.html) | expose | server-specialist | 9 | 0 | `GetDBSize`, `GetDBDataSize`, `GetDBEventsCount`, `CheckBackupPath`, `CheckBackupPath2`, `CheckBackupCloudPath`, `CheckBackupCloudPath2`, `IsCloudSQL`, `IsLinuxSQL` |
| [EntraIdSso](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00544.html) | expose | server-specialist | 5 | 7 | `GetSettings`, `GetJwks`, `SetSettings`, `SetEntraIdEnabled`, `GetEntraIdEnabled`, `CreateNonceAndStateForUserSession`, `ValidateSettings`, `StartScanAsync`, `SetScanningSchedule`, `GetScanningSchedule`, `SetScanningEnabledFlag`, `GetScanningEnabledFlag` |
| [Gcm](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00555.html) | expose | server-specialist | 5 | 4 | `GetGcmServerSettings`, `GetGcmServerSettingsEx`, `UpdateGcmServerSettings`, `UpdateGcmServerSettingsEx`, `DeleteGcmServerSettings`, `GetGcmPropagation2VS`, `SetGcmPropagation2VS`, `CheckIfGcmServerSettingsPresent`, `CheckIfGcmServerSettingsShouldBeSet` |
| [IWebSrvRemoteSettings](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00572.html) | expose | server-specialist | 5 | 4 | `GetCertificateInfo`, `SetCustomCertificate`, `GetCustomPkgHttpFqdn`, `SetCustomPkgHttpFqdn`, `GetRemoteWebServerHosts`, `IsHostWebServer`, `SetRemoteWebServerHosts`, `SetWebSrvRemoteSettings`, `GetWebSrvRemoteSettings` |
| [IWebSrvSettings](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00573.html) | expose | server-specialist | 2 | 2 | `GetCertificateInfo`, `SetCustomCertificate`, `GetCustomPkgHttpFqdn`, `SetCustomPkgHttpFqdn` |
| [KeyService2](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00576.html) | expose | server-specialist | 1 | 1 | `ExportDpeKeys`, `ImportDpeKeys` |
| [KsnInternal](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00579.html) | expose | server-specialist | 7 | 1 | `VerifyNKsnSettings`, `GetNKsnEula`, `GetNKsnEulas`, `CheckKsnConnection`, `GetSettings`, `SendKsnStatistics`, `NeedToSendStatistics`, `VerifyKpsnConfigLoc` |
| [MigrationData](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00586.html) | expose | server-specialist | 3 | 2 | `Export`, `CancelExport`, `InitFileUpload`, `Import`, `AcquireKnownProducts` |
| [ModulesIntegrityCheck](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00587.html) | expose | server-specialist | 1 | 0 | `GetIntegrityCheckInfo` |
| [OAuth2](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00598.html) | expose | server-specialist | 6 | 12 | `GetClients`, `UpdateClients`, `DeleteClients`, `GetNewClients`, `ApproveNewClients`, `DeclineNewClients`, `GetClientsToRegistration`, `ConfirmClientsRegistration`, `DeclineClientsRegistration`, `GetResServers`, `UpdateResServers`, `DeleteResServers`, `GetNewResServers`, `ApproveNewResServers`, `DeclineNewResServers`, `GetResServersToRegistration`, `ConfirmResServersRegistration`, `DeclineResServersRegistration` |
| [RetrFiles](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00613.html) | expose | server-specialist | 3 | 1 | `GetInfo`, `GetInfoAsync`, `GetInfoAsync2`, `AddConsoleRetrRequest` |
| [ServerTransportSettings](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00619.html) | expose | server-specialist | 12 | 10 | `IsFeatureActive`, `IsFeatureActiveEx`, `SetFeatureActive`, `SetFeatureActiveEx`, `SetFeatureSettings`, `SetFeatureSettingsEx`, `GetFeatureSettings`, `GetFeatureSettingsEx`, `GetCustomSrvCertificateInfo`, `GetCustomSrvCertificateInfoEx`, `SetCustomSrvCertificate`, `SetCustomSrvCertificateEx`, `CheckDefaultCertificateExists`, `SetOrCreateDefaultCertificate`, `GetDefaultConnectionSettings`, `GetCurrentConnectionSettings`, `GetCurrentConnectionSettingsEx`, `ResetDefaultReserveCertificate`, `ResetCstmReserveCertificate`, `ResetCstmReserveCertificateEx`, `GetNumberOfManagedDevicesKSM`, `GetNumberOfManagedDevicesAgentless` |

## Application control

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [AdSecManager](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00526.html) | expose | server-specialist | 0 | 2 | `ApproveDetect`, `DisproveDetect` |
| [AppCtrlApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00529.html) | expose | server-specialist | 1 | 0 | `GetExeFileInfo` |
| [FileCategorizer2](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00551.html) | expose | server-specialist | 12 | 13 | `CreateCategory`, `GetCategory`, `GetCategoryByUUID`, `UpdateCategory`, `DeleteCategory`, `ForceCategoryUpdate`, `DoStaticAnalysisAsync`, `DoStaticAnalysisAsync2`, `DoTestStaticAnalysisAsync`, `DoTestStaticAnalysisAsync2`, `FinishStaticAnalysis`, `GetSerializedCategoryBody`, `GetSerializedCategoryBody2`, `GetCategoriesModificationCounter`, `GetSyncId`, `GetRefPolicies`, `InitFileUpload`, `CancelFileUpload`, `GetFileMetadata`, `GetFilesMetadata`, `GetFilesMetadataFromMSI`, `CancelFileMetadataOperations`, `AddExpressions`, `UpdateExpressions`, `DeleteExpression` |

## Mobile devices

Note: the three multitenancy methods inside `UserDevicesApi` (`GetMultitenancyServersInfo`, `GetMultitenancyServerSettings`, `SetMultitenancyServerSettings`) remain out of scope under the standalone multitenancy exclusion ([D8](contract-decisions.md#d8-excluded-areas)).

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [IOsMdmCertOpenApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00570.html) | expose | server-specialist | 1 | 1 | `CanInstallCertificate`, `GenerateReserveServerCertificate` |
| [MdmCertCtrlApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00585.html) | expose | server-specialist | 13 | 7 | `SetCertificateAsync2`, `CancelSetCertificate2`, `GeneratePackageAsync2`, `CancelGeneratePackage2`, `RenewCertificate`, `SetCertificateTag`, `GetRestoreData`, `DeleteCertificates`, `GetCertificatePublic`, `CheckPkiEnabled`, `CheckPkiAccount`, `GetPkiTemplates`, `GetPkiTemplatesByEKU`, `UpdateIssuanceSettings`, `GetIssuanceSettings`, `GetIssuanceSettingsByType`, `GetPackagesByPackageProduct`, `CheckMailNotificationSettings`, `GetPkiAgentSettings`, `SetPkiAgentSettings` |
| [UserDevicesApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00645.html) | expose | server-specialist | 25 | 19 | `UpdateDevice`, `GetDevice`, `GetDevices`, `GetLatestDeviceActivityDate`, `DeleteDevice`, `GlueDevices`, `CreateEnrollmentPackage`, `GetEnrollmentPackages`, `GetEnrollmentPackagesEx`, `GetEnrollmentPackage`, `GetEnrollmentPackageEx`, `DeleteEnrollmentPackage`, `GetEnrollmentPackageFileInfo`, `GetEnrollmentPackageFileData`, `PostCommand`, `PostCommand2`, `RecallCommand`, `GetCommands`, `GetCommandsAll`, `DeleteCommand`, `GetCommandsLibrary`, `GetDecipheredCommandList`, `GenerateQRCode`, `GetJournalRecords`, `GetSyncInfo`, `GetMobileAgentSettingStorageData`, `GetMultitenancyServersInfo`, `GetMultitenancyServerSettings`, `SetMultitenancyServerSettings`, `CreateEnrollmentPackage2`, `CreateEnrollmentPackage2Ex`, `CreateEnrollmentPackages`, `CreateEnrollmentPackagesMulti`, `GetDevicesExtraData`, `GetSafeBrowserAutoinstallFlag`, `SetSafeBrowserAutoinstallFlag`, `SspLoginAllowed`, `GenerateQRCodeMulti`, `GetJournalRecords2`, `GetJournalCommandResult`, `SaveEulaAndAccept`, `IsEulaAccepted`, `GetNotAcceptedEulaIds`, `GetHostsUmdmInfo` |

## Direct Network Agent (Nag*)

Excluded by the [identity decision](integration-concept.md#resource-identity-and-authority). Requires a separate capability. `NagRdu` (remote diagnostics) is [deferred](contract-decisions.md#d8-excluded-areas) as a candidate disabled-by-default capability as a later specialist capability.

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [NagCgwHelper](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00590.html) | exclude | - | 1 | 0 | `GetProductComponentLocation` |
| [NagGuiCalls](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00591.html) | exclude | - | 0 | 1 | `CallConnectorAsync` |
| [NagHstCtl](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00592.html) | exclude | - | 1 | 2 | `GetHostRuntimeInfo`, `SendProductAction`, `SendTaskAction` |
| [NagNetworkListApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00593.html) | exclude | - | 4 | 1 | `GetListItemFileInfo`, `GetListItemFileInfo2`, `GetListItemFileChunk`, `GetListItemFileChunk2`, `ReleaseFileInfo` |
| [NagRdu](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00594.html) | exclude | - | 3 | 13 | `GetCurrentHostState`, `ChangeTraceParams`, `ChangeTraceRotatedParams`, `ChangeXperfBaseParams`, `ChangeXperfRotatedParams`, `DeleteFile`, `DeleteFiles`, `GetUrlToDownloadFileFromHost`, `GetUrlToUploadFileToHost`, `SetProductStateAsync`, `DownloadEventlogAsync`, `CreateAndDownloadDumpAsync`, `DownloadCommonDataAsync`, `RunKlnagchkAsync`, `ExecuteFileAsync`, `ExecuteGsiAsync` |
| [NagRemoteScreen](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00595.html) | exclude | - | 3 | 2 | `GetExistingSessions`, `OpenSession`, `CloseSession`, `GetDataForTunnel`, `GetWdsData` |
| [NagSettings](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00596.html) | exclude | - | 1 | 0 | `GetCertificateInfo` |
| [QBTNetworkListApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00610.html) | exclude | - | 1 | 2 | `AddListItemTask`, `AddListItemsTask`, `GetListItemInfo` |

## Client-side helpers

Local cryptography and lookups. A consumer can use a standard library.

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [CertUtils](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00534.html) | exclude | - | 4 | 7 | `GetCertificateAttributes`, `GetAnyCertificateAttributes`, `GenerateSelfSignedCertificate`, `Certificate2Params`, `CreateCSR`, `IsEncrypted`, `ConvertPKCS12ToPEM`, `EncryptPEM`, `GeneratePassword`, `CheckKeypair`, `MakePKCS12` |
| [CertUtils2](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00535.html) | exclude | - | 1 | 2 | `CreateCSR2`, `CheckKeypair2`, `MakePKCS12_2` |
| [KeyService](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00575.html) | exclude | - | 0 | 4 | `DecryptData`, `EncryptDataForHost`, `EncryptData`, `GenerateTransportCertificate` |
| [OsVersion](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00599.html) | exclude | - | 2 | 0 | `GetOsByAttributes`, `GetAttributesByOs` |
| [Signature](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00625.html) | exclude | - | 1 | 0 | `VerifySignature` |

## Cloud, MSP and multitenancy

Not available on standalone KSC Linux.

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [AdTenantMngr](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00527.html) | exclude | - | 1 | 2 | `AssignScannerTenant`, `RemoveScannerTenant`, `GetScannerTenants` |
| [CloudAccess](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00538.html) | exclude | - | 2 | 0 | `AcquireAccessForKeyPair`, `VerifyCredentials` |
| [ExtTenant](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00550.html) | exclude | - | 1 | 1 | `SetExternalTenantId`, `GetExternalTenantId` |
| [MspIntegrationApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00588.html) | exclude | - | 2 | 2 | `GetSettings`, `SetSettings`, `GetStatus`, `SetStatus` |
| [Multitenancy](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00589.html) | exclude | - | 4 | 0 | `GetProducts`, `GetTenantId`, `GetAuthToken`, `CheckAuthToken` |
| [SrvCloud](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00629.html) | exclude | - | 2 | 0 | `GetCloudsInfo`, `GetCloudHostInfo` |

## Console and product internals

Web Console, agent callback or product backend plumbing with no administrator outcome.

| Class | Disposition | Domain | R | C | Methods |
| --- | --- | --- | --- | --- | --- |
| [CasbManager](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00531.html) | exclude | - | 1 | 0 | `IsCasbEnabled` |
| [GuiContext](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00559.html) | exclude | - | 0 | 1 | `SetLanguage` |
| [IamNats](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00567.html) | exclude | - | 0 | 2 | `ResetDSInfo`, `Reset` |
| [IWebUsersSrv](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00574.html) | exclude | - | 0 | 1 | `SendEmail` |
| [PLCDevApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00602.html) | exclude | - | 1 | 2 | `UpdatePLC`, `DeletePLC`, `GetPLC` |
| [PluginData](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00603.html) | exclude | - | 1 | 1 | `StorePluginData`, `LoadPluginData` |
| [PluginDataStorage](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00604.html) | exclude | - | 2 | 4 | `EnumAllKeys`, `LoadValues`, `DeleteValue`, `ReplaceValues`, `StartUploadValue`, `FinishUploadValue` |
| [ProductBackendIntegration](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00607.html) | exclude | - | 1 | 2 | `SetIntegrationToken`, `DeleteIntegrationToken`, `IfIntegrationAccessTokenValid` |
| [ProductUserTokenIssuer](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00608.html) | exclude | - | 1 | 1 | `IssueUserToken`, `RevokeUserToken` |
| [PushServerOApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00609.html) | exclude | - | 0 | 1 | `SendSyncPushMessage` |
| [RspAdUaRelation](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00614.html) | exclude | - | 1 | 6 | `GetState`, `ChangeState`, `RelationAdd`, `RelationUpdateControllers`, `RelationUpdatePassword`, `RelationRemove`, `MakeupContextForResponse` |
| [ServiceNwcCommandProvider](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00620.html) | exclude | - | 1 | 2 | `GetCommandPayload`, `SetCommandResult`, `SetCommandError` |
| [ServiceNwcDeployment](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00621.html) | exclude | - | 0 | 2 | `CreateServiceAccount`, `UpdateServiceAccountAcl` |
| [SiemDiffPublisher](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00623.html) | exclude | - | 0 | 2 | `Init`, `Publish` |
| [SrvCloudStat](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00630.html) | exclude | - | 0 | 2 | `CloudWizardStarted`, `CloudWizardCompleted` |
| [SrvIpmNewsAndStatistics](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00631.html) | exclude | - | 1 | 1 | `SendStatistics`, `GetTrackingData` |
| [SrvRi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00632.html) | exclude | - | 2 | 2 | `SetRiTaskResults`, `ShouldForceReboot`, `ShouldForceReboot2`, `SetRebootConfirmedHosts` |
