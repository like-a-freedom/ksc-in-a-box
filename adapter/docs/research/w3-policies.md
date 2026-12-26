# W3 Policies and Settings Live Probe: `ExtAud`, `Policy`, `PolicyProfiles`, `SrvSsRevision`, `SsContents`

26 December 2026 · Read-only live probe against `kscl17-server-1` (`https://ksc.localhost:13299`, KSC Linux `17.0.0.3992`)

## Scope and lab state

- Only read-only methods and `Limits.IsMethodPresent` were called. No policies, profiles, revisions, or settings storages were created, modified, or deleted.
- Baseline lab state:
  - `HostGroup.GroupIdGroups = 0` (`Managed devices`), `HostGroup.GroupIdUnassigned = 1` (`Unassigned devices`), `HostGroup.GroupIdSuper = 2`.
  - `Policy.GetPoliciesForGroup(0|1|2)` and `Policy.GetEffectivePoliciesForGroup(0|1|2)` all returned `{"PxgRetVal": []}`.
  - `Policy.GetOutbreakPolicies()` returned `{"PxgRetVal": {"KLPOL_POL_OUTBREAK": []}}`.
  - `ExtAud.GetRevision` returned live populated snapshots for `nObjId=0, nObjType=8, nObjRevision=1` (group `0`, `Managed devices`) and `nObjId=0, nObjType=4, nObjRevision=1` (main server ACL).
  - Non-empty policy and profile payloads could not be sampled live because the lab has zero policies; those schemas are marked **doc-sourced** from the KSC 17 Open API reference.

## `Limits.IsMethodPresent` results (all 49 methods)

Control probes (`DoesNotExistProbe`) returned `{"PxgRetVal": false}` in `Limits.IsMethodPresent` and HTTP 200 with `KLSTD 1194 / 0` when called directly on all five classes (`ExtAud`, `Policy`, `PolicyProfiles`, `SrvSsRevision`, `SsContents`).

