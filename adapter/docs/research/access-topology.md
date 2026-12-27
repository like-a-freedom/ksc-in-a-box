# Access Control and Server Topology Live Probe

26 December 2026 · Read-only live probe against `kscl17-server-1` (`https://ksc.localhost:13299`, KSC Linux `17.0.0.3992`)

## Scope and lab baseline

- Scope covers all **92** access-and-topology methods from [native-coverage.md](../native-coverage.md): `HstAccessControl` (26), `SecurityPolicy` (14), `SecurityPolicy3` (10), `TotpGlobalSettings` (5), `TotpUserSettings` (7), `CgwHelper` (3), `GatewayConnection` (5), `GroupSync` (3), `GroupSyncIterator` (2), `ServerHierarchy` (6), `VServers` (9), and `VServers2` (2).
- `TotpRegistration` (5 methods) is explicitly excluded in `native-coverage.md` and is not part of access-and-topology.
- Only `Limits.IsMethodPresent`, `KLSTD 1194` control probes, strictly read-only calls, ephemeral read-only accessor handles (released immediately via `ChunkAccessor.Release`), and safe missing-parameter checks were executed.
- No ACLs, users, security groups, roles, passwords, 2FA settings, secondary servers, virtual servers, or gateway tunnels were created, modified, or opened.
  - Note: `TotpGlobalSettings.Set2FaRequiredForAll {}` (missing parameter) returned `{}` instead of `KLSTD 1187`. `Get2FaRequiredForAll` was immediately re-checked and remained `true` (silent no-op, not a state change). Mutating methods were not probed further.
- Lab baseline during the probe:
  - Current session user: `kscadmin`, `lUserId = 2`, `llTrusteeId = 844424930131970`, `nType = 0`, `binSystemId = null`.
  - `SecurityPolicy.GetUsers(-1, 0)` returned `2` internal users (`kscadmin` id `2`, `kscmfaadmin` id `3`).
  - `HstAccessControl.FindRoles` returned `1` role handle; `FindTrustees` returned `28` trustees.
  - `TotpGlobalSettings.Get2FaRequiredForAll` returned `true`; `GetTotpGlobalSettings` returned `TotpForbidConfigureMFA = false`, `TotpIssuer = "ksc.localhost"`.
  - `ServerHierarchy.GetChildServers(-1)` returned `[]`; `FindSlaveServers` returned `0` secondary servers.
  - `VServers.GetVServers(-1)` returned `[]`; `VServers2.GetVServerStatistic(0)` reported `KLVSRV_GROUPS = 1`, `KLVSRV_USERS = 2`, `KLVSRV_HOSTS = 0`, `KLVSRV_AGENTS = 0`.
- Signatures and payloads for mutating methods and unpopulated topology objects (secondary servers, virtual servers, group sync jobs, gateway tunnels) are marked **doc-sourced** from the KSC 17 Open API reference.
- Passwords, session IDs, tokens, TOTP secrets, auth keys, tunnel session IDs, and certificate private keys are never recorded here.

## `Limits.IsMethodPresent` table (all 92 methods)

Note: `Limits.IsMethodPresent` requires parameter names **`strClass`** and **`strMethod`**. Passing `strClassName` / `strMethodName` returns `KLSTD 1187: Bad parameter "strClass"`.

Every class returned `{"PxgRetVal": false}` for control probe `DoesNotExistProbe` and `KLSTD 1194` when invoked directly at `/api/v1.0/<Class>.DoesNotExistProbe`. All **92** access-and-topology methods returned `{"PxgRetVal": true}`.

