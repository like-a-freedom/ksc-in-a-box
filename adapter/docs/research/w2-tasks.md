# W2 Tasks Live Probe: `GroupTaskControlApi`, `HostTasks`, and `Tasks`

26 December 2026 · Read-only live probe against `kscl17-server-1` (`https://ksc.localhost:13299`, KSC Linux `17.0.0.3992`)

## Scope and lab state

- **Strictly read-only** calls plus `Limits.IsMethodPresent` were executed against `kscl17-server-1`. No tasks were created, modified, run, suspended, resumed, cancelled, restored, imported, or deleted.
- Mutating methods and credential helpers (`RestoreTaskFromRevision`, `ImportTask`, `CommitImportedTask`, `HostTasks.AddTask`, `HostTasks.UpdateTask`, `HostTasks.DeleteTask`, `HostTasks.SetTaskStartEvent`, `Tasks.RunTask`, `Tasks.SuspendTask`, `Tasks.ResumeTask`, `Tasks.CancelTask`, `Tasks.DeleteTask`, `Tasks.AddTask`, `Tasks.UpdateTask`, `Tasks.AddHostToTask`, `Tasks.ProtectPassword`, `Tasks.SetTaskStartEvent`, `Tasks.UpdateCredPasswords`, `Tasks.CancelUpdateCredPasswords`) were checked via `Limits.IsMethodPresent` only; their wire shapes below are **doc-sourced** from the KSC 17 Open API reference.
- Note on `GroupTaskControlApi.RequestStatistics`: it triggers a statistics refresh (ack-only `{}`), so we mark it `replayUnsafe: true` in the `transport.go` policy table even though `native-coverage.md` lists it under reads. It was invoked once on existing task `"100"` plus edge-case checks (`[]`, `["nonexistent-999"]`).
- Lab baseline during the probe:
  - `HostGroup.GroupIdGroups = 0`, `HostGroup.GroupIdUnassigned = 1`, `HostGroup.FindHosts` (with `KLGRP_FIND_FROM_CUR_VS_ONLY: true`) returned `0` hosts.
  - `Tasks.ResetTasksIterator` (`bGroupIdSignificant: false`, `bIncludeSupergroups: true`) returned **2 built-in server tasks**:
    - `"100"` (`DoUpdate`, `"Download updates to the Administration Server repository"`, `TASKID_PRODUCT_NAME: "1093"`, `TASKID_COMPONENT_NAME: "Updater"`, `GetTaskGroup: -1`, **1,255** history events)
    - `"102"` (`KLSRV_TSK_MAINTENANCE`, `"Administration Server maintenance"`, `TASKID_PRODUCT_NAME: "1093"`, `GetTaskGroup: -1`)
  - No group tasks (`ResolveTaskId("100")` returns `KLTSK 3702`) and no managed hosts (so `HostTasks.*` and task-status iterators had 0 host records; non-empty `HostTasks` and host-status row payloads are doc-sourced).

## `Limits.IsMethodPresent` table (all 45 methods)

Request keys are `strClass` and `strMethod`. Control probes (`DoesNotExistProbe`) returned `{"PxgRetVal": false}` on all three classes and failed directly with `KLSTD 1194 / 0` (`Call <Class>.DoesNotExistProbe for the instance '' (listener '') does not exist (any more?)`).

All **45/45** W2 Tasks methods returned HTTP 200 `{"PxgRetVal": true}`:

| # | Class | Method | Class (R/C) | `IsMethodPresent` | Live Wire Check |
| --- | --- | --- | --- | --- | --- |
| 1 | `GroupTaskControlApi` | `ResetTasksIteratorForCluster` | R | `true` | live (`PxgRetVal` iterator ID; empty/missing `szwClusterId` -> `KLSTD 1187`) |
| 2 | `GroupTaskControlApi` | `RequestStatistics` | R* (trigger) | `true` | live (`{}` ack; `[]` and missing ID both `{}`) |
| 3 | `GroupTaskControlApi` | `GetTaskByRevision` | R | `true` | live (`(100,0)` returns full task data; `(100,1)` -> `KLSTD 1186`; `{}` -> `KLTSK 3702`) |
| 4 | `GroupTaskControlApi` | `RestoreTaskFromRevision` | C | `true` | presence-only (doc-sourced) |
| 5 | `GroupTaskControlApi` | `ExportTask` | R | `true` | live (`PxgRetVal` base64 SOAP XML, ~17.7 KB for task `"100"`) |
| 6 | `GroupTaskControlApi` | `ImportTask` | C | `true` | presence-only (doc-sourced) |
| 7 | `GroupTaskControlApi` | `CommitImportedTask` | C | `true` | presence-only (doc-sourced) |
| 8 | `HostTasks` | `ResetTasksIterator` | R | `true` | live error checks (`{}` -> `KLSTD 1187`, missing `strSrvObjId` -> `KLSTD 1186`) |
| 9 | `HostTasks` | `GetNextTask` | R | `true` | live error checks (`{}` -> `KLSTD 1187`, missing `strSrvObjId` -> `KLSTD 1186`) |
| 10 | `HostTasks` | `GetTaskData` | R | `true` | live error checks (`{}` -> `KLSTD 1187`, missing `strSrvObjId` -> `KLSTD 1186`) |
| 11 | `HostTasks` | `AddTask` | C | `true` | presence-only (doc-sourced) |
| 12 | `HostTasks` | `UpdateTask` | C | `true` | presence-only (doc-sourced) |
| 13 | `HostTasks` | `DeleteTask` | C | `true` | presence-only (doc-sourced) |
| 14 | `HostTasks` | `SetTaskStartEvent` | C | `true` | presence-only (doc-sourced) |
| 15 | `HostTasks` | `GetTaskStartEvent` | R | `true` | live error checks (`{}` -> `KLSTD 1187`, missing `strSrvObjId` -> `KLSTD 1186`) |
| 16 | `Tasks` | `GetTask` | R | `true` | live (task `"100"`, `"102"`) |
| 17 | `Tasks` | `RunTask` | C | `true` | presence-only (doc-sourced) |
| 18 | `Tasks` | `SuspendTask` | C | `true` | presence-only (doc-sourced) |
| 19 | `Tasks` | `ResumeTask` | C | `true` | presence-only (doc-sourced) |
| 20 | `Tasks` | `CancelTask` | C | `true` | presence-only (doc-sourced) |
| 21 | `Tasks` | `GetTaskStatistics` | R | `true` | live (deprecated since KSC 15; same shape as `GetTaskStatistics2`) |
| 22 | `Tasks` | `GetTaskStatistics2` | R | `true` | live (task `"100"`) |
| 23 | `Tasks` | `GetTaskHistory` | R | `true` | live (`strIteratorId` -> 1,255 events via `EventProcessing`) |
| 24 | `Tasks` | `DeleteTask` | C | `true` | presence-only (doc-sourced) |
| 25 | `Tasks` | `GetTaskData` | R | `true` | live (task `"100"`, ~5.5 KB) |
| 26 | `Tasks` | `AddTask` | C | `true` | presence-only (doc-sourced) |
| 27 | `Tasks` | `UpdateTask` | C | `true` | presence-only (doc-sourced) |
| 28 | `Tasks` | `AddHostToTask` | C | `true` | presence-only (doc-sourced) |
| 29 | `Tasks` | `ProtectPassword` | C | `true` | presence-only (doc-sourced; secret-handling) |
| 30 | `Tasks` | `SetTaskStartEvent` | C | `true` | presence-only (doc-sourced) |
| 31 | `Tasks` | `GetTaskStartEvent` | R | `true` | live (task `"100"`) |
| 32 | `Tasks` | `ResetHostIteratorForTaskStatus` | R | `true` | live (`strHostIteratorId`) |
| 33 | `Tasks` | `GetNextHostStatus` | R | `true` | live (`{"nActual": 0, "pHostStatus": {"statuses": []}, "PxgRetVal": false}`) |
| 34 | `Tasks` | `ResetHostIteratorForTaskStatusEx` | R | `true` | live (`strHostIteratorId`) |
| 35 | `Tasks` | `GetHostStatusRecordsCount` | R | `true` | live (`{"PxgRetVal": 0}`) |
| 36 | `Tasks` | `GetHostStatusRecordRange` | R | `true` | live (`{"pParHostStatus": null, "PxgRetVal": 0}`) |
| 37 | `Tasks` | `ReleaseHostStatusIterator` | R (cleanup) | `true` | live (`{}` ack; idempotent on unknown ID) |
| 38 | `Tasks` | `GetAllTasksOfHost` | R | `true` | live error checks (`{}` -> `KLSTD 1187`, missing host -> `KLSTD 1184`) |
| 39 | `Tasks` | `GetTaskGroup` | R | `true` | live (`{"PxgRetVal": -1}` for server tasks) |
| 40 | `Tasks` | `ResolveTaskId` | R | `true` | live (task `"100"` / missing / non-numeric -> `KLTSK 3702`) |
| 41 | `Tasks` | `ResetTasksIterator` | R | `true` | live (`strTaskIteratorId`) |
| 42 | `Tasks` | `GetNextTask` | R | `true` | live (`{"pTaskData": {...}}`, then `{"pTaskData": null}`) |
| 43 | `Tasks` | `ReleaseTasksIterator` | R (cleanup) | `true` | live (`{}` ack; idempotent on unknown ID) |
| 44 | `Tasks` | `UpdateCredPasswords` | C | `true` | presence-only (doc-sourced; async action + secret-handling) |
| 45 | `Tasks` | `CancelUpdateCredPasswords` | C | `true` | presence-only (doc-sourced) |

