# W1.4a Tags and custom parameters on KSC Linux 17.0.0.3992

26 December 2026. Live probe against `kscl17-server-1` (`https://ksc.localhost:13299`, KSC Linux `17.0.0.3992`) covering `HostTagsApi`, `ListTags`, `HostTagsRulesApi`, and `CustomParams`.

Baseline state before and after testing: `0` hosts, `0` tags in `HostsTags` / `InventoryTags` / `UmdmDeviceTags`, `0` host tagging rules, and `CustomParams` disabled (`enabled: false`, `control_modes: 0`, `pParams: []`) for both Android (`1`) and iOS (`2`). All disposable objects (one host in Unassigned, tags, and tagging rules) were deleted and baseline counts re-verified.

## Summary of method parity (`KLSTD 1194` vs live behavior)

| Class | Method | URL path | Live status | `Limits.IsMethodPresent` | Notes |
| --- | --- | --- | --- | --- | --- |
| `HostTagsApi` | `GetHostTags` | `/api/v1.0/HostTagsApi.GetHostTags` | Implemented | `true` | Nonexistent host returns `KLSTD 1198` assertion failure. |
| `HostTagsApi` | `GetHostsTags` | `/api/v1.0/HostTagsApi.GetHostsTags` | Implemented | `true` | **CRASHES `kladminserver_srv`** on nonexistent host GUID (see Safety caveat below). |
| `ListTags` | `GetTags` | `/api/v1.0/<ListTagID>.ListTags.GetTags` | Implemented | `false` | Bare `ListTags.*` returns `KLSTD 1194`. Empty `pIdArray` returns `KLSTD 1187`. |
| `ListTags` | `SetTags` | `/api/v1.0/<ListTagID>.ListTags.SetTags` | Implemented | `false` | Requires `{"type":"params","value":{...}}` wrappers on both levels. |
| `ListTags` | `GetAllTags` | `/api/v1.0/<ListTagID>.ListTags.GetAllTags` | Implemented | `false` | Valid instances: `HostsTags`, `InventoryTags`, `UmdmDeviceTags`. |
| `ListTags` | `AddTag` | `/api/v1.0/<ListTagID>.ListTags.AddTag` | Implemented | `false` | Idempotent on duplicate; empty tag returns `KLSTD 1187`. |
| `ListTags` | `DeleteTags2` | `/api/v1.0/<ListTagID>.ListTags.DeleteTags2` | Implemented | `false` | Idempotent on empty array and missing tags. |
| `ListTags` | `RenameTag` | `/api/v1.0/<ListTagID>.ListTags.RenameTag` | Implemented | `false` | Missing source or existing target returns `KLSTD 1182` ("Unspecified error"). |
| `HostTagsRulesApi` | `UpdateRule` | `/api/v1.0/HostTagsRulesApi.UpdateRule` | Implemented | `true` | Requires both `KLHST_HTR_DN` and non-empty `KLHST_HTR_Query`. `KLHST_HTR_Custom` requires `type: "params"`. |
| `HostTagsRulesApi` | `DeleteRule` | `/api/v1.0/HostTagsRulesApi.DeleteRule` | Implemented | `true` | Idempotent on missing rule (`200 {}`). |
| `HostTagsRulesApi` | `GetRule` | `/api/v1.0/HostTagsRulesApi.GetRule` | Implemented | `true` | Returns `{"PxgRetVal":null}` when rule does not exist. |
| `HostTagsRulesApi` | `GetRules` | `/api/v1.0/HostTagsRulesApi.GetRules` | Implemented | `true` | Returns `{"PxgRetVal":null}` when no rules exist; empty field list returns all attributes. |
| `HostTagsRulesApi` | `ExecuteRule` | `/api/v1.0/HostTagsRulesApi.ExecuteRule` | Implemented | `true` | Returns top-level `wstrActionGuid` (not `strActionGuid`). Missing rule returns `KLSTD 1186`. |
| `HostTagsRulesApi` | `CancelAsyncAction` | `/api/v1.0/HostTagsRulesApi.CancelAsyncAction` | Implemented | `true` | Bogus GUID returns `200 {}` (silent no-op). |
| `CustomParams` | `GetSettingsAndParams` | `/api/v1.0/CustomParams.GetSettingsAndParams` | Implemented | `true` | Returns top-level `pSettings` and `pParams` (no `PxgRetVal`). |
| `CustomParams` | `SetSettingsAndParams` | `/api/v1.0/CustomParams.SetSettingsAndParams` | Implemented | `true` | Returns `KLCUSTOMPARAMS 3206` when `enabled: true` or `control_modes != 0`; silently drops `pParams` when both are zero. |
| `CustomParams` | `GetValues` | `/api/v1.0/CustomParams.GetValues` | Implemented | `true` | `nDeviceId: 0` returns `KLSTD 1187`; unknown positive ID returns `KLDB 1955`. |
| `CustomParams` | `SetValues` | `/api/v1.0/CustomParams.SetValues` | Implemented | `true` | `nDeviceId: 0` returns `KLSTD 1187`; unknown positive ID returns `KLDB 1955`. |