| # | Class | Method | `IsMethodPresent` | Control | Probe status |
| --- | --- | --- | --- | --- | --- |
| 1 | `HstAccessControl` | `ModifyScObjectAcl` | `true` | `false` | Presence only (mutating) |
| 2 | `HstAccessControl` | `ModifyScVServerAcl` | `true` | `false` | Presence only (mutating) |
| 3 | `HstAccessControl` | `SetScObjectAcl` | `true` | `false` | Presence only (mutating) |
| 4 | `HstAccessControl` | `SetScVServerAcl` | `true` | `false` | Presence only (mutating) |
| 5 | `HstAccessControl` | `GetScObjectAcl` | `true` | `false` | Live read-only (`0,1`, invalid `0,0`) |
| 6 | `HstAccessControl` | `GetScVServerAcl` | `true` | `false` | Live missing-param / missing-id (`0`, `999999`) |
| 7 | `HstAccessControl` | `DeleteScObjectAcl` | `true` | `false` | Presence only (destructive) |
| 8 | `HstAccessControl` | `DeleteScVServerAcl` | `true` | `false` | Presence only (destructive) |
| 9 | `HstAccessControl` | `GetVisualViewForAccessRights` | `true` | `false` | Live read-only (`en-us,0,1`) |
| 10 | `HstAccessControl` | `AccessCheckToAdmGroup` | `true` | `false` | Live read-only (`FUNC_AREA_COMMON`) |
| 11 | `HstAccessControl` | `GetAccessibleFuncAreas` | `true` | `false` | Live read-only (`0,1,1093,1.0.0.0,false`) |
| 12 | `HstAccessControl` | `GetMappingFuncAreaToPolicies` | `true` | `false` | Live read-only (`1093,1.0.0.0`) |
| 13 | `HstAccessControl` | `GetMappingFuncAreaToSettings` | `true` | `false` | Live read-only (`1093,1.0.0.0`) |
| 14 | `HstAccessControl` | `GetMappingFuncAreaToTasks` | `true` | `false` | Live read-only (`1093,1.0.0.0`) |
| 15 | `HstAccessControl` | `GetMappingFuncAreaToReports` | `true` | `false` | Live read-only (`1093,1.0.0.0`) |
| 16 | `HstAccessControl` | `AddRole` | `true` | `false` | Presence only (mutating) |
| 17 | `HstAccessControl` | `UpdateRole` | `true` | `false` | Presence only (mutating) |
| 18 | `HstAccessControl` | `DeleteRole` | `true` | `false` | Presence only (destructive) |
| 19 | `HstAccessControl` | `GetRole` | `true` | `false` | Live read-only (`1`, empty/missing probes) |
| 20 | `HstAccessControl` | `FindRoles` | `true` | `false` | Live create + count + chunk + release |
| 21 | `HstAccessControl` | `GetTrustee` | `true` | `false` | Live read-only (`2`, type error with `int64`) |
| 22 | `HstAccessControl` | `FindTrustees` | `true` | `false` | Live create + count + chunk + release |
| 23 | `HstAccessControl` | `GetPolicyReadonlyNodes` | `true` | `false` | Live read-only (`KLEVP_NF_SECTION`) |
| 24 | `HstAccessControl` | `GetSettingsReadonlyNodes` | `true` | `false` | Live read-only (`KLEVP_NF_SECTION`) |
| 25 | `HstAccessControl` | `IsTaskTypeReadonly` | `true` | `false` | Live read-only (`test`) |
| 26 | `HstAccessControl` | `CheckEffectiveRights` | `true` | `false` | Live read-only (`FUNC_AREA_COMMON: 1`) |
| 27 | `SecurityPolicy` | `AddUser` | `true` | `false` | Missing-param probe (`pUser`) |
| 28 | `SecurityPolicy` | `DeleteUser` | `true` | `false` | Missing-param probe (`nUserId`) |
| 29 | `SecurityPolicy` | `UpdateUser` | `true` | `false` | Missing-param probe (`nUserId`) |
| 30 | `SecurityPolicy` | `GetUsers` | `true` | `false` | Live read-only (`-1,-1`, `-1,0`, `2,0`, `999999,0`) |
| 31 | `SecurityPolicy` | `ChangeUserPassword` | `true` | `false` | Missing-param probe (`nUserId`) |
| 32 | `SecurityPolicy` | `GetCurrentUserId` | `true` | `false` | Live read-only |
| 33 | `SecurityPolicy` | `GetCurrentUserTrusteeId` | `true` | `false` | Live read-only |
| 34 | `SecurityPolicy` | `GetCurrentUserId2` | `true` | `false` | Live read-only |
| 35 | `SecurityPolicy` | `UpdateTrustee` | `true` | `false` | Missing-param probe (`pUpdateData`) |
| 36 | `SecurityPolicy` | `SavePerUserData` | `true` | `false` | Missing-param probe (`pUserData`) |
| 37 | `SecurityPolicy` | `LoadPerUserData` | `true` | `false` | Live read-only |
| 38 | `SecurityPolicy` | `SavePerUserData2` | `true` | `false` | Missing-param probe (`lUserId`) |
| 39 | `SecurityPolicy` | `LoadPerUserData2` | `true` | `false` | Live read-only (`uid, "", 0`) |
| 40 | `SecurityPolicy` | `IsCurrentUserPassExpiration` | `true` | `false` | Live read-only |
| 41 | `SecurityPolicy3` | `AddSecurityGroup` | `true` | `false` | Missing-param probe (`pGrpParams`) |
| 42 | `SecurityPolicy3` | `UpdateSecurityGroup` | `true` | `false` | Missing-param probe (`lGrpId`) |
| 43 | `SecurityPolicy3` | `DeleteSecurityGroup` | `true` | `false` | Missing-param probe (`lGrpId`) |
| 44 | `SecurityPolicy3` | `AddUserIntoSecurityGroup` | `true` | `false` | Missing-param probe (`lUserId`) |
| 45 | `SecurityPolicy3` | `DeleteUserFromSecurityGroup` | `true` | `false` | Missing-param probe (`lUserId`) |
| 46 | `SecurityPolicy3` | `MoveUserIntoOtherSecurityGroup` | `true` | `false` | Missing-param probe (`lUserId`) |
| 47 | `SecurityPolicy3` | `AddTrusteeIntoSecurityGroup` | `true` | `false` | Missing-param probe (`llTrusteeId`) |
| 48 | `SecurityPolicy3` | `DeleteTrusteeFromSecurityGroup` | `true` | `false` | Missing-param probe (`llTrusteeId`) |
| 49 | `SecurityPolicy3` | `MoveTrusteeIntoOtherSecurityGroup` | `true` | `false` | Missing-param probe (`llTrusteeId`) |
| 50 | `SecurityPolicy3` | `CloseUserConnections` | `true` | `false` | Missing-param probe (`lUserId`) |
| 51 | `TotpGlobalSettings` | `Set2FaRequiredForAll` | `true` | `false` | Missing-param returned `{}` (no-op verified) |
| 52 | `TotpGlobalSettings` | `Get2FaRequiredForAll` | `true` | `false` | Live read-only (`true`) |
| 53 | `TotpGlobalSettings` | `SetTotpGlobalSettings` | `true` | `false` | Missing-param probe (`pSettings`) |
| 54 | `TotpGlobalSettings` | `GetTotpGlobalSettings` | `true` | `false` | Live read-only |
| 55 | `TotpGlobalSettings` | `IfCanConfigure2FaSettings` | `true` | `false` | Live read-only |
| 56 | `TotpUserSettings` | `ClearUserSecret` | `true` | `false` | Missing-param probe (`llTrusteeId`) |
| 57 | `TotpUserSettings` | `IfCanClearUser2FaSecret` | `true` | `false` | Live read-only (current trustee + `999999`) |
| 58 | `TotpUserSettings` | `AddUserToTotpRequrementExceptions` | `true` | `false` | Missing-param probe (`llTrusteeId`); note vendor typo |
| 59 | `TotpUserSettings` | `IfEnabled2FaForUser` | `true` | `false` | Live read-only (current trustee, empty, `999999`) |
| 60 | `TotpUserSettings` | `Check2FaForUser` | `true` | `false` | Missing-param probe (`wstrKey`) |
| 61 | `TotpUserSettings` | `AddUserToSetupAllowedList` | `true` | `false` | MFA gate probe (`KLSTD 1184`) |
| 62 | `TotpUserSettings` | `ClearUserSecret2` | `true` | `false` | Missing-param probe (`llTrusteeId`) |
| 63 | `CgwHelper` | `GetSlaveServerLocation` | `true` | `false` | Missing-param + missing-id (`999999`) |
| 64 | `CgwHelper` | `GetSlaveServerVsLocation` | `true` | `false` | Missing-param + missing-id (`999999`) |
| 65 | `CgwHelper` | `GetNagentLocation` | `true` | `false` | Missing-param + missing host (`KLSTD 1195`) |
| 66 | `GatewayConnection` | `PrepareGatewayConnection` | `true` | `false` | Presence only (opens tunnel) |
| 67 | `GatewayConnection` | `PrepareGatewayConnectionToSecondaryServer` | `true` | `false` | Presence only (opens tunnel) |
| 68 | `GatewayConnection` | `PrepareTunnelConnection` | `true` | `false` | Presence only (opens tunnel) |
| 69 | `GatewayConnection` | `PrepareHybridGatewayConnectionToSecondaryServerPort` | `true` | `false` | Presence only (opens tunnel) |
| 70 | `GatewayConnection` | `CloseHybridGatewayConnectionToSecondaryServerPort` | `true` | `false` | Presence only (closes tunnel) |
| 71 | `GroupSync` | `GetSyncInfo` | `true` | `false` | Missing-param probes |
| 72 | `GroupSync` | `GetSyncHostsInfo` | `true` | `false` | Missing-param probes |
| 73 | `GroupSync` | `GetSyncDeliveryTime` | `true` | `false` | Missing-param + access denied (`KLSTD 1184`) |
| 74 | `GroupSyncIterator` | `GetNextItems` | `true` | `false` | Missing-param + missing iterator (`KLSTD 1186`) |
| 75 | `GroupSyncIterator` | `ReleaseIterator` | `true` | `false` | Missing-param + silent missing iterator (`{}`) |
| 76 | `ServerHierarchy` | `GetChildServers` | `true` | `false` | Live read-only (`empty`, `-1`, `0`) |
| 77 | `ServerHierarchy` | `GetServerInfo` | `true` | `false` | Missing-param probes |
| 78 | `ServerHierarchy` | `RegisterServer` | `true` | `false` | Presence only (mutating) |
| 79 | `ServerHierarchy` | `DelServer` | `true` | `false` | Presence only (destructive) |
| 80 | `ServerHierarchy` | `UpdateServer` | `true` | `false` | Presence only (mutating) |
| 81 | `ServerHierarchy` | `FindSlaveServers` | `true` | `false` | Live create + count + release (`wstrIterator`) |
| 82 | `VServers` | `GetVServers` | `true` | `false` | Live read-only (`empty`, `-1`, `0`) |
| 83 | `VServers` | `GetVServerInfo` | `true` | `false` | Missing-param + missing-id (`999999`) |
| 84 | `VServers` | `AddVServerInfo` | `true` | `false` | Presence only (mutating) |
| 85 | `VServers` | `UpdateVServerInfo` | `true` | `false` | Presence only (mutating) |
| 86 | `VServers` | `DelVServer` | `true` | `false` | Presence only (destructive) |
| 87 | `VServers` | `MoveVServer` | `true` | `false` | Presence only (mutating) |
| 88 | `VServers` | `SetPermissions` | `true` | `false` | Presence only (mutating) |
| 89 | `VServers` | `GetPermissions` | `true` | `false` | Missing-param + missing-id (`999999`) |
| 90 | `VServers` | `RecallCertAndCloseConnections` | `true` | `false` | Presence only (destructive) |
| 91 | `VServers2` | `GetVServerStatistic` | `true` | `false` | Live read-only (`empty`, `0`, `-1`, `999999`) |
| 92 | `VServers2` | `GetVServerStatistic2` | `true` | `false` | Live read-only (`empty`, `0,30`, `-1,30`) |

