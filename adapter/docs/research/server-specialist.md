# Server Settings, Application Control, and Mobile Devices Live Probe

26 December 2026 · Read-only live probe against `kscl17-server-1` (`https://ksc.localhost:13299`, KSC Linux `17.0.0.3992`)

## Scope and lab baseline

- **Coverage count note:** [native-coverage.md](../native-coverage.md) lists **208** total methods across **22** classes: Server settings (**114** across 16 classes), Application control (**28** across 3 classes), and Mobile devices (**66** across 3 classes). Excluding the **3** multitenancy methods inside `UserDevicesApi` (`GetMultitenancyServersInfo`, `GetMultitenancyServerSettings`, `SetMultitenancyServerSettings`, out of scope per [D8](../contract-decisions.md#d8-excluded-areas)) yields **205 exposed methods** in `serverMethodPolicies()`.
- **Strictly read-only probe:** Only `Limits.IsMethodPresent`, `DoesNotExistProbe` controls, read-only calls, and safe missing/invalid-parameter checks were executed. No certificates, SSO configs, OAuth2 registrations, shared folders, KSN settings, migrations, categories, or mobile devices were created, modified, or deleted.
- **Secret hygiene:** No passwords, session IDs, API keys, OAuth secrets, client secrets, nonces, states, encryption keys, private keys, PKCS#12/PEM payloads, or certificate blobs are printed or recorded here.
- **Lab baseline observed:**
  - `AdmServerSettings.GetSharedFolder` = `"/var/opt/kaspersky/klnagent_srv/1093/.working/share_srv"`
  - `DatabaseInfo`: `GetDBSize` = `221877951` bytes, `GetDBDataSize` = `180273152` bytes, `GetDBEventsCount` = `2230`, `IsCloudSQL(0..2)` = `false`, `IsLinuxSQL` = `false`
  - `AdfsSso`: read-only calls rejected with `KLSTD 1193/0` (`Operation is not permitted`) in standalone Linux IAM mode
  - `EntraIdSso`: `GetEntraIdEnabled` = `true`, `GetScanningEnabledFlag` = `false`, `GetJwks` = `null`, unconfigured empty settings
  - `Gcm`: `CheckIfGcmServerSettingsPresent` = `false`, `CheckIfGcmServerSettingsShouldBeSet` = `false`, `GetGcmPropagation2VS` = `true`
  - `IWebSrvRemoteSettings.GetRemoteWebServerHosts` = `[]`; `IWebSrvSettings.GetCertificateInfo` = `{}`; `GetCustomPkgHttpFqdn` = `""`
  - `KsnInternal`: `KSNPROXY_ENABLE` = `true`, `TCP=13111`, `UDP=15111`, `HTTPS=17111`, `CheckKsnConnection` = `true`, `GetNKsnEulas` = `[]`, `NeedToSendStatistics` = `false`
  - `MigrationData.AcquireKnownProducts`: `2` products (`1093` Administration Server, `1103` Network Agent)
  - `ModulesIntegrityCheck.GetIntegrityCheckInfo` = `{"IsInvoked": false}`
  - `OAuth2`: all 6 list methods returned `null`
  - `ServerTransportSettings`: `GetNumberOfManagedDevicesKSM` = `0`, `GetNumberOfManagedDevicesAgentless` = `0`
  - `FileCategorizer2`: `GetCategoriesModificationCounter` = `1`, `GetSyncId` = `11`, `GetRefPolicies(1)` = `{"pPolicies":{"RefPolicies":[]}}`
  - `MdmCertCtrlApi`: `CheckPkiEnabled` = `false`, `CheckMailNotificationSettings(true)` = `false`, `GetPkiTemplates` = `null`, `GetIssuanceSettings` = `3` entries (`CI_nCertType` `1`, `2`, `3`)
  - `UserDevicesApi`: `GetDevices` = `null`, `GetCommandsLibrary` = `30` commands, `GetSafeBrowserAutoinstallFlag` = `false`, `SspLoginAllowed` = `{}`, `GetNotAcceptedEulaIds` = `null`
- Method signatures and mutating payloads not invoked live are **doc-sourced** from the KSC 17 Open API reference (`https://support.kaspersky.com/help/KSC/17/KSCAPI/`).

## `Limits.IsMethodPresent` table (all 208 listed methods)

Calling `POST /api/v1.0/Limits.IsMethodPresent` with `{"strInstance": "", "strClass": "<Class>", "strMethod": "DoesNotExistProbe"}` returned `{"PxgRetVal": false}` for all **22** classes, and calling `/api/v1.0/<Class>.DoesNotExistProbe` directly returned HTTP 200 with `KLSTD 1194/0` for all **22** classes. Of the 208 listed methods, **206** returned `true` and **2** (`IOsMdmCertOpenApi.*`) returned `false`.

| # | Class | Method | Scope | `IsMethodPresent` | Control | Policy | Probe status |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 1 | `AdfsSso` | `GetSettings` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1193/0` not permitted) |
| 2 | `AdfsSso` | `GetJwks` | exposed | `true` | `false` | safe, allowNull | Read-only probe (`KLSTD 1193/0` not permitted) |
| 3 | `AdfsSso` | `SetSettings` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 4 | `AdfsSso` | `SetAdfsEnabled` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 5 | `AdfsSso` | `GetAdfsEnabled` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1193/0` not permitted) |
| 6 | `AdfsSso` | `CreateNonceAndStateForUserSession` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 7 | `AdmServerSettings` | `GetSharedFolder` | exposed | `true` | `false` | safe | Live read-only OK (path) |
| 8 | `AdmServerSettings` | `ChangeSharedFolder` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 9 | `CertPoolCtrl` | `GetCertificateInfo` | exposed | `true` | `false` | safe | Live read-only OK (`nFunction=1,2` -> `{}`) |
| 10 | `CertPoolCtrl` | `SetCertificate` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 11 | `CertPoolCtrl2` | `GetCertificateInfoDetails` | exposed | `true` | `false` | safe | Live read-only OK (`nFunction=1..3` -> `{}`) |
| 12 | `DatabaseInfo` | `GetDBSize` | exposed | `true` | `false` | safe | Live read-only OK (int64 bytes) |
| 13 | `DatabaseInfo` | `GetDBDataSize` | exposed | `true` | `false` | safe | Live read-only OK (int64 bytes) |
| 14 | `DatabaseInfo` | `GetDBEventsCount` | exposed | `true` | `false` | safe | Live read-only OK (int64 count) |
| 15 | `DatabaseInfo` | `CheckBackupPath` | exposed | `true` | `false` | safe, ackOnly | Live read-only OK (`/tmp` -> `{}`) |
| 16 | `DatabaseInfo` | `CheckBackupPath2` | exposed | `true` | `false` | safe, ackOnly | Live read-only OK (`/tmp` -> `{}`; `C:\tmp` -> `KLSTD 1186`) |
| 17 | `DatabaseInfo` | `CheckBackupCloudPath` | exposed | `true` | `false` | safe, ackOnly | Read-only probe (`KLSTD 1192` on empty creds) |
| 18 | `DatabaseInfo` | `CheckBackupCloudPath2` | exposed | `true` | `false` | safe, ackOnly | Read-only probe (`KLSTD 1192` on empty args) |
| 19 | `DatabaseInfo` | `IsCloudSQL` | exposed | `true` | `false` | safe | Live read-only OK (`nCloudType=0..2` -> `false`) |
| 20 | `DatabaseInfo` | `IsLinuxSQL` | exposed | `true` | `false` | safe | Live read-only OK (`false`) |
| 21 | `EntraIdSso` | `GetSettings` | exposed | `true` | `false` | safe | Live read-only OK (`bExtenedSettings=false,true`) |
| 22 | `EntraIdSso` | `GetJwks` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 23 | `EntraIdSso` | `SetSettings` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 24 | `EntraIdSso` | `SetEntraIdEnabled` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 25 | `EntraIdSso` | `GetEntraIdEnabled` | exposed | `true` | `false` | safe | Live read-only OK (`true`) |
| 26 | `EntraIdSso` | `CreateNonceAndStateForUserSession` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 27 | `EntraIdSso` | `ValidateSettings` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 28 | `EntraIdSso` | `StartScanAsync` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 29 | `EntraIdSso` | `SetScanningSchedule` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 30 | `EntraIdSso` | `GetScanningSchedule` | exposed | `true` | `false` | safe | Live read-only OK (schedule params) |
| 31 | `EntraIdSso` | `SetScanningEnabledFlag` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 32 | `EntraIdSso` | `GetScanningEnabledFlag` | exposed | `true` | `false` | safe | Live read-only OK (`false`) |
| 33 | `Gcm` | `GetGcmServerSettings` | exposed | `true` | `false` | safe, rawDecode | Live read-only OK (`rawDecode` + `wstrApiKey`) |
| 34 | `Gcm` | `GetGcmServerSettingsEx` | exposed | `true` | `false` | safe, rawDecode | Live read-only OK (`rawDecode`) |
| 35 | `Gcm` | `UpdateGcmServerSettings` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 36 | `Gcm` | `UpdateGcmServerSettingsEx` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 37 | `Gcm` | `DeleteGcmServerSettings` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 38 | `Gcm` | `GetGcmPropagation2VS` | exposed | `true` | `false` | safe, rawDecode | Live read-only OK (`rawDecode`) |
| 39 | `Gcm` | `SetGcmPropagation2VS` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 40 | `Gcm` | `CheckIfGcmServerSettingsPresent` | exposed | `true` | `false` | safe | Live read-only OK (`false`) |
| 41 | `Gcm` | `CheckIfGcmServerSettingsShouldBeSet` | exposed | `true` | `false` | safe | Live read-only OK (`false`) |
| 42 | `IWebSrvRemoteSettings` | `GetCertificateInfo` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1184` unknown host) |
| 43 | `IWebSrvRemoteSettings` | `SetCustomCertificate` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 44 | `IWebSrvRemoteSettings` | `GetCustomPkgHttpFqdn` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1184` unknown host) |
| 45 | `IWebSrvRemoteSettings` | `SetCustomPkgHttpFqdn` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 46 | `IWebSrvRemoteSettings` | `GetRemoteWebServerHosts` | exposed | `true` | `false` | safe | Live read-only OK (`[]`) |
| 47 | `IWebSrvRemoteSettings` | `IsHostWebServer` | exposed | `true` | `false` | safe | Live read-only OK (`false`) |
| 48 | `IWebSrvRemoteSettings` | `SetRemoteWebServerHosts` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 49 | `IWebSrvRemoteSettings` | `SetWebSrvRemoteSettings` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 50 | `IWebSrvRemoteSettings` | `GetWebSrvRemoteSettings` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1184` unknown host) |
| 51 | `IWebSrvSettings` | `GetCertificateInfo` | exposed | `true` | `false` | safe | Live read-only OK (`{}`) |
| 52 | `IWebSrvSettings` | `SetCustomCertificate` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 53 | `IWebSrvSettings` | `GetCustomPkgHttpFqdn` | exposed | `true` | `false` | safe | Live read-only OK (`""`) |
| 54 | `IWebSrvSettings` | `SetCustomPkgHttpFqdn` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 55 | `KeyService2` | `ExportDpeKeys` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 56 | `KeyService2` | `ImportDpeKeys` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 57 | `KsnInternal` | `VerifyNKsnSettings` | exposed | `true` | `false` | safe, rawDecode | Read-only probe (`rawDecode`, `pSettings` base64) |
| 58 | `KsnInternal` | `GetNKsnEula` | exposed | `true` | `false` | safe, rawDecode | Read-only probe (`KLSTD 1186` for `en`) |
| 59 | `KsnInternal` | `GetNKsnEulas` | exposed | `true` | `false` | safe, rawDecode | Live read-only OK (`rawDecode`, `[]`) |
| 60 | `KsnInternal` | `CheckKsnConnection` | exposed | `true` | `false` | safe | Live read-only OK (`true`) |
| 61 | `KsnInternal` | `GetSettings` | exposed | `true` | `false` | safe, rawDecode | Live read-only OK (`rawDecode`, 8 keys) |
| 62 | `KsnInternal` | `SendKsnStatistics` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 63 | `KsnInternal` | `NeedToSendStatistics` | exposed | `true` | `false` | safe | Live read-only OK (`false`) |
| 64 | `KsnInternal` | `VerifyKpsnConfigLoc` | exposed | `true` | `false` | safe, rawDecode | Read-only probe (`KLSTD 1187` doc/live mismatch) |
| 65 | `MigrationData` | `Export` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 66 | `MigrationData` | `CancelExport` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 67 | `MigrationData` | `InitFileUpload` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 68 | `MigrationData` | `Import` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 69 | `MigrationData` | `AcquireKnownProducts` | exposed | `true` | `false` | safe | Live read-only OK (2 products) |
| 70 | `ModulesIntegrityCheck` | `GetIntegrityCheckInfo` | exposed | `true` | `false` | safe | Live read-only OK (`{"IsInvoked":false}`) |
| 71 | `OAuth2` | `GetClients` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 72 | `OAuth2` | `UpdateClients` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 73 | `OAuth2` | `DeleteClients` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 74 | `OAuth2` | `GetNewClients` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 75 | `OAuth2` | `ApproveNewClients` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 76 | `OAuth2` | `DeclineNewClients` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 77 | `OAuth2` | `GetClientsToRegistration` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 78 | `OAuth2` | `ConfirmClientsRegistration` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 79 | `OAuth2` | `DeclineClientsRegistration` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 80 | `OAuth2` | `GetResServers` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 81 | `OAuth2` | `UpdateResServers` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 82 | `OAuth2` | `DeleteResServers` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 83 | `OAuth2` | `GetNewResServers` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 84 | `OAuth2` | `ApproveNewResServers` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 85 | `OAuth2` | `DeclineNewResServers` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 86 | `OAuth2` | `GetResServersToRegistration` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 87 | `OAuth2` | `ConfirmResServersRegistration` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 88 | `OAuth2` | `DeclineResServersRegistration` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 89 | `RetrFiles` | `GetInfo` | exposed | `true` | `false` | safe | Live read-only OK (`[null]`) |
| 90 | `RetrFiles` | `GetInfoAsync` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 91 | `RetrFiles` | `GetInfoAsync2` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 92 | `RetrFiles` | `AddConsoleRetrRequest` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 93 | `ServerTransportSettings` | `IsFeatureActive` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` `wstrCertType`) |
| 94 | `ServerTransportSettings` | `IsFeatureActiveEx` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` `wstrCertType`) |
| 95 | `ServerTransportSettings` | `SetFeatureActive` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 96 | `ServerTransportSettings` | `SetFeatureActiveEx` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 97 | `ServerTransportSettings` | `SetFeatureSettings` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 98 | `ServerTransportSettings` | `SetFeatureSettingsEx` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 99 | `ServerTransportSettings` | `GetFeatureSettings` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` `wstrCertType`) |
| 100 | `ServerTransportSettings` | `GetFeatureSettingsEx` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` `wstrCertType`) |
| 101 | `ServerTransportSettings` | `GetCustomSrvCertificateInfo` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` `wstrCertType`) |
| 102 | `ServerTransportSettings` | `GetCustomSrvCertificateInfoEx` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` `wstrCertType`) |
| 103 | `ServerTransportSettings` | `SetCustomSrvCertificate` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 104 | `ServerTransportSettings` | `SetCustomSrvCertificateEx` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 105 | `ServerTransportSettings` | `CheckDefaultCertificateExists` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` `wstrCertType`) |
| 106 | `ServerTransportSettings` | `SetOrCreateDefaultCertificate` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 107 | `ServerTransportSettings` | `GetDefaultConnectionSettings` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` `wstrCertType`) |
| 108 | `ServerTransportSettings` | `GetCurrentConnectionSettings` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` `wstrCertType`) |
| 109 | `ServerTransportSettings` | `GetCurrentConnectionSettingsEx` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` `wstrCertType`) |
| 110 | `ServerTransportSettings` | `ResetDefaultReserveCertificate` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 111 | `ServerTransportSettings` | `ResetCstmReserveCertificate` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 112 | `ServerTransportSettings` | `ResetCstmReserveCertificateEx` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 113 | `ServerTransportSettings` | `GetNumberOfManagedDevicesKSM` | exposed | `true` | `false` | safe | Live read-only OK (`0`) |
| 114 | `ServerTransportSettings` | `GetNumberOfManagedDevicesAgentless` | exposed | `true` | `false` | safe | Live read-only OK (`0`) |
| 115 | `AdSecManager` | `ApproveDetect` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 116 | `AdSecManager` | `DisproveDetect` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 117 | `AppCtrlApi` | `GetExeFileInfo` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1198` assertion) |
| 118 | `FileCategorizer2` | `CreateCategory` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 119 | `FileCategorizer2` | `GetCategory` | exposed | `true` | `false` | safe, rawDecode | Read-only probe (`KLSTD 1186`) |
| 120 | `FileCategorizer2` | `GetCategoryByUUID` | exposed | `true` | `false` | safe, rawDecode | Read-only probe (`KLSTD 1186`, raw base64) |
| 121 | `FileCategorizer2` | `UpdateCategory` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 122 | `FileCategorizer2` | `DeleteCategory` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 123 | `FileCategorizer2` | `ForceCategoryUpdate` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 124 | `FileCategorizer2` | `DoStaticAnalysisAsync` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 125 | `FileCategorizer2` | `DoStaticAnalysisAsync2` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 126 | `FileCategorizer2` | `DoTestStaticAnalysisAsync` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 127 | `FileCategorizer2` | `DoTestStaticAnalysisAsync2` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 128 | `FileCategorizer2` | `FinishStaticAnalysis` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 129 | `FileCategorizer2` | `GetSerializedCategoryBody` | exposed | `true` | `false` | safe, rawDecode | Read-only probe (`KLSTD 1186`) |
| 130 | `FileCategorizer2` | `GetSerializedCategoryBody2` | exposed | `true` | `false` | safe, rawDecode | Read-only probe (`KLSTD 1186`) |
| 131 | `FileCategorizer2` | `GetCategoriesModificationCounter` | exposed | `true` | `false` | safe | Live read-only OK (`1`) |
| 132 | `FileCategorizer2` | `GetSyncId` | exposed | `true` | `false` | safe | Live read-only OK (`11`) |
| 133 | `FileCategorizer2` | `GetRefPolicies` | exposed | `true` | `false` | safe, rawDecode | Live read-only OK (`rawDecode`, `RefPolicies:[]`) |
| 134 | `FileCategorizer2` | `InitFileUpload` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 135 | `FileCategorizer2` | `CancelFileUpload` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 136 | `FileCategorizer2` | `GetFileMetadata` | exposed | `true` | `false` | unsafe, rawDecode | Read-only param probe (`KLSTD 1187` `ulFlag`; async job) |
| 137 | `FileCategorizer2` | `GetFilesMetadata` | exposed | `true` | `false` | unsafe, rawDecode | Read-only param probe (`KLSTD 1187` `ulFlag`; async job) |
| 138 | `FileCategorizer2` | `GetFilesMetadataFromMSI` | exposed | `true` | `false` | unsafe, rawDecode | Read-only param probe (`KLSTD 1187` `ulFlag`; async job) |
| 139 | `FileCategorizer2` | `CancelFileMetadataOperations` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 140 | `FileCategorizer2` | `AddExpressions` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 141 | `FileCategorizer2` | `UpdateExpressions` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 142 | `FileCategorizer2` | `DeleteExpression` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 143 | `IOsMdmCertOpenApi` | `CanInstallCertificate` | exposed | `false` | `false` | safe | Direct probe `KLSTD 1194/0` (instance `''`) |
| 144 | `IOsMdmCertOpenApi` | `GenerateReserveServerCertificate` | exposed | `false` | `false` | unsafe | Presence only (mutating/side effect) |
| 145 | `MdmCertCtrlApi` | `SetCertificateAsync2` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 146 | `MdmCertCtrlApi` | `CancelSetCertificate2` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 147 | `MdmCertCtrlApi` | `GeneratePackageAsync2` | exposed | `true` | `false` | unsafe, rawDecode | Presence only (mutating/side effect) |
| 148 | `MdmCertCtrlApi` | `CancelGeneratePackage2` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 149 | `MdmCertCtrlApi` | `RenewCertificate` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 150 | `MdmCertCtrlApi` | `SetCertificateTag` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 151 | `MdmCertCtrlApi` | `GetRestoreData` | exposed | `true` | `false` | safe, rawDecode | Read-only probe (`KLSTD 1184`) |
| 152 | `MdmCertCtrlApi` | `DeleteCertificates` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 153 | `MdmCertCtrlApi` | `GetCertificatePublic` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1187` id=0) |
| 154 | `MdmCertCtrlApi` | `CheckPkiEnabled` | exposed | `true` | `false` | safe | Live read-only OK (`false`) |
| 155 | `MdmCertCtrlApi` | `CheckPkiAccount` | exposed | `true` | `false` | safe | Live read-only OK (`1`) |
| 156 | `MdmCertCtrlApi` | `GetPkiTemplates` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 157 | `MdmCertCtrlApi` | `GetPkiTemplatesByEKU` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 158 | `MdmCertCtrlApi` | `UpdateIssuanceSettings` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 159 | `MdmCertCtrlApi` | `GetIssuanceSettings` | exposed | `true` | `false` | safe | Live read-only OK (3 items) |
| 160 | `MdmCertCtrlApi` | `GetIssuanceSettingsByType` | exposed | `true` | `false` | safe | Live read-only OK (`nCertType=1,2,3`) |
| 161 | `MdmCertCtrlApi` | `GetPackagesByPackageProduct` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 162 | `MdmCertCtrlApi` | `CheckMailNotificationSettings` | exposed | `true` | `false` | safe | Live read-only OK (`false`) |
| 163 | `MdmCertCtrlApi` | `GetPkiAgentSettings` | exposed | `true` | `false` | safe | Live read-only OK (4 keys) |
| 164 | `MdmCertCtrlApi` | `SetPkiAgentSettings` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 165 | `UserDevicesApi` | `UpdateDevice` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 166 | `UserDevicesApi` | `GetDevice` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 167 | `UserDevicesApi` | `GetDevices` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 168 | `UserDevicesApi` | `GetLatestDeviceActivityDate` | exposed | `true` | `false` | safe | Live read-only OK (epoch) |
| 169 | `UserDevicesApi` | `DeleteDevice` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 170 | `UserDevicesApi` | `GlueDevices` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 171 | `UserDevicesApi` | `CreateEnrollmentPackage` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 172 | `UserDevicesApi` | `GetEnrollmentPackages` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 173 | `UserDevicesApi` | `GetEnrollmentPackagesEx` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 174 | `UserDevicesApi` | `GetEnrollmentPackage` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 175 | `UserDevicesApi` | `GetEnrollmentPackageEx` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 176 | `UserDevicesApi` | `DeleteEnrollmentPackage` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 177 | `UserDevicesApi` | `GetEnrollmentPackageFileInfo` | exposed | `true` | `false` | safe | Live read-only OK (`status=4`) |
| 178 | `UserDevicesApi` | `GetEnrollmentPackageFileData` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 179 | `UserDevicesApi` | `PostCommand` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 180 | `UserDevicesApi` | `PostCommand2` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 181 | `UserDevicesApi` | `RecallCommand` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 182 | `UserDevicesApi` | `GetCommands` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 183 | `UserDevicesApi` | `GetCommandsAll` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 184 | `UserDevicesApi` | `DeleteCommand` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 185 | `UserDevicesApi` | `GetCommandsLibrary` | exposed | `true` | `false` | safe | Live read-only OK (30 items) |
| 186 | `UserDevicesApi` | `GetDecipheredCommandList` | exposed | `true` | `false` | safe | Live read-only OK (`[]`) |
| 187 | `UserDevicesApi` | `GenerateQRCode` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 188 | `UserDevicesApi` | `GetJournalRecords` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 189 | `UserDevicesApi` | `GetSyncInfo` | exposed | `true` | `false` | safe | Live read-only OK (`{}`) |
| 190 | `UserDevicesApi` | `GetMobileAgentSettingStorageData` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 191 | `UserDevicesApi` | `GetMultitenancyServersInfo` | excluded (D8) | `true` | `false` | - | Excluded multitenancy (presence only) |
| 192 | `UserDevicesApi` | `GetMultitenancyServerSettings` | excluded (D8) | `true` | `false` | - | Excluded multitenancy (presence only) |
| 193 | `UserDevicesApi` | `SetMultitenancyServerSettings` | excluded (D8) | `true` | `false` | - | Excluded multitenancy (presence only) |
| 194 | `UserDevicesApi` | `CreateEnrollmentPackage2` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 195 | `UserDevicesApi` | `CreateEnrollmentPackage2Ex` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 196 | `UserDevicesApi` | `CreateEnrollmentPackages` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 197 | `UserDevicesApi` | `CreateEnrollmentPackagesMulti` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 198 | `UserDevicesApi` | `GetDevicesExtraData` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 199 | `UserDevicesApi` | `GetSafeBrowserAutoinstallFlag` | exposed | `true` | `false` | safe | Live read-only OK (`false`) |
| 200 | `UserDevicesApi` | `SetSafeBrowserAutoinstallFlag` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 201 | `UserDevicesApi` | `SspLoginAllowed` | exposed | `true` | `false` | safe, ackOnly | Live read-only OK (`{}`) |
| 202 | `UserDevicesApi` | `GenerateQRCodeMulti` | exposed | `true` | `false` | unsafe | Presence only (mutating/side effect) |
| 203 | `UserDevicesApi` | `GetJournalRecords2` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 204 | `UserDevicesApi` | `GetJournalCommandResult` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 205 | `UserDevicesApi` | `SaveEulaAndAccept` | exposed | `true` | `false` | unsafe, ackOnly | Presence only (mutating/side effect) |
| 206 | `UserDevicesApi` | `IsEulaAccepted` | exposed | `true` | `false` | safe | Live read-only OK (`false`, raw base64) |
| 207 | `UserDevicesApi` | `GetNotAcceptedEulaIds` | exposed | `true` | `false` | safe, allowNull | Live read-only OK (`null`) |
| 208 | `UserDevicesApi` | `GetHostsUmdmInfo` | exposed | `true` | `false` | safe | Read-only probe (`KLSTD 1184`) |

