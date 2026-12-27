# Interpreting failures in KSC 17

## Documented

The [error table](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00351.html) assigns 1194 to both KLSTD and KLCONN with distinct symbolic names. KLSTD 1184 has subcodes for access failures. SPL 2013 identifies a blocked account after failed logins.

[CheckActionState](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00530_a2b34b13591edd83987e08009017e5813.html) uses STDE_NOACCESS for checking an action from another connection and STDE_UNAVAIL for polling too soon. Returning a finalized status removes the action and invalidates its identifier.

The [protocol specification](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) defines backward compatibility such that KSC silently ignores unrecognized input parameters and fills omitted parameters with zero, `false`, empty string or `null` defaults; unimplemented methods return HTTP `404 Not Found`. It also requires sending `X-KSC-RequestId` (`<8-byte-hex-trace>_<8-byte-hex-span>`) on every request for server-side tracing, and notes that `Negotiate`/`NTLM` integrated authentication is Windows-only.

Under [Two-factor authentication](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00423.html), `Session.StartSession` returns HTTP `401 Unauthorized` with `WWW-Authenticate: KSCMFA` and a created `X-KSC-Session` header requiring `Session.EndSession` on abort.

Native bulk mutation signatures vary widely: [HostGroup::MoveHostsToGroup](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a0983a9e1fa09f4e2cd741cf4bdb5ec92.html) and [HostGroup::RemoveHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a4b8e307a921455fe3b09a3615dbeb2f0.html) return `void`, while [HostGroup::UpdateHostsMultiple](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_ad3082241c884af461119ccc10787fa62.html) caps input at 100 hosts and returns only failed host IDs without per-target error causes. `RemoveHosts` moves managed hosts to "Unassigned computers" but permanently deletes hosts already in "Unassigned computers" or its subgroups.

## Inferred

Classify a failure using the native module, code, available subcode, method and operation phase. A failed status check alone cannot establish that the action failed. If the final reply is lost, a subsequent missing identifier cannot tell the caller whether the action succeeded. HTTP 200 without `PxgError` never proves by itself that a safety or scope parameter was recognized and enforced. Retrying `RemoveHosts` after an uncertain outcome can escalate a move into irreversible deletion.

## Observed on KSC Linux 17.0.0.3992 (26 December 2026)

See the [standalone verification record](../standalone-validation.md#live-mechanics-protocol-and-gate-checks-26-december-2026) for full test inputs.

- **Unimplemented methods returned HTTP `200`, not `404`.** Calling `POST /api/v1.0/NoSuchClass.NoSuchMethod` returned HTTP `401` (`WWW-Authenticate: KSCBasic`) when unauthenticated and HTTP `200` with JSON `PxgError` `KLSTD 1194` (`subcode 0`) when authenticated. Capability probes must check `PxgError` (`KLSTD 1194`) as well as HTTP `404`.
- **`X-KSC-RequestId` echo.** The server echoed the supplied `X-KSC-RequestId` header verbatim on both unauthenticated `401` and authenticated `200` responses. Server-side log correlation remains unverified.
- **Silent ignore and default traps confirmed live.** `HostGroup.GroupIdGroups` silently ignored an unknown parameter and returned `200 {"PxgRetVal": 0}`. `FilesAcceptor.InitiateFileUpload` silently defaulted an omitted `qwFileSize` (when `nFileSize` was passed) to `0`, failing later during `PUT` with HTTP `500` (`FT 1717`).
- **Action and CRUD parameter mismatches.** `CheckActionState` required `wstrActionGuid` (`KLSTD 1187` on `strActionGuid`), `UpdateGroup` required `nGroup` (`KLSTD 1193` on `nGroupId`), `RemoveGroup` required `nGroup` and `nFlags: 1` (`KLSTD 1187` on `nGroupId` or `nFlags: 0`), and `EventProcessingFactory.CreateEventProcessing2` required `lifetimeSec` (`KLSTD 1187` on `lMaxLifeTime`).
- **Method parity.** `WolSender.SendWolSignal` is present on Linux `17.0.0.3992` (returned `KLSTD 1186` for an empty host list).

## Unknown

The [standalone transport checks](../standalone-validation.md#transport-and-concurrency) cover a released accessor, ended session and aborted MFA. Test the metadata available for denied access, naturally expired sessions, bulk mutation partial failures, `X-KSC-RequestId` server-side log correlation and a lost final reply on the target build. Determine which operations offer independent evidence of the original outcome.
