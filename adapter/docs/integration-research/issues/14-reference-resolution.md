# Resolving and validating resource references

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 03

## Question

What counts as sufficient evidence for a server key and a virtual server binding? Define safe behavior for missing owner metadata, duplicate display names, renamed servers, stale references and reused native IDs. Which live checks would justify stronger continuity guarantees?

## Answer

Apply [Resource identity and authority](03-identity.md) using the [available KSC identifiers](../../../docs/research/identity-and-scope.md).

- Use native keys and the configured connection context. Avoid a separate identity registry, generated per-object IDs and background synchronization.
- Make the opaque resource reference self-contained. Carry the owning server identity, optional virtual server identity, resource type and native key. Exclude credentials, session handles and routes. Validate the reference against the current caller's permitted targets.
- If ownership is ambiguous, return the readable data with a reason and omit the actionable reference. Never infer identity from display name, FQDN or IP. Distinguish an unavailable server from confirmed deletion. Reject identity mismatches.
- Prefer evidence already available from connection, search and operation results. Request additional evidence only when needed. Refuse a mutation if a stale or reused key could redirect it and the target cannot be established safely.
- References can cross calls, sessions and process runs while their identity remains valid and resolvable. A route change alone does not invalidate them. No automatic remapping or continuity guarantee after migration, restore or reinstallation.

**Validation pending.** Compare the candidate secondary server instance ID across direct and gateway access, rename, re-registration and restore. Check virtual server UID resolution with restricted permissions and test duplicate names and recycled local keys. No live evidence yet establishes durability.
