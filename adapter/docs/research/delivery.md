# Delivery Live Probe

26 December 2026 · Read-only live probe against `kscl17-server-1` (`https://ksc.localhost:13299`, KSC Linux `17.0.0.3992`)

## Scope and lab baseline

- Scope covers all **160** delivery methods across **16** classes from [native-coverage.md](../native-coverage.md): `FileManager` (6), `FilesAcceptor` (2), `KLEVerControl` (4), `PackagesApi` (63), `PatchParameters` (5), `AKPatches` (2), `IVapmSrvService` (1), `TrafficManager` (4), `UaControl` (10), `Updates` (4), `UpdComps` (3), `VapmControlApi` (26), `InvLicenseProducts` (7), `LicenseInfoSync` (9), `LicenseKeys` (11), and `LicensePolicy` (3).
- Only `Limits.IsMethodPresent`, read-only calls, missing/invalid parameter probes, and one ephemeral `LicenseKeys.EnumKeys` iterator (immediately released via `ChunkAccessor.Release`) were executed.
- Accidentally verified side effect: `UaControl.SetAssignUasAutomatically {}` coerced omitted `bEnabled` to `false` and returned `{}`. The probe immediately restored `bEnabled: true` and confirmed `UaControl.GetAssignUasAutomatically` returned `true`.
- Lab baseline during the probe: `0` uploaded files, `0` installation packages, `0` user agreements, `0` traffic restrictions, `0` update agents, `UaControl.GetAssignUasAutomatically = true`, `3` retransmitted update bundles, `51` available update components (`strLocalization = "en"`), `VapmControlApi.GetAttributesSetVersionNum = 2`, `VapmControlApi.IsVapmBaseReady = true`, `37` supported languages for `nUpdateSource = 1`, `0` inventory license products, `0` license keys (`LicenseKeys.EnumKeys` count `0`), and limited mode `true` (`0` total / `0` free) for `nFunctionality` values `1, 2, 4, 5`.
- Signatures and mutating/async method payloads that were not invoked are marked **doc-sourced** from the KSC 17 Open API reference.
- Secret values, session IDs, certificates, activation codes, and license key binary data are never recorded here.

## `Limits.IsMethodPresent` table (all 160 methods)

Every class was probed with `Limits.IsMethodPresent({"strInstance": "", "strClass": "<Class>", "strMethod": "DoesNotExistProbe"})` and returned `{"PxgRetVal": false}`. All **160** delivery methods returned `{"PxgRetVal": true}`.

Note on vendor spelling typo: `LicenseInfoSync.TryToUnistallLicense` (missing `n`) returned `true`, while `LicenseInfoSync.TryToUninstallLicense` returned `false`.