Caveat: `Limits.IsMethodPresent: true` does not prove a mutating method is fully implemented on Linux (e.g., W1.4c found `HWInvStorage.ExportHWInvStorage2` returning async `KLSTD 1194`). Mutating W2 methods must be exercised in an isolated lab test before exposing write routes.

## Observed error codes (all HTTP 200)

| Call | Module | Code / Subcode | Message / Behavior |
| --- | --- | --- | --- |
| `<Class>.DoesNotExistProbe {}` | `KLSTD` | `1194 / 0` | Control unimplemented method check (all 3 classes) |
| `GroupTaskControlApi.ResetTasksIteratorForCluster {}` / `szwClusterId: ""` | `KLSTD` | `1187 / 0` | `Bad parameter "szwClusterId"` |
| `GroupTaskControlApi.RequestStatistics {}` | `KLSTD` | `1187 / 0` | `Bad parameter "pTasksIds"` |
| `GroupTaskControlApi.RequestStatistics {"pTasksIds": "bad"}` | `KLSTD` | `1192 / 0` | `Impossible convert value 'pTasksIds' with type 'string' to 'array'` |
| `GroupTaskControlApi.GetTaskByRevision {}` | **`KLTSK`** | **`3702 / 0`** | `Group task with task storage id= not found.` |
| `GroupTaskControlApi.GetTaskByRevision {"nObjId": -1, "nRevision": 1}` | `KLSTD` | `1187 / 0` | `Bad parameter "nObjId"` |
| `GroupTaskControlApi.GetTaskByRevision {"nObjId": "abc", "nRevision": 1}` | `KLSTD` | `1192 / 0` | `Impossible convert value 'nObjId' with type 'string' to 'int64'` |
| `GroupTaskControlApi.GetTaskByRevision (100, 1)` / `(0, 1)` | `KLSTD` | `1186 / 0` | `Object not found` (note: revision `0` succeeded for task `100`!) |
| `GroupTaskControlApi.ExportTask {}` / `wstrTaskId: ""` | `KLSTD` | `1187 / 0` | `Bad parameter "wstrTaskId"` |
| `GroupTaskControlApi.ExportTask {"wstrTaskId": "nonexistent-task-id"}` | `KLSTD` | `1186 / 0` | `Task #0 was not found.` (non-numeric ID coerced to `0`) |
| `HostTasks.{ResetTasksIterator,GetNextTask,GetTaskData,GetTaskStartEvent} {}` | `KLSTD` | `1187 / 0` | `Bad parameter "strSrvObjId"` |
| `HostTasks.{ResetTasksIterator,GetNextTask,GetTaskData,GetTaskStartEvent}` (missing `strSrvObjId`) | `KLSTD` | `1186 / 0` | `Object "nonexistent-host-id" is absent` |
| `Tasks.{GetTask,GetTaskData,GetTaskStatistics,GetTaskStatistics2,GetTaskStartEvent,GetTaskHistory,ResetHostIteratorForTaskStatus,ResetHostIteratorForTaskStatusEx} {}` | `KLSTD` | `1187 / 0` | `Bad parameter "strTask"` |
| `Tasks.{GetTask,GetTaskData,GetTaskStatistics,GetTaskStatistics2,GetTaskStartEvent,GetTaskHistory,ResetHostIteratorForTaskStatus}` (missing `"99999999"`) | `KLSTD` | `1186 / 0` | `Task #99999999 was not found.` |
| `Tasks.GetTaskGroup {}` / wrong key `strTask` | `KLSTD` | `1187 / 0` | `Bad parameter "strTaskId"` (note: key is **`strTaskId`**, not `strTask`!) |
| `Tasks.GetTaskGroup {"strTaskId": "99999999"}` | `KLSTD` | `1186 / 0` | `Task #99999999 was not found.` |
| `Tasks.ResolveTaskId {}` | `KLSTD` | `1187 / 0` | `Bad parameter "strPrtsTaskId"` |
| `Tasks.ResolveTaskId` (`"100"` / `"99999999"` / `"abc"`) | **`KLTSK`** | **`3702 / 0`** | `Group task with task storage id=<id> not found.` |
| `Tasks.GetAllTasksOfHost {}` | `KLSTD` | `1187 / 0` | `Bad parameter "strHostName"` |
| `Tasks.GetAllTasksOfHost` (missing host) | **`KLSTD`** | **`1184 / 0`** | `Access denied` (oracle-safe response for unknown host!) |
| `Tasks.{GetNextHostStatus,GetHostStatusRecordsCount,GetHostStatusRecordRange,ReleaseHostStatusIterator} {}` | `KLSTD` | `1187 / 0` | `Bad parameter "strHostIteratorId"` |
| `Tasks.GetNextHostStatus` (missing iterator) | `KLSTD` | `1186 / 0` | `Object "nonexistent" is absent` |
| `Tasks.{GetNextTask,ReleaseTasksIterator} {}` | `KLSTD` | `1187 / 0` | `Bad parameter "strTaskIteratorId"` |
| `Tasks.GetNextTask` (missing iterator) | `KLSTD` | `1186 / 0` | `Object "nonexistent" is absent` |

