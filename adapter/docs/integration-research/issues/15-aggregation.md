# Independent server aggregation

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 08, 14

## Question

What does a combined search promise about ordering, duplicate objects, per-server provenance, counts and continuation when one selected server fails or denies access? Keep the single-server contract usable on its own.

## Answer

1. Compose independent single-server clients through an optional read capability. Each client remains usable alone.
2. Default to one target. Accept explicit permitted sources. Never discover and add independent servers implicitly. Flag unresolved overlap with virtual or subordinate server scopes.
3. Preserve provenance and [scoped identity](03-identity.md). Keep same-name devices distinct across servers. Never infer physical identity from names, IP or MAC addresses.
4. Return available rows with per-source counts, completeness and errors. Distinguish access denial, timeout, empty success and sources not queried. Fail the operation if no source succeeds. Report an overall total only when coverage and counts justify it without double counting.
5. Traverse sources in deterministic order with per-source sorting and continuations under a global output limit. Apply [query semantics](08-queries.md). Do not advertise global ordering or a distributed cursor.
6. Share a deadline and bound sources, total RPC attempts and response volume as well as work per server. Limit retries so one unavailable source cannot consume the whole budget.
7. Keep this capability read-only. Independent mutations target a specific resource or server. Multi-server mutation workflows belong to consumers.
8. Preserve these boundaries now and defer implementing aggregation until there is a concrete multi-server need.

**Boundary check.** A returns 20 of 100 matches, B returns all 15, C times out. Report 35 rows, partial coverage and has_more=true because A has more. Omit the overall total. If A is exhausted and C remains unknown, omit has_more unless another source proves more rows exist.