| # | Class | Method | `IsMethodPresent` | Control (`DoesNotExistProbe`) | Probe status |
| --- | --- | --- | --- | --- | --- |
| 1 | `FileManager` | `SaveFile` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 2 | `FileManager` | `SetFileAttributes` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 3 | `FileManager` | `DeleteFile` | `true` | `false` | Missing/invalid param probe |
| 4 | `FileManager` | `GetFiles` | `true` | `false` | Live read-only |
| 5 | `FileManager` | `GetFileData` | `true` | `false` | Missing/invalid param probe |
| 6 | `FileManager` | `GetFileData2` | `true` | `false` | Missing/invalid param probe |
| 7 | `FilesAcceptor` | `InitiateFileUpload` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 8 | `FilesAcceptor` | `CancelFileUpload` | `true` | `false` | Missing/invalid param probe |
| 9 | `KLEVerControl` | `ChangeCreatePackage` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 10 | `KLEVerControl` | `DownloadDistributiveAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 11 | `KLEVerControl` | `CancelDownloadDistributive` | `true` | `false` | Missing/invalid param probe |
| 12 | `KLEVerControl` | `GetDownloadDistributiveResult` | `true` | `false` | Missing/invalid param probe |
| 13 | `PackagesApi` | `IsPackagePublished` | `true` | `false` | Missing/invalid param probe |
| 14 | `PackagesApi` | `PublishStandalonePackage` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 15 | `PackagesApi` | `PublishStandalonePackageForRemoteWebSrv` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 16 | `PackagesApi` | `PublishMobileManifest` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 17 | `PackagesApi` | `PrePublishMobilePackage` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 18 | `PackagesApi` | `PrePublishMobilePackageForRemoteWebSrv` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 19 | `PackagesApi` | `PublishMobilePackage` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 20 | `PackagesApi` | `UnpublishMobilePackage` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 21 | `PackagesApi` | `CancelRecordNewPackage` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 22 | `PackagesApi` | `AllowSharedPrerequisitesInstallation` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 23 | `PackagesApi` | `ResolvePackageLcid` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 24 | `PackagesApi` | `GetUserAgreements` | `true` | `false` | Live read-only |
| 25 | `PackagesApi` | `RecordVapmPackageAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 26 | `PackagesApi` | `GetPackages` | `true` | `false` | Live read-only |
| 27 | `PackagesApi` | `RenamePackage` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 28 | `PackagesApi` | `GetIntranetFolderForNewPackage` | `true` | `false` | Missing/invalid param probe |
| 29 | `PackagesApi` | `RecordNewPackage` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 30 | `PackagesApi` | `RecordNewPackage2` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 31 | `PackagesApi` | `RemovePackage` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 32 | `PackagesApi` | `GetIntranetFolderForPackage` | `true` | `false` | Missing/invalid param probe |
| 33 | `PackagesApi` | `SS_Read` | `true` | `false` | Missing/invalid param probe |
| 34 | `PackagesApi` | `SS_Write` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 35 | `PackagesApi` | `SS_SectionOperation` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 36 | `PackagesApi` | `SS_GetNames` | `true` | `false` | Missing/invalid param probe |
| 37 | `PackagesApi` | `RemovePackage2` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 38 | `PackagesApi` | `GetLoginScript` | `true` | `false` | Missing/invalid param probe |
| 39 | `PackagesApi` | `GetLicenseKey` | `true` | `false` | Missing/invalid param probe |
| 40 | `PackagesApi` | `SetLicenseKey` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 41 | `PackagesApi` | `ReadPkgCfgFile` | `true` | `false` | Missing/invalid param probe |
| 42 | `PackagesApi` | `WritePkgCfgFile` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 43 | `PackagesApi` | `ReadKpdFile` | `true` | `false` | Missing/invalid param probe |
| 44 | `PackagesApi` | `GetKpdProfileString` | `true` | `false` | Missing/invalid param probe |
| 45 | `PackagesApi` | `WriteKpdProfileString` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 46 | `PackagesApi` | `GetRebootOptionsEx` | `true` | `false` | Missing/invalid param probe |
| 47 | `PackagesApi` | `RecordNewPackageAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 48 | `PackagesApi` | `GetPackageInfo` | `true` | `false` | Missing/invalid param probe |
| 49 | `PackagesApi` | `GetIncompatibleAppsInfo` | `true` | `false` | Missing/invalid param probe |
| 50 | `PackagesApi` | `SetRemoveIncompatibleApps` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 51 | `PackagesApi` | `CreateExecutablePkgAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 52 | `PackagesApi` | `CancelCreateExecutablePkg` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 53 | `PackagesApi` | `GetExecutablePackages` | `true` | `false` | Missing/invalid param probe |
| 54 | `PackagesApi` | `DeleteExecutablePkg` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 55 | `PackagesApi` | `GetPackages2` | `true` | `false` | Live read-only |
| 56 | `PackagesApi` | `GetPackageInfo2` | `true` | `false` | Missing/invalid param probe |
| 57 | `PackagesApi` | `UpdateBasesInPackagesAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 58 | `PackagesApi` | `CancelUpdateBasesInPackages` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 59 | `PackagesApi` | `RetranslateToVServerAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 60 | `PackagesApi` | `GetMoveRuleInfo` | `true` | `false` | Missing/invalid param probe |
| 61 | `PackagesApi` | `GetExecutablePkgFileAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 62 | `PackagesApi` | `CancelGetExecutablePkgFile` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 63 | `PackagesApi` | `GetEulaText` | `true` | `false` | Missing/invalid param probe |
| 64 | `PackagesApi` | `AcceptEulas` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 65 | `PackagesApi` | `ResetDefaultServerSpecificSettings` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 66 | `PackagesApi` | `AddExtendedSign` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 67 | `PackagesApi` | `AddExtendedSignAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 68 | `PackagesApi` | `GetPackageInfoFromArchive` | `true` | `false` | Missing/invalid param probe |
| 69 | `PackagesApi` | `RecordNewPackage3` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 70 | `PackagesApi` | `RecordNewPackage3Async` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 71 | `PackagesApi` | `GetPackagePlugin` | `true` | `false` | Missing/invalid param probe |
| 72 | `PackagesApi` | `UpdateCleanerFileAsync2` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 73 | `PackagesApi` | `CancelUpdateCleanerFileAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 74 | `PackagesApi` | `GetPackageInfo3` | `true` | `false` | Live probe (`KLSTD 1194` not implemented) |
| 75 | `PackagesApi` | `PublishStandaloneIosPackage` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 76 | `PatchParameters` | `GetTemplate` | `true` | `false` | Missing/invalid param probe |
| 77 | `PatchParameters` | `SetValues` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 78 | `PatchParameters` | `GetValues` | `true` | `false` | Missing/invalid param probe |
| 79 | `PatchParameters` | `SetValuesByPkg` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 80 | `PatchParameters` | `GetValuesByPkg` | `true` | `false` | Missing/invalid param probe |
| 81 | `AKPatches` | `ApprovePatch` | `true` | `false` | Missing/invalid param probe |
| 82 | `AKPatches` | `ForbidPatch` | `true` | `false` | Missing/invalid param probe |
| 83 | `IVapmSrvService` | `SetProductAutoUpdateState` | `true` | `false` | Missing/invalid param probe |
| 84 | `TrafficManager` | `AddRestriction` | `true` | `false` | Missing-param probe (`KLSTD 1187`) |
| 85 | `TrafficManager` | `UpdateRestriction` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 86 | `TrafficManager` | `DeleteRestriction` | `true` | `false` | Missing/invalid param probe |
| 87 | `TrafficManager` | `GetRestrictions` | `true` | `false` | Live read-only |
| 88 | `UaControl` | `GetAssignUasAutomatically` | `true` | `false` | Live read-only |
| 89 | `UaControl` | `SetAssignUasAutomatically` | `true` | `false` | Empty-body probe (coerced to `false`, restored to `true`) |
| 90 | `UaControl` | `GetDefaultUpdateAgentRegistrationInfo` | `true` | `false` | Live read-only |
| 91 | `UaControl` | `RegisterUpdateAgent` | `true` | `false` | Missing-param probe (`KLSTD 1187`) |
| 92 | `UaControl` | `ModifyUpdateAgent` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 93 | `UaControl` | `UnregisterUpdateAgent` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 94 | `UaControl` | `GetUpdateAgentInfo` | `true` | `false` | Missing/invalid param probe |
| 95 | `UaControl` | `GetUpdateAgentsDisplayInfoForHost` | `true` | `false` | Missing/invalid param probe |
| 96 | `UaControl` | `GetUpdateAgentsList` | `true` | `false` | Live read-only |
| 97 | `UaControl` | `RegisterDmzGateway` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 98 | `Updates` | `GetUpdatesInfo` | `true` | `false` | Live read-only |
| 99 | `Updates` | `GetAvailableUpdatesInfo` | `true` | `false` | Live read-only |
| 100 | `Updates` | `RemoveUpdates` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 101 | `Updates` | `RemoveUpdatesCancel` | `true` | `false` | Missing/invalid param probe |
| 102 | `UpdComps` | `UpdateAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 103 | `UpdComps` | `AsyncUpdate` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 104 | `UpdComps` | `Stop` | `true` | `false` | Missing/invalid param probe |
| 105 | `VapmControlApi` | `GetEulasIdsForPatchPrerequisites` | `true` | `false` | Missing/invalid param probe |
| 106 | `VapmControlApi` | `GetSupportedLcidsForPatchPrerequisites` | `true` | `false` | Missing/invalid param probe |
| 107 | `VapmControlApi` | `DownloadPatchAsync` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 108 | `VapmControlApi` | `CancelDownloadPatch` | `true` | `false` | Missing/invalid param probe |
| 109 | `VapmControlApi` | `GetDownloadPatchResult` | `true` | `false` | Missing/invalid param probe |
| 110 | `VapmControlApi` | `GetDownloadPatchDataChunk` | `true` | `false` | Missing/invalid param probe |
| 111 | `VapmControlApi` | `DeleteFilesForUpdates` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 112 | `VapmControlApi` | `DeleteFilesForAllMicrosoftUpdates` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 113 | `VapmControlApi` | `DeleteFilesForAll3rdPartyUpdates` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 114 | `VapmControlApi` | `DeleteFilesForAllUpdates` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 115 | `VapmControlApi` | `CancelDeleteFilesForUpdates` | `true` | `false` | Missing/invalid param probe |
| 116 | `VapmControlApi` | `GetAttributesSetVersionNum` | `true` | `false` | Live read-only |
| 117 | `VapmControlApi` | `InitiateDownload` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 118 | `VapmControlApi` | `GetUpdateSupportedLanguagesFilter` | `true` | `false` | Live read-only |
| 119 | `VapmControlApi` | `GetPendingRulesTasks` | `true` | `false` | Live read-only |
| 120 | `VapmControlApi` | `ChangeApproval` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 121 | `VapmControlApi` | `GetEulasIdsForUpdates` | `true` | `false` | Missing/invalid param probe |
| 122 | `VapmControlApi` | `GetEulaParams` | `true` | `false` | Missing/invalid param probe |
| 123 | `VapmControlApi` | `GetEulasInfo` | `true` | `false` | Missing/invalid param probe |
| 124 | `VapmControlApi` | `AcceptEulas` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 125 | `VapmControlApi` | `DeclineEulas` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 126 | `VapmControlApi` | `ChangeVulnerabilityIgnorance` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 127 | `VapmControlApi` | `SetPackagesToFixVulnerability` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 128 | `VapmControlApi` | `GetEulasIdsForVulnerabilitiesPatches` | `true` | `false` | Missing/invalid param probe |
| 129 | `VapmControlApi` | `GetEulasIdsForVulnerabilitiesPatches2` | `true` | `false` | Missing/invalid param probe |
| 130 | `VapmControlApi` | `IsVapmBaseReady` | `true` | `false` | Live read-only |
| 131 | `InvLicenseProducts` | `GetLicenseProducts` | `true` | `false` | Live read-only |
| 132 | `InvLicenseProducts` | `AddLicenseProduct` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 133 | `InvLicenseProducts` | `UpdateLicenseProduct` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 134 | `InvLicenseProducts` | `DeleteLicenseProduct` | `true` | `false` | Missing/invalid param probe |
| 135 | `InvLicenseProducts` | `AddLicenseKey` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 136 | `InvLicenseProducts` | `UpdateLicenseKey` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 137 | `InvLicenseProducts` | `DeleteLicenseKey` | `true` | `false` | Missing/invalid param probe |
| 138 | `LicenseInfoSync` | `SynchronizeLicInfo2` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 139 | `LicenseInfoSync` | `TryToUnistallLicense` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 140 | `LicenseInfoSync` | `IsLicForSaasValid2` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 141 | `LicenseInfoSync` | `TryToInstallLicForSaas2` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 142 | `LicenseInfoSync` | `IsPCloudKey` | `true` | `false` | Live read-only |
| 143 | `LicenseInfoSync` | `IsPCloudKey2` | `true` | `false` | Live read-only |
| 144 | `LicenseInfoSync` | `AcquireKeysForProductOnHost` | `true` | `false` | Missing/invalid param probe |
| 145 | `LicenseInfoSync` | `AcquireKeysForProductOnHost2` | `true` | `false` | Missing/invalid param probe |
| 146 | `LicenseInfoSync` | `GetKeyDataForHost` | `true` | `false` | Missing/invalid param probe |
| 147 | `LicenseKeys` | `InstallKey` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 148 | `LicenseKeys` | `UninstallKey` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 149 | `LicenseKeys` | `GetKeyData` | `true` | `false` | Missing/invalid param probe |
| 150 | `LicenseKeys` | `EnumKeys` | `true` | `false` | Live read-only |
| 151 | `LicenseKeys` | `AcquireKeyHosts` | `true` | `false` | Missing/invalid param probe |
| 152 | `LicenseKeys` | `AcquireKeyUsageStatistics` | `true` | `false` | Missing/invalid param probe |
| 153 | `LicenseKeys` | `CheckIfSaasLicenseIsValid` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 154 | `LicenseKeys` | `SaasTryToInstall` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 155 | `LicenseKeys` | `SaasTryToUninstall` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 156 | `LicenseKeys` | `AdjustKey` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 157 | `LicenseKeys` | `DownloadKeyFiles` | `true` | `false` | Presence only (doc-sourced mutation/async/side-effect) |
| 158 | `LicensePolicy` | `IsLimitedMode` | `true` | `false` | Live read-only |
| 159 | `LicensePolicy` | `GetTotalLicenseCount` | `true` | `false` | Live read-only |
| 160 | `LicensePolicy` | `GetFreeLicenseCount` | `true` | `false` | Live read-only |

