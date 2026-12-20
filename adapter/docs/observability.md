# Diagnosing one REST request across KSC

19 December 2026 · Required first-release behavior · [Operator profile](operations.md)

An operator should be able to determine whether a slow or incomplete result came from admission, authentication, KSC execution, decoding or cleanup. Keep structured logs and local request tracing available on a clean install. Telemetry failure must never alter authorization, retry or cleanup decisions.

## Correlation and ownership

Generate a request ID for every HTTP request including rejections. Return X-Request-ID and use the same value in problem bodies. Generate a local trace for each operation and a child span per native attempt, including cleanup. Direct Go calls start at the operation and expose a correlation ID on typed failures and warnings. Only the service configures log output. Do not trust external request IDs, trace parents or baggage in the single-operator profile.

The command configures slog once per host. Represent local spans as correlated timing records. No telemetry SDK is needed for this profile. Pass observability dependencies explicitly. Avoid global provider changes in the library. HTTP records transport status, the root records outcome and coverage, and the native package records phase and RPC evidence. Each layer measures its own work once. Use context for propagation.

Keep the full trace ID in local telemetry. For KSC, format the low eight bytes of the trace ID and the eight-byte attempt span ID as uppercase hex separated by an underscore. Send X-KSC-RequestId on every native request. Use the pair only for correlation. Preserve correlation when detaching cleanup from cancellation. Verify this mapping against actual KSC logs before claiming end-to-end trace support.

## Standalone defaults

- Emit one JSON completion record to stderr per business request, plus security denials, lifecycle events and cleanup failures. Include UTC time, level, request ID, trace ID, operation ID, HTTP status, outcome, coverage, returned count, elapsed time, queue time, RPC count, sanitized error code and cleanup state when applicable. `serve --debug` adds allowlisted native method, request ID, duration, module, code and subcode. For FindHosts, `accessor_acquired` records only whether an accessor was returned. Match the corresponding release by request ID. No payload dumps even in debug.
- `queue_ms` adds time spent waiting for HTTP admission and a busy client session. Immediate admission and rejection at capacity contribute zero. A waiter that times out or wakes during shutdown releases its queue slot before writing the problem response. That write contributes only to `duration_ms`. See the [burst test](standalone-validation.md#admission-under-load).
- Use the existing JSON records to calculate counts, durations and error rates offline. Do not start a scrape listener, register a metrics route or send traces over the network. A debug trace links each native attempt to its parent operation by ID and records phase, duration and outcome.
- Use operation IDs or route templates. Exclude tokens, credentials, cookies, session IDs, references, filters, bodies, hostnames, raw URLs, native messages and endpoint-originated strings. Apply the same allowlist to error paths and the HTTP server logger.

## Optional telemetry


- Prometheus-compatible `/metrics` for request outcomes, queue and RPC durations, session lifecycle and cleanup. First check whether the platform already owns a registry and scrape endpoint. Require bounded labels and no KSC calls during collection.
- OpenTelemetry and OTLP export for distributed tracing. First establish platform ownership of providers, context trust, sampling and redaction. Require bounded queues, collector outage tests and a finite shutdown budget.

Neither adds a dependency, configuration key or release criterion to standalone.

## Acceptance

1. Run a bounded search. Follow its response ID to the completion log, trace, individual RPCs and release. Verify queue time is distinguishable from KSC latency. A request denied before dispatch has no native spans. A scope denial after resolution includes only the prerequisite calls.
2. Simulate a later chunk failure and failed release. Assert HTTP 200 with partial coverage, a failed read span and an independent cleanup warning. Never label every 200 as success.
3. Abort MFA and reproduce the [unconfirmed close](standalone-validation.md#transport-and-concurrency). The session cleanup result remains unknown. No provisional ID is recorded.
4. Insert unique canary strings into secrets, input filters, references and upstream errors. Assert absence from completion records, debug spans and HTTP server errors.
5. Run with no telemetry infrastructure. Verify no outbound telemetry traffic, no metrics endpoint and bounded shutdown.