Non-error edge behaviors worth preserving in decoders:
- `Tasks.GetHostStatusRecordsCount` on unknown iterator returns `{"PxgRetVal": 0}` (no error).
- `Tasks.GetHostStatusRecordRange` on unknown iterator returns `{"pParHostStatus": null, "PxgRetVal": 0}` (no error).
- `Tasks.ReleaseHostStatusIterator` and `Tasks.ReleaseTasksIterator` return `{}` on unknown IDs (idempotent cleanup).
- `GroupTaskControlApi.RequestStatistics` returns `{}` for `[]` and for unknown task IDs.
- `GroupTaskControlApi.ResetTasksIteratorForCluster` returns a valid iterator ID even for an unknown `szwClusterId`; release it via `Tasks.ReleaseTasksIterator`.

## Verified wire shapes and key quirks

### `GroupTaskControlApi`

- **`ResetTasksIteratorForCluster`**: request `{szwClusterId, szwProductName, szwVersion, szwComponentName, szwInstanceId, szwTaskName}` -> response `{"PxgRetVal": "<iteratorId>"}`.
- **`RequestStatistics`**: request `{"pTasksIds": ["100"]}` -> response `{}` (ack-only).
- **`GetTaskByRevision`**: request `{"nObjId": 100, "nRevision": 0}` -> response `{"PxgRetVal": {...task data...}}`. Note: revision `0` is accepted for reading the current task revision; `RestoreTaskFromRevision` docs state `nRevision` cannot be zero.
- **`RestoreTaskFromRevision`** (doc-sourced): request `{"nObjId": <long>, "nRevision": <int != 0>}` -> response `{}` (ack-only).
- **`ExportTask`**: request `{"wstrTaskId": "100"}` -> response `{"PxgRetVal": "<base64 SOAP XML>"}` (~17.7 KB for built-in task `100`; ensure byte budget handles exported task blobs).
- **`ImportTask`** (doc-sourced): request `{"pBlob": "<base64>", "pExtraData": {...}}` -> response `{"PxgRetVal": "<importId>", "pCommitInfo": {...}}` (multi-key raw envelope!). `pExtraData` uses `PRTS_TASK_GROUPID`, `HostList`, or `.HstQueryId`.
- **`CommitImportedTask`** (doc-sourced): request `{"wstrId": "<importId>", "bCommit": true|false}` -> response `{"PxgRetVal": "<newTaskId>"}` (or `""` when `bCommit: false`).

### `HostTasks`

All `HostTasks` methods take `strSrvObjId` (server-side host task accessor ID obtained via `HostGroup.GetHostTasks`).