## `KLSTD 1194` and observed error codes

All responses below were returned with **HTTP 200**:

| Call | Module | Code / Subcode | Observed behavior / message |
| --- | --- | --- | --- |
| `PackagesApi.DoesNotExistProbe` | `KLSTD` | `1194 / 0` | Call PackagesApi.DoesNotExistProbe for the instance '' (listener '') does not exist (any more?) |
| `VapmControlApi.DoesNotExistProbe` | `KLSTD` | `1194 / 0` | Call VapmControlApi.DoesNotExistProbe for the instance '' (listener '') does not exist (any more?) |
| `LicenseKeys.DoesNotExistProbe` | `KLSTD` | `1194 / 0` | Call LicenseKeys.DoesNotExistProbe for the instance '' (listener '') does not exist (any more?) |
| `FileManager.GetFileData` | `KLSTD` | `1187 / 0` | Bad parameter "wstrFileId" |
| `FileManager.GetFileData2` | `KLSTD` | `1187 / 0` | Bad parameter "wstrFileId" |
| `FileManager.DeleteFile` | `KLSTD` | `1187 / 0` | Bad parameter "wstrFileId" |
| `FilesAcceptor.CancelFileUpload` | `KLSTD` | `1187 / 0` | Bad parameter "wstrFileId" |
| `KLEVerControl.CancelDownloadDistributive` | `KLSTD` | `1187 / 0` | Bad parameter "wstrRequestId" |
| `KLEVerControl.GetDownloadDistributiveResult` | `KLSTD` | `1187 / 0` | Bad parameter "wstrRequestId" |
| `PackagesApi.IsPackagePublished` | `KLSTD` | `1187 / 0` | Bad parameter "nPkgExecId" |
| `PackagesApi.IsPackagePublished#bad` | `KLSTD` | `1192 / 0` | Impossible convert value 'nPkgExecId' with type 'string' to 'int' |
| `PackagesApi.IsPackagePublished#miss` | none | `HTTP 200` | No error: `{'PxgRetVal': False}` |
| `PackagesApi.GetPackageInfo` | `KLSTD` | `1187 / 0` | Bad parameter "nPackageId" |
| `PackagesApi.GetPackageInfo#miss` | `KLSTD` | `1186 / 0` | Object not found |
| `PackagesApi.GetPackageInfo2#miss` | `KLSTD` | `1186 / 0` | Object not found |
| `PackagesApi.GetPackageInfo3#miss` | `KLSTD` | `1194 / 0` | Function is not implemented |
| `PackagesApi.GetIntranetFolderForPackage#miss` | `KLPKG` | `1342 / 0` | Package 999999 not found. |
| `PackagesApi.GetEulaText` | `KLSTD` | `1187 / 0` | Bad parameter "nEulaId" |
| `PackagesApi.GetEulaText#miss` | none | `HTTP 200` | No error: `{'wstrEulaText': ''}` |
| `PackagesApi.GetMoveRuleInfo` | none | `HTTP 200` | No error: `{'PxgRetVal': {}}` |
| `PackagesApi.GetMoveRuleInfo#miss` | none | `HTTP 200` | No error: `{'PxgRetVal': {}}` |
| `PackagesApi.GetPackagePlugin#miss` | `KLPKG` | `1342 / 0` | Package 999999 not found. |
| `PackagesApi.GetExecutablePackages#miss` | none | `HTTP 200` | No error: `{'PxgRetVal': {}}` |
| `PackagesApi.GetPackageInfoFromArchive` | `KLSTD` | `1187 / 0` | Bad parameter "wstrFileId" |
| `PackagesApi.GetRebootOptionsEx` | `KLSTD` | `1187 / 0` | Bad parameter "nPackageId" |
| `PackagesApi.GetIncompatibleAppsInfo` | `KLSTD` | `1187 / 0` | Bad parameter "nPackageId" |
| `PackagesApi.GetLoginScript` | `KLSTD` | `1187 / 0` | Bad parameter "nPackageId" |
| `PackagesApi.GetLicenseKey` | `KLSTD` | `1187 / 0` | Bad parameter "nPackageId" |
| `PackagesApi.ReadPkgCfgFile` | `KLSTD` | `1187 / 0` | Bad parameter "nPackageId" |
| `PackagesApi.ReadKpdFile` | `KLSTD` | `1187 / 0` | Bad parameter "nPackageId" |
| `PackagesApi.GetKpdProfileString` | `KLSTD` | `1187 / 0` | Bad parameter "nPackageId" |
| `PackagesApi.SS_Read` | `KLSTD` | `1187 / 0` | Bad parameter "wstrStorageDescr" |
| `PackagesApi.SS_GetNames` | `KLSTD` | `1187 / 0` | Bad parameter "wstrStorageDescr" |
| `PackagesApi.GetIntranetFolderForNewPackage` | `KLSTD` | `1187 / 0` | Bad parameter "wstrProductName" |
| `PatchParameters.GetTemplate` | `KLSTD` | `1187 / 0` | Bad parameter "patchID" |
| `PatchParameters.GetValues` | `KLSTD` | `1187 / 0` | Bad parameter "patchID" |
| `PatchParameters.GetValuesByPkg` | `KLSTD` | `1187 / 0` | Bad parameter "packageID" |
| `PatchParameters.GetValuesByPkg#miss` | none | `HTTP 200` | No error: `{'PxgRetVal': None}` |
| `TrafficManager.DeleteRestriction` | none | `HTTP 200` | No error: `{}` |
| `TrafficManager.DeleteRestriction#miss` | none | `HTTP 200` | No error: `{}` |
| `UaControl.GetUpdateAgentInfo` | `KLSTD` | `1187 / 0` | Bad parameter "wstrUaHostId" |
| `UaControl.GetUpdateAgentInfo#miss` | `FT` | `1682 / 0` | Bad function parameters. |
| `UaControl.GetUpdateAgentsDisplayInfoForHost` | `KLSTD` | `1187 / 0` | Bad parameter "wstrHostId" |
| `UaControl.GetUpdateAgentsDisplayInfoForHost#miss` | none | `HTTP 200` | No error: `{'pUaInfo': []}` |
| `Updates.RemoveUpdatesCancel` | `KLSTD` | `1187 / 0` | Bad parameter "strRequestId" |
| `Updates.GetAvailableUpdatesInfo` | `KLSTD` | `1187 / 0` | Bad parameter "strLocalization" |
| `UpdComps.Stop` | `KLSTD` | `1187 / 0` | Bad parameter "wsRequestId" |
| `VapmControlApi.GetEulasIdsForPatchPrerequisites` | `KLSTD` | `1198 / 0` | Assertion "!!llPatchGlobalId" failed |
| `VapmControlApi.GetSupportedLcidsForPatchPrerequisites` | `KLSTD` | `1182 / 0` | patchId |
| `VapmControlApi.GetDownloadPatchResult` | `KLSTD` | `1187 / 0` | Bad parameter "wstrRequestId" |
| `VapmControlApi.GetDownloadPatchDataChunk` | `KLSTD` | `1187 / 0` | Bad parameter "wstrRequestId" |
| `VapmControlApi.CancelDownloadPatch` | `KLSTD` | `1187 / 0` | Bad parameter "wstrRequestId" |
| `VapmControlApi.CancelDeleteFilesForUpdates` | `KLSTD` | `1187 / 0` | Bad parameter "wstrRequestId" |
| `VapmControlApi.GetEulasIdsForUpdates` | `KLSTD` | `1187 / 0` | Bad parameter "pUpdates" |
| `VapmControlApi.GetEulaParams` | none | `HTTP 200` | No error: `{'pEulaParams': None}` |
| `VapmControlApi.GetEulaParams#miss` | none | `HTTP 200` | No error: `{'pEulaParams': None}` |
| `VapmControlApi.GetEulasInfo` | `KLSTD` | `1187 / 0` | Bad parameter "pUpdates" |
| `VapmControlApi.GetEulasIdsForVulnerabilitiesPatches` | `KLSTD` | `1187 / 0` | Bad parameter "pVulnerabilities" |
| `VapmControlApi.GetEulasIdsForVulnerabilitiesPatches2` | `KLSTD` | `1187 / 0` | Bad parameter "pVulnerabilities" |
| `LicenseInfoSync.AcquireKeysForProductOnHost` | `KLSTD` | `1187 / 0` | Bad parameter "szwHostName" |
| `LicenseInfoSync.AcquireKeysForProductOnHost2` | `KLSTD` | `1187 / 0` | Bad parameter "szwHostName" |
| `LicenseInfoSync.GetKeyDataForHost` | `KLSTD` | `1187 / 0` | Bad parameter "szwSerial" |
| `LicenseInfoSync.IsPCloudKey` | none | `HTTP 200` | No error: `{'PxgRetVal': False}` |
| `LicenseInfoSync.IsPCloudKey2` | `KLSTD` | `1187 / 0` | Bad parameter "pKeyInfo" |
| `LicenseKeys.GetKeyData` | `KLSTD` | `1187 / 0` | Bad parameter "pKeyInfo" |
| `LicenseKeys.AcquireKeyUsageStatistics` | `KLSTD` | `1187 / 0` | Bad parameter "wstrSerial" |
| `LicenseKeys.AcquireKeyUsageStatistics#miss` | none | `HTTP 200` | No error: `{'PxgRetVal': [{'type': 'params', 'value': {'KLLICSRV_ST_ACTIVE_HOST_COUNT': 0, 'KLLICSRV_ST_HOST_CO` |
| `LicenseKeys.EnumKeys` | `KLSTD` | `1187 / 0` | Bad parameter "vecFields" |
| `LicenseKeys.AcquireKeyHosts` | `KLSTD` | `1187 / 0` | Bad parameter "pInData" |
| `LicensePolicy.IsLimitedMode` | `KLSTD` | `1187 / 0` | Bad parameter "nFunctionality" |
| `LicensePolicy.GetTotalLicenseCount` | `KLSTD` | `1187 / 0` | Bad parameter "nFunctionality" |
| `LicensePolicy.GetFreeLicenseCount` | `KLSTD` | `1187 / 0` | Bad parameter "nFunctionality" |
| `AKPatches.ApprovePatch` | `KLSTD` | `1187 / 0` | Bad parameter "szwPatchId" |
| `AKPatches.ForbidPatch` | `KLSTD` | `1187 / 0` | Bad parameter "szwPatchId" |
| `IVapmSrvService.SetProductAutoUpdateState` | `KLSTD` | `1187 / 0` | Bad parameter "parProd" |
| `InvLicenseProducts.DeleteLicenseProduct` | `KLSTD` | `1187 / 0` | Bad parameter "nLicProdId" |
| `InvLicenseProducts.DeleteLicenseKey` | `KLSTD` | `1187 / 0` | Bad parameter "nLicKeyId" |