## `KLSTD 1194` and observed error codes (all HTTP 200)

| Module / Code / Subcode | Method(s) | Trigger / Meaning |
| --- | --- | --- |
| `KLSTD 1194/0` | All 22 `*.DoesNotExistProbe` controls | Unknown method control baseline (`Call ... does not exist`) |
| `KLSTD 1194/0` | `IOsMdmCertOpenApi.CanInstallCertificate` | **Live unimplemented / unregistered instance:** `Call IOsMdmCertOpenApi.CanInstallCertificate for the instance '' (listener '') does not exist (any more?)`. Both methods in `IOsMdmCertOpenApi` also report `IsMethodPresent: false`. |
| `KLSTD 1193/0` | `AdfsSso.GetSettings`, `GetJwks`, `GetAdfsEnabled` | `Operation is not permitted` in standalone Linux IAM mode (unlike `EntraIdSso`). |
| `KLSTD 1184/0` | `IWebSrvRemoteSettings.GetCertificateInfo`, `GetCustomPkgHttpFqdn`, `GetWebSrvRemoteSettings`; `MdmCertCtrlApi.GetRestoreData`; `UserDevicesApi.GetHostsUmdmInfo` | `Access denied` when queried with unknown/non-existent host IDs or device hostnames in an empty lab. |
| `KLSTD 1186/0` | `DatabaseInfo.CheckBackupPath2` (`C:\tmp`); `KsnInternal.GetNKsnEula` (`en`); `FileCategorizer2.GetCategory`, `GetCategoryByUUID`, `GetSerializedCategoryBody`, `GetSerializedCategoryBody2` | `Object not found` (or missing write permission on path for `CheckBackupPath2`). |
| `KLSTD 1187/0` | `CertPoolCtrl.GetCertificateInfo` (`nFunction=0,99`); `ServerTransportSettings.*` (`wstrCertType`); `KsnInternal.VerifyNKsnSettings` / `VerifyKpsnConfigLoc` (`pSettings`); `UserDevicesApi.IsEulaAccepted` (non-16-byte string); missing required params | `Bad parameter "<name>"`. Reveals exact live parameter names on `ServerTransportSettings` and `KsnInternal`. |
| `KLSTD 1192/0` | `DatabaseInfo.CheckBackupPath*`, `CheckBackupCloudPath*` (empty/invalid args); `KsnInternal.VerifyNKsnSettings` (wrapped `params`); `FileCategorizer2.GetCategoryByUUID` (wrapped `params`); `UserDevicesApi.IsEulaAccepted` (wrapped `params`) | `Data is corrupted or has an unknown format` / `Impossible convert value '<name>' with type 'params' to 'string'`. |
| `KLSTD 1198/0` | `AppCtrlApi.GetExeFileInfo` | Server-side assertion: `Assertion "lCount > 0" failed` (when host omitted) and `Assertion "lHost > 0" failed` (when unknown host GUID passed). |

