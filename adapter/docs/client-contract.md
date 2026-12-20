# Client configuration and lifetime

18 December 2026 · Round 2 decisions accepted · Extends the [accepted public API](public-api.md#client-ownership)

## 1. One configuration per client

The host constructs a client at its trust boundary. The first slice covers a direct Administration Server connection. A gateway route will need separate target verification. A device reference cannot select a new endpoint.

```go
type Config struct {
	Endpoint         string
	TargetGeneration string
	ReferenceKey     ReferenceKey
	ServiceMode      bool
	VirtualServer    string
	RootCAs          *x509.CertPool
	Credentials      CredentialProvider
	TOTP             func(context.Context) (string, error)
	Authorize        Authorizer
	Limits           Limits
	Clock            func() time.Time
}
```

The host loads a persistent [reference key and target generation](resource-references.md#encoding-and-ownership) before construction. ReferenceKey is an opaque value created by NewReferenceKey from a copied 32-byte secret with redacted formatting. Reject an unset key or empty generation. Keep the generation stable across normal restarts and replace it on target replacement. Operator token rotation does not change it.

NewClient validates configuration locally and snapshots mutable settings, including a clone of the supplied certificate pool. Store callbacks by reference. They must respect cancellation and must never call back into the same client. Construction opens no connections and requests no secrets. Clock optionally supplies a session-age time source for tests. The library reads no application environment variables and never prompts.

## 2. Destination and trust

Accept an HTTPS origin with an explicit port, such as `https://ksc.example.invalid:13299`. Reject user information, non-root paths, queries and fragments. The adapter supplies the API path. Do not follow redirects or inherit environment proxy settings. Use system roots when RootCAs is nil. A supplied pool replaces system roots for this client. Verify the configured host name in either case. No verification bypass.

Use only the configured primary server's own context. Reject any nonempty VirtualServer in NewClient before calling providers or opening connections. The standalone config exposes no such setting. Narrower group selection belongs to the query. Wider searches require explicit scope and authorization under the [scope rules](integration-concept.md#resource-identity-and-authority).

### Debugging with TLS enabled

For deterministic tests use an HTTPS test server and trust its public test certificate through a client-local RootCAs pool. Capture synthetic requests at that server. Test wrong names and untrusted certificates separately. For the [KSC lab](go-design.md#lab), obtain the public certificate through a trusted channel, verify its fingerprint and connect using the configured certificate name. Inspect TLS handshake errors before attempting login.

For live diagnostics correlate the operation ID with native request IDs. Log only allowlisted method, phase, duration, status, counts and sanitized error codes. Use local HTTP trace hooks for connection reuse and timing. Never dump headers, cookies, request bodies, tokens or passwords. No plaintext transport or debug bypass is needed.

## 3. Credentials on demand

```go
type CredentialProvider func(context.Context) (Credentials, error)

func PasswordCredentials(account, password string) Credentials
```

Credentials is an opaque value with private fields and redacted formatting. The first factory targets an internal KSC account. Reject empty credentials and invalid UTF-8. Add factories for other mechanisms only after Linux verification. Keep secrets out of diagnostics, tool inputs and serialized configuration. Do not include arbitrary provider error text in public errors.

Invoke the provider only when establishing a session, after local admission checks. Obtain a fresh secret on renewal. Bind the account on the first valid credential pair, even if login fails or MFA is abandoned. Reject a different account before the next login attempt. Replacing a secret in a vault cannot invalidate an already active session by itself. On known rotation or revocation the host retires the old client and creates a new one. Do not poll the vault on every RPC.

## 4. Second factor

Call TOTP only for a recognized one-time-code challenge within the initiating call's deadline. A CLI may obtain the code interactively through its host. A non-interactive service can omit the callback. Missing interaction, cancellation or rejection ends the attempt without another password submission. Return a typed authentication error with a reason such as interaction required or enrollment required. Never enroll a factor automatically.

The library owns the [provisional session](research/resource-lifetimes.md) as soon as its identifier arrives. Keep it private during the challenge. End it on abandonment or failure within the cleanup budget. Promote it to the active session only after confirmed authentication.

## 5. Authority and approval

```go
type Authorizer func(context.Context, Intent) error
```

Intent carries the operation, target generation, requested group or device, resolved group ID, selected fields, predicate, ordering and effective limit. The callback receives private copies of mutable parameters. Never include credentials. Evaluate operation-level policy on syntax-valid requests before reference MAC verification and before dispatch, including discovery and direct lookups, so unauthorized callers cannot use `403` vs `404` as a MAC oracle. A denied intent or invalid MAC permits zero RPCs. For references, call the same policy again with verified owner and current group in the resolved intent before disclosure. Distinguish requested and resolved scope explicitly. A permitted intent allows only the bounded prerequisite lookup until this check passes. A moved or inaccessible object outside policy returns the same 404 as a missing object. Never infer current membership from the MAC. Restrict searches to scopes whose native visibility enforces the caller's row permissions. Deny delegated use in the standalone profile. For changes, recheck the resolved effect immediately before mutation. Any authorization error denies the operation. Re-evaluation must never trigger a second human prompt.

A nil Authorize permits only reads within the fixed KSC context for a host acting under its own authority. It permits no mutations. A host acting for another principal through a service account must install a policy bound to that initiator or deny access. The library cannot infer delegation from a login. Create a separate client for a different authorization context. KSC permissions still apply.

The trusted host obtains approval when policy requires it and verifies its binding in the callback. A model-provided flag, arbitrary context value or parsed reference provides no authority. The callback cannot relax library safety checks. This protects calls through the configured client. Code with unrestricted access to the underlying credentials remains inside the host trust boundary.

### REST service construction

The REST command always sets ServiceMode and supplies Authorize bound to its configured operator. NewClient rejects ServiceMode with a nil callback, including for read-only deployments. Direct Go callers acting for themselves retain the default above. The library cannot detect an incorrectly declared deployment. Keep IAM introspection upstream of KSC credentials. See [authorization evidence and verification](research/authorization.md).

## 6. Limits

```go
type Limits struct {
	Timeout        time.Duration
	CleanupTimeout time.Duration
	MaxRows        int
	MaxBytes       int64
	MaxRPCs        int
}
```

Zero selects a finite library default per field. Both the service and NewClient use `Limits.WithDefaults()` to resolve these values. The method returns a copy. Negative values fail construction. Defaults are 15 s for ordinary work, 3 s for cleanup, 100 returned rows, 4 MiB of native response bodies and 16 native attempts. These are safety bounds pending [performance checks](validation-strategy.md#performance-and-limits). The effective deadline is the earlier of the caller deadline and the operation timeout. Include queueing, credentials, policy checks, authentication, reads and the one eligible renewal. Count native attempts and bound response bytes before unbounded decoding. Reject excessive requested rows before dispatch. Follow the [reserved cleanup budget](ksc-transport.md#deadlines-and-recovery) for time, calls and bytes. Per-target concurrency across clients remains a host admission concern.

## 7. Concurrency and session recovery

One client admits one operation at a time for the first slice. This is a [design choice](ksc-transport.md#concurrency-decision) based on limited measurements. Waiting is cancellable. Reuse an authenticated session while valid and track local idle and total session age to rotate before a new pre-handle request at 14 minutes idle or 8 hours total. These are client thresholds. Server settings can expire a session earlier. On an unexpected session-expired `401` before any handle is acquired or mutation is dispatched, clear the dead session and allow at most one bounded re-authentication across the entire operation on explicitly replay-safe reads (never after definitive password rejection). After dispatch of a non-replayable phase, apply [phase-specific recovery](integration-concept.md#failures-and-observable-outcomes). A replacement connection cannot recover an action tied to the old one. A transport failure after a write can leave the outcome unknown.

## 8. Shutdown

The first Close stops admission, wakes queued calls with ErrClosed and cancels active local work. Bound total Close cleanup (operation cleanup plus session closure) by `Limits.CleanupTimeout` (using its finite default when zero). If the deadline expires, retire the transport and report unresolved cleanup. Do not reuse the client. Concurrent calls may cancel their own wait via their contexts. After completion all callers receive the same stored result. The first caller owns cleanup independently of its request cancellation. A confirmed effect remains confirmed. The client never stops a KSC administrative task merely because its owner exits.

## Acceptance examples

| Scenario | Expected observation |
| --- | --- |
| Malformed origin or negative limit | Construction fails without network or provider activity. |
| Untrusted certificate or wrong host | No credential reaches the peer. |
| Two calls under one valid session | One login. A cancelled queued call emits no RPC. |
| Second factor unavailable after a provisional session arrives | One bounded close attempt, classified failure and no login loop. |
| Two initiators share an account, B presents A's reference | B's own policy runs. Intent denial produces no target read. Resolved denial permits only prerequisite reads and discloses no result. |
| Approval covers group A, effective target changes to B | No mutation is dispatched. |
| Close races with a lost final reply | Shutdown is bounded. The operation retains uncertainty and is never replayed. |

These criteria include future delegated and write scenarios. See the [current lab record](standalone-validation.md#adapter-verification) for live coverage and the [regression checks](quality-and-release.md#review-regression-checks) for controlled tests.
