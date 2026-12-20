# KSC transport for the first read profile

18 December 2026 · Implementation in [internal/kscapi](go-design.md#package-boundaries) · [Standalone measurements](standalone-validation.md#transport-and-concurrency)

## Concurrency decision

Start with one operation at a time per client. This keeps session renewal, cancellation and shutdown under one owner. It does impose queueing. On the lab server two overlapping searches shared a session successfully. A second session provided little additional benefit in this small sample. No production queueing requirement or measured bottleneck yet justifies a session pool.

The host bounds requests admitted per target, including waiters. Reject excess caller demand with 429 and target saturation with 503. Start the operation deadline before waiting. A cancelled waiter issues no RPC. Release the client slot after bounded cleanup. No global lock across clients.

Record queue wait separately from login, RPC, decoding and cleanup. If queueing causes missed latency objectives, compare one and two concurrent direct reads against representative inventories under the same total work budget. Require distinct results, no leaked handles, stable tail latency, bounded server load and correct cancellation, expiry and shutdown races. First try two connections sharing one direct session. Coordinate renewal once and prevent an old session from being closed while still in use. Keep gateways and action polling exclusive. Defer that machinery until the comparison warrants it.

## Connection and session ownership

Use one long-lived Go HTTP/1.1 transport per client with verified TLS, explicit connection bounds and the [configured trust rules](client-contract.md#2-destination-and-trust). Reuse connections after consuming bounded responses. Close every response body. On oversize or interrupted reads abandon the connection rather than draining an unlimited stream. Never attach credentials across redirects.

| State | Owner and lifetime | On connection loss |
| --- | --- | --- |
| Direct explicit session | Client, fixed target and authority | A new connection can carry the same valid session for a subsequent eligible call |
| FindHosts / FindGroups accessor | Operation, original session | A known handle can be read or released on a replacement connection in that session on the tested build (`FindGroups` requires `KLGRP_FIND_FROM_CUR_VS_ONLY=true` and `KLSRVH_SLAVE_REC_DEPTH=0`) |
| Asynchronous action | Operation, originating connection | Stop tracking on loss. Never poll on a replacement socket or relaunch to recover status |
| Gateway | Exclusive route and authority | Discard uncertain state. Verify the gateway independently before enabling it |

Use ordinary transport reuse for direct reads. Future connection-bound actions reserve a dedicated ClientConn before creation through terminal polling or cancellation, including delays. Count it against target limits. The [action checker](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00530_a2b34b13591edd83987e08009017e5813.html) requires the originating connection. The accessor experiment does not change this rule.

StartSession is lazy. Record any provisional session before handling a 401 challenge. Promote only after confirmed login. On abandoned MFA, attempt EndSession with the provisional ID as [required by KSC](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00423.html). A failed close leaves remote release unconfirmed. Clear local state, close the connection and record a sanitized cleanup warning. Do not retry credentials or start another session to clean up the old one.

## Deadlines and recovery

Use a single ordinary deadline and cumulative byte and RPC limits across ordinary phases. Before acquiring a resource, reserve enough of the total RPC and response byte budgets for one bounded release per possible handle and any required session close. Refuse acquisition if this cannot fit. Ordinary work cannot consume the reserve. Limit cleanup responses even on error. Report unconfirmed cleanup if any allowance runs out. Each attempt spends budget. Register release immediately after acquiring a handle. On cancellation stop ordinary calls and use a separate finite cleanup context capped by the remaining shutdown allowance. Release known handles before ending their session. If the reply containing a handle was lost, report possible outstanding resources and retire the affected session with bounded EndSession. An HTTP timeout gives no evidence that KSC stopped work.

| Event | First implementation |
| --- | --- |
| Session idle or total age near limit before dispatch | Rotate before a new pre-handle request after 14 minutes idle or 8 hours of local age. Keep active traversal and release on the original session |
| Unexpected session-expired `401` on initial pre-handle read | Clear dead session state; allow at most one bounded re-authentication and replay on explicitly replay-safe pre-handle reads within budget (never after handles or mutations, never after definitive password rejection) |
| TLS trust failure, forbidden request or configured login rejected | Fail without retries or fallback credentials |
| Failure during a submitted RPC (post-handle or non-replayable) | No automatic replay. Preserve useful rows, phase and uncertainty |
| Lost or released accessor | Stop traversal. Never continue in a new session or silently restart search |
| Cleanup failure after successful read | Preserve confirmed data and report a separate warning |

On definitive rejection of the configured password, remember the failure on this client. Fail queued and subsequent requests locally with the same sanitized login failure (HTTP 502) until the operator replaces the client after correcting credentials. Serialize this transition with login. A provisional MFA challenge, ambiguous 401, expired session, operation denial or transport failure cannot establish password rejection. Never infer it from status alone. The [native error catalog](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00351.html) informs the explicit login classifications in [errors.go](../internal/kscapi/errors.go).

Start with zero general application retries (beyond the single bounded pre-handle session renewal above). No retry middleware, background keepalive, backoff loop or circuit breaker. Never mark all KSC POSTs idempotent, and set `Request.GetBody = nil` (wrapping bodies with explicit `ContentLength`) on non-replayable POST requests so `net/http.Transport` can never silently resend across a closed keep-alive socket. Verify actual transport dispatch counts under connection failure. If measurements later justify retries, allow only explicitly replay-safe phases with capped jittered backoff and remaining deadline. Consider a per-target breaker only for sustained transient failures. It cannot replace query limits or admission control.

## Wire decoding and errors

The [KSC 17 protocol](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) and [controlled peer](../internal/kscapitest) now use the same shapes observed in the [adapter run](standalone-validation.md#adapter-verification).

- Send separate base64-encoded UTF-8 user and password attributes for internal KSCBasic login. Successful StartSession returns a string `PxgRetVal`. Later calls send that ID in `X-KSC-Session`. An [MFA challenge](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00423.html) can deliver a provisional ID in that header alongside a non-JSON 401 body. Only a single unambiguous TOTP challenge with a usable provisional session ID triggers the callback. A missing or conflicting ID leaves remote cleanup unconfirmed. Never choose between conflicting IDs to send a factor or close a session.
- Role methods return plain integer IDs including zero. [GetGroupInfoEx](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_abd080cee067e37f8ba3a679b4de43be4.html) requests `id` and `name` and checks the returned ID. The top-level result is a plain object.
- GetHostInfo takes the exact host key in `strHostName` and a field list in `pFields2Return`. Decode its direct result with the same attribute rules as a search row. No chunk accessor is involved.
- [FindHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a04beb606f905303019a2ec3222d77698.html) takes a parenthesized [group predicate](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00002.html), a plain `pParams` object with current-server scope and row cap, and a 60-second lifetime. The count and accessor are separate response fields.
- [GetItemsChunk](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00537_aa2ef644758dc72bf23dc3490fc78cea4.html) returns an actual count and `pChunk.KLCSP_ITERATOR_ARRAY`. Each nested record has a `params` wrapper. [Release](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00537_a86a23acaa4d32103aa8373444b4ed5e0.html) and EndSession accept a successful empty JSON object.

1. Assign an operation correlation ID and a fresh native span per RPC, including cleanup. Send X-KSC-RequestId in the [native format](research/errors.md). Never log credentials, bodies, identifiers or raw error text.
2. Bound bytes before decoding. Inspect HTTP status and challenge headers first. Check for PxgError even on HTTP 200 before accepting method output. A native 404 may indicate an unsupported method. Never translate it blindly into a missing device.
3. Decode a small typed envelope with jsontext.Value for method-specific fields. Preserve integer widths and zero values. Check expected array and params wrappers and required ownership fields. Date and health projections remain disabled. Keep missing, explicit null and malformed values distinct. Follow [KSC presence rules](research/data-and-settings.md). Preserve unknown codes internally. Reject invalid required structures and do not coerce malformed status to healthy.
4. For chunks, cross-check the actual count against decoded rows and requested bounds. Advance by actual rows. Never infer exhaustion from a short read alone. Preserve validated earlier rows on a later failure.
5. The native package reports method, phase, HTTP status, module, code and subcode when available. The root classifies outcome and recovery. HTTP applies the [public error mapping](device-search-http.md#failure-examples). An invalid accessor is a traversal failure, not evidence that the device disappeared.

## Verification still required

Controlled TLS tests cover lost replies, malformed envelopes, oversized bodies, retry detection and cancellation during release. The race suite covers bounded shutdown and cancelled waiters. The [two-reader lab exercise](standalone-validation.md#changes-in-visibility-during-a-session) covers revocation during active sessions. Live checks still need to establish provisional session disposal, idle and absolute expiry and cleanup under interruption. Test action connection loss separately before offering async operations.