- **`ResetTasksIterator`**: request `{strSrvObjId, strProductName, strVersion, strComponentName, strInstanceId, strTaskName}` -> doc-sourced response `{}` (ack-only; iterator is scoped to `strSrvObjId`).
- **`GetNextTask`**: request `{strSrvObjId}` -> doc-sourced response `{"pTaskData": {...}}` or `{"pTaskData": null}` (non-`PxgRetVal` top-level key!).
- **`GetTaskData`**: request `{strSrvObjId, strTask}` -> doc-sourced response `{"PxgRetVal": {...}}`.
- **`AddTask`** (doc-sourced): request `{strSrvObjId, pData}` -> response `{"PxgRetVal": "<taskId>"}`.
- **`UpdateTask`** (doc-sourced): request `{strSrvObjId, strTask, pData}` -> response `{}` (ack-only).
- **`DeleteTask`** (doc-sourced): request `{strSrvObjId, strTask}` -> response `{}` (ack-only).
- **`SetTaskStartEvent`** (doc-sourced): request `{strSrvObjId, strTask, pData}` -> response `{}` (ack-only).
- **`GetTaskStartEvent`**: request `{strSrvObjId, strTask}` -> doc-sourced response `{"PxgRetVal": {...}}`.

### `Tasks`

- **`GetTask`**: request `{"strTask": "100"}` -> live response:
  ```json
  {"PxgRetVal": {
    "DisplayName": "Download updates to the Administration Server repository",
    "PRTS_TASK_CREATION_DATE": {"type": "datetime", "value": "2026-12-18T07:39:29Z"},
    "TASKID_PRODUCT_NAME": "1093",
    "TASKID_VERSION": "[IP]",
    "TASK_NAME": "DoUpdate",
    "TASK_UNIQUE_ID": "100"
  }}
  ```
- **`GetTaskData`**: request `{"strTask": "100"}` -> live `{"PxgRetVal": {...}}` (~5.5 KB for `DoUpdate`), containing `EVENT_TYPE`, `FILTER_EVENTS_*`, `TASKID_*`, `TASKSCH_*`, `TASK_ADDITIONAL_PARAMS`, `TASK_CLASS_ID`, `TASK_DEL_AFTER_RUN_FLAG`, `TASK_INFO_PARAMS`, `TASK_LAST_EXEC_TIME`, `TASK_LAST_EXEC_TIME_SEC`, `TASK_MAX_EXEC_TIME`, `TASK_NAME`, `TASK_PREP_START`, `TASK_PRIORITY`, `TASK_START_DELTA`, `TASK_UNIQUE_ID`.
- **`GetTaskStatistics`** (deprecated since KSC 15) & **`GetTaskStatistics2`**: request `{"strTask": "100"}` -> live response:
  ```json
  {"PxgRetVal": {
    "1": 0, "2": 0, "4": 1, "8": 0, "16": 0, "32": 0, "64": 0,
    "GNRL_COMPLETED_PERCENT": 100,
    "KLTSK_NEED_RBT_CNT": 0
  }}
  ```
  Optional doc-sourced keys: `KLTSK_VIRT_PRGS` (bool), `KLTSK_ERR_REASONS_CNT` (params map).
- **`GetTaskStartEvent`**: request `{"strTask": "100"}` -> live response:
  ```json
  {"PxgRetVal": {
    "EVENT_TYPE": "PRTS_EVENT_NONE",
    "FILTER_EVENTS_COMPONENT_NAME": "",
    "FILTER_EVENTS_INSTANCE_ID": "",
    "FILTER_EVENTS_PRODUCT_NAME": "",
    "FILTER_EVENTS_VERSION": ""
  }}
  ```
- **`GetTaskGroup`**: request `{"strTaskId": "100"}` (NOT `strTask`!) -> live `{"PxgRetVal": -1}` for server tasks.
- **`ResolveTaskId`**: request `{"strPrtsTaskId": "..."}` -> doc-sourced `{"PxgRetVal": "<taskId>"}`; live returned `KLTSK 3702` for non-group task `"100"`.
- **`GetAllTasksOfHost`**: request `{"strDomainName": "...", "strHostName": "..."}` -> doc-sourced `{"PxgRetVal": ["..."]}`.
- **`GetTaskHistory`**: request `{"strTask": "100", "pFields2Return": [...], "pSortFields": [{"type": "params", "value": {"Name": "rise_time", "Asc": false}}], "strHostName": "", "pFilter": {}}` -> live `{"strIteratorId": "<id>"}` (non-`PxgRetVal`!).
  - **Silent unknown-field quirk:** passing an invalid event field name (e.g. `"descr"`) causes `EventProcessing.GetRecordCount` to return `1255` while `EventProcessing.GetRecordRange` silently returns `{"pParamsEvents": {"KLEVP_EVENT_RANGE_ARRAY": []}}` with no error!
  - Valid fields verified live: `event_id`, `event_type`, `rise_time`, `task_display_name`.
  - `EventProcessing.GetRecordRange` takes inclusive `nStart` and `nEnd` (`0..1` returned 2 records).
  - Always release the handle with `EventProcessing.ReleaseIterator`.