## Key live quirks and adapter traps

1. **False-positive `IsMethodPresent`:** `PackagesApi.GetPackageInfo3` returns `{"PxgRetVal": true}` from `Limits.IsMethodPresent`, yet calling it with `{"nPackageId": 999999}` returns `KLSTD 1194 / 0` (`Function is not implemented`). Callers should treat `KLSTD 1194` on `GetPackageInfo3` as unsupported on KSC Linux 17.0.0.3992 and fall back to `GetPackageInfo2`.
2. **Silent boolean coercion on `UaControl.SetAssignUasAutomatically`:** Calling with `{}` (missing `bEnabled`) succeeds with `{}` and sets automatic UA assignment to `false`. The Go encoder must require an explicit `bool` value and always serialize `bEnabled`.
3. **Vendor method typo:** `LicenseInfoSync.TryToUnistallLicense` (missing `n` in Uninstall) is the live method name. The correctly spelled `TryToUninstallLicense` does not exist.
4. **Parameter name mismatches between error strings and wire params:**
   - `PatchParameters.GetValuesByPkg` requires wire key `packageId` (lowercase `d`); sending `packageID` fails with `KLSTD 1187` (`Bad parameter "packageID"`).
   - `LicenseKeys.EnumKeys` requires non-empty wire key `pFields`; omitting it or passing `[]` or `vecFields` fails with `KLSTD 1187` (`Bad parameter "vecFields"`).
   - `LicenseKeys.GetKeyData` checks `pKeyInfo` and reports `Bad parameter "pInData"` on `{}`.
   - `LicenseInfoSync.GetKeyDataForHost` reports `Bad parameter "szwHostname"` (lowercase `n`) for missing/invalid `szwHostName`.