**Important probe caveat:** `Limits.IsMethodPresent` uses `{"strClass": ..., "strMethod": ...}` (not `wstrClass`/`wstrMethod`, which fails with `KLSTD 1187`). Even with the right keys, `Limits.IsMethodPresent` returns `{"PxgRetVal": false}` for both `ListTags` and `HostsTags.ListTags`, even though the instance-qualified endpoints work live.

## Critical safety caveat: `HostTagsApi.GetHostsTags` server crash

On KSC Linux `17.0.0.3992`, calling:

```json
POST /api/v1.0/HostTagsApi.GetHostsTags
{"pArrHostIds": ["00000000-0000-0000-0000-000000000000"], "pParams": {}}
```

terminated the `kladminserver_srv` (`klserver`) process immediately, dropping the TLS connection (`RemoteDisconnected` followed by `ConnectionResetError`). `systemctl show kladminserver_srv -p NRestarts` incremented from `0` to `1` as systemd restarted the daemon.

By contrast:
- `HostTagsApi.GetHostTags` with the same nonexistent GUID returned HTTP `200` with `PxgError`: `module: "KLSTD", code: 1198, subcode: 0, message: 'Assertion "lHost > 0" failed'`.
- `HostTagsApi.GetHostsTags` with an empty array `[]` returned HTTP `200` `{"PxgRetVal":[]}`.

**Adapter requirement:** Before exposing or calling `HostTagsApi.GetHostTags` or `HostTagsApi.GetHostsTags`, the adapter must resolve and confirm every host ID exists on the current Administration Server (for example via `HostGroup.GetHostInfo` or `HostGroup.FindHosts`). Never forward unverified client-supplied GUIDs to `HostTagsApi.GetHostsTags`.

## Documented and observed wire shapes

### 1. `HostTagsApi`

Sources: [HostTagsApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00562.html), [GetHostTags](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00562_a3b333df34dd432c9371226498c24f8d6.html), [GetHostsTags](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00562_af08006a4ec23fff35bba3caec2c77491.html).

Request (`GetHostTags`):
```json
{"szwHostId": "<host-guid>", "pParams": {}}
```

Request (`GetHostsTags`):
```json
{"pArrHostIds": ["<host-guid>"], "pParams": {}}
```

Observed response (`GetHostTags` on host with manual tags):
```json
{"PxgRetVal": [{"type": "params", "value": {"KLHST_TagValue": "tag-a"}}, {"type": "params", "value": {"KLHST_TagValue": "tag-b"}}]}
```

Observed response (`GetHostTags` on host with rule-assigned tag):
```json
{"PxgRetVal": [{"type": "params", "value": {"KLHST_IS_TAG_SET_BY_HOSTTAGRULE": true, "KLHST_TagValue": "rule-tag"}}]}
```

Observed response (`GetHostsTags` on host with rule-assigned tag):
```json
{"PxgRetVal": [{"type": "params", "value": {"KLHST_HostID": "<host-guid>", "KLHST_IS_TAG_SET_BY_HOSTTAGRULE": true, "KLHST_TagValue": "rule-tag"}}]}
```

Notes:
- Boolean flags `KLHST_IS_TAG_SET_BY_PRODUCT` and `KLHST_IS_TAG_SET_BY_HOSTTAGRULE` are **omitted** when false (not emitted as `false`).
- A host with no tags returns `{"PxgRetVal": []}` on both methods.
- An empty `pArrHostIds: []` returns `{"PxgRetVal": []}` safely.

### 2. `ListTags` (instance-qualified)

