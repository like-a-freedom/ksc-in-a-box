# Resource references across requests

19 December 2026 · Standalone read profile · [REST conventions](rest-conventions.md)

## What a reference names

Search accepts group references and issues device references. Direct lookup accepts a device reference and rechecks identity and scope.

A device reference addresses a KSC record within one configured Administration Server and virtual-server context. It makes no claim about the physical machine. A root reference addresses a role in that same context. The baseline has two root roles. Child references require the release gate below.

| Resource | Selector | Resolution on a fresh instance |
| --- | --- | --- |
| Managed root | managed | Call `HostGroup.GroupIdGroups` and check current access |
| Unassigned root | unassigned | Call `HostGroup.GroupIdUnassigned` and check current access |
| Device with a Network Agent | Exact `KLHST_WKS_HOSTNAME` and observed `KLHST_INSTANCEID` | Direct lookup calls `HostGroup.GetHostInfo` by server-generated host key. Compare both values and scope before returning data. |

Fetch identity fields internally even under narrow projection. Recheck current group authorization after a move. Never search by the old name, DNS address or previous group to recover a missing object. A changed agent ID invalidates a prior reference even if the host key survived. This conservative rule may require rediscovery after reinstall. If a row lacks a usable identity witness, return permitted data with `unresolved` and omit `ref`. The prototype therefore cannot target agentless records yet.

## Decision for the single-operator prototype

Use one deterministic HMAC-SHA-256 reference per selector and scope. No encryption or lookup table. This assumes the trusted operator may see both technical identifiers. Opaque means clients must not interpret the encoding. Anyone who receives the string can decode its contents. Treat references as inventory data. Redact raw paths, query bodies and references in access logs, tracing and errors. Do not send references to a model or another consumer prohibited from seeing those IDs. Revisit confidentiality before expanding that boundary.

| Option | Benefit | Cost or limitation |
| --- | --- | --- |
| Plain typed selector | Stable and no secret to manage | A caller can edit scope or substitute a new agent ID. Cannot verify that the adapter issued this exact binding. |
| Selector plus HMAC | Stable, reversible and verifiable before a KSC lookup | Requires a persistent secret and reveals the selector |
| Randomized AES-GCM | Hides identifiers and detects edits | Repeated reads produce different strings. Requires key and nonce lifecycle management. |
| Digest alone | Stable and hides the selector | Cannot recover the host key for direct lookup without an index or scan |