| # | Class | Method | Disposition | `IsMethodPresent` | Live call status |
| --- | --- | --- | --- | --- | --- |
| 1 | `ExtAud` | `GetRevision` | expose (R) | `true` | Live-sampled (`pObjParams` for group `0`/type `8` and server `0`/type `4`) |
| 2 | `ExtAud` | `UpdateRevisionDesc` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 3 | `ExtAud` | `FinalDelete` | expose (C) | `true` | `IsMethodPresent` only (destructive) |
| 4 | `Policy` | `AddPolicy` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 5 | `Policy` | `UpdatePolicyData` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 6 | `Policy` | `DeletePolicy` | expose (C) | `true` | `IsMethodPresent` only (destructive) |
| 7 | `Policy` | `CopyOrMovePolicy` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 8 | `Policy` | `MakePolicyActive` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 9 | `Policy` | `MakePolicyRoaming` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 10 | `Policy` | `SetOutbreakPolicies` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 11 | `Policy` | `GetOutbreakPolicies` | expose (R) | `true` | Live-sampled (`{"PxgRetVal":{"KLPOL_POL_OUTBREAK":[]}}`) |
| 12 | `Policy` | `GetPolicyContents` | expose (R, opens handle) | `true` | Validation/error probed (`KLSTD 1187` on `nRevisionId=0`, `1186` on `999999`) |
| 13 | `Policy` | `RevertPolicyToRevision` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 14 | `Policy` | `GetPoliciesForGroup` | expose (R) | `true` | Live-sampled (`{"PxgRetVal":[]}`) |
| 15 | `Policy` | `GetEffectivePoliciesForGroup` | expose (R) | `true` | Live-sampled (`{"PxgRetVal":[]}`) |
| 16 | `Policy` | `GetPolicyData` | expose (R) | `true` | Validation/error probed (`KLSTD 1184` on `1`/`999999`, `1187` on `0`/`-1`/`2147483648`) |
| 17 | `Policy` | `ExportPolicy` | expose (R) | `true` | Validation/error probed (`KLSTD 1184` on `999999`, `1187` on `0`/`-1`) |
| 18 | `Policy` | `ImportPolicy` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 19 | `Policy` | `ExportPolicy2` | expose (R, creates URL) | `true` | Validation/error probed (`KLSTD 1184` on `999999`, `1187` on `0`/`-1`, `1192` on string) |
| 20 | `Policy` | `ImportPolicy2` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 21 | `Policy` | `InitFileUpload` | expose (C, creates URL) | `true` | `IsMethodPresent` only (allocates upload session URL) |
| 22 | `PolicyProfiles` | `EnumProfiles` | expose (R) | `true` | Validation/error probed (`KLSTD 1187` on `nRevision=0`/`-1`, `1186` on `999999`) |
| 23 | `PolicyProfiles` | `GetProfile` | expose (R) | `true` | Validation/error probed (`KLSTD 1187` on `nRevision=0`/`-1`, `1186` on `999999`) |
| 24 | `PolicyProfiles` | `AddProfile` | expose (C, opens handle) | `true` | `IsMethodPresent` only (mutating) |
| 25 | `PolicyProfiles` | `UpdateProfile` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 26 | `PolicyProfiles` | `RenameProfile` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 27 | `PolicyProfiles` | `DeleteProfile` | expose (C) | `true` | `IsMethodPresent` only (destructive) |
| 28 | `PolicyProfiles` | `GetProfileSettings` | expose (R, opens handle) | `true` | Validation/error probed (`KLSTD 1187` on `nRevision=0`/`-1`, `1186` on `999999`) |
| 29 | `PolicyProfiles` | `GetPriorities` | expose (R) | `true` | Validation/error probed (`KLSTD 1187` on `nRevision=0`/`-1`, `1186` on `999999`) |
| 30 | `PolicyProfiles` | `PutPriorities` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 31 | `PolicyProfiles` | `GetEffectivePolicyContents` | expose (R, opens handle) | `true` | Validation/error probed (`KLSTD 1184` on `999999`, `1187` on empty `szwHostId`) |
| 32 | `PolicyProfiles` | `ExportProfile` | expose (R) | `true` | Validation/error probed (`KLSTD 1184` on `999999`, `1187` on `0`/empty `szwName`) |
| 33 | `PolicyProfiles` | `ImportProfile` | expose (C) | `true` | `IsMethodPresent` only (mutating) |
| 34 | `SrvSsRevision` | `SsRevision_Open` | internal | `true` | Error probed (`KLSTD 1193` for `nVServer=0`, `1187 Bad parameter "wstrID"` for `nVServer>=1`) |
| 35 | `SrvSsRevision` | `SsRevision_Close` | internal | `true` | Error probed (`KLSTD 1186` for unknown handle, `1187` for empty) |
| 36 | `SrvSsRevision` | `SsRevision_GetNames` | internal | `true` | Error probed (`KLSTD 1186` for unknown handle, `product`/`version` optional) |
| 37 | `SrvSsRevision` | `SsRevision_ReadSection` | internal | `true` | Error probed (`KLSTD 1186` for unknown handle, `1187` if `product` missing) |
| 38 | `SsContents` | `Ss_Read` | internal | `true` | Error probed (`KLSTD 1186` for unknown handle, `1187` if `wstrProduct` missing) |
| 39 | `SsContents` | `SS_GetNames` | internal | `true` | Error probed (`KLSTD 1186` for unknown handle, `wstrProduct`/`wstrVersion` optional) |
| 40 | `SsContents` | `Ss_Update` | internal | `true` | `IsMethodPresent` only (mutating) |
| 41 | `SsContents` | `Ss_Add` | internal | `true` | `IsMethodPresent` only (mutating) |
| 42 | `SsContents` | `Ss_Replace` | internal | `true` | `IsMethodPresent` only (mutating) |
| 43 | `SsContents` | `Ss_Clear` | internal | `true` | `IsMethodPresent` only (mutating) |
| 44 | `SsContents` | `Ss_Delete` | internal | `true` | `IsMethodPresent` only (mutating) |
| 45 | `SsContents` | `Ss_CreateSection` | internal | `true` | `IsMethodPresent` only (mutating) |
| 46 | `SsContents` | `Ss_DeleteSection` | internal | `true` | `IsMethodPresent` only (mutating) |
| 47 | `SsContents` | `Ss_Apply` | internal | `true` | `IsMethodPresent` only (mutating) |
| 48 | `SsContents` | `Ss_Release` | internal | `true` | Error probed (`KLSTD 1186` for unknown handle, `1187` for empty) |
| 49 | `SsContents` | `Ss_ApplyAsync` | internal | `true` | `IsMethodPresent` only (mutating) |

All **49** methods reported `IsMethodPresent: true`.

## Observed `KLSTD 1194` and error codes (all HTTP 200)

