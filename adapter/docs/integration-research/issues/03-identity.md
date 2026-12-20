# Resource identity and authority

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 01

## Question

How does a caller identify a resource across independent, subordinate and virtual servers? Distinguish object identity, route and current authority. Test two users and two groups with the same local ID on different servers.

## Answer

Agreed design constraints based on the [scope evidence](../../../docs/research/identity-and-scope.md). No live behavior was verified.

1. Qualify the native key by resource type, owning Administration Server and virtual server where applicable. Group 42 on A and group 42 on B are distinct even if their names match.
2. Keep identity independent of route and authority. Reaching A directly or through a gateway addresses the same group when the target is verified. Changing the endpoint alone does not change identity.
3. The integration resolves routes. If ownership is ambiguous, mark the result as unresolved or return an explicit error. Never guess a target for a mutation.
4. Default searches to the current server context. Expanding to accessible virtual servers, a hierarchy or selected servers requires an explicit request.
5. Return an opaque resource reference alongside readable type, name and origin metadata. Consumers pass it back unchanged. Display names are unsuitable as routing keys. Opacity alone requires no persistent registry.
6. Limit continuity to the KSC object's lifetime and the guarantees of its native key. Preserve references across renames and group moves where identity persists. Do not infer continuity after migration, reinstallation or recreation from a matching name.
7. KSC governs its own permissions. Distinguish the initiator from the effective KSC account. Consumers may restrict access further. Two users can refer to the same group, but the second user gains no rights, session or cached data from the first user's reference. A shared service account alone cannot establish the initiator's individual KSC rights.
8. Keep independent-server aggregation separate from single-server operations. It owns request distribution, merging, provenance and partial failures.

**Unknown.** Durable server keys, mapping search results under restricted permissions and detection of reused native keys need verification. Until those checks succeed, the contract cannot promise durable references across infrastructure changes.
