# W1.4c Inventory Live Probe: `HWInvStorage`, `InventoryApi`, and `DpeKeyService`

26 December 2026 · Read-only live probe against `kscl17-server-1` (`https://ksc.localhost:13299`, KSC Linux `17.0.0.3992`)

## Scope and lab state

- Only read-only methods were called (plus `HWInvStorage.ExportHWInvStorage2` paired immediately with `AsyncActionStateChecker.CheckActionState`, `HWInvStorage.ExportHWInvStorageGetData`, and `HWInvStorage.ExportHWInvStorageCancel`, with no database mutations).
- Mutating methods (`AddHWInvObject`, `SetHWInvObject`, `DelHWInvObject`, `DelHWInvObject2`, `SetWriteOffFlag`, `SetWriteOffFlag2`, `SetCorpFlag2`, `SetProcessingRules`, `ImportHWInvStorage2`, `ImportHWInvStorageCancel`, `ImportHWInvStorageSetData`, `AddDynColumn`, `DelDynColumn`, `SetObservedApps`, `DeleteUninstalledApps`) were checked only via `Limits.IsMethodPresent`.
- Lab baseline during the probe: `GroupIdGroups = 0`, `GroupIdUnassigned = 1`, `HostGroup.FindHosts` returned `0` hosts across all, managed, and unassigned groups. Hardware inventory objects, software inventory products/patches, observed apps, dynamic columns, processing rules, and removed-host FDE device records were all empty. Only `InventoryApi.GetSrvCompetitorIniFileInfoList` returned populated records (2,363 entries).
- Non-empty row schemas for empty tables below are therefore marked **doc-sourced** rather than live-sampled.

## `Limits.IsMethodPresent` parameter note and results

- Request key is **`strClass`** and **`strMethod`** (not `strClassName` or `strMethodName`). Passing wrong key names returns HTTP 200 with `KLSTD 1187` (`Bad parameter "strClass"` / `Bad parameter "strMethod"`).
- Control probe (`DoesNotExistProbe`) returned `{"PxgRetVal": false}` on all three classes.
- All **19** `HWInvStorage` methods, all **8** `InventoryApi` methods, and both **2** `DpeKeyService` methods returned `{"PxgRetVal": true}` in `Limits.IsMethodPresent`.
- **Important caveat:** `Limits.IsMethodPresent: true` does **not** guarantee the method is implemented on KSC Linux `17.0.0.3992`. See `ExportHWInvStorage2` below.

## `KLSTD 1194` (unimplemented) vs real error codes

Control calls to nonexistent methods returned HTTP 200 with `KLSTD 1194`:

| Call | HTTP | Module | Code / Subcode | Meaning |
| --- | --- | --- | --- | --- |
| `HWInvStorage.DoesNotExistProbe {}` | 200 | `KLSTD` | `1194 / 0` | Method does not exist (unimplemented control) |
| `InventoryApi.DoesNotExistProbe {}` | 200 | `KLSTD` | `1194 / 0` | Method does not exist (unimplemented control) |
| `DpeKeyService.DoesNotExistProbe {}` | 200 | `KLSTD` | `1194 / 0` | Method does not exist (unimplemented control) |
| `HWInvStorage.ExportHWInvStorage2` (`{}`, `eExportType: 0`, `1`, `99`) | 200 | `KLSTD` | `1194 / 0` (async) | **Unimplemented on Linux!** Fails inside `CheckActionState` `pStateData.KLBLAG_ERROR_INFO.value` (`Function is not implemented`) |

Real validation and not-found error codes observed (all HTTP 200):

