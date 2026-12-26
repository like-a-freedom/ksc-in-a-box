# W4 Events, Incidents, and Reports Live Probe

26 December 2026 · Read-only live probe against `kscl17-server-1` (`https://ksc.localhost:13299`, KSC Linux `17.0.0.3992`)

## Scope and lab baseline

- Scope covers all **67** W4 methods from [native-coverage.md](../native-coverage.md): `ConEvents` (5), `EventNotificationProperties` (5), `EventProcessing` (5), `EventProcessingFactory` (4), `KillChain` (2), `SiemExport` (3), `SmsSenders` (2), `SpamEvents` (4), `HostGroup` incidents (4), `QueriesStorage` (8), and `ReportManager` (25).
- Only `Limits.IsMethodPresent`, read-only calls, and ephemeral read-only handles (event iterators released via `EventProcessing.ReleaseIterator`, incident search accessor released via `ChunkAccessor.Release`, and `ConEvents` subscription unsubscribed via `ConEvents.UnSubscribe`) were executed.
- No events, incidents, reports, queries, notifications, SIEM settings, SMS senders, or spam lists were created, modified, or deleted.
- Lab baseline during the probe: `GroupIdGroups = 0`, `GroupIdUnassigned = 1`, `GroupIdSuper = 2`, `0` managed hosts, `0` incidents, `0` spam events, `SmsSenders.HasAllowedSenders = false`, `SiemExport.GetSiemSettings = {}`, `~862` to `902` general server events (growing slowly during the session), `0` custom queries (`eType = 0`), `15` predefined computer queries (`eType = 1`), `7` predefined event queries (`eType = 2`), `60` report types, `38` reports, and `62` available dashboards.
- Signatures and mutating method payloads that were not invoked are marked **doc-sourced** from the KSC 17 Open API reference.
- Secret values, session identifiers, passwords, and SMTP/SIEM credential fields are never recorded here.

## `Limits.IsMethodPresent` table (all 67 methods)

Every class returned `{"PxgRetVal": false}` for the control probe `DoesNotExistProbe`. All **67** W4 methods returned `{"PxgRetVal": true}`.