Control check on `TotpUserSettings` spelling:
- `Limits.IsMethodPresent("TotpUserSettings", "AddUserToTotpRequrementExceptions")` -> `true`
- `Limits.IsMethodPresent("TotpUserSettings", "AddUserToTotpRequirementExceptions")` -> `false`

## `KLSTD 1194` and observed error codes

All errors below were returned with **HTTP 200** inside `PxgError`:

| Call | Module | Code / Subcode | Trigger / Observed message |
| --- | --- | --- | --- |
| `<Class>.DoesNotExistProbe {}` (all 12 classes) | `KLSTD` | `1194 / 0` | Method does not exist control |
| `Limits.IsMethodPresent {"strClassName": ...}` | `KLSTD` | `1187 / 0` | `Bad parameter "strClass"` |
| `HstAccessControl.GetScObjectAcl {}` / `(0, 0)` | `KLSTD` | `1187 / 0` | `Bad parameter "nObjType"` |
| `HstAccessControl.GetScVServerAcl {}` / `(0)` | `KLSTD` | `1187 / 0` | `Bad parameter "nId"` |
| `HstAccessControl.GetScVServerAcl (999999)` | `KLSTD` | `1186 / 0` | `Object not found` |
| `HstAccessControl.GetVisualViewForAccessRights {}` | `KLSTD` | `1187 / 0` | `Bad parameter "wstrLangCode"` |
| `HstAccessControl.AccessCheckToAdmGroup {}` or `szwFuncArea=""` | `KLSTD` | `1187 / 0` | `Bad parameter "szwFuncArea"` |
| `HstAccessControl.GetAccessibleFuncAreas {}` or `szwProduct=""` | `KLSTD` | `1187 / 0` | `Bad parameter "szwProduct"` |
| `HstAccessControl.GetMappingFuncAreaTo* {}` | `KLSTD` | `1187 / 0` | `Bad parameter "szwProduct"` |
| `HstAccessControl.FindRoles {}` / `pFieldsToReturn=[]` | `KLSTD` | `1187 / 0` | `Bad parameter "pFieldsToReturn"` |
| `HstAccessControl.FindTrustees {}` / `pFieldsToReturn=[]` | `KLSTD` | `1187 / 0` | `Bad parameter "pFieldsToReturn"` |
| `HstAccessControl.GetRole (nId, pFieldsToReturn=[])` | `KLSTD` | `1187 / 0` | `Bad parameter "vecFieldsToReturn"` (internal name!) |
| `HstAccessControl.GetRole (nId, vecFieldsToReturn=[...])` | `KLSTD` | `1187 / 0` | `Bad parameter "pFieldsToReturn"` |
| `HstAccessControl.GetTrustee (nId=int64, ...)` | `KLSTD` | `1192 / 0` | `Impossible convert value 'nId' with type 'int64' to 'int'` |
| `HstAccessControl.GetTrustee (nId, vecFieldsToReturn=[...])` | `KLSTD` | `1187 / 0` | `Bad parameter "pFieldsToReturn"` |
| `HstAccessControl.GetPolicyReadonlyNodes {}` | `KLSTD` | `1187 / 0` | `Bad parameter "szwProduct"` |
| `HstAccessControl.GetSettingsReadonlyNodes {}` | `KLSTD` | `1187 / 0` | `Bad parameter "szwProduct"` |
| `HstAccessControl.IsTaskTypeReadonly {}` | `KLSTD` | `1187 / 0` | `Bad parameter "szwProduct"` |
| `HstAccessControl.CheckEffectiveRights {}` | `KLSTD` | `1187 / 0` | `Bad parameter "llTrusteeId"` |
| `HstAccessControl.CheckEffectiveRights (szwProduct="")` | `KLSTD` | `1187 / 0` | `Bad parameter "szwProduct"` |
| `SecurityPolicy.GetUsers {}` / `lUserId=0` / `nUserId=...` | `KLSTD` | `1187 / 0` | `Bad parameter "nUserId"` (expects `lUserId != 0`!) |
| `SecurityPolicy.DeleteUser {}` / `UpdateUser {}` / `ChangeUserPassword {}` | `KLSTD` | `1187 / 0` | `Bad parameter "nUserId"` (doc says `lUserId`) |
| `SecurityPolicy.UpdateTrustee {}` | `KLSTD` | `1187 / 0` | `Bad parameter "pUpdateData"` (doc says `pUserData`) |
| `SecurityPolicy.LoadPerUserData2 (binUserId={"type":"binary",...})` | `KLSTD` | `1192 / 0` | `Impossible convert value 'binUserId' with type 'params' to 'string'` |
| `SecurityPolicy.AddUser {}` | `KLSTD` | `1187 / 0` | `Bad parameter "pUser"` |
| `SecurityPolicy.SavePerUserData {}` | `KLSTD` | `1187 / 0` | `Bad parameter "pUserData"` |
| `SecurityPolicy.SavePerUserData2 {}` | `KLSTD` | `1187 / 0` | `Bad parameter "lUserId"` |
| `SecurityPolicy3.* {}` | `KLSTD` | `1187 / 0` | First required parameter (`pGrpParams`, `lGrpId`, `lUserId`, or `llTrusteeId`) |
| `TotpGlobalSettings.SetTotpGlobalSettings {}` | `KLSTD` | `1187 / 0` | `Bad parameter "pSettings"` |
| `TotpUserSettings.IfCanClearUser2FaSecret ({"type":"long",...})` | `KLSTD` | `1192 / 0` | `Impossible convert value 'llTrusteeId' with type 'params' to 'int64'` |
| `TotpUserSettings.IfEnabled2FaForUser ({"type":"long",...})` | `KLSTD` | `1192 / 0` | `Impossible convert value 'llTrusteeId' with type 'params' to 'int64'` |
| `TotpUserSettings.IfEnabled2FaForUser (999999)` | `KLSTD` | `1186 / 0` | `Object not found` |
| `TotpUserSettings.AddUserToSetupAllowedList {}` | **`KLSTD`** | **`1184 / 0`** | `Current session was not created with MFA` |
| `TotpUserSettings.Check2FaForUser {}` | `KLSTD` | `1187 / 0` | `Bad parameter "wstrKey"` |
| `TotpUserSettings.ClearUserSecret {}` / `ClearUserSecret2 {}` / `AddUserToTotpRequrementExceptions {}` | `KLSTD` | `1187 / 0` | `Bad parameter "llTrusteeId"` |
| `CgwHelper.GetSlaveServerLocation (999999)` | `KLSTD` | `1186 / 0` | `Object not found` |
| `CgwHelper.GetSlaveServerVsLocation (999999, "missing")` | `KLSTD` | `1186 / 0` | `Object not found` |
| `CgwHelper.GetNagentLocation ("missing")` | **`KLSTD`** | **`1195 / 0`** | `Resource is unavailable` |
| `GroupSync.GetSyncInfo (999999, [])` | `KLSTD` | `1187 / 0` | `Bad parameter "arrFieldsToReturn"` |
| `GroupSync.GetSyncInfo (999999, ["KLSYN_ID"])` | `KLSTD` | `1187 / 0` | `Bad parameter "KLSYN_ID"` (invalid field name) |
| `GroupSync.GetSyncHostsInfo (999999, [], [], 60)` | `KLSTD` | `1187 / 0` | `Bad parameter "arrFieldsToReturn"` |
| `GroupSync.GetSyncDeliveryTime (999999, "missing")` | **`KLSTD`** | **`1184 / 0`** | `Access denied` |
| `GroupSyncIterator.GetNextItems ("missing", 10)` | `KLSTD` | `1186 / 0` | `Object "missing" is absent` |
| `ServerHierarchy.GetServerInfo {}` / `(999999, ["KLSRVH_SRV_ID"])` | `KLSTD` | `1187 / 0` | `Bad parameter "nId"` (doc says `lServer`) |
| `ServerHierarchy.FindSlaveServers {}` | `KLSTD` | `1187 / 0` | `Bad parameter "pFieldsToReturn"` |
| `VServers.GetVServerInfo (999999, [])` | `KLSTD` | `1186 / 0` | `Object not found` |
| `VServers.GetPermissions (999999)` | `KLSTD` | `1186 / 0` | `Object not found` |
| `VServers2.GetVServerStatistic (-1)` | `KLSTD` | `1187 / 0` | `Bad parameter "lVsId"` |
| `VServers2.GetVServerStatistic (999999)` | `KLSTD` | `1186 / 0` | `Object not found` |