| Call | Module | Code / Subcode | Trigger |
| --- | --- | --- | --- |
| `HWInvStorage.GetHWInvObject {}` | `KLSTD` | `1187 / 0` | Missing `nObjId` (`Bad parameter "nObjId"`) |
| `HWInvStorage.GetHWInvObject {"nObjId": 0}` / `-1` / `2147483648` | `KLSTD` | `1187 / 0` | `nObjId` out of signed 32-bit positive range `[1, 2147483647]` |
| `HWInvStorage.GetHWInvObject {"nObjId": "abc"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `int`) |
| `HWInvStorage.GetHWInvObject {"nObjId": 1}` / `999999` / `2147483647` | `KLSTD` | `1186 / 0` | `Object not found` (valid lookup against empty store) |
| `HWInvStorage.ExportHWInvStorage2 {"eExportType": "xml"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `int`) |
| `HWInvStorage.ExportHWInvStorageGetData {}` | `KLSTD` | `1187 / 0` | Missing `wstrAsyncId` (error message says `Bad parameter "wstrRequestId"`) |
| `HWInvStorage.ExportHWInvStorageGetData {"wstrRequestId": ...}` | `KLSTD` | `1187 / 0` | Wire key must be `wstrAsyncId`, not `wstrRequestId` |
| `HWInvStorage.ExportHWInvStorageGetData {"wstrAsyncId": "missing", "nGetDataSize": 0}` / `-1` | `KLSTD` | `1187 / 0` | `nGetDataSize` must be positive (`> 0`) |
| `HWInvStorage.ExportHWInvStorageGetData {"wstrAsyncId": "missing", "nGetDataSize": 1024}` | `KLSTD` | `1186 / 0` | `Object "missing" is absent` |
| `HWInvStorage.ExportHWInvStorageGetData` after failed `ExportHWInvStorage2` | `KLSTD` | `1195 / 0` | `Resource is unavailable` (masks the underlying async `KLSTD 1194`) |
| `HWInvStorage.ExportHWInvStorageCancel {}` / `{"wstrAsyncId": ""}` | `KLSTD` | `1187 / 0` | Missing/empty `wstrAsyncId` (message says `Bad parameter "wstrRequestId"`) |
| `HWInvStorage.ExportHWInvStorageCancel {"wstrRequestId": ...}` | `KLSTD` | `1187 / 0` | Wire key must be `wstrAsyncId`, not `wstrRequestId` |
| `InventoryApi.GetInvProductsList {"pParams": "bad"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `params`) |
| `InventoryApi.GetInvPatchesList {"pParams": "bad"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `params`) |
| `InventoryApi.GetObservedApps {"pParams": "bad"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `params`) |
| `InventoryApi.GetSrvCompetitorIniFileInfoList {"wstrType": 123}` | `KLSTD` | `1192 / 0` | Type conversion error (`uint` to `string`) |
| `InventoryApi.GetSrvCompetitorIniFileInfoList {"wstrType": "detect-only", "pParams": "bad"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `params`) |
| `InventoryApi.GetHostInvProducts {}` / `{"szwHostId": ""}` | `KLSTD` | `1187 / 0` | Missing/empty `szwHostId` |
| `InventoryApi.GetHostInvProducts {"szwHostId": "nonexistent-host"}` | `KLSTD` | `1186 / 0` | `Object not found` |
| `InventoryApi.GetHostInvPatches {}` / `{"szwHostId": ""}` | `KLSTD` | `1187 / 0` | Missing/empty `szwHostId` |
| `InventoryApi.GetHostInvPatches {"szwHostId": "nonexistent-host"}` | `KLSTD` | `1186 / 0` | `Object not found` |
| `DpeKeyService.GetDeviceKeys3 {}` / `{"wstrDeviceId": ""}` | `KLSTD` | `1187 / 0` | Missing/empty `wstrDeviceId` |
| `DpeKeyService.GetDeviceKeys3 {"wstrDeviceId": "nonexistent-device-id"}` | **`KLDPE`** | **`1186 / 0`** | Not found uses module **`KLDPE`** (not `KLSTD`!), empty message |

## Verified wire shapes

### `HWInvStorage`

