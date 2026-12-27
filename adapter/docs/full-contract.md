# Full read and write contract

26 December 2026 · Reviewed contract · Extends the [integration concept](integration-concept.md) · [Native coverage map](native-coverage.md) · [Decision record](contract-decisions.md)

The [implemented profile](public-api.md) reads roots, field metadata and devices. This contract defines how the adapter grows into a full Go library and HTTP REST contract reaching every administrator outcome of the KSC 17 Open API, including mutations. It enforces the agreed [mutation rules](integration-concept.md#mutation-safety-and-reconciliation), [outcome rules](integration-concept.md#failures-and-observable-outcomes), [long-running work rules](integration-concept.md#long-running-work-and-cancellation) and [Go design boundaries](go-design.md). Nothing beyond the read profile is implemented or verified live. The [decision record](contract-decisions.md) documents every architectural choice and the review findings that shaped it.

## 1. What "full" means

The goal is outcome coverage, not raw method exposure. The KSC 17 reference has 127 classes and 899 methods. The [coverage map](native-coverage.md) assigns every class and method exactly one disposition:

| Disposition | Methods | Rule |
| --- | --- | --- |
| expose | 704 | Belongs to an exposed domain; reachable through typed domain operations (or documented as an internal helper within a mixed class, such as an iterator or upload initializer) |
| internal | 69 | Used only by adapter internals, such as `Session`, `ChunkAccessor`, `SrvView`, `SsContents`, `SrvSsRevision`, `AsyncActionStateChecker`, `FilesAcceptor` and `FileManager` |
| exclude | 126 | Out of scope with a stated reason, such as direct Network Agent calls (`Nag*`), local crypto helpers, cloud and MSP features, multitenancy and console plumbing |

The contract is complete when every method in an implemented domain is mapped in a machine-readable coverage manifest to at least one `OperationDescriptor`, marked as a verified `internal_helper` (for iterator/upload/password-protection helpers inside mixed classes), or listed as an explicit `gap` (per [D3](contract-decisions.md#d3-long-running-work-deadlines-and-concurrency-lanes)). There is never a generic RPC tunnel, raw `params` passthrough or native method name in public routes. Several native methods may serve one operation (`AddGroup`, `UpdateGroup`, `GetGroupInfoEx`), and one state-dependent native method splits into separate operations (`RemoveHosts` behind "move managed device to Unassigned" and "permanently delete unassigned device").

## 2. Operation descriptor

Every public operation, read or write, has one immutable `OperationDescriptor` declared in Go next to its domain facade. Under [Contract-First](quality-and-release.md#contract-first), [OpenAPI](openapi.yaml) remains authoritative for wire paths, parameters and schemas, while the descriptor registry is authoritative in Go for runtime switches, preconditions, deadlines, telemetry and future MCP metadata. `TestOpenAPIContract` verifies strict bidirectional parity between `openapi.yaml` and the descriptor registry.

| Property | Values | Used for |
| --- | --- | --- |
| `id` (`Operation`) | Stable dotted `domain.action`, for example `groups.roots.list`, `devices.search`, `tasks.run` | Go `Operation`, `CapabilityPolicy` switches (`tasks.*`), audit records, discovery, future MCP tool naming |
| `openapi_operation_id` | Stable `camelCase` string, for example `listGroupRoots`, `searchDevices`, `runTask` | OpenAPI `operationId`, HTTP route table, operational telemetry, client codegen |
| `impact` | `read`, `update`, `execute`, `destructive` | `CapabilityPolicy` switches, mandatory `If-Match` rules, MCP `readOnlyHint` and `destructiveHint` |
| `replay` | `idempotent`, `non_idempotent`, `unknown` | Caller retry guidance, MCP `idempotentHint`. Writes default to `unknown` until verified live |
| `blast_radius` | `target`, `group_subtree`, `server`, `fleet` | Preview scope, bound checks. A policy assigned to a group has radius `group_subtree` |
| `precondition` | `native_revision`, `fingerprint`, `none` | Concurrency check mode (section 4) |
| `guarantee` | `accepted`, `persisted`, `verified`, `applied` | Strongest outcome the operation can prove on success (section 5) |
| `duration` | `bounded`, `ksc_task`, `async_action`, `transfer` | Execution lane, deadline ceiling and `202` eligibility (sections 6 and 8) |
| `max_wait` | Positive duration for `async_action` (zero otherwise) | Descriptor ceiling for `Prefer: wait` |
| `max_targets` | Positive integer for bulk operations (zero otherwise) | Bounded batch cap enforced before dispatch |
| `secrets` | `none`, `write_only` | Marks inputs that must be protected via `DataProtectionApi` before dispatch and redacted everywhere |
| `evidence` | `documented`, `observed`, `inferred`, `unknown` | Evidence level per claimed property. Exposure requires `observed` for `replay`, `precondition` and `guarantee` |

An operation without a complete descriptor cannot be registered or routed. The four existing read operations keep their camelCase `openapi_operation_id` values (`listGroupRoots`, `listDeviceFields`, `getDevice`, `searchDevices`) while adopting canonical dotted Go `Operation` IDs in the mechanics foundation (`groups.roots.list`, `devices.fields.list`, `devices.get`, `devices.search`).

## 3. Routes, verbs, media types and references

Routes extend [REST conventions](rest-conventions.md) with strict JSON decoding (`internal/strictjson`), RFC 9457 problem responses, `X-Request-ID`, `Cache-Control: no-store` and no query parameters outside field discovery.

| Intent | Execute route | Preview route (optional, side-effect free) |
| --- | --- | --- |
| Read one | `GET /v1/{collection}/{ref}` | - |
| Search | `POST /v1/{collection}/search` | - |
| Create | `POST /v1/{collection}` | `POST /v1/{collection}/preview` |
| Update selected fields | `PATCH /v1/{collection}/{ref}` | `PATCH /v1/{collection}/{ref}/preview` |
| Delete | `DELETE /v1/{collection}/{ref}` | `DELETE /v1/{collection}/{ref}/preview` |
| Single-target action | `POST /v1/{collection}/{ref}/{action}` | `POST /v1/{collection}/{ref}/{action}/preview` |
| Bulk action (explicit targets) | `POST /v1/{collection}/{action}` | `POST /v1/{collection}/{action}/preview` |
| Binary import / upload | `POST /v1/{collection}/{action}` (`application/octet-stream`) | - |
| Binary export / download | `GET /v1/{collection}/{ref}/{artifact}` (`application/octet-stream`) | - |

Rules:

- **Verb-preserving `/preview` ([D7](contract-decisions.md#d7-route-style-verb-preserving-preview-and-operation-ids)):** Because `PATCH /v1/{collection}/{ref}` and `DELETE /v1/{collection}/{ref}` share a path, every mutating route keeps its own HTTP method on `/preview`. Static `/preview` segments always match ahead of `{ref}`. Preview never shares a URL with execution, so a missing flag can never trigger an accidental mutation.
- **One JSON media type, zero `null`s ([D6](contract-decisions.md#d6-patch-format-and-settings-editing-depth)):** All JSON write and preview routes use `application/json` (optional `charset=utf-8`), decoded by `internal/strictjson` with unique keys, unknown-field rejection and zero explicit `null` values. RFC 7396 (`application/merge-patch+json`) is not used. `PATCH` accepts a closed typed object with present fields to update plus an optional allowlisted `"clear": ["field_name"]` array where clearing an optional field is supported. Setting and clearing the same field returns `422`.
- **No default `PUT`:** Whole-object replacement is never implied from a partial projection. Where KSC requires full replacement, expose an explicit action such as `POST /v1/policies/{ref}/settings/replace`.
- **Versioned references and Identity Witness Gates ([D10](contract-decisions.md#d10-go-library-design-and-ddd-scaling)):** Every resource kind uses a versioned prefix matching [reference encoding](resource-references.md#encoding-and-ownership): `grp_1_`, `dev_1_`, `tsk_1_`, `pol_1_`, `prf_1_`, `pkg_1_`, `rpt_1_`, `qry_1_`, `inc_1_`, `usr_1_`, `sgr_1_`, `rol_1_`, `srv_1_`, `vsr_1_`, `key_1_`, `cat_1_`. References stay self-contained, deterministic and HMAC-SHA-256 tagged. Every new resource kind must pass its own live Identity Witness Gate (verifying non-recycled native keys or an immutable witness) before writes on that kind are enabled. In particular, groups-and-devices child-group mutations are gated on resolving the [child group release gate](resource-references.md#child-group-release-gate).
- **Explicit bounded bulk targets:** Bulk mutations list every target reference explicitly up to `descriptor.max_targets`. There is no filter-driven bulk write.

## 4. Request pipeline, preconditions and oracle safety

Human approval is out of scope for the HTTP adapter ([D1](contract-decisions.md#d1-approval-and-boundary-of-authority)). The consumer decides whether to ask a person. The adapter supplies descriptors, optional preview, concurrency checks, honest outcomes and operator capability switches. The Go library retains `Config.Authorize` so a Go host may enforce its own policy or approval binding.

```mermaid
sequenceDiagram
    participant C as Consumer (agent, MCP, CLI)
    participant A as Adapter
    participant K as KSC
    opt Consumer wants to inspect effect first
        C->>A: <VERB> .../preview (body, optional If-Match)
        A->>K: Bounded read of target, state, ETag
        A-->>C: Current, proposed, blast radius, risks, etag, would_be_allowed
    end
    C->>A: <VERB> ... (body, optional If-Match)
    A->>A: Auth -> Ready -> Route -> Headers -> Switch/428 -> Admit -> Decode -> MAC
    A->>K: Resolve target, check object scope, check If-Match (412) and state (409)
    A->>K: Dispatch mutation (never auto-replayed)
    A->>K: Reread where guarantee allows, release handles
    A-->>C: 201/200/202 outcome or 502/504 problem with outcome=unknown
```

### Mandatory request precedence (oracle-safe)

Every mutating HTTP request runs checks in this exact order so unauthorized callers cannot probe MAC tags, object existence or ETag freshness:

1. **Authenticate operator token** (`401` with `WWW-Authenticate: Bearer realm="ksc-api-adapter"`).
2. **Check readiness/drain** (`503` `service_draining`).
3. **Match route and HTTP method** (`404` / `405` with `Allow`).
4. **Validate control headers and query** before admission:
   - Reject `Idempotency-Key` (`400` `unsupported_header`, [D4](contract-decisions.md#d4-replay-protection-idempotency-key)).
   - Reject `If-None-Match` on writes, `If-Match` on bulk routes, and malformed/weak/wildcard/list `If-Match` (`400` `invalid_precondition_header`).
   - Validate `Prefer: wait=<positive-int>` syntax if present (`400` `invalid_prefer_header`).
   - Check media type (`415`) and empty query string (`422`).
5. **Check operation-level `CapabilityPolicy` / `Authorizer`** (`403` `forbidden`). Disabled operations always fail here, before MAC verification, precondition checks or KSC calls.
6. **Check mandatory `If-Match` policy** (`428` `precondition_required`) for single-target routes when the operator requires preconditions for this impact class and `If-Match` is absent.
7. **Acquire lane admission slot** (`503` `service_saturated` or `429` before reading request body, matching [go-design](go-design.md#one-search-from-entry-to-cleanup)).
8. **Decode request body** with `strictjson` (`413` `body_too_large`, `422` validation errors, reference syntax/kind, bulk `max_targets`, per-target mandatory `etag` returning `428`).
9. **Verify reference MAC tag** (`404` `not_found` on invalid tag, concealing tag validity behind the same `404` as missing/inaccessible objects).
10. **Resolve target in KSC and run object-level `Authorizer`** (`404` `not_found` if missing, stale witness, or outside policy scope).
11. **Evaluate `If-Match` precondition** (`412` `precondition_failed`) strictly after step 10, aborting before any mutating KSC call. For bulk writes, precheck every target in the batch before dispatching any mutation; any mismatch aborts the entire batch with `412` and zero writes dispatched.
12. **Verify domain state preconditions** (`409` `conflict`, for example group non-empty or device still in Managed on `devices.delete_unassigned`).
13. **Re-evaluate `Authorizer` on resolved write intent**, dispatch mutation, reread within deadline, release handles within reserved cleanup budget, emit operational telemetry and write audit record.

### Preview

Preview is optional and side-effect free. It runs steps 1 through 10 (omitting mutations) and returns:

- `operation`, `would_be_allowed` (boolean; if an operator switch blocks execution, preview reports `would_be_allowed: false` or `403` when preview itself is disabled),
- `etag` (current strong ETag of the target, or per-target `etag`s for bulk),
- `current` and `proposed` values for touched fields (secrets shown as `"<protected>"`),
- `blast_radius`, `affected_count` (omitted when KSC cannot count cheaply),
- `risks` (structured codes and plain-English descriptions, for example parent policy lock, subgroup inheritance count, or target state),
- `unknowns` (explicit list of facts that could not be established before execution).

The adapter stores zero state between preview and execution.

### Preconditions (`ETag` and `If-Match`)

Every readable resource that supports writes emits a strong quoted `ETag` header and matching `etag` JSON field ([D2](contract-decisions.md#d2-concurrency-checks-and-oracle-safety)):

- `native_revision`: `"rev:<kind>:<revision>"` (for example `"rev:pol:42"` from `KLEXTAUD_OBJ_REVISION` or task revisions from `GroupTaskControlApi.GetTaskByRevision`).
- `fingerprint`: `"fp1:<base64url-sha256>"` over the canonical JSON of the resource's writable fields. Rechecked immediately before dispatch; residual race window is disclosed as `"race": "possible"`.
- `none`: only for state-independent triggers such as Wake-on-LAN (`devices.send_wol`).

Without `If-Match` (when not mandatory via operator config `require_if_match_for`), the change applies to current state.

### Operator capability switches

New installations default to **read-only**. The operator enables write capabilities explicitly in configuration through `CapabilityPolicy` (for example allowed impact classes `["read", "update"]`, explicit allowlist/denylist of dotted `Operation` IDs, and `require_if_match_for: ["destructive"]`). Both the Go library (`Config.Authorize`) and HTTP service enforce the same policy.

## 5. Write outcomes and HTTP status mapping

Every write returns either a structured write outcome (`201`, `200`, `202`) or an RFC 9457 `application/problem+json` response (`4xx`, `5xx`). Absent optional fields are omitted; JSON `null` is never emitted ([D12](contract-decisions.md#d12-write-outcome-http-status-codes-and-no-null-envelopes)).

```json
{
  "operation": "devices.move",
  "outcome": "partially_succeeded",
  "guarantee": "persisted",
  "race": "possible",
  "targets": [
    {"ref": "dev_1_...", "outcome": "succeeded", "etag": "\"fp1:...\""},
    {
      "ref": "dev_1_...",
      "outcome": "unknown",
      "recovery": "reconcile",
      "reconcile": {"method": "GET", "href": "/v1/devices/dev_1_..."}
    }
  ],
  "counts": {"succeeded": 1, "failed": 0, "unknown": 1},
  "warnings": []
}
```

- **HTTP status mapping:**
  - `201 Created`: synchronous resource creation with `outcome: "succeeded"` (includes `Location` and optional `ETag`).
  - `200 OK`: synchronous `succeeded` (non-create), `confirmed_cancelled`, or bulk `partially_succeeded` (includes `ETag` on single-target `persisted`/`verified`).
  - `202 Accepted`: `accepted` or `in_progress` KSC task or verified self-tracking resource (includes `Location` and `Retry-After`).
  - `400 Bad Request`: prohibited or malformed control header (`Idempotency-Key`, invalid `If-Match`, `If-None-Match` on writes, invalid `Prefer`). Guaranteed zero mutation.
  - `401`, `403`, `404`, `405`, `409`, `412`, `413`, `415`, `422`, `428`, `429`, `503`: rejected before any mutating KSC call. Guaranteed zero mutation.
  - `502 Bad Gateway` / `504 Gateway Timeout` (`application/problem+json`): post-dispatch upstream failure or deadline expiry. Includes `outcome: "failed"` or `outcome: "unknown"`, `recovery: "reconcile"` (or `"do_not_retry"`), optional `reconcile` hint and `targets[]`. A single-target or all-unknown write **never** returns HTTP `200`.
- **Outcome values:** `succeeded`, `accepted`, `in_progress`, `partially_succeeded`, `failed`, `confirmed_cancelled`, `unknown`.
- **Guarantee values:** `accepted` (KSC returned success), `persisted` (reread observed new state), `verified` (full touched state including untouched siblings matched the plan), `applied` (endpoint application confirmed, for example via task host statuses).
- **Per-target diagnostics:** Failed targets in `targets[]` include `error` using the existing `problemDiagnostic` shape (`code`, `title`, `request_id`, `recovery`). Native bulk RPCs returning `void` or bare failed IDs (`MoveHostsToGroup`, `RemoveHosts`, `UpdateHostsMultiple`) either run as bounded per-target calls when per-target guarantees are required or report unresolved targets as `unknown` with a `reconcile` hint.
- **Correlation:** `X-Request-ID` header is always set; `warnings` uses the existing `problemDiagnostic` format from [render.go](../internal/httpapi/render.go).

## 6. Concurrency, deadlines and long-running work

The adapter contains no job queue, scheduler, persistent execution store or in-process table of running actions ([D3](contract-decisions.md#d3-long-running-work-deadlines-and-concurrency-lanes)).

### Two-lane concurrency isolation

To prevent long async polling or binary transfers from starving ordinary reads and writes behind the single client gate (`adapter/client.go`):

1. **Ordinary lane (`gate`, capacity 1):** Bounded reads, bounded writes and KSC task launches. Bound by `operation_timeout_ms` (default 15 s).
2. **Async-action and transfer lane (`asyncGate`, configurable capacity, default 1, max 4):** Connection-bound `AsyncActionStateChecker` actions and file transfers. Each slot owns a dedicated `ClientConn` that is closed (never returned to the ordinary pool) if its state becomes uncertain.

### Write deadlines and `Prefer: wait`

`internal/httpapi` sets per-request response write deadlines via `http.NewResponseController(w).SetWriteDeadline(...)` instead of a fixed global 20 s `http.Server.WriteTimeout`:

| Shape | Native examples | Lane and deadline | Contract |
| --- | --- | --- | --- |
| `bounded` | `UpdateGroup`, `AddTag`, `SetTaskStartEvent` | Ordinary lane, `operation_timeout_ms` (default 15 s) | Final outcome (`200`/`201`) or problem (`4xx`/`5xx`) |
| `ksc_task` | `Tasks.RunTask`, tasks created by `AddTask` | Ordinary lane, `operation_timeout_ms` | Returns `202 Accepted` with `Location` pointing to the task (and run ref where KSC identifies runs) and `Retry-After`. KSC owns durable state across restarts. Cancel via `POST /v1/tasks/{ref}/cancel` |
| `async_action` | `ReportManager.ExecuteReportAsync`, `PackagesApi.RecordNewPackageAsync`, `VapmControlApi.DownloadPatchAsync`, `SsContents.Ss_ApplyAsync` | Async lane, dedicated `ClientConn`. Caller may send `Prefer: wait=<seconds>`, capped by `min(requested, descriptor.max_wait, config.async_action_max_wait_ms)` (default ceiling 120 s). Response echoes `Preference-Applied: wait=<effective>` | Adapter polls honoring `lNextCheckDelay`. On expiry or shutdown drain, stops polling immediately, attempts native cancel within `cleanup_timeout_ms` (3 s), retires the connection if uncertain, and returns `200` `confirmed_cancelled` or `504` `outcome: "unknown"` with `reconcile` hint |
| `transfer` | File upload/download (`FilesAcceptor`, `FileManager`, exports/imports) | Async/transfer lane, dedicated `ClientConn`, bounded by `transfer_timeout_ms` | See section 8 |

Resources with independent KSC status (packages being recorded, patches downloading) may return `202` with `Location` of the resource **only after** a live lab check confirms KSC continues the work once the adapter stops polling and closes its session. Until verified, they run under `async_action`. Operations that routinely outlast the ceiling with no KSC task equivalent and no post-disconnect persistence remain unexposed gaps.

## 7. Settings and policy edits

Policies, policy profiles, task settings, package settings and host/server settings share KSC's settings storage model (`SsContents`, `SrvSsRevision`, `HostGroup.SS_*`, `PackagesApi.SS_*`). Edits are always path-addressed inside an explicit KSC section, never whole-container replacements ([D6](contract-decisions.md#d6-patch-format-and-settings-editing-depth)):

```json
{
  "edits": [
    {"section": "KLWFAPolicy", "path": "/EnableAntivirus", "op": "set", "value": true, "lock": "locked"},
    {"section": "KLWFAPolicy", "path": "/Exclusions", "op": "append", "value": {"name": "lab-rule", "path": "/opt/lab"}},
    {"section": "KLWFAPolicy", "path": "/Exclusions", "op": "remove_item", "item_key": "old-rule"},
    {"section": "KLWFAPolicy", "path": "/ScanSchedule", "op": "inherit"}
  ]
}
```

- **Addressing:** `section` names the KSC storage section (`Ss_Read(product, version, section)`); `path` is an RFC 6901 JSON Pointer inside that section. For resources not already bound to one product/version, the request also specifies `product` and `version`.
- **Operations:** `set` (optional `lock: "locked" | "unlocked"`), `remove`, `append` (on `KLPRSS_ValConcatArray` arrays only), `remove_item` (keyed by `KLPRSS_ValConcatItemName`, never numeric index), `inherit`, `lock`, `unlock`. Contradictory combinations (for example `inherit` with `lock: "locked"`) return `422`. Omitted paths remain untouched. Unknown enum values and mask bits are rejected.
- **Parent locks:** Preview inspects inherited lock metadata and reports parent-locked paths as risks. Execution rejects edits to parent-locked paths with `409 Conflict` unless live verification confirms safe override semantics.
- **Native execution sequence:** Open `SsContents` with bounded `nLifeTime` (**milliseconds** for `GetPolicyContents`), reserve `Ss_Release` cleanup budget, read full section via `Ss_Read`, apply edits to a deep copy while verifying type match against stored values (refusing absent paths until catalogued) and preserving unknown siblings, `KLPRSS_ValConcatArray` metadata, lock flags and untouched encrypted `paramBinary` blobs. Stage via the verified `SsContents` method (`Ss_Update` for existing keys, `Ss_Replace` for catalogued new keys, `Ss_Delete` for removals), commit via `Ss_ApplyAsync` (preferred because finalized `pStateData` returns `KLEXTAUD_OBJ_REVISION`) or `Ss_Apply`, always call `Ss_Release` in `defer` cleanup, reread and compare. If preservation cannot be proven, refuse before dispatch.
- **Secrets:** Inputs marked `secrets: write_only` are encrypted via `DataProtectionApi` (or `Tasks.ProtectPassword`) before dispatch and never echoed in previews (`"<protected>"`), outcomes, telemetry or audit logs.
- **Configured vs effective:** Configured state (`GetPolicyContents`) and effective state (`PolicyProfiles.GetEffectivePolicyContents`) remain separate reads. Successful edits prove `persisted` or `verified` on configured state only.
- **Rollback:** `POST /v1/policies/{ref}/revert` (with preview) maps to `Policy.RevertPolicyToRevision` and requires a verified target revision.

## 8. File and binary transfers

Binary exports, imports, package uploads and report artifacts are separated from the 1 MiB strict JSON control plane ([D11](contract-decisions.md#d11-file-and-binary-transfers), [file transfer research](research/files.md)):

- **Uploads (`application/octet-stream`):** Require an explicit `Content-Length` capped by operator-configured `max_upload_bytes` (conservative default, e.g. 64 MiB; higher opt-in for installation packages) and optional `X-Content-SHA256` verified end to end. The adapter streams directly from the HTTP request to KSC without staging untrusted files on local disk.
- **KSC chunked upload runner (`internal/kscapi`):** Runs in the async/transfer lane on a dedicated `ClientConn` (never the shared session socket, because KSC closes TCP on HTTP `413`). Sends partial PUTs of at most 1 MiB with mandatory `Expect: 100-continue` and whole-file `Sha256` header, reconnects with a smaller chunk on `413`, and calls `CancelFileUpload` within cleanup budget on any abort or error.
- **Downloads (`application/octet-stream`):** Stream bounded bytes up to `max_download_bytes` with `Content-Disposition: attachment`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store` and `X-Content-SHA256`.

## 9. Go library contract, DDD scaling and audit separation

The module root (`kscapiadapter`) remains the public Go library with zero external dependencies in `go.mod` and strict import DAG enforcement in [boundary_test.go](../boundary_test.go) ([D10](contract-decisions.md#d10-go-library-design-and-ddd-scaling)).

### Public Go API shape

- **Domain facades on `Client`:** Extend `client.Groups()` and `client.Devices()` with `Tasks()`, `Policies()`, `Events()`, `Incidents()`, `Reports()`, `Packages()`, `Updates()`, `Licenses()`, `Access()`, `Topology()`, `Server()`, `AppControl()` and `Mobile()` as phases land.
- **Typed value objects:** `ETag`, `Operation`, `Impact`, `ReplaySafety`, `Guarantee`, `BlastRadius`, `WriteOptions` (`IfMatch ETag`, `MaxWait time.Duration`), `Preview[T]`, `WriteOutcome[T]`, `BulkWriteOutcome`, `AcceptedOperation`, `ReconcileHint`, `OperationDescriptor`, and `client.Descriptors() []OperationDescriptor`.
- **Single policy engine (`CapabilityPolicy`):** Lives in the root package and implements `Authorizer`. `Intent` carries write context (`Impact`, `PreviewOnly`, `TargetCount`, resolved targets/scope). Both direct Go callers and the HTTP server execute the same policy; `Config.Authorize == nil` continues to forbid every mutation.

### Package boundaries (SOLID / DDD)

- `internal/kscapi`: core transport, session, budget, envelopes, `AsyncActionRunner`, `SettingsStore` and `UploadTransfer`, plus per-domain native anti-corruption files/subpackages so no single file or package becomes a God-object.
- `internal/httpapi`: one descriptor-driven HTTP pipeline handling authentication, readiness, method/header checks, `CapabilityPolicy`, `428`, lane admission, `ResponseController` deadlines, `strictjson`, rendering and problems, plus thin per-domain route binders.

### Operational telemetry vs write audit ([D5](contract-decisions.md#d5-identity-for-writes-and-audit-separation))

- **Operational telemetry (stderr):** Preserves the strict redaction allowlist of [observability](observability.md) (zero references, hostnames, credentials, payloads or KSC strings). Adds only non-inventory fields: `impact`, `guarantee`, `target_count`, outcome counts and `precondition_mode`.
- **Write audit sink (separate channel):** Required in service mode whenever any mutating operation is enabled. Emits one JSONL record per attempted write (including denials and unknown outcomes) to a dedicated mode-0600 file or Go `Config.AuditSink` (`func(context.Context, AuditEvent)`): UTC time, `request_id`, `trace_id`, `operation_id`, `impact`, `ksc_account`, `caller_identity` (if supplied by a trusted host), `target_refs`, `outcome`, `guarantee`, `http_status` and sanitized `error_code`. Never logs passwords, secrets, protected blobs or raw bodies. Writability is verified at startup; a post-dispatch audit write error logs `audit_write_failed` to stderr without altering a confirmed KSC outcome.

## 10. Domain catalog and order

Domains are ordered by administrator value and shared mechanics. Counts match the [coverage map](native-coverage.md) (`704 exposed + 69 internal = 773` methods; `126 excluded`).

| Domain | Resources and key operations | Exposed | Internal | Total |
| --- | --- | ---: | ---: | ---: |
| Mechanics | Descriptor registry, `CapabilityPolicy`, preview, `ETag`/`If-Match`, two-lane runner, `ResponseController`, outcome/problem mapping, settings engine, upload runner, audit sink | 0 | 25 | 25 |
| Groups and devices | Group tree navigation and CRUD (child groups gated on [child group identity gate](resource-references.md#child-group-release-gate)). Device move, delete from Unassigned, update attributes, tags, custom params, Wake-on-LAN (`WolSender`). Move rules, scan ranges, subnets, AD OUs, inventory and hardware reads | 127 | 0 | 127 |
| Tasks | Search, read, create, update, delete. Run (`202`), suspend, resume, cancel. Runs, per-device statuses, history. Export, import, revisions | 45 | 0 | 45 |
| Policies | Policies per group, effective policy, create, copy, move, delete, activate, roaming, outbreak. Profiles and priorities. Settings edits, revisions and revert, export and import | 33 | 16 | 49 |
| Events, incidents and reports | Event search with checkpoints, event deletion, notification settings, SIEM export settings. Incidents. Report types, reports CRUD, report execution, stored queries, statistics | 57 | 10 | 67 |
| Delivery | Installation packages, standalone packages, distributives. Updates, update agents, traffic rules. Vulnerabilities, patch approval, EULAs. License keys and usage | 152 | 8 | 160 |
| Access and topology | Internal users, security groups, roles, ACLs, effective rights, 2FA settings. Secondary servers, virtual servers, group sync | 82 | 10 | 92 |
| Server and specialist | Server certificates, web server, KSN, database info, migration export and import, OAuth clients, SSO. Application categories, Adaptive Security. Mobile devices, MDM certificates | 208 | 0 | 208 |

Access-and-topology operations carry `blast_radius: server` and stay disabled by default. Server-and-specialist includes server-wide settings and mobile management (`UserDevicesApi`, excluding its multitenancy methods), which sits last until a lab can exercise it.

## 11. Resolved decisions

All architectural decisions are resolved and documented with sources in the [decision record](contract-decisions.md):

| # | Topic | Decision |
| --- | --- | --- |
| D1 | Approval | Left to consumer/host. HTTP adapter has no approval protocol; Go `Authorizer` hook stays available |
| D2 | Concurrency | Strong `ETag` and optional single-tag `If-Match`, `412` after object auth and before mutating KSC calls, `428` when mandatory, bulk all-or-nothing precheck |
| D3 | Long work | Two lanes (`gate` vs dedicated-connection `asyncGate`), `ResponseController` write deadlines, `Prefer: wait` + `Preference-Applied` (120 s ceiling), shutdown cancel, KSC tasks with `202` + `Location` |
| D4 | Replay | No `Idempotency-Key`; header rejected with `400` (`400` for control headers, `422` for body/query/refs) |
| D5 | Identity and audit | One KSC account per instance; strict no-reference stderr telemetry separated from dedicated mode-0600 write audit sink |
| D6 | Patch and settings | Drop Merge Patch; `application/json` closed patches + `clear`; `(section, path)` RFC 6901 settings edits with `Ss_ApplyAsync` + `Ss_Release` |
| D7 | Routes and IDs | Subpath actions, verb-preserving `/preview`, single descriptor mapping dotted `ID` to camelCase `OpenAPIOperationID`, Contract-First parity with `openapi.yaml` |
| D8 | Exclusions | Kept with explicit reasons for every class; `NagRdu` deferred specialist capability; `UserDevicesApi` multitenancy methods excluded |
| D9 | Domains | Mechanics to server-specialist, `WolSender` in groups-and-devices |
| D10 | Go and DDD | Root library facades, zero external deps, `CapabilityPolicy` as `Authorizer`, bounded-context internals, versioned `*_1_` refs + Identity Witness Gates |
| D11 | Binary transfers | Bounded `application/octet-stream` streaming over dedicated connections with `Expect: 100-continue`, `413` reconnect, SHA-256 and `CancelFileUpload` |
| D12 | Write statuses | `201` create, `200` final/partial, `202` async task, `4xx` guaranteed-no-effect, `502`/`504` problem with `outcome: "unknown"` (never `200` for `unknown`), zero JSON `null`s |

## 12. Exposure gate per operation

An operation is exposed only when all of these hold for the KSC build in the lab:

- A complete `OperationDescriptor` with `observed` evidence for `replay`, `precondition` and `guarantee`, plus a verified Identity Witness Gate for its resource reference kind.
- Bidirectional `TestOpenAPIContract` parity with `openapi.yaml` and a Go/HTTP consumer parity test.
- Unit tests covering preview, `403` disabled switch before `428`/MAC, `404` invalid MAC/unauthorized target (no `412` oracle), `412` stale `If-Match`, `428` missing mandatory precondition, `400` `Idempotency-Key` / invalid `If-Match` / invalid `Prefer`, `409` state conflict, `Prefer: wait` capping, two-lane isolation (async wait does not block ordinary read), shutdown deadline cancel, lost reply after dispatch returning `502`/`504` `outcome: "unknown"`, and redaction canary checks across both stderr telemetry and audit sink.
- A live lab check recording native calls, observed result, reread, handle cleanup and cleanup verification, following the [validation strategy](validation-strategy.md).
- For bulk and destructive operations, live checks of per-target outcomes, all-or-nothing batch `etag` precheck and state-dependent splits (such as `RemoveHosts` on managed vs unassigned devices).
- Before enabling `202` on any self-tracking async resource, live proof that KSC finishes the work after the adapter stops polling and closes its session.