## Key caveats and doc-vs-live mismatches

1. **Vendor typo `AddUserToTotpRequrementExceptions`**: Missing `i` in `Requirement`. Verified live via `Limits.IsMethodPresent` (`Requrement` = `true`, `Requirement` = `false`).
2. **Vendor typo `FUNC_AREA_GERENAL`**: Returned in `HstAccessControl.GetVisualViewForAccessRights` under `"1093|1.0.0.0"`.
3. **Vendor spelling `KLVSRV_MOBILIES`**: Returned in `VServers2.GetVServerStatistic` and `GetVServerStatistic2`.
4. **`SecurityPolicy.GetUsers(-1, -1)` duplicates rows**: Passing `lVsId = -1` returned `4` entries (each of the 2 users twice); passing `lVsId = 0` returned `2` unique entries. Passing `lUserId = 0` fails with `KLSTD 1187 Bad parameter "nUserId"`; use `-1` for all users.
5. **Misleading server error parameter names**:
   - `SecurityPolicy.GetUsers` accepts `lUserId` (not `nUserId`), yet rejects missing/`0` with `Bad parameter "nUserId"`.
   - `HstAccessControl.GetRole` and `GetTrustee` require non-empty `pFieldsToReturn`; passing `[]` complains about internal name `vecFieldsToReturn`, while passing only `vecFieldsToReturn` complains about `pFieldsToReturn`.
   - `SecurityPolicy.UpdateTrustee` reports `Bad parameter "pUpdateData"` when missing (doc says `pUserData`).
   - `ServerHierarchy.GetServerInfo` reports `Bad parameter "nId"` when missing (doc says `lServer`).