Sources: [ListTags](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00584.html), [ListTagIDs](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00399.html).

Calling `/api/v1.0/ListTags.<Method>` without an instance prefix returns HTTP `200` with `KLSTD 1194` (`Call ListTags.GetAllTags for the instance '' (listener '') does not exist (any more?)`). Unknown instances such as `NoSuchList.ListTags.GetAllTags` return the same `KLSTD 1194` error.

All three documented instances work identically for `AddTag`, `GetAllTags`, `RenameTag`, and `DeleteTags2`:
- `HostsTags` (string host GUID item IDs)
- `InventoryTags` (integer item IDs per docs)
- `UmdmDeviceTags` (integer item IDs per docs)

Request/response shapes:
- `GetAllTags`: `{"pParams": {"KLTAGS_INCLUDE_VS": false}}` (or `{}`/`{"pParams": {}}`). Response: `{"PxgRetVal": ["tag-a", "tag-b"]}` (`[]` when empty).
- `AddTag`: `{"szwTagValue": "tag-a", "pParams": {}}`. Response: `200 {}`. Duplicate tag returns `200 {}`. Empty string returns `KLSTD 1187` (`Bad parameter "szwTagValue"`).
- `RenameTag`: `{"szwOldTagValue": "tag-a", "szwNewTagValue": "tag-b", "pParams": {}}`. Response: `200 {}`. Renaming a tag assigned to a host updates the host assignment atomically. Missing source tag or already-existing destination tag both return `KLSTD 1182` (`Unspecified error`) and leave existing tags unchanged.
- `DeleteTags2`: `{"pTagValue": ["tag-a", "tag-b"], "pParams": {}}`. Response: `200 {}`. Empty list and unknown tags both return `200 {}`. Deleting a tag name that matches a `HostTagsRulesApi` rule also returns `200 {}` and does **not** delete the rule.
- `GetTags`: `{"pIdArray": ["<host-guid>"], "pParams": {}}`. Empty `pIdArray: []` returns `KLSTD 1187` (`Bad parameter "pIdArray"`) on all three instances. Response on host with no tags: `{"PxgRetVal": []}`. Response on tagged host:
  ```json
  {"PxgRetVal": [{"type": "params", "value": {"KLTAGS_ITEM_ID": "<host-guid>", "KLTAGS_TAGS": ["tag-b", "tag-a"]}}]}
  ```
- `SetTags`: Both `pListItemsTags` elements and inner `KLTAGS_TAGS` elements **must** use `{"type":"params","value":{...}}` wrappers. Unwrapped objects fail with `KLSTD 1192` (`Field 'type' is not found for the value with name: `). Setting a tag that does not exist yet in `GetAllTags` adds it automatically.
  ```json
  {
    "pListItemsTags": [{
      "type": "params",
      "value": {
        "KLTAGS_ITEM_ID": "<host-guid>",
        "KLTAGS_TAGS": [
          {"type": "params", "value": {"KLTAGS_VALUE": "tag-a", "KLTAGS_SET": true}},
          {"type": "params", "value": {"KLTAGS_VALUE": "tag-b", "KLTAGS_SET": false}}
        ]
      }
    }],
    "pParams": {"KLTAGS_FULL_REPLACE": false}
  }
  ```
  Response: `200 {}`. `KLTAGS_FULL_REPLACE: true` replaces all manual tags on the item with the supplied tags.

### 3. `HostTagsRulesApi`

Sources: [HostTagsRulesApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00563.html), [Rule attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00198.html).

- `UpdateRule`:
  ```json
  {
    "szwTagValue": "<rule-tag>",
    "pRuleInfo": {
      "KLHST_HTR_DN": "Display name",
      "KLHST_HTR_Enabled": false,
      "KLHST_HTR_Query": "(KLHST_WKS_STATUS = 9999)",
      "KLHST_HTR_Custom": {"type": "params", "value": {"note": "optional"}}
    }
  }
  ```
  Response: `200 {}`.
  - Empty `szwTagValue` returns `KLSTD 1187` (`Bad parameter "szwTagValue"`).
  - Missing `KLHST_HTR_DN` returns `KLPAR 1044` (`Parameter with name "KLHST_HTR_DN" does not exist`).
  - Omitting `KLHST_HTR_Query` returns `KLSTD 1187` (`Bad parameter "c_szwHTR_Query"`), even though docs only mark `KLHST_HTR_DN` as required.
  - Passing `KLHST_HTR_Custom` as a plain JSON object fails with `KLSTD 1192` (`Field 'type' is not found for the value with name: KLHST_HTR_Custom`). Wrap it in `{"type":"params","value":{...}}`.
  - Creating a rule does **not** add `szwTagValue` to `HostsTags.ListTags.GetAllTags` until a host matches during execution.
