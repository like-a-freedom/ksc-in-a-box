# Write contract decisions

26 December 2026 · Resolves all architectural questions for the [full read and write contract](full-contract.md) · Documentation research and design review, nothing verified live

The owner delegated these decisions and requested a strict review and autonomous design-tree stress test against the existing Go codebase, documented standards, SOLID, DRY, KISS, and DDD principles. Each decision weighs current API standards against what KSC 17 actually provides and against the agreed [integration concept](integration-concept.md): no job queue, no persistent execution store, no background worker, zero external Go dependencies, and human approval left to the consumer.

## Sources

| Source | State in December 2026 | Used for |
| --- | --- | --- |
| [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html) HTTP Semantics, sections 8.8.3 (`ETag`), 13.1.1 (`If-Match`), 15.5.13 (`412`) | Internet Standard | Concurrency checks and strong ETags |
| [RFC 6585](https://www.rfc-editor.org/rfc/rfc6585.html) section 3 (`428 Precondition Required`) | Proposed Standard | Making preconditions mandatory |
| [RFC 7240](https://www.rfc-editor.org/rfc/rfc7240.html) `Prefer: wait`, `Preference-Applied` | Proposed Standard | Caller-chosen wait time |
| [RFC 6901](https://www.rfc-editor.org/rfc/rfc6901.html) JSON Pointer | Proposed Standard | Settings paths inside a KSC section |
| [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html) Problem Details for HTTP APIs | Proposed Standard | Rejection and post-dispatch error/unknown responses |
| [Idempotency-Key draft 09](https://datatracker.ietf.org/doc/html/draft-ietf-httpapi-idempotency-key-header) | Internet-Draft, November 2026, not an RFC | Replay protection, rejected below |
| [AIP-151](https://google.aip.dev/151) long-running operations, [AIP-154](https://google.aip.dev/154) freshness validation, [AIP-163](https://google.aip.dev/163) change validation, [AIP-136](https://google.aip.dev/136) custom methods | Google API Improvement Proposals | Operations, etags, preview, actions |
| [Azure REST API guidelines](https://github.com/microsoft/api-guidelines/blob/vNext/azure/Guidelines.md) | vNext | Status monitors, `Retry-After`, conditional requests |
| [Zalando RESTful API guidelines](https://opensource.zalando.com/restful-api-guidelines/) | Current | Verb-free URLs, counterpoint on actions |
| [MCP Tasks extension 2026-07-28](https://tasks.extensions.modelcontextprotocol.io/specification/2026-07-28/tasks) | MCP extension | Future MCP layer over long work |
| [KSC 17 research](research/resource-lifetimes.md) (`resource-lifetimes`, `data-and-settings`, `errors`, `files`, `authorization`) | Project research | What KSC 17 tracks, persists and constrains |
| Existing Go codebase (`adapter/client.go`, `internal/httpapi`, `internal/strictjson`, `internal/config`, `boundary_test.go`) | Implemented read profile | Hard invariants that writes must not break |

The common thread across HTTP and cloud API guidelines: a long operation is modelled as a server-owned resource, and concurrent edits are caught by a server-issued tag. Both patterns assume durable server state. In this project that server is KSC, not the adapter.

## D1. Approval and boundary of authority

**Decision.** Human approval is out of scope for the HTTP adapter. The agent or its host owns the human decision and confirmation UI.

- The HTTP adapter provides no plan tokens, no approval keys and no confirmation protocol. It supplies operation descriptors, optional side-effect-free previews, `ETag` concurrency checks, honest outcomes and operator capability switches (default read-only).
- The Go library (`kscapiadapter`) keeps its single-method `Config.Authorize` (`Authorizer`) hook from the [client contract](client-contract.md#5-authority-and-approval). A Go host such as an interactive CLI or future MCP server may enforce its own policy or approval binding inside that callback. The standalone REST service installs a `CapabilityPolicy` authorizer built from operator configuration. A nil `Authorize` continues to reject all mutations.

## D2. Concurrency checks and oracle safety

**Question.** How does a caller prevent lost updates, especially where KSC exposes no revision number, without leaking object existence?

**Decision.** Standard HTTP `ETag` and `If-Match` (RFC 9110), optional by default, with strict syntax and oracle-safe ordering.

- Every readable object that supports writes returns a strong quoted `ETag` header and an `etag` field. The value carries its provenance prefix: `"rev:<kind>:<revision>"` where KSC has a native revision (policy `KLEXTAUD_OBJ_REVISION`, task revisions) or `"fp1:<base64url-sha256>"` over the canonical JSON of writable fields otherwise. The descriptor records `precondition: native_revision | fingerprint | none`.
- A single-target write may send `If-Match` containing exactly one strong quoted entity-tag. Wildcard `*`, weak tags (`W/"..."`), comma-separated lists, malformed syntax and `If-None-Match` on writes are rejected with `400 Bad Request` before any KSC call.
- A stale `If-Match` returns `412 Precondition Failed` **after** reference MAC verification, target resolution and object-level authorization pass, and **before any mutating KSC call**. Checking `If-Match` before authorization would create an existence and content oracle (`412` vs `404`), violating [REST conventions](rest-conventions.md#authentication-and-authority).
- Fingerprint checks re-read immediately before dispatch and disclose the residual race window as `race: "possible"` in the write outcome.
- Without `If-Match`, the write applies to current state, matching AIP-154 and KSC itself.
- The operator may require `If-Match` per impact class (for example `require_if_match_for: ["destructive"]`). A missing header on an enabled operation then returns `428 Precondition Required` before any KSC call (after `403` checks so disabled operations always return `403`, never `428`).
- Bulk writes reject the HTTP `If-Match` header with `400` and instead accept an optional per-target `etag` field in the JSON body (mandatory per target under `require_if_match_for`). The adapter prechecks every target in the bounded batch before dispatching any mutation; if any target fails `If-Match`, the entire batch aborts with `412` and zero mutations dispatched.
- `409 Conflict` stays reserved for domain state conflicts unrelated to freshness (for example deleting a non-empty group or deleting a device that is still in Managed instead of Unassigned).

## D3. Long-running work, deadlines and concurrency lanes

**Question.** How should the adapter handle KSC work that outlasts an ordinary 15-second HTTP request without breaking `http.Server.WriteTimeout`, container shutdown, or blocking ordinary reads?

**Facts from KSC and existing code.**
- KSC async actions (`AsyncActionStateChecker`) can only be polled on the TCP connection that started them, the final poll consumes the result, and accumulated unpolled actions can close the connection. Whether work continues after session closure is [unverified](research/resource-lifetimes.md).
- Existing code serializes ordinary operations behind a single `gate` slot (`adapter/client.go`), defaults `operation_timeout_ms` to 15 s and `server_write_timeout_ms` to 20 s (`adapter/internal/config/config.go`), and enforces `shutdown_timeout_ms < 30 s`.
- Holding the single ordinary `gate` for a 120-second `Prefer: wait` action would cause head-of-line blocking across every read and fast write on that instance, and the fixed 20 s `http.Server.WriteTimeout` would sever the response socket early.

**Decision.** Two isolated execution lanes, per-request write deadlines via `http.ResponseController`, and KSC tasks as the only durable job store. Never an in-process action table.

1. **Ordinary lane (`gate`, capacity 1):** Bounded reads, bounded writes and KSC task launches (`202`). Uses `operation_timeout_ms` (default 15 s). Never blocked by long async polling or binary transfers.
2. **Async-action and transfer lane (`asyncGate`, configurable capacity, default 1, max 4):** Connection-bound `AsyncActionStateChecker` actions and chunked file transfers. Each slot uses a dedicated `ClientConn` (per [KSC transport](ksc-transport.md#connection-and-session-ownership)) that is closed rather than returned to the ordinary pool if its state becomes uncertain.
3. **Bounded wait with `Prefer: wait=<seconds>` (RFC 7240):** Each `async_action` descriptor declares a typical and maximum wait. A caller may request a positive integer `wait` in seconds (malformed values return `400`). The effective wait is `min(requested, descriptor.MaxWait, config.AsyncActionMaxWait)` where `async_action_max_wait_ms` defaults to 120 s. When accepted, the response echoes `Preference-Applied: wait=<effective>`. On non-`async_action` operations, `Prefer: wait` is ignored per RFC 7240.
4. **Per-request write deadline:** `http.Server.WriteTimeout` is replaced by centralized per-request `http.NewResponseController(w).SetWriteDeadline(...)` in `internal/httpapi` (zero external dependencies): `operation_timeout + cleanup_timeout + 5 s` for ordinary routes, and `effective_wait + cleanup_timeout + 5 s` for admitted async-action routes.
5. **Deadline and shutdown behavior:** When the effective wait expires or container shutdown begins, the adapter stops polling immediately, attempts the native cancel method within `CleanupTimeout` (default 3 s), closes the dedicated connection if state is uncertain, and returns `confirmed_cancelled` or `unknown` with a reconciliation hint. Container shutdown is never delayed past `shutdown_timeout_ms`.
6. **KSC tasks are the job store:** Operations that routinely exceed the async ceiling (update downloads, remote deployment, scheduled reports) use KSC's own task mechanism and return `202 Accepted` with `Location` pointing to the task resource and `Retry-After`. Status survives adapter restarts and works across instances because KSC owns it.
7. **Self-tracking resources:** Resources with independent KSC status (packages being recorded, patches downloading) may return `202` with `Location` of the resource only after a live lab test proves KSC continues the work after the adapter stops polling and ends its session. Until verified, they use rule 3.
8. **Explicit gaps:** Native async actions that exceed the ceiling and have neither an equivalent KSC task nor verified post-disconnect continuation remain unexposed and are recorded as gaps in the coverage manifest.

## D4. Replay protection (`Idempotency-Key`)

**Decision.** Not supported. Any request carrying an `Idempotency-Key` header is rejected with `400 Bad Request` (`unsupported_header`) before any KSC call.

**Why.** The IETF draft requires server-side key and response persistence across a retention window, which contradicts the stateless adapter design and remains a draft. Silently ignoring the header would mislead callers into assuming replay protection. Callers decide retries using the descriptor `replay` property, `If-Match`, natural uniqueness in KSC (for example group names under one parent), and the `unknown` outcome reconciliation hint.

**Status code boundary (`400` vs `422`).** Existing read routes use `422` for body, query and reference validation. Writes preserve that rule: `400 Bad Request` is used strictly for malformed or unsupported HTTP control headers (`Idempotency-Key`, invalid `If-Match`, `If-None-Match` on writes, invalid `Prefer: wait`), while `422 Unprocessable Entity` remains the code for JSON body, query parameter and reference syntax/domain validation.

## D5. Identity for writes and audit separation

**Decision.** One least-privilege KSC account per adapter instance, with operational telemetry strictly separated from write audit records.

- Read-only and write-capable deployments run as separate instances with separate KSC accounts and separate operator bearer credentials.
- **Operational telemetry (stderr)** keeps the strict allowlist in [observability](observability.md): no tokens, credentials, references, hostnames, bodies or KSC strings. For writes it adds only non-inventory metadata (`impact`, `guarantee`, `target_count`, outcome counts, `precondition_mode`).
- **Write audit log (separate channel)** is required when any mutating operation is enabled in service mode. It writes one structured JSONL record per attempted write (including denials and unknown outcomes) to a dedicated mode-0600 file or Go `Config.AuditSink` callback: UTC time, `request_id`, `trace_id`, `operation_id`, `impact`, `ksc_account`, `caller_identity` (if supplied by a trusted host), `target_refs`, `outcome`, `guarantee`, `http_status` and sanitized `error_code`. Secrets, passwords, protected policy blobs and raw payloads never appear in it. Audit sink writability is verified at startup; a post-dispatch write failure logs a sanitized `audit_write_failed` warning to stderr without altering the confirmed KSC outcome.

## D6. Patch format and settings editing depth

**Question.** How should flat resource updates (`PATCH`) and KSC settings-storage edits work without violating `strictjson`?

**Decision.** Drop RFC 7396 JSON Merge Patch. Use `application/json` everywhere with typed closed patch objects for flat resources, and section-addressed RFC 6901 JSON Pointers for KSC settings storage.

- **Why not RFC 7396 (`application/merge-patch+json`):** [REST conventions](rest-conventions.md#decoding-requests) and `internal/strictjson` forbid explicit `null` values in all JSON bodies and allow only `application/json`. RFC 7396 uses `null` to delete fields and requires a second media type, breaking both invariants.
- **Flat resource `PATCH`:** Uses `application/json` with a closed typed object containing only the fields to change (omitted fields stay unchanged) plus an optional `"clear": ["field_name"]` array allowlisted to clearable fields. Setting and clearing the same field returns `422`. Explicit `null` remains forbidden everywhere.
- **Settings storage (`SsContents`, `HostGroup.SS_*`, `PackagesApi.SS_*`):** Each edit addresses a setting by explicit `section` name plus an RFC 6901 `path` pointer within that section (`{"section": "KLWFAPolicy", "path": "/EnableAntivirus", "op": "set", "value": true, "lock": "locked"}`), because KSC's `Ss_Read(product, version, section)` keys sections separately from inner tree paths. Operations are `set`, `remove`, `append` (concatenated arrays), `remove_item` (concatenated arrays by `KLPRSS_ValConcatItemName` key, never numeric index), `inherit`, `lock` and `unlock`.
- **Type safety and native write sequence:** Values are checked against the type stored at the existing path; absent paths are refused until that product's schema is catalogued. The engine selects the verified `SsContents` mutation call (`Ss_Update` for existing keys, `Ss_Replace` for catalogued new keys, `Ss_Delete` for removals), commits via `Ss_ApplyAsync` (preferred because finalized `pStateData` returns `KLEXTAUD_OBJ_REVISION`) or `Ss_Apply`, always calls `Ss_Release` within reserved cleanup budget, and re-reads to verify preservation of siblings, locks, `KLPRSS_ValConcatArray` metadata and untouched encrypted secrets.

## D7. Route style, verb-preserving preview and operation IDs

**Decision.** Subpath actions, verb-preserving `/preview` routes, and a single descriptor mapping canonical dotted IDs to camelCase OpenAPI `operationId`s.

- **Actions:** Subpaths (`POST /v1/tasks/{ref}/run`, `POST /v1/devices/move`), matching existing `POST /v1/devices/search` and Go's path-segment routing.
- **Preview collision fix:** Because `PATCH /v1/{collection}/{ref}` and `DELETE /v1/{collection}/{ref}` share a path, appending `/preview` with a fixed `POST` would collide. Every mutating route therefore exposes its preview under the **same HTTP method** with `/preview` appended:
  - Create preview: `POST /v1/{collection}/preview`
  - Update preview: `PATCH /v1/{collection}/{ref}/preview`
  - Delete preview: `DELETE /v1/{collection}/{ref}/preview`
  - Action preview: `POST /v1/{collection}/{ref}/{action}/preview`
  - Bulk preview: `POST /v1/{collection}/{action}/preview`
  Static `/preview` segments always take precedence over `{ref}` matching, and preview never shares a URL with execution so a missing flag can never execute accidentally. Preview runs the same validation, switch and authorization checks and reports `would_be_allowed: false` (or `403` when policy denies even previewing the operation, configurable) without mutating KSC.
- **Operation IDs (DRY):** Existing `openapi.yaml` and HTTP telemetry use `camelCase` (`listGroupRoots`, `searchDevices`, `getDevice`), while existing Go `Operation` constants use `snake_case`. Every `OperationDescriptor` declares both:
  - `ID` (`Operation`, dotted `domain.action`, e.g. `groups.roots.list`, `devices.search`, `tasks.run`) for Go `Operation`, operator capability switches (`tasks.*`, `devices.move`), audit records and future MCP tool mapping;
  - `OpenAPIOperationID` (`camelCase`, e.g. `listGroupRoots`, `searchDevices`, `runTask`) for `openapi.yaml` and OpenAPI codegen compatibility.
  The four pre-1.0 Go `Operation` string values migrate to dotted form in the mechanics foundation while `OpenAPIOperationID` stays backward compatible.
- **Contract-First parity:** `openapi.yaml` remains authoritative for wire shapes ([quality and release](quality-and-release.md#contract-first)); `OperationDescriptor` is authoritative in Go for runtime switches, limits, preconditions, telemetry and MCP hints. `TestOpenAPIContract` enforces strict bidirectional parity between them.

## D8. Excluded areas

**Decision.** Keep the exclusions in the [coverage map](native-coverage.md): direct Network Agent calls (`Nag*`), remote screen, cloud and MSP features, local crypto helpers, console internals, self-service TOTP secret registration (`TotpRegistration`), internal event publishing (`EventNotificationsApi`) and SMS queue plumbing (`SmsQueue`), plus the multitenancy subset of `UserDevicesApi`. Every excluded class has an explicit reason in `native-coverage.md`. Remote diagnostics (`NagRdu`) is marked as a deferred specialist capability capability, disabled by default, requiring a separate direct-agent transport design.

## D9. Domain order

**Decision.** Keep the domain order below, with `WolSender` in groups-and-devices (`Devices`) where it belongs by domain. Groups and devices come first (gated on resolving the [child group identity gate](resource-references.md#child-group-release-gate) for child group writes). Tasks come before policies to prove the `execute` path, `202` with `Location`, and the `applied` guarantee early. Policies reuse the mechanics settings engine. Access control stays late (access-and-topology) and disabled by default.

## D10. Go library design and DDD scaling

**Decision.** Keep the module root (`kscapiadapter`) as the public Go library with domain facades on `Client` (`Groups()`, `Devices()`, `Tasks()`, `Policies()`, etc.), zero external dependencies in `go.mod`, and strict package boundaries enforced by `boundary_test.go`.

- **No God-packages (SRP / DDD):** Split private implementation by bounded context inside `internal/kscapi` (native anti-corruption layer per domain plus shared `async_action`, `settings_store`, `file_transfer` runners) and `internal/httpapi` (one descriptor-driven middleware pipeline handling auth, drain, headers, switches, preconditions, admission, strict JSON decoding, dispatch and rendering, with thin per-domain route binders).
- **Single policy engine (DRY / DIP):** Operator capability switches (`CapabilityPolicy`: allowed impacts, operation allowlist/denylist, `require_if_match_for`) live in the root package and implement `Authorizer`. Both Go callers and the HTTP server execute the exact same authorization and switch logic.
- **Strong value objects:** Represent `ETag`, `Operation`, `Impact`, `ReplaySafety`, `Guarantee`, `BlastRadius` and versioned resource references (`grp_1_`, `dev_1_`, `tsk_1_`, `pol_1_`, etc.) as typed Go values rather than raw strings. Every new resource kind requires its own verified Identity Witness Gate (matching `resource-references.md`) before enabling writes.

## D11. File and binary transfers

**Decision.** Separate binary import/export/upload/download routes from the 1 MiB strict JSON control plane.

- Uploads (`POST /v1/policies/import`, `POST /v1/packages/upload`, etc.) accept `application/octet-stream` with mandatory `Content-Length`, bounded by operator-configured `max_upload_bytes`, and optional caller `X-Content-SHA256` verified end to end.
- Inside `internal/kscapi`, uploads run on a dedicated connection in the async/transfer lane (never the ordinary session socket, because KSC closes TCP on HTTP `413`), enforce `Expect: 100-continue` with chunks at most 1 MiB, reconnect with smaller chunks on `413`, and call `CancelFileUpload` on abort or error. The adapter never stages untrusted uploads on local disk.
- Downloads stream bounded bytes with `application/octet-stream`, `Content-Disposition: attachment`, `X-Content-Type-Options: nosniff`, `Cache-Control: no-store` and `X-Content-SHA256`.

## D12. Write outcome HTTP status codes and no-null envelopes

**Decision.** Never return HTTP `200` for an `unknown` single-target or all-unknown write outcome, and omit absent fields instead of emitting JSON `null`.

- `201 Created` (with `Location` and optional `ETag`): synchronous resource creation with `outcome: "succeeded"`.
- `200 OK` (with optional `ETag`): synchronous `succeeded` (non-create), `confirmed_cancelled`, or `partially_succeeded` bulk outcomes (carrying per-target `targets[]`, `counts`, and per-target `error` reusing `problemDiagnostic`).
- `202 Accepted` (with `Location` and `Retry-After`): `accepted` or `in_progress` KSC task or verified self-tracking resource.
- `4xx` (`application/problem+json`): rejection before any mutating KSC call (guaranteed zero side effect).
- `502 Bad Gateway` / `504 Gateway Timeout` (`application/problem+json` extended with `outcome: "unknown"`, `recovery: "reconcile"`, optional `reconcile` hint and `targets[]`): post-dispatch failure or timeout whose remote effect is uncertain. No HTTP client checking `2xx` can mistake an unknown write for success.

## Review and grill defects resolved

The strict code/architecture review and autonomous design-tree session caught and fixed twelve defects in the initial draft:

1. **RFC 7396 vs `strictjson` collision:** Dropped `application/merge-patch+json` (which relies on `null`) in favor of `application/json` closed patch objects with explicit `clear` lists (D6).
2. **`PATCH`/`DELETE` `/preview` URL collision:** Switched from fixed `POST …/preview` to verb-preserving `/preview` routes (D7).
3. **Three competing operation ID formats:** Unified dotted `ID` and camelCase `OpenAPIOperationID` in one descriptor with 1:1 parity testing (D7).
4. **OpenAPI authority contradiction:** Realigned with Contract-First (`openapi.yaml` authoritative for wire schemas, bidirectional parity test against Go descriptors) (D7).
5. **Impossible `412` before any KSC call and existence oracle:** Clarified `412` aborts before any *mutating* KSC call, strictly after object-level authorization; added bulk all-or-nothing precheck and `400` rejection of wildcard/weak/list `If-Match` (D2).
6. **Head-of-line blocking and `ServerWriteTimeout` (20 s) vs 120 s `Prefer: wait`:** Added two-lane concurrency isolation (`gate` vs `asyncGate`), `http.ResponseController.SetWriteDeadline`, `Preference-Applied`, and immediate shutdown cancel (D3).
7. **HTTP `200` for `unknown` write outcome and `"result_ref": null`:** Mapped uncertain single-target/all-unknown writes to `502`/`504` problem documents and removed JSON `null`s from the outcome envelope (D12).
8. **Settings storage method and addressing bugs:** Replaced hardcoded `Ss_Update`/`Ss_Apply` with explicit `(section, path)` addressing, method selection (`Ss_Update`/`Ss_Replace`/`Ss_Delete`), `Ss_ApplyAsync` (for `KLEXTAUD_OBJ_REVISION`), `Ss_Release`, key-addressed array removal and parent-lock detection (D6).
9. **Missing binary transfer contract:** Added bounded `application/octet-stream` streaming over dedicated connections with `Expect: 100-continue`, `413` reconnect and `CancelFileUpload` (D11).
10. **Audit log vs `observability.md` redaction collision:** Separated strict no-reference stderr telemetry from a dedicated mode-0600 write audit sink (D5).
11. **Missing Go library API, DDD scaling and Identity Witness Gates:** Specified `kscapiadapter` write types, `CapabilityPolicy` as `Authorizer`, bounded-context package structure, versioned `*_1_` prefixes and per-resource identity gates including the groups-and-devices child-group dependency (D10).
12. **Coverage map inconsistencies:** Placed `WolSender` in groups-and-devices, documented exclusion reasons for `TotpRegistration`/`EventNotificationsApi`/`SmsQueue` and `UserDevicesApi` multitenancy methods, and split exposed vs internal counts (D8, D9).