| # | Class | Method | `IsMethodPresent` | Control (`DoesNotExistProbe`) | Probe status |
| --- | --- | --- | --- | --- | --- |
| 1 | `ConEvents` | `Subscribe` | `true` | `false` | Live read-only (immediately unsubscribed) |
| 2 | `ConEvents` | `UnSubscribe` | `true` | `false` | Live cleanup + missing ID check |
| 3 | `ConEvents` | `Retrieve` | `true` | `false` | Live poll (before and after `nPeriod`) |
| 4 | `ConEvents` | `IsServiceConsoleAvailable` | `true` | `false` | Live read-only |
| 5 | `ConEvents` | `IsAnyServiceConsoleAvailable` | `true` | `false` | Live read-only |
| 6 | `EventNotificationProperties` | `GetDefaultSettings` | `true` | `false` | Live read-only |
| 7 | `EventNotificationProperties` | `SetDefaultSettings` | `true` | `false` | Presence only (mutating) |
| 8 | `EventNotificationProperties` | `TestNotification` | `true` | `false` | Presence only (side effect) |
| 9 | `EventNotificationProperties` | `GetNotificationLimits` | `true` | `false` | Live read-only |
| 10 | `EventNotificationProperties` | `SetNotificationLimits` | `true` | `false` | Presence only (mutating) |
| 11 | `EventProcessing` | `GetRecordCount` | `true` | `false` | Live read-only + missing iterator |
| 12 | `EventProcessing` | `GetRecordRange` | `true` | `false` | Live read-only + field probes |
| 13 | `EventProcessing` | `InitiateDelete` | `true` | `false` | Presence only (destructive) |
| 14 | `EventProcessing` | `CancelDelete` | `true` | `false` | Missing param probe only |
| 15 | `EventProcessing` | `ReleaseIterator` | `true` | `false` | Live cleanup + missing iterator |
| 16 | `EventProcessingFactory` | `CreateEventProcessing` | `true` | `false` | Live create + release |
| 17 | `EventProcessingFactory` | `CreateEventProcessing2` | `true` | `false` | Live create + release |
| 18 | `EventProcessingFactory` | `CreateEventProcessingForHost` | `true` | `false` | Missing host probe |
| 19 | `EventProcessingFactory` | `CreateEventProcessingForHost2` | `true` | `false` | Missing host probe |
| 20 | `KillChain` | `GetByIDs` | `true` | `false` | Missing host/element probe |
| 21 | `KillChain` | `GetByIDs2` | `true` | `false` | Missing host/element probe |
| 22 | `SiemExport` | `SetSiemSettings` | `true` | `false` | Presence only (mutating) |
| 23 | `SiemExport` | `GetSiemSettings` | `true` | `false` | Live read-only |
| 24 | `SiemExport` | `TestSiemSettings` | `true` | `false` | Presence only (side effect) |
| 25 | `SmsSenders` | `AllowSenders` | `true` | `false` | Presence only (mutating) |
| 26 | `SmsSenders` | `HasAllowedSenders` | `true` | `false` | Live read-only |
| 27 | `SpamEvents` | `GetSpamList` | `true` | `false` | Live read-only |
| 28 | `SpamEvents` | `RemoveFromSpamList` | `true` | `false` | Presence only (mutating) |
| 29 | `SpamEvents` | `AddToExclusion` | `true` | `false` | Presence only (mutating) |
| 30 | `SpamEvents` | `RemoveFromExclusion` | `true` | `false` | Presence only (mutating) |
| 31 | `HostGroup` | `FindIncidents` | `true` | `false` | Live create + count + release |
| 32 | `HostGroup` | `AddIncident` | `true` | `false` | Presence only (mutating) |
| 33 | `HostGroup` | `UpdateIncident` | `true` | `false` | Presence only (mutating) |
| 34 | `HostGroup` | `DeleteIncident` | `true` | `false` | Presence only (destructive) |
| 35 | `QueriesStorage` | `GetQueryIds` | `true` | `false` | Live read-only (`eType=0,1,2`) |
| 36 | `QueriesStorage` | `GetQueries` | `true` | `false` | Live read-only (`eType=0,1,2`) |
| 37 | `QueriesStorage` | `GetQuery` | `true` | `false` | Live read-only (`nId=11,17`, missing) |
| 38 | `QueriesStorage` | `AddQuery` | `true` | `false` | Presence only (mutating) |
| 39 | `QueriesStorage` | `UpdateQuery` | `true` | `false` | Presence only (mutating) |
| 40 | `QueriesStorage` | `DeleteQuery` | `true` | `false` | Presence only (destructive) |
| 41 | `QueriesStorage` | `ExportQuery` | `true` | `false` | Live read-only (`nId=11`, missing) |
| 42 | `QueriesStorage` | `ImportQuery` | `true` | `false` | Presence only (mutating) |
| 43 | `ReportManager` | `EnumReportTypes` | `true` | `false` | Live read-only (`60` items) |
| 44 | `ReportManager` | `GetReportTypeDetailedInfo` | `true` | `false` | Live read-only (`lReportTypeId=1,9999`) |
| 45 | `ReportManager` | `EnumReports` | `true` | `false` | Live read-only (`38` items) |
| 46 | `ReportManager` | `GetReportInfo` | `true` | `false` | Live read-only (`lReportId=2,0,999999`) |
| 47 | `ReportManager` | `GetDefaultReportInfo` | `true` | `false` | Live read-only (`lReportType=1,9999`) |
| 48 | `ReportManager` | `AddReport` | `true` | `false` | Presence only (mutating) |
| 49 | `ReportManager` | `UpdateReport` | `true` | `false` | Presence only (mutating) |
| 50 | `ReportManager` | `RemoveReport` | `true` | `false` | Presence only (destructive) |
| 51 | `ReportManager` | `ExecuteReportAsync` | `true` | `false` | Presence only (async job) |
| 52 | `ReportManager` | `ExecuteReportAsyncGetData` | `true` | `false` | Missing ID probe |
| 53 | `ReportManager` | `ExecuteReportAsyncCancel` | `true` | `false` | Missing ID probe |
| 54 | `ReportManager` | `CreateChartPNG` | `true` | `false` | Missing param probe |
| 55 | `ReportManager` | `GetReportIds` | `true` | `false` | Live read-only (`38` IDs) |
| 56 | `ReportManager` | `GetReportCommonData` | `true` | `false` | Live read-only (`lReportId=2,0,999999`) |
| 57 | `ReportManager` | `GetConstantOutputForReportType` | `true` | `false` | Live read-only (`lReportType=1`, `lXmlTargetType=0,1,99`) |
| 58 | `ReportManager` | `RequestStatisticsData` | `true` | `false` | Missing param probe |
| 59 | `ReportManager` | `CancelStatisticsRequest` | `true` | `false` | Missing ID probe |
| 60 | `ReportManager` | `GetStatisticsData` | `true` | `false` | Missing ID probe |
| 61 | `ReportManager` | `CollectStatisticsAsync` | `true` | `false` | Presence only (async job) |
| 62 | `ReportManager` | `CollectStatisticsAsyncCancel` | `true` | `false` | Missing ID probe |
| 63 | `ReportManager` | `CollectStatisticsAsyncGetData` | `true` | `false` | Missing ID probe |
| 64 | `ReportManager` | `GetFilterSettings` | `true` | `false` | Live read-only (`lReportType=0,1,9999`) |
| 65 | `ReportManager` | `ExecuteReportAsyncCancelWaitingForSlaves` | `true` | `false` | Missing ID probe |
| 66 | `ReportManager` | `ResetStatisticsData` | `true` | `false` | Presence only (mutating) |
| 67 | `ReportManager` | `GetAvailableDashboards` | `true` | `false` | Live read-only (`62` IDs) |

## `KLSTD 1194` and observed error codes

All errors below were returned with **HTTP 200** inside `PxgError`:

| Call | Module | Code / Subcode | Trigger / Meaning |
| --- | --- | --- | --- |
| `ConEvents.DoesNotExistProbe {}` | `KLSTD` | `1194 / 0` | Unimplemented method control |
| `ReportManager.DoesNotExistProbe {}` | `KLSTD` | `1194 / 0` | Unimplemented method control |
| `ConEvents.IsServiceConsoleAvailable {}` | `KLSTD` | `1187 / 0` | Missing `wstrProdName` |
| `ConEvents.IsServiceConsoleAvailable {"wstrProdName": "1093"}` | `KLSTD` | `1187 / 0` | Missing `wstrProdVersion` |
| `ConEvents.Subscribe {}` | `KLSTD` | `1187 / 0` | Missing `wstrEvent` |
| `ConEvents.Retrieve {}` (no subscription) | `KLSTD` | `1186 / 0` | `Object not found` |
| `ConEvents.Retrieve {}` (before `nPeriod`) | **`KLSTD`** | **`1195 / 0`** | `Retrieve period is too small` (rate limit tied to `nPeriod` ms) |
| `ConEvents.UnSubscribe {}` or missing `nSubsId` | `KLSTD` | `1186 / 0` | `Object not found` |
| `EventProcessingFactory.CreateEventProcessing {}` | `KLSTD` | `1187 / 0` | Missing `vecFieldsToReturn` |
| `EventProcessingFactory.CreateEventProcessing2 {}` | `KLSTD` | `1187 / 0` | Missing `pFilter` |
| `EventProcessingFactory.CreateEventProcessingForHost {}` | `KLSTD` | `1187 / 0` | Missing `strOverallFilter` (or `strHostName` missing -> `1186`) |
| `EventProcessingFactory.CreateEventProcessingForHost2 {}` | `KLSTD` | `1187 / 0` | Missing `strOverallFilter` (or `strHostName` missing -> `1186`) |
| `EventProcessing.GetRecordCount {}` / `GetRecordRange {}` / `CancelDelete {}` / `ReleaseIterator {}` | `KLSTD` | `1187 / 0` | Missing `strIteratorId` |
| `EventProcessing.GetRecordCount` / `ReleaseIterator` missing iterator | `KLSTD` | `1186 / 0` | `Object "missing" is absent` |
| `EventProcessing.GetRecordRange {"nStart": "bad"}` / `{"nEnd": "bad"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `int`) |
| `KillChain.GetByIDs {}` / `GetByIDs2 {}` | `KLSTD` | `1187 / 0` | Missing `wstrHostID` |
| `KillChain.GetByIDs` / `GetByIDs2` unknown host | `KLSTD` | `1186 / 0` | `Object not found` |
| `HostGroup.FindIncidents {}` | `KLSTD` | `1187 / 0` | Missing `pFieldsToReturn` |
| `QueriesStorage.GetQuery {}` / `{"nId": 0}` | `KLSTD` | `1187 / 0` | Missing or non-positive `nId` |
| `QueriesStorage.GetQuery {"nId": "abc"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `int`) |
| `QueriesStorage.GetQuery {"nId": 999999}` | **`KLQRS`** | **`2401 / 0`** | `Query with id=999999 not found.` (**custom module `KLQRS`!**) |
| `QueriesStorage.ExportQuery {}` | `KLSTD` | `1187 / 0` | Missing `nId` |
| `QueriesStorage.ExportQuery {"nId": 999999}` | **`KLQRS`** | **`2401 / 0`** | `Query with id=999999 not found.` |
| `ReportManager.GetReportInfo {}` / `{"lReportId": 0}` | `KLSTD` | `1187 / 0` | Missing or non-positive `lReportId` |
| `ReportManager.GetReportInfo {"lReportId": "abc"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `int`) |
| `ReportManager.GetReportInfo {"lReportId": 999999}` | `KLSTD` | `1186 / 0` | `Report #999999 was not found.` |
| `ReportManager.GetReportCommonData {}` / `{"lReportId": 0}` | `KLSTD` | `1187 / 0` | Missing or non-positive `lReportId` |
| `ReportManager.GetReportCommonData {"lReportId": 999999}` | `KLSTD` | `1186 / 0` | `Report #999999 was not found.` |
| `ReportManager.GetDefaultReportInfo {"lReportType": 9999}` | **`KLRPT`** | **`1521 / 0`** | `Report type 9999 not found.` (**custom module `KLRPT`!**) |
| `ReportManager.GetReportTypeDetailedInfo {"lReportTypeId": 9999}` | **`KLRPT`** | **`1521 / 0`** | `Report type 9999 not found.` |
| `ReportManager.GetConstantOutputForReportType {"lReportType": 9999}` | **`KLRPT`** | **`1521 / 0`** | `Report type 9999 not found.` |
| `ReportManager.GetStatisticsData {"strRequestId": "missing"}` | `KLSTD` | `1186 / 0` | `Object "missing" is absent` |
| `ReportManager.CollectStatisticsAsyncGetData {"wstrRequestId": "missing"}` | `KLSTD` | `1186 / 0` | `Object "missing" is absent` |
| `ReportManager.ExecuteReportAsyncGetData {}` / `ExecuteReportAsyncCancel {}` / `ExecuteReportAsyncCancelWaitingForSlaves {}` | `KLSTD` | `1187 / 0` | Missing `strRequestId` |
| `ReportManager.RequestStatisticsData {}` | `KLSTD` | `1187 / 0` | Missing `pRequestParams` |
| `ReportManager.CancelStatisticsRequest {}` / `GetStatisticsData {}` | `KLSTD` | `1187 / 0` | Missing `strRequestId` |
| `ReportManager.CollectStatisticsAsyncGetData {}` / `CollectStatisticsAsyncCancel {}` | `KLSTD` | `1187 / 0` | Missing `wstrRequestId` (note `wstr` prefix vs `str` in deprecated sibling!) |
| `ReportManager.CreateChartPNG {}` | `KLSTD` | `1187 / 0` | Missing `pChartData` |

