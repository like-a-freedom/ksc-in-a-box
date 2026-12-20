# Standalone adapter implementation review

18 December 2026 · Reviewed `59fc301..bf103ed` · Corrections verified through `285fea5`

The review follows both public reads from the [service](../cmd/ksc-api-adapter) through the [Go API](public-api.md) to KSC and back. The two independent reviews below overlap on queue deadlines. Their counts exclude the subsequent live investigation and regression work.

## Standards

| Priority | Finding at `bf103ed` | Resolution and evidence |
| --- | --- | --- |
| P1 | Exported credential fields disclosed account and password through JSON, violating the [credential contract](client-contract.md#3-credentials-on-demand). | Private values created with `PasswordCredentials`. [Formatting tests](../client_test.go) cover credentials, errors by pointer and value, JSON and slog. |
| P1 | The HTTP admission queue sat outside the [operation timeout](client-contract.md#6-limits). | Start the deadline before body parsing and admission. [Queue and slow-body tests](../internal/httpapi/handler_test.go) assert expiry without native work. |
| P1 | The HTTPS server could log peer addresses and raw errors through the process logger, outside the [logging rules](observability.md#standalone-defaults). | A dedicated writer emits a fixed event. [The service test](../cmd/ksc-api-adapter/serve_test.go) forces a TLS handshake failure and checks the logs. |
| P2 | HTTP completion and KSC attempts lacked shared correlation and evidence for partial reads and cleanup. | [Request telemetry](../internal/telemetry/trace.go) connects the outcome, queue time and every native attempt. An HTTP 200 can carry a partial read and a separate release warning. |
| P2 | Oversized replies and unexpected MFA challenges could lose a provisional session before cleanup. | [The transport](../internal/kscapi/transport.go) captures a trustworthy ID before reading the body. [Challenge tests](../internal/kscapi/transport_test.go) distinguish abandoned, missing and conflicting session IDs. |
| P2 | Matching the configured certificate bytes alone allowed an expired or future certificate to pass the [probe](operations.md). | The [probe tests](../cmd/ksc-api-adapter/healthcheck_test.go) check certificate validity, exact leaf, trusted roots and redirects. |
| Design judgment | Three URL validators could drift across the library, configuration and transport. | [One endpoint package](../internal/endpoint) owns the accepted origin grammar. |

## Spec

| Priority | Contract and discrepancy at `bf103ed` | Resolution and evidence |
| --- | --- | --- |
| P1 | [“Start the operation deadline before waiting.”](ksc-transport.md#concurrency-decision) The HTTP queue started waiting first. | [The handler](../internal/httpapi/handler.go) uses the same deadline for validation, admission and the library call. Draining wakes queued callers. |
| P2 | [“Operation, original session”](ksc-transport.md#connection-and-session-ownership) was violated when a session crossed its age threshold during chunk traversal. | [SearchHosts](../internal/kscapi/hostgroup.go) owns acquisition through release. [Session tests](../internal/kscapi/hostgroup_test.go) cover age rotation and expiry without replay. |
| P2 | [“If the reply containing a handle was lost, report possible outstanding resources and retire the affected session with bounded EndSession.”](ksc-transport.md#deadlines-and-recovery) An uncertain FindHosts reply previously left the session reusable. | Release known handles, retire the affected session when ownership is uncertain and attach a warning. [Regression cases](../devices_test.go) include lost or malformed replies and a subsequent operation. |

## Architecture

The implemented profile now follows the [package design](go-design.md#package-boundaries). The command builds one client for one operator. HTTP owns authentication and admission. Direct Go calls use the same domain operations, authorization checks and coverage rules. Session IDs, native error envelopes and accessor traversal stay inside the private KSC package. [Import checks](../boundary_test.go) enforce these directions, including dependencies behind build tags.

The original split let a domain operation acquire an accessor while the transport could independently replace its session. The native client now reads and releases each accessor in its original session. The public client serializes complete operations. The HTTP queue limits waiting callers, and [the service and library share the same budgets](client-contract.md#6-limits). The trade-off is one active read per client. Adding parallel readers on a shared session would require separate evidence for cancellation, renewal and shutdown.

Two [business routes](../internal/httpapi/handler.go) are reachable. Probes and lifecycle commands are separate. [Migration notes](quality-and-release.md#contract-first) describe the differences from the unpublished API draft. Future operations remain outside the running contract until there is an implementation and verification path.

## Additional verification

- [Live KSC 17](standalone-validation.md#adapter-verification) initially returned 502 for root discovery. The scripted peer had accepted incompatible authentication, parameter and result representations. Corrected the [wire format](ksc-transport.md#wire-decoding-and-errors), then exercised the binary, restart, release and shutdown.
- [Two readers](standalone-validation.md#changes-in-visibility-during-a-session) confirmed that a populated group can return an empty complete page for an authorized but restricted caller. The test distinguishes filtered rows, inaccessible roots and failure to establish a new session.
- Formatting a whole client could bypass the redaction on individual private fields. Tests for the [public client](../references_test.go), [native client](../internal/kscapi/transport_test.go) and [handler configuration](../internal/httpapi/handler_test.go) now cover the reference key, session ID, account and operator token.
- [Contract checks](../internal/httpapi/openapi_test.go) cover both routes and all advertised statuses, including an injected internal failure.
- All ten packages passed on macOS arm64 with the race detector. Separate runs passed in Linux arm64 and amd64 containers with CGO disabled. The default suite covered 87.0% of statements. Formatting, vet, lint, module verification and govulncheck passed. The [operator commands](operations.md) and [search example](device-search-http.md) also ran against the lab using the built binary.
- The [release gates](quality-and-release.md#first-community-release-decision) remain separate. In particular, remote disposal after an abandoned MFA challenge is unconfirmed and the container exercise used a mounted binary.

Standards had seven findings, including three P1 findings involving credentials, deadlines and logs. Spec had three findings, with the P1 queue deadline as the highest priority. All reported findings were addressed.