- `GetRules`: `{"pFields2ReturnArray": ["KLHST_HTR_DN", "KLHST_HTR_Enabled", "KLHST_HTR_TagValue", "KLHST_HTR_Query", "KLHST_HTR_Custom"]}`.
  - When no rules exist: `{"PxgRetVal": null}`.
  - When rules exist: `{"PxgRetVal": {"KLHST_HTR_Rules": [{"type": "params", "value": {...}}]}}`.
  - Passing `pFields2ReturnArray: []` returns all attributes; passing a subset projects only those keys.
- `GetRule`: `{"szwTagValue": "<rule-tag>"}`.
  - Missing rule: `{"PxgRetVal": null}` (HTTP `200`, no error).
  - Existing rule: `{"PxgRetVal": {"KLHST_HTR_DN": ..., "KLHST_HTR_Enabled": ..., "KLHST_HTR_TagValue": ..., "KLHST_HTR_Query": ..., "KLHST_HTR_Custom": {"type": "params", "value": {...}}}}`.
- `ExecuteRule`: `{"szwTagValue": "<rule-tag>"}`.
  - Missing rule: `KLSTD 1186` (`Object not found`).
  - Existing rule: returns top-level `{"wstrActionGuid": "<guid>"}` (note: `wstrActionGuid`, **not** `strActionGuid`).
  - Polling `AsyncActionStateChecker.CheckActionState` with `{"wstrActionGuid": "<guid>"}` succeeded with `{"bFinalized": true, "bSuccededFinalized": true, "lStateCode": 0, "pStateData": {"KLEV_AsyncRequestId": "<guid>", "KLEV_AsyncRequestResult": 1}, "lNextCheckDelay": 0}`.
  - Matched host immediately showed `KLHST_IS_TAG_SET_BY_HOSTTAGRULE: true` in both `HostTagsApi.GetHostTags` and `HostTagsApi.GetHostsTags`.
- `DeleteRule`: `{"szwTagValue": "<rule-tag>"}`. Response: `200 {}`. Missing rule returns `200 {}`.
- `CancelAsyncAction`: `{"wstrActionGuid": "<guid>"}`. Response: `200 {}` (bogus GUID returns `200 {}`).

### 4. `CustomParams`

Sources: [CustomParams](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00540.html), [Settings](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00415.html), [Param attrs](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00419.html), [OS types](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00420.html), [Value attrs](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00421.html).

- `CustomParams` is scoped to mobile/MDM user devices (`nOsType`: `1` Android, `2` iOS; `nDeviceId` from `UserDevicesApi.GetDevices`), not Windows/Linux Network Agent hosts.
- `GetSettingsAndParams`: `{"nOsType": 1}` returns top-level:
  ```json
  {"pSettings": {"control_modes": 0, "enabled": false}, "pParams": []}
  ```
  There is no `PxgRetVal` wrapper. `nOsType` values `0` and `99` return `KLSTD 1187` (`Bad parameter "nOsType"`).
- `SetSettingsAndParams`: `{"nOsType": 1, "pSettings": {"enabled": ..., "control_modes": ...}, "pParams": [{"type":"params","value":{...}}]}`.
  - Unwrapped `pParams` elements return `KLSTD 1192` (`Used unrecognized type '' to value with name: `).
  - On this standalone lab server (without MDM / mobile device license configuration), setting `enabled: true` **or** `control_modes != 0` returns `PxgError`: `module: "KLCUSTOMPARAMS", code: 3206, subcode: 0` (`format-id: 7`).
  - Calling `SetSettingsAndParams` with `enabled: false, control_modes: 0` and non-empty `pParams` returns `HTTP 200 {}`, **yet silently drops the params** (`GetSettingsAndParams` still returns `pParams: []`).
