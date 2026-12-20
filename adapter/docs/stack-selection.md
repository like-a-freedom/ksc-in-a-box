# Technology choice for the KSC integration

18 December 2026 · Go selected · [Standalone authentication checked](standalone-validation.md) · Go integration pending

Go supports a standalone REST server and direct reuse of the same operations by Go consumers.

| Responsibility | Selection |
| --- | --- |
| Library | Go modules. The proposed minimum is Go 1.26 for [net/http.ClientConn](https://pkg.go.dev/net/http#ClientConn). Verify the minimum on the standalone build. |
| Execution | Context-aware calls, bounded goroutines where needed, standard streaming interfaces |
| Transport | HTTP/1.1 over verified TLS using net/http, crypto/tls and crypto/x509 |
| Protocol | encoding/json with explicit KSC type handling, preserving raw unknown values and numeric precision |
| MCP | [Official Go SDK](https://github.com/modelcontextprotocol/go-sdk) in the future MCP adapter only |
| CLI | Go command using standard flags initially. Choose a framework only if the command grammar warrants it. |
| Diagnostics and tests | [Structured logs and local request tracing](observability.md), testing, httptest, fuzz tests, go vet and the race detector |

See [Go package design](go-design.md) for the dependency boundaries and test sequence.

## Upload decision

Use a dedicated HTTP/1.1 request with `Request.Close = true` for each upload range in the first implementation. Require a known length, a bounded context and a positive continue timeout covering the request deadline. Gate reads of the body on [Got100Continue](https://pkg.go.dev/net/http/httptrace#ClientTrace) using concurrency-safe state. Fail closed if the transport tries to read before the signal. Keep the upload off the connection reserved for action polling. Verify that the KSC upload operation permits connection changes before enabling it.

On Go 1.27.5, the [transport implementation](https://go.dev/src/net/http/transport.go) can send the body after an early final response to keep a connection reusable. Closing the request avoids this path. Treat this behavior as version-sensitive and retain regression tests. One TLS handshake per range costs latency. Measure it before considering reuse.

### Follow-up experiment

A temporary Go 1.27.5 probe on macOS arm64 used a loopback TLS peer with a trusted test certificate, a four-byte PUT, a 300 ms context deadline and a one-second continue timeout except in the final case. The peer read the actual bytes after sending headers. The following assertions passed.

| Peer behavior | Client result | Body bytes observed |
| --- | --- | --- |
| 100 followed by 201 after the body | 201 | 4 |
| Immediate 201 | 201 | 0 |
| Immediate 413 | 413 | 0 |
| Silent peer | Context deadline exceeded | 0 |
| Silent peer with a deliberately short 20 ms continue timeout | Body reader refused access | 0 |

This resolves the earlier local failure for the tested configuration. It does not establish server compatibility, digest semantics or safety in all response races. The probe was discarded. Reproduce it as a permanent test before implementing uploads.

## Earlier comparison before the Go decision

Exploratory tests on macOS arm64 used synthetic peers and a four-byte PUT with a known content length and `Expect: 100-continue`. They tested protocol behavior, not throughput. No KSC instance was involved.

| Peer response | Go 1.27.5 standard transport | Go with guarded body reader | Hyper 1.13.1 with gated body |
| --- | --- | --- | --- |
| 100 then 201 | 4 bytes | 4 bytes, 201 | 4 bytes, 201 |
| Immediate 201, connection kept open | 4 bytes | 0 bytes, read error | 0 bytes, 201 |
| Immediate 413, connection kept open | 4 bytes | 0 bytes, read error | 0 bytes, 413 |
| No reply | 4 bytes after wait | 0 bytes, read error | 0 bytes, deadline |

Go used loopback TCP, a 50 ms continue timeout and, in the guarded case, a reader that returned an error unless the [100 callback](https://pkg.go.dev/net/http/httptrace#ClientTrace) had fired. Hyper used an in-memory duplex stream, a body pending until the 100 callback and a 90 ms request deadline. The driver was stopped after a final response or timeout. The keep-open 413 deliberately tests an early rejection independently of KSC's documented connection close. The Go observations apply to these attempts only. Neither implementation was tested for all timing races.

A separate Go TLS probe reused a single ClientConn for three requests. After the server closed it, the fourth request failed without redispatch. Equivalent Rust TLS verification remains pending. Temporary probes were discarded. Reproduce the cases as regression tests with a common TLS peer before relying on them.