| Call | Module | Code / Subcode | Observed behavior / message |
| --- | --- | --- | --- |
| `<Class>.DoesNotExistProbe {}` (all 5 classes) | `KLSTD` | `1194 / 0` | Method does not exist |
| `Policy.GetPoliciesForGroup {"nGroupId": 999999}` | `KLSTD` | `1186 / 0` | `Cannot find group 999999` |
| `Policy.GetEffectivePoliciesForGroup {"nGroupId": 999999}` | `KLSTD` | `1186 / 0` | `Cannot find group 999999` |
| `Policy.GetPoliciesForGroup {"nGroupId": "abc"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `int`) |
| `Policy.GetPolicyData {"nPolicy": 0 \| -1 \| 2147483648}` | `KLSTD` | `1187 / 0` | `Bad parameter "policyId"` |
| `Policy.GetPolicyData {"nPolicy": 1 \| 999999}` | `KLSTD` | **`1184 / 0`** | `Access denied` (returned instead of `1186` for nonexistent policy!) |
| `Policy.ExportPolicy {"lPolicy": 0 \| -1}` | `KLSTD` | `1187 / 0` | `Bad parameter "lPolicy"` |
| `Policy.ExportPolicy {"lPolicy": 999999}` | `KLSTD` | **`1184 / 0`** | `Access denied` (instead of `1186`!) |
| `Policy.ExportPolicy2 {"lPolicy": 0 \| -1}` | `KLSTD` | `1187 / 0` | `Bad parameter "lPolicy"` |
| `Policy.ExportPolicy2 {"lPolicy": 999999}` | `KLSTD` | **`1184 / 0`** | `Access denied` (instead of `1186`!) |
| `Policy.ExportPolicy2 {"lPolicy": "abc"}` | `KLSTD` | `1192 / 0` | Type conversion error (`string` to `int`) |
| `Policy.GetPolicyContents {"nPolicy": 999999, "nRevisionId": 0, ...}` | `KLSTD` | **`1187 / 0`** | `Bad parameter "nRevision"` (**live vs doc mismatch!**) |
| `Policy.GetPolicyContents {"nPolicy": 999999, "nRevisionId": -1, ...}` | `KLSTD` | `1187 / 0` | `Bad parameter "revisionId"` |
| `Policy.GetPolicyContents {"nPolicy": 999999, "nRevisionId": 1, ...}` | `KLSTD` | `1186 / 0` | `Object not found` |
| `Policy.GetPolicyContents {"nPolicy": 999999, "nRevisionId": {"type":"int","value":0}, ...}` | `KLSTD` | `1192 / 0` | Type conversion error (`params` to `int`) |
| `PolicyProfiles.EnumProfiles {"nPolicy": 999999, "nRevision": 0 \| -1}` | `KLSTD` | **`1187 / 0`** | `Bad parameter "nRevision"` (**live vs doc mismatch!**) |
| `PolicyProfiles.EnumProfiles {"nPolicy": 999999, "nRevision": 1}` | `KLSTD` | `1186 / 0` | `Object not found` |
| `PolicyProfiles.GetProfile {"nPolicy": 999999, "nRevision": 0 \| -1, "szwName": "missing"}` | `KLSTD` | **`1187 / 0`** | `Bad parameter "nRevision"` (**live vs doc mismatch!**) |
| `PolicyProfiles.GetProfile {"nPolicy": 999999, "nRevision": 1, "szwName": "missing"}` | `KLSTD` | `1186 / 0` | `Object not found` |
| `PolicyProfiles.GetProfileSettings {"nPolicy": 999999, "nRevision": 0 \| -1, "szwName": "missing", ...}` | `KLSTD` | **`1187 / 0`** | `Bad parameter "nRevision"` (**live vs doc mismatch!**) |
| `PolicyProfiles.GetProfileSettings {"nPolicy": 999999, "nRevision": 1, "szwName": "missing", ...}` | `KLSTD` | `1186 / 0` | `Object not found` |
| `PolicyProfiles.GetPriorities {"nPolicy": 999999, "nRevision": 0 \| -1}` | `KLSTD` | **`1187 / 0`** | `Bad parameter "nRevision"` (**live vs doc mismatch!**) |
| `PolicyProfiles.GetPriorities {"nPolicy": 999999, "nRevision": 1}` | `KLSTD` | `1186 / 0` | `Object not found` |
| `PolicyProfiles.GetEffectivePolicyContents {"nPolicy": 999999, "szwHostId": "host1", "nLifeTime": 60}` | `KLSTD` | **`1184 / 0`** | `Access denied` (instead of `1186`!) |
| `PolicyProfiles.GetEffectivePolicyContents {"nPolicy": 999999, "szwHostId": "", "nLifeTime": 60}` | `KLSTD` | `1187 / 0` | `Bad parameter "szwHostId"` |
| `PolicyProfiles.ExportProfile {"lPolicy": 999999, "szwName": "missing"}` | `KLSTD` | **`1184 / 0`** | `Access denied` (instead of `1186`!) |
| `PolicyProfiles.ExportProfile {"lPolicy": 0, "szwName": "missing"}` | `KLSTD` | `1187 / 0` | `Bad parameter "nPolicy"` |
| `PolicyProfiles.ExportProfile {"lPolicy": 999999, "szwName": ""}` | `KLSTD` | `1187 / 0` | `Bad parameter "szwName"` |
| `ExtAud.GetRevision {"nObjId": 0, "nObjType": 8, "nObjRevision": 0}` | `KLSTD` | `1187 / 0` | `Bad parameter "nObjRevision"` |
| `ExtAud.GetRevision {"nObjId": 1, "nObjType": 99, "nObjRevision": 1}` | `KLSTD` | `1184 / 0` | `Access denied` |
| `ExtAud.GetRevision {"nObjId": 999999, "nObjType": 1, "nObjRevision": 1}` | `KLSTD` | `1186 / 0` | `Object not found` |
| `ExtAud.GetRevision {"nObjId": {"type":"long","value":0}, ...}` | `KLSTD` | `1192 / 0` | Type conversion error (`params` to `int64`) |
| `SrvSsRevision.SsRevision_Open {"nVServer": 0, "nRevision": 0 \| 1, "szwType": "SS_SETTINGS"}` | `KLSTD` | **`1193 / 0`** | `Operation is not permitted` |
| `SrvSsRevision.SsRevision_Open {"nVServer": 1 \| 999999, "nRevision": 0, "szwType": "SS_SETTINGS"}` | `KLSTD` | **`1187 / 0`** | `Bad parameter "wstrID"` |
| `SrvSsRevision.SsRevision_Open {"nVServer": -1, "nRevision": 0, "szwType": "SS_SETTINGS"}` | `KLSTD` | `1187 / 0` | `Bad parameter "nVServer"` |
| `SrvSsRevision.SsRevision_Close {"szwId": "nonexistent"}` | `KLSTD` | `1186 / 0` | `Object "nonexistent" is absent` |
| `SrvSsRevision.SsRevision_GetNames {"szwId": "nonexistent"}` | `KLSTD` | `1186 / 0` | `Object "nonexistent" is absent` |
| `SrvSsRevision.SsRevision_ReadSection {"szwId": "nonexistent"}` | `KLSTD` | `1187 / 0` | `Bad parameter "product"` |
| `SsContents.Ss_Read {"wstrID": "nonexistent"}` | `KLSTD` | `1187 / 0` | `Bad parameter "wstrProduct"` |
| `SsContents.Ss_Read {"wstrID": "nonexistent", "wstrProduct": "p", "wstrVersion": "v", "wstrSection": "s"}` | `KLSTD` | `1186 / 0` | `Object "nonexistent" is absent` |
| `SsContents.SS_GetNames {"wstrID": "nonexistent"}` | `KLSTD` | `1186 / 0` | `Object "nonexistent" is absent` |
| `SsContents.Ss_Release {"wstrID": "nonexistent"}` | `KLSTD` | `1186 / 0` | `Object "nonexistent" is absent` |

## Wire shapes (live-verified and doc-sourced)

### `ExtAud` (3 methods)

- `ExtAud.GetRevision`:
  - Request: `{"nObjId": <int64>, "nObjType": <1..8>, "nObjRevision": <int >= 1>}` (object types per `a00489.html`: `1`=Policy, `2`=Task, `3`=Package, `4`=Server, `5`=Virtual server, `6`=User, `7`=Security Group, `8`=Administration Group).
  - Live response (**non-`PxgRetVal` top-level out-param!**): `{"pObjParams": {...}}`.
  - Live sample for group `0`, type `8`, rev `1` contains `name`, `parentId`, `grp_full_name`, `autoRemovePeriod`, `notifyPeriod`, `creationDate` (`{"type":"datetime","value":"..."}`), `grp_acl` (`{"type":"params","value":null}`), `c_grp_autoInstallPackageId`, `KLSRV_HSTSTAT_CRITICAL`, `KLSRV_HSTSTAT_WARNING`, `KLGRP_HlfForceChildren`, and notably `"KLGRP_HlfInherited "` (with a vendor trailing space!).
  - Live sample for server `0`, type `4`, rev `1` contains `grp_acl` with `allowed`, `denied`, `roles`.
- `ExtAud.UpdateRevisionDesc` (doc-sourced):
  - Request: `{"nObjId": <int64>, "nObjType": <1..8>, "nObjRevision": <int >= 1>, "wstrNewDescription": "<string>"}`.
  - Response: `{}` (void ack).
- `ExtAud.FinalDelete` (doc-sourced):
  - Request: `{"arrObjects": [{"type":"params","value":{"nObjId": <int64>, "nObjType": <int>}}, ...]}` (max 100 items per docs).
  - Response: `{}` (void ack).

### `Policy` (18 methods)

- `Policy.GetPoliciesForGroup` / `Policy.GetEffectivePoliciesForGroup`:
  - Request: `{"nGroupId": <int >= 0>}` (omitting `nGroupId` defaults to `0` live).
  - Live response: `{"PxgRetVal": []}`. Doc-sourced elements are `params` maps containing `KLPOL_ID`, `KLPOL_DN`, `KLPOL_PRODUCT`, `KLPOL_VERSION`, `KLPOL_GROUP_ID`, `KLPOL_CREATED`, `KLPOL_MODIFIED`, `KLPOL_ACTIVE`, `KLPOL_ROAMING`, `KLPOL_ACCEPT_PARENT`, `KLPOL_FORCE_DISTRIB2CHILDREN`, `KLPOL_FORCED`, `KLPOL_INHERITED`, `KLPOL_GSYN_ID`, `KLPOL_GROUP_NAME`, `KLPOL_VS_NAME`, `KLPOL_PROFILES_NUM`, `KLPOL_HIDE_ON_SLAVES`.
- `Policy.GetOutbreakPolicies`:
  - Request: `{}` (live server ignores extra `nGroupId`).
  - Live response: `{"PxgRetVal": {"KLPOL_POL_OUTBREAK": []}}`. Doc-sourced item fields: `KLPOL_ID` (`int`), `KLPOL_OUTBREAK_MASK` (`int`, bitmask: `1`=VOT_FILESYSTEM, `2`=VOT_EMAIL, `4`=VOT_PERIMETER).
- `Policy.SetOutbreakPolicies` (doc-sourced):
  - Request: `{"pData": {"KLPOL_POL_OUTBREAK": [{"type":"params","value":{"KLPOL_ID": <int>, "KLPOL_OUTBREAK_MASK": <int>}}]}}`.
  - Response: `{}` (void ack).
- `Policy.GetPolicyData`:
  - Request: `{"nPolicy": <int >= 1>}`.
  - Response (doc-sourced): `{"PxgRetVal": {<policy attrs>}}`.
- `Policy.AddPolicy` (doc-sourced):
  - Request: `{"pPolicyData": {"KLPOL_DN": ..., "KLPOL_PRODUCT": ..., "KLPOL_VERSION": ..., "KLPOL_GROUP_ID": ..., ...}}`.
  - Response: `{"PxgRetVal": <int policyId>}`.
- `Policy.UpdatePolicyData` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>, "pPolicyData": {...}}`.
  - Response: `{}` (void ack).
