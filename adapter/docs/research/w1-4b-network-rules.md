# W1.4b network, move rule, subnet, and AD OU wire shapes

26 December 2026 · Live probe against KSC Linux `17.0.0.3992` (`kscl17-server-1` at `https://ksc.localhost:13299`) · Pure-Go implementation: `adapter/internal/kscapi/network_rules.go`

## Sources

Official KSC 17 Open API reference pages consulted before probing:

- [HostMoveRules](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00561.html) and [move rule attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00132.html)
- [ScanDiapasons](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00615.html) and [diapason attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00025.html)
- [NlaDefinedNetworks](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00597.html) and [NLA network attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00197.html)
- [SubnetMasks](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00636.html)
- [AdHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00524.html) and [AD OU attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00015.html)
- [Limits::IsMethodPresent](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00583_a409194ee61345de5b2ef7215c19767d7.html)

## Method parity (`Limits.IsMethodPresent` and `KLSTD 1194`)

Calling `POST /api/v1.0/Limits.IsMethodPresent` with `{"strInstance": "", "strClass": "<Class>", "strMethod": "<Method>"}` returned `{"PxgRetVal": true}` for all **30** methods across the five classes, and `{"PxgRetVal": false}` for the negative control `NoSuchClass.NoSuchMethod`. Note that omitting `strInstance` or passing `strClassName`/`strMethodName` failed with `KLSTD 1187`.

No invoked method returned `KLSTD 1194` (unimplemented method). Every method was checked either with a read-only call or a guaranteed-non-mutating validation probe; `ScanDiapasons.NotifyDpnsTask` and `NlaDefinedNetworks.AddNetwork` were verified only via `Limits.IsMethodPresent` so the probe did not trigger a discovery scan or create a network.

| Class | Method | `IsMethodPresent` | Live probe type | Observed HTTP / `PxgError` |
| --- | --- | --- | --- | --- |
| `HostMoveRules` | `AddRule` | `true` | `{}` validation | 200 / `KLPAR 1044` |
| `HostMoveRules` | `UpdateRule` | `true` | `nRule: 999999, pRuleInfo: {}` | 200 / `KLSTD 1186` |
| `HostMoveRules` | `UpdateRules` | `true` | `pRulesInfo: []` | 200 / none (`{}`) |
| `HostMoveRules` | `DeleteRule` | `true` | `nRule: 999999` | 200 / none (`{}`) |
| `HostMoveRules` | `SetRulesOrder` | `true` | `pRules: [999999]` | 200 / none (`{}`) |
| `HostMoveRules` | `GetRule` | `true` | `999999` / `0` / `-1` | 200 / `KLSTD 1186` / `1187` / `1187` |
| `HostMoveRules` | `GetRules` | `true` | `[]` / all fields / unknown field | 200 / `KLSTD 1187` / `null` / `null` |
| `HostMoveRules` | `ExecuteRulesNow` | `true` | `nGroupId: 999999, pRules: [], nOptions: 0` | 200 / `KLSTD 1186` |
| `ScanDiapasons` | `AddDiapason` | `true` | `{}` validation | 200 / `KLPAR 1044` |
| `ScanDiapasons` | `UpdateDiapason` | `true` | `idDiapason: 999999, pInfo: {}` | 200 / none (`PxgRetVal: true`, `pInvalidIntervals: {}`) |
| `ScanDiapasons` | `RemoveDiapason` | `true` | `idDiapason: 999999` | 200 / none (`{}`) |
| `ScanDiapasons` | `GetDiapason` | `true` | `1` / `999999` / `0` / `[]` fields | 200 / object / `KLSTD 1186` / `1187` / `1187` |
| `ScanDiapasons` | `GetDiapasons` | `true` | all fields / `ILS` only / `[]` | 200 / accessor / accessor / `KLSTD 1187` |
| `ScanDiapasons` | `NotifyDpnsTask` | `true` | presence only (avoids scan restart) | not invoked |
| `NlaDefinedNetworks` | `AddNetwork` | `true` | presence only (avoids object creation) | not invoked |
| `NlaDefinedNetworks` | `SetNetworkInfo` | `true` | `{"NLANTWK_NETWORK_ID": 999999}` | 200 / `KLSTD 3100` |
| `NlaDefinedNetworks` | `GetNetworkInfo` | `true` | `999999` / `0` / `-1` | 200 / `{"pNetwork": null}` / `{"pNetwork": null}` / `KLSTD 1187` |
| `NlaDefinedNetworks` | `GetNetworksList` | `true` | `{}` | 200 / `{"pNetworks": null}` |
| `NlaDefinedNetworks` | `DeleteNetwork` | `true` | `nNetworkId: 999999` | 200 / none (`{}`) |
| `SubnetMasks` | `CreateSubnet` | `true` | `pSubnetSettings: {}` | 200 / `KLSTD 1199` |
| `SubnetMasks` | `ModifySubnet` | `true` | `0, 0, {}` | 200 / none (`{"PxgRetVal": ""}`) |
| `SubnetMasks` | `DeleteSubnet` | `true` | `0, 0` | 200 / none (`{}`) |
| `AdHosts` | `GetChildComputers` | `true` | `idOU: 0` / `999999` / `[]` fields | 200 / accessor (0) / accessor (0) / `KLSTD 1187` |
| `AdHosts` | `GetChildOUs` | `true` | `idOU: 0` / `999999` / `adhst_enable_ad_scan` | 200 / accessor (0) / accessor (0) / `KLSTD 1187` |
| `AdHosts` | `GetOU` | `true` | `0` / `999999` / `-1` / `[]` fields | 200 / root object / `KLSTD 1186` / `1187` / `{}` |
| `AdHosts` | `UpdateOU` | `true` | `idOU: 999999, pData: {}` | 200 / `KLSTD 1187` |
| `AdHosts` | `FindAdGroups` | `true` | all fields / ordered / `adhst_id: 999999` | 200 / `PxgRetVal: 0`, `wstrIterator` |
| `AdHosts` | `GetChildComputer` | `true` | `999999` / `-1` | 200 / `KLSTD 1186` / `1187` |
| `AdHosts` | `AddOU` | `true` | `"", ""` | 200 / `KLSTD 1187` |
| `AdHosts` | `RemoveOU` | `true` | `""` | 200 / `KLSTD 1187` |