## Critical caveats and live-vs-doc discrepancies

1. **`IOsMdmCertOpenApi` is absent on KSC Linux 17.0.0.3992.** Both `CanInstallCertificate` and `GenerateReserveServerCertificate` report `Limits.IsMethodPresent: false`, and direct call to `CanInstallCertificate` returns `KLSTD 1194/0` for instance `''`. Policies keep both methods registered in `serverMethodPolicies()` as documented server-specialist surface, with callers expected to handle `KLSTD 1194` cleanly.
2. **`ServerTransportSettings` parameter name and enum mismatch.** The KSC 17 Open API docs name the parameter `szwCertType` with values `"CERT_TYPE_MOBILE"`, `"CERT_TYPE_WEBSRV"`, and `"CERT_TYPE_EMBEDDED"`. Live KSC Linux 17.0.0.3992 requires parameter name **`wstrCertType`**, and rejects all three documented string values (plus lowercase/stripped variants) with `KLSTD 1187/0: Bad parameter "wstrCertType"`. Also note Kaspersky's own doc typo `TRSP_SETTIGNS_*` (transposed `G`/`N`) in `GetCurrentConnectionSettingsEx` request params.
3. **`KsnInternal.VerifyKpsnConfigLoc` parameter name mismatch.** Docs specify `pKpsnConfigPkcs7`, whereas live KSC Linux 17.0.0.3992 validates **`pSettings`**. Request builders use `pSettings`.
4. **Raw base64 strings for `binary` inputs.** Passing `{"type": "binary", "value": "..."}` fails with `KLSTD 1192: Impossible convert value '...' with type 'params' to 'string'` on `FileCategorizer2.GetCategoryByUUID` (`pCategoryUUID`), `KsnInternal.VerifyNKsnSettings` (`pSettings`), and `UserDevicesApi.IsEulaAccepted` (`binEulaUID`). Raw base64 strings succeed (`GetCategoryByUUID` reaches `KLSTD 1186`; `VerifyNKsnSettings` returns `{"ppResult":null,"PxgRetVal":false}`; `IsEulaAccepted` returns `{"PxgRetVal":false}`).
5. **Preserved vendor typos on the wire.** `AdfsSso.GetSettings` and `EntraIdSso.GetSettings` require parameter **`bExtenedSettings`** (missing `d`). Do not "fix" it.
6. **`DatabaseInfo.CheckBackupPath2` checks `szwWinPath` even on Linux.** Sending `szwWinPath: "C:\\tmp", szwLinuxPath: "/tmp"` fails with `KLSTD 1186` referencing `'C:\tmp'`. Sending `/tmp` for both returns `{}`.
7. **`AdfsSso` blocked in standalone Linux IAM mode.** All three read-only calls return `KLSTD 1193/0` (`Operation is not permitted`).
8. **Raw top-level out-parameters (`rawDecode: true`).** Several read methods return values outside `PxgRetVal` (such as `Gcm.GetGcmServerSettings` returning `wstrSenderId`/`wstrApiKey`/`PxgRetVal`, `Gcm.GetGcmPropagation2VS` returning `bPropagate2VS`, `KsnInternal.GetSettings` returning `pSettings`, `KsnInternal.GetNKsnEulas` returning `pNKsnEulas`, `FileCategorizer2.GetRefPolicies` returning `pPolicies`).
9. **Nullable `PxgRetVal` (`allowNull: true`).** All 6 `OAuth2` reads, `EntraIdSso.GetJwks`, `MdmCertCtrlApi.GetPkiTemplates*`/`GetPackagesByPackageProduct`, and 16 `UserDevicesApi` reads return `{"PxgRetVal": null}` when empty/absent.
10. **Return-type quirks.** `MdmCertCtrlApi.CheckPkiAccount` returns integer status (`1` for invalid account), not boolean. `UserDevicesApi.GetEnrollmentPackageFileInfo` returns `{"KLMDM_ENR_PKG_FILE_STATUS": 4}` for missing packages. `UserDevicesApi.SspLoginAllowed` returns `{}` (ackOnly).
11. **Deprecated methods kept for coverage completeness.** `UserDevicesApi` marks `UpdateDevice`, `GetDevice`, `GetDevices`, `GetLatestDeviceActivityDate`, `GlueDevices`, `GetSafeBrowserAutoinstallFlag`, `SetSafeBrowserAutoinstallFlag`, and `SspLoginAllowed` as `!DEPRECATED!` in KSC 17 docs, but all return `IsMethodPresent: true` live.
12. **Secret/credential redaction requirements.** All Go structs holding `client_secret`, `wstrApiKey`, `wstrNonce`, `wstrState`, `pEncryptedData`, `pEncryptedKeysData`, `pCertData`, `pRestoreData`, `pAccountPwd`, `pSecretChunk`, `szwStorageKey`, `pStorageKey`, `pJwks`, `pKpsnConfigPkcs7`/`pSettings`, QR code binaries, and `pCertificate` carry `json:"-"` tags and custom `String()`/`GoString()` redaction.