- **`ResetTasksIterator`**: request `{nGroupId, bGroupIdSignificant, strProductName, strVersion, strComponentName, strInstanceId, strTaskName, bIncludeSupergroups}` -> live `{"strTaskIteratorId": "<id>"}` (non-`PxgRetVal`!). Also accepts `{}` on live server.
- **`GetNextTask`**: request `{"strTaskIteratorId": "<id>"}` -> live `{"pTaskData": {...}}`, then `{"pTaskData": null}` at exhaustion (non-`PxgRetVal`!).
- **`ReleaseTasksIterator`**: request `{"strTaskIteratorId": "<id>"}` -> live `{}` (ack-only, idempotent).
- **`ResetHostIteratorForTaskStatus`**: request `{strTask, pFields2Return, nHostStateMask, nLifetime}` -> live `{"strHostIteratorId": "<id>"}` (non-`PxgRetVal`!).
- **`ResetHostIteratorForTaskStatusEx`**: request `{strTask, pFields2Return, pFields2Order, nHostStateMask, nLifetime}` -> live `{"strHostIteratorId": "<id>"}` (non-`PxgRetVal`!).
- **`GetHostStatusRecordsCount`**: request `{"strHostIteratorId": "<id>"}` -> live `{"PxgRetVal": 0}`.
- **`GetHostStatusRecordRange`**: request `{"strHostIteratorId": "<id>", "nStart": 0, "nEnd": 10}` -> live `{"pParHostStatus": null, "PxgRetVal": 0}` (when non-empty, `pParHostStatus` contains `{"statuses": [...]}` per docs).
- **`GetNextHostStatus`**: request `{"strHostIteratorId": "<id>", "nCount": 10}` -> live `{"nActual": 0, "pHostStatus": {"statuses": []}, "PxgRetVal": false}` (multi-key raw envelope!).
- **`ReleaseHostStatusIterator`**: request `{"strHostIteratorId": "<id>"}` -> live `{}` (ack-only, idempotent).
- **Mutating/lifecycle methods (doc-sourced):**
  - `RunTask`, `SuspendTask`, `ResumeTask`, `CancelTask`, `DeleteTask`: request `{"strTask": "<id>"}` -> `{}` (ack-only).
  - `AddTask`: request `{"pData": {...}}` -> `{"PxgRetVal": "<taskId>"}`.
  - `UpdateTask`: request `{"strTask": "<id>", "pData": {...}}` -> `{}` (ack-only).
  - `AddHostToTask`: request `{"strTask": "<id>", "strHostName": "<host>"}` -> `{}` (ack-only).
  - `SetTaskStartEvent`: request `{"strTask": "<id>", "pData": {...}}` -> `{}` (ack-only).
  - `ProtectPassword`: request `{"strPassword": "<secret>"}` -> `{"PxgRetVal": "<base64>"}`. **Never log request or response.**
  - `UpdateCredPasswords`: request `{"wstrUser": "...", "wstrPass": "<secret>", "wstrOldPass": "<secret>", "pActions": [...]}` -> `{"PxgRetVal": "<actionRequestId>"}` (poll via `AsyncActionStateChecker.CheckActionState` for `PRTS_TASK_RESULTS`). **Never log request.**
  - `CancelUpdateCredPasswords`: request `{"wstrRequestId": "<actionRequestId>"}` -> `{}` (ack-only).

## `registry.go` / `transport.go` allowlist entries (all 45 methods)

Flag legend (matching `methodPolicy` in `adapter/internal/kscapi/registry.go`):
- `replayUnsafe: false`: safe to replay once after confirmed `AuthSessionExpired` (pure scalar/metadata reads with no server-side handle creation or side effects).
- `replayUnsafe: true`: must **not** be replayed automatically (mutating calls, triggers, iterator allocators, iterator next-step mutators, cleanup acks, secret protectors).
- `ackOnly`: expects strictly empty JSON object `{}` (`emptyAcknowledgement(body)`).
- `allowNull`: passes envelope to `rpc.decode` even when `PxgRetVal` is empty or `null`.
- `rawDecode`: calls `rpc.decodeRaw(body)` for non-`PxgRetVal` or multi-key out-parameter envelopes (`strTaskIteratorId`, `strHostIteratorId`, `strIteratorId`, `pTaskData`, `pCommitInfo`, `pHostStatus`, `pParHostStatus`).

Note: `w2TaskMethodPolicies()` in `adapter/internal/kscapi/w2_tasks.go` returns `map[string]methodPolicy` encoding this exact table and is asserted complete (45 unique methods) by unit tests.

