# Field catalog coverage and authority

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 05

## Question

Which evidence establishes that a field can be read, changed, filtered or sorted for a given resource, operation, product and version? Decide how consumers discover conditional or unknown support, how sensitivity limits discovery and how conflicting metadata is handled. Test a search-only attribute and a product extension unknown to the integration.

## Answer

1. Describe domain fields declaratively, including type and independently supported operations. Keep descriptions local to the capabilities they describe. No metadata service, separate database or synchronization process.
2. Share a field definition across query construction, validation, conversion, discovery and documentation. Adapters own native mappings. Leave the implementation mechanism open.
3. Add fields as the integration supports them. Follow [domain value rules](05-values.md) for unknown product extensions. Receiving an unknown field does not register it as queryable or writable.
4. Distinguish supported, unsupported, conditional and unknown per operation. State applicable conditions only where needed. Do not generate queries or mutations based on unconfirmed capabilities.
5. Distinguish integration support, target server support and current authorization. KSC enforces permissions. Avoid routine per-field permission probes.
6. Apply the [map evidence categories](../map.md). Record conflicting observations against the tested build and conditions. Limit conclusions to that scope and restrict unsafe changes.
7. Offer programmatic discovery of supported resources, fields, operators, changes and restrictions. Restrict sensitive metadata. Consumers can request relevant details on demand.

**Boundary check.** The [field evidence](../../../docs/research/data-and-settings.md) distinguishes a search predicate from a returnable field and search results from direct reads. Require independent evidence for sorting. An unknown product setting remains uninterpreted until its meaning and supported operations are established.

### Required progressive disclosure

The shared catalog must support selective discovery. A future MCP consumer must be able to start with a compact capability overview, narrow by resource and operation, and request only relevant field definitions, operators and constraints. A caller that already knows valid fields can query directly. Keep the delivery mechanism open for MCP design.

**Acceptance check.** Starting without a field dictionary, discover how to filter devices by product and request a display name. Verify the query can be constructed without loading the complete catalog, unrelated product schemas or native KSC syntax. Adding unrelated product fields must not expand the initial tool definitions or a targeted field response. Apply visibility rules at every step.