## Verified wire shapes

### `ConEvents` (5 methods)

| Method | Request JSON | Response JSON | Notes |
| --- | --- | --- | --- |
| `Subscribe` | `{"wstrEvent": "<event>", "pFilter": {...}}` | `{"PxgRetVal": <int nSubsId>, "nPeriod": <int ms>}` | Session-scoped subscription; `nPeriod` returned live was ~2862 to 3149 ms. |
| `UnSubscribe` | `{"nSubsId": <int>}` | `{}` | Empty acknowledgement on success; `KLSTD 1186` on missing `nSubsId`. |
| `Retrieve` | `{}` | `{"PxgRetVal": <bool hasMore>, "pEvents": [...], "nPeriod": <int ms>}` | Calling before `nPeriod` ms elapses returns `KLSTD 1195` (`Retrieve period is too small`). |
| `IsServiceConsoleAvailable` | `{"wstrProdName": "<name>", "wstrProdVersion": "<ver>"}` | `{"PxgRetVal": <bool>}` | Returns `false` for `1093 / 1.0.0.0` in lab. |
| `IsAnyServiceConsoleAvailable` | `{}` | `{"PxgRetVal": <bool>}` | Returns `false` in lab. |

### `EventNotificationProperties` (5 methods)

| Method | Request JSON | Response JSON | Notes |
| --- | --- | --- | --- |
| `GetDefaultSettings` | `{}` | `{"PxgRetVal": {...}}` | Returns 34 keys on live server (SMTP host/port/TLS/user, SMS SMTP gateway/limit/type, templates, flags). **Live typo in server key:** `"KLEVP_ND_EVETN_TYPE"` (not `EVENT`). Credential/password keys must be treated as sensitive if present. |
| `SetDefaultSettings` | `{"pSettings": {...}}` | doc-sourced: `{}` | Mutating; not called. |
| `TestNotification` | `{"eType": <int>, "pSettings": {...}}` | doc-sourced: `{}` | Side effect (sends test notification); not called. |
| `GetNotificationLimits` | `{}` | `{"PxgRetVal": {"KLEVP_MAX_EVENTS_TO_SEND_PER_PERIOD": 0, "KLEVP_TEST_PERIOD_TO_SEND_EVENTS": 0}}` | Integer limits. |
| `SetNotificationLimits` | `{"pSettings": {...}}` | doc-sourced: `{}` | Mutating; not called. |

### `EventProcessingFactory` (4 methods) and `EventProcessing` (5 methods)

| Method | Request JSON | Response JSON | Notes |
| --- | --- | --- | --- |
| `CreateEventProcessing` | `{"vecFieldsToReturn": [...], "vecFieldsToOrder": [{"type":"params","value":{"Name":"event_db_id","Asc":true}}], "lifetimeSec": 60}` | `{"strIteratorId": "<id>"}` | Non-`PxgRetVal` out-parameter. Optional `pParams` accepted without error. |
| `CreateEventProcessing2` | `{"pFilter": {...}, "vecFieldsToReturn": [...], "vecFieldsToOrder": [...], "lifetimeSec": 60}` | `{"strIteratorId": "<id>"}` | Same non-`PxgRetVal` `strIteratorId`. |
| `CreateEventProcessingForHost` | `{"strHostName": "<id>", "strProduct": "<prod>", "strVersion": "<ver>", "vecFieldsToReturn": [...], "vecFieldsToOrder": [...], "lifetimeSec": 60}` | doc-sourced: `{"strIteratorId": "<id>"}` | Missing host returned `KLSTD 1186`. |
| `CreateEventProcessingForHost2` | `{"strHostName": "<id>", "strProduct": "<prod>", "strVersion": "<ver>", "pFilter": {...}, "vecFieldsToReturn": [...], "vecFieldsToOrder": [...], "lifetimeSec": 60}` | doc-sourced: `{"strIteratorId": "<id>"}` | Missing host returned `KLSTD 1186`. |
| `GetRecordCount` | `{"strIteratorId": "<id>"}` | `{"PxgRetVal": <int>}` | Live count matched ~862 to 902 server events. |
| `GetRecordRange` | `{"strIteratorId": "<id>", "nStart": <int>, "nEnd": <int>}` | `{"pParamsEvents": {"KLEVP_EVENT_RANGE_ARRAY": [{"type":"params","value":{...}}, ...]}}` | **Non-`PxgRetVal` out-parameter.** **`nStart` and `nEnd` are 0-based inclusive** (`0..2` returns 3 items; `0..5` returns 6 items). |
| `InitiateDelete` | `{"strIteratorId": "<id>", "pSettings": {...}}` | doc-sourced: `{}` | Destructive; not called. |
| `CancelDelete` | `{"strIteratorId": "<id>", "pSettings": {...}}` | doc-sourced: `{}` | Missing `strIteratorId` returned `KLSTD 1187`. |
| `ReleaseIterator` | `{"strIteratorId": "<id>"}` | `{}` | Empty acknowledgement. |