- `Policy.DeletePolicy` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>}`.
  - Response: `{}` (void ack).
- `Policy.CopyOrMovePolicy` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>, "nNewGroupId": <int >= 0>, "bDeleteOrigin": <bool>, "pExtraData": {"KLPOL_DN"?: ..., "KLPOL_ACTIVE"?: ...}}`.
  - Response: `{"PxgRetVal": <int newPolicyId>}`.
- `Policy.MakePolicyActive` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>, "bActive": <bool>}`.
  - Response: `{"PxgRetVal": <bool>}` (`false` if already in target state).
- `Policy.MakePolicyRoaming` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>}`.
  - Response: `{"PxgRetVal": <bool>}` (`false` if already roaming).
- `Policy.GetPolicyContents`:
  - Request: `{"nPolicy": <int >= 1>, "nRevisionId": <int>, "nLifeTime": <int >= 0>, "bUseApplyAsync": <bool>}` (`nLifeTime` and `bUseApplyAsync` may be omitted per live probe).
  - Response: `{"PxgRetVal": "<SsContents wstrID>"}`.
  - **Caveat:** docs say `nRevisionId: 0` means current policy, but live KSC Linux `17.0.0.3992` rejects `0` with `KLSTD 1187: Bad parameter "nRevision"`.
- `Policy.RevertPolicyToRevision` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>, "nRevisionId": <int >= 1>}`.
  - Response (**non-`PxgRetVal` top-level out-param!**): `{"nNewRevision": <int>}`.
- `Policy.ExportPolicy`:
  - Request: `{"lPolicy": <int >= 1>}` (note `lPolicy`, NOT `nPolicy`!).
  - Response (doc-sourced): `{"PxgRetVal": "<base64 binary>"}` (or `{"type":"binary","value":"<base64>"}`).
- `Policy.ImportPolicy` (doc-sourced):
  - Request: `{"lGroup": <int >= 0>, "pData": {"type":"binary","value":"<base64>"}}`.
  - Response: `{"PxgRetVal": <int policyId>}`.
- `Policy.ExportPolicy2`:
  - Request: `{"lPolicy": <int >= 1>}` (note `lPolicy`, NOT `nPolicy`!).
  - Response (doc-sourced): `{"PxgRetVal": "<HTTP GET download URL>"}` (5 min idle timeout).
- `Policy.ImportPolicy2` (doc-sourced):
  - Request: `{"wstrFileUrl": "<URL from InitFileUpload>", "nGroupId": <int >= 0>, "bImportAsInactive": <bool>}`.
  - Response: `{"PxgRetVal": <int policyId>}`.
- `Policy.InitFileUpload` (doc-sourced):
  - Request: `{}`.
  - Response: `{"PxgRetVal": "<HTTP PUT upload URL>"}` (5 min idle timeout).

### `PolicyProfiles` (12 methods)

- `PolicyProfiles.EnumProfiles`:
  - Request: `{"nPolicy": <int >= 1>, "nRevision": <int>}`.
  - Response (doc-sourced): `{"PxgRetVal": {"<profileName>": {"type":"params","value":{"KLSSPOL_PRF_ENABLED":...,"KLSSPOL_PRF_PROTECTED":...,"EXPRESSION":...}}}}` (in policy format with `KLPRSS_Val`/`KLPRSS_Mnd`/`KLPRSS_ValLck` wrappers).
- `PolicyProfiles.GetProfile`:
  - Request: `{"nPolicy": <int >= 1>, "nRevision": <int>, "szwName": "<string>"}`.
  - Response (doc-sourced): `{"PxgRetVal": {<policy-format profile attrs>}}`.
- `PolicyProfiles.AddProfile` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>, "szwName": "<1..100 chars>", "pAttrs": {...}, "nLifeTime": <int >= 0>, "bUseApplyAsync": <bool>}`.
  - Response: `{"PxgRetVal": "<SsContents wstrID>"}`. Profile is only persisted after writing >=1 section and calling `Ss_Apply`/`Ss_ApplyAsync` + `Ss_Release`.