6. **Scalar wire types over JSON**:
   - `llTrusteeId` (`int64`) must be passed as a JSON number (`844424930131970`), NOT `{"type": "long", "value": ...}` (rejected with `KLSTD 1192`).
   - `binUserId` in `LoadPerUserData2` must be passed as a JSON string (`""` or base64), NOT `{"type": "binary", "value": ...}` (rejected with `KLSTD 1192`).
7. **Non-`PxgRetVal` response envelopes requiring `rawDecode: true`**:
   - `HstAccessControl.GetScObjectAcl` -> `{"pAclParams": {...}}`
   - `HstAccessControl.GetVisualViewForAccessRights` -> `{"pViewParams": {...}}`
   - `HstAccessControl.GetAccessibleFuncAreas` -> `{"pFuncAreasArray": [...]}`
   - `HstAccessControl.FindRoles` -> `{"PxgRetVal": <count>, "strAccessor": "..."}`
   - `HstAccessControl.FindTrustees` -> `{"PxgRetVal": <count>, "strAccessor": "..."}`
   - `SecurityPolicy.GetCurrentUserId` -> `{"PxgRetVal": <bool>, "lUserId": <int>}`
   - `SecurityPolicy.GetCurrentUserId2` -> `{"binSystemId": <string|null>, "lUserId": <int>, "nType": <int>, "wstrDisplayName": <string>}`
   - `TotpGlobalSettings.GetTotpGlobalSettings` -> `{"pSettings": {"TotpForbidConfigureMFA": <bool>, "TotpIssuer": <string>}}`
   - `TotpGlobalSettings.IfCanConfigure2FaSettings` -> `{"PxgRetVal": <bool>, "bLoggedInUsing2FA": <bool>}`
   - `TotpUserSettings.IfCanClearUser2FaSecret` -> `{"PxgRetVal": <bool>, "bLoggedInUsing2FA": <bool>}`
   - `ServerHierarchy.FindSlaveServers` -> `{"PxgRetVal": <count>, "wstrIterator": "..."}` (**note `wstrIterator`, not `strAccessor`!**)
