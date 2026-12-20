# Bounded reads and continuation

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 05, 07, 16

## Question

What can a query promise about filtering, projection, ordering, consistency, cost, truncation and continuation? Test concurrent edits during a 100,000-device query and an expired reference.

## Answer

1. Use one structured domain query for filters, fields, sort and limit. Validate through the [field catalog](16-catalog.md). Keep native syntax internal. See [engineering practice and tradeoffs](../../../docs/research/query-design.md).
2. Support Boolean composition, comparison, string, membership and flag predicates per field. Require proven equivalent translations, including missing values. Distinguish literal strings from patterns.
3. Filter on KSC. Reject unsupported predicates before execution. Never silently broaden the search or fetch everything to filter locally.
4. Use a minimal resource-specific projection and explicit detail. Fetch additional internal identity fields only as needed. Validate device defaults against the [role checks](../../../docs/research/query-design.md#agent-evaluation-proposals).
5. Offer bounded reads and explicit streaming within one owned collection. Issue opaque cross-call continuations only where supported. No global cursor store.
6. Prefer deterministic ordering for pagination where supported. A single collection carries no assumed snapshot guarantee. Disclose possible gaps and duplicates on repeated searches. Keyset traversal requires verified ordering and comparisons. Report expired references without silently restarting.
7. Return items, returned count and [completeness](06-errors.md). Supply total only when reliable without an extra default request. Supply continuation only when usable. See the agreed has_more clarification below.
8. Bound default output, page size, filter complexity and elapsed time. Require explicit full enumeration. Measure thresholds on the target build. Apply controls to count and export too.
9. Support explicit counts where KSC can count without client enumeration. Release any created collection. Omit general analytics.

### Agreed refinements to validate

- Treat has_more as an optional Boolean for additional matching rows. Use a reliable same-collection count against the cumulative position or bounded lookahead. Omit when unknown. Never infer exhaustion from a short chunk. A continuation indicates resumability, while completeness also captures failed sources.
- Reject unscoped match-all searches before dispatch unless explicitly enumerating. Bound expanded predicates, requested fields, bytes, RPCs and concurrent work per target. Include retries in budgets. When overloaded, throttle further requests. Add a per-target circuit breaker for repeated transient failures only if needed. No automatic broad retries.
- Default to reference, display name, FQDN, status and last visibility where available. Validate sufficiency and cost against the six role checks.

**Boundary check.** During a 100,000-device export with tied sort values and concurrent changes, advance by actual rows, stop on no progress and report interruptions. A small page limit alone does not bound server work.