| Method path | `replayUnsafe` | `ackOnly` | `allowNull` | `rawDecode` | Notes |
| --- | --- | --- | --- | --- | --- |
| `/api/v1.0/GroupTaskControlApi.ResetTasksIteratorForCluster` | `true` | `false` | `false` | `false` | allocates iterator in `PxgRetVal` |
| `/api/v1.0/GroupTaskControlApi.RequestStatistics` | `true` | `true` | `false` | `false` | triggers stats collection; returns `{}` |
| `/api/v1.0/GroupTaskControlApi.GetTaskByRevision` | `false` | `false` | `false` | `false` | scalar read; `PxgRetVal` params |
| `/api/v1.0/GroupTaskControlApi.RestoreTaskFromRevision` | `true` | `true` | `false` | `false` | rolls back task; returns `{}` |
| `/api/v1.0/GroupTaskControlApi.ExportTask` | `false` | `false` | `false` | `false` | read; `PxgRetVal` base64 XML |
| `/api/v1.0/GroupTaskControlApi.ImportTask` | `true` | `false` | `false` | `true` | creates staged import; `PxgRetVal` + `pCommitInfo` |
| `/api/v1.0/GroupTaskControlApi.CommitImportedTask` | `true` | `false` | `false` | `false` | commits/cancels import; `PxgRetVal` string |
| `/api/v1.0/HostTasks.ResetTasksIterator` | `true` | `true` | `false` | `false` | mutates host iterator state; `{}` |
| `/api/v1.0/HostTasks.GetNextTask` | `true` | `false` | `true` | `true` | advances iterator; `pTaskData` or `null` |
| `/api/v1.0/HostTasks.GetTaskData` | `false` | `false` | `false` | `false` | read; `PxgRetVal` params |
| `/api/v1.0/HostTasks.AddTask` | `true` | `false` | `false` | `false` | creates host task; `PxgRetVal` task ID |
| `/api/v1.0/HostTasks.UpdateTask` | `true` | `true` | `false` | `false` | updates host task; `{}` |
| `/api/v1.0/HostTasks.DeleteTask` | `true` | `true` | `false` | `false` | deletes host task; `{}` |
| `/api/v1.0/HostTasks.SetTaskStartEvent` | `true` | `true` | `false` | `false` | updates start event; `{}` |
| `/api/v1.0/HostTasks.GetTaskStartEvent` | `false` | `false` | `false` | `false` | read; `PxgRetVal` params |
| `/api/v1.0/Tasks.GetTask` | `false` | `false` | `false` | `false` | read; `PxgRetVal` params |
| `/api/v1.0/Tasks.RunTask` | `true` | `true` | `false` | `false` | starts task; `{}` |
| `/api/v1.0/Tasks.SuspendTask` | `true` | `true` | `false` | `false` | suspends task; `{}` |
| `/api/v1.0/Tasks.ResumeTask` | `true` | `true` | `false` | `false` | resumes task; `{}` |
| `/api/v1.0/Tasks.CancelTask` | `true` | `true` | `false` | `false` | cancels task; `{}` |
| `/api/v1.0/Tasks.GetTaskStatistics` | `false` | `false` | `false` | `false` | deprecated read; `PxgRetVal` params |
| `/api/v1.0/Tasks.GetTaskStatistics2` | `false` | `false` | `false` | `false` | read; `PxgRetVal` params |
| `/api/v1.0/Tasks.GetTaskHistory` | `true` | `false` | `false` | `true` | allocates event iterator in `strIteratorId` |
| `/api/v1.0/Tasks.DeleteTask` | `true` | `true` | `false` | `false` | deletes task; `{}` |
| `/api/v1.0/Tasks.GetTaskData` | `false` | `false` | `false` | `false` | read; `PxgRetVal` params |
| `/api/v1.0/Tasks.AddTask` | `true` | `false` | `false` | `false` | creates task; `PxgRetVal` task ID |
| `/api/v1.0/Tasks.UpdateTask` | `true` | `true` | `false` | `false` | updates task; `{}` |
| `/api/v1.0/Tasks.AddHostToTask` | `true` | `true` | `false` | `false` | adds host to task; `{}` |
| `/api/v1.0/Tasks.ProtectPassword` | `true` | `false` | `false` | `false` | encrypts password; `PxgRetVal` base64 |
| `/api/v1.0/Tasks.SetTaskStartEvent` | `true` | `true` | `false` | `false` | updates start event; `{}` |
| `/api/v1.0/Tasks.GetTaskStartEvent` | `false` | `false` | `false` | `false` | read; `PxgRetVal` params |
| `/api/v1.0/Tasks.ResetHostIteratorForTaskStatus` | `true` | `false` | `false` | `true` | allocates iterator in `strHostIteratorId` |
| `/api/v1.0/Tasks.GetNextHostStatus` | `true` | `false` | `false` | `true` | advances iterator; `PxgRetVal` + `nActual` + `pHostStatus` |
| `/api/v1.0/Tasks.ResetHostIteratorForTaskStatusEx` | `true` | `false` | `false` | `true` | allocates iterator in `strHostIteratorId` |
| `/api/v1.0/Tasks.GetHostStatusRecordsCount` | `false` | `false` | `false` | `false` | read on existing handle; `PxgRetVal` int |
| `/api/v1.0/Tasks.GetHostStatusRecordRange` | `false` | `false` | `true` | `true` | read on existing handle; `PxgRetVal` + `pParHostStatus` (nullable) |
| `/api/v1.0/Tasks.ReleaseHostStatusIterator` | `true` | `true` | `false` | `false` | releases iterator; `{}` (idempotent) |
| `/api/v1.0/Tasks.GetAllTasksOfHost` | `false` | `false` | `false` | `false` | read; `PxgRetVal` string array |
| `/api/v1.0/Tasks.GetTaskGroup` | `false` | `false` | `false` | `false` | read; `PxgRetVal` int (`-1` for server task) |
| `/api/v1.0/Tasks.ResolveTaskId` | `false` | `false` | `false` | `false` | read; `PxgRetVal` string |
| `/api/v1.0/Tasks.ResetTasksIterator` | `true` | `false` | `false` | `true` | allocates iterator in `strTaskIteratorId` |
| `/api/v1.0/Tasks.GetNextTask` | `true` | `false` | `true` | `true` | advances iterator; `pTaskData` or `null` |
| `/api/v1.0/Tasks.ReleaseTasksIterator` | `true` | `true` | `false` | `false` | releases iterator; `{}` (idempotent) |
| `/api/v1.0/Tasks.UpdateCredPasswords` | `true` | `false` | `false` | `false` | async cred update; `PxgRetVal` request ID |
| `/api/v1.0/Tasks.CancelUpdateCredPasswords` | `true` | `true` | `false` | `false` | cancels async cred update; `{}` |