5. **Custom error modules observed:**
   - `KLPKG 1342 / 0`: package not found (`PackagesApi.GetIntranetFolderForPackage`, `PackagesApi.GetPackagePlugin`).
   - `FT 1682 / 0`: bad function parameters (`UaControl.GetUpdateAgentInfo` with missing host ID).
   - `VAPM 2653 / 0`: patch not found (`PatchParameters.GetTemplate` with missing `patchID`).
   - `KLSTD 1198 / 0`: assertion failure (`VapmControlApi.GetEulasIdsForPatchPrerequisites` on empty request).
   - `KLSTD 1182 / 0`: missing `patchId` (`VapmControlApi.GetSupportedLcidsForPatchPrerequisites`).
6. **Null vs empty array/object responses:**
   - `PackagesApi.GetPackages` returns `{"PxgRetVal": null}` when empty; `PackagesApi.GetPackages2` returns `{"PxgRetVal": []}`.
   - `VapmControlApi.GetPendingRulesTasks` returns `{"pTasksIds": null}` when empty.
   - `VapmControlApi.GetEulasInfo` and `GetEulasIdsForUpdates` return `{"pEulasInfo": null}` and `{"pEulaIds": null}` on empty input.
   - `VapmControlApi.GetEulaParams` and `PatchParameters.GetValuesByPkg` return `null` out-params on missing IDs instead of an error.
   - `PackagesApi.IsPackagePublished` returns `false`, `GetEulaText` returns `""`, `GetMoveRuleInfo` and `GetExecutablePackages` return `{}`, and `UaControl.GetUpdateAgentsDisplayInfoForHost` returns `[]` on missing IDs.
   - `TrafficManager.DeleteRestriction` returns `{}` even on missing/nonexistent IDs (idempotent no-op).
   - `LicenseKeys.AcquireKeyUsageStatistics` returns a single zeroed stats record for a nonexistent serial number.