| Method | Request payload | Live response envelope | Status & caveats |
| --- | --- | --- | --- |
| `HWInvStorage.EnumDynColumns` | `{}` | `{"arrDynColumnInfo": []}` | **Non-`PxgRetVal` top-level out-parameter!** Doc-sourced element keys: `DynColId` (string), `DynColName` (string). |
| `HWInvStorage.GetProcessingRules` | `{}` | `{"pRules": {"AutoCorporativeByType": []}}` | **Non-`PxgRetVal` top-level out-parameter!** `AutoCorporativeByType` is an array of object type integers (`0`..`7` per docs). |
| `HWInvStorage.GetHWInvObject` | `{"nObjId": <1..2147483647>}` | Missing: `KLSTD 1186`. Doc-sourced success key: `{"pObj": {...}}` (non-`PxgRetVal`!). | Live non-empty payload unverified (empty store). Doc-sourced `pObj` keys in [a00492.html](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00492.html). Note doc typo: `WriteOffDate` is labeled boolean in docs though its name is a date; handle carefully if ever decoded. |
| `HWInvStorage.ExportHWInvStorage2` | `{"eExportType": 0 \| 1}` (optional; `{}` also accepted) | `{"PxgRetVal": "<guid>"}`, then `CheckActionState` returns `bFinalized: true, bSuccededFinalized: false, lStateCode: -1` with `KLBLAG_ERROR_CODE: 1194` (`KLSTD`) | **Unimplemented on KSC Linux `17.0.0.3992`.** Both `0` (XML) and `1` (Excel XML), omitted `eExportType`, and invalid `99` all finalize immediately with `KLSTD 1194`. Do **not** expose export routes as working on Linux. |
| `HWInvStorage.ExportHWInvStorageGetData` | `{"wstrAsyncId": "<guid>", "nGetDataSize": <int>0>}` | Doc-sourced: `pChunk` (`binary`), `nGotDataSize` (`int`), `nDataSizeRest` (`int`). After failed export: `KLSTD 1195`. | Request key is `wstrAsyncId` even though missing-param error message says `wstrRequestId`. Unusable on Linux while `ExportHWInvStorage2` returns async `KLSTD 1194`. |
| `HWInvStorage.ExportHWInvStorageCancel` | `{"wstrAsyncId": "<guid>"}` | `{}` (empty acknowledgement, even for nonexistent non-empty GUID) | Idempotent on unknown non-empty GUID; rejects empty/missing `wstrAsyncId` with `KLSTD 1187` (error message says `wstrRequestId`). |

### `InventoryApi`

| Method | Request payload | Live response envelope | Status & caveats |
| --- | --- | --- | --- |
| `InventoryApi.GetInvProductsList` | `{}` or `{"pParams": {}}` | `{"PxgRetVal": {"GNRL_EA_PARAM_1": []}}` | **Doc mismatch:** KSC 17 docs ([a00568](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00568_af1b55b2b3e26e498dbf92178672ea101.html)) document `"KLEVP_EA_PARAM_1"`, but live KSC Linux `17.0.0.3992` returns **`"GNRL_EA_PARAM_1"`**. Decoder should accept `GNRL_EA_PARAM_1` (and reject if neither or both are present, or document `KLEVP_EA_PARAM_1` only if ever seen). Doc-sourced item fields in [a00200.html](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00200.html). |
| `InventoryApi.GetInvPatchesList` | `{}` or `{"pParams": {}}` | `{"PxgRetVal": {"GNRL_EA_PARAM_1": []}}` | Same **`GNRL_EA_PARAM_1`** vs documented `KLEVP_EA_PARAM_1` mismatch. Doc-sourced item fields in [a00201.html](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00201.html). |
| `InventoryApi.GetObservedApps` | `{}` or `{"pParams": {}}` | `{"PxgRetVal": []}` | Array of `ProductID` strings (doc-sourced element type). |
| `InventoryApi.GetSrvCompetitorIniFileInfoList` | `{"wstrType": "" \| "uninstall" \| "detect-only"}` (or `{}` for all; optional `"pParams": {}`) | `{"PxgRetVal": [{"type": "params", "value": {...}}, ...]}` | **Live-populated!** `wstrType: ""` or `{}` returned 2,363 items (~624 KB). `"uninstall"` returned 1,980 items (~524 KB). `"detect-only"` returned 383 items (~100 KB). Unknown strings (including `"cleaner"`) return `{"PxgRetVal": []}` (16 bytes, no error). Every live element had `type: "params"` and 5 string keys: `INIFILE_FILE_NAME`, `INIFILE_PRODUCT_NAME`, `INIFILE_TYPE`, plus **undocumented** `INIFILE_DETECT_MSI` (1,594 non-empty) and `INIFILE_DETECT_REGISTRY` (395 non-empty). |
| `InventoryApi.GetHostInvProducts` | `{"szwHostId": "<KLHST_WKS_HOSTNAME>"}` (optional `"pParams": {}`) | Missing host: `KLSTD 1186`. Doc-sourced success envelope: `{"PxgRetVal": {"GNRL_EA_PARAM_1" \| "KLEVP_EA_PARAM_1": [...]}}`. | Non-empty payload unverified (0 hosts). `szwHostId` must be `KLHST_WKS_HOSTNAME`, not DNS/FQDN/DN. |
| `InventoryApi.GetHostInvPatches` | `{"szwHostId": "<KLHST_WKS_HOSTNAME>"}` (optional `"pParams": {}`) | Missing host: `KLSTD 1186`. Doc-sourced success envelope: `{"PxgRetVal": {"GNRL_EA_PARAM_1" \| "KLEVP_EA_PARAM_1": [...]}}`. | Non-empty payload unverified (0 hosts). |

