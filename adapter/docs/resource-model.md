# Public resource model

18 December 2026 · Round 3 proposal · [Public API](public-api.md)

## 1. Concrete snapshots

Search returns Device. DisplayName, FQDN, Status and LastSeen form the default projection. Direct lookup returns the same type. Keep resource-specific structs and compose shared values only where the meaning matches. Avoid a universal resource interface.

```go
type Device struct {
	Ref         *DeviceRef
	Origin      Origin
	Unresolved  string
	DisplayName *string
	FQDN        *string
	Status      *DeviceStatus
	LastSeen    *time.Time
	Issues      []FieldIssue
}
```

A `Group *GroupRef` relationship field is deferred from the first read profile until child group identity is verified, so a root-only deployment never needs to mint an unsupported child reference.

## 2. Identity

Return either a resolved reference or a safe reason for unresolved ownership. Origin provides readable provenance. An unresolved row remains useful for display. It cannot be passed to a targeted operation. Parse and validate opaque text references at the library boundary. Reject zero values and wrong resource types.

## 3. Presence

A non-nil pointer preserves a present zero, false or empty value. A nil pointer with no issue means unrequested on a successfully decoded row. Every requested field without a value must have a sparse FieldIssue naming the field and the best evidenced reason. Use unknown if omitted without explanation. Record confirmed absence, explicit null, unsupported, forbidden and unavailable only with evidence. Identity resolution has its own reason. The issues list contains no native payloads.

## 4. Status and time

The [verified mapping](standalone-validation.md#device-search) follows [KSC host statuses](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00287.html) (0 OK, 1 critical, 2 warning).

Represent known statuses with named constants. Preserve unrecognized native codes in DeviceStatus with an explicit unknown classification. Never coerce unknown to healthy. For flags keep unknown bits during unrelated edits. Use time.Time for instants with known time basis. LastSeen (HTTP last_seen) means the last time the device was visible to its owning KSC server. It does not imply user activity or current connectivity. It cannot establish when an incident occurred.

## 5. Relationships

Return typed references by default when requested. Resolve details explicitly under the current authority. No lazy network calls from getters, formatting or serialization. Listing 50 devices must not imply 50 group lookups.

## 6. Extensions

Expose known product properties through typed, opt-in projections when a concrete resource needs them. Keep unrecognized native data inside the adapter. Gate diagnostic inspection separately and redact protected values. No public raw data map. A new product field must leave unrelated discovery results unchanged.

## 7. Changes

Read models are snapshots. Mutating a local Device has no server effect. A write accepts a separate explicit request. Preserve untouched unknown fields and distinguish configured and effective policy values. Never reconstruct a full policy from a projection.

## 8. Consumer contract

The adapter owns domain semantics. Consumers own wire formats, presentation and context budgets. Use the same field identifiers for projection, discovery and FieldIssue. Verify that a direct Go caller and a future MCP handler can distinguish a present empty FQDN, an unrequested FQDN and a requested FQDN with unknown availability. Also test duplicate names across servers, unresolved ownership and an unfamiliar status code.
