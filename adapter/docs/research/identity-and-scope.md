# Server, virtual-server and authorization scope

17 December 2026. Documentation review of KSC 17. Target deployment is Linux. Entry points: [class list](https://support.kaspersky.com/help/KSC/17/KSCAPI/annotated.html) and [protocol](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html). No live environment was accessed.

## Documented

**Identifiers.** `GetHostInfo.strHostName` is a unique server-generated string (`KLHST_WKS_HOSTNAME`), explicitly distinct from DNS, FQDN and NetBIOS names. The page does not define global uniqueness or durability ([GetHostInfo](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_afb095972ee21b8b59b8da9d653c436eb.html)). Group operations take integer identifiers. Group lookup by name also requires a parent identifier ([HostGroup](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560.html)). Virtual-server management uses integer `lVServer`, supports movement between parent groups, and exposes ACL operations ([VServers](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00647.html)).

**Selection and visibility.** Authentication supplies the virtual-server name through `X-KSC-VServer`. Explicit sessions authenticate once and subsequently use `X-KSC-Session`. Their identifiers can be reused across TCP connections. Gateway calls cannot overlap. Basic authentication distinguishes internal users and domain accounts ([authentication](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html)). Search restriction `KLGRP_FIND_FROM_CUR_VS_ONLY=true` selects the current server for both host searches and [FindGroups](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_af4a453a1e5974f5b0ad7c439973689d2.html). False or omission includes all accessible virtual servers. Secondary-server depth (`KLSRVH_SLAVE_REC_DEPTH`) defaults to zero and applies to `FindHostsAsync` and `FindGroups`. [SrvView::ResetIterator](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00634_ae1e73fa1199127de4cd8dd9a0059b729.html) supports `TOP_N` and `NEED_ONLY_COUNT` but defines no universal virtual-server restriction flag. Retrieving a secondary host's information requires a direct or gateway connection to that server ([search attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00004.html)).

**Routing and lifetime.** Gateway preparation yields a one-time authentication key (`KSCGW`). A newly authenticated gateway session routes every call to its target (secondary Administration Server or Network Agent), even though its HTTP endpoint remains the entry server. Routes may traverse multiple secondary servers ([gateway connections](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00506.html)). A session represents the current security context. Ending it closes its gateway connection ([Session](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00622.html)).

## Inferred contract implications

Keep object identity separate from authorization: qualify native host/group identifiers with the owning server and explicit virtual-server context. Retain the effective authorization context separately for session reuse and result visibility. A shared endpoint alone cannot identify the target. Reuse sessions only within the same target, virtual-server and authorization context. These are conservative integration proposals, not documented KSC uniqueness guarantees. Cross-server search results need owner provenance before follow-up operations.

## Unknown / validation required

The reviewed sources do not guarantee identifier stability after host reinstallation, migration, deletion/recreation, backup restoration or server replacement. Nor do they establish collision freedom across independent or virtual servers. Verify these cases before promising durable references. Test ACL changes during an existing session, principal isolation, virtual-server renames and deletion, effective authority across `KSCGW` gateway hops (which pass no secondary credentials), and per-view `SrvView` virtual-server isolation on the actual Linux build. `FindHosts` contradicts itself: its introduction claims hierarchy search, while its note directs hierarchy searches to `FindHostsAsync`. Use the latter provisionally and validate ([FindHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a04beb606f905303019a2ec3222d77698.html)). Direct Network Agent gateway targets (`Nag*`) remain out of scope unless added separately.

## Observed

The later [standalone identity check](../standalone-validation.md#identity-round-trip) covers two records across fresh sessions. Isolation and long-term durability remain open.

The [child-group experiment](../standalone-validation.md#child-group-identity) found a creation-time collision and different visibility for direct lookup and search. See the [release decision](../resource-references.md#child-group-release-gate).

The [26 December 2026 group CRUD checks](../standalone-validation.md#hostgroup-crud-wire-format-and-child-group-identity-gate) confirmed idempotent `AddGroup` on duplicate names under the same parent, monotonic IDs across delete/recreate (`28 -> 30 -> 31 -> 32`), and absence of any GUID/UUID in `GetGroupInfoEx`. Non-reuse across restarts and restores remains unproven.

## Identifier availability in search results

**Documented.** The [host](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00012.html) and [group](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00006.html) attribute lists expose the secondary server display name (`KLSRVH_SRV_DN`) and virtual server ID and display name (`KLVSRV_ID`, `KLVSRV_DN`) through search. The [virtual server reference](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00021.html) separately defines a globally unique string, `KLVSRV_UID`. [ServerHierarchy](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00618.html) addresses a secondary server by an integer when requesting its attributes.

**Unknown.** Can a caller with search permissions reliably map every returned row to an unambiguous target without additional privileges? Test duplicate secondary server display names and restricted access to virtual server metadata. A globally unique virtual server ID alone does not establish a durable host or group identity.

**Documented.** [Secondary server attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00026.html) distinguish the server ID (`KLSRVH_SRV_ID`), instance ID (`KLSRVH_SRV_INST_ID`), host identity (`KLSRVH_SRV_HOST_GUID`) and display name (`KLSRVH_SRV_DN`).

**Unknown.** The field list does not guarantee global uniqueness or persistence of the instance ID across re-registration, restore or replacement. Compare direct and gateway observations before treating routes as equivalent.