**Critical live caveat on `EventProcessing.GetRecordRange` field names:**
- Verified working fields: `event_db_id` (`{"type":"long","value":<int64>}`), `event_id` (`int`), `event_type` (`string`), `event_type_display_name` (`string`), `rise_time` (`{"type":"datetime","value":"...Z"}`), `registration_time` (`{"type":"datetime","value":"...Z"}`), `hostdn` (`string`), `hostname` (`string`), `group_id` (`int`), `group_name` (`string`), `product_name` (`string`), `product_version` (`string`), `task_display_name` (`string`), `GNRL_EA_SEVERITY` (`int`), `GNRL_EA_DESCRIPTION` (`string`), `GNRL_EA_PARAM_1` (`string` or `null`), `GNRL_EA_PARAM_2` (`string` or `null`).
- **Silent empty-array trap:** Including ANY unrecognized field name (`severity`, `host_name`, `task_name`, `descr`, `par1`, `par2`, `par3`, `gnrl_completed_perc`, `GNRL_EV_SEVERITY`, `severity_level`, `task_id`, `nVServerId`, `vs_name`, `domain_name`, `GNRL_EA_SEVERITY_LEVEL`) causes `GetRecordRange` to return HTTP 200 `{"pParamsEvents": {"KLEVP_EVENT_RANGE_ARRAY": []}}` with **no error**, even when `GetRecordCount` reports 900+ rows! Always validate/restrict requested field lists.
- Also note: `CreateEventProcessing` and `CreateEventProcessing2` returned `GetRecordCount = 902` even when `EVP_MAX_EVENTS_COUNT: 5` was passed inside `pParams` (unlike when `EVP_MAX_EVENTS_COUNT` is inside `pFilter` or older fixture queries).

### `KillChain` (2 methods)

| Method | Request JSON | Response JSON | Notes |
| --- | --- | --- | --- |
| `GetByIDs` | `{"wstrHostID": "<host>", "wstrElementID": "<elem>"}` | doc-sourced: `{"PxgRetVal": "<base64>", "nResStatus": <int>}` | Live unknown host returned `KLSTD 1186`. |
| `GetByIDs2` | `{"wstrHostID": "<host>", "wstrProductName": "<prod>", "wstrProductVersion": "<ver>", "wstrElementID": "<elem>"}` | doc-sourced: `{"PxgRetVal": "<base64>", "nResStatus": <int>}` | Live unknown host returned `KLSTD 1186`. |

### `SiemExport` (3 methods)

| Method | Request JSON | Response JSON | Notes |
| --- | --- | --- | --- |
| `GetSiemSettings` | `{}` | `{"PxgRetVal": {}}` | Empty object when SIEM export is unconfigured. Treat credentials/TLS keys as sensitive when configured. |
| `SetSiemSettings` | `{"pParams": {...}}` | doc-sourced: `{}` | Mutating; not called. |
| `TestSiemSettings` | `{"pParams": {...}}` | doc-sourced: `{}` | Side effect (network test); not called. |

### `SmsSenders` (2 methods)

| Method | Request JSON | Response JSON | Notes |
| --- | --- | --- | --- |
| `HasAllowedSenders` | `{}` | `{"PxgRetVal": false}` | Boolean result. |
| `AllowSenders` | `{"pNewStatuses": {...}}` | doc-sourced: `{}` | Mutating; not called. |

### `SpamEvents` (4 methods)

| Method | Request JSON | Response JSON | Notes |
| --- | --- | --- | --- |
| `GetSpamList` | `{}` | `{"PxgRetVal": []}` | Empty array in lab. |
| `RemoveFromSpamList` | `{"pArraySpamEventIds": [...]}` | doc-sourced: `{}` | Mutating; not called. |
| `AddToExclusion` | `{"pArraySpamEventIds": [...]}` | doc-sourced: `{}` | Mutating; not called. |
| `RemoveFromExclusion` | `{"pArraySpamEventIds": [...]}` | doc-sourced: `{}` | Mutating; not called. |

### `HostGroup` incidents (4 methods)

| Method | Request JSON | Response JSON | Notes |
| --- | --- | --- | --- |
| `FindIncidents` | `{"strFilter": "<filter>", "pFieldsToReturn": [...], "pFieldsToOrder": [...], "lMaxLifeTime": 60}` | `{"PxgRetVal": <int count>, "strAccessor": "<id>"}` | Uses `pFieldsToReturn` (not `vecFieldsToReturn`!). Pair with `ChunkAccessor.GetItemsChunk`/`Release`. |
| `AddIncident` | `{"pData": {...}}` | doc-sourced: `{"PxgRetVal": <int nId>}` | Mutating; not called. |
| `UpdateIncident` | `{"nId": <int>, "pData": {...}}` | doc-sourced: `{}` | Mutating; not called. |
| `DeleteIncident` | `{"nId": <int>}` | doc-sourced: `{}` | Destructive; not called. |

### `QueriesStorage` (8 methods)

