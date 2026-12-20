# Lifetime of KSC results and actions

Type: research
Label: wayfinder:research
Status: resolved
Assignee: solovey

## Question

Which guarantees about expiry, cleanup, reconnection, range boundaries, polling and cancellation apply to FindHosts, SrvView and AsyncActionStateChecker? Distinguish task execution from action tracking.

## Answer

Collections expire with the session. Action polling requires the originating connection and consumes the final result. Do not infer resumability from authentication alone. Verify replacement connections and lost final responses on Linux before promising recovery.

[Evidence and unresolved checks](../../../docs/research/resource-lifetimes.md)
