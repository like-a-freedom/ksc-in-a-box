# Ownership of a resource operation

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey

## Question

Where does one operation end and a workflow begin? Assign validation, translation, orchestration, cleanup and presentation by reason to change. Check that changing KSC paging or an MCP response budget affects only its owner.

## Answer

Agreed design principles. These describe logical responsibilities and leave packaging and implementation open.

### Ownership and dependencies

| Responsibility | Reason to change |
| --- | --- |
| Transport | Request delivery and connection behavior |
| Protocol | RPC signatures, wire values, serialization checks and native error decoding |
| Authentication | Credentials, authorization context and session lifecycle |
| Routing | Target resolution and topology |
| Resource lifecycle | Collection acquisition, traversal, release and action tracking |
| Domain model | Resource meaning, relationships, valid values and invariants |
| Operations | Preconditions, coordination, verification and observable outcomes |
| Aggregation | Distribution, provenance, merging and partial failures across servers |

Consumers depend on the integration contract. Operations use domain concepts and declare the capabilities they require. KSC adapters implement those capabilities. The domain has no dependency on RPC types, transport or consumer interfaces. Group public capabilities by subject, such as devices, groups, policies and tasks. Share paging and other mechanics internally.

### Rules for classifying a change

- A resource operation has one defined outcome even when several calls are needed. Updating a policy and checking the saved settings can be one operation. Choosing which vulnerable devices to remediate is a consumer workflow. One logical outcome implies no transaction guarantee.
- Consumers check input syntax and interaction rules. Domain rules validate values. Operations validate applicability. Adapters check wire constraints. KSC enforces its permissions. A separate access policy can impose additional restrictions.
- The integration owns field selection, filtering, sorting, limits, paging, streaming and completeness semantics. Consumers choose the volume and presentation, including summarization. A new KSC range convention changes the adapter. A smaller model context changes the consumer's request or rendering. Neither change alters the domain.
- Separate capabilities by consumer need. Device lookup, search, inventory and management can evolve independently. A read-only consumer needs no mutation contract. This separation complements server authorization. Split interfaces only where consumers have distinct needs.
- Isolate version differences in adapters. Declare supported capabilities and distinguish unsupported operations from access denial. Only KSC 17 Linux is in scope. Keep shared concepts in the core, product-specific meanings in typed extensions and preserve uninterpreted data separately.
