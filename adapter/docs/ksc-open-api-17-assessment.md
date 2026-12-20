# KSC Open API 17 technical assessment

17 December 2026 · Documentation review · Target environment: Kaspersky Security Center 17 Linux

**KSC Open API 17 looks suitable for a CLI or a Model Context Protocol (MCP) server.** A caller can request a bounded result in one invocation if the integration owns the KSC session, reads the result and releases server resources. Continuing a large query across invocations or tracking long-running work requires additional guarantees.

This assessment covers protocol feasibility. It leaves product workflows, implementation technology and deployment architecture open. The evidence comes from the KSC 17 API reference. No live Linux server or distributed client package was tested.

> This initial assessment records feasibility and alternatives. The [integration concept](integration-concept.md) contains the agreed decisions. In particular, [action polling](research/resource-lifetimes.md) requires the originating connection even when authentication uses an explicit session.

## Where KSC keeps state

### Authentication

The [protocol reference](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) describes remote method calls over HTTPS on port 13299. Each connection allows one outstanding request. KSC supports two authentication modes that cannot be mixed on a single connection.

| Mode | What the client must preserve |
| --- | --- |
| Connection authentication | Call `login` first and keep the authenticated TCP connection open. |
| Explicit session | Call `Session.StartSession` and send the returned ID in `X-KSC-Session` on subsequent requests. Calls can use different connections. Gateway calls must not overlap. |

The default idle timeout is 15 minutes. A session can also reach its overall lifetime limit. The client can use `Session.Ping` to keep an idle session active and must call `Session.EndSession` when finished. See [Session](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00622.html).

**Implication.** An explicit session lets the integration replace a TCP connection without changing the authentication context. Starting a new session after expiry is a different operation. Any resources tied to the old session may already be gone.

### Query results

[HostGroup](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560.html) exposes both direct reads and searches. For example, `GetHostInfo` returns the requested attributes directly. A search for hosts involves several calls even when the caller only wants ten rows.

1. [FindHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a04beb606f905303019a2ec3222d77698.html) returns the match count and an accessor ID for an ordered collection on the server.
2. [ChunkAccessor.GetItemsChunk](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00537.html) reads a range by start position and count. The client can read more ranges using the same ID.
3. `ChunkAccessor.Release` frees the collection. Closing the session also destroys it. The configured lifetime runs from the last access and cannot exceed 7,200 seconds.

[SrvView](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00634.html) uses a separate iterator interface. It pairs `ResetIterator` with `GetRecordRange` and `ReleaseIterator`. Its range arguments are start and end, while the host accessor takes start and count. The precise range boundaries need verification before sharing pagination logic.

**Implication.** Reading ten rows limits the response size. It does not establish that KSC only processed ten matches. Kaspersky [recommends](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00001.html) selective filters, few requested columns and sorting only when needed. Extra columns can introduce database joins.

### Asynchronous actions

For operations using [AsyncActionStateChecker](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00530.html), the client receives an action ID and must poll until completion or cancel the action. The status includes separate completion and success indicators, state data and a suggested delay before the next check. KSC warns that accumulated finalized actions can cause the server to close the connection. The reference gives no numeric threshold.

**Implication.** A caller timeout leaves the remote outcome unresolved. Returning an action ID alone leaves responsibility for polling and cleanup unclear. The lifetime of an action across reconnection, session expiry or client restart needs separate testing.

## What a wrapper could hide

The following are design recommendations. They do not establish an implementation contract.

| Concern | Suggested behavior |
| --- | --- |
| Session ownership | Prefer explicit sessions. A short-lived client can open and close one per invocation. A persistent client can reuse sessions within the same server, virtual server and authorization context. Keep credentials and session IDs private. |
| Resource ownership | Acquire, read and release each collection within one invocation by default. Attempt cleanup on success, failure and cancellation. Record cleanup failures separately from the original outcome. |
| Query construction | Validate field names, operators and values against the relevant [attribute and filter references](https://support.kaspersky.com/help/KSC/17/KSCAPI/pages.html). Escape values according to the filter grammar. Request only the fields needed. |
| Values and results | Decode KSC type tags, preserve 64-bit integer precision and distinguish dates from UTC timestamps. Combine the method return value and named output parameters into an operation-specific result. |
| Errors | Check HTTP status, KSC error headers and the response body. HTTP 200 can carry `PxgError`. Preserve the source error code and module for diagnosis. |
| Retries | Retry only operations known to be safe to repeat. If a change may have reached KSC and its response was lost, report an unknown outcome and reconcile before resubmitting. |
| Long-running work | Keep responsibility for polling or cancellation explicit. Distinguish cancellation of the local request from confirmed cancellation of the remote action. |

The [wire format](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) explains why method signatures alone are insufficient. A `params` container can hold nested structures, mixed arrays and tagged values. The meaning of each field depends on the operation. The [official client package](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00472.html) is a possible reference for checking serialization and sample calls.

## How far a stateless interface can go

Here, *stateless* means a caller can complete a request without retaining a KSC session ID, an accessor or an iterator from a previous call. The integration may still hold state internally.

For a bounded search, the caller could supply a filter, fields and a limit. If KSC reports 243 matches and the limit is 10, the integration could return ten items, `total = 243` and `truncated = true`, then release the collection. This illustrative response makes no promise that a later call can resume the same search.

For larger results, the choice depends on the consistency the caller needs.

| Approach | Consequence |
| --- | --- |
| Stream chunks within one invocation | One collection remains open until the stream ends or the caller disconnects. |
| Repeat the search with an offset | Each invocation is independent. Repeated searches cost server work and concurrent changes can cause gaps or duplicates. |
| Resume after a stable sort key | Requires a unique ordering and compatible filter comparisons. Support needs verification for each collection. |
| Retain the collection behind an opaque continuation token | Preserves access to the same collection while it remains valid. The integration must enforce ownership, expiry and cleanup. Snapshot consistency remains unverified. |

Bounded reads are the simplest starting point. Cross-call pagination and detached actions remain open design questions.

## Evidence still needed from KSC 17 Linux

| Question | What to observe on a test server |
| --- | --- |
| Which methods are available? | Record the exact build, permissions and results for representative direct reads, searches, iterators and asynchronous calls. Distinguish access denial from an unavailable method. |
| What survives a reconnect? | Read the same accessor over a second connection using the original session. Compare with explicit session closure and idle expiry. |
| What can run concurrently? | Compare independent reads on separate connections within one session. Check gateway serialization separately. |
| Are page boundaries reliable? | Compare adjacent ranges against a known collection, including tied sort values and changes between reads. |
| What happens when work is interrupted? | Observe cleanup after stopping a read. For a cancellable test action, record final status after cancellation and loss of connectivity. |
| Can failures be classified reliably? | Compare HTTP status, headers and response bodies for invalid filters, insufficient rights and expired sessions. Check tagged values against official client samples. |

The main uncertainty is whether callers can reliably resume work after an interruption. The documented protocol already supports a narrower, useful boundary in which one invocation owns the entire lifetime of a query.
