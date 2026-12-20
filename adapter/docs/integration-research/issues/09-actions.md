# Long-running work and cancellation

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 07

## Question

Which work can outlive a call? Decide ownership and status semantics after caller exit, cancellation races, restart or lost authority. Distinguish tracking completion from task completion.

## Answer

1. Use KSC's execution mechanisms. Keep ordinary calls and temporary actions within a bounded invocation. Return a task reference for independently managed tasks. The shared integration needs no job queue, scheduler, persistent execution store or background worker.
2. Hide technical asynchrony behind one resource operation. The integration owns polling, server delays, connection affinity, deadlines and cleanup under [session rules](07-sessions.md).
3. Offer follow-up tracking across invocations only where KSC provides independent, addressable state. Distinguish a task from a specific run. The [lifetime evidence](../../../docs/research/resource-lifetimes.md) explains why a task ID or history iterator alone cannot identify a run.
4. Distinguish stopping a wait, requesting cancellation, confirmed cancellation and rollback. A caller disconnect or timeout alone never authorizes stopping an administrative task. Attempt supported cancellation and cleanup for temporary actions.
5. Expose only reliable progress when available, such as state, percentage, counts, start time or next poll delay. Omit invented estimates and a separate subscription system.
6. Resume observation only with a valid reference and current authority. Stop on revoked access. Reconcile from independent evidence where possible, otherwise report unknown under [outcome rules](06-errors.md). Never relaunch to restore observation.
7. In cancellation races, report the confirmed result, including success or partial effects. Acknowledging a cancellation request alone establishes no final state.

### Future MCP adapter

The [MCP Tasks extension](https://tasks.extensions.modelcontextprotocol.io/specification/2026-07-28/tasks) is the likely future mechanism for asynchronous tool calls, subject to client support. Its handle tracks a tool call. It cannot turn a KSC task ID into a run ID or restore a lost connection. An adapter may continue the original integration invocation while returning an MCP handle. Keep handle retention, polling and cooperative cancellation at the MCP boundary. Revisit these when designing that surface.
