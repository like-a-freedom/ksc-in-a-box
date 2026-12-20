# Independent review of the standalone read profile

18 December 2026 · Design review · All ten findings resolved at design level

**Proceed with a restricted read prototype. Hold release.** Start with a controlled TLS peer, a restricted KSC account and a group containing both direct and nested devices. The findings below describe the reviewed draft. Line numbers refer to that revision.

Two reviewers independently examined KSC session and scope handling, and Go and HTTP contract consistency. I cross-checked their findings against the drafts, ran schema and Go decoding probes and reviewed the [recorded lab evidence](standalone-validation.md). No adapter implementation was available. No live KSC tests were repeated. The [earlier review](technical-review.md) and [release gates](quality-and-release.md) still apply. The accepted [regression checks](quality-and-release.md#review-regression-checks) track implementation evidence.

## Decision

Technical design closed on 18 December 2026. Adopt the primary-only [client contract](client-contract.md), [strict decoding](rest-conventions.md#decoding-requests), [authorized coverage](device-search-http.md#work-and-result-bounds), [session and cleanup rules](ksc-transport.md#deadlines-and-recovery), [file checks](operations.md#secret-checks-at-startup) and corrected [Go surface](public-api.md). Preserve targeted [value constraints](device-search-http.md#field-discovery). Include [child navigation](resource-references.md#child-group-release-gate) in the first release if verified. The root-only preview is the fallback. No implementation or release gate is waived.

## Decisions for the first implementation

### 1. High · Apply current authority to the entire result

The [client contract](client-contract.md) lines 61–66 and 104 describe an intent check and a denied lookup with no target read. A [device reference](resource-references.md) deliberately excludes mutable group membership. The [execution sequence](go-design.md) lines 50–54 requires visibility checks after resolution. The contract does not explain how a host policy receives the current group when the reference alone cannot supply it.

Separate denial on known intent (zero RPCs) from denial after a bounded identity and scope read. Where policy depends on current membership, evaluate it on the resolved facts before disclosure. If those facts cannot be established, deny access. Keep delegated use disabled until the host can enforce this rule.

Apply the same rule to [search coverage](device-search-http.md). A native count or extra row can establish more matches only within the caller's authorized scope. Otherwise even a page containing only permitted devices could reveal a hidden device through `has_more`. Require equivalent native visibility or independently authorized evidence. Reject inconsistent scope. Never scan further to compensate.

**Test** with a constant key, generation and session. Move a visible device into a denied group and reuse its reference. Expect the same public 404 as for an invisible record. At limit one, compare a sole visible match with the same match plus a hidden record under native filtering. The public page must be equivalent. Inject a wrong-owner row separately and verify safe rejection.

### 2. High · Decide whether a named virtual server is supported

[Client configuration](client-contract.md) line 32 allows selecting a virtual server. [Reference ownership](resource-references.md) lines 35 and 45 requires a stable scope for the MAC and defers virtual-server support. Selecting one server differs from traversing several, but the draft does not establish how the configured name binds to a verified UID.

For the first profile accept only the server's own context. Reject a nonempty `VirtualServer` at construction, before credential lookup or network activity. Exercise this through both host configuration and direct Go construction. Revisit after a test covering rename and name reuse under different UIDs.

### 3. Medium · Make the HTTP decoder agree with the schema

[Search](openapi.yaml) lines 138–160 closes the object. A local probe using a tagged Go struct, one [encoding/json Decode](https://pkg.go.dev/encoding/json#Decoder.Decode) and DisallowUnknownFields produced the following results.

| Input | Probe result | Required contract check |
| --- | --- | --- |
| `{"group":"grp_a","GROUP":"grp_b"}` | Accepted, group became grp_b | Reject unknown case variants at every depth |
| `{"group":"grp_a"} {"limit":2}` | First value accepted | Require exactly one value and EOF after whitespace |
| `{"group":"grp_a","limit":1.0}` | Rejected by Go int | Schema accepts integral numbers. Normalize exact in-range integers without rounding or document a narrower wire rule |

The group strings exercise syntax only. Include duplicate keys after escape decoding and nested filter keys. Use the same parsed values for policy and dispatch. Invalid bodies must never reach KSC. These are fixture requirements for the handwritten handler. No runtime schema engine is necessary.

## Before publishing the standalone profile

| Priority | Finding and consequence | Minimal change and acceptance test |
| --- | --- | --- |
| Medium | [Lazy login](ksc-transport.md) suppresses retries inside one operation. Subsequent requests could repeatedly submit a rejected configured password. KSC documents [account lockout](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00351.html). | Remember a definitive configured credential rejection until client replacement. Keep MFA challenges, transport failures and operation denials distinct. Simulate sequential and queued requests against a fake peer and expect one login attempt. |
| Medium | [Setup](operations.md) specifies private files at initialization. Replacement files and mounted secrets can have different permissions at startup. | Specify accepted local and container permissions. Before listening, reject a broadly readable secret and accept a supported read-only mount accessible to the runtime UID. Handle public CA material separately. |
| Medium | [Cleanup](ksc-transport.md) has a separate deadline but cumulative RPC and byte limits across phases. An accessor could arrive on the final allowed RPC. | Reserve a finite cleanup allowance for calls and bytes as well as time. Exhaust ordinary work, cancel and initiate shutdown. Verify bounded release before session close and independent reporting of failure. |
| Medium | The [Go example](public-api.md) uses StatusIs. The [enabled predicate](device-search-http.md) is display_name equality only. | Show an enabled query. Run the example through the same catalog as HTTP and compare results. Label future predicates and continuation support explicitly. |
| Medium | [Discovery](public-api.md) promises value validation from a field definition. [FieldPage](openapi.yaml) lines 278–283 omits the restrictions on wildcard and control characters. | For the small catalog, document discovery as capability discovery and keep Search authoritative. For dynamic validation, expose restrictions on demand from the same catalog. Compare a literal name, a wildcard and a NUL against Search. |
| Low | [Get](public-api.md) returns a device and error. The [device type](resource-model.md) has no warning channel. | Identify which reads acquire temporary resources. For a direct read without a handle, keep later session-close diagnostics on Close. Test that shutdown failure cannot erase an earlier confirmed result. |
| Low | Schema validation accepted a page with returned 1 and no items, an embedded partial error with its own status, and a 422 problem with status 500. These violate [HTTP semantics](rest-conventions.md). | Add negative fixtures to the existing semantic checks. Assert item count, absence of nested status and equality of problem and HTTP status. |

## What a successful search proves

Only [two root roles](resource-references.md) can issue group references. [Search](device-search-http.md) reads direct members only. An installation with devices exclusively in child groups can return two empty, complete results. A caller has no supported path to those devices through discovery. A full page also offers no way to resume.

Treat the first release as a **root-only preview**. State this in the operation descriptions and quickstart. Demonstrate an empty root with a populated child and a mixed root in the lab. If ordinary deployments require child access, prioritize bounded child-group discovery after verifying group identity and reuse. Keep recursion and exhaustive inventory outside this slice.

The review found no reason to introduce a cursor store, additional service, general retry framework or telemetry backend. Retain the [standalone diagnostics](observability.md) and test redaction on all rejection and cleanup paths above.
