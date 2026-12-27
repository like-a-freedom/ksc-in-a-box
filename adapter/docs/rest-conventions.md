# REST conventions for standalone KSC

18 December 2026 · Standalone read profile · [OpenAPI](openapi.yaml) · [Device search](device-search-http.md)

## Compatibility

Use HTTPS and JSON. The public major version lives in the path, independently of the KSC version, Go module and OpenAPI dialect. The document uses [OpenAPI 3.1.1](https://spec.openapis.org/oas/v3.1.1.html) and document version 0.2.0. The repository contains a working server. Release compatibility has yet to begin.

After release, keep operation IDs, meanings, field types, required inputs, default scope, default projection and closed enum values stable within v1. Adding optional input or output fields is compatible. Reject unknown request properties and query parameters, duplicate JSON keys and repeated scalar parameters. Clients ignore extra response properties and treat unknown diagnostic codes conservatively. A breaking change requires a new major path. Never silently broaden a query.

### Decoding requests

Require one bounded UTF-8 JSON object and EOF after optional whitespace. On `POST /v1/devices/search`, parse `Content-Type` with RFC 9110 media-type rules (`mime.ParseMediaType`), accepting only `application/json` with an omitted or case-insensitive `utf-8` charset and returning `415` otherwise. Content coding is unsupported. GET routes reject request bodies. Parse query strings strictly via `url.ParseQuery(r.URL.RawQuery)` (never silently ignoring malformed percent-encoding), reject unknown or repeated scalar parameters, and allow query parameters only for [field discovery](device-search-http.md#field-discovery). Any future query `limit` must be a strict unsigned decimal integer without leading zeros or whitespace. At every JSON depth compare decoded property names exactly, including case. Reject duplicates after escape decoding, unknown properties and explicit nulls. Reject invalid Unicode instead of replacing it. Check numeric limits as exact decimal values within the input budget. Accept 1, 1.0 and 1e0 as the same integer. Reject fractions, overflow and out-of-range values before conversion. Use one validated representation for policy and dispatch. A single Go Decode with DisallowUnknownFields is insufficient.

### Moving to another major

A new KSC release alone does not trigger a new REST major. Verify capabilities per build and keep v1 semantics. For example, changing direct membership to recursive search by default requires v2. An explicit opt-in flag preserving the old default can ship in v1.

- Publish a separate versioned OpenAPI document and migration notes before introducing `/v2`. Run v1 and v2 side by side during migration against shared Go operations where semantics match. Keep clients pinned to their chosen major.
- Provide no `/latest`, unversioned business routes, automatic version negotiation or redirects between majors. A documentation link may point to the newest stable guide. Generated clients pin an exact specification revision.
- Publish a **deprecation notice with an explicit EOL date and time in UTC** for each retiring major. Include the affected routes, effective deprecation date, last supported release, replacement major, migration guide, changed defaults, error codes and reference compatibility. Publish it in the versioned documentation and release notes before deprecation. Do not announce a retirement with an unspecified EOL.
- During overlap, mark affected OpenAPI operations `deprecated: true`. Send [Deprecation](https://www.rfc-editor.org/rfc/rfc9745.html) with the effective date, [Sunset](https://www.rfc-editor.org/rfc/rfc8594.html) with the later EOL instant and a Link header with rel="deprecation" pointing to the notice. Derive dates from the same release metadata and check agreement in release tests. No fixed overlap duration is promised.
- At EOL, support ends and new adapter releases stop serving that major. An already installed standalone binary keeps its existing behavior. No date-triggered shutdown or forced upgrade.
- Test old clients against the new deployment and compare both majors on shared fixtures. Releases removing a major return 410 for its retired routes during the documented retirement window. Never replay a request against another major automatically.

## Authentication and authority

For the single-operator prototype, provision one high-entropy opaque bearer credential specifically for the adapter. Bind it to one configured operator, target and read policy. Use a secret provider, parse a single `Authorization` header with a case-insensitive `Bearer` scheme and one non-empty token, compare fixed-length SHA-256 digests of the presented and configured tokens in constant time (avoiding length-mismatch timing leaks), and reject missing configuration at startup. Rotate by replacing the credential and invalidating the old binding. No issuance endpoint, JWT parser or IAM dependency is required. Keep access local by default.

Send the credential only in the [Authorization header](https://www.rfc-editor.org/rfc/rfc6750.html#section-2.1) over verified TLS. Never forward it to KSC. The host supplies separate least-privilege KSC credentials. The [live Bearer rejection](standalone-validation.md) concerns the native server. It says nothing about an adapter-issued credential. A future remote MCP server needs its own audience and authorization design.

Authenticate every request under `/v1/` before route dispatch (leaving only `/livez` and `/readyz` unauthenticated), including discovery, unknown paths and unsupported methods. Serve custom `application/problem+json` responses with `X-Request-ID` and `Cache-Control: no-store` (plus `Allow` on `405`) instead of default Go `ServeMux` plain text. Check operation-level permissions (`403`) on syntax-valid requests before verifying reference MAC tags so denied callers cannot probe tag validity. Conceal invalid tags, nonexistent objects and inaccessible objects behind the same `404`. A missing or invalid adapter token returns `401` with `WWW-Authenticate: Bearer realm="ksc-api-adapter"`. A configured KSC login failure returns `502`. Do not retry under another identity. Defer shared access until restricted-user isolation and audit attribution are demonstrated.

## References

Use URL-safe opaque strings with separate `grp_` and `dev_` namespaces. Clients store and echo the entire value. The MAC protects integrity only. The selector is readable. The prefix is a type check only. A reference identifies a resource within a configured target and virtual server. It contains no session, authorization grant or caller-provided destination. The host must resolve it on a fresh instance with the same configuration. Do not use a process-local map.

Validate syntax and type, then resolve current ownership and visibility. Refuse ambiguous, stale or rebound identities. Never recover by matching a display name. Return `origin` for display and either `ref` or `unresolved` on a device row. An unresolved row cannot be used for GET. The [reference design](resource-references.md) describes the encoding and its limits. Disable targeted reads if resolution cannot be made safe.

## Representations and bounded lists

Use snake_case names and UTC timestamps ending in Z. Omit unrequested fields. Report a requested missing value in `issues` using the [presence rules](resource-model.md#3-presence). Preserve zero and false. The device detail route uses the same snapshot as search with the default projection. A targeted lookup must never enumerate an entire group.

Lists always include `items`, `returned` and `coverage`. The [coverage table](device-search-http.md#work-and-result-bounds) applies to every list. The first profile has no cursor, offset or total. A client cannot infer resumability from `has_more`. Reject unsupported pagination inputs. Roots are limited to the two entry roles. Field discovery returns the complete local selection. [Child navigation](resource-references.md#child-group-release-gate) is deferred. Never load a full product schema to answer discovery.

## Failures and diagnostics

Return `application/problem+json` for failures using [RFC 9457](https://www.rfc-editor.org/rfc/rfc9457.html#section-3). Use a stable problem type URI, a short safe title, the actual HTTP status, a stable code and a server-generated request ID. The optional path identifies a public input field. Never echo values. Use the same ID in `X-Request-ID` on every response. Correlate native calls internally under the [diagnostic rules](integration-concept.md#failures-and-observable-outcomes). Send `Cache-Control: no-store` on successes and errors. Suppress tokens, session handles and query bodies in logs.

For useful rows followed by a failed read, keep HTTP 200 and include `coverage: partial` and an embedded diagnostic in `error`. It carries no second HTTP status. A cleanup warning does not invalidate known results. With no useful data and a failed read return a problem. Empty successful searches remain HTTP 200. Honor Retry-After on 429 or 503 within the caller's deadline. No automatic replay by proxies.

## Acceptance checks

- Resolve a root on instance A and search on B. Also read a device on a restarted A. Repeat with a wrong type, changed target, revoked permission and recycled native key. No stale reference may resolve to another object.
- Reject a rotated adapter token before contacting KSC. Distinguish a bad KSC credential from an invalid caller. Check identical 404 disclosure and redacted logs.
- Verify zero, exact limit, extra row, uncertain cap and interrupted reads. Assert `returned == len(items)`, matching request IDs and no-store headers. Repeat the two-agent test under restricted identities before enabling shared access.

See the [adapter run](standalone-validation.md#adapter-verification) and the [remaining release checks](quality-and-release.md#review-regression-checks).
