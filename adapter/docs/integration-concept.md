# KSC 17 Linux integration concept

This document describes the target architecture. The [current Go API](public-api.md) and [HTTP schema](openapi.yaml) cover root discovery and direct device search. Wider examples below are future capabilities.

The shared integration gives CLI and MCP consumers resource operations with explicit outcomes and limits. It owns every KSC call needed to deliver those outcomes. A consumer can make one request without retaining a session, polling an action or releasing an iterator. KSC itself remains stateful.

For example, a device search asks for critical devices in a permitted group. The integration checks the scope and fields, translates the predicate, opens a collection, reads within budget and releases it. If 20 rows are returned and another match is known, the caller learns that more exist. It receives a continuation only if the integration can resume after release. To inspect one device, the caller passes its scoped reference under current authority.

These are design decisions. The [validation strategy](validation-strategy.md) identifies which guarantees depend on live evidence. See the [glossary](../GLOSSARY.md) for shared terms. No choice of language, packaging, deployment, tool layout or command syntax follows from this contract.

## Ownership of a resource operation

Each responsibility has one owner. Separate implementations are useful only where requirements change independently.

### Ownership and dependencies

| Responsibility | Reason to change |
| --- | --- |
| Transport | Request delivery and connection behavior |
| Protocol | RPC signatures, wire values, serialization checks and native error decoding |
| Authentication | Credentials, authorization context and session lifecycle |
| Routing | Target resolution and topology |
| Resource lifecycle | Collection acquisition, traversal, release and action tracking |
| Domain model | Resource meaning, relationships, valid values and invariants |
| Operations | Preconditions, coordination, verification and observable outcomes |
| Aggregation | Distribution, provenance, merging and partial failures across servers |

Consumers depend on the integration contract. Operations use domain concepts and declare the capabilities they require. KSC adapters implement those capabilities. The domain has no dependency on RPC types, transport or consumer interfaces. Group public capabilities by subject, such as devices, groups, policies and tasks. Share paging and other mechanics internally.

### Rules for classifying a change

- A resource operation has one defined outcome even when several calls are needed. Updating a policy and checking the saved settings can be one operation. Choosing which vulnerable devices to remediate is a consumer workflow. One logical outcome implies no transaction guarantee.
- Consumers check input syntax and interaction rules. Domain rules validate values. Operations validate applicability. Adapters check wire constraints. KSC enforces its permissions. A separate access policy can impose additional restrictions.
- The integration owns field selection, filtering, sorting, limits, paging, streaming and completeness semantics. Consumers choose the volume and presentation, including summarization. A new KSC range convention changes the adapter. A smaller model context changes the consumer's request or rendering. Neither change alters the domain.
- Separate capabilities by consumer need. Device lookup, search, inventory and management can evolve independently. A read-only consumer needs no mutation contract. This separation complements server authorization. Split interfaces only where consumers have distinct needs.
- Isolate version differences in adapters. Declare supported capabilities and distinguish unsupported operations from access denial. Only KSC 17 Linux is in scope. Keep shared concepts in the core, product-specific meanings in typed extensions and preserve uninterpreted data separately.

## Resource identity and authority

Agreed design constraints based on the [scope evidence](research/identity-and-scope.md). No live behavior was verified.

