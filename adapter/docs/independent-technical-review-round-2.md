# Second-round independent technical review

18 December 2026 · Independent design and implementation-readiness review · All nine findings resolved at design level

**Verdict.** Keep the Go module layout, single-operator standalone profile and zero-config defaults. No additional services, session pools, cursor stores or runtime schema engines are needed. Nine concrete implementation, security, OpenAPI-compatibility and container-operations defects were found in the closed draft and fixed across the design documents, OpenAPI specification and optional lab sidecar guide. No production Go code or new live KSC run was performed during this review; two local Go 1.27.5 probes verified regex compilation and transport behavior.

## Decision

All nine findings below were accepted and incorporated on 18 December 2026 into [openapi.yaml](openapi.yaml), [operations.md](operations.md), [go-design.md](go-design.md), [client-contract.md](client-contract.md), [rest-conventions.md](rest-conventions.md), [device-search-http.md](device-search-http.md), [resource-model.md](resource-model.md), [resource-references.md](resource-references.md), [public-api.md](public-api.md), [ksc-transport.md](ksc-transport.md), [quality-and-release.md](quality-and-release.md), [standalone-validation.md](standalone-validation.md), [README.md](README.md) and the sibling [adapter sidecar guide](../../docs/adapter-sidecar.md). Implementation and live verification gates remain open.

## Findings

### 1. High · Contradictory secret-permission rules between `operations.md` and the lab sidecar

`docs/operations.md` required secret files to be owned by the runtime UID (`0400`/`0600`) with "no additional ACL readers" or root-owned `0440` with "a dedicated service group containing only the runtime identity", rejecting "unverifiable permissions". Simultaneously, `ksc-in-a-box/docs/adapter-sidecar.md` instructed operators to keep host ownership and grant UID `65532` access via "ownership or ACLs". In addition, minimal containers (`65532:65532`) may have no `/etc/group` entry for group-membership checks, filesystems such as virtiofs/tmpfs return `EOPNOTSUPP` for POSIX ACL xattrs, and path-based `tls.LoadX509KeyPair` introduces a TOCTOU gap after permission checks.