- `PolicyProfiles.UpdateProfile` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>, "szwName": "<1..100 chars>", "pAttrsToUpdate": {...}}`.
  - Response: `{}` (void ack).
- `PolicyProfiles.RenameProfile` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>, "szwExistingName": "<string>", "szwNewName": "<1..100 chars>"}`.
  - Response: `{}` (void ack).
- `PolicyProfiles.DeleteProfile` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>, "szwName": "<string>"}`.
  - Response (**non-`PxgRetVal` top-level out-param!**): `{"nNewRevision": <int>}`. Throws if `KLSSPOL_PRF_PROTECTED` is true.
- `PolicyProfiles.GetProfileSettings`:
  - Request: `{"nPolicy": <int >= 1>, "nRevision": <int>, "szwName": "<string>", "nLifeTime": <int >= 0>, "bUseApplyAsync": <bool>}` (`nLifeTime`/`bUseApplyAsync` optional live).
  - Response: `{"PxgRetVal": "<SsContents wstrID>"}`.
- `PolicyProfiles.GetPriorities`:
  - Request: `{"nPolicy": <int >= 1>, "nRevision": <int>}`.
  - Response (doc-sourced): `{"PxgRetVal": ["<profileName>", ...]}`.
- `PolicyProfiles.PutPriorities` (doc-sourced):
  - Request: `{"nPolicy": <int >= 1>, "pArrayOfNames": ["<profileName>", ...]}`.
  - Response: `{}` (void ack).
- `PolicyProfiles.GetEffectivePolicyContents`:
  - Request: `{"nPolicy": <int >= 1>, "szwHostId": "<KLHST_WKS_HOSTNAME>", "nLifeTime": <int >= 0>}`.
  - Response: `{"PxgRetVal": "<SsContents wstrID>"}`.
- `PolicyProfiles.ExportProfile`:
  - Request: `{"lPolicy": <int >= 1>, "szwName": "<string>"}` (note `lPolicy`, NOT `nPolicy`!).
  - Response (doc-sourced): `{"PxgRetVal": "<base64 binary>"}` (or `{"type":"binary","value":"<base64>"}`).
- `PolicyProfiles.ImportProfile` (doc-sourced):
  - Request: `{"lPolicy": <int >= 1>, "pData": {"type":"binary","value":"<base64>"}}`.
  - Response (**mixed `PxgRetVal` + top-level out-param!**): `{"PxgRetVal": "<profileName>", "nNewRevision": <int>}`.

### `SrvSsRevision` (4 internal methods)

- `SrvSsRevision.SsRevision_Open`:
  - Request: `{"nVServer": <int >= 0>, "nRevision": <int >= 0>, "szwType": "SS_SETTINGS"}`.
  - Response (doc-sourced): `{"PxgRetVal": "<szwId>"}`.
  - **Live caveat:** `nVServer=0` returned `KLSTD 1193` (`Operation is not permitted`) and `nVServer>=1` returned `KLSTD 1187: Bad parameter "wstrID"` on KSC Linux `17.0.0.3992`. Treat as server-version-dependent / restricted until tested against a virtual server with revisions.
- `SrvSsRevision.SsRevision_Close`:
  - Request: `{"szwId": "<handle>"}`.
  - Response: `{}` (void ack; returns `KLSTD 1186` on nonexistent handle).
- `SrvSsRevision.SsRevision_GetNames`:
  - Request: `{"szwId": "<handle>", "product"?: "<string>", "version"?: "<string>"}`.
  - Response (doc-sourced): `{"PxgRetVal": ["<name>", ...]}`.
- `SrvSsRevision.SsRevision_ReadSection`:
  - Request: `{"szwId": "<handle>", "product": "<string>", "version": "<string>", "section": "<string>"}`.
  - Response (doc-sourced): `{"PxgRetVal": {<section params>}}`.

### `SsContents` (12 internal methods)

All 12 take `"wstrID": "<handle>"`. Notice exact method casing: **`SS_GetNames`** (uppercase `SS_`), while the other 11 use `Ss_`!

- `SsContents.Ss_Read`: `{"wstrID", "wstrProduct", "wstrVersion", "wstrSection"}` -> `{"PxgRetVal": {<params>}}`.
- `SsContents.SS_GetNames`: `{"wstrID", "wstrProduct"?, "wstrVersion"?}` -> `{"PxgRetVal": ["<name>", ...]}`.
- `SsContents.Ss_Update` / `Ss_Add` / `Ss_Replace` / `Ss_Clear` / `Ss_Delete`: `{"wstrID", "wstrProduct", "wstrVersion", "wstrSection", "pNewData" (or "pData" for Ss_Delete)}` -> `{}`.
- `SsContents.Ss_CreateSection` / `Ss_DeleteSection`: `{"wstrID", "wstrProduct", "wstrVersion", "wstrSection"}` -> `{}`.
- `SsContents.Ss_Apply`: `{"wstrID"}` -> `{}`.
- `SsContents.Ss_Release`: `{"wstrID"}` -> `{}` (returns `KLSTD 1186` on nonexistent handle).
- `SsContents.Ss_ApplyAsync`: `{"wstrID"}` -> `{"PxgRetVal": "<asyncActionGuid>"}`; `CheckActionState` returns `pStateData.KLEXTAUD_OBJ_REVISION` when changes persisted (absent if unchanged).

## Integration caveats

1. **Doc vs live `nRevision=0` mismatch:** Five read methods (`Policy.GetPolicyContents`, `PolicyProfiles.EnumProfiles`, `PolicyProfiles.GetProfile`, `PolicyProfiles.GetProfileSettings`, `PolicyProfiles.GetPriorities`) document `0` as "current policy", yet live KSC Linux `17.0.0.3992` rejects `0` with `KLSTD 1187: Bad parameter "nRevision"`. Always confirm against a real policy before relying on `0` vs explicit revision IDs.
2. **Negative group IDs:** `Policy.GetPoliciesForGroup(-1)` and `GetEffectivePoliciesForGroup(-1)` silently return `{"PxgRetVal": []}` instead of an error; validate `nGroupId >= 0` client-side.
3. **`KLSTD 1184` masking missing policies:** `GetPolicyData`, `ExportPolicy`, `ExportPolicy2`, `GetEffectivePolicyContents`, and `ExportProfile` return `KLSTD 1184` (`Access denied`) for nonexistent policy ID `999999` rather than `KLSTD 1186`.
4. **Top-level out-parameters (`rawDecode: true`):**
   - `ExtAud.GetRevision` -> `{"pObjParams": {...}}` (live-verified)
   - `Policy.RevertPolicyToRevision` -> `{"nNewRevision": <int>}` (doc-sourced)
   - `PolicyProfiles.DeleteProfile` -> `{"nNewRevision": <int>}` (doc-sourced)
   - `PolicyProfiles.ImportProfile` -> `{"PxgRetVal": "<name>", "nNewRevision": <int>}` (doc-sourced)
5. **Parameter naming inconsistencies:** `ExportPolicy`, `ExportPolicy2`, `ExportProfile`, `ImportProfile` use `lPolicy` (not `nPolicy`); `ImportPolicy` uses `lGroup` (not `nGroupId`); `SrvSsRevision` uses lowercase `product`/`version`/`section` and `szwId`, while `SsContents` uses `wstrProduct`/`wstrVersion`/`wstrSection` and `wstrID`.
6. **Handle-scoped reads are marked `replayUnsafe: true`:** Replaying `Ss_Read`, `SS_GetNames`, `SsRevision_GetNames`, or `SsRevision_ReadSection` after session expiry could target a missing or cross-session handle.
7. **Vendor trailing space in `ExtAud.GetRevision`:** Group revision response includes key `"KLGRP_HlfInherited "` (trailing space). Preserve raw map keys when decoding `pObjParams`.
8. **No `allowNull` methods observed**, though `GetPoliciesForGroup`/`GetEffectivePoliciesForGroup` return `[]` on empty groups.

## Recommended `transport.go` / `registry.go` method allowlist (`w3PolicyMethodPolicies()`)

| Method path | `replayUnsafe` | `ackOnly` | `rawDecode` | `allowNull` | Reason |
| --- | --- | --- | --- | --- | --- |
| `/api/v1.0/ExtAud.GetRevision` | `false` | `false` | `true` | `false` | Stateless read; top-level `pObjParams` |
| `/api/v1.0/ExtAud.UpdateRevisionDesc` | `true` | `true` | `false` | `false` | Mutation; void ack |
| `/api/v1.0/ExtAud.FinalDelete` | `true` | `true` | `false` | `false` | Destructive; void ack |
| `/api/v1.0/Policy.AddPolicy` | `true` | `false` | `false` | `false` | Mutation; returns policy ID |
| `/api/v1.0/Policy.UpdatePolicyData` | `true` | `true` | `false` | `false` | Mutation; void ack |
| `/api/v1.0/Policy.DeletePolicy` | `true` | `true` | `false` | `false` | Destructive; void ack |
| `/api/v1.0/Policy.CopyOrMovePolicy` | `true` | `false` | `false` | `false` | Mutation; returns new policy ID |
| `/api/v1.0/Policy.MakePolicyActive` | `true` | `false` | `false` | `false` | Mutation; returns bool |
| `/api/v1.0/Policy.MakePolicyRoaming` | `true` | `false` | `false` | `false` | Mutation; returns bool |
| `/api/v1.0/Policy.SetOutbreakPolicies` | `true` | `true` | `false` | `false` | Mutation; void ack |
| `/api/v1.0/Policy.GetOutbreakPolicies` | `false` | `false` | `false` | `false` | Stateless read (`PxgRetVal`) |
| `/api/v1.0/Policy.GetPolicyContents` | `true` | `false` | `false` | `false` | Allocates `SsContents` handle |
| `/api/v1.0/Policy.RevertPolicyToRevision` | `true` | `false` | `true` | `false` | Mutation; top-level `nNewRevision` |
| `/api/v1.0/Policy.GetPoliciesForGroup` | `false` | `false` | `false` | `false` | Stateless read (`PxgRetVal`) |
| `/api/v1.0/Policy.GetEffectivePoliciesForGroup` | `false` | `false` | `false` | `false` | Stateless read (`PxgRetVal`) |
| `/api/v1.0/Policy.GetPolicyData` | `false` | `false` | `false` | `false` | Stateless read (`PxgRetVal`) |
| `/api/v1.0/Policy.ExportPolicy` | `false` | `false` | `false` | `false` | Stateless snapshot read (`PxgRetVal`) |
| `/api/v1.0/Policy.ImportPolicy` | `true` | `false` | `false` | `false` | Mutation; returns policy ID |
| `/api/v1.0/Policy.ExportPolicy2` | `true` | `false` | `false` | `false` | Allocates server-side download URL |
| `/api/v1.0/Policy.ImportPolicy2` | `true` | `false` | `false` | `false` | Mutation; returns policy ID |
| `/api/v1.0/Policy.InitFileUpload` | `true` | `false` | `false` | `false` | Allocates server-side upload URL |
| `/api/v1.0/PolicyProfiles.EnumProfiles` | `false` | `false` | `false` | `false` | Stateless read (`PxgRetVal`) |
| `/api/v1.0/PolicyProfiles.GetProfile` | `false` | `false` | `false` | `false` | Stateless read (`PxgRetVal`) |
| `/api/v1.0/PolicyProfiles.AddProfile` | `true` | `false` | `false` | `false` | Mutation; allocates `SsContents` handle |
| `/api/v1.0/PolicyProfiles.UpdateProfile` | `true` | `true` | `false` | `false` | Mutation; void ack |
| `/api/v1.0/PolicyProfiles.RenameProfile` | `true` | `true` | `false` | `false` | Mutation; void ack |
| `/api/v1.0/PolicyProfiles.DeleteProfile` | `true` | `false` | `true` | `false` | Destructive; top-level `nNewRevision` |
| `/api/v1.0/PolicyProfiles.GetProfileSettings` | `true` | `false` | `false` | `false` | Allocates `SsContents` handle |
| `/api/v1.0/PolicyProfiles.GetPriorities` | `false` | `false` | `false` | `false` | Stateless read (`PxgRetVal`) |
| `/api/v1.0/PolicyProfiles.PutPriorities` | `true` | `true` | `false` | `false` | Mutation; void ack |
| `/api/v1.0/PolicyProfiles.GetEffectivePolicyContents` | `true` | `false` | `false` | `false` | Allocates `SsContents` handle |
| `/api/v1.0/PolicyProfiles.ExportProfile` | `false` | `false` | `false` | `false` | Stateless snapshot read (`PxgRetVal`) |
| `/api/v1.0/PolicyProfiles.ImportProfile` | `true` | `false` | `true` | `false` | Mutation; `PxgRetVal` + `nNewRevision` |
| `/api/v1.0/SrvSsRevision.SsRevision_Open` | `true` | `false` | `false` | `false` | Allocates revision handle |
| `/api/v1.0/SrvSsRevision.SsRevision_Close` | `true` | `true` | `false` | `false` | Handle cleanup; void ack |
| `/api/v1.0/SrvSsRevision.SsRevision_GetNames` | `true` | `false` | `false` | `false` | Handle-scoped read |
| `/api/v1.0/SrvSsRevision.SsRevision_ReadSection` | `true` | `false` | `false` | `false` | Handle-scoped read |
| `/api/v1.0/SsContents.Ss_Read` | `true` | `false` | `false` | `false` | Handle-scoped read |
| `/api/v1.0/SsContents.SS_GetNames` | `true` | `false` | `false` | `false` | Handle-scoped read |
| `/api/v1.0/SsContents.Ss_Update` | `true` | `true` | `false` | `false` | Staged mutation; void ack |
| `/api/v1.0/SsContents.Ss_Add` | `true` | `true` | `false` | `false` | Staged mutation; void ack |
| `/api/v1.0/SsContents.Ss_Replace` | `true` | `true` | `false` | `false` | Staged mutation; void ack |
| `/api/v1.0/SsContents.Ss_Clear` | `true` | `true` | `false` | `false` | Staged mutation; void ack |
| `/api/v1.0/SsContents.Ss_Delete` | `true` | `true` | `false` | `false` | Staged mutation; void ack |
| `/api/v1.0/SsContents.Ss_CreateSection` | `true` | `true` | `false` | `false` | Staged mutation; void ack |
| `/api/v1.0/SsContents.Ss_DeleteSection` | `true` | `true` | `false` | `false` | Staged mutation; void ack |
| `/api/v1.0/SsContents.Ss_Apply` | `true` | `true` | `false` | `false` | Commit mutation; void ack |
| `/api/v1.0/SsContents.Ss_Release` | `true` | `true` | `false` | `false` | Handle cleanup; void ack |
| `/api/v1.0/SsContents.Ss_ApplyAsync` | `true` | `false` | `false` | `false` | Commit mutation; returns async GUID |

Summary: **10 replay-safe** (1 `rawDecode`, 9 `PxgRetVal`), **39 replay-unsafe** (18 `ackOnly`, 3 `rawDecode`, 18 `PxgRetVal`). Total: **49 methods** (18 `ackOnly`, 4 `rawDecode`, 0 `allowNull`, 27 `PxgRetVal`).