8. **`GetTrustee` vs `FindTrustees` ID format**: `GetTrustee(2, pFieldsToReturn=["id", "dn"])` returns `"id": "WIN-SID-010100000000000200000000"` (string SID), whereas `FindTrustees` chunks return `"id": {"type": "binary", "value": "..."}` (wrapped binary).
9. **`VServers2.GetVServerStatistic(-1)` fails; `GetVServerStatistic2(-1, 30)` succeeds**: Use `lVsId = 0` for the main Administration Server with `GetVServerStatistic`. `KLVSRV_CREATED` returns `{"type": "datetime", "value": ""}` on the main server.
10. **Silent no-ops**:
    - `TotpGlobalSettings.Set2FaRequiredForAll {}` returns `{}` without changing state.
    - `GroupSyncIterator.ReleaseIterator {"szwIterator": "missing"}` returns `{}` rather than `KLSTD 1186`.
    - `TotpUserSettings.IfEnabled2FaForUser {}` returns `{"PxgRetVal": 0}` instead of `KLSTD 1187`.
    - `TotpUserSettings.IfCanClearUser2FaSecret {"llTrusteeId": 999999}` returns `{"PxgRetVal": false, "bLoggedInUsing2FA": false}` instead of `KLSTD 1186`.
11. **MFA session requirement**: `TotpUserSettings.AddUserToSetupAllowedList` returned `KLSTD 1184: Current session was not created with MFA` for a non-MFA `KSCBasic` session. Per KSC docs, `TotpGlobalSettings.Set2FaRequiredForAll` and `SetTotpGlobalSettings` also require `IfCanConfigure2FaSettings` to return `true` AND `bLoggedInUsing2FA == true`.

## Observed wire shapes

### `SecurityPolicy.GetUsers(-1, 0)`

```json
{
  "PxgRetVal": [
    {
      "type": "params",
      "value": {
        "KLSPL_USER_DESCRIPTION": "",
        "KLSPL_USER_ENABLED": true,
        "KLSPL_USER_FULL_NAME": "",
        "KLSPL_USER_ID": 2,
        "KLSPL_USER_MAIL": "",
        "KLSPL_USER_NAME": "kscadmin",
        "KLSPL_USER_PHONE": "",
        "KLSPL_USER_PWD_FORCE_CHANGE": false,
        "KLSPL_USER_PWD_START_TIME": {"type": "datetime", "value": "2026-12-18T07:40:06Z"},
        "KLSPL_USER_REQUEST_PASSWORD": false,
        "KLSPL_USER_SERVICE": false,
        "KLSPL_USER_UIS": false
      }
    }
  ]
}
```

### `HstAccessControl.GetScObjectAcl(0, 1)`

