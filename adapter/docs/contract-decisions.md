# Write contract decisions

26 December 2026 · Resolves the open questions of the [full read and write contract](full-contract.md#9-decisions) · Documentation research, nothing verified live

The owner delegated these decisions. Each one weighs current API practice against what KSC 17 actually offers and against the agreed [integration concept](integration-concept.md): no job queue, no persistent execution store, no background worker, and human approval left to the consumer.

## Sources

| Source | State in December 2026 | Used for |
| --- | --- | --- |
| [RFC 9110](https://www.rfc-editor.org/rfc/rfc9110.html) HTTP Semantics, sections 8.8.3 (`ETag`), 13.1.1 (`If-Match`), 15.5.13 (`412`) | Internet Standard | Concurrency checks |
| [RFC 6585](https://www.rfc-editor.org/rfc/rfc6585.html) section 3 (`428 Precondition Required`) | Proposed Standard | Making preconditions mandatory |
| [RFC 7240](https://www.rfc-editor.org/rfc/rfc7240.html) `Prefer: wait`, `respond-async` | Proposed Standard | Caller-chosen wait time |
| [RFC 6901](https://www.rfc-editor.org/rfc/rfc6901.html) JSON Pointer, [RFC 7396](https://www.rfc-editor.org/rfc/rfc7396.html) JSON Merge Patch | Proposed Standards | Settings paths, simple field changes |
| [Idempotency-Key draft 09](https://datatracker.ietf.org/doc/html/draft-ietf-httpapi-idempotency-key-header) | Internet-Draft, November 2026, not an RFC | Replay protection, rejected below |
| [AIP-151](https://google.aip.dev/151) long-running operations, [AIP-154](https://google.aip.dev/154) freshness validation, [AIP-163](https://google.aip.dev/163) change validation, [AIP-136](https://google.aip.dev/136) custom methods | Google API Improvement Proposals | Operations, etags, preview, actions |
| [Azure REST API guidelines](https://github.com/microsoft/api-guidelines/blob/vNext/azure/Guidelines.md) | vNext | Status monitors, `Retry-After`, conditional requests |
| [Zalando RESTful API guidelines](https://opensource.zalando.com/restful-api-guidelines/) | Current | Verb-free URLs, counterpoint on actions |
| [MCP Tasks extension 2026-07-28](https://tasks.extensions.modelcontextprotocol.io/specification/2026-07-28/tasks) | MCP extension | Future MCP layer over long work |
| [KSC 17 lifetimes research](research/resource-lifetimes.md) | Project research, 17 December 2026 | What KSC can track between calls |

The common thread in all of them: a long operation is modelled as a resource that the server keeps, and a concurrent edit is caught by a server-issued tag. Both patterns assume the server owns durable state. In this project that server is KSC, not the adapter.

## D1. Approval

Resolved on 25 December 2026. The consumer decides whether to ask a person. The adapter supplies descriptors, optional preview, concurrency checks, honest outcomes and operator switches.

## D2. Concurrency checks

**Question.** How does a caller avoid silently overwriting someone else's change, especially where KSC has no revision number?

**Options.** (a) Body field `expected_revision` with `409`. (b) Standard HTTP `ETag` and `If-Match` with `412`. (c) Always require a check.

**Decision.** (b), optional by default.

- Every readable object that can change returns an `ETag` header and an `etag` field. The value is a native revision where KSC has one (policy `KLEXTAUD_OBJ_REVISION`, task revisions) and otherwise a strong hash of the fields that writes on that object can touch. The descriptor records which one as `precondition: native_revision | fingerprint | none`.
- A write may send `If-Match`. A mismatch returns `412 Precondition Failed` before any KSC call. A fingerprint is rechecked immediately before dispatch and the remaining race is disclosed as `race: possible` in the outcome.
- Without `If-Match` the write applies to current state, as AIP-154 recommends and as KSC itself behaves.
- The operator can make the check mandatory per impact class, for example for every `destructive` operation. A missing header then returns `428 Precondition Required`.
- Bulk writes take a per-target `etag` in the body, because one header cannot cover many objects.

**Why.** RFC 9110 already defines this exact mechanism, so every HTTP client, proxy and code generator understands it. `409` stays reserved for state conflicts that are not about freshness, such as a group that is no longer empty. Making the check optional keeps simple scripts simple, and the operator switch covers labs that want strictness.

## D3. Long-running work

**Question.** What happens when KSC work outlasts one HTTP request?

**Facts that decide it.** KSC async actions (`AsyncActionStateChecker`) can only be polled from the connection that started them, the final poll consumes the result, and unfinished actions that pile up can close the connection. Whether the work continues after the session closes is [unknown](research/resource-lifetimes.md). Common proxies and load balancers close idle requests after about 60 seconds. AIP-151, Azure status monitors and MCP Tasks all hand out an operation handle, which requires someone to keep that handle alive.

**Options.** (a) Hold the request longer. (b) Return `202` and let the caller check the resulting resource. (c) Keep an in-process table of running actions.

**Decision.** (a) for short actions, (b) only where KSC itself holds addressable state, and never (c). In detail:

1. **Bounded calls** return a final outcome. Default deadline 30 seconds.
2. **Async actions** are polled inside the request. Each descriptor declares a typical and a maximum duration. The caller can ask for a shorter or longer wait with `Prefer: wait=<seconds>` (RFC 7240), capped by the descriptor maximum and an operator ceiling that defaults to 120 seconds. When the deadline passes, the adapter attempts the native cancel where one exists and reports `confirmed_cancelled` or `unknown`, together with the resource to read for reconciliation. It never leaves an action unpolled on purpose.
3. **KSC tasks are the job store.** Work that routinely exceeds the ceiling is exposed through KSC's own task mechanism wherever KSC has an equivalent task type, for example update downloads, remote installation and report delivery. The response is `202 Accepted` with `Location` pointing to the task, a `Retry-After` hint, and a run reference where KSC can identify the run. Status survives adapter restarts and works across instances because KSC stores it.
4. **Resources with their own status** (packages, distributives, patches being downloaded) may also return `202` with `Location` of the resource, but only after a live check shows the work continues once the adapter stops polling and the session ends. Until then those operations use rule 2.
5. Operations that fit none of these stay unexposed and are listed as gaps in the coverage map.

**Why not (c).** A table of running actions dies with the process, breaks with more than one instance, and still cannot outlive the KSC connection that owns the action. It would add a job system whose failure modes are worse than an honest `unknown`. The MCP layer may still wrap a long adapter request in an MCP task handle, because MCP Tasks lets the server keep the original invocation open while the client polls. That state lives in the MCP host, as the concept already says.

## D4. Replay protection

**Question.** Should writes accept an `Idempotency-Key` so a retry cannot run twice?

**Decision.** No. Requests carrying `Idempotency-Key` are rejected with `400` and a problem that names the reason.

**Why.** The draft requires the server to store keys and results for a retention period, which is exactly the persistent store the concept forbids, and it is still a draft. Silently ignoring the header would be worse: the caller would believe it is protected. Retries stay the caller's decision, guided by the descriptor `replay` value, `If-Match`, and the `unknown` outcome with its reconciliation hint. Creates use natural keys where KSC enforces them (a group name is unique within its parent), so a blind retry fails visibly instead of creating a duplicate.

## D5. Identity for writes

**Decision.** One KSC account per adapter instance. Read-only and write-capable deployments are separate instances with separate least-privilege accounts. Every write emits one structured audit record: operation ID, targets, outcome, guarantee, request ID, KSC account, and the caller identity if a trusted host supplies it through the adapter's authenticated channel. Secrets never appear in it.

**Why.** It follows the [authorization research](research/authorization.md): choose the outbound identity before dispatch, never fall back to another account, and record both identities when a shared service account acts for several callers. KSC's own audit then shows the instance account, and the adapter record links it to the real caller. Per-caller KSC accounts or delegated tokens stay a later option once a delegation flow is verified.

## D6. Settings editing depth

**Decision.** Generic paths for any product, written as JSON Pointers (RFC 6901), with the edit operations from the contract (`set`, `remove`, `append`, `inherit`, `lock`, `unlock`). The adapter checks each value against the type already stored at that path and refuses paths that do not exist yet until that product's schema is catalogued. Simple flat objects such as groups use JSON Merge Patch (RFC 7396).

**Why.** Typed paths for known products only would block most of the policy surface for months. JSON Patch (RFC 6902) cannot express KSC's lock and inheritance flags, so a small custom operation list over standard pointers is the honest fit. Checking against stored values gives type safety without shipping product schemas the project cannot verify.

## D7. Route style for actions

**Decision.** Subpath actions: `POST /v1/tasks/{ref}/run`, and `/preview` appended for a dry run.

**Why.** AIP-136 prefers colon actions (`{ref}:run`) and Zalando prefers verb-free URLs, so there is no single industry rule. Two local facts decide it. The existing API already uses `/v1/devices/search`. Go's standard `net/http` router only matches whole path segments, so `{ref}:run` would need a custom router. A separate `/preview` route fits AIP-163's intent (validate with the same checks as the real call), while its response shows the change set rather than a fake result. Preview reports `would_be_allowed: false` when an operator switch or permission would block the real call.

## D8. Excluded areas

**Decision.** Keep the exclusions in the [coverage map](native-coverage.md): direct Network Agent calls, remote screen, cloud and MSP features, local crypto helpers and console internals. Remote diagnostics (`NagRdu`) moves from "excluded" to "deferred": it may return after W7 as a separate, disabled-by-default capability, because it is useful for lab troubleshooting but needs a direct agent connection the adapter does not yet model.

## D9. Phase order

**Decision.** Keep W0 to W7. Groups and devices come first because tasks and policies target them. Tasks come before policies because they exercise the execute path, `202` with `Location`, and the strongest `applied` guarantee early. Policies then reuse the settings engine from W0. Access control stays late and disabled by default.

## Consequences for the contract

- Section 4 uses `ETag`, `If-Match`, `412` and `428` instead of an `expected_revision` field and `409`.
- Section 5 adds `412`, `428` and the `400` for `Idempotency-Key`.
- Section 6 replaces the open gap with D3.
- New unit tests: `If-Match` mismatch, missing mandatory precondition, `Idempotency-Key` rejection, `Prefer: wait` above the ceiling, deadline cancel.
- New live checks before exposure: whether an async action continues after the session ends, and run identification for tasks started twice.