### `DpeKeyService`

| Method | Request payload | Live response envelope | Status & caveats |
| --- | --- | --- | --- |
| `DpeKeyService.GetDevicesInfoForRemovedHosts` | `{}` | `{"pInfos": []}` | **Non-`PxgRetVal` top-level out-parameter!** Doc-sourced fields in [a00414.html](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00414.html): `nFdeHostId`, `binDeviceId`, `wstrDeviceId`, `wstrName`, `wstrDescr`, `wstrSerialNum`, `nType`, `imgAdditionalData`, `dtCreation`, `imgKey` (encrypted key bytes). |
| `DpeKeyService.GetDeviceKeys3` | `{"wstrDeviceId": "<id>"}` | Missing device: `{"PxgError": {"module": "KLDPE", "code": 1186, "subcode": 0, "message": ""}}`. Doc-sourced success key: `{"pKeyInfos": [...]}` (non-`PxgRetVal`!). | **Sensitive material warning:** Per [a00543](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00543_a788b6e050b3353dce77ca7f0d5321c56.html), `GetDeviceKeys3` returns **decrypted** encryption keys (`dev_encFDEKey`). Never log or expose `dev_encFDEKey` / `imgKey` / `imgAdditionalData` in operational logs, error strings, or default device responses; gate behind explicit privileged capability and dedicated audit events if ever exposed. |

## Integration caveats for `transport.go` and `errors.go`

1. **Non-`PxgRetVal` out-parameter envelopes:** `transport.go`'s `decodeResponse` currently rejects HTTP 200 responses with empty `envelope.PxgRetVal` (unless explicitly listed like `MethodRemoveGroup`). Five read methods here omit `PxgRetVal` and return top-level out-parameters instead:
   - `HWInvStorage.EnumDynColumns` -> `arrDynColumnInfo`
   - `HWInvStorage.GetProcessingRules` -> `pRules`
   - `HWInvStorage.GetHWInvObject` -> `pObj` (doc-sourced)
   - `DpeKeyService.GetDevicesInfoForRemovedHosts` -> `pInfos`
   - `DpeKeyService.GetDeviceKeys3` -> `pKeyInfos` (doc-sourced)
   Either extend `Envelope` in `envelope.go` or allow custom raw-body decoding for those methods (note `decode(env)` currently only receives parsed `Envelope`, not raw `body`).
2. **Void acknowledgement method:** `HWInvStorage.ExportHWInvStorageCancel` returns `{}` (like `MethodChunkRelease` / `MethodEndSession`).
3. **`KLDPE 1186` for `ResourceUnavailable()`:** `errors.go` currently checks `native.Module == "KLSTD" && (Code == 1184 || Code == 1186)`. `DpeKeyService.GetDeviceKeys3` returns `Module: "KLDPE", Code: 1186` for an unknown device ID.
4. **Async `KLSTD 1194` detection:** `HWInvStorage.ExportHWInvStorage2` does not return `KLSTD 1194` synchronously; it returns an action GUID whose `CheckActionState` finalizes with `pStateData.KLBLAG_ERROR_INFO.value.KLBLAG_ERROR_CODE == 1194` and `KLBLAG_ERROR_MODULE == "KLSTD"`. Add a helper (`IsHWInvExportUnsupportedState`) matching the pattern of `IsGroupNotEmptyState` in `groups.go`.
5. **Budget sizing for `GetSrvCompetitorIniFileInfoList`:** An unfiltered call returns ~624 KB (`uninstall` ~524 KB, `detect-only` ~100 KB). Ensure the per-operation byte budget exceeds 1 MiB (e.g. `2 << 20`) if exposing this list, or require `wstrType` filtering.
6. **Secret hygiene for `DpeKeyService`:** `GetDeviceKeys3` returns decrypted key material; `GetDevicesInfoForRemovedHosts` returns encrypted key blobs. The Go decoder types should redact key fields in `String()` / `GoString()` and mark them `json:"-"` so accidental serialization/logging cannot leak keys.