- `GetValues`: `{"nDeviceId": <id>}`. `0` returns `KLSTD 1187` (`Bad parameter "nDeviceId"`). Unknown positive IDs (`1`, `999999`) return `KLDB 1955` (`Invalid typecast, source=''`) instead of `KLSTD 1186`.
- `SetValues`: `{"nDeviceId": <id>, "pValues": [{"type":"params","value":{"custom_param_id": ..., "text_value": ..., "select_option_id": ...}}]}`. Same errors as `GetValues` (`KLSTD 1187` for `0`, `KLDB 1955` for `999999`).

## Error code reference observed live

| Module | Code | Subcode | Observed trigger |
| --- | --- | --- | --- |
| `KLSTD` | `1194` | `0` | Bare `ListTags.*` or unknown `<ListTagID>.ListTags.*` instance. |
| `KLSTD` | `1198` | `0` | `HostTagsApi.GetHostTags` with nonexistent host GUID (`Assertion "lHost > 0" failed`). |
| `KLSTD` | `1187` | `0` | Empty `pIdArray`, empty `szwTagValue`, omitted `KLHST_HTR_Query`, invalid `nOsType`, `nDeviceId: 0`. |
| `KLSTD` | `1186` | `0` | `HostTagsRulesApi.ExecuteRule` on missing rule. |
| `KLSTD` | `1182` | `0` | `ListTags.RenameTag` when source tag is missing or destination tag already exists. |
| `KLSTD` | `1192` | `0` | Missing `{"type":"params","value":{...}}` wrapper in `SetTags`, `UpdateRule.KLHST_HTR_Custom`, or `SetSettingsAndParams.pParams`. |
| `KLPAR` | `1044` | `0` | `HostTagsRulesApi.UpdateRule` missing required `KLHST_HTR_DN`. |
| `KLDB` | `1955` | `0` | `CustomParams.GetValues` / `SetValues` for nonexistent positive `nDeviceId`. |
| `KLCUSTOMPARAMS` | `3206` | `0` | `CustomParams.SetSettingsAndParams` with `enabled: true` or `control_modes != 0` on this standalone Linux server. |

## Inferred / caveats for integration

- **Safe reads vs mutations (`transport.go`):**
  - Replay-safe reads: `HostTagsApi.GetHostTags`, `HostTagsApi.GetHostsTags`, `<ListTagID>.ListTags.GetAllTags`, `<ListTagID>.ListTags.GetTags`, `HostTagsRulesApi.GetRules`, `HostTagsRulesApi.GetRule`, `CustomParams.GetSettingsAndParams`, `CustomParams.GetValues`.
  - Replay-unsafe mutations (mark `rpc.replayUnsafe = true`): `<ListTagID>.ListTags.AddTag`, `SetTags`, `DeleteTags2`, `RenameTag`; `HostTagsRulesApi.UpdateRule`, `DeleteRule`, `ExecuteRule`, `CancelAsyncAction`; `CustomParams.SetSettingsAndParams`, `SetValues`.
  - Void `{}` acknowledgements (`emptyAcknowledgement`): `AddTag`, `SetTags`, `DeleteTags2`, `RenameTag`, `UpdateRule`, `DeleteRule`, `CancelAsyncAction`, `SetSettingsAndParams`, `SetValues`.
  - `PxgRetVal` methods: `GetHostTags`, `GetHostsTags`, `GetAllTags`, `GetTags`, `GetRules` (may be `null`), `GetRule` (may be `null`), `GetValues`.
  - Top-level `out`-parameter methods (need custom decode or `Envelope` extension, not `PxgRetVal` check): `HostTagsRulesApi.ExecuteRule` (`wstrActionGuid`) and `CustomParams.GetSettingsAndParams` (`pSettings`, `pParams`).
- **Remaining unknowns:**
  - `InventoryTags` and `UmdmDeviceTags` `GetTags`/`SetTags` with real integer item IDs were not tested because no inventory apps or MDM devices exist on the lab server.
  - `CustomParams.SetSettingsAndParams` / `GetValues` / `SetValues` with a licensed MDM-enabled server and real mobile device ID remain untested.
  - `HostTagsRulesApi.CancelAsyncAction` against a long-running rule execution was not tested (the lab has 0–1 hosts so `ExecuteRule` completes immediately).
  - `HostTagsApi.GetHostsTags` behavior when mixing a valid host ID with an invalid host ID was intentionally not tested after the single invalid GUID crashed `kladminserver_srv`.