## Verified wire shapes (sanitized)

### `AdmServerSettings.GetSharedFolder`
```json
{"PxgRetVal": "/var/opt/kaspersky/klnagent_srv/1093/.working/share_srv"}
```

### `DatabaseInfo`
```json
// GetDBSize:        {"PxgRetVal": 221877951}
// GetDBDataSize:    {"PxgRetVal": 180273152}
// GetDBEventsCount: {"PxgRetVal": 2230}
// IsCloudSQL(0):    {"PxgRetVal": false}
// IsLinuxSQL():     {"PxgRetVal": false}
// CheckBackupPath({"szwPath":"/tmp"}): {}
// CheckBackupPath2({"szwWinPath":"/tmp","szwLinuxPath":"/tmp"}): {}
```

### `EntraIdSso.GetSettings({"bExtenedSettings": true})`
```json
{
  "PxgRetVal": {
    "callback_url": "",
    "client_id": "",
    "client_secret": {"type": "binary", "value": "<REDACTED>"},
    "extended": {
      "type": "params",
      "value": {
        "access_token_issuer": "",
        "auth_endpoint": "",
        "end_session_endpoint": "",
        "issuer_url": "",
        "jwks_uri": "",
        "token_endpoint": "",
        "user_info_endpoint": ""
      }
    },
    "tenant_id": ""
  }
}
```

