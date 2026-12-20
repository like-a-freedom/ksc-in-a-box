# Go package design for ksc-api-adapter

18 December 2026 · Implemented standalone profile

The HTTPS server and direct [Go callers](public-api.md) use the same group and device operations. A host owns its client. The client owns the KSC session. Each search owns its accessor through release.

## Package boundaries

The module root is the public Go library. Moving it under src would change the import path for callers. Follow the [Go module layout](https://go.dev/doc/modules/layout) with executables in cmd and private dependencies in internal. Keep external tests next to their package, split by [client lifecycle](../client_test.go), [roots](../groups_test.go) and [device search](../devices_test.go).

```text
cmd/ksc-api-adapter -> internal/httpapi -> kscapiadapter -> internal/kscapi
```

| Package | Owns | Direct local dependencies |
| --- | --- | --- |
| [cmd/ksc-api-adapter](../cmd/ksc-api-adapter) | Init, serve, healthcheck, secret loading, operator policy, composition and shutdown | Root, config, secretfile, httpapi, telemetry |
| [internal/httpapi](../internal/httpapi) | Authentication, route table, admission, HTTP validation, response types and diagnostics | Root, strictjson, telemetry |
| [kscapiadapter](../client.go) | Public values, normalized intent, authority, field mapping, references, limits and coverage | kscapi, telemetry |
| [internal/kscapi](../internal/kscapi) | Native requests, TLS, sessions, KSC wire types, traversal and cleanup | endpoint, telemetry |
| [internal/config](../internal/config) | Strict configuration, path resolution, probe settings and timeout ordering | Root (client limits), endpoint, secretfile, strictjson |
| [internal/endpoint](../internal/endpoint) | Origin and host/port syntax without network access | Standard library |
| [internal/secretfile](../internal/secretfile) | File descriptor, permission and ACL checks, private writes and TLS key pairs | Standard library |
| [internal/strictjson](../internal/strictjson) | Closed objects, exact integers, strict Unicode, unique names and atomic decoding | Standard library |
| [internal/telemetry](../internal/telemetry) | Local trace propagation and allowlisted attempt records | Standard library |
| [internal/kscapitest](../internal/kscapitest) | Scripted TLS peer for tests only | Standard library |

[Boundary tests](../boundary_test.go) check the import directions and module requirements. The root keeps [snapshots](../model.go), [reference validation](../references.go), [field bindings](../fields.go), [groups](../groups.go), [search](../devices.go), [lookup](../device_get.go) and [error classification](../errors.go) separate. The private KSC client accepts typed requests and returns rows, exhaustion evidence and cleanup failures. Raw RPCs, session IDs and accessors stay inside the native package.

The host varies credential, second-factor and authorization callbacks. The rest of the implementation uses concrete Go types. A future query CLI or MCP host can import the root without the HTTP server. Connection-bound actions and uploads have separate design and verification requirements.

## Contract ownership

[OpenAPI](openapi.yaml) describes the business wire contract. The root owns shared semantics and the native package owns protocol details.

| Operation ID | HTTP | Go |
| --- | --- | --- |
| `listGroupRoots` | `GET /v1/groups/roots` | `client.Groups().Roots(ctx)` |
| `listDeviceFields` | `GET /v1/devices/fields` | `client.Devices().DescribeFields(ctx, q)` |
| `getDevice` | `GET /v1/devices/{ref}` | `client.Devices().Get(ctx, ref, nil)` |
| `searchDevices` | `POST /v1/devices/search` | `client.Devices().Search(ctx, q)` |

The [HTTP handler](../internal/httpapi/handler.go) uses the same operation table for method checks, dispatch, tracing and [contract validation](quality-and-release.md#contract-first). Method and route errors under `/v1` pass through authentication. Operational probes are separate. The renderer emits explicit public fields and derives `returned` from the result length.

Richer filters and [child navigation](resource-references.md#child-group-release-gate) are proposed extensions. Enable each only after its contract, authorization and live checks agree.

## One search from entry to cleanup

1. HTTP creates local correlation IDs and sets an ordinary deadline before validation and admission. It authenticates the operator, checks the media type and obtains an admission slot before [reading and decoding the body](rest-conventions.md#decoding-requests). A saturated handler returns 503 without parsing JSON. An explicit zero or null limit fails here. An omitted limit becomes the Go default.
2. The root validates the parsed reference, effective limits, literal filter and projection. It acquires the client within the earlier caller or client deadline. Operation-level authorization precedes MAC verification. Malformed input, operation denial and invalid tags produce zero native calls.
3. The native client logs in lazily or reuses its session. It resolves the root role in the configured primary context. The root invokes the policy again for the actual group ID. A denial conceals that group and never issues FindHosts.
4. The root supplies the enabled projection, validated optional name and `limit + 1`. The native package adds identity and ownership attributes, submits FindHosts, registers release, reads by actual counts and keeps the original session through cleanup. A lost acquisition reply causes bounded session retirement.
5. The root validates every observed row, including lookahead, before disclosure. It creates references or an unresolved reason, removes internal fields and derives [coverage](device-search-http.md#work-and-result-bounds). It makes no per-row RPCs.
6. HTTP inspects the page and the error. A later failure with usable rows yields a partial page. A failed operation without usable rows yields a problem. Cleanup warnings survive either result. The native operation has finished cleanup before the first response byte.

## Client and execution model

One long-lived client serves one operator, target and policy. The [transport decision](ksc-transport.md) explains serialization. Handlers borrow that client. The host bounds simultaneous operations and queued callers. On restart, persistent [reference settings](resource-references.md) allow fresh resolution without a shared cache.

On shutdown the command marks readiness false, wakes waiters, drains HTTPS and closes the client. The client cancels active work and waits for accessor release before ending its session. A cleanup timeout retires the transport and reports uncertainty. See [shutdown](client-contract.md#8-shutdown) and [observability](observability.md).

## First vertical slice

The [external-package tests](../devices_test.go) exercise the importable API. Controlled peers cover authorization, malformed replies, short chunks, lost replies, recovery and release. [HTTP tests](../internal/httpapi) compare the same searches with direct Go results. [Live verification](standalone-validation.md#adapter-verification) includes a fresh service instance whose first business request uses a saved reference.

## Lab

Use an external, opt-in standalone KSC installation. Supply the certificate, endpoint and a restricted account explicitly using the [live test instructions](quality-and-release.md#ci-and-the-live-lab). Docker, license acceptance and production credentials stay outside the library and ordinary tests. Record server build and emulation mode. A single installation cannot establish gateway or independent-server guarantees.
