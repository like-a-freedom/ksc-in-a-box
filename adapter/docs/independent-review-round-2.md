# Second-round critical review of the KSC 17 integration concept

17 December 2026. Scope covers the revised [integration concept](integration-concept.md), [validation strategy](validation-strategy.md), [glossary](../GLOSSARY.md), [research notes](README.md#research) and primary [KSC 17 Open API documentation](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html). The findings below describe the design before the second revision. All recommendations were accepted and incorporated. No live KSC 17 Linux server was tested.

**Verdict.** The core architecture remains sound, and no new layers or infrastructure are needed. However, cross-checking the revised contract against additional KSC 17 interfaces reveals eight concrete gaps that would force implementers to guess or would silently break agreed guarantees (default scope isolation, lossless policy edits, authentication cleanup, event continuity and bulk mutation safety).

## 1. High-severity findings

### 1.1 Default scope and capped-collection fixes cover only host searches

The first review closed the virtual-server leakage and capped-collection traps for `HostGroup::FindHosts` (`KLGRP_FIND_FROM_CUR_VS_ONLY`, `KLGRP_HST_ROWS_COUNT_LIMIT`). Three other query mechanisms in scope share the same risks and are not yet covered in the [validation matrix](validation-strategy.md#live-verification-matrix) or [query semantics](integration-concept.md#query-limits-and-result-interpretation):

- **Events (`EventProcessingFactory::CreateEventProcessing2`).** The [event filter reference](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00140.html) sets `EVP_INCLUDE_VS` to `true` by default, silently including virtual servers unless explicitly set to `false`. It also exposes `EVP_MAX_EVENTS_COUNT`, creating the same capped-collection ambiguity as `KLGRP_HST_ROWS_COUNT_LIMIT`. In addition, `EVP_INCL_GNRL_EVENTS` and `EVP_INCL_TASK_STATES` default to `false`, creating a risk of silent under-reporting if an adapter omits them.
- **Views (`SrvView::ResetIterator`).** The [SrvView reference](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00634_ae1e73fa1199127de4cd8dd9a0059b729.html) supports `TOP_N` (another server-side cap) and `NEED_ONLY_COUNT`, but defines no universal virtual-server scope flag; isolation depends on the view specification.
- **Groups (`HostGroup::FindGroups`).** The [FindGroups reference](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_af4a453a1e5974f5b0ad7c439973689d2.html) states that search runs across the server hierarchy and accepts both `KLGRP_FIND_FROM_CUR_VS_ONLY` and `KLSRVH_SLAVE_REC_DEPTH`.

**Proposed revision.** Generalize the default-scope and capped-collection rules and live verification checks across all queryable collections (`FindHosts`, `FindHostsAsync`, `FindGroups`, `EventProcessing`, `SrvView`). Require each `SrvView` adapter to prove current-VS isolation or reject default single-VS calls before dispatch. Verify `EVP_INCLUDE_VS=false`, `EVP_MAX_EVENTS_COUNT`, `EVP_INCL_GNRL_EVENTS` and `EVP_INCL_TASK_STATES` live.

### 1.2 Policy and settings model omits stateful `SsContents` handles, policy profiles, array merging and encrypted secrets

The [domain value rules](integration-concept.md#domain-values-and-product-extensions) and [session lifecycle](integration-concept.md#session-isolation-and-recovery) understate KSC 17's actual policy and settings mechanics:

- **Stateful settings handles and async apply.** [Policy::GetPolicyContents](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00605_a4a57d1932596b986720ed45bf4bd464a.html) opens a server-side [SsContents](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00635.html) handle whose `nLifeTime` is in **milliseconds** (unlike seconds in `FindHosts` and `SrvView`) and requires `SsContents::Ss_Release`. [SsContents::Ss_ApplyAsync](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00635_a7f0ba0d3757426a4fefc06856ca817b0.html) returns an `AsyncActionStateChecker` GUID whose finalized `pStateData` carries `KLEXTAUD_OBJ_REVISION`. Neither `SsContents` nor `Tasks` iterators (`ResetTasksIterator`, `ResetHostIteratorForTaskStatus`) appear in the resource-lifecycle section.
- **Policy profiles and array concatenation.** Effective host settings depend not only on base policies and parent locks, but also on conditional [policy profiles](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00113.html) ([PolicyProfiles::GetEffectivePolicyContents](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00606.html)) and [array concatenation](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00111.html) (`KLPRSS_ValConcatArray`, `KLPRSS_ValConcatItemName`). Editing an array without preserving concatenation flags and item keys silently corrupts inheritance and profile merging.
- **Protected secrets (`DataProtectionApi`).** [Sensitive data protection](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00430.html) stores passwords and keys inside policies, tasks and host settings as server-key or host-key encrypted binary blobs via [DataProtectionApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00542.html) or `Tasks::ProtectPassword`. Uninterpreted-data disclosure risks exposing protected blobs, and container read-modify-write must verify whether untouched encrypted blobs round-trip without corruption.
- **Native policy revisions.** `Policy::GetPolicyContents`, `Ss_ApplyAsync` (`KLEXTAUD_OBJ_REVISION`), [ExtAud](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00549.html) and [Policy::RevertPolicyToRevision](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00605_ae97da97c2fcb246b9814af52b9726fce.html) expose revision numbers that should be evaluated for optimistic concurrency and reconciliation.

**Proposed revision.** Add `SsContents`, `SrvSsRevision` and `Tasks` iterators to owned temporary resources with explicit cleanup and lifetime-unit checks. Extend policy-edit rules and live tests to cover policy profiles, array concatenation metadata, encrypted-blob handling (redaction on read, preservation on unrelated edit, dedicated protection on write) and revision-based concurrency/reconciliation.

### 1.3 Authentication and transport security gaps: TLS trust, 2FA session leaks on 401 and silent parameter drops

Three protocol behaviors in the [KSC 17 protocol specification](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) directly affect security invariants:

- **Transport trust and TLS verification.** Port 13299 typically uses a KSC-managed or self-signed certificate (the reference also lists TLS 1.0/1.1/1.2, and official samples pass `verify=False`). Without verified TLS (configured CA trust or pinned certificate, modern TLS floor, no silent verification bypass), target verification for [route-independent identity](integration-concept.md#resource-identity-and-authority) and confidentiality of `KSCBasic`/`X-KSC-Session` cannot hold.
- **2FA (`KSCMFA`) leaks sessions on HTTP 401.** Per [Two-factor authentication](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00423.html), calling `Session.StartSession` when TOTP or TOTP registration is required returns `401 Unauthorized` while **creating a server session** and returning its ID in the `X-KSC-Session` response header. KSC explicitly requires calling `Session.EndSession` if the client aborts or fails 2FA. Blind retries risk account lockout (`SPLERR_ACCOUNT_BLOCKED`).
- **Silent parameter ignoring under backward compatibility.** The [protocol backward-compatibility rules](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) state that KSC silently ignores unrecognized input parameters and fills omitted parameters with zero/false/empty defaults. Consequently, HTTP 200 without `PxgError` never proves that KSC honored a guard or scope parameter on a given build.

**Proposed revision.** State explicit transport-trust invariants (verified TLS with explicit CA or pin, no silent `verify=False`). Require authentication handling to detect multi-step challenges (`KSCMFA`, `totpreg`, `Negotiate`/`NTLM`), classify non-interactive 2FA as an authentication failure without blind retries, and release any half-open `X-KSC-Session` returned on `401`. Record silent parameter ignoring in [errors research](research/errors.md) and require behavioral (not merely HTTP-200) proof for every safety parameter.

## 2. Medium-severity findings

### 2.1 Event checkpoint advancement lacks ordering and cap-order invariants

The [event resumption rules](integration-concept.md#event-delivery-and-resumption) propose advancing a consumer checkpoint from `event_db_id`, but omit three concrete data-loss hazards:

1. Advancing a watermark checkpoint requires strictly **ascending** order by `event_db_id`; a descending bounded read would skip all older unseen events below the returned page.
2. Combining `EVP_MAX_EVENTS_COUNT` with ascending sort is only safe if KSC applies the cap **after** ordering, not before.
3. Concurrent database commits near the head of the event log can allocate `event_db_id` values out of commit order; advancing the checkpoint to `N+1` while transaction `N` is still uncommitted permanently skips `N`.

**Proposed revision.** Require ascending ordering on the checkpoint key for incremental reads, verify cap-vs-order semantics for `EVP_MAX_EVENTS_COUNT` before combining them, and document the concurrent-commit edge case (requiring overlap windows or consumer deduplication rather than assuming commit-order monotonicity).

### 2.2 Filter wildcard escaping and cross-call continuation semantics are underspecified

Two query rules leave critical implementation choices unresolved:

- **Un-escapable literal wildcards.** [Search filter syntax](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00002.html) treats `?`, `*`, `[ ]` and `[^]` as wildcards inside quoted `=` strings and documents escaping only for double quotes (`""`). It documents **no escape mechanism for wildcard metacharacters**. Until an escape syntax is verified live, literal equality on strings containing `?`, `*`, `[` or `]` cannot be translated faithfully and must be rejected before dispatch rather than silently broadened.
- **Ambiguous continuation mechanism.** The [bounded reads rules](integration-concept.md#bounded-reads-and-continuation) release the KSC collection at invocation end and forbid a global cursor store, yet never state whether re-query-with-offset (with drift disclosure and a strict offset cap to avoid O(N^2) load) is an allowed continuation mechanism, or whether only keyset continuation is permitted. Because KSC's filter grammar lacks `<=`, `>=` and tuple comparisons, keyset pagination breaks on nullable, tied or non-filterable sort columns. For future MCP consumers (which lack row streaming), this determines whether multi-page reads work at all.

**Proposed revision.** Explicitly reject literal string equality containing KSC wildcard characters unless escaping is verified live. Explicitly decide the allowed cross-call continuation modes (keyset-only on verified unique/non-null sort keys vs bounded re-query-with-offset with explicit drift disclosure and server-cost ceiling).

### 2.3 Native bulk mutations conflict with per-target outcomes and hide conditional deletion

The [outcome rules](integration-concept.md#failures-and-observable-outcomes) require per-target outcomes for batch operations, but native KSC bulk methods do not supply them uniformly:

- [HostGroup::MoveHostsToGroup](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a0983a9e1fa09f4e2cd741cf4bdb5ec92.html) and [HostGroup::RemoveHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a4b8e307a921455fe3b09a3615dbeb2f0.html) return `void`.
- [HostGroup::UpdateHostsMultiple](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_ad3082241c884af461119ccc10787fa62.html) caps input at 100 hosts and returns only an array of failed host IDs without per-target causes.
- `HostGroup::RemoveHosts` is **conditionally destructive**: managed hosts are moved to "Unassigned computers", whereas hosts already in "Unassigned computers" (or its subgroups) are **permanently deleted**. Re-invoking the same call after an ambiguous failure escalates a move into irreversible deletion.

**Proposed revision.** Clarify that when a native bulk RPC cannot provide per-target outcomes or causes, the integration must either execute per-target calls within budget or report affected targets as `unknown` pending reconciliation (never synthesize per-target causes). Model state-dependent destructive operations (such as host move-to-unassigned vs permanent delete) as distinct domain operations with precondition checks.

### 2.4 Long-lived session absolute expiry, gateway authority propagation and Network Agent scope

Three session and topology boundaries need tightening before technical design:

- **Absolute session lifetime.** The [protocol reference](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) states sessions expire after both an idle timeout (15 minutes default) and an overall lifetime ("several hours"). A long-lived consumer (such as an MCP server) reusing one session lazily without rotation can hit absolute expiry mid-export or mid-async-action, where on-demand renewal cannot rescue an in-flight collection or connection-bound action.
- **Gateway effective authority (`KSCGW`).** [Gateway connections](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00506.html) authenticate the secondary hop using a one-time `KSCGW` key without secondary credentials. The contract must verify what effective KSC authority runs on the secondary server or target so gateway hops cannot silently violate [authority isolation](validation-strategy.md#contract-invariants) (Invariant 7).
- **Network Agent gateway boundary.** `GatewayConnection` and `AsyncActionStateChecker` also target Network Agents (`NagHstCtl`, `NagRdu`, `NagSettings`). State explicitly whether direct Network Agent gateway operations are deferred/out of scope for the initial contract.

## 3. Low-severity and operational findings

### 3.1 File upload protocol details (`Expect: 100-continue`, 1 MB chunks, `413` disconnect)

The [protocol file-upload rules](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) impose three constraints absent from [file transfer research](research/files.md): `Expect: 100-continue` is mandatory (client must wait before sending body), chunk size should not exceed 1 MB, and HTTP `413` closes the TCP connection (requiring reconnect and risking loss of any connection-bound state if interleaved). Also verify whether `201 Created` on a matching whole-file `Sha256` header completes the entire upload or only the current range.

### 3.2 Native request tracing (`X-KSC-RequestId`)

The [protocol reference](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) mandates sending `X-KSC-RequestId: <8-byte-hex-trace>_<8-byte-hex-span>` on every HTTP request. Binding the concept's operation correlation ID directly to `X-KSC-RequestId` links integration diagnostics to KSC Administration Server logs without adding a new mechanism.

### 3.3 Untrusted KSC telemetry and reference integrity for AI/MCP consumers

In security operations, endpoint-controlled fields returned by KSC (hostnames, event descriptions, file paths, software names, incident text) are untrusted data and a prompt-injection vector for LLM agents. Likewise, opaque resource references returned to an LLM must be treated as untrusted input on return: never carry authority, strictly validate scope/type/target on every call, and bind any host-side human approval to the exact target reference, operation and effective parameters. Add an untrusted-telemetry / prompt-injection check to [future MCP acceptance](validation-strategy.md#future-mcp-acceptance) and [agent evaluation](validation-strategy.md#agent-evaluation).

### 3.4 KSC 17 Linux parity against unified Open API documentation

The [KSC 17 Open API reference](https://support.kaspersky.com/help/KSC/17/KSCAPI/annotated.html) documents both Windows and Linux Administration Server interfaces (for example, `Negotiate`/`NTLM` integrated auth is documented as Windows-only). Add an explicit Linux build parity check (HTTP `404 Not Found` method discovery, auth scheme behavior and `KSCBasic` internal vs domain flags) to the [live verification matrix](validation-strategy.md#live-verification-matrix).

## 4. KISS / YAGNI check

No existing component in the [integration concept](integration-concept.md) requires removal, and none of the findings above require adding a cursor store, session pool, scheduler, broker or identity registry.

One watch-item for technical design: the eight-state field presence distinction (`present`, `explicit null`, `confirmed missing`, `unrequested`, `unavailable`, `forbidden`, `unsupported`, `unknown`) exceeds what KSC's typed `params` container can usually distinguish per field (`params` values cannot be `null`). Preserve the core invariant ("omission never implies absence, denial, false or zero") without forcing an eight-way wrapper on every field in the concrete schema.

## Decision

Closed at design level on 17 December 2026. All findings (1.1 through 3.4 and the KISS/YAGNI schema note) were accepted and incorporated across [integration-concept.md](integration-concept.md), [validation-strategy.md](validation-strategy.md), the [research notes](README.md#research) and [README.md](README.md). Live verification on KSC 17 Linux remains pending.