### `EntraIdSso.GetScanningSchedule`
```json
{"PxgRetVal":{"TASKSCH_ED_HOURS":3,"TASKSCH_ED_MINS":0,"TASKSCH_ED_SECS":0,"TASKSCH_FIRST_EXECUTION_TIME":{"type":"datetime","value":"2026-12-18T07:39:28Z"},"TASKSCH_FIRST_EXECUTION_TIME_SEC":0,"TASKSCH_LIFETIME":{"type":"datetime","value":""},"TASKSCH_MS_PERIOD":1,"TASKSCH_RUN_MISSED_FLAG":true,"TASKSCH_TYPE":2,"TASK_CLASS_ID":0,"TASK_DEL_AFTER_RUN_FLAG":false,"TASK_INFO_PARAMS":{"type":"params","value":{}},"TASK_LAST_EXEC_TIME":{"type":"datetime","value":"1970-01-01T00:00:00Z"},"TASK_LAST_EXEC_TIME_SEC":0,"TASK_MAX_EXEC_TIME":0,"TASK_PREP_START":0,"TASK_PRIORITY":1,"TASK_START_DELTA":0}}
```

### `Gcm`
```json
// GetGcmServerSettings:              {"wstrSenderId":"","wstrApiKey":"<REDACTED>","PxgRetVal":false}
// GetGcmServerSettingsEx:            {"pSettings":{"wstrSenderId":""},"PxgRetVal":false}
// GetGcmPropagation2VS:              {"bPropagate2VS":true}
// CheckIfGcmServerSettingsPresent:   {"PxgRetVal":false}
// CheckIfGcmServerSettingsShouldBeSet: {"PxgRetVal":false}
```

