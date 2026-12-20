# Field presence and settings changes in KSC 17

## Documented

- [Host attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00012.html) says the component version may be absent when a component is uninstalled. Some server attributes are available only in search results.
- The [policy format](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00110.html) describes values, mandatory flags and inherited locks on both containers and individual settings. Lock metadata can identify the source policy and group. Check applicability per product.
- Effective host settings also depend on conditional [policy profiles](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00113.html) ([PolicyProfiles::GetEffectivePolicyContents](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00606.html)) and [array concatenation](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00111.html) (`KLPRSS_ValConcatArray`, `KLPRSS_ValConcatItemName`), which merges array entries across parent/child policies and base policy plus active profiles.
- [Sensitive data protection](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00430.html) stores passwords and secret keys inside policies, tasks and host settings as server-key or host-key encrypted `paramBinary` values via [DataProtectionApi](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00542.html) or `Tasks::ProtectPassword`.
- [Policy::GetPolicyContents](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00605_a4a57d1932596b986720ed45bf4bd464a.html), [SsContents::Ss_ApplyAsync](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00635_a7f0ba0d3757426a4fefc06856ca817b0.html) (`KLEXTAUD_OBJ_REVISION`), [ExtAud](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00549.html) and [Policy::RevertPolicyToRevision](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00605_ae97da97c2fcb246b9814af52b9726fce.html) expose policy revision numbers.
- The [KLOAPI type table](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) specifies that typed values inside a `params` container cannot be `null` (only top-level method parameters or empty containers may be `null`).
- For sections handled by [SsContents](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00635.html), [Ss_Update](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00635_a27c14d0ba27165a54af6b31375165cc3.html) requires existing variables. [Ss_Replace](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00635_a9e754af3e1214d97c643df8891e79083.html) adds or updates supplied variables. [Ss_Clear](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00635_ad003c11073306252605ae6b678c57e2d.html) replaces section contents. [Ss_Delete](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00635_a28137b047f3621e9b27e58313999c51d.html) removes named variables. [Ss_Apply](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00635_ad9c3cb8c8155b0fa9746adf057adbbe7.html) and `Ss_ApplyAsync` persist staged changes, and `Ss_Release` closes the handle.

## Inferred

An omitted field alone cannot explain its absence. A projected read is insufficient input for section replacement. The method name alone cannot establish update semantics.

## Unknown

Do updates to a nested container retain unmentioned siblings, inherited lock metadata, array concatenation keys (`KLPRSS_ValConcatArray`, `KLPRSS_ValConcatItemName`) and untouched encrypted secret blobs? For each supported policy format, change one setting on a disposable policy with a known sibling, an unrecognized attribute, a parent lock, an active policy profile, a concatenated array and a protected secret. Compare the saved tree, `KLEXTAUD_OBJ_REVISION` and effective host settings (`GetEffectivePolicyContents`) separately. Check concurrent changes before relying on read-modify-write. No live observations.

## Field capabilities by operation

**Documented.** [FindHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a04beb606f905303019a2ec3222d77698.html) takes separate filter, return and ordering arguments. [Host search-only attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00014.html) lists `KLHST_WKS_PRODUCT_ID` as a search-only string of up to 64 characters combining product and version. [Host attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00012.html) lists `KLVSRV_ID` as read-only and available to query only during host search.

**Inferred.** Evidence for a search predicate alone does not establish that the same field can be returned or sorted. Evidence that search results can include a field does not establish availability in a direct lookup.

**Documented filtering.** [Search filter syntax](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00002.html) supports Boolean composition and treats wildcard characters in quoted equality values as patterns. Literal equality requires special care. [Performance guidance](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00001.html) recommends selective predicates, few projected columns and sorting only where useful. See [collection lifetimes](resource-lifetimes.md) for range semantics. The reviewed methods do not establish immutable snapshots or a stable default order across searches.
