# Interpreting failures in KSC 17

## Documented

The [error table](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00351.html) assigns 1194 to both KLSTD and KLCONN with distinct symbolic names. KLSTD 1184 has subcodes for access failures. SPL 2013 identifies a blocked account after failed logins.

[CheckActionState](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00530_a2b34b13591edd83987e08009017e5813.html) uses STDE_NOACCESS for checking an action from another connection and STDE_UNAVAIL for polling too soon. Returning a finalized status removes the action and invalidates its identifier.

The [protocol specification](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) defines backward compatibility such that KSC silently ignores unrecognized input parameters and fills omitted parameters with zero, `false`, empty string or `null` defaults; unimplemented methods return HTTP `404 Not Found`. It also requires sending `X-KSC-RequestId` (`<8-byte-hex-trace>_<8-byte-hex-span>`) on every request for server-side tracing, and notes that `Negotiate`/`NTLM` integrated authentication is Windows-only.

Under [Two-factor authentication](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00423.html), `Session.StartSession` returns HTTP `401 Unauthorized` with `WWW-Authenticate: KSCMFA` and a created `X-KSC-Session` header requiring `Session.EndSession` on abort.

Native bulk mutation signatures vary widely: [HostGroup::MoveHostsToGroup](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a0983a9e1fa09f4e2cd741cf4bdb5ec92.html) and [HostGroup::RemoveHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a4b8e307a921455fe3b09a3615dbeb2f0.html) return `void`, while [HostGroup::UpdateHostsMultiple](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_ad3082241c884af461119ccc10787fa62.html) caps input at 100 hosts and returns only failed host IDs without per-target error causes. `RemoveHosts` moves managed hosts to "Unassigned computers" but permanently deletes hosts already in "Unassigned computers" or its subgroups.

## Inferred

Classify a failure using the native module, code, available subcode, method and operation phase. A failed status check alone cannot establish that the action failed. If the final reply is lost, a subsequent missing identifier cannot tell the caller whether the action succeeded. HTTP 200 without `PxgError` never proves by itself that a safety or scope parameter was recognized and enforced. Retrying `RemoveHosts` after an uncertain outcome can escalate a move into irreversible deletion.

## Unknown

The [standalone transport checks](../standalone-validation.md#transport-and-concurrency) cover a released accessor, ended session and aborted MFA. Test the metadata available for denied access, naturally expired sessions, bulk mutation partial failures, Linux-build HTTP `404` capability parity, `X-KSC-RequestId` log correlation and a lost final reply on the target build. Determine which operations offer independent evidence of the original outcome.
