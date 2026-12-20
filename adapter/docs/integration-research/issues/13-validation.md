# Evidence required for contract guarantees

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 08, 09, 10, 11, 12, 15

## Question

Which guarantees can be specified from documentation and which require live checks? Map each critical unknown to a reproducible check, expected evidence and a conservative fallback across reads, actions, changes, events and transfers. Include the [progressive disclosure acceptance check](16-catalog.md#required-progressive-disclosure) in the contract review. Validate the [query refinements](08-queries.md#agreed-refinements-to-validate) with short pages, broad filters, resource budgets and the [six agent roles](../../../docs/research/query-design.md#agent-evaluation-proposals). Check [mutation safeguards](10-writes.md) with a direct caller that supplies no trusted approval. Carry the annotation checks into the future MCP review.

## Answer

The [validation strategy](../../../docs/validation-strategy.md) separates design review, contract tests, live verification and agent evaluation. Each unverified guarantee has a check and a conservative fallback. Measure limits on the target build. The design review closes this map. Runtime acceptance remains open.