### `KsnInternal.GetSettings` / `GetNKsnEulas` / `VerifyNKsnSettings`
```json
{"pSettings":{"KSNPROXY_ENABLE":true,"KSNPROXY_ENABLE_HTTPS":false,"KSNPROXY_ENABLE_PATCH_MAN_STAT":false,"KSNPROXY_HTTPS_PORT":17111,"KSNPROXY_TCP_PORT":13111,"KSNPROXY_UDP_PORT":15111,"KSNPROXY_USE_DIRECT_CONN_KPSN":false,"KSNPROXY_USE_MASTER_KSNPROXY_AS_KSN":false}}
// GetNKsnEulas:       {"pNKsnEulas": []}
// VerifyNKsnSettings: {"ppResult": null, "PxgRetVal": false}
```

### `MigrationData.AcquireKnownProducts` & `ModulesIntegrityCheck.GetIntegrityCheckInfo`
```json
{"PxgRetVal":[{"type":"params","value":{"KLMIGR_PRODUCT_INFO_DN":"Kaspersky Security Center Administration Server","KLMIGR_PRODUCT_INFO_NAME":"1093","KLMIGR_PRODUCT_INFO_VERSION":"1.0.0.0"}},{"type":"params","value":{"KLMIGR_PRODUCT_INFO_DN":"Kaspersky Network Agent","KLMIGR_PRODUCT_INFO_NAME":"1103","KLMIGR_PRODUCT_INFO_VERSION":"1.0.0.0"}}]}
// ModulesIntegrityCheck: {"PxgRetVal":{"IsInvoked":false}}
```

### `FileCategorizer2`
```json
// GetCategoriesModificationCounter: {"PxgRetVal": 1}
// GetSyncId:                        {"PxgRetVal": 11}
// GetRefPolicies({"nCatId":1}):     {"pPolicies":{"RefPolicies":[]}}
```

### `MdmCertCtrlApi.GetIssuanceSettings` & `GetPkiAgentSettings`
```json
{"PxgRetVal":[{"type":"params","value":{"CI_bAutoIssuanceDisabled":false,"CI_bAutoIssuanceIos":false,"CI_bAutoIssuanceKes":false,"CI_bAutoIssuanceOwnCA":true,"CI_bAutorenewalEnabled":true,"CI_bEncryptionEnabled":false,"CI_bFeatureActive":true,"CI_nCertType":1,"CI_nEncryptionPwdLength":8,"CI_nExpiryPeriod":365,"CI_nRenewalPeriodSec":2592000,"CI_wstrAutoIssuanceIosTag":"","CI_wstrAutoIssuanceKesTag":"","CI_wstrPkiCertTemplateName":""}}]}
// GetPkiAgentSettings: {"PxgRetVal":{"Enabled":false,"HostName":"","PkiUserLogonName":"","TemplateName":""}}
```

