# Mutation safety and reconciliation

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 05, 09, 16

## Question

Which operations can be retried, verified or compensated? Compare concurrent policy edits, duplicate task launches and a partially applied batch. Specify what remains unknown after a timeout.

## Answer

1. Describe impact as read, update, execute or destructive. Account for indirect effects such as a policy change affecting a whole group.
2. Classify replay semantics for each promised effect as idempotent, non-idempotent or unknown. Default to no automatic mutation replay. Apply the [outcome and recovery rules](06-errors.md).
3. Offer a side-effect-free preview where feasible. Show current state, proposed changes, affected scope, risks and uncertainty. Recheck relevant preconditions before execution.
4. Require explicit targets and bound affected resources, including downstream effects. Require distinct authorization for exceptions. Reject when the execution policy requires a bound that cannot be established.
5. Prefer native version checks or conditional writes. A fresh read leaves a race window. Accept it only where the residual risk is permitted. Otherwise refuse the change.
6. Report only demonstrated guarantees. Distinguish acceptance, persistence, verified saved state and confirmed application on endpoints. Follow [safe edit rules](05-values.md).
7. Offer compensation or rollback only where semantics are established. Never imply atomicity across unrelated calls.
8. The agent harness or interactive host owns the human decision and confirmation UI. A standalone interactive CLI may act as that host. Adapters convey trusted execution context. The integration enforces policy and KSC enforces permissions. If approval is required, a model-supplied flag or annotation cannot satisfy it. Reject missing approval or a changed target or effect outside the authorized scope.

**Boundary checks.** Reassess a policy if group membership changes after preview. Reconcile a lost launch response without launching again. Preserve per-target outcomes on partial batches and avoid replaying completed changes.

### Required future MCP annotations

For every tool, review [ToolAnnotations](https://modelcontextprotocol.io/specification/2026-07-28/schema#toolannotations) against its entire allowed input range. Derive hints from shared operation semantics. Mark readOnlyHint true only for read-only behavior. For writes, set idempotentHint true only for proven repeatability with identical arguments. Unknown or mixed behavior cannot qualify. Set destructiveHint false only for purely additive changes. Assess openWorldHint independently from write risk. Test read, overwrite, duplicate launch, unknown replay and mixed modes. Hints never authorize execution or automatic retries. Keep [human oversight](https://modelcontextprotocol.io/specification/2026-07-28/server/tools) in the host.
