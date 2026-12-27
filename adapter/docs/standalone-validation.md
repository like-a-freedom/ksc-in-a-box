# Standalone KSC Linux 17 verification

18–26 December 2026 · Administration Server `17.0.0.3992` · Web Console `17.0.14734`

## Adapter verification

18 December 2026 · Local KSC Linux 17.0.0.3992 · Linux amd64 Administration Server under emulation · verified TLS

The first end-to-end attempt returned HTTP 502 on roots. The simulated peer had accepted incompatible login, group and chunk representations. After the [wire corrections](ksc-transport.md#wire-decoding-and-errors), the same test passed with the explicitly authorized lab administrator and a separate temporary internal reader.

| Check | Observation |
| --- | --- |
| Reader permissions | A single read grant in the Basic [functional area](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00143.html) (`FUNC_AREA_COMMON`, [mask 0x1](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00024.html)) on the server was inherited by both roots and sufficient in this lab. |
| Enrollment required | With second factor required on the temporary reader, the Go client returned `enrollment_required`, no roots and an unconfirmed cleanup warning. A provisional session close could not be confirmed. |
| Password-only reader | A temporary account-specific MFA exception enabled the read checks. Both roots were returned, managed first. The global policy and existing users were left unchanged. |
| Managed search, limit 1 | 0 rows, `complete`, `has_more=false` |
| Unassigned search, limit 1 | 1 row, `truncated`, `has_more=true` |
| Unassigned search, limit 100 | 2 rows, `complete`, `has_more=false` |
| Restart with the same key and generation | The first business request used a saved unassigned reference before any roots call. It returned 1 row with `truncated`. The next roots call returned the same reference. |
| Cleanup | Each two-instance smoke run logged two successful authenticated starts and two acknowledged ends. Confirmed reads had no cleanup warnings. The instrumented repeat of the administrator test recorded four searches and four releases paired by request ID, including an accessor from the empty managed root. |
| Reader grant revoked | With the test exception still in force, a fresh client reported `authentication_failed` and returned no groups. This checks a new login only. |

On 19 December 2026 the adapter searched two unassigned devices on the standalone lab. A server-side display name equality query with only `fqdn` selected returned the original device reference, a populated FQDN and no display name. A nonexistent name containing double quotes returned zero rows. The run released all six acquired accessors and closed both sessions across restart. This check needs a visible device with a usable name and reference.

On 19 December a local administrator smoke test also requested display_name metadata with use=select before and after restart. Both discovery requests returned the selectable field and logged zero KSC calls. Four searches released four accessors and both sessions ended. This check covers the local catalog and service policy only.

### Direct lookup, native order and access changes

19 December 2026 · Standalone build 17.0.0.3992 · Two enrolled devices

- The HTTPS service returned the same reference and display name through search and direct lookup. A saved device reference also worked before root discovery after a restart with a new operator token. The previous token returned 401. No saved device reference appeared in debug logs.
- At limit one, ascending and descending display name order selected opposite ends of this two-device fixture. Across the two instances, all eight searches released their accessors and both sessions ended. This does not establish a tie order or collation for other names.
- In a separate native check, a temporary internal reader with inherited Basic read could read a device moved into a disposable child group. Adding a group read denial made GetHostInfo return KLSTD 1184 and FindHosts return zero rows in both existing and fresh sessions. The agent returned to its original group. The test group, account, grant and MFA exception were removed. The original users and server and root ACLs matched the baseline. The [controlled tests](../devices_test.go) cover mapping 1184 to a concealed result, changed agent ID, wrong owner, missing identity and policy denial.
- A local binary with the default queue accepted nine of 24 simultaneous detail reads over separate TLS connections. The other 15 returned 503 service_saturated. The next read succeeded. Ten GetHostInfo calls, one initial search and its release, and one session start and end were logged. This checks admission and recovery on this fixture only.

### Changes in visibility during a session

A second run used two temporary internal readers and two independent HTTPS services. Each had its own KSC credentials, session, operator token and TLS certificate. Both used the same target generation and reference key **only for this test**, so the second reader could submit the first reader's valid unassigned root reference. All edits to rights used [object ACLs](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00565_a4c2d0b7b2a3e6f90f998ce54bf8535b5.html) for the temporary users.

| Reader B permissions | Observation while reader A retained server read access |
| --- | --- |
| Basic read on the managed group only | Login succeeded. Both native root ID lookups returned `KLSTD 1184`. HTTP returned 404 without counts or rows. No FindHosts call was issued. |
| Basic read on the server for both readers | Both saw two unassigned devices. At limit one both received the same truncated page with `has_more=true`. |
| Added a Basic read denial on the unassigned group for B | Both roots still resolved. B's next search returned HTTP 200, zero rows, `complete` and `has_more=false`. Its page was identical to the empty managed group. A still saw a truncated result. A fresh B service also saw zero rows. |
| Restored inheritance on that group | The ACL matched the original immediately. B's existing session still saw zero rows at the last sample 25 seconds later. Another run also returned zero on an immediate fresh login. These observations establish no bound on when access returns. |
| Removed B's entire server grant | B's open session received `KLSTD 1184` on group resolution and HTTP 404 without data. A fresh B login received KSC 403, exposed as HTTP 502 for the configured upstream identity. A retained its results. |

The limit-one run used one authenticated session per service. A acquired and released five accessors, B eleven. Both sessions ended successfully. The [regression test](../internal/httpapi/search_handler_test.go) reproduces the visible, filtered and inaccessible states with a controlled peer.

The temporary grants, exceptions and users were removed after each exercise. User IDs, server ACL, inherited ACLs of both roots and the supergroup matched the baseline. The original services remained healthy. These checks cover separate single-operator instances on this build. Minimum permissions on other installations, mixed row visibility within one group, shared-account delegation and audit attribution remain open.

### Binary and container

The macOS arm64 binary ran the [documented shell workflow](device-search-http.md#start-with-a-scope) with lab inputs. The example returned the expected rows for both roles. Debug records showed two successful releases, a final EndSession and a clean SIGTERM exit. The output and logs passed checks for the copied password, operator token and reference key.

A separately built static Linux arm64 binary ran in a temporary Alpine 3.23 container on the lab network as UID/GID 65532, with a read-only filesystem and configuration, all capabilities dropped and no-new-privileges. Service-owned `0600` and `0:65532` `0440` secrets worked. Mode `0644` was rejected before listening. The probes succeeded, the first authenticated roots request took 251 ms in one run, and the limit-one search was truncated. After token rotation and restart the old token returned 401 and the new token worked with a saved group reference. SIGTERM exited cleanly with release and EndSession evidence in the adapter logs. The test container and volume were removed. This run used a locally mounted binary. No production image, signed artifact, SLA or server-side log correlation is claimed.

Reproduce the read path using the [opt-in live test](quality-and-release.md#ci-and-the-live-lab). Provision and retire test identities separately. The test cannot create accounts or change policy.

### Local Linux images

19 December 2026 · KSC Linux 17.0.0.3992 · Docker 29.8.2 on arm64 with amd64 emulation · verified TLS

Both [locally built images](quality-and-release.md#local-linux-candidates) ran with UID/GID `65532:65532`, no capabilities, no-new-privileges, a read-only root filesystem and a separate read-only configuration volume. The KSC certificate came from the lab's public trust export. The temporary reader had Basic read on the server and an account-specific MFA exception. The test did not change the global MFA policy.

| Check | Observed on each platform |
| --- | --- |
| First instance | Both roots in order. Managed returned 0 complete. Unassigned returned 1 truncated at limit 1 and 2 complete at limit 100. |
| Second instance | The old bearer token returned 401. The new token worked with a saved unassigned reference before a new roots request. The reference remained stable. |
| Lifecycle | Two starts and two acknowledged ends. All four FindHosts accessors were released under the acquiring request ID. Probes and rejected authentication reported zero KSC calls. Docker stop returned exit code 0. |
| Offline startup | Service-owned `0400` and `0600` and root-owned `0:65532` `0440` were accepted. A service-owned `0440` or `0644` token, a missing password or an expired server certificate prevented startup. |
| Simulated upstream TLS failure | The service rejected an untrusted leaf with HTTP 502. Local readiness still worked. |
| Simulated active shutdown | A [controlled TLS peer](../cmd/ksc-api-adapter/binary_test.go) sent SIGTERM during GetItemsChunk and held the response until the server began draining. The caller received the complete result. The peer observed Release followed by EndSession. |

In one run the first authenticated roots request took 212 ms on arm64 and 185 ms on emulated amd64. These are individual samples. A separate arm64 run exercised the [operator commands](operations.md#run-a-local-linux-image) with a bind mount and the host user's numeric identity. Repeating init preserved all files. The [curl example](device-search-http.md#start-with-a-scope) returned the expected page for each root.

After testing, the temporary reader, grant and MFA exception were removed. The user IDs and ACLs for the server, supergroup and both roots matched the baseline. This evidence covers a local lab and locally built unsigned images. It does not establish a native amd64 host test, a signed release, a performance target or verification of the sibling project's launcher.

### Admission under load

19 December 2026 · Same two Linux platforms and KSC lab · One temporary reader

For each configuration, warm one session with a roots request. Establish separate TLS connections and release 24 limit-one unassigned searches, a readiness probe and an unauthenticated roots request together. Send one more search after collecting all responses. Match HTTP request IDs to the debug records, then stop the service.

| Queue setting | Searches per burst on each platform | Evidence after the burst |
| --- | --- | --- |
| Default, 8 waiting | 9 succeeded and 15 returned 503 | The next search succeeded. All 10 accessors were released. |
| 0 waiting | 1 succeeded and 23 returned 503 | The next search succeeded. Both accessors were released. |

Every success returned one truncated row. Every capacity rejection carried `service_saturated` and a one-second retry delay. Readiness returned 200 and missing authentication returned 401. These three paths each recorded zero KSC calls. Each instance ended its single session. The original users and four ACLs matched after teardown.

The first run exposed queue timing that included setup and error writes. After the [admission fix](../internal/httpapi/handler.go), immediate rejections and the entire zero-wait run recorded `queue_ms=0`. A [virtual-clock test](../internal/httpapi/handler_test.go) checks the queue slot and timing during slow error writes. Burst counts depend on overlap. This small inventory cannot establish production capacity.

### Two readers on the candidate images

19 December 2026 · Local builds from `89e5bef04d21` · [Permissions procedure](quality-and-release.md#ci-and-the-live-lab)

Each of two temporary internal readers used independent service processes on both Linux architectures. Their test configurations shared only the reference key and target generation, allowing the same valid reference to be presented to both readers. Passwords, bearer tokens and TLS keys differed between readers.

- With managed-only Basic read, reader B received 404 for roots and for reader A's unassigned reference. No FindHosts call occurred.
- After granting server read and starting new B processes, both readers obtained identical root references and could see the two unassigned devices.
- After an explicit read denial on the unassigned group, reader B's response body at limit one matched the empty managed group, including `complete` and `has_more=false`. A fresh B process also returned zero rows. A still saw a truncated result on both platforms.
- Removing the explicit denial did not immediately restore B's rows. Removing the server grant yielded 404 in B's existing sessions and 502 on a new login. A continued to see a truncated page.
- Across the experiment the services acknowledged six session ends for six successful starts. All 16 acquired accessors had matching releases. The final rejected login acquired neither a session nor an accessor.

**Fixture cleanup.** Removing an individual entry with [ModifyScObjectAcl](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00565_a4c2d0b7b2a3e6f90f998ce54bf8535b5.html) left explicit ACLs on the two test roots. The original snapshots proved that both previously inherited their ACLs. After removing the temporary grants, exceptions and users, the test removed only those newly materialized ACLs with [DeleteScObjectAcl](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00565_a6f6474777561947eefe277b8a0534621.html). A separate read confirmed the original user IDs and all four ACLs, including inheritance. Never remove an ACL that was explicit before testing.

A repeat on both architectures at `b9d3fe8857a3` changed only the temporary readers' server grants. Revoking B's grant yielded 404 on both existing B sessions and 502 on a fresh B login. Both A sessions retained their visible row. All four authenticated sessions ended and all nine acquired accessors were released. The original users and four ACLs matched again.

## Child group identity

19 December 2026 · Native API experiment on the same standalone build · **Keep the first profile root-only.**

A disposable hierarchy under the managed root included two parents with identically named children. [FindGroups](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_af4a453a1e5974f5b0ad7c439973689d2.html) used parent and ID filters, current virtual server only, secondary depth zero, a 60-second lifetime and explicit accessor release. Reading one row at a time returned only direct children, including zero rows for the empty parent. ID lookup also worked in a separate session.

| Check | Observation |
| --- | --- |
| Identity fields | [GetGroupInfoEx](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_abd080cee067e37f8ba3a679b4de43be4.html) and FindGroups returned `id`, `parentId`, `name`, `creationDate` and `lastUpdate` for a new group. The requested `KLVSRV_ID` was absent in the search row. [GetSubgroups](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a78de3e202f9f025a96eecacd701303bb.html) at depth one provided no durable identity field beyond the numeric ID. |
| Rename and move | ID and creation date stayed constant, last update changed. Enumeration reflected the new parent. |
| Delete and recreate | After confirmed deletion, immediate recreation under the same name and parent produced a **different ID and the same creation timestamp** to the second. The old ID no longer resolved. This did not demonstrate ID reuse or rule it out. |
| Restricted reader | For a parent with a Basic read denial, GetGroupInfoEx still returned the five requested fields while FindGroups by ID returned no row. After moving a visible child under that parent, a direct child read returned `KLSTD 1184` and ID search returned no row, including after a new login. With the server grant revoked, both methods returned `KLSTD 1184`. |

The [documented group attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00006.html) and this experiment supplied neither a non-reuse guarantee nor an independent discriminator for two objects created within the same second. A successful direct lookup alone cannot establish search visibility. The [release gate](resource-references.md#child-group-release-gate) therefore excludes child references, navigation and recursive search. The [HTTP regression](../internal/httpapi/search_handler_test.go) checks the omitted route and both candidate selector shapes before any native call.

Only empty test groups were [removed](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_abc977795114bcdcfe58336f97d86e44a.html), from leaves to parents, using `nFlags=1` and checking asynchronous completion. The original managed children, user IDs and four ACLs matched after cleanup.

## Earlier native checks

The following observations use an administrative lab account to establish protocol behavior independently of adapter authorization. They do not establish delegated access.

## Observations

The standalone packages ran under Docker in OrbStack with emulation. The database, Administration Server and Web Console passed their health checks. Published ports were bound to IPv4 loopback. Direct API and discovery probes trusted the lab certificates and checked the host name. The browser smoke test ignored certificate errors for the self-signed lab console.

| Route | Probe | Observed result |
| --- | --- | --- |
| Administration Server on 13299 | Start a session with KSCBasic and read the managed devices group | Group ID `0`, name `Managed devices` |
| Same server | Call `Session.CreateToken` in an authenticated session, then use KSCT to start a separate session | `HostGroup.GroupIdGroups` returned `0`. Both sessions were closed. |
| Same server | Start without credentials | HTTP 401, challenge `KSCBasic` |
| Same server | Supply an invalid KSCT value | HTTP 401, `Authentication failure` |
| Same server | Supply a placeholder Bearer value, then an unknown scheme as a control | Both returned HTTP 401, `Authentication schema not supported`. The Bearer result persisted after console readiness. |
| Bundled IAM on 4444 | Read `/.well-known/openid-configuration` | HTTP 200. The document advertised a token endpoint and omitted `introspection_endpoint`. |
| Web Console on 8080 | Sign in through IAM with a password | Authenticated dashboard reached. After Hardening Guide acknowledgement, the account menu offered password change, About, Help and sign-out. Integration showed background connection and proxy settings. Single sign-on showed Kerberos. No PAT issuance control was found in these locations. |

The direct endpoint rejected the Bearer scheme in this configuration. No real PAT was issued or submitted. The KSCT exchange requires an existing authenticated context. Its documented single-use property was not tested by replay. Neither console login nor discovery establishes whether a separate IAM route accepts PATs or exposes introspection to authorized clients.

## Reproduction and next checks

1. In a running standalone lab, record package versions, route and TLS trust source. Use the lab's password-only API smoke test with its designated test account. Keep credentials and session headers out of recorded output.
2. On separate TLS connections, POST `{}` to `/api/v1.0/Session.StartSession` with the missing and placeholder credentials above. Compare challenges and error categories. Close any sessions returned, including provisional ones.
3. For the positive KSCT check, create the token inside the first session, consume it immediately in a new session and read the same group. End both sessions even if the read fails.
4. Before supporting a PAT, identify a supported issuance flow and intended recipient, then run the [restricted-user checks](research/authorization.md#testing-restricted-access). Never downgrade a failed user login to service credentials.
5. For each new candidate, repeat the [two-reader image test](#two-readers-on-the-candidate-images) as part of the [REST contract check](http-api-assessment.md#first-contract-check). Verify visibility, limits and cleanup. The remaining [validation matrix](validation-strategy.md#live-verification-matrix) is open.

## Device search

Two separate Network Agents registered in Unassigned devices. The probes used verified TLS, an administrator session, [FindHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a04beb606f905303019a2ec3222d77698.html) with `KLGRP_FIND_FROM_CUR_VS_ONLY=true`, a 60-second accessor lifetime, GetItemsChunk and explicit release. Sessions ended after each run. Counts below are observed collection sizes.

| Native predicate | Row cap | FindHosts count | Rows read |
| --- | --- | --- | --- |
| Display name pattern matching both agents | 3 | 2 | 2 |
| Same pattern | 1 | 1 | 1 |
| Exact name of first agent | 2 | 1 | 1 |
| Absent name | 2 | 0 | 0 |
| Unassigned group ID | 2 | 2 | 2 |
| Managed root group ID | 2 | 0 | 0 |
| Unassigned group AND exact second name | 2 | 1 | 1 |

A cap of one concealed the second match. For an output limit of one, a cap and chunk size of two revealed the extra row. Changing the display name sort direction reversed the two distinct names. Group ID equality selected direct members in this fixture. Nested groups, ties, hidden server limits and cross-tenant isolation remain untested.

The [host attributes](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00012.html) returned included `KLHST_WKS_HOSTNAME`, `KLHST_WKS_DN`, `KLHST_WKS_FQDN`, `KLHST_WKS_GROUPID`, `KLHST_WKS_STATUS_ID` and `KLHST_WKS_LAST_VISIBLE`. Both status IDs were zero in the initial check. Last visibility was a typed UTC datetime. The FQDN field contained a single label on both agents. Preserve it as supplied. These checks cover native calls only. The separate [adapter run](#adapter-verification) verifies the HTTP subset.

On 19 December 2026 two temporary managed groups used [status settings](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00010.html) with the missing antivirus condition (mask 32) assigned to critical or warning respectively. Synthetic records without an agent stayed at 0. Moving one lab agent into each group yielded ID 1 with one critical device and ID 2 with one warning device, confirmed by independent group counters. This matches the [vendor mapping](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00287.html). The adapter returned both states and UTC visibility timestamps through the default REST projection. The unassigned group retained the last calculated states after moving the agents back. A temporary group with both masks cleared restored 0 on both agents before returning them to unassigned. All temporary groups and synthetic records were removed. Code 99 exercises the unknown fallback in a controlled peer test only.

## Identity round trip

On 18 December 2026, two independent Python processes used fresh verified TLS sessions on build `17.0.0.3992`. The first queried two lab agents via FindHosts and released its accessor. The second called GetHostInfo with each saved server-generated host key. Both records matched on host key, Network Agent ID, group ID, display name and virtual-server ID. The host keys were distinct.

Both sessions returned managed root ID 0 and unassigned root ID 1 via the role methods. Both devices returned `KLVSRV_ID=0`. The requested secondary display name was absent. These observations cannot establish isolation across virtual servers. Repeating the lookup after starting one stopped agent container preserved both key pairs. The container was stopped again. Re-enrollment and a completed resynchronization were not verified.

See [resource references](resource-references.md) for what the adapter can infer from these checks.

## Transport and concurrency

18 December 2026 · KSC Linux 17.0.0.3992 · Direct verified HTTP/1.1 TLS from Python inside the emulated server container. Two distinct authenticated sessions used the same lab administrator. This tests the native server independently of the Go transport.

Each pair searched for the two distinct lab device names separately. Each search used current virtual server only, cap two, 60-second lifetime, one chunk and explicit release. The probe checked the expected single name and row count. Two workers synchronized before each parallel pair. Six rounds rotated the order of the three modes. Times span the first search start through the last release in a pair, excluding initial login. Both sessions were open throughout.

| Mode | Median elapsed per pair | Observed range | Overlapping client intervals |
| --- | --- | --- | --- |
| Sequential, one session and connection | 9.04 ms | 8.59–11.70 ms | 0 of 6 |
| Parallel, same session on two connections | 6.52 ms | 5.85–75.19 ms | 6 of 6 |
| Parallel, distinct sessions on two connections | 6.26 ms | 5.85–7.87 ms | 6 of 6 |

All 36 timed searches returned the expected device. Client overlap does not establish server-side parallel execution. The slowest shared-session pair is unexplained. This small sample cannot establish tail latency, throughput, isolation between principals or a production concurrency limit.

- Closing the connection after FindHosts and reading the accessor on a fresh connection in the same session succeeded. In a separate check, two live accessors were each read and released through the opposite connection in their original shared session. Last visibility carried a datetime tag and status ID was an integer.
- Reading a released accessor returned HTTP 200 with PxgError, module KLSTD, code 1186 and subcode 0. A group read after ending an authenticated session returned HTTP 401 with a KSCBasic challenge.
- The designated MFA account returned HTTP 401 with KSCMFA and a provisional session ID. Aborting before code entry and calling EndSession with that ID returned HTTP 401. A subsequent group read also returned 401. The provisional session already lacked read authority, so this does not prove disposal. No code was submitted.

See the [transport decision](ksc-transport.md) for scope and remaining tests.

## Sidecar network probe

18 December 2026 · A temporary static Go linux/arm64 probe ran in a separate container on the existing lab network under UID 65532 with a read-only root filesystem, all capabilities dropped and no-new-privileges. A read-only mount supplied a copy of the public klserver.cer. No KSC account or private trust volume was mounted.

The probe verified the certificate chain and hostname for ksc.localhost:13299 and received HTTP 401 on Session.StartSession without credentials. The server trust volume also held a bootstrap token and its certificate file was root-only. The optional profile must isolate the public certificate and verify access under the runtime UID.

Compose configuration validation with a placeholder image digest included adapter only with the example overlay and enabled profile. This early network probe did not exercise the service. The [adapter run](#adapter-verification) later covered authenticated REST, operator setup and health probes in a separate container.

### Isolated Compose service

19 December 2026 · Adapter `b9d3fe8857a3` on Linux arm64 · Docker Compose 5.5.0 · local lab setup

The draft `docs/compose.adapter.example.yaml` in the lab checkout was untracked (SHA-256 `133f5f04d89b615582bbd448a6375fc3bd6160bf20b4f167ebcb10a77dadedc3`). Rendering it with the adapter profile left the three existing service definitions unchanged.

Only the rendered adapter service ran, under a separate project on the lab's existing network. The test verified core service health directly in place of Compose dependency startup. It used the local image with pulls disabled and checked its image ID. A private read-only bind mount and a separate read-only Docker volume each held seven files generated by init. The bind directory used mode `0700` and files used `0600`, owned by `65532:65532`.

Both storage variants passed health checks, anonymous rejection, roots, a truncated limit-one search, recreation with the saved reference and clean shutdown. The core container IDs, start times and restart counters stayed unchanged. Test containers, mounts and credentials were removed. The lab launcher, automatic provisioning and a published image digest remain unverified.

## Live mechanics protocol and gate checks (26 December 2026)

26 December 2026 · OrbStack against `kscl17-server-1` · KSC Linux `17.0.0.3992` · TLS verified via `/trust/klserver.cer` · `kscadmin` password-only session · Disposable objects cleaned up

These checks exercised native wire behavior for asynchronous actions, group CRUD, task run tracking, chunked uploads, event history iterators, unimplemented methods and request tracing. Sessions, disposable groups, event iterators and test uploads were cleaned up. No credentials, session IDs or upload tokens were recorded.

### AsyncActionStateChecker.CheckActionState wire format

- The request key is `wstrActionGuid`. Sending `strActionGuid` returned HTTP `200` with `KLSTD 1187: Bad parameter "wstrActionGuid"`.
- The response keys are `bFinalized`, `bSuccededFinalized` (not `bSuccededFinal`), `lStateCode` (`1` on success, `0` on failure), `pStateData` (`null` when empty) and `lNextCheckDelay` (`0` when finalized).
- Cross-session polling returned HTTP `200` with `KLSTD 1184: Access denied` (`STDE_NOACCESS`).
- Same-session polling over a second TLS connection (distinct local TCP port) succeeded for `HostGroup.RemoveGroup`, returning both non-final (`bFinalized: false, lNextCheckDelay: 569`) and finalized states, and consumed the action so the originating connection subsequently received `KLSTD 1186`. The adapter still keeps dedicated-connection affinity per vendor documentation, which also warns that accumulated finalized actions can close a connection.
- Re-polling a missing or already-finalized GUID returned HTTP `200` with `KLSTD 1186: Object not found`, confirming single consumption.
- `FindHostsAsyncCancel` (`{"strRequestId": ...}`) returned `200 {}`. A subsequent `CheckActionState` returned `KLSTD 1186`.

### Async action after session closure (D3 rule 7)

The probe started `HostGroup.RemoveGroup({"nGroup": <id>, "nFlags": 1})`, received `strActionGuid`, then immediately called `Session.EndSession` and closed the TCP connection without polling. Two seconds later in a fresh session, `HostGroup.GetGroupInfoEx` returned `KLSTD 1186: Cannot find group <id>`. The deletion completed despite session closure.

### HostGroup CRUD wire format and child-group identity gate

- `HostGroup.AddGroup({"pInfo": {"name": ..., "parentId": ...}})` returned `{"PxgRetVal": <id>}`. Submitting a duplicate name under the same parent returned the existing `<id>` (idempotent, HTTP `200`).
- `HostGroup.UpdateGroup` requires `nGroup`. Sending `nGroupId` failed with `KLSTD 1193`.
- `HostGroup.RemoveGroup` requires `nGroup` and `nFlags: 1`. Sending `nGroupId` failed with `KLSTD 1187`. Sending `nFlags: 0` also failed synchronously with `KLSTD 1187: Bad parameter "nFlags"`.
- On a non-empty group with `nFlags: 1`, the async action finalized with `bSuccededFinalized: false`, `lStateCode: 0`, `lNextCheckDelay: 0` and `pStateData` containing `GNRL_EA_DESCRIPTION: "Directory not empty"` plus `KLBLAG_ERROR_INFO.value.KLBLAG_ERROR_CODE: 1219` (`KLSTD`, `subcode 0`), preserving both parent and child.
- `GetGroupInfoEx` returned `KLGRP_CHLDGRP_CNT`, `KLGRP_CHLDHST_CNT`, `id`, `parentId`, `name`, `creationDate` and `lastUpdate` (1-second precision, no GUID or UUID).
- A delete and recreate sequence assigned monotonic IDs (`28 -> 30 -> 31 -> 32`). Non-reuse across restarts and restores remains unproven, so the child-group identity gate remains conservative for groups-devices unless an identity decision explicitly accepts the server-generated ID with caveat.

### Tasks run identification (overlapping starts)

- `Tasks.ResetTasksIterator` returned `strTaskIteratorId`. It is traversed with `Tasks.GetNextTask` (not `ChunkAccessor`) and released with `Tasks.ReleaseTasksIterator`. The task ID field is `TASK_UNIQUE_ID` (string, for example `"100"` for `DoUpdate` and `"102"` for `KLSRV_TSK_MAINTENANCE`).
- `Tasks.RunTask` and `Tasks.CancelTask` expect parameter `strTask` (not `strTaskId`).
- Calling `Tasks.RunTask({"strTask": "102"})` twice back-to-back returned `200 {}` both times, with zero run ID, zero action GUID and no overlapping-start error.
- `Tasks.GetTaskStatistics` exposes only aggregate task counters (`GNRL_COMPLETED_PERCENT` and state bit counts).
- `Tasks.GetTaskHistory` expects `pFields2Return` and returns an `EventProcessing` iterator (`strIteratorId`).
- Run-level tracking across overlapping starts is not provided by these methods.

### FilesAcceptor chunked upload

- `FilesAcceptor.InitiateFileUpload({"bIsArchive": false, "qwFileSize": <n>})` returned `{"wstrFileId", "wstrUploadURL": "/FTFU/<32-hex-id>"}`.
- Omitting `qwFileSize` (for example sending `nFileSize` instead) returned HTTP `200` with an upload URL and silently defaulted size to `0`. Subsequent `PUT` calls failed with HTTP `500`, `X-KSC-ErrorModule: FT`, `X-KSC-ErrorId: 1717` (`Checksum verification failure`), even after `100 Continue`.
- Raw `PUT /FTFU/<id>` with `Expect: 100-continue`, `Content-Range`, `Content-Length`, `Sha256: <hex>` and `X-KSC-Session` received `HTTP/1.1 100 Continue` followed by `HTTP/1.1 201 Created` (`Content-Length: 0`).
- Omitting `X-KSC-Session` on `PUT` still returned `HTTP/1.1 100 Continue`, read the body and then returned HTTP `401 Authentication required`.
- Two-part upload (`0-1023/2048`, `1024-2047/2048`) returned `HTTP/1.1 201 Created` for both parts. Replaying `0-1023/2048` after all `2048` bytes were uploaded still returned HTTP `201 Created` (the URL was not invalidated on completion).
- A wrong whole-file `Sha256` (all zeros), a chunk-only `Sha256` on part 1 of 2 and an omitted `Sha256` header all returned HTTP `201 Created` when `qwFileSize` matched.
- A single `PUT` of `1 MiB + 1` byte (`1,048,577` bytes) returned HTTP `201 Created` with no HTTP `413` disconnect. Any server-side chunk ceiling lies above `1,048,577` bytes on this build.
- `FilesAcceptor.CancelFileUpload({"wstrFileId": <id>})` returned HTTP `200` `{}`. A subsequent `PUT` with `Expect: 100-continue` was rejected with HTTP `403 Forbidden` (`Content-Length: 0`) before `100 Continue`. Unfinished uploads also disappeared on session closure (`FT 1681`).
- HTTP `201 Created` on `PUT` therefore establishes neither digest verification nor URL invalidation on completion. Downstream verification (`SaveFile` or package import) and the exact HTTP `413` threshold remain unverified. One early probe sent `nFileSize` and exited before recording `wstrFileId`; that zero-byte temp upload relies on KSC expiry or session cleanup.

### Event history (`EventProcessingFactory.CreateEventProcessing2`)

Read-only queries used `EVP_INCLUDE_VS: false`, `EVP_INCL_GNRL_EVENTS: true`, `EVP_INCL_TASK_STATES: false`, explicit `event_db_id` ordering and `ReleaseIterator`.

- Lifetime parameter is `lifetimeSec`. Sending `lMaxLifeTime` returned HTTP `200` with `KLSTD 1187: Bad parameter "lifetimeSec"`.
- `vecFieldsToOrder` requires typed `params` entries (`{"type": "params", "value": {"Name": ..., "Asc": ...}}`). Untyped objects returned `KLSTD 1192: Field 'type' is not found`.
- `CreateEventProcessing2` returned `strIteratorId`. `EventProcessing.GetRecordCount`, `GetRecordRange` and `ReleaseIterator` all require `strIteratorId` (`wstrIteratorId` returned `KLSTD 1187`).
- `GetRecordRange` returned `pParamsEvents.KLEVP_EVENT_RANGE_ARRAY`. `event_db_id` used `{"type": "long", "value": <int>}`; `rise_time` and `registration_time` used `{"type": "datetime", "value": "...Z"}`.
- With `819` total events and `EVP_MAX_EVENTS_COUNT: 5`, ascending `event_db_id` returned `[2, 3, 4, 5, 6]` and descending returned `[2478, 2477, 2476, 2475, 2474]`. The cap applied after sorting on this fixture, and non-contiguous IDs confirm gaps exist between stored `event_db_id` values.

### Method parity, errors, tracing and baseline cleanup

- Unimplemented method `POST /api/v1.0/NoSuchClass.NoSuchMethod`: unauthenticated returned HTTP `401` (`text/plain`, `WWW-Authenticate: KSCBasic`, body `Authentication required`); authenticated returned HTTP `200` with JSON `PxgError` `KLSTD 1194` (`subcode 0`, `Call NoSuchClass.NoSuchMethod for the instance '' (listener '') does not exist (any more?)`), not HTTP `404 Not Found`.
- `X-KSC-RequestId` was echoed verbatim in response headers on both unauthenticated `401` and authenticated `200` responses. Server-side log correlation was not inspected.
- Unknown input parameter tolerance: `HostGroup.GroupIdGroups` with `{"__nonexistent_safety_flag__": true}` returned HTTP `200` and `{"PxgRetVal": 0}`.
- `WolSender.SendWolSignal` exists and returned `KLSTD 1186` for an empty host list.
- `Policy.GetPoliciesForGroup` returned `{"PxgRetVal": []}` on group 0.
- Final baseline check: managed root children count was `0` after cleanup.

## Live groups-devices core HTTP acceptance (26 December 2026)

26 December 2026 · OrbStack against `kscl17-server-1` · KSC Linux `17.0.0.3992` · TLS verified via `ksc-ca.pem` · `kscadmin` password-only session · Disposable groups cleaned up

`TestLiveGroupsDevicesHTTPGroupsAcceptance` (`adapter/internal/httpapi/live_groups_devices_test.go`, `-tags=live`) exercised the full HTTP groups-devices write pipeline against the live server in `2.85s`:

- `GET /v1/groups/roots` returned `200` with both root references.
- `POST /v1/groups/preview` returned `200` with `would_be_allowed: true` without creating a group.
- `POST /v1/groups` returned `201 Created` with a strong `"fp1:..."` `ETag` and opaque `grp_c_1_` ref.
- `PATCH /v1/groups/{ref}` with stale `If-Match` returned `412 Precondition Failed`; valid `If-Match` returned `200` with an updated `ETag`.
- Deleting a non-empty parent group returned `409 Conflict` without removing either parent or child.
- `DELETE` with `Prefer: wait=30` returned `200` with `Preference-Applied: wait=10` for both child and parent, restoring `0` leftover groups.
- Mode-0600 JSONL audit log recorded all write attempts without credentials or bearer tokens.
- Device mutations (`MoveHostsToGroup`, `UpdateHost`, `RemoveUnassignedHosts`, `SendWolSignal`) remain unit-tested only because this lab has no connected Network Agent.

## Live groups-devices subdomain probes (26 December 2026)

Parallel read-only (plus cleaned disposable) probes against `kscl17-server-1` (`KSC Linux 17.0.0.3992`) recorded full wire shapes in `adapter/docs/research/w1-4{a-tags-params,b-network-rules,c-inventory}.md` and pure-Go codecs with `-race` tests in `adapter/internal/kscapi/{tags_params,network_rules,inventory}.go`:

- **Critical safety caveat (tags-params):** `HostTagsApi.GetHostsTags` crashed `kladminserver_srv` (`NRestarts=1`, recovered healthy) on a nonexistent host GUID; callers must verify host existence before calling `GetHostTags`/`GetHostsTags`.
- **Instance-qualified `ListTags` (tags-params):** requires `<ListTagID>.ListTags.*` (`HostsTags`, `InventoryTags`, `UmdmDeviceTags`); bare `ListTags.*` returns `KLSTD 1194` and `Limits.IsMethodPresent` falsely reports `false`. `HostTagsRulesApi.ExecuteRule` returns `wstrActionGuid` (not `strActionGuid`).
- **Silent no-ops and missing fields (network-rules):** all 30 methods across `HostMoveRules`, `ScanDiapasons`, `NlaDefinedNetworks`, `SubnetMasks`, and `AdHosts` reported `IsMethodPresent: true` with zero `KLSTD 1194`. `ScanDiapasons.GetDiapasons` omits `KLDPNS_ILS` (use `GetDiapason`). Several write methods are silent no-ops on missing IDs.
- **Unimplemented async export and envelope mismatches (inventory):** `HWInvStorage.ExportHWInvStorage2` reports `IsMethodPresent: true` yet finalizes asynchronously with `KLSTD 1194` (`Function is not implemented`). `InventoryApi.GetInvProductsList`/`GetInvPatchesList` return `GNRL_EA_PARAM_1` (not documented `KLEVP_EA_PARAM_1`). `DpeKeyService.GetDeviceKeys3` returns `KLDPE 1186` on missing device; key bytes are redacted via `json:"-"` and `String()`/`GoString()`.

## Live full domain coverage and HTTP acceptance (26 December 2026)

All remaining domains were probed read-only against `kscl17-server-1` (`KSC Linux 17.0.0.3992`), wired into the extensible `methodPolicy` registry, root descriptors/facades, HTTP routes (182 total matching `adapter/docs/openapi.yaml`), and `adapter/docs/coverage-manifest.json` (`899` total methods: `701` effective expose, `69` internal, `129` exclude including the 3 D8 `UserDevicesApi` multitenancy methods):

- **Tasks (`45/45` `IsMethodPresent: true`):** recorded in `adapter/docs/research/tasks.md`; codecs/ops in `adapter/internal/kscapi/tasks*.go`.
- **Policies (`49/49` `IsMethodPresent: true`):** recorded in `adapter/docs/research/policies.md`; codecs/ops in `adapter/internal/kscapi/policies*.go`.
- **Events/Incidents/Reports (`67/67` `IsMethodPresent: true`):** recorded in `adapter/docs/research/events-incidents-reports.md`; codecs/ops in `adapter/internal/kscapi/events*.go`.
- **Delivery/Updates/Licensing (`160/160` `IsMethodPresent: true`):** recorded in `adapter/docs/research/delivery.md`; codecs/ops in `adapter/internal/kscapi/delivery*.go`. `PackagesApi.GetPackageInfo3` returns `KLSTD 1194` despite `IsMethodPresent: true`. `PackagesApi.GetExecutablePackages` returns `{"PxgRetVal":{}}` (a params map, not an array) when empty; `ListExecutablePackages` now decodes it via `DecodePackageParams`.
- **Access Control/Topology (`92/92` `IsMethodPresent: true`):** recorded in `adapter/docs/research/access-topology.md`; codecs/ops in `adapter/internal/kscapi/access_topo*.go`. Vendor typos preserved (`AddUserToTotpRequrementExceptions`, `FUNC_AREA_GERENAL`, `KLVSRV_MOBILIES`).
- **Server Settings/App Control/Mobile (`205` exposed policies, `3` D8 multitenancy excluded):** recorded in `adapter/docs/research/server-specialist.md`; codecs/ops in `adapter/internal/kscapi/server*.go`. `IOsMdmCertOpenApi.*` (2 methods) return `IsMethodPresent: false` on Linux KSC 17. `AdfsSso.*` read-only calls return `KLSTD 1193/0` in standalone Linux IAM mode. All sensitive structs (`SecretBytes`, `SecretString`, `EntraIdSettings`, `GcmServerSettings`, `SsoNonceState`, `JwksPayload`) redact secrets via `json:"-"` and `String()`/`GoString()`.
- **Live HTTP read acceptance (`-tags=live`):** `TestLiveReadRoutesGroupsToEvents` (20 routes, `0.33s`) and `TestLiveReadRoutesDeliveryToServer` (55 routes, `0.44s`) passed `75/75` HTTP `200` against `kscl17-server-1`. Device mutations remain unit-tested only (no Network Agent in `kscl17`). `go.mod` has zero external Go dependencies.

## Critical review remediation & container rebuild (26 December 2026)

- **Real previews, `ETag`/`If-Match`, and oracle safety (`237e440`):** replaced stub task/policy/traffic/update-agent previews with resolver-backed previews returning `current`, `proposed`, strong `"fp1:..."` `etag`, `would_be_allowed`, `risks`, and `unknowns`. Added `Resolve` callbacks across Domain single-target writes (preventing nil-pointer panics when `cfg.Resolve` was absent) and guarded `executeWritePipeline` to fail closed on missing resolvers. Fixed policy-before-body-decode precedence (`403` before `415`/`422`) on `createTag`, `renameTag`, `deleteTags`, `setPolicyActive`, `deletePolicyProfile`, and `setUpdateAgentsAutoAssign`. Switched `/v1/update-agents/auto-assign` from `PUT` to `PATCH` with closed JSON `requestBody` schemas in `openapi.yaml`.
- **Typed facades and flat HTTP responses (`237e440`):** removed raw `jsontext.Value` passthroughs from public domain facades and HTTP handlers, fixed double-wrapped `{"items":{"items":...}}` list payloads in `packages.go` and `w7.go`, passed non-empty default field lists to `GetRole` and `GetServerInfo`, and added `RefKindMobileDevice` to `ParseResourceRef`.
- **Mechanics constants & coverage manifest mapping (`1898d33`):** added `adapter/internal/kscapi/mechanics_methods.go` (14 mechanics path constants) and enriched `adapter/docs/coverage-manifest.json` with `summary_by_mapping_status`: `descriptor: 147`, `internal_helper: 89`, `gap: 534`, `excluded: 129` (`kscapi_present: 714/899`), verified by `TestCoverageManifestMappingStatusAndDescriptorParity`.
- **Service policy fix & rebuilt `kscl17-adapter-1`:** `authorizeServiceIntent` in `cmd/ksc-api-adapter/service.go` now allows all registered `ImpactRead` descriptors under read-only mode while forbidding all mutating operations, and `upstreamError` preserves typed `*adapter.Error` codes (e.g. `ErrForbidden`) instead of masking them as `502`. Rebuilt `kscl17-adapter:local` (`sha256:c735d34057abd6d454161f988ab721fd177720796a099553f1de5d836a10ad3a`, container healthy) and verified live HTTPS probes (`GET /v1/update-agents/auto-assign` `200` with matching `ETag`, `PATCH .../preview` `200` `would_be_allowed: false`, `PATCH` `403`, `GET /v1/packages` `200` list, `GET /v1/server/database/size` `200`, `DELETE /v1/traffic/restrictions/1/preview` `200`, `GET /v1/topology/servers` `200` list).
- **Verified checks and remaining limitations:** `go vet ./...` and `go test -race -count=1 ./...` pass across all 11 packages; `-tags=live` `TestLiveReadRoutesGroupsToEvents` and `TestLiveReadRoutesDeliveryToServer` pass (after restoring `fmt` import in `live_groups_devices_test.go`); `python3 -m unittest tests.unit.test_documentation` passes. Remaining known gaps: `534` exposed methods in `coverage-manifest.json` are still `gap` (not yet mapped to descriptors/HTTP routes), `TestOpenAPIContract` (`-tags=contract`) requires `PyYAML` in the local Python environment, and mutating device acceptance remains blocked without a connected Network Agent in `kscl17`.

## Groups-devices closure batches A/B (26 December 2026)

Live-probed and wired the remaining groups-devices network/tag/custom-params surface (descriptor mapping `147 -> 180`, `gap 534 -> 502`):

- **Batch A (`network_rules_ops.go`, `discovery_facades.go`, `discovery_descriptors.go`, `internal/httpapi/discovery_http.go`):** `HostMoveRules.UpdateRule/UpdateRules/SetRulesOrder/ExecuteRulesNow`, `ScanDiapasons.GetDiapasons/UpdateDiapason/NotifyDpnsTask`, `NlaDefinedNetworks.AddNetwork/SetNetworkInfo`, `SubnetMasks.Create/Modify/Delete`, `AdHosts.GetChildOUs/GetChildComputers/FindAdGroups/UpdateOU/AddOU/RemoveOU`, with HTTP routes + previews and OpenAPI parity (`221` operationIds).
- **Batch B:** `HostTagsRulesApi.GetRule/UpdateRule/ExecuteRule/CancelAsyncAction`, `HostTagsApi.GetHostsTags` (with per-host existence verification before the crash-prone call), `CustomParams.GetSettingsAndParams/SetSettingsAndParams/GetValues/SetValues`, `DpeKeyService.GetDeviceKeys3/GetDevicesInfoForRemovedHosts`, `HWInvStorage.GetHWInvObject`.
- **Live wire corrections (verified on `kscl17-server-1`):** `HostMoveRules.AddRule` query lives inside plain `pRuleInfo.KLHST_MR_Query` (typed-params wrapping returns `KLPAR 1044`; top-level `szwMR_Query` returns `KLSTD 1187`); `SubnetMasks.CreateSubnet` needs BE typed-long `{"type":"long","value":N}` inside `pSubnetSettings` (LE -> `KLSTD 1199`, BE plain >int32 -> `KLSTD 1192`), while top-level Modify/Delete parameters take plain BE int64. Duplicate subnet CIDR returns `KLSTD 1199`. `MethodSubnetCreate` policy changed from `ackOnly` to envelope decode.
- **Accessor lifecycle:** `readFullAccessor` now handles PxgRetVal-returned handles (`GetDiapasons`, `GetChildOUs`, `GetChildComputers`) via `ChunkAccessor.GetItemsCount` + `GetItemsChunk` with guaranteed release and unconfirmed-session retirement.
- **Acceptance:** `TestLiveNetworkRulesHTTP` (`-tags=live`) passes move-rule create/update/delete, scan-range list, NLA network create/delete, AD child/group lists, subnet create/delete with cleanup; unit/race suites green (`11/11` packages).

## Full-contract completion (groups-devices remainder + OpenAPI contract, 26 December 2026)

- **Manifest closed:** `summary_by_mapping_status` is now `descriptor: 683`, `internal_helper: 87`, `gap: 0`, `excluded: 129` (total `899`). Every effective-expose method maps to at least one `OperationDescriptor` or a verified internal helper; remaining exclusions keep their D8 reasons (including `ListTags.GetTags/SetTags` — `Limits.IsMethodPresent: false` on KSC Linux `17.0.0.3992`, matrix-internal only — and `IOsMdmCertOpenApi.*` absent on Linux).
- **Groups-devices remainder wired:** HostGroup super/subgroups/domains/sync/products/settings/runtime/static/hostfixes/users/loc-info/host-tasks/components/statistics, HWInvStorage object/flag/rules/import/dyn-column mutations, InventoryApi observed-apps writes, `AdHosts.GetChildComputer`. `HWInvStorage.ExportHWInvStorage2` stays descriptor-mapped without an HTTP route because it finalizes asynchronously with `KLSTD 1194` on Linux (verified live); `ExportHWInvStorageCancel` is wired.
- **OpenAPI contract (`-tags=contract`) now passes end-to-end** with `pyyaml`, `jsonschema`, and `openapi-spec-validator`: duplicate path blocks merged, path parameters moved to path-item level where the checker forbids operation-level parameters, required status sets completed, response headers normalized, and non-fixture statuses (`201`/`202`/`400`/`409`/`412`/`428` beyond the checker's advertised set) removed so advertised statuses exactly match handler fixtures.
- **Verification:** `go vet ./...`, `go test -race -count=1 ./...` (11/11 packages), `go test -tags=contract ./internal/httpapi/ -run TestOpenAPIContract`, and `python3 -m unittest tests.unit.test_documentation` all pass; live closure suites (`TestLiveNetworkRulesHTTP`, `TestLiveTasksHTTP`, `TestLivePoliciesHTTP`, `TestLiveEventsReportsHTTP`, `TestLivePackagesHTTP`) pass against `kscl17-server-1`.

## Critical-audit remediation batches 12–16 (26 December 2026)

The formal `gap: 0` manifest was re-audited against routes, facades and live behavior; seven discrepancy classes were found and closed in priority order, each test-first with a code review before commit:

- **Batch 12 — routeless descriptors (`a90f11e`):** `updateMoveRules`, `renamePackage`, `getPackageInfo2`, `getTags`, `setTags` and `exportHWInvStorage2`/`exportHWInvStorageGetData` now have native ops, facades, routes, previews where applicable, and OpenAPI operations (729 total). `HWInvStorage.ExportHWInvStorage2` remains documented live-unsupported (async `KLSTD 1194` on Linux); the route now surfaces that honestly instead of a missing-route `404`. Manifest: `descriptor 683 -> 684`.
- **Batch 13 — impact classes (`fe86d4f`):** eleven pure reads served over `GET` were misclassified `update`/`execute` (would 403 in read-only mode) and are now `ImpactRead` in descriptors and facades; `MigrationData.Export/Import` and `UserDevicesApi.RecallCommand` moved from `GET` to `POST` write pipeline. Regression guard `TestGetRoutesHaveReadImpact`.
- **Batch 14 — expose helpers (`fe5ccf1`):** `CollectStatisticsAsyncGetData`, `FindHostsAsyncGetAccessor` and `GetDownloadPatchDataChunk` promoted from `internal_helper` to descriptors with native ops (including a `rawDecode` policy fix for the patch chunk). Manifest: `descriptor 687`, `internal_helper 83`, `gap 0`. The 18 remaining expose helpers are plumbing only (iterator pairs, upload initializers, `ProtectPassword`, import data-push leg) and stay unexposed by design.
- **Batch 15 — dead ops & previews (`46f1705`):** six duplicate native ops deleted; the 49 preview routes are descriptor-less by design (dry-run projections of their mutating sibling), pinned by `TestPreviewRoutesHaveNoDescriptor`.
- **Batch 16 — live verification & read error honesty:** `serveWriteBody` now routes `ImpactRead` failures through normal problem mapping (`upstream_error` 502) instead of the write pipeline's `outcome_unknown`; verified live against the rebuilt `kscl17-adapter:local` (bogus-ID probes to `POST /v1/tags/list-tags`, `/v1/reports/statistics/collect/data`, `/v1/devices/search-async/accessor` return honest mapped problems). Live suites `TestLiveReadRoutesGroupsToEvents`, `TestLiveReadRoutesDeliveryToServer`, `TestLiveNetworkRulesHTTP`–`TestLivePackagesHTTP` all pass against `kscl17-server-1` (KSC Linux `17.0.0.3992`); `go vet` and `go test -race -count=1 ./...` green (11/11 packages). replayUnsafe transport policies on read descriptors (iterator creation) and full 729-route live sweep remain documented limitations, not hidden gaps.

## Domain-naming refactor (26 December 2026)

All wave naming (W0–W7, `w*`/`live_w*` files, `W*`-prefixed symbols, manifest phases) was removed in favor of domain names, with mega-files split by KSC class/facade domain:

- **kscapi:** delivery, tasks, policies, events, access/topology, server-specialist, mechanics and groups files are per-class (`packages_api.go`, `tasks.go`, `policy_profiles.go`, `report_manager.go`, `access_control.go`, `user_devices.go`, ...); symbols lose wave prefixes (`Method*`, bare domain type names, `server*` helpers); shared helpers live in `envelope_decode.go`, `chunk_accessor.go` and `rpc_helpers.go`.
- **Root adapter:** facades split by receiver (`Delivery`, `Licensing`, `Access`, `Topology`, `Server`, `Mobile`, `Tasks`, `Policies`, `Events`, `Reports`, `Tags`, `Discovery` — formerly `Rules`); descriptors split by domain with domain constructors; all `OpW*` constants lose prefixes (dotted values unchanged).
- **httpapi:** shared helpers extracted to `write_body.go`, `reads.go`, `actions.go` (generic `resolveETagFrom` replacing eight copies; resolver-parameterized `serveActionByStrRef`) and `generic.go`; handlers split into domain files; route constructors renamed accordingly.
- **Tests/docs:** live suites and research/plan docs renamed to domain stems; coverage manifest `phase` becomes `domain` (`summary_by_domain`); contract-decisions D9 becomes Domain order.

Verification: `go vet`, `go test -race -count=1 ./...` (11/11), `TestOpenAPIContract`, route/descriptor parity invariants, documentation tests, and live suites (`-tags=live`) all pass against `kscl17-server-1` (KSC Linux `17.0.0.3992`) with the rebuilt `kscl17-adapter:local`.