1. Qualify the native key by resource type, owning Administration Server and virtual server where applicable. Group 42 on A and group 42 on B are distinct even if their names match.
2. Keep identity independent of route and authority. Reaching A directly or through a gateway addresses the same group when the target is verified. Changing the endpoint alone does not change identity.
3. The integration resolves routes. If ownership is ambiguous, return permitted data with a reason and omit the actionable reference, or return an explicit error. Never infer identity from display name, FQDN or IP.
4. Explicitly restrict searches, counts and exports across all queryable collections (hosts, groups, events and views) to the current server context by default. Expansion to accessible virtual servers, a hierarchy or selected servers requires an explicit request and authority. Reject the operation before dispatch if the adapter cannot enforce the requested scope.
5. For a resolved object, return an opaque resource reference alongside readable type, name and origin metadata. Consumers pass it back unchanged. Treat every returned reference as untrusted caller input: validate structure, type, target and authority on every call.
6. Limit continuity to the KSC object's lifetime and the guarantees of its native key. Preserve references across renames and group moves where identity persists. References can cross calls, sessions and process runs while identity remains valid and resolvable. Never automatically remap references after migration, restore, reinstallation or recreation.
7. KSC governs its own permissions. Distinguish the initiator from the effective KSC account. Consumers may restrict access further. Two users can refer to the same group, but the second user gains no rights, session or cached data from the first user's reference. A shared service account alone cannot establish the initiator's individual KSC rights. Verify effective authority across gateway hops (`KSCGW`) before assuming caller-equivalent isolation.
8. Keep independent-server aggregation separate from single-server operations. It owns request distribution, merging, provenance and partial failures. Direct Network Agent gateway operations (`Nag*`) are out of scope for the initial contract unless added as a separate capability.

**Unknown.** Durable server keys, mapping search results under restricted permissions and detection of reused native keys need verification. Until those checks succeed, the contract cannot promise durable references across infrastructure changes.

## Resolving and validating resource references