## Integration caveats for root

1. **Extend `errors.go` / `telemetry` module allowlist:** `telemetry.go` / `transport.go` currently buckets native error modules to `KLSTD`, `KLCONN`, `SPL`, `KLWAT`, or `other`. Task lookups (`Tasks.ResolveTaskId`, `GroupTaskControlApi.GetTaskByRevision {}`) return **`KLTSK 3702`**. Map `KLTSK 3702` to not-found in domain handlers (and consider adding `KLTSK` to the telemetry module switch).
2. **`rawDecode` decoding:** Nine methods carry required output outside `PxgRetVal` (`strTaskIteratorId`, `strHostIteratorId`, `strIteratorId`, `pTaskData`, `pCommitInfo`, `pHostStatus`, `pParHostStatus`). Wire them with `rawDecode: true` in `registry.go` (`registerMethodPolicies(w2TaskMethodPolicies())`) so `decodeRaw(body)` receives the full JSON object.
3. **Secret hygiene:** `Tasks.ProtectPassword` and `Tasks.UpdateCredPasswords` handle plaintext credentials and protected password blobs. `w2_tasks.go` marks password fields `json:"-"` and redacts `String()` / `GoString()`. Never log payloads or responses for either method.
4. **Budget sizing:** `GroupTaskControlApi.ExportTask` returned ~17.7 KB base64 for built-in task `100`; complex tasks can be larger. `Tasks.GetTaskData` returned ~5.5 KB for `DoUpdate`. Size operation byte budgets accordingly.
5. **History field validation:** Because `Tasks.GetTaskHistory` silently yields an empty range when `pFields2Return` contains an unknown field name (while `GetRecordCount` still returns the full count!), the HTTP adapter should validate requested history fields against an allowlist.
6. **Note on `GetHostStatusRecordsCount` / `GetHostStatusRecordRange` replay safety:** Although listed `replayUnsafe: false` above for policy consistency with scalar reads, an iterator handle (`strHostIteratorId`) is session-bound; replaying after session expiry on the *old* handle will just return `0` / `null` (not fail loudly!). Root integration should enforce session pinning while any iterator handle is open, matching `ChunkAccessor` semantics.