**Resolution.** Aligned [operations.md](operations.md#secret-checks-at-startup) and the [sidecar guide](../../docs/adapter-sidecar.md) on fd-based validation (`O_NOFOLLOW` / `fstat` on the opened file, loading TLS material from validated bytes via `tls.X509KeyPair`). Reject non-regular files, world access (`0007`) and group write (`0020`). Accept runtime-UID `0400`/`0600` or read-only container mount `0:<runtime-GID>` `0440` without requiring `/etc/group` enumeration. Inspect ACL entries only when supported by the filesystem, rejecting unauthorized readers and treating `EOPNOTSUPP`/`ENOTSUP` as no ACLs rather than startup failure.

### 2. High · `healthcheck` fails on wildcard listeners (`0.0.0.0:8443`) and CA-signed remote certificates

`operations.md` required `healthcheck` to verify HTTPS against the configured local certificate at loopback, while the container sidecar binds a wildcard address (`0.0.0.0:8443`) and remote deployments replace `tls.crt` with an operator-issued certificate whose SAN matches an external DNS name rather than `127.0.0.1` and whose leaf is not a CA.

**Resolution.** Updated [operations.md](operations.md#packaging-and-lifecycle) so `healthcheck` derives the loopback target (`127.0.0.1:<port>` or `[::1]:<port>`) for wildcard listeners, verifies the peer's presented leaf certificate directly against the configured `tls_cert_file` leaf (exact DER/SPKI match) on loopback without disabling TLS verification, and reads only `listen` and `tls_cert_file` (never secret files).

### 3. High · OpenAPI 3.1.1 draft breaks `/v1` forward compatibility and omits documented `422` responses

Four contract defects existed in `docs/openapi.yaml`:

1. `FieldPage.items[].constraints` marked `minLength` and `pattern` as `required`, which would break `/v1` as soon as a non-string filterable field (`status`, `last_seen`, integer) is added.
2. `FieldPage` response schemas closed `returned.maximum: 4`, `items.maxItems: 4`, `operators.items.const: eq` and response `FieldId` enums. Widening response enums or `maxItems` in a later `v1.x` release triggers breaking-change failures in `oasdiff` and strict clients.
3. `listDeviceFields` (`GET /v1/devices/fields`), `getDevice` (`GET /v1/devices/{ref}`) and `listGroupRoots` (`GET /v1/groups/roots`) omitted explicit `'422'` responses even though `device-search-http.md`, `resource-references.md` and `rest-conventions.md` mandate `422` for missing `name` with `include=constraints`, malformed/wrong-kind references and unknown query parameters.
4. `Page.warnings.items` did not forbid `status`, unlike `Page.error`.

**Resolution.** Updated [openapi.yaml](openapi.yaml), [device-search-http.md](device-search-http.md#field-discovery) and [rest-conventions.md](rest-conventions.md#compatibility): made `constraints` properties optional (with `maxLength`), kept `FieldPage` response identifiers/operators open strings bounded by `maxItems: 100` (enforcing exact active-profile combinations via catalog contract tests), added `'422'` to `listGroupRoots`, `listDeviceFields` and `getDevice`, and introduced a shared `EmbeddedDiagnostic` schema forbidding `status` for both `error` and `warnings`.

### 4. High · Reference MAC verification before operation-level `Authorize` creates a MAC oracle

`go-design.md` validated the reference MAC (returning `404` on invalid tag) before evaluating operation-level `Authorize` (returning `403` on denied operation). An authenticated caller denied access to `searchDevices` or `getDevice` could distinguish forged tags (`404`) from valid tags (`403`).

**Resolution.** Fixed the execution order in [go-design.md](go-design.md#one-search-from-entry-to-cleanup), [client-contract.md](client-contract.md#5-authority-and-approval) and [rest-conventions.md](rest-conventions.md#authentication-and-authority): authenticate (`401`), validate wire syntax and reference kind/length (`400`/`413`/`415`/`422`), evaluate operation-level `Authorize` (`403`), verify the reference MAC (`404` on mismatch with zero KSC calls), then resolve in KSC and run object/scope-level `Authorize` (`404` on denial or mismatch).

### 5. Medium · Unbounded `Search.filter.value` length and Go `regexp` incompatibility with ECMA-262 `\u0000`

`Search.filter.value` had no `maxLength`, allowing oversized filter strings (doubled further by KSC `""` quote escaping) to reach KSC and fail upstream instead of failing locally with `422`. In addition, a local Go 1.27.5 probe confirmed that `regexp.Compile` rejects the OpenAPI ECMA-262 pattern `^[^*?\[\]\u0000-\u001F\u007F]+$` with `error parsing regexp: invalid escape sequence: \u`.

**Resolution.** Added `maxLength: 256` to `Search.filter.value` and `FieldPage.constraints` in [openapi.yaml](openapi.yaml) and [device-search-http.md](device-search-http.md#field-discovery). Documented in [go-design.md](go-design.md#contract-ownership) and [quality-and-release.md](quality-and-release.md#review-regression-checks) that OpenAPI and discovery emit ECMA-262 JSON Schema syntax (`\u0000-\u001F\u007F`) while Go validates directly on runes (or RE2 `\x00-\x1F\x7F`) with a shared equivalence test.

### 6. Medium · Go `Device` struct drift (`Group *GroupRef`) and unspecified `KLHST_WKS_STATUS_ID` mapping

`resource-model.md` included `Group *GroupRef` on `Device` even though the first read profile omits `group` from `FieldId`, `openapi.yaml` and `public-api.md` (and cannot issue a `GroupRef` for a device inside a child group when child navigation is disabled). In addition, `standalone-validation.md` recorded `KLHST_WKS_STATUS_ID=0` on newly registered agents, but no document specified the native status-code mapping to `ok`/`warning`/`critical`/`unknown` or required a live fixture exercising all three non-unknown states.

**Resolution.** Deferred `Group *GroupRef` from the first-profile `Device` struct in [resource-model.md](resource-model.md#1-concrete-snapshots), clarified `limit == 0` default behavior on `Groups.Children` in [public-api.md](public-api.md#group-entry-points), and added an explicit `KLHST_WKS_STATUS_ID` mapping verification gate to [standalone-validation.md](standalone-validation.md#device-search) and [quality-and-release.md](quality-and-release.md#review-regression-checks).

### 7. Medium · Unspecified native method for child groups and silent post-idle failure in `ksc-transport.md`

1. The child-group gate did not specify whether `listGroupChildren` uses `HostGroup.FindGroups` (bounded `ChunkAccessor` traversal with `KLGRP_FIND_FROM_CUR_VS_ONLY=true` and `KLSRVH_SLAVE_REC_DEPTH=0`, noting `FindGroups` lacks `KLGRP_HST_ROWS_COUNT_LIMIT`) or `HostGroup.GetSubgroups` (unbounded single array).
2. A long-lived standalone adapter reusing a KSC session without local idle/age tracking would fail the first request after KSC's 15-minute idle timeout with `502` because `ksc-transport.md` only renewed sessions "known expired before dispatch".
3. Non-replayable KSC POSTs should also clear `Request.GetBody` as defense-in-depth so `net/http.Transport` can never silently replay a POST across a broken keep-alive socket.

**Resolution.** Updated [ksc-transport.md](ksc-transport.md), [resource-references.md](resource-references.md#child-group-release-gate) and [client-contract.md](client-contract.md#7-concurrency-and-session-recovery): specified `FindGroups` with `ChunkAccessor` release and current-only/depth-zero constraints for child navigation; added local session `lastUsedAt` and `createdAt` tracking for proactive pre-dispatch renewal plus clearing dead sessions on unexpected session-expired `401` (with at most one bounded re-auth on the initial pre-handle read, never after handles/mutations and never retrying definitive password rejection); and required `Request.GetBody = nil` on non-replayable POST requests.

### 8. Medium · Go `net/http` boundary hardening, `Close()` timeout and `config.json` limits ordering

Several concrete HTTP and host-lifecycle details were unspecified:

- Standard Go `http.ServeMux` returns plain-text `404`/`405` responses without authentication, `X-Request-ID`, `Cache-Control: no-store` or `application/problem+json`.
- `r.URL.Query()` silently discards malformed percent-encoding errors; `url.ParseQuery(r.URL.RawQuery)` and strict decimal positive-integer parsing for `limit` are required.
- `POST /v1/devices/search` `Content-Type` validation (`415`) needs RFC 9110 media-type parsing (`application/json`, optional `charset=utf-8`).
- `subtle.ConstantTimeCompare` returns immediately on length mismatch; comparing fixed-length SHA-256 digests of the presented and configured tokens avoids leaking token length.
- `client.Close()` did not specify which `Limits` field bounds shutdown (`Limits.CleanupTimeout`), and `operations.md` required validating `limits` and timeout ordering without showing the optional `limits` fields or exact ordering inequalities.

**Resolution.** Documented all five requirements in [rest-conventions.md](rest-conventions.md), [go-design.md](go-design.md), [client-contract.md](client-contract.md#8-shutdown), [operations.md](operations.md#one-configuration-contract) and [quality-and-release.md](quality-and-release.md#review-regression-checks).

### 9. Low · `Device.issues` uniqueness and mutual-exclusion check

OpenAPI alone does not prevent a `Device` payload from containing duplicate `issues` entries for the same field or reporting an issue for a field that is also populated on the object.

**Resolution.** Added a semantic negative-fixture check to [quality-and-release.md](quality-and-release.md#review-regression-checks) requiring at most one `issues` entry per field and mutual exclusion with populated fields.
