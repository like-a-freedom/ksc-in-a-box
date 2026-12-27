# Mechanics Implementation Plan

26 December 2026 · Implements the mechanics foundation of the [full read and write contract](full-contract.md) and [decision record](contract-decisions.md)

## Scope and guardrails

- Baseline commit: `b4bf343` (working tree clean; all prior design docs committed).
- Strictly implements **mechanics** only. No unverified domain KSC mutation endpoints are exposed on production routes before passing their [exposure gates](full-contract.md#12-exposure-gate-per-operation) and live lab verification.
- The 4 existing read endpoints (`listGroupRoots`, `listDeviceFields`, `getDevice`, `searchDevices`) stay 100% wire-compatible with [openapi.yaml](openapi.yaml).
- Zero external runtime dependencies in `adapter/go.mod`; import DAG enforced by `adapter/boundary_test.go`.
- Method: strict TDD (red → green → refactor), sequential stages in priority order, commit + stage-gate review after each stage, and a final two-axis code review (Standards + Spec) against `b4bf343`.

## Priority-ordered stages

### Stage 1 — Root value objects, `OperationDescriptor` registry, `ETag`, write outcomes & `CapabilityPolicy`

- **Why first:** Every lower and upper layer (policy, audit, HTTP pipeline, future domain facades) depends on these pure, network-free domain types.
- **Files:**
  - `adapter/descriptors.go`, `adapter/descriptors_test.go`: `Impact`, `ReplaySafety`, `BlastRadius`, `PreconditionMode`, `Guarantee`, `DurationKind`, `SecretHandling`, `EvidenceLevel`, `OperationDescriptor`, `Validate()`, `Client.Descriptors()`, and the 4 baseline read descriptors.
  - `adapter/model.go`: migrate the 4 Go `Operation` constants to canonical dotted IDs (`groups.roots.list`, `devices.fields.list`, `devices.get`, `devices.search`) while keeping `OpenAPIOperationID` camelCase (`listGroupRoots`, `listDeviceFields`, `getDevice`, `searchDevices`); extend `Intent` with optional write metadata (`Impact`, `PreviewOnly`, `TargetCount`).
  - `adapter/etag.go`, `adapter/etag_test.go`: strong `ETag` value object (`"rev:<kind>:<rev>"`, `"fp1:<base64url-sha256>"`), `ParseStrongETag` (rejecting `*`, weak tags, comma lists, unquoted/malformed), canonical JSON fingerprint helper, constant-time `Equal`.
  - `adapter/write_types.go`, `adapter/write_types_test.go`: `WriteOutcomeState`, `TargetOutcome`, `ReconcileHint`, `OutcomeCounts`, `WriteOutcome[T]`, `BulkWriteOutcome`, `AcceptedOperation`, `WriteOptions`, `Preview[T]`, `RiskItem`, `AuditEvent`, `AuditSink`.
  - `adapter/errors.go`: add `ErrConflict`, `ErrPreconditionFailed`, `ErrPreconditionRequired`, `ErrUnsupportedHeader`, `ErrInvalidHeader`, `ErrOutcomeUnknown`.
  - `adapter/policy.go`, `adapter/policy_test.go`: `CapabilityPolicy` implementing `Authorizer` (default read-only, `AllowedImpacts`, `AllowOperations`, `DenyOperations`, `RequireIfMatchFor`, `domain.*` wildcard matching, `TargetGeneration` check, `RequiresIfMatch(desc)` helper).
- **Stage-gate 1:** `go test -race -count=1 . ./cmd/...`, verify immutability of returned descriptor slices, strict `ETag` rejection, default read-only denial, and zero external deps.

### Stage 2 — Operational telemetry write metadata & dedicated `AuditSink` leaf

- **Why second:** Separates strict no-reference stderr telemetry from the dedicated mode-0600 write audit log before any runner or HTTP handler emits records.
- **Files:**
  - `adapter/internal/telemetry/trace.go`, `adapter/internal/telemetry/trace_test.go`: add non-inventory write fields (`Impact`, `Guarantee`, `TargetCount`, `PreconditionMode`, `Outcome`) without allowing references, hostnames, credentials or KSC strings.
  - `adapter/internal/audit/audit.go`, `adapter/internal/audit/audit_test.go`: stdlib-leaf JSONL `FileSink` (mode `0600`, `O_APPEND|O_CREATE|O_NOFOLLOW`, startup writability check, secret/blob safety check via typed fields only, concurrency-safe writes).
  - `adapter/boundary_test.go`: classify `internal/audit` as `roleStdlibLeaf` and allow `cmd/ksc-api-adapter` to import it (keeping `root` and `internal/httpapi` decoupled via `Config.AuditSink`).
- **Stage-gate 2:** `go test -race -count=1 ./internal/telemetry ./internal/audit .`, canary redaction test and `0600` permission / symlink-rejection tests.

### Stage 3 — `internal/kscapi` mechanics: async action runner, settings store engine & chunked upload runner

- **Why third:** Provides the three reusable KSC 17 protocol engines needed across all domains without adding any unverified endpoint.
- **Files:**
  - `adapter/internal/kscapi/constants.go`: add `AsyncActionStateChecker`, `SsContents`, and `FilesAcceptor` method path constants and error code constants (`STDE_UNAVAIL`, `STDE_NOACCESS`, `STDE_NOTFOUND`).
  - `adapter/internal/kscapi/async_action.go`, `adapter/internal/kscapi/async_action_test.go`: `AsyncActionRunner` owning a dedicated single-connection `http.Transport` (closed on uncertainty/error/cancel), polling `CheckActionState` honoring `lNextCheckDelay`, handling `STDE_UNAVAIL`/`STDE_NOACCESS`/`STDE_NOTFOUND`, finalized state consumption, and bounded cancel on deadline/shutdown returning `confirmed_cancelled` vs `unknown`.
  - `adapter/internal/kscapi/settings_store.go`, `adapter/internal/kscapi/settings_store_test.go`: RFC 6901 JSON Pointer parser/unescaper, `(section, path)` edit operations (`set`, `remove`, `append`, `remove_item` by `KLPRSS_ValConcatItemName`, `inherit`, `lock`, `unlock`), type-checking against stored values, refusal of absent paths, parent-lock conflict detection, sibling/concat-array/lock/secret-blob preservation, native `SsContents` sequence (`Ss_Read` → `Ss_Update`/`Ss_Replace`/`Ss_Delete` → `Ss_ApplyAsync` extracting `KLEXTAUD_OBJ_REVISION` or `Ss_Apply` → guaranteed `Ss_Release` → reread & compare).
  - `adapter/internal/kscapi/file_transfer.go`, `adapter/internal/kscapi/file_transfer_test.go`: `UploadTransfer` streaming directly from `io.Reader` (no temp disk staging), explicit `ContentLength` cap, whole-file SHA-256 header and verification, chunks ≤ 1 MiB, mandatory `Expect: 100-continue`, HTTP `413` TCP-close reconnect with reduced chunk size, and guaranteed `CancelFileUpload` on abort/error.
- **Stage-gate 3:** `go test -race -count=1 ./internal/kscapi/...` with fake TLS peers verifying connection affinity, poll delays, cancel races, sibling/lock/secret preservation, `Ss_Release` on all paths, `Expect: 100-continue`, `413` chunk halving, and `CancelFileUpload`.

### Stage 4 — Configuration & two-lane `Client` isolation

- **Why fourth:** Connects the new policies, limits, audit sink and isolated async lane before wiring HTTP.
- **Files:**
  - `adapter/internal/config/config.go`, `adapter/internal/config/config_test.go`: add optional `async_action_max_wait_ms` (default `120000`), `async_max_in_flight` (default `1`, max `4`), `transfer_timeout_ms`, `max_upload_bytes` (default `64 MiB`), `max_download_bytes`, `policy` (`CapabilityPolicy` section, default read-only), and `audit_log_file` (required when any non-read capability is enabled).
  - `adapter/client.go`, `adapter/client_test.go`: add `Config.AuditSink`, `Config.AsyncMaxInFlight`, isolated `asyncGate` lane (separate from ordinary `gate` capacity 1), `Client.Descriptors()`, and `Close()` cancellation across both lanes.
- **Stage-gate 4:** `go test -race -count=1 ./internal/config .`, verify two-lane isolation (holding `asyncGate` does not block ordinary `gate` call), verify config refuses write policy without `audit_log_file`, verify read-only default.

### Stage 5 — Descriptor-driven HTTP pipeline, control headers, `ResponseController` deadlines & `cmd` wiring

- **Why fifth:** Exposes mechanics cleanly at the HTTP boundary while keeping the 4 existing read routes untouched on the wire.
- **Files:**
  - `adapter/internal/httpapi/headers.go`, `adapter/internal/httpapi/headers_test.go`: `Idempotency-Key` rejection (`400`), single strong `If-Match` parsing (`400` on `*`, weak, list, malformed, `If-None-Match` on writes, `If-Match` on bulk), `Prefer: wait=<seconds>` parsing (`400` on invalid) and capping with `Preference-Applied`.
  - `adapter/internal/httpapi/problem.go`: optional post-dispatch `outcome`, `recovery`, `reconcile`, `targets` fields for `502`/`504` unknown write outcomes (omitted when absent, never `null`).
  - `adapter/internal/httpapi/write_render.go`, `adapter/internal/httpapi/write_render_test.go`: no-null `200`/`201`/`202` outcome envelopes, `ETag`, `Location`, `Retry-After`, `Preview` rendering.
  - `adapter/internal/httpapi/handler.go`, `adapter/internal/httpapi/pipeline_test.go`: verb-preserving `/preview` matching ahead of `{ref}`, 13-step oracle-safe precedence pipeline, per-request `http.NewResponseController(w).SetWriteDeadline(...)`, `AuditSink` invocation with `audit_write_failed` stderr warning on post-dispatch audit write failure, descriptor-driven routing for existing 4 reads + test-only synthetic write routes verifying every precedence step.
  - `adapter/cmd/ksc-api-adapter/serve.go`, `adapter/cmd/ksc-api-adapter/service.go`, `serve_test.go`, `service_test.go`: remove global fixed `http.Server.WriteTimeout` (now set per request by `ResponseController`), build `CapabilityPolicy` from config, wire `internal/audit.FileSink` when writes are enabled, migrate dotted `Operation` references.
- **Stage-gate 5:** `go test -race -count=1 ./internal/httpapi ./cmd/ksc-api-adapter`, verify all 13 precedence rules, `403`-before-`428`/MAC, no `412` existence oracle, `502`/`504` for `unknown` (never `200`), `ResponseController` deadline override, and `audit_write_failed` isolation.

### Stage 6 — Final verification & two-axis code review

- Run `gofmt -l .`, `go vet ./...`, `go test -race -count=1 ./...`, and `python3 -m unittest tests.unit.test_documentation -v`.
- Run two-axis code review (Standards + Spec) against `b4bf343`.
- Fix any findings, re-verify, and commit.
