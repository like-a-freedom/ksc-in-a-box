# Session isolation and recovery

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 02, 03, 06, 14

## Question

Which context permits reuse, what invalidates it and who cleans up after abandonment? Walk through reconnect, expiry, changed privileges and concurrent gateway calls.

## Answer

1. Use explicit KSC sessions via `Session.StartSession` and `X-KSC-Session`. Add connection-based authentication only if a concrete requirement emerges. Credential choice is separate.
2. Open one session lazily per client and reuse it while valid. End it on client shutdown. Omit background pings, persistent session storage and custom session pools.
3. Bind a client to one target, virtual server context, authorization context and route. Use a separate client when any changes. Invalidate the session on confirmed credential or permission changes. A route change can require a new client without changing resource identity.
4. Serialize RPCs within each client, including gateway calls. Independent clients may run concurrently. Keep the originating connection for sequences that require it. Revisit parallelism only with measured evidence.
5. Apply [recovery rules](06-errors.md) independently of reauthentication. Replace transport where allowed. Renew an expired session on demand. A lost collection may require a fresh safe search or an expired continuation. Reconcile lost action tracking or uncertain writes and report unknown when unresolved. Access denial alone does not justify login retries.
6. Each operation owns its temporary resources and attempts bounded cleanup on success, error or cancellation. The client owns session closure. After a crash rely only on documented server expiry. Defer ownership of work that outlives a call to [Long-running work and cancellation](09-actions.md).

See [lifetime evidence](../../../docs/research/resource-lifetimes.md). Verify reconnection, expiry, privilege changes and gateway serialization on the target build.