### `UserDevicesApi.GetCommandsLibrary` & `GetEnrollmentPackageFileInfo`
```json
// Sample of 30 entries:
{"PxgRetVal":[{"type":"params","value":{"KLMDM_CMD_DEF_DISPLAY_NAME":"Play a sound on the mobile device","KLMDM_CMD_FLAG":{"type":"long","value":64},"KLMDM_CMD_TYPE":"Alarm"}},{"type":"params","value":{"KLMDM_CMD_DEF_DISPLAY_NAME":"Lock device","KLMDM_CMD_FLAG":{"type":"long","value":1},"KLMDM_CMD_TYPE":"Block"}}]}
// GetEnrollmentPackageFileInfo({"c_wstrPackageId":"0"}): {"PxgRetVal":{"KLMDM_ENR_PKG_FILE_STATUS":4}}
// GetSyncInfo({"pFields":["KLMDM_SYNC_ID"]}):             {"PxgRetVal":{}}
// SspLoginAllowed({}):                                    {}
```

## Exact `registry.go` allowlist summary (`serverMethodPolicies()`)

Total registered in `serverMethodPolicies()`: **205** exposed methods (**104** replay-safe reads, **101** replay-unsafe mutations/async/uploads/stateful actions). Excluded per D8 (**3** multitenancy methods in `UserDevicesApi`): `GetMultitenancyServersInfo`, `GetMultitenancyServerSettings`, `SetMultitenancyServerSettings`.