| Method | Request JSON | Response JSON | Notes |
| --- | --- | --- | --- |
| `GetQueryIds` | `{"eType": 0 \| 1 \| 2}` | `{"PxgRetVal": [<int>, ...]}` | `0` empty, `1` computer queries (15 items), `2` event queries (7 items). |
| `GetQueries` | `{"eType": 0 \| 1 \| 2}` | `{"PxgRetVal": [{"type":"params","value":{"KLQRS_QUERY_ID":<int>,"KLQRS_QUERY_GUID":"<hex>","KLQRS_QUERY_DATA":{"type":"params","value":{...}}}}, ...]}` | Note `GetQueries` returns `KLQRS_QUERY_ID` (and omits `KLQRS_QUERY_TYPE`). Wrong parameter type like `{"vecQueryIds": "bad"}` is ignored and defaults to `eType=0` (`[]`). |
| `GetQuery` | `{"nId": <int>}` | `{"PxgRetVal": {"KLQRS_QUERY_GUID":"<hex>","KLQRS_QUERY_TYPE":<int>,"KLQRS_QUERY_DATA":{"type":"params","value":{...}}}}` | Returns `KLQRS_QUERY_TYPE` (omits `KLQRS_QUERY_ID`). Missing ID returns `KLQRS 2401`. |
| `AddQuery` | `{"eType": <int>, "parData": {...}}` | doc-sourced: `{"PxgRetVal": <int nId>}` | Mutating; not called. |
| `UpdateQuery` | `{"nId": <int>, "parData": {...}}` | doc-sourced: `{}` | Mutating; not called. |
| `DeleteQuery` | `{"nId": <int>}` | doc-sourced: `{}` | Destructive; not called. |
| `ExportQuery` | `{"nId": <int>}` | `{"PxgRetVal": "<base64 binary>"}` | Live `nId=11` returned a base64 string. Missing ID returns `KLQRS 2401`. |
| `ImportQuery` | `{"eRequiredType": <int>, "pData": "<base64>"}` | doc-sourced: `{"PxgRetVal": <int nId>}` | Mutating; not called. |

### `ReportManager` (25 methods)

| Method | Request JSON | Response JSON | Notes |
| --- | --- | --- | --- |
| `EnumReportTypes` | `{}` | `{"PxgRetVal": [{"type":"params","value":{"RPT_TYPE":<int>,"RPT_DN":"<str>"}}, ...]}` | `60` live report types. |
| `GetReportTypeDetailedInfo` | `{"lReportTypeId": <int>}` | `{"PxgRetVal": {"RPT_ACCEPT_COMPS_LIST":bool, "RPT_ACCEPT_TIME_INTERVAL":bool, "RPT_DESCR":str, "RPT_FIELDS":[...], "RPT_SUMM_FIELDS":[...], "RPT_TOTALS":[...], "RPT_EXTRA_DATA":{...}}}` | **Must use `lReportTypeId`!** Wrong key names (`lReportType`, `nType`) silently default to type `0`. Unknown ID returns `KLRPT 1521`. |
| `EnumReports` | `{}` | `{"PxgRetVal": [{"type":"params","value":{"RPT_ID":int,"RPT_TYPE":int,"RPT_DN":str,"RPT_GROUP_ID":int,"RPT_CREATED":datetime,"RPT_MODIFIED":datetime,"RPT_EXTRA_DATA":params}}, ...]}` | `38` live reports. |
| `GetReportIds` | `{}` | `{"PxgRetVal": [<int>, ...]}` | `38` live report IDs. |
| `GetReportInfo` | `{"lReportId": <int>}` | `{"PxgRetVal": {...}}` | Full report record (`RPT_DAYS_BEFORE_CREATION`, `RPT_FIELDS`, `RPT_HOSTS`, `RPT_MAX_RECORDS`, `RPT_ORDER`, `RPT_PICTURE_TYPE`, `RPT_SUMM_FIELDS`, `RPT_SUMM_ORDER`, `RPT_TIME_INTERVAL_TYPE`, `RPT_TOTALS`, plus common fields). Missing returns `KLSTD 1186`. |
| `GetReportCommonData` | `{"lReportId": <int>}` | `{"PxgRetVal": {...}}` | Subset (`RPT_ID`, `RPT_TYPE`, `RPT_DN`, `RPT_GROUP_ID`, `RPT_CREATED`, `RPT_MODIFIED`, `RPT_EXTRA_DATA`). Missing returns `KLSTD 1186`. |
| `GetDefaultReportInfo` | `{"lReportType": <int>}` | `{"PxgRetVal": {...}}` | Template report with `RPT_ID: -1`. Unknown type returns `KLRPT 1521`. |
| `AddReport` | `{"pReportInfo": {...}}` | doc-sourced: `{"PxgRetVal": <int lReportId>}` | Mutating; not called. |
| `UpdateReport` | `{"lReportId": <int>, "pReportInfo": {...}}` | doc-sourced: `{}` | Mutating; not called. |
| `RemoveReport` | `{"lReportId": <int>}` | doc-sourced: `{}` | Destructive; not called. |
| `ExecuteReportAsync` | `{"lReportId": <int>, "pOptions": {...}}` | doc-sourced: `{"strRequestId": "<id>"}` | Non-`PxgRetVal` out-parameter; async job. |
| `ExecuteReportAsyncGetData` | `{"strRequestId": "<id>", "nChunkSize": <int>}` | `{"pXmlData": "<base64>|null", "nDataSizeRest": <int>, "pChartData": {...}|null}` | **Non-`PxgRetVal` out-parameter.** Unknown ID returns HTTP 200 with null fields and `nDataSizeRest: 0` (no error!). Deprecated. |
| `ExecuteReportAsyncCancel` | `{"strRequestId": "<id>"}` | `{}` | Idempotent on unknown ID. |
| `ExecuteReportAsyncCancelWaitingForSlaves` | `{"strRequestId": "<id>"}` | `{}` | Idempotent on unknown ID. |
| `CreateChartPNG` | `{"pChartData": {...}, "pOptions": {...}}` | doc-sourced: `{"pPngData": "<base64>"}` | Non-`PxgRetVal` out-parameter. |
| `GetConstantOutputForReportType` | `{"lReportType": <int>, "lXmlTargetType": <int>}` | `{"PxgRetVal": "<xsl stylesheet string>"}` | Live sizes: `lXmlTargetType=0` (HTML XSLT) ~78 KB, `lXmlTargetType=1` (Excel XML XSLT) ~20 KB. Invalid `lXmlTargetType=99` still returned 75 KB XSLT (no error). Unknown `lReportType` returns `KLRPT 1521`. |
| `RequestStatisticsData` | `{"pRequestParams": {...}}` | doc-sourced: `{"strRequestId": "<id>"}` | Deprecated; non-`PxgRetVal`. |
| `CancelStatisticsRequest` | `{"strRequestId": "<id>"}` | `{}` | Deprecated; idempotent on unknown ID. |
| `GetStatisticsData` | `{"strRequestId": "<id>"}` | doc-sourced: `{"pResultData": {...}}` | Deprecated; non-`PxgRetVal`; missing ID returns `KLSTD 1186`. |
| `CollectStatisticsAsync` | `{"pRequestParams": {...}}` | doc-sourced: `{"wstrRequestId": "<id>"}` | Note **`wstrRequestId`** (unlike deprecated `strRequestId`). |
| `CollectStatisticsAsyncCancel` | `{"wstrRequestId": "<id>"}` | `{}` | Idempotent on unknown ID. |
| `CollectStatisticsAsyncGetData` | `{"wstrRequestId": "<id>"}` | doc-sourced: `{"pResultData": {...}}` | Non-`PxgRetVal`; missing ID returns `KLSTD 1186`. |
| `GetFilterSettings` | `{"lReportType": <int>}` | `{"PxgRetVal": {}}` | Returns `{}` for types `0`, `1`, and `9999` (does not error on unknown type). |
| `ResetStatisticsData` | `{"pRequestParams": {...}}` | doc-sourced: `{}` | Mutating; not called. |
| `GetAvailableDashboards` | `{}` | `{"PxgRetVal": [<int>, ...]}` | `62` live dashboard IDs. |