7. **`LicensePolicy` valid functionality IDs:** Probing `0..10` showed `nFunctionality` values `1, 2, 4, 5` succeed (returning `limited=true, total=0, free=0` on the unlicensed lab server), while `0, 3, 6..10` and `-1` return `KLSTD 1187`, and string values return `KLSTD 1192`.
8. **Mixed `PxgRetVal` / top-level out-parameters:**
   - `FilesAcceptor.InitiateFileUpload` (`out: wstrFileId, wstrUploadURL`)
   - `KLEVerControl.GetDownloadDistributiveResult` (`out: wstrDownloadPath`)
   - `PackagesApi.RemovePackage2` (`out: bResult, pTasks`)
   - `PackagesApi.GetLicenseKey` (`out: wstrKeyFileName, pMemoryChunk`)
   - `PackagesApi.GetEulaText` (`out: wstrEulaText`)
   - `TrafficManager.GetRestrictions` (`out: pRestrictions`)
   - `UaControl.GetDefaultUpdateAgentRegistrationInfo` (`out: pUaInfo`)
   - `UaControl.GetUpdateAgentInfo` (`out: pUaInfo`)
   - `UaControl.GetUpdateAgentsDisplayInfoForHost` (`out: pUaInfo`)
   - `UaControl.GetUpdateAgentsList` (`out: pUasArr`)
   - `Updates.GetAvailableUpdatesInfo` (`out: pAvailableUpdateComps`)
   - `VapmControlApi.GetEulasIdsForPatchPrerequisites` (`out: pEulasIds`)
   - `VapmControlApi.GetSupportedLcidsForPatchPrerequisites` (`out: pLcids`)
   - `VapmControlApi.GetDownloadPatchResult` (`out: wstrFileName, nSize`)
   - `VapmControlApi.GetUpdateSupportedLanguagesFilter` (`out: pSupportedLanguages`)
   - `VapmControlApi.GetPendingRulesTasks` (`out: pTasksIds`)
   - `VapmControlApi.GetEulasIdsForUpdates` (`out: pEulaIds`)
   - `VapmControlApi.GetEulaParams` (`out: pEulaParams`)
   - `VapmControlApi.GetEulasInfo` (`out: pEulasInfo`)
   - `LicenseInfoSync.AcquireKeysForProductOnHost` (`out: wstrActiveKey, wstrReservedKey`)
   - `LicenseKeys.EnumKeys` (`out: lKeyCount, wstrIterator`)
   - `LicenseKeys.AcquireKeyHosts` (`out: lKeyCount, wstrIterator`)
