# Event delivery and resumption

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 08

## Question

What ordering, duplicate, gap and retention behavior can a reader rely on when polling stops and resumes under a different session? Define how lost continuity is reported.

## Answer

1. Reuse [bounded queries](08-queries.md) for historical search and incremental reads. Keep connection notifications a separate optional capability. Verify polling semantics before enabling subscriptions because the [KSC references disagree](../../../docs/research/events.md).
2. Consumers own scheduling, storage and downstream processing. The integration handles protocol polling and cleanup while a subscription is active. No broker, background collector or persistent checkpoint store.
3. Preserve source, reference, machine-readable type, severity, publication and registration times, related resources, description and available product attributes. Keep timestamps distinct and use localized descriptions for display.
4. Return a proposed next checkpoint with a batch. Consumers persist it after processing. Bind it to the source, scope, filter and processed position. Verify ordering, late arrivals and database changes before relying on event_db_id. Recheck access on resumption.
5. A continuation traverses a query result. A checkpoint starts a later incremental read and should be independent of the original session where supported.
6. Preserve identifiers for consumer deduplication. Repeats are possible. Promise neither exactly-once nor gap-free delivery. A numeric gap alone proves no loss.
7. Report detected discontinuity or unverifiable continuity explicitly. Never silently jump to the present. The consumer may choose an available position, a time window or a fresh start.
8. Keep KSC semantics and [product extensions](05-values.md). Leave external schema conversions to consumers.

**Boundary check.** After a disconnect, resume under a new authorized session only when the checkpoint still applies. Test expired retention, changed visibility and a late record. A successful notification poll alone cannot establish complete historical coverage.
