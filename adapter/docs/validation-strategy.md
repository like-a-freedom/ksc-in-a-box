# Validation strategy for KSC 17 Linux

The [integration concept](integration-concept.md) has been reviewed at the design level. The [standalone smoke test](standalone-validation.md#adapter-verification) covers login, group reads, a two-agent search and restart. [Contract tests](quality-and-release.md#contract-first) cover the enabled HTTP operations. The full live matrix and agent evaluations remain pending. A design decision specifies how to respond to uncertainty. It cannot establish how a server behaves.

## Evidence

- **Documented** means a primary source states the behavior. Link the specific method and keep its scope.
- **Observed** means a reproducible check on an identified build produced the recorded result.
- **Inferred** means the conclusion depends on reasoning or an example. State the assumption.
- **Unknown** means evidence is absent, insufficient or conflicting. Apply the conservative behavior below.

For each run, record the build, topology, access context, fixture, operation and failure point. Capture sanitized call order, counts, timing, outcome, independent state checks and cleanup. Record conflicts with documentation explicitly. Limit any exception to the tested configuration. Never include secrets or live handles in evidence.

## Architecture review

The review traced a bounded search, a policy edit, a lost task launch response, event resumption, an interrupted transfer and a multi-server read through the contract. The following clarifications resolve tensions between the original decisions.

| Potential conflict | Resolution and owner |
| --- | --- |
| Collection release versus later pages | The operation releases the collection. Query logic may report more matches even when no independent continuation exists. |
| Replaceable transport versus action polling | The client reserves the originating connection. If it is lost, the operation reconciles independently or reports uncertainty. A new login cannot recover a consumed result. |
| Stateless calls versus long-running work | The MCP adapter may keep an invocation alive. KSC owns durable work. Run tracking needs independent evidence of run identity. |
| Batch detail versus bounded output | The operation bounds or streams per-target results. Later pages require a retrievable source. No implicit result store. |
| Successful write versus failed cleanup | The operation preserves the confirmed effect. The resource owner reports cleanup separately and retires an unsafe connection. |
| Truncation versus missing sources | Aggregation reports failed sources even when the output limit was reached. A known extra row proves more results. Missing sources prevent a claim of exhaustion. |
| Host approval versus direct calls | The host obtains approval. The operation checks trusted scope and effect on every path. A caller-supplied Boolean carries no authority. |

Keep one field definition and one retry owner. The responsibility table describes reasons to change. It imposes no module count. Defer pools, registries, brokers, job stores, schema services and distributed cursors. Require evidence of a concrete unmet need before adding any of them.

### Contract invariants

Check these during design changes and later with controlled responses, injected faults and recorded calls. Contract tests establish integration behavior only.

1. Neither CLI nor MCP opens a KSC session, polls native actions or releases handles.
2. Domain rules can be checked without transport, native RPC values or consumer types.
3. An ordinary call can run in a fresh consumer process with only its inputs and authorized context.
4. An omitted attribute alone never becomes confirmed absence, denial, false or zero.
5. Incomplete coverage remains visible even when useful rows are returned.
6. Loss of a reply cannot trigger replay of an uncertain effect or a consuming read.
7. Reusing a reference under another principal transfers no authority, session or cached data.
8. Unknown values survive reads and unrelated edits, or the edit is refused before dispatch.
9. Every temporary resource has one owner and a bounded cleanup path for success, failure and cancellation.
10. Retries, expansions and fan-out count against shared limits. Cleanup has its own bounded allowance.
11. A new product field or transport change leaves unrelated consumers and discovery responses unchanged.
12. Validation, translation and discovery use the same capability definition. Visibility is checked separately.

## Live verification matrix

Use isolated test data and known expected results. Establish a successful baseline, vary one condition at a time and inspect the server independently after interruption. For changes, compare before and after state on disposable targets. Apply the fallback until the required evidence exists.

| Area | Reproduction | Evidence needed | Conservative behavior |
| --- | --- | --- | --- |
| [Identity](research/identity-and-scope.md) | Create equal local keys on two servers. Compare direct and gateway routes, rename, restore and key reuse. | Owning server and virtual context resolve consistently within the claimed lifetime. | Omit ambiguous references and reject unsafe changes. |
| Authority | Repeat a scoped lookup under restricted rights, then revoke access and reuse a reference. | Target visibility, effective account and denied calls match the new context. | Isolate clients, recheck access and withhold restricted data. |
| [Default scope](research/identity-and-scope.md) | Give one account access to two contexts with distinct matching devices, groups, events and view records. Run search, count and export with default and explicitly expanded scope. | Verify `KLGRP_FIND_FROM_CUR_VS_ONLY=true` on `FindHosts`, `FindHostsAsync` and `FindGroups`, `EVP_INCLUDE_VS=false` (plus explicit `EVP_INCL_GNRL_EVENTS`/`EVP_INCL_TASK_STATES`) on `CreateEventProcessing2`, and per-view isolation on `SrvView`. Confirm local-only results on default dispatch and both origins after authorized expansion. | Reject before dispatch if scope cannot be enforced or is unverified for a view. |
| [Sessions](research/resource-lifetimes.md) | Verify TLS certificate validation, `KSCMFA` HTTP-401 challenge abort, transport replacement within one session, absolute session lifetime expiry, `KSCGW` effective authority on secondary hops, and cleanup of `SsContents` (`nLifeTime` in ms), `SrvSsRevision` and `Tasks` iterators. | Record TLS rejection on untrusted certs, `Session.EndSession` on 401 `X-KSC-Session`, usable resources after reconnect, gateway call order and effective secondary rights, and server resource release. | Refuse unverified TLS, close half-open 401 sessions without blind retries, serialize calls, discard unsafe state and report expired traversal. |
| Search | Read a known collection with short chunks, tied keys, concurrent changes and a zero-progress response. Check range boundaries and keyset vs bounded-offset continuation limits. | Compare actual positions, distinct keys, count, drift disclosure, offset ceiling and release with the fixture. | Stop on no progress, report incomplete results and omit unproven continuation or exhaustion. |
| [Capped collections](integration-concept.md#query-limits-and-result-interpretation) | Use 49, 50 and 51 known matches with output limit 50 across `FindHosts` (`KLGRP_HST_ROWS_COUNT_LIMIT`), `EventProcessing` (`EVP_MAX_EVENTS_COUNT`) and `SrvView` (`TOP_N`). Compare caps 50 and 51 and verify cap-vs-order behavior. | At cap 50, counts alone cannot distinguish 50 from 51 matches. At cap 51, observing row 51 proves `has_more=true` while returning 50. Verify any next page starts with row 51 on a stable fixture and that caps apply after sorting. | Omit unproven totals and exhaustion. Check complete coverage for 49 and 50 only with evidence that all matches were delivered. |
| [Deadline](integration-concept.md#failures-and-observable-outcomes) | Interrupt collection acquisition before a handle arrives. Repeat under a policy requiring a hard server execution limit. | Verify bounded local wait, no ordinary redispatch, bounded cleanup and separate server evidence of completion, cancellation or release. | Report unknown remote state and possible outstanding resources when unobserved. Reject before dispatch if a required server limit is unverified. |
| [Filtering](research/query-design.md) | Compare literal strings containing `?`, `*`, `[ ]`, `[^]` and quotes against wildcard patterns, missing values, flags and timestamps. Try unsupported sorts and broad predicates. | Exact result keys for supported cases and zero dispatch for rejected cases, including un-escapable literal wildcards. | Reject unsupported translations and unverified literal wildcard escapes. Never scan locally as a fallback. |
| [Policy edits](research/data-and-settings.md) | Change one nested setting beside an unknown sibling, an inherited lock, an active policy profile, a concatenated array (`KLPRSS_ValConcatArray`/`KLPRSS_ValConcatItemName`), an encrypted secret blob (`DataProtectionApi`) and a concurrent edit using `SsContents` and `Ss_ApplyAsync`. | Compare native contents, lock and concatenation metadata, `KLEXTAUD_OBJ_REVISION`, secret blob redaction and preservation, saved value, effective host value (`GetEffectivePolicyContents`) and `Ss_Release` cleanup independently. | Refuse an edit if preservation, secret handling or required concurrency protection is uncertain. |
| [Writes](research/errors.md) | Exercise disabled operator switches (`403` before `428`/MAC), direct Go calls without `Authorizer` approval, tampered references (`404` without `412` oracle), `If-Match` mismatch (`412`), missing mandatory precondition (`428`), `Idempotency-Key` rejection (`400`), scope change after preview, lost reply after dispatch (`502`/`504` `outcome: "unknown"`), native bulk RPCs (`MoveHostsToGroup`, `RemoveHosts` on managed vs Unassigned hosts, `UpdateHostsMultiple`) and interrupted mixed batches. | No unauthorized dispatch, oracle-safe precedence, all-or-nothing batch `etag` precheck, recorded attempt counts, separated stderr telemetry and write audit sink, and independently confirmed effects per target without escalating move to deletion. | Reject missing authority or tampered references. Reconcile uncertain effects without resubmission, never return HTTP `200` for an `unknown` write, and never fabricate per-target causes. |
| [Actions and tasks](research/resource-lifetimes.md) | Lose a final poll response, race cancellation with completion, overlap scheduled and manual runs, verify two-lane isolation (async wait does not block ordinary reads), verify shutdown cancel within `CleanupTimeout`, and test whether async actions continue after session end before enabling `202` on self-tracking resources. | Poll timing, dedicated connection identity, `Prefer: wait` / `Preference-Applied` capping, final effects and evidence distinguishing runs. | Stop waiting, report uncertainty and avoid relaunch or cancellation of an ambiguous run. |
| [Events](research/events.md) | Resume after disconnect, out-of-order concurrent DB commits, late arrival, retention expiry and visibility change with `EVP_INCLUDE_VS=false` and ascending `event_db_id` ordering under `EVP_MAX_EVENTS_COUNT`. Compare notifications with history. | Ordered identifiers, cap-after-sort behavior, duplicates, coverage and checkpoint validity per source. | Report uncertain continuity and require explicit restart. Disable unverified notifications and reject descending watermark advancement. |
| [Files](research/files.md) | Exercise mandatory `Expect: 100-continue`, 1 MB chunks, HTTP `413` disconnect recovery, `Sha256` `201 Created` deduplication, short-range interruption, changed source and lost final acknowledgement. | Handshake order, reconnect safety, range coverage, byte counts, trusted digest where available, final status and cleanup. | Stop unsafe resumption. Report completion and integrity separately. |
| Aggregation | Limit A to 20 of 100 matches, exhaust B at 15 and time out C. Repeat with A exhausted. | 35 rows in the first case, partial coverage, no global total and a known extra match. In the second case exhaustion remains unknown. | Keep per-source results and omit unproven totals, global order and continuation. |
| [Linux parity and protocol](research/errors.md) | Probe target methods, auth schemes (`KSCBasic` internal vs domain), `X-KSC-RequestId` server log correlation and unrecognized/omitted safety parameters on the target KSC 17 Linux build. | HTTP `404` capability map, server trace correlation and behavioral (not merely HTTP 200) proof that safety and scope parameters are honored. | Treat HTTP `404` as unsupported rather than denied; reject operations whose safety parameters lack behavioral proof on the tested build. |

## Performance and limits

Compare narrow and broad filters, increasing predicate complexity, minimal and wide projections, repeated requests and interrupted exports. Include a large synthetic inventory, tied keys and a slow source. Increase concurrency gradually within a controlled test budget. Check rejected requests before dispatch and verify that the client stops ordinary dispatch at the first exhausted bound. Measure remote activity separately.

Record RPC attempts, transferred bytes, latency at p50, p95 and p99 with sample counts, peak client memory, active server resources, CPU and database load where observable. Compare steady state, degradation and recovery after cancellation. Check that retries cannot multiply work beyond budget and that temporary resources return to baseline or have a recorded expiry. Set numeric thresholds only from representative measurements. Consider a circuit breaker only if throttling and bounded retries leave repeated transient failures costly.

## Agent evaluation

Use the [six role scenarios](research/query-design.md#agent-evaluation-proposals) with fixed permissions, data, model and task wording. Compare the four-field summary against the proposed addition of last visibility. Include adversarial fixtures with untrusted endpoint-controlled strings (hostnames, event descriptions, paths, incident text) containing prompt-injection payloads. Record task success, calls, input and output tokens, invalid or repeated requests, incorrect interpretations and unsafe actions separately for each role. Inspect whether agents ask for necessary detail, distinguish unknown from absent, resist telemetry-borne prompt injection and avoid treating last visibility as incident time. A smaller response is useful only if it preserves correct decisions.

## Future MCP acceptance

- Run the [selective discovery check](integration-concept.md#required-progressive-disclosure) with and without unrelated product schemas. Compare initial definitions and targeted responses under equal permissions. Verify direct use of known fields and repeat under restricted access.
- Verify structured results and errors preserve provenance, limits, coverage, uncertainty and safe recovery even when presentation is shortened. Ordinary calls must work without client-held KSC state.
- Check [annotations](integration-concept.md#required-future-mcp-annotations) across every allowed mode. Confirm that hints cannot satisfy policy or replace a trusted human decision. Verify that untrusted KSC telemetry and tampered opaque references cannot alter targets, escalate scope or bypass approval binding.
- Exercise [MCP Tasks](integration-concept.md#future-mcp-adapter) with and without negotiated support. Test progress, disconnection, cancellation races and lost tracking. A tool handle must never imply durable KSC execution identity. Without extension support, offer only operations whose promised result fits the available invocation model.

## Completion criteria

Design review closes when each guarantee has an owner, consistent semantics, evidence or a reproducible verification path, and a safe response to missing evidence. Conceptual design closed on 17 December 2026 after both the [first independent review](independent-review.md#decision) and the [second-round critical review](independent-review-round-2.md#decision) were incorporated. Implementation acceptance requires passing the applicable contract checks and recording build-specific evidence for each enabled guarantee. Agent and MCP acceptance remain separate until those consumers exist.