```json
{
  "pAclParams": {
    "allowed": [
      {
        "type": "params",
        "value": {
          "account": {"type": "params", "value": {"bUserGloper": false, "bUserService": false, "dn": "ServiceNwcGroup", "kscInternalUserId": 1}},
          "inerasable": true,
          "permissions": [
            {
              "type": "params",
              "value": {
                "data": {"type": "params", "value": {"FUNC_AREA_COMMON": {"type": "params", "value": {"operation_mask": 1, "product": "1093", "version": "1.0.0.0"}}}},
                "desc": "",
                "dn": "",
                "type": ""
              }
            }
          ],
          "read_only": true
        }
      }
    ],
    "denied": [],
    "inherited": true,
    "roles": [
      {
        "type": "params",
        "value": {
          "account": {"type": "params", "value": {"bUserGloper": true, "bUserService": false, "dn": "kscadmin", "kscInternalUserId": 2}},
          "inerasable": false,
          "read_only": false,
          "roles": ["<role-uuid>"]
        }
      }
    ]
  }
}
```

### `HstAccessControl.GetAccessibleFuncAreas(0, 1, "1093", "1.0.0.0", false)`

```json
{
  "pFuncAreasArray": [
    "1093|1.0.0.0|FUNC_AREA_COMMON",
    "1093|1.0.0.0|FUNC_AREA_CONNECTIVITIES"
  ]
}
```

### `TotpGlobalSettings.GetTotpGlobalSettings` / `IfCanConfigure2FaSettings`

```json
{"pSettings": {"TotpForbidConfigureMFA": false, "TotpIssuer": "ksc.localhost"}}
{"PxgRetVal": true, "bLoggedInUsing2FA": false}
```

### `VServers2.GetVServerStatistic(0)` / `GetVServerStatistic2(-1, 30)`

```json
{
  "PxgRetVal": {
    "KLVSRV_AGENTS": 0,
    "KLVSRV_CREATED": {"type": "datetime", "value": ""},
    "KLVSRV_GROUPS": 1,
    "KLVSRV_HOSTS": 0,
    "KLVSRV_LICENSES": [],
    "KLVSRV_MDMIOS": 0,
    "KLVSRV_MOBILIES": 0,
    "KLVSRV_PRODUCTS": {"type": "params", "value": null},
    "KLVSRV_PRODUCTS_2": {"type": "params", "value": null},
    "KLVSRV_USERS": 2
  }
}
```

### `ServerHierarchy.FindSlaveServers`

```json
{"PxgRetVal": 0, "wstrIterator": "<opaque-accessor-id>"}
```

## Exact `registry.go` allowlist entries

Implemented by `accessTopologyMethodPolicies() map[string]methodPolicy` in `adapter/internal/kscapi/access_control.go`. To register in `registry.go`, add:

```go
registerMethodPolicies(accessTopologyMethodPolicies())
```

Complete 92-entry policy map:

```go
// HstAccessControl (26)
W6MethodHstAccessModifyScObjectAcl:         {replayUnsafe: true, ackOnly: true},
W6MethodHstAccessModifyScVServerAcl:        {replayUnsafe: true, ackOnly: true},
W6MethodHstAccessSetScObjectAcl:            {replayUnsafe: true, ackOnly: true},
W6MethodHstAccessSetScVServerAcl:           {replayUnsafe: true, ackOnly: true},
W6MethodHstAccessGetScObjectAcl:            {rawDecode: true},
W6MethodHstAccessGetScVServerAcl:           {rawDecode: true},
W6MethodHstAccessDeleteScObjectAcl:         {replayUnsafe: true, ackOnly: true},
W6MethodHstAccessDeleteScVServerAcl:        {replayUnsafe: true, ackOnly: true},
W6MethodHstAccessGetVisualView:             {rawDecode: true},
W6MethodHstAccessCheckToAdmGroup:           {},
W6MethodHstAccessGetAccessibleFuncAreas:    {rawDecode: true},
W6MethodHstAccessGetMapFuncAreaToPolicies:  {},
W6MethodHstAccessGetMapFuncAreaToSettings:  {},
W6MethodHstAccessGetMapFuncAreaToTasks:     {},
W6MethodHstAccessGetMapFuncAreaToReports:   {},
W6MethodHstAccessAddRole:                   {replayUnsafe: true},
W6MethodHstAccessUpdateRole:                {replayUnsafe: true},
W6MethodHstAccessDeleteRole:                {replayUnsafe: true, ackOnly: true},
W6MethodHstAccessGetRole:                   {},
W6MethodHstAccessFindRoles:                 {replayUnsafe: true, rawDecode: true},
W6MethodHstAccessGetTrustee:                {},
W6MethodHstAccessFindTrustees:              {replayUnsafe: true, rawDecode: true},
W6MethodHstAccessGetPolicyReadonlyNodes:    {},
W6MethodHstAccessGetSettingsReadonlyNodes:  {},
W6MethodHstAccessIsTaskTypeReadonly:        {},
W6MethodHstAccessCheckEffectiveRights:      {},

// SecurityPolicy (14)
W6MethodSecPolicyAddUser:                     {replayUnsafe: true},
W6MethodSecPolicyDeleteUser:                  {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicyUpdateUser:                  {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicyGetUsers:                    {},
W6MethodSecPolicyChangeUserPassword:          {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicyGetCurrentUserId:            {rawDecode: true},
W6MethodSecPolicyGetCurrentUserTrusteeId:     {},
W6MethodSecPolicyGetCurrentUserId2:           {rawDecode: true},
W6MethodSecPolicyUpdateTrustee:               {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicySavePerUserData:             {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicyLoadPerUserData:             {},
W6MethodSecPolicySavePerUserData2:            {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicyLoadPerUserData2:            {},
W6MethodSecPolicyIsCurrentUserPassExpiration: {},

// SecurityPolicy3 (10)
W6MethodSecPolicy3AddSecurityGroup:                {replayUnsafe: true},
W6MethodSecPolicy3UpdateSecurityGroup:             {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicy3DeleteSecurityGroup:             {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicy3AddUserIntoSecurityGroup:        {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicy3DeleteUserFromSecurityGroup:     {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicy3MoveUserIntoOtherSecurityGroup:  {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicy3AddTrusteeIntoSecurityGroup:     {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicy3DeleteTrusteeFromSecurityGroup:  {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicy3MoveTrusteeIntoOtherSecGroup:    {replayUnsafe: true, ackOnly: true},
W6MethodSecPolicy3CloseUserConnections:            {replayUnsafe: true, ackOnly: true},

// TotpGlobalSettings (5)
W6MethodTotpGlobalSet2FaRequiredForAll:   {replayUnsafe: true, ackOnly: true},
W6MethodTotpGlobalGet2FaRequiredForAll:   {},
W6MethodTotpGlobalSetSettings:            {replayUnsafe: true, ackOnly: true},
W6MethodTotpGlobalGetSettings:            {rawDecode: true},
W6MethodTotpGlobalIfCanConfigure2Fa:      {rawDecode: true},

// TotpUserSettings (7)
W6MethodTotpUserClearSecret:              {replayUnsafe: true, ackOnly: true},
W6MethodTotpUserIfCanClear2FaSecret:      {rawDecode: true},
W6MethodTotpUserAddToTotpRequrementExcep: {replayUnsafe: true, ackOnly: true},
W6MethodTotpUserIfEnabled2FaForUser:      {},
W6MethodTotpUserCheck2FaForUser:          {replayUnsafe: true},
W6MethodTotpUserAddToSetupAllowedList:    {replayUnsafe: true, ackOnly: true},
W6MethodTotpUserClearSecret2:             {replayUnsafe: true, ackOnly: true},

// CgwHelper (3)
W6MethodCgwGetSlaveServerLocation:   {},
W6MethodCgwGetSlaveServerVsLocation: {},
W6MethodCgwGetNagentLocation:        {},

// GatewayConnection (5)
W6MethodGwPrepareConnection:            {replayUnsafe: true, rawDecode: true},
W6MethodGwPrepareToSecondaryServer:     {replayUnsafe: true, rawDecode: true},
W6MethodGwPrepareTunnelConnection:      {replayUnsafe: true, rawDecode: true},
W6MethodGwPrepareHybridToSecondaryPort: {replayUnsafe: true},
W6MethodGwCloseHybridToSecondaryPort:   {replayUnsafe: true, ackOnly: true},

// GroupSync (3)
W6MethodGroupSyncGetInfo:         {},
W6MethodGroupSyncGetHostsInfo:    {replayUnsafe: true},
W6MethodGroupSyncGetDeliveryTime: {},

// GroupSyncIterator (2)
W6MethodGroupSyncIterGetNextItems: {replayUnsafe: true, rawDecode: true},
W6MethodGroupSyncIterRelease:      {replayUnsafe: true, ackOnly: true},

// ServerHierarchy (6)
W6MethodSrvHierGetChildServers:  {},
W6MethodSrvHierGetServerInfo:    {},
W6MethodSrvHierRegisterServer:   {replayUnsafe: true},
W6MethodSrvHierDelServer:        {replayUnsafe: true, ackOnly: true},
W6MethodSrvHierUpdateServer:     {replayUnsafe: true, ackOnly: true},
W6MethodSrvHierFindSlaveServers: {replayUnsafe: true, rawDecode: true},

// VServers (9)
W6MethodVServersGetVServers:         {},
W6MethodVServersGetVServerInfo:      {},
W6MethodVServersAddVServerInfo:      {replayUnsafe: true},
W6MethodVServersUpdateVServerInfo:   {replayUnsafe: true, ackOnly: true},
W6MethodVServersDelVServer:          {replayUnsafe: true, rawDecode: true},
W6MethodVServersMoveVServer:         {replayUnsafe: true, rawDecode: true},
W6MethodVServersSetPermissions:      {replayUnsafe: true, ackOnly: true},
W6MethodVServersGetPermissions:      {},
W6MethodVServersRecallCertAndClose:  {replayUnsafe: true, ackOnly: true},

// VServers2 (2)
W6MethodVServers2GetStatistic:  {},
W6MethodVServers2GetStatistic2: {},
```