## Verified request and response keys

### `HostMoveRules`

- **`GetRules`**: request `{"pFields": ["KLHST_MR_ID", ...]}` (non-empty array required; `[]` returns `KLSTD 1187`). Response returns `{"PxgRetVal": null}` when empty, or an array of `{"type": "params", "value": {...}}` / plain objects when populated (empty array decoder must tolerate `null` and both wrapped/unwrapped rows conservatively once rules are created in a write test).
- **`GetRule`**: request `{"nRule": <id>}` (`id > 0`). Missing positive ID returns `KLSTD 1186`; `0` or `-1` returns `KLSTD 1187`.
- **`AddRule`**: request `{"pRuleInfo": {...}}`. Required keys per spec: `KLHST_MR_DN`, `KLHST_MR_Group`, `KLHST_MR_Options`, `KLHST_MR_Query`. Optional: `KLHST_MR_Enabled`, `KLHST_MR_AutoDelete`, `KLHST_MR_Type`, `KLHST_MR_Custom`, `KLHST_MR_SPECIAL`. Returns `PxgRetVal` (int rule ID).
- **`UpdateRule`**: request `{"nRule": <id>, "pRuleInfo": {...}}`. Returns `{}` (void). Missing ID returns `KLSTD 1186`.
- **`UpdateRules`**: request `{"pRulesInfo": [...]}`. Empty array is a no-op `{}`.
- **`DeleteRule`**: request `{"nRule": <id>}`. Missing ID `999999` returned `{}` with no error (silent no-op).
- **`SetRulesOrder`**: request `{"pRules": [<int>, ...]}`. Unknown ID `[999999]` returned `{}` with no error.
- **`ExecuteRulesNow`**: request `{"nGroupId": <id>, "pRules": [<int>, ...], "nOptions": 0|1}`. Returns `strActionGuid` for polling with `AsyncActionStateChecker.CheckActionState`. Missing group returned `KLSTD 1186`.

### `ScanDiapasons`