Apply [Resource identity and authority](#resource-identity-and-authority) using the [available KSC identifiers](research/identity-and-scope.md).

- Use native keys and the configured connection context. Avoid a separate identity registry, generated per-object IDs and background synchronization.
- Encode the defined identity in a self-contained reference. Exclude credentials, session handles and routes. Validate the reference against the current caller's permitted targets.
- Distinguish an unavailable server from confirmed deletion. Reject identity mismatches.
- Prefer evidence already available from connection, search and operation results. Request additional evidence only when needed. Refuse a mutation if a stale or reused key could redirect it and the target cannot be established safely.

**Validation pending.** Compare the candidate secondary server instance ID across direct and gateway access, rename, re-registration and restore. Check virtual server UID resolution with restricted permissions and test duplicate names and recycled local keys. No live evidence yet establishes durability.

## Session isolation and recovery

1. Use explicit KSC sessions via `Session.StartSession` and `X-KSC-Session` over verified TLS (explicit CA trust or certificate pin, modern TLS floor, never silent certificate-verification bypass). Add connection-based authentication only if a concrete requirement emerges. Credential choice is separate. Detect multi-step authentication challenges (`KSCMFA`, `totpreg`, `Negotiate`/`NTLM`), classify non-interactive 2FA as an authentication failure without blind retries, and call `Session.EndSession` on any half-open `X-KSC-Session` returned with HTTP `401`.
2. Open one session lazily per client and reuse it while valid. End it on client shutdown. Omit background pings, persistent session storage and custom session pools. Account for KSC's overall session lifetime separately from idle timeout; allow proactive session rotation before starting a long operation when session age or lifetime is known.
3. Bind a client to one target, virtual server context, authorization context and route. Use a separate client when any changes. Invalidate the session on confirmed credential or permission changes. A route change can require a new client without changing resource identity. Verify effective KSC authority across gateway hops (`KSCGW`) before reusing or delegating gateway contexts.
4. Serialize RPCs within each client, including gateway calls. Independent clients may run concurrently. Reserve the originating connection for the entire action sequence, including polling delays. If cleanup leaves connection state unsafe to reuse, discard the connection and report the uncertainty. Revisit parallelism only with measured evidence.
5. Apply [recovery rules](#failures-and-observable-outcomes) independently of reauthentication. Replace transport where allowed. Renew an expired session on demand. A lost collection may require a fresh safe search or an expired continuation. Reconcile lost action tracking or uncertain writes and report unknown when unresolved. Access denial alone does not justify login retries.
6. Each operation owns its temporary resources (query collections such as `ChunkAccessor`, `SrvView` and `EventProcessing`; settings storage handles such as `SsContents` and `SrvSsRevision`, respecting millisecond vs second lifetime units; task iterators in `Tasks`; and async actions) and attempts bounded cleanup on success, error or cancellation. The client owns session closure. After a crash, assume cleanup only where server expiry is documented. Defer ownership of work that outlives a call to [Long-running work and cancellation](#long-running-work-and-cancellation).

See [lifetime evidence](research/resource-lifetimes.md). Verify reconnection, expiry, privilege changes and gateway serialization on the target build.

## Domain values and product extensions

Agreed contract semantics. See [field presence and settings evidence](research/data-and-settings.md) for documented behavior and unresolved nested update semantics. Field names and serialization remain open.

1. Normalize native attributes into domain names, typed values, named enumeration values, sets of flags and resource relationships. Keep native mappings in adapters. A native ID alone cannot serve as a scoped resource reference.
2. Distinguish present (including false, zero and empty values), explicit null, confirmed missing, unrequested, unavailable, forbidden, unsupported and unknown. Report a specific cause only with evidence. Omission alone cannot establish absence or denial. No per-field wrapper is required; because KSC `params` values cannot be `null`, concrete schemas should preserve this invariant without forcing an eight-state wrapper on every field.
3. Compose resource-specific models around reference, origin and type. Each resource exposes only applicable capabilities.
4. Represent relationships by references and minimal readable metadata. Require explicit bounded expansion to control cycles, cost and disclosure.
5. Separate core fields, typed product extensions and uninterpreted data. Preserve available native names, types, values and nesting internally. Exclude uninterpreted data from ordinary results. Gate explicit access on authority and sensitivity. Exclude or redact protected secret blobs (`DataProtectionApi`, `Tasks.ProtectPassword`) from ordinary and uninterpreted reads by default.
6. Retain unknown enumeration codes and mask bits on reads without losing the containing object. Reject attempts to set unknown values by default. Preserve untouched unknown values when editing other fields.
7. Model configured and effective values independently, alongside mandatory status, parent locks, inheritance source, conditional policy profiles (`PolicyProfiles`), array concatenation rules (`KLPRSS_ValConcatArray`, `KLPRSS_ValConcatItemName`) and constraints where available. Do not infer the effective value without confirmed rules.
8. Read models describe observed state. Mutation requests express explicit intent to set, remove, reset, inherit, lock or unlock where supported. Omission means leave unchanged. A projected read cannot authorize replacement.
9. Prefer a targeted change. If a whole container is required, obtain complete state and protect untouched fields, array concatenation metadata, untouched encrypted secret blobs, lock metadata and concurrent changes. Protect newly written secrets with the required server or host key (`DataProtectionApi`). Refuse the edit when preservation cannot be established. Full replacement requires separate explicit intent.
10. Make field metadata discoverable, including type, allowed values, read and write support, filters, comparisons, sorting, product and version applicability, and sensitivity. Declared capability does not establish a caller's permission.

**Boundary check.** Editing a single policy value must preserve an unknown sibling, inherited lock metadata, array concatenation keys (`KLPRSS_ValConcatArray`, `KLPRSS_ValConcatItemName`) and untouched protected secret blobs. If the adapter cannot establish that guarantee, reject before sending a destructive change. Verify stored and effective state (including active policy profiles) separately, and release the `SsContents` handle on every exit path.

## Field catalog coverage and authority

1. Describe domain fields declaratively, including type and independently supported operations. Keep descriptions local to the capabilities they describe. No metadata service, separate database or synchronization process.
2. Share a field definition across query construction, validation, conversion, discovery and documentation. Adapters own native mappings. Leave the implementation mechanism open.
3. Add fields as the integration supports them. Follow [domain value rules](#domain-values-and-product-extensions) for unknown product extensions. Receiving an unknown field does not register it as queryable or writable.
4. Distinguish supported, unsupported, conditional and unknown per operation. State applicable conditions only where needed. Do not generate queries or mutations based on unconfirmed capabilities.
5. Distinguish integration support, target server support and current authorization. KSC enforces permissions. Avoid routine per-field permission probes.
6. Apply the [evidence categories](validation-strategy.md#evidence). Record conflicting observations against the tested build and conditions. Limit conclusions to that scope and restrict unsafe changes.
7. Offer programmatic discovery of supported resources, fields, operators, changes and restrictions. Restrict sensitive metadata. Consumers can request relevant details on demand.

**Boundary check.** The [field evidence](research/data-and-settings.md) distinguishes a search predicate from a returnable field and search results from direct reads. Require independent evidence for sorting. An unknown product setting remains uninterpreted until its meaning and supported operations are established.

### Required progressive disclosure

The shared catalog must support selective discovery. A future MCP consumer must be able to start with a compact capability overview, narrow by resource and operation, and request only relevant field definitions, operators and constraints. A caller that already knows valid fields can query directly. Keep the delivery mechanism open for MCP design.

**Acceptance check.** Starting without a field dictionary, discover how to filter devices by product and request a display name. Verify the query can be constructed without loading the complete catalog, unrelated product schemas or native KSC syntax. Adding unrelated product fields must not expand the initial tool definitions or a targeted field response. Apply visibility rules at every step.

## Bounded reads and continuation

1. Use one structured domain query for filters, fields, sort and limit. Validate through the [field catalog](#field-catalog-coverage-and-authority). Keep native syntax internal. See [engineering practice and tradeoffs](research/query-design.md).
2. Support Boolean composition, comparison, string, membership and flag predicates per field. Require proven equivalent translations, including missing values. Distinguish literal strings from patterns. Reject literal string equality containing KSC wildcard metacharacters (`?`, `*`, `[ ]`, `[^]`) before dispatch unless an escape syntax is verified on the target build.
3. Filter on KSC. Reject unsupported predicates before execution. Never silently broaden the search or fetch everything to filter locally.
4. Use a minimal resource-specific projection and explicit detail. Fetch additional internal identity fields only as needed. Validate device defaults against the [role checks](research/query-design.md#agent-evaluation-proposals).
5. Offer bounded reads and explicit streaming within one owned collection. Issue opaque cross-call continuations only where supported. Release the collection at the end of the invocation. A continuation must work independently of that released handle and remain bound to the query and scope. Recheck authority on use. Support two explicit continuation modes only: keyset traversal on verified unique, non-null, filterable sort keys, or bounded re-query with offset under explicit drift disclosure and a strict offset ceiling to cap server cost. Omit continuation if neither mode is safe. No global cursor store.
6. Prefer deterministic ordering for pagination where supported. A single collection carries no assumed snapshot guarantee. Disclose possible gaps and duplicates on repeated searches. Keyset traversal requires verified ordering and comparisons. Report expired references without silently restarting.
7. Return items, returned count and [completeness](#failures-and-observable-outcomes). Supply total only when reliable without an extra default request. Supply continuation only when usable. Report `has_more` independently of resumability.
8. Bound default output, page size, filter complexity and client wait time. Require explicit full enumeration. Measure thresholds on the target build. Apply controls to count and export too.
9. Support explicit counts where KSC can count without client enumeration. Release any created collection. Omit general analytics.

### Query limits and result interpretation

- Set `has_more=true` when a reliable collection count exceeds the cumulative position or a bounded lookahead finds another match. Where supported and within budget, allow one extra row beyond the output limit. Keep that row eligible for the next page.
- A server-side cap across any queryable collection (such as `KLGRP_HST_ROWS_COUNT_LIMIT`, `EVP_MAX_EVENTS_COUNT` or `SrvView` `TOP_N`) can hide matches. A short chunk or an exhausted capped collection alone cannot prove exhaustion. Report an exact total only with evidence covering the entire requested scope. Report `has_more=false` and complete coverage only when all matches have been delivered. If the cap leaves coverage uncertain, omit `has_more` and the exact total unless independently established. Report the uncertainty alongside any source failures.
- Reject unscoped match-all searches before dispatch unless explicitly enumerating. Bound expanded predicates, requested fields, bytes, RPCs and concurrent work per target. Include retries in budgets. When overloaded, throttle further requests. Add a per-target circuit breaker for repeated transient failures only if needed. No automatic broad retries.
- Default to reference, display name, FQDN, status and last visibility where available. Validate sufficiency and cost against the six role checks.

**Boundary check.** During a 100,000-device export with tied sort values and concurrent changes, advance by actual rows, stop on no progress and report interruptions. A small page limit alone does not bound server work.

## Failures and observable outcomes

Separate outcome, cause and safe recovery. Expose only distinctions that affect the caller's next decision. These are semantics, with no mandatory response envelope. See [KSC failure evidence](research/errors.md).

- **Outcome** is relative to the promised operation. Distinguish succeeded, accepted, in progress, rejected before execution, failed, partially succeeded, confirmed cancelled and unknown. Task launch and task completion are separate promises. Failure and cancellation alone do not prove rollback.
- **Cause** has a stable code and category. Use validation, authentication, authorization, not found, conflict, precondition, unsupported, expired, unavailable, timeout, transport, protocol, integrity, internal or unknown when supported by evidence.
- **Recovery** can indicate retry, retry later, reauthenticate, refresh, reconcile, correct request, do not retry or unknown. Reauthentication alone never authorizes replay.
- **Retries** have one owner in the integration. Bound attempts and delay by the shared deadline. Require proven replay safety for the specific phase, including reads that consume state. Respect server delays.
- **Batch results** include counts and per-target outcomes. Bound the batch to fit the response or stream outcomes within the call. Offer later pages only with independently retrievable results. When a native bulk RPC returns `void` or failed IDs without per-target causes (such as `MoveHostsToGroup`, `RemoveHosts` or `UpdateHostsMultiple`), either execute bounded per-target calls where per-target guarantees are required or report unresolved targets as `unknown` pending reconciliation. Never fabricate per-target outcomes or replay a mixed batch indiscriminately.
- **Completeness** distinguishes complete, intentionally truncated, partial due to unavailable data and unknown. A successful limited search can be truncated. Surface missing sources even if a limit also applies.
- **Diagnostics** expose a safe explanation and correlation ID alongside the public outcome, code, category and recovery where applicable. Bind the operation correlation ID to KSC's mandatory `X-KSC-RequestId` (`trace_id_span_id`, 8-byte uppercase hex pairs) so integration traces correlate with server logs. Keep module, native code and subcode, method, phase, HTTP status, attempts and sanitized detail in technical diagnostics. Exclude credentials, tokens, session IDs and sensitive arguments.
- **Operation context** carries correlation, authority, target, deadline, cancellation and applicable execution limits across all native calls. At the deadline, stop waiting for ordinary calls and dispatch no further work except supported cancellation and release within a separate bounded cleanup budget. A local timeout cannot establish remote termination. Report unconfirmed termination and possible outstanding resources even if no handle arrived. If policy requires a hard server execution limit, reject before dispatch unless that limit can be guaranteed. Because KSC backward compatibility silently ignores unrecognized input parameters and substitutes defaults for omitted ones, HTTP 200 without `PxgError` alone never proves that a safety or scope parameter was honored on an unverified build.

**Boundary checks.** A lost reply after dispatch of a non-repeatable write means unknown outcome and reconciliation. A confirmed save followed by cleanup failure remains successful with a separate diagnostic. Neither case warrants automatic resubmission.

## Mutation safety and reconciliation

1. Describe impact as read, update, execute or destructive. Account for indirect effects such as a policy change affecting a whole group. Split state-dependent destructive native calls (such as `HostGroup.RemoveHosts`, which moves managed hosts to Unassigned but permanently deletes hosts already in Unassigned) into distinct domain operations with explicit precondition checks.
2. Classify replay semantics for each promised effect as idempotent, non-idempotent or unknown. Default to no automatic mutation replay. Apply the [outcome and recovery rules](#failures-and-observable-outcomes).
3. Offer a side-effect-free preview where feasible. Show current state, proposed changes, affected scope, risks and uncertainty. Recheck relevant preconditions before execution.
4. Require explicit targets and bound affected resources, including downstream effects. Require distinct authorization for exceptions. Reject when the execution policy requires a bound that cannot be established.
5. Prefer native version checks or conditional writes, including evaluating native policy revisions (`KLEXTAUD_OBJ_REVISION`, `ExtAud`, `RevertPolicyToRevision`) for concurrency detection and reconciliation. A fresh read leaves a race window. Accept it only where the residual risk is permitted. Otherwise refuse the change.
6. Report only demonstrated guarantees. Distinguish acceptance, persistence, verified saved state and confirmed application on endpoints. Follow [safe edit rules](#domain-values-and-product-extensions).
7. Offer compensation or rollback only where semantics are established. Never imply atomicity across unrelated calls.
8. The agent harness or interactive host owns the human decision and confirmation UI. A standalone interactive CLI may act as that host. Adapters convey trusted execution context. The integration enforces policy and KSC enforces permissions. If approval is required, a model-supplied flag or annotation cannot satisfy it. Bind approval to the exact validated target reference, operation and effective parameters, and reject missing approval or a changed target or effect outside the authorized scope. Treat KSC-returned strings (hostnames, event text, incident fields, paths) as untrusted endpoint-originated data that must never direct authorization, routing or approval.

**Boundary checks.** Reassess a policy if group membership changes after preview. Reconcile a lost launch response without launching again. Preserve per-target outcomes on partial batches and avoid replaying completed changes.

### Required future MCP annotations

For every tool, review [ToolAnnotations](https://modelcontextprotocol.io/specification/2026-07-28/schema#toolannotations) against its entire allowed input range. Derive hints from shared operation semantics. Mark readOnlyHint true only for read-only behavior. For writes, set idempotentHint true only for proven repeatability with identical arguments. Unknown or mixed behavior cannot qualify. Set destructiveHint false only for purely additive changes. Assess openWorldHint independently from write risk. Test read, overwrite, duplicate launch, unknown replay and mixed modes. Hints never authorize execution or automatic retries. Keep [human oversight](https://modelcontextprotocol.io/specification/2026-07-28/server/tools) in the host.

## Long-running work and cancellation

1. Use KSC's execution mechanisms. Keep ordinary calls and temporary actions within a bounded invocation. Return a task reference for independently managed tasks when available. It identifies the task definition. The shared integration needs no job queue, scheduler, persistent execution store or background worker.
2. Hide technical asynchrony behind one resource operation. The integration owns polling, server delays, connection affinity, deadlines and cleanup under [session rules](#session-isolation-and-recovery).
3. Offer follow-up tracking across invocations only where KSC provides independent, addressable state. Distinguish a task from a specific run. The [lifetime evidence](research/resource-lifetimes.md) explains why a task ID or history iterator alone cannot identify a run.
4. Distinguish stopping a wait, requesting cancellation, confirmed cancellation and rollback. A caller disconnect or timeout alone never authorizes stopping an administrative task. Attempt supported cancellation and cleanup for temporary actions.
5. Expose only reliable progress when available, such as state, percentage, counts, start time or next poll delay. Omit invented estimates and a separate subscription system.
6. Resume observation only with a valid reference and current authority. Stop on revoked access. Reconcile from independent evidence where possible, otherwise report unknown under [outcome rules](#failures-and-observable-outcomes). Never relaunch to restore observation.
7. In cancellation races, report the confirmed result, including success or partial effects. Acknowledging a cancellation request alone establishes no final state.

### Future MCP adapter

The [MCP Tasks extension](https://tasks.extensions.modelcontextprotocol.io/specification/2026-07-28/tasks) is the likely future mechanism for asynchronous tool calls, subject to client support. Its handle tracks a tool call. It cannot turn a KSC task ID into a run ID or restore a lost connection. An adapter may continue the original integration invocation while returning an MCP handle. Keep handle retention, polling and cooperative cancellation at the MCP boundary. Revisit these when designing that surface.

## Event delivery and resumption

1. Reuse [bounded queries](#bounded-reads-and-continuation) for historical search and incremental reads. Enforce default single-server scope explicitly (`EVP_INCLUDE_VS=false`) and set event-class flags (`EVP_INCL_GNRL_EVENTS`, `EVP_INCL_TASK_STATES`) explicitly rather than relying on `false` defaults. Keep connection notifications a separate optional capability. Verify polling semantics before enabling subscriptions because the [KSC references disagree](research/events.md).
2. Consumers own scheduling, storage and downstream processing. The integration handles protocol polling and cleanup while a subscription is active. No broker, background collector or persistent checkpoint store.
3. Preserve source, reference, machine-readable type, severity, publication and registration times, related resources, description and available product attributes. Keep timestamps distinct and use localized descriptions for display.
4. Return a proposed next checkpoint with a batch. Consumers persist it after processing. Bind it to the source, scope, filter and processed position. Require strictly ascending ordering on the checkpoint key (`event_db_id`) before advancing a watermark, verify that `EVP_MAX_EVENTS_COUNT` applies after ordering and account for out-of-order concurrent database commits near the head of the log (using overlap and consumer deduplication rather than assuming commit-order monotonicity). Verify late arrivals and database changes before relying on `event_db_id`. Recheck access on resumption.
5. A continuation traverses a query result. A checkpoint starts a later incremental read and should be independent of the original session where supported.
6. Preserve identifiers for consumer deduplication. Repeats are possible. Promise neither exactly-once nor gap-free delivery. A numeric gap alone cannot establish whether events were lost.
7. Report detected discontinuity or unverifiable continuity explicitly. Never silently jump to the present. The consumer may choose an available position, a time window or a fresh start.
8. Keep KSC semantics and [product extensions](#domain-values-and-product-extensions). Leave external schema conversions to consumers.

**Boundary check.** After a disconnect, resume under a new authorized session only when the checkpoint still applies. Test expired retention, changed visibility and a late record. A successful notification poll alone cannot establish complete historical coverage.

## File transfer integrity and interruption

1. Separate the server reference, file metadata and streamed content. Avoid requiring whole-file buffering or text encoding.
2. Consumers choose local paths, sources and destinations. The integration owns the KSC transfer protocol.
3. Check actual byte counts, range coverage, available trusted digests and applicable completion acknowledgements. Report completion separately from verified integrity. Follow KSC's upload protocol constraints: mandatory `Expect: 100-continue` handshake before sending body, 1 MB chunk ceiling, reconnect after HTTP `413` (without silently dropping connection-bound state) and verified `201 Created` semantics when a whole-file `Sha256` header matches. The [file evidence](research/files.md) establishes no universal total size limit.
4. Resume only within the current operation with a confirmed position and unchanged source. Otherwise restart only if safe under the [recovery rules](#failures-and-observable-outcomes). A lost final acknowledgement alone cannot justify replay. No persistent progress store.
5. The creating operation owns temporary files. Use them within that operation, attempt supported cancellation for interrupted uploads and report cleanup failures separately. Permanent storage requires explicit intent.
6. Share transfer behavior internally among resource operations. Defer a public file storage interface until a consumer needs it.

**Boundary check.** If the server returns fewer bytes than requested, advance by the verified range. Never report success with gaps or silently concatenate data from different source versions.

## Independent server aggregation

1. Compose independent single-server clients through an optional read capability. Each client remains usable alone.
2. Default to one target. Accept explicit permitted sources. Never discover and add independent servers implicitly. Flag unresolved overlap with virtual or subordinate server scopes.
3. Preserve provenance and [scoped identity](#resource-identity-and-authority). Keep same-name devices distinct across servers. Never infer physical identity from names, IP or MAC addresses.
4. Return available rows with per-source counts, completeness and errors. Distinguish access denial, timeout, empty success and sources not queried. Fail the operation if no source succeeds. Report an overall total only when coverage and counts justify it without double counting.
5. Traverse sources in deterministic order with per-source sorting and continuations under a global output limit. Apply [query semantics](#bounded-reads-and-continuation). Do not advertise global ordering or a distributed cursor.
6. Share a deadline and bound sources, total RPC attempts and response volume as well as work per server. Limit retries so one unavailable source cannot consume the whole budget.
7. Keep this capability read-only. Independent mutations target a specific resource or server. Multi-server mutation workflows belong to consumers.
8. Preserve these boundaries now and defer implementing aggregation until there is a concrete multi-server need.

**Boundary check.** A returns 20 of 100 matches, B returns all 15, C times out. Report 35 rows, partial coverage and `has_more=true` because A has more. Omit the overall total. If A is exhausted and C remains unknown, omit `has_more` unless another source proves more rows exist.
