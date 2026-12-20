# Domain values and product extensions

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 04

## Question

How should typed fields coexist with unknown product settings? Define missing, null, inaccessible and unrequested values and safe round trips when editing one policy field.

## Answer

Agreed contract semantics. See [field presence and settings evidence](../../../docs/research/data-and-settings.md) for documented behavior and unresolved nested update semantics. Field names and serialization remain open.

1. Normalize native attributes into domain names, typed values, named enumeration values, sets of flags and resource relationships. Keep native mappings in adapters. A native ID alone cannot serve as a scoped resource reference.
2. Distinguish present (including false, zero and empty values), explicit null, confirmed missing, unrequested, unavailable, forbidden, unsupported and unknown. Report a specific cause only with evidence. Omission alone cannot establish absence or denial. No per-field wrapper is required.
3. Compose resource-specific models around reference, origin and type. Each resource exposes only applicable capabilities.
4. Represent relationships by references and minimal readable metadata. Require explicit bounded expansion to control cycles, cost and disclosure.
5. Separate core fields, typed product extensions and uninterpreted data. Preserve available native names, types, values and nesting internally. Exclude uninterpreted data from ordinary results. Gate explicit access on authority and sensitivity.
6. Retain unknown enumeration codes and mask bits on reads without losing the containing object. Reject attempts to set unknown values by default. Preserve untouched unknown values when editing other fields.
7. Model configured and effective values independently, alongside mandatory status, parent locks, inheritance source and constraints where available. Do not infer the effective value without confirmed rules.
8. Read models describe observed state. Mutation requests express explicit intent to set, remove, reset, inherit, lock or unlock where supported. Omission means leave unchanged. A projected read cannot authorize replacement.
9. Prefer a targeted change. If a whole container is required, obtain complete state and protect untouched fields, metadata and concurrent changes. Refuse the edit when preservation cannot be established. Full replacement requires separate explicit intent.
10. Make field metadata discoverable, including type, allowed values, read and write support, filters, comparisons, sorting, product and version applicability, and sensitivity. Declared capability does not establish a caller's permission.

**Boundary check.** Editing a single policy value must preserve an unknown sibling and inherited lock metadata. If the adapter cannot establish that guarantee, reject before sending a destructive change. Verify stored and effective state separately.