- **`GetDiapasons`**: request `{"vecFieldsToReturn": [...], "lMaxLifeTime": 1..7200}`. Returns `{"PxgRetVal": "<accessor>"}` (22-char handle in this build; released via `ChunkAccessor.Release`). Rows come back in `pChunk.KLCSP_ITERATOR_ARRAY` as `{"type": "params", "value": {...}}`.
  - **Live caveat**: `GetDiapasons` **silently omits `KLDPNS_ILS`** even when explicitly requested. Read `GetDiapason` per ID when interval/subnet definitions are needed.
  - **Live caveat**: Server did not reject `lMaxLifeTime: 0` or `7201`; adapter validation must still enforce `1..7200`.
- **`GetDiapason`**: request `{"idDiapason": <id>, "pFields": [...]}` (non-empty `pFields` required; `[]` returns `KLSTD 1187`). Returns `{"PxgRetVal": {"KLDPNS_DN": ..., "KLDPNS_ID": 1, "KLDPNS_LF": 86400, "KLDPNS_ScanEnabled": true, "KLDPNS_ILS": [{"type": "params", "value": {"KLDPNS_IL_ISSUBNET": true, "KLDPNS_IL_MASKORLOW": 16777215, "KLDPNS_IL_SUBNETORHI": <uint32>}}]}}`.
  - Note IP byte order: `16777215` (`0x00ffffff`) encodes `/24` (`255.255.255.0`) in network byte order read as a little-endian `uint32`.
- **`AddDiapason`**: request `{"pInfo": {...}}`. Required keys per spec: `KLDPNS_DN`, `KLDPNS_LF`, `KLDPNS_ScanEnabled`, `KLDPNS_ILS`. Returns `PxgRetVal` (int ID, `0` on invalid/intersecting intervals) and `pInvalidIntervals` (`params` containing `KLDPNS_ILS`).
- **`UpdateDiapason`**: request `{"idDiapason": <id>, "pInfo": {...}}`. Returns `PxgRetVal` (bool) and `pInvalidIntervals`.
  - **Live caveat**: `UpdateDiapason(999999, {})` returned `{"pInvalidIntervals": {}, "PxgRetVal": true}` (silent success on missing ID with empty update).
- **`RemoveDiapason`**: request `{"idDiapason": <id>}`. Missing ID `999999` returned `{}` with no error.
- **`NotifyDpnsTask`**: request `{}`. Void, restarts IP diapason scanning task.

### `NlaDefinedNetworks`

- **`GetNetworksList`**: request `{}`. Returns `{"pNetworks": null}` (not `PxgRetVal`!) when empty.
- **`GetNetworkInfo`**: request `{"nNetworkId": <id>}`. Returns `{"pNetwork": ...}` or `{"pNetwork": null}` on missing/zero IDs (`999999`, `0`) with **no `PxgError`**. Negative ID `-1` returns `KLSTD 1187`.
- **`AddNetwork`**: request `{"wstrNetworkName": "<name>"}`. Returns `PxgRetVal` (int network ID).
- **`SetNetworkInfo`**: request `{"pNetwork": {"NLANTWK_NETWORK_ID": <id>, "NLANTWK_NETWORK_NAME": ..., "NLANTWK_ENABLE_AUTOUA": <bool>, "NLANTWK_NETWORK_LOCATIONS": [...]}}`. Unknown/incomplete network returned `KLSTD 3100`.
- **`DeleteNetwork`**: request `{"nNetworkId": <id>}`. Missing ID `999999` returned `{}` with no error.

### `SubnetMasks`

- **`CreateSubnet`**: request `{"pSubnetSettings": {"nIpAddress": <uint32>, "nMask": <uint32>, "wstrSubnetName": "<name>", "wstrComment": "<optional>"}}`. Empty settings returned `KLSTD 1199`.
- **`ModifySubnet`**: request `{"nIpAddress": <uint32>, "nMask": <uint32>, "pSubnetSettings": {"wstrSubnetName": "...", "wstrComment": "..."}}`. Non-existent `(0, 0)` with `{}` returned `{"PxgRetVal": ""}` with no error.
- **`DeleteSubnet`**: request `{"nIpAddress": <uint32>, "nMask": <uint32>}`. Non-existent `(0, 0)` returned `{}` with no error.

