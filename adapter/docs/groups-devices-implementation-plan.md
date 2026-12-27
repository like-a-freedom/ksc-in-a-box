# Groups and Devices Implementation Plan

26 December 2026 · Implements groups-and-devices of the [full read and write contract](full-contract.md) using the completed mechanics (`f88a7c8..f0d3ca1`) and live KSC Linux `17.0.0.3992` evidence from [standalone-validation.md](standalone-validation.md#live-mechanics-protocol-and-gate-checks-26-december-2026)

## Scope and guardrails

- Baseline commit: `f0d3ca1` (mechanics complete, `CheckActionState` wire keys verified live against KSC Linux `17.0.0.3992`, `AsyncActionRunner` and `UploadChunked` verified live in `TestLiveMechanicsAsyncActionAndChunkedUpload`).
- Zero external runtime dependencies in `adapter/go.mod`; import DAG enforced by `adapter/boundary_test.go`.
- Existing 4 read routes (`listGroupRoots`, `listDeviceFields`, `getDevice`, `searchDevices`) remain 100% wire-compatible.
- All groups-and-devices mutations default to **disabled** under `CapabilityPolicy` (read-only by default). Operators opt in per impact class or operation ID with a mandatory mode-0600 `audit_log_file`.
- Child-group identity gate: live KSC Linux `17.0.0.3992` `GetGroupInfoEx` returns no GUID/UUID field and only 1-second timestamp precision (`creationDate`, `lastUpdate`). Delete-and-recreate assigned monotonic IDs (`28 -> 30 -> 31 -> 32`), but non-reuse across restarts/restores remains unproven. Child-group mutations therefore ship behind an explicit `groups.child.*` capability gate with strong `fp1:` fingerprint ETags and live reread verification.
- Method: strict TDD (red -> green -> refactor), small sequential slices, stage-gate tests (unit + `-race` + live OrbStack check where safe), commit after each slice.

## Live-verified KSC 17.0.0.3992 wire facts constraining groups-and-devices

| Native method | Verified request parameters | Verified response / error behavior |
| --- | --- | --- |
| `HostGroup.AddGroup` | `{"pInfo": {"name": ..., "parentId": ...}}` | `{"PxgRetVal": <id>}`. Duplicate name under the same parent returns the existing `<id>` (HTTP 200, idempotent). |
| `HostGroup.UpdateGroup` | `{"nGroup": <id>, "pInfo": {"name": ...}}` | `200 {}`. Passing `nGroupId` fails with `KLSTD 1193`. |
| `HostGroup.RemoveGroup` | `{"nGroup": <id>, "nFlags": 1}` | `{"strActionGuid": "..."}`. Passing `nGroupId` or `nFlags: 0` fails with `KLSTD 1187`. Non-empty group fails async with `bSuccededFinalized: false` and `KLBLAG_ERROR_CODE: 1219` ("Directory not empty"), preserving parent and child. Completes even if `Session.EndSession` runs immediately after initiation. |
| `HostGroup.GetGroupInfoEx` | `{"nGroupId": <id>, "pArrAttributes": [...]}` | Returns `id`, `parentId`, `name`, `creationDate`, `lastUpdate`, `KLGRP_CHLDGRP_CNT`, `KLGRP_CHLDHST_CNT`. |
| `AsyncActionStateChecker.CheckActionState` | `{"wstrActionGuid": "..."}` | Returns `bFinalized`, `bSuccededFinalized`, `lStateCode`, `pStateData`, `lNextCheckDelay`. Cross-session poll returns `KLSTD 1184`; re-poll after finalized returns `KLSTD 1186`. |
| `WolSender.SendWolSignal` | exists on Linux `17.0.0.3992` | Empty host list returns `KLSTD 1186`. |

## Priority-ordered slices

### Slice 1 — Group & device native constants and `internal/kscapi` facade (`groups.go`, `devices.go`)

- Add verified `HostGroup`, `WolSender`, `HostTagsApi`, `ListTags`, `CustomParams`, `HostMoveRules` method path constants to `adapter/internal/kscapi/constants.go`.
- Implement `internal/kscapi/groups.go` (using exact live-verified `nGroup`, `nFlags: 1`, `pInfo`, and `strActionGuid` keys) with `FindGroups` (bounded `ChunkAccessor` + guaranteed release), `GetGroupInfoEx`, `AddGroup`, `UpdateGroup`, and `RemoveGroup` (running via `AsyncActionRunner`, mapping `KLBLAG_ERROR_CODE: 1219` to `ErrConflict`).
- Implement `internal/kscapi/devices_write.go` for `MoveHostsToGroup`, `RemoveHosts` (strict Managed vs Unassigned split), `UpdateHost`, `UpdateHostsMultiple`, and `WolSender.SendWolSignal`.
- **Gate 1:** `go test -race ./internal/kscapi/...` with fake TLS peers plus opt-in live test creating, updating, renaming, rejecting non-empty delete (`409`), and deleting disposable empty groups against `kscl17-server-1`.

### Slice 2 — Root groups-and-devices descriptors, versioned `grp_1_` / `dev_1_` helpers, and `Client.Groups()` / `Client.Devices()` facades

- Register `OperationDescriptor` entries in `adapter/descriptors.go` for core groups-and-devices operations (dotted Go IDs + camelCase `OpenAPIOperationID`s):
  - Groups: `groups.get`, `groups.children.list`, `groups.create`, `groups.update`, `groups.delete`.
  - Devices: `devices.move`, `devices.update`, `devices.delete`, `devices.wol.send`.
- Compute deterministic strong `fp1:` ETags over canonical writable fields (`name`, `parentId` for groups; writable host attributes for devices).
- Add `Client.Groups()` and `Client.Devices()` facades enforcing `Authorizer` / `CapabilityPolicy`, `asyncGate` isolation for `RemoveGroup`, and `AuditSink` events.
- **Gate 2:** `go test -race . ./cmd/...`, verify default read-only denial, `fp1:` ETag stability, and `RemoveGroup` running on `asyncGate` without blocking `groups.roots.list` on `gate`.

### Slice 3 — HTTP routes, verb-preserving `/preview`, and `openapi.yaml` updates

- Wire thin groups-and-devices route binders in `adapter/internal/httpapi/groups.go` and `adapter/internal/httpapi/devices.go` through `executeWritePipeline`:
  - `GET /v1/groups/{ref}`, `GET /v1/groups/{ref}/children`
  - `POST /v1/groups` (+ `POST /v1/groups/preview`)
  - `PATCH /v1/groups/{ref}` (+ `PATCH /v1/groups/{ref}/preview`)
  - `DELETE /v1/groups/{ref}` (+ `DELETE /v1/groups/{ref}/preview`)
  - `POST /v1/devices/move` (+ `POST /v1/devices/move/preview`, all-or-nothing bulk `etag` precheck)
  - `PATCH /v1/devices/{ref}` (+ `PATCH /v1/devices/{ref}/preview`)
  - `DELETE /v1/devices/{ref}` (+ `DELETE /v1/devices/{ref}/preview`, refuses Managed hosts with `409 Conflict`)
  - `POST /v1/devices/{ref}/wol` (+ `POST /v1/devices/{ref}/wol/preview`)
- Update `adapter/docs/openapi.yaml` in lockstep with exact Go descriptor IDs (Contract-First parity).
- **Gate 3:** Full `httpapi` matrix tests (`403` before `428`/MAC, `404` invalid MAC, `412` stale `If-Match`, `428` missing mandatory `If-Match`, `400` `Idempotency-Key` / invalid `If-Match` / invalid `Prefer`, `409` non-empty group and Managed-host delete, `502`/`504` `outcome: "unknown"`, redaction canaries).

### Subdomain probes — Remaining groups-and-devices subdomains (after slices 1–3 pass live acceptance)

- Tags & custom params (`HostTagsApi`, `ListTags`, `HostTagsRulesApi`, `CustomParams`).
- Move rules, scan ranges, networks, subnets, AD OUs (`HostMoveRules`, `ScanDiapasons`, `NlaDefinedNetworks`, `SubnetMasks`, `AdHosts`).
- Hardware & software inventory reads/exports (`HWInvStorage`, `InventoryApi`, `DpeKeyService`).
- Each subdomain requires its own live probe on KSC Linux `17.0.0.3992` before enabling routes.

## Exit criteria for groups-and-devices core (slices 1–3)

- Live OrbStack acceptance test against `kscl17-server-1` passes group create/preview/get/update/non-empty-409/delete, concurrent `If-Match` conflict (`412`), `Prefer: wait` capping with `Preference-Applied`, two-lane read isolation, and clean baseline restoration (`0` leftover groups).
- Operational stderr logs pass canary checks (zero references/credentials/KSC strings); mode-0600 audit log records every attempted write.
- Documentation (`full-contract.md`, `standalone-validation.md`, `openapi.yaml`) matches exposed routes with zero drift.