## Integration caveats and `transport.go` allowlist

1. **Custom error modules:** Add `KLQRS` (`2401` = query not found) and `KLRPT` (`1521` = report type not found) to `errors.go` / telemetry module allowlist alongside `KLSTD`, `KLCONN`, `SPL`, `KLWAT`.
2. **Non-`PxgRetVal` top-level out-parameters:** `transport.go` currently requires `envelope.PxgRetVal` for non-void methods. The following W4 methods omit `PxgRetVal` and need raw-body or extended `Envelope` decoding:
   - `EventProcessingFactory.CreateEventProcessing` / `CreateEventProcessing2` / `CreateEventProcessingForHost` / `CreateEventProcessingForHost2` (`strIteratorId`)
   - `EventProcessing.GetRecordRange` (`pParamsEvents`)
   - `ReportManager.ExecuteReportAsync` (`strRequestId`)
   - `ReportManager.ExecuteReportAsyncGetData` (`pXmlData`, `nDataSizeRest`, `pChartData`)
   - `ReportManager.CreateChartPNG` (`pPngData`)
   - `ReportManager.RequestStatisticsData` (`strRequestId`)
   - `ReportManager.GetStatisticsData` (`pResultData`)
   - `ReportManager.CollectStatisticsAsync` (`wstrRequestId`)
   - `ReportManager.CollectStatisticsAsyncGetData` (`pResultData`)
3. **Mixed `PxgRetVal` + out-parameters:**
   - `ConEvents.Subscribe` (`PxgRetVal` + `nPeriod`)
   - `ConEvents.Retrieve` (`PxgRetVal` + `pEvents` + `nPeriod`)
   - `KillChain.GetByIDs` / `GetByIDs2` (`PxgRetVal` + `nResStatus`)
   - `HostGroup.FindIncidents` (`PxgRetVal` + `strAccessor`)
4. **Silent empty-array trap:** Never forward arbitrary caller field names to `EventProcessingFactory.CreateEventProcessing*` without validating against the allowlist of known KSC event attributes.
5. **Budget sizing:** `ReportManager.GetConstantOutputForReportType` returns ~78 KB per call; `EnumReports` returns ~23 KB; `GetReportTypeDetailedInfo` returns ~7 to 9 KB.
6. **Secret hygiene:** Redact SMTP/SMS passwords and SIEM tokens/keys if any appear inside `EventNotificationProperties.GetDefaultSettings` or `SiemExport.GetSiemSettings` (do not log raw settings payloads).

### Exact `transport.go` method allowlist entries