### `AdHosts`

- **`GetChildOUs`**: request `{"idOU": <id>, "pFields": [...], "lMaxLifeTime": 1..7200}`. Returns `{"PxgRetVal": "<accessor>"}` (32-char handle).
  - **Live caveat**: requesting `adhst_enable_ad_scan` fails with `KLSTD 1187`. The other six OU attributes (`adhst_id`, `adhst_idParent`, `adhst_idComputer`, `adhst_binOu`, `adhst_hostsNum`, `adhst_childSubunitsNum`) are accepted.
  - **Live caveat**: missing `idOU: 999999` returns HTTP 200 with an empty accessor (`count=0`), not `KLSTD 1186`.
- **`GetChildComputers`**: request `{"idOU": <id>, "vecFieldsToReturn": [...], "lMaxLifeTime": 1..7200}`. Returns `{"PxgRetVal": "<accessor>"}`. Missing `idOU: 999999` returns an empty accessor (`count=0`).
- **`GetOU`**: request `{"idOU": <id>, "pFields": [...]}`. Root `idOU: 0` returned `{"adhst_childSubunitsNum": 0, "adhst_enable_ad_scan": true, "adhst_hostsNum": 0, "adhst_id": 0, "adhst_idComputer": "$root"}`.
  - **Live caveat**: `adhst_enable_ad_scan` is returned as a JSON **boolean** (`true`), contradicting the reference table which lists `paramInt`. Decoders should accept bool (and optionally int `0`/`1` for portability).
  - `GetOU(0, [])` returned `{}` without error; `GetOU(0, ["adhst_id", "adhst_binOu", "adhst_idParent"])` omitted `adhst_binOu` and `adhst_idParent` on the root node.
- **`GetChildComputer`**: request `{"idAdhst": <id>, "vecFieldsToReturn": [...]}`. Missing ID `999999` returned `KLSTD 1186`.
- **`FindAdGroups`**: request `{"vecFieldsToReturn": [...], "vecFieldsToOrder": [{"type": "params", "value": {"Name": "...", "Asc": true}}], "pOptions": {"adhst_id": <optional>}, "lMaxLifeTime": 1..7200}`.
  - **Live caveat**: returns **both** `PxgRetVal` (int count) **and** `wstrIterator` (32-char `ChunkAccessor` handle). The server allocates a live accessor even when count is `0`, so callers must always release `wstrIterator` via `ChunkAccessor.Release`.
- **`UpdateOU`**: request `{"idOU": <id>, "pData": {"adhst_enable_ad_scan": <int|bool>}}`. Missing/empty call returned `KLSTD 1187`.
- **`AddOU`**: request `{"strObjectGUID": "<guid>", "strParentGUID": "<guid-or-empty>"}`. Empty GUID returned `KLSTD 1187`.
- **`RemoveOU`**: request `{"strObjectGUID": "<guid>"}`. Empty GUID returned `KLSTD 1187`.

## Error code summary

| Module / Code | Meaning observed on `17.0.0.3992` |
| --- | --- |
| `KLPAR 1044` | Missing required attribute inside `pRuleInfo` / `pInfo` (`AddRule`, `AddDiapason`). |
| `KLSTD 1186` | Target object not found (`GetRule`, `UpdateRule`, `ExecuteRulesNow`, `GetDiapason`, `GetOU`, `GetChildComputer`). |
| `KLSTD 1187` | Invalid argument, empty required field list, or unsupported attribute (`adhst_enable_ad_scan` in `GetChildOUs`, `id <= 0`, empty GUIDs). |
| `KLSTD 1194` | Unimplemented method (not returned by any of the 28 invoked methods). |
| `KLSTD 1199` | Invalid/empty subnet settings in `SubnetMasks.CreateSubnet`. |
| `KLSTD 3100` | Invalid/unknown network definition in `NlaDefinedNetworks.SetNetworkInfo`. |

## Post-probe state check

Confirmed unchanged after all probes: `HostMoveRules.GetRules` = `null`, `NlaDefinedNetworks.GetNetworksList` = `null`, `ScanDiapasons` count = `1`, all opened `ChunkAccessor` handles released, and `Session.EndSession` returned HTTP 200 without error.