9. **Live read-only record schemas observed:**
   - `Updates.GetUpdatesInfo`: array of `params` objects with `ChangeStatus`, `CompId`, `Component`, `ComponentList`, `Date` (`datetime`), `FileName`, `Index`, `KLUPDSRV_BUNDLE_DWL_DATE` (`datetime`), `KLUPDSRV_BUNDLE_ID`, `KLUPDSRV_BUNDLE_TYPE_DESCR`, `RelativeSrvPath`, `Size` (`long`), `Type`.
   - `Updates.GetAvailableUpdatesInfo`: `pAvailableUpdateComps.KLUpdates` array of `params` objects with `AppId`, `AppSuperId`, `CompId`, `Descr`, `Name`.
   - `UaControl.GetDefaultUpdateAgentRegistrationInfo`: `pUaInfo` containing `CgMobileAuthCert` (binary/params, redacted in logs), `CgMobileAuthPort` (`13293`), `CgMobilePort` (`13292`), `CgMobileUrl`, `CgOpenMobileAuthPort`, `CgOpenMobilePort`, `CgOpenWebConsolePort`, `CgRegisteredSslAddress`, `CgRemoteAddress`, `CgServerInitiateConnection`, `CgWebConsolePort` (`13299`), `UaCustomFolder`, `UaDistributePackages`, `UaDistributeUpdates`, `UaHostDisplayName`, `UaHostId`, `UaIsCg`, `UaMulticastAddr`, `UaNonSslPort` (`14000`), `UaPort` (`13000`), `UaPushServerPort` (`13295`), `UaReserved`, `UaRunPushServer`, `UaUpdFolder`, `UaUpdTask`.
   - `VapmControlApi.GetEulaParams(1)`: `pEulaParams` with `nLCID`, `nSource`, `strEULA`.
   - `LicenseKeys.AcquireKeyUsageStatistics`: array of `params` objects with `KLLICSRV_ST_ACTIVE_HOST_COUNT`, `KLLICSRV_ST_HOST_COUNT`, `KLLICSRV_ST_IOSMDM_DEV_COUNT`, `KLLICSRV_ST_KESMOB_DEV_COUNT`, `KLLICSRV_ST_VSERVER_ID`, `KLLICSRV_ST_VSERVER_NAME`.
   - `InvLicenseProducts.GetLicenseProducts`: `PxgRetVal.KLINVLIC_LIC_PRODUCTS_ARRAY` (array).
10. **Secret and binary hygiene:** Never log raw `LicenseKeys.GetKeyData`, `PackagesApi.GetLicenseKey`, `PackagesApi.SetLicenseKey`, `LicenseKeys.InstallKey`, `LicenseKeys.DownloadKeyFiles`, `UaControl` `CgMobileAuthCert`, or raw activation codes. Also treat `FileManager.GetFileData*` / `VapmControlApi.GetDownloadPatchDataChunk` / `PackagesApi.ReadPkgCfgFile` / `ReadKpdFile` as bounded binary payloads.

## Transport allowlist summary (`deliveryMethodPolicies()`)

- **Safe replay (62 methods):** read-only metadata, status, and bounded chunk/info queries.
- **Replay-unsafe (98 methods):** mutations, uploads/cancels, async job triggers, EULA acceptance/decline, patch/vulnerability approvals, license install/uninstall/sync, and iterator creation (`LicenseKeys.EnumKeys`, `LicenseKeys.AcquireKeyHosts`).

See `adapter/internal/kscapi/packages_api.go` for the exact method constants, codecs, and `deliveryMethodPolicies()` map.