- **Safe replay (idempotent scalar/metadata reads):**
  - `ConEvents.IsServiceConsoleAvailable` (`PxgRetVal`)
  - `ConEvents.IsAnyServiceConsoleAvailable` (`PxgRetVal`)
  - `EventNotificationProperties.GetDefaultSettings` (`PxgRetVal`)
  - `EventNotificationProperties.GetNotificationLimits` (`PxgRetVal`)
  - `EventProcessing.GetRecordCount` (`PxgRetVal`)
  - `EventProcessing.GetRecordRange` (`out:pParamsEvents`)
  - `KillChain.GetByIDs` (`PxgRetVal+out:nResStatus`)
  - `KillChain.GetByIDs2` (`PxgRetVal+out:nResStatus`)
  - `SiemExport.GetSiemSettings` (`PxgRetVal`)
  - `SmsSenders.HasAllowedSenders` (`PxgRetVal`)
  - `SpamEvents.GetSpamList` (`PxgRetVal`)
  - `QueriesStorage.GetQueryIds` (`PxgRetVal`)
  - `QueriesStorage.GetQueries` (`PxgRetVal`)
  - `QueriesStorage.GetQuery` (`PxgRetVal`)
  - `QueriesStorage.ExportQuery` (`PxgRetVal`)
  - `ReportManager.EnumReportTypes` (`PxgRetVal`)
  - `ReportManager.GetReportTypeDetailedInfo` (`PxgRetVal`)
  - `ReportManager.EnumReports` (`PxgRetVal`)
  - `ReportManager.GetReportInfo` (`PxgRetVal`)
  - `ReportManager.GetDefaultReportInfo` (`PxgRetVal`)
  - `ReportManager.GetReportIds` (`PxgRetVal`)
  - `ReportManager.GetReportCommonData` (`PxgRetVal`)
  - `ReportManager.GetConstantOutputForReportType` (`PxgRetVal`)
  - `ReportManager.GetFilterSettings` (`PxgRetVal`)
  - `ReportManager.GetAvailableDashboards` (`PxgRetVal`)
  - `ReportManager.CreateChartPNG` (`out:pPngData`)
- **Replay-unsafe (handle creation, stateful poll, async action, cancel/release, or mutation):**
  - `ConEvents.Subscribe` (`PxgRetVal+out:nPeriod`)
  - `ConEvents.UnSubscribe` (`void`)
  - `ConEvents.Retrieve` (`PxgRetVal+out:pEvents,nPeriod`)
  - `EventNotificationProperties.SetDefaultSettings` (`void`)
  - `EventNotificationProperties.TestNotification` (`void`)
  - `EventNotificationProperties.SetNotificationLimits` (`void`)
  - `EventProcessing.InitiateDelete` (`void`)
  - `EventProcessing.CancelDelete` (`void`)
  - `EventProcessing.ReleaseIterator` (`void`)
  - `EventProcessingFactory.CreateEventProcessing` (`out:strIteratorId`)
  - `EventProcessingFactory.CreateEventProcessing2` (`out:strIteratorId`)
  - `EventProcessingFactory.CreateEventProcessingForHost` (`out:strIteratorId`)
  - `EventProcessingFactory.CreateEventProcessingForHost2` (`out:strIteratorId`)
  - `SiemExport.SetSiemSettings` (`void`)
  - `SiemExport.TestSiemSettings` (`void`)
  - `SmsSenders.AllowSenders` (`void`)
  - `SpamEvents.RemoveFromSpamList` (`void`)
  - `SpamEvents.AddToExclusion` (`void`)
  - `SpamEvents.RemoveFromExclusion` (`void`)
  - `HostGroup.FindIncidents` (`PxgRetVal+out:strAccessor`)
  - `HostGroup.AddIncident` (`PxgRetVal`)
  - `HostGroup.UpdateIncident` (`void`)
  - `HostGroup.DeleteIncident` (`void`)
  - `QueriesStorage.AddQuery` (`PxgRetVal`)
  - `QueriesStorage.UpdateQuery` (`void`)
  - `QueriesStorage.DeleteQuery` (`void`)
  - `QueriesStorage.ImportQuery` (`PxgRetVal`)
  - `ReportManager.AddReport` (`PxgRetVal`)
  - `ReportManager.UpdateReport` (`void`)
  - `ReportManager.RemoveReport` (`void`)
  - `ReportManager.ExecuteReportAsync` (`out:strRequestId`)
  - `ReportManager.ExecuteReportAsyncGetData` (`out:pXmlData,nDataSizeRest,pChartData`)
  - `ReportManager.ExecuteReportAsyncCancel` (`void`)
  - `ReportManager.ExecuteReportAsyncCancelWaitingForSlaves` (`void`)
  - `ReportManager.RequestStatisticsData` (`out:strRequestId`)
  - `ReportManager.CancelStatisticsRequest` (`void`)
  - `ReportManager.GetStatisticsData` (`out:pResultData`)
  - `ReportManager.CollectStatisticsAsync` (`out:wstrRequestId`)
  - `ReportManager.CollectStatisticsAsyncCancel` (`void`)
  - `ReportManager.CollectStatisticsAsyncGetData` (`out:pResultData`)
  - `ReportManager.ResetStatisticsData` (`void`)