The reason to keep a MAC is to reject modified bindings before dispatch. It does not prevent substitution of another valid reference. Apply [object-level authorization](https://owasp.org/API-Security/editions/2023/en/0xa1-broken-object-level-authorization/) every time. Never use a reference alone as a cache key for authorized results. If a later consumer needs confidential selectors, reassess that requirement before release. Do not add a second ID, pluggable cryptography or a reference store now.

## Encoding and ownership

The domain defines a root role or device identity. The KSC adapter resolves it and verifies current ownership. One internal codec handles representation for all transports. The host provides authority, configured scope and a persistent 32-byte random MAC key independent of login credentials. No key is generated on process start.

1. Use a typed format prefix such as `dev_1_` or `grp_1_`. Encode the selector as a compact JSON array of exact UTF-8 strings in fixed order, using Go json.Marshal with no trailing newline. Use one role for a root and host key followed by agent ID for a device. Reject empty identifiers and invalid UTF-8. Exclude display name, mutable group membership, timestamps and session state.
2. Compute [HMAC-SHA-256](https://pkg.go.dev/crypto/hmac) over the same canonical JSON encoding of the array containing prefix, configured target generation, the fixed scope string `primary` for this profile and the selector elements in order. Take scope from trusted configuration. Append the full 32-byte tag to the selector bytes and encode the combined bytes as unpadded base64url after the prefix.
3. Enforce the 1024-character limit before decoding. Validate prefix, canonical base64url, tag length, exact selector shape and canonical re-encoding. Compare tags with hmac.Equal before KSC dispatch. Reject malformed or wrong-kind input with 422. Return the same 404 for invalid tags, stale records and invisible resources. Preserve upstream outages as failures.
4. After verification, resolve only through the configured route. Recheck the live selector, scope and permissions. Return an unresolved row when the adapter cannot issue a valid reference. Never truncate identifiers.

Within the same target generation, scope, selector, format and key, repeated reads produce the same reference across processes. Clients may deduplicate those rows by exact equality. Different strings do not prove distinct machines. Rotating the MAC key invalidates outstanding references and requires rediscovery. Rotating an operator credential does not. Keep format version independent of REST major.

## Target changes and limits

Bind a configured target generation to one installation and one verified TLS route. Change it before serving a restored, cloned or replaced installation. An operator must fence the old configuration during cutover. A configuration copied together with a clone cannot detect the clone by itself. A replayed pair of identical host and agent keys is also indistinguishable. Do not promise durable references across these events or use this evidence to enable writes.

Start with the configured primary context, current virtual server only and no secondary traversal. Missing scope evidence is distinct from numeric zero. For future virtual servers, resolve the verified owner and virtual-server UID independently of display names. For a secondary, establish the owning server before issuing a reference and verify the same owner after gateway resolution. Never fall back to the primary. Keep both expansions disabled until the [scope checks](research/identity-and-scope.md) pass.

## Child group release gate

**First profile decision.** The [standalone experiment](standalone-validation.md#child-group-identity) did not establish a durable selector. Keep child discovery disabled. Reopen this decision only with new identity and authorization evidence. Require a native group key and an independent immutable identity witness or a demonstrated non-reusable native UID. Never bind by path, display name, parent or a recyclable numeric ID alone. Record the verified fields and canonical string representation for the tested build before enabling the codec. Use `HostGroup.FindGroups` with `KLGRP_FIND_FROM_CUR_VS_ONLY=true`, `KLSRVH_SLAVE_REC_DEPTH=0`, a parent-ID filter and bounded `ChunkAccessor` traversal with explicit release (note that `FindGroups` has no server-side row cap; fall back to `HostGroup.GetSubgroups` only if `FindGroups` lacks required fields and responses remain strictly bounded by `MaxBytes`). Use the same group prefix and MAC with selector array `["child", key, witness]` or `["child", uid]` according to that evidence. Enable only the proven form. Reject child selectors before lookup in the baseline.

1. In a disposable hierarchy exercise empty and mixed roots, a grandchild and duplicate labels under different parents. Verify direct enumeration, bounded reads, stable references across fresh sessions and process restarts, and a bounded direct lookup with no tree scan.
2. Rename and move a child. Verify identity survives while current parent and permissions are rechecked on every use. Test restricted accounts, revoked rights and a move outside authority with unchanged key and generation.
3. Delete and recreate a group under the same name. Require stale references to fail. Exercise recycled keys with a controlled peer and establish the witness semantics independently on the supported build. Absence of observed reuse alone proves nothing.
4. Save sanitized evidence in [standalone validation](standalone-validation.md). If any check is inconclusive, ship only the baseline and disclose the root-only limitation. Never substitute recursive search.

## Evidence and remaining checks

The [native round trip](standalone-validation.md#identity-round-trip) tested KSC keys across sessions. The earlier AES-GCM experiment only established feasibility of the discarded option. A temporary Go probe with synthetic data tested deterministic issuance across processes and tag changes for different selectors, kinds, keys and scopes. The [reference tests](../references_test.go) cover the root and device formats. The [two-reader image test](standalone-validation.md#two-readers-on-the-candidate-images) covers root authorization with an unchanged key and generation.

Before publication, repeat its identity checks across adapter restarts. Test a moved record with lost access, reinstall, deletion and recreation, recycled keys, missing identity fields and target replacement. Confirm that neither a stale reference nor a changed permission can disclose another record.