- **Replay-safe, `PxgRetVal` (59):** `AdfsSso.GetAdfsEnabled`, `AdfsSso.GetSettings`, `AdmServerSettings.GetSharedFolder`, `AppCtrlApi.GetExeFileInfo`, `CertPoolCtrl.GetCertificateInfo`, `CertPoolCtrl2.GetCertificateInfoDetails`, `DatabaseInfo.GetDBDataSize`, `DatabaseInfo.GetDBEventsCount`, `DatabaseInfo.GetDBSize`, `DatabaseInfo.IsCloudSQL`, `DatabaseInfo.IsLinuxSQL`, `EntraIdSso.GetEntraIdEnabled`, `EntraIdSso.GetScanningEnabledFlag`, `EntraIdSso.GetScanningSchedule`, `EntraIdSso.GetSettings`, `FileCategorizer2.GetCategoriesModificationCounter`, `FileCategorizer2.GetSyncId`, `Gcm.CheckIfGcmServerSettingsPresent`, `Gcm.CheckIfGcmServerSettingsShouldBeSet`, `IOsMdmCertOpenApi.CanInstallCertificate`, `IWebSrvRemoteSettings.GetCertificateInfo`, `IWebSrvRemoteSettings.GetCustomPkgHttpFqdn`, `IWebSrvRemoteSettings.GetRemoteWebServerHosts`, `IWebSrvRemoteSettings.GetWebSrvRemoteSettings`, `IWebSrvRemoteSettings.IsHostWebServer`, `IWebSrvSettings.GetCertificateInfo`, `IWebSrvSettings.GetCustomPkgHttpFqdn`, `KsnInternal.CheckKsnConnection`, `KsnInternal.NeedToSendStatistics`, `MdmCertCtrlApi.CheckMailNotificationSettings`, `MdmCertCtrlApi.CheckPkiAccount`, `MdmCertCtrlApi.CheckPkiEnabled`, `MdmCertCtrlApi.GetCertificatePublic`, `MdmCertCtrlApi.GetIssuanceSettings`, `MdmCertCtrlApi.GetIssuanceSettingsByType`, `MdmCertCtrlApi.GetPkiAgentSettings`, `MigrationData.AcquireKnownProducts`, `ModulesIntegrityCheck.GetIntegrityCheckInfo`, `RetrFiles.GetInfo`, `ServerTransportSettings.CheckDefaultCertificateExists`, `ServerTransportSettings.GetCurrentConnectionSettings`, `ServerTransportSettings.GetCurrentConnectionSettingsEx`, `ServerTransportSettings.GetCustomSrvCertificateInfo`, `ServerTransportSettings.GetCustomSrvCertificateInfoEx`, `ServerTransportSettings.GetDefaultConnectionSettings`, `ServerTransportSettings.GetFeatureSettings`, `ServerTransportSettings.GetFeatureSettingsEx`, `ServerTransportSettings.GetNumberOfManagedDevicesAgentless`, `ServerTransportSettings.GetNumberOfManagedDevicesKSM`, `ServerTransportSettings.IsFeatureActive`, `ServerTransportSettings.IsFeatureActiveEx`, `UserDevicesApi.GetCommandsLibrary`, `UserDevicesApi.GetDecipheredCommandList`, `UserDevicesApi.GetEnrollmentPackageFileInfo`, `UserDevicesApi.GetHostsUmdmInfo`, `UserDevicesApi.GetLatestDeviceActivityDate`, `UserDevicesApi.GetSafeBrowserAutoinstallFlag`, `UserDevicesApi.GetSyncInfo`, `UserDevicesApi.IsEulaAccepted`
- **Replay-safe, `allowNull` (26):** `AdfsSso.GetJwks`, `EntraIdSso.GetJwks`, `MdmCertCtrlApi.GetPackagesByPackageProduct`, `MdmCertCtrlApi.GetPkiTemplates`, `MdmCertCtrlApi.GetPkiTemplatesByEKU`, `OAuth2.GetClients`, `OAuth2.GetClientsToRegistration`, `OAuth2.GetNewClients`, `OAuth2.GetNewResServers`, `OAuth2.GetResServers`, `OAuth2.GetResServersToRegistration`, `UserDevicesApi.GetCommands`, `UserDevicesApi.GetCommandsAll`, `UserDevicesApi.GetDevice`, `UserDevicesApi.GetDevices`, `UserDevicesApi.GetDevicesExtraData`, `UserDevicesApi.GetEnrollmentPackage`, `UserDevicesApi.GetEnrollmentPackageEx`, `UserDevicesApi.GetEnrollmentPackageFileData`, `UserDevicesApi.GetEnrollmentPackages`, `UserDevicesApi.GetEnrollmentPackagesEx`, `UserDevicesApi.GetJournalCommandResult`, `UserDevicesApi.GetJournalRecords`, `UserDevicesApi.GetJournalRecords2`, `UserDevicesApi.GetMobileAgentSettingStorageData`, `UserDevicesApi.GetNotAcceptedEulaIds`
- **Replay-safe, `rawDecode` (14):** `FileCategorizer2.GetCategory`, `FileCategorizer2.GetCategoryByUUID`, `FileCategorizer2.GetRefPolicies`, `FileCategorizer2.GetSerializedCategoryBody`, `FileCategorizer2.GetSerializedCategoryBody2`, `Gcm.GetGcmPropagation2VS`, `Gcm.GetGcmServerSettings`, `Gcm.GetGcmServerSettingsEx`, `KsnInternal.GetNKsnEula`, `KsnInternal.GetNKsnEulas`, `KsnInternal.GetSettings`, `KsnInternal.VerifyKpsnConfigLoc`, `KsnInternal.VerifyNKsnSettings`, `MdmCertCtrlApi.GetRestoreData`
- **Replay-safe, `ackOnly` (5):** `DatabaseInfo.CheckBackupCloudPath`, `DatabaseInfo.CheckBackupCloudPath2`, `DatabaseInfo.CheckBackupPath`, `DatabaseInfo.CheckBackupPath2`, `UserDevicesApi.SspLoginAllowed`
- **Replay-unsafe, `rawDecode` (15):** `AdfsSso.CreateNonceAndStateForUserSession`, `EntraIdSso.CreateNonceAndStateForUserSession`, `EntraIdSso.StartScanAsync`, `FileCategorizer2.AddExpressions`, `FileCategorizer2.DeleteExpression`, `FileCategorizer2.DoStaticAnalysisAsync2`, `FileCategorizer2.DoTestStaticAnalysisAsync2`, `FileCategorizer2.GetFileMetadata`, `FileCategorizer2.GetFilesMetadata`, `FileCategorizer2.GetFilesMetadataFromMSI`, `FileCategorizer2.InitFileUpload`, `FileCategorizer2.UpdateExpressions`, `KeyService2.ExportDpeKeys`, `MdmCertCtrlApi.GeneratePackageAsync2`, `MdmCertCtrlApi.SetCertificateAsync2`
- **Replay-unsafe, `PxgRetVal` (20):** `AdmServerSettings.ChangeSharedFolder`, `FileCategorizer2.CreateCategory`, `Gcm.UpdateGcmServerSettings`, `Gcm.UpdateGcmServerSettingsEx`, `IOsMdmCertOpenApi.GenerateReserveServerCertificate`, `MdmCertCtrlApi.SetCertificateTag`, `MigrationData.Export`, `MigrationData.Import`, `MigrationData.InitFileUpload`, `RetrFiles.GetInfoAsync`, `RetrFiles.GetInfoAsync2`, `UserDevicesApi.CreateEnrollmentPackage`, `UserDevicesApi.CreateEnrollmentPackage2`, `UserDevicesApi.CreateEnrollmentPackage2Ex`, `UserDevicesApi.CreateEnrollmentPackages`, `UserDevicesApi.CreateEnrollmentPackagesMulti`, `UserDevicesApi.DeleteCommand`, `UserDevicesApi.GenerateQRCode`, `UserDevicesApi.GenerateQRCodeMulti`, `UserDevicesApi.RecallCommand`
- **Replay-unsafe, `ackOnly` (66):** `AdSecManager.ApproveDetect`, `AdSecManager.DisproveDetect`, `AdfsSso.SetAdfsEnabled`, `AdfsSso.SetSettings`, `CertPoolCtrl.SetCertificate`, `EntraIdSso.SetEntraIdEnabled`, `EntraIdSso.SetScanningEnabledFlag`, `EntraIdSso.SetScanningSchedule`, `EntraIdSso.SetSettings`, `EntraIdSso.ValidateSettings`, `FileCategorizer2.CancelFileMetadataOperations`, `FileCategorizer2.CancelFileUpload`, `FileCategorizer2.DeleteCategory`, `FileCategorizer2.DoStaticAnalysisAsync`, `FileCategorizer2.DoTestStaticAnalysisAsync`, `FileCategorizer2.FinishStaticAnalysis`, `FileCategorizer2.ForceCategoryUpdate`, `FileCategorizer2.UpdateCategory`, `Gcm.DeleteGcmServerSettings`, `Gcm.SetGcmPropagation2VS`, `IWebSrvRemoteSettings.SetCustomCertificate`, `IWebSrvRemoteSettings.SetCustomPkgHttpFqdn`, `IWebSrvRemoteSettings.SetRemoteWebServerHosts`, `IWebSrvRemoteSettings.SetWebSrvRemoteSettings`, `IWebSrvSettings.SetCustomCertificate`, `IWebSrvSettings.SetCustomPkgHttpFqdn`, `KeyService2.ImportDpeKeys`, `KsnInternal.SendKsnStatistics`, `MdmCertCtrlApi.CancelGeneratePackage2`, `MdmCertCtrlApi.CancelSetCertificate2`, `MdmCertCtrlApi.DeleteCertificates`, `MdmCertCtrlApi.RenewCertificate`, `MdmCertCtrlApi.SetPkiAgentSettings`, `MdmCertCtrlApi.UpdateIssuanceSettings`, `MigrationData.CancelExport`, `OAuth2.ApproveNewClients`, `OAuth2.ApproveNewResServers`, `OAuth2.ConfirmClientsRegistration`, `OAuth2.ConfirmResServersRegistration`, `OAuth2.DeclineClientsRegistration`, `OAuth2.DeclineNewClients`, `OAuth2.DeclineNewResServers`, `OAuth2.DeclineResServersRegistration`, `OAuth2.DeleteClients`, `OAuth2.DeleteResServers`, `OAuth2.UpdateClients`, `OAuth2.UpdateResServers`, `RetrFiles.AddConsoleRetrRequest`, `ServerTransportSettings.ResetCstmReserveCertificate`, `ServerTransportSettings.ResetCstmReserveCertificateEx`, `ServerTransportSettings.ResetDefaultReserveCertificate`, `ServerTransportSettings.SetCustomSrvCertificate`, `ServerTransportSettings.SetCustomSrvCertificateEx`, `ServerTransportSettings.SetFeatureActive`, `ServerTransportSettings.SetFeatureActiveEx`, `ServerTransportSettings.SetFeatureSettings`, `ServerTransportSettings.SetFeatureSettingsEx`, `ServerTransportSettings.SetOrCreateDefaultCertificate`, `UserDevicesApi.DeleteDevice`, `UserDevicesApi.DeleteEnrollmentPackage`, `UserDevicesApi.GlueDevices`, `UserDevicesApi.PostCommand`, `UserDevicesApi.PostCommand2`, `UserDevicesApi.SaveEulaAndAccept`, `UserDevicesApi.SetSafeBrowserAutoinstallFlag`, `UserDevicesApi.UpdateDevice`
