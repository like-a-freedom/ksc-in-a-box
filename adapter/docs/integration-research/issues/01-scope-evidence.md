# Server scope and object identifiers in KSC 17

Type: research
Label: wayfinder:research
Status: resolved
Assignee: solovey

## Question

What does the official reference establish about server, virtual server, gateway and user scope for host and group identifiers and session reuse? Identify stability and isolation gaps.

## Answer

A gateway endpoint can address different targets, and searches can span visible virtual servers. Separate route, owner and authority in the identity discussion. Global uniqueness remains unverified. Test synchronous hierarchy search because the reference contradicts itself.

[Evidence and unresolved checks](../../../docs/research/identity-and-scope.md)
