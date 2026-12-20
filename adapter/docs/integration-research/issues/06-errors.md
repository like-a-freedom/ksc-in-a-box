# Failures and observable outcomes

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 04

## Question

How should consumers distinguish rejection, partial effect, unknown outcome and cleanup failure? Preserve actionable diagnostics without exposing credentials. Test a successful write followed by a lost response.

## Answer

Separate outcome, cause and safe recovery. Expose only distinctions that affect the caller's next decision. These are semantics, with no mandatory response envelope. See [KSC failure evidence](../../../docs/research/errors.md).

- **Outcome** is relative to the promised operation. Distinguish succeeded, accepted, in progress, rejected before execution, failed, partially succeeded, confirmed cancelled and unknown. Task launch and task completion are separate promises. Failure and cancellation alone do not prove rollback.
- **Cause** has a stable code and category. Use validation, authentication, authorization, not found, conflict, precondition, unsupported, expired, unavailable, timeout, transport, protocol, integrity, internal or unknown when supported by evidence.
- **Recovery** can indicate retry, retry later, reauthenticate, refresh, reconcile, correct request, do not retry or unknown. Reauthentication alone never authorizes replay.
- **Retries** have one owner in the integration. Bound attempts and delay by the shared deadline. Require proven replay safety for the specific phase, including reads that consume state. Respect server delays.
- **Batch results** include counts and accessible per-target outcomes, paged when needed. Never replay a mixed batch indiscriminately.
- **Completeness** distinguishes complete, intentionally truncated, partial due to unavailable data and unknown. A successful limited search can be truncated. Surface missing sources even if a limit also applies.
- **Diagnostics** expose a safe explanation and correlation ID alongside the public outcome, code, category and recovery where applicable. Keep module, native code and subcode, method, phase, HTTP status, attempts and sanitized detail in technical diagnostics. Exclude credentials, tokens, session IDs and sensitive arguments.
- **Operation context** carries correlation, authority, target, deadline, cancellation and applicable execution limits across all native calls. Allow a separate bounded cleanup budget.

**Boundary checks.** A lost reply after dispatch of a non-repeatable write means unknown outcome and reconciliation. A confirmed save followed by cleanup failure remains successful with a separate diagnostic. Neither case warrants automatic resubmission.
