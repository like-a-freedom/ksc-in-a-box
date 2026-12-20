# Independent review of the KSC integration concept

17 December 2026. Scope covers the [concept](integration-concept.md), [validation strategy](validation-strategy.md) and [agreed constraints](integration-research/map.md#agreed-constraints). The findings below describe the design before revision. All four recommendations were accepted and incorporated. No live server was tested.

**Verdict.** Keep the responsibility boundaries. Clarify what a bounded search can prove before implementing it. The main risk is an apparently successful response that leads a consumer to claim full coverage.

## Standards

**Low · One definition of identity.** [Identity](integration-concept.md#resource-identity-and-authority) and [resolution](integration-concept.md#resolving-and-validating-resource-references) both specify identity components, route independence and lifetime. Adding an identity component would require two edits. Keep the invariant in identity. Have resolution refer to that identity and specify only encoding constraints, permitted targets, evidence acquisition and refusal rules. This is a maintainability recommendation.

The review found no hard conflict with KISS or SOLID. Keep the ownership table conceptual. Do not turn each row into a required interface. A bounded search needs neither a cross-call cursor store nor a scheduler. Preserve selective discovery even when only a few fields are available.

## Spec

### High · A capped collection can hide matches

[Query interpretation](integration-concept.md#query-limits-and-result-interpretation) permits a same-collection count as evidence for `has_more`. [FindHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a04beb606f905303019a2ec3222d77698.html) supports [a recordset cap](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00004.html) through `KLGRP_HST_ROWS_COUNT_LIMIT`. The current rule leaves the meaning of a reliable count ambiguous.

With 51 matches and a collection capped at 50, consuming 50 of 50 proves collection exhaustion only. Reporting complete coverage, `total=50` or `has_more=false` could mislead an auditor.

**Proposed rule.** Count remaining rows inside the collection to prove a positive answer. Require evidence that the collection covers all matches before claiming exhaustion or an exact total. When verified and within budget, request one extra match and return only the requested rows. If the cap is reached without evidence either way, omit `has_more` and the exact total and report uncertain coverage. A lookahead row must remain eligible for any subsequent page.

**Check.** Use 49, 50 and 51 known matches with an output limit of 50. Compare native caps of 50 and 51. The 50 and 51 fixtures are indistinguishable from capped counts alone at 50. At 51, observing row 51 proves more matches without promising a continuation.

### High · Test the default search scope with a privileged account

[Current-server scope](integration-concept.md#resource-identity-and-authority) is agreed. The [live matrix](validation-strategy.md#live-verification-matrix) tests restricted access and identity but lacks a direct check for accidental expansion under broader rights. KSC's [search attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00004.html) include accessible virtual servers when `KLGRP_FIND_FROM_CUR_VS_ONLY` is absent or false.

**Proposed check.** Give one account access to two contexts containing distinct matching devices. Verify that a default host search explicitly sends the current-only restriction and returns only the local device. Repeat with explicit expansion and verify both origins. Include counts and exports that use the same search. If the requested scope cannot be enforced, reject before dispatch. Restricted credentials alone can hide a missing restriction.

### Medium · A local deadline cannot prove remote termination

The [performance criteria](validation-strategy.md#performance-and-limits) require admitted work to stop at the first exhausted bound. A synchronous search may still be running when the client stops waiting, with no collection handle available for release. [Lifetime evidence](research/resource-lifetimes.md) identifies specific cancellation methods for asynchronous searches. It leaves the fate of disconnected work open.

**Proposed rule.** Bound the client wait and stop further ordinary dispatch at the deadline. Attempt supported cancellation and release within a separate cleanup budget. Report unconfirmed termination and possible outstanding resources. Where policy requires a hard server execution bound, admit only operations with evidence for that bound.

**Check.** Interrupt collection acquisition before the handle arrives. Verify the local deadline, absence of automatic redispatch and independent server observations of completion, cancellation or eventual expiry. If resource release cannot be observed, record it as unknown.

## Decision

Closed at design level on 17 December 2026. The revised contract centralizes [identity](integration-concept.md#resource-identity-and-authority), defines [capped result semantics](integration-concept.md#query-limits-and-result-interpretation), enforces default scope and separates [client deadlines from remote termination](integration-concept.md#failures-and-observable-outcomes). The [verification matrix](validation-strategy.md#live-verification-matrix) includes all three runtime checks. Execution remains pending.
