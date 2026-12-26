# File transfer evidence for KSC 17

## Documented

The [protocol](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) supports ranged downloads. A partial response can cover a different range from the request. For uploads, the protocol requires partial PUT requests with a mandatory `Expect: 100-continue` header (the client must wait for `100 Continue` or a final response before sending the body), recommends chunks not exceeding 1 MB, specifies an optional whole-file `Sha256` header, returns `201 Created` when data is accepted or already present, and closes the TCP connection on HTTP `413` (requiring reconnect with a shorter range).

[InitiateFileUpload](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00553_ad3c780e24cd3212e7ffb5636e5ed93fa.html) supplies a temporary URL and identifier. Completion, cancellation or server restart invalidates the URL. The temporary file can expire. [CancelFileUpload](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00553_a3ffde5d0185520dc0db827045fbfc50c.html) removes uploaded parts. [SaveFile](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00552_aa53adbcba2e6b8481ff5c2584dabae43.html) makes a temporary file permanent.

## Inferred and unknown

Range support alone cannot establish that the source stayed unchanged. A part acknowledgement alone cannot establish integrity or persistence of the complete file. Because `413` closes the TCP connection, interleaving uploads with connection-bound state (such as active async actions) risks losing that state. No live observations. Check `Expect: 100-continue` handling, `413` reconnect recovery, whether `201 Created` on matching whole-file `Sha256` skips the whole file or only the current range, a lost final response, offset recovery, replay of an acknowledged part, digest mismatch, transfer limits and cleanup after restart before promising recovery.

**Observed (KSC Linux 17.0.0.3992, 26 December 2026).** See [standalone-validation.md](../standalone-validation.md#live-w0-protocol-and-gate-checks-26-december-2026) for details. `FilesAcceptor.InitiateFileUpload` requires both `bIsArchive` and `qwFileSize`. Omitting `qwFileSize` caused the `PUT` request to fail with HTTP 500 `FT 1717: Checksum verification failure`. A raw `PUT /FTFU/<id>` carrying `Expect: 100-continue`, `Content-Range`, `Content-Length`, `Sha256` and `X-KSC-Session` completed the `HTTP/1.1 100 Continue` to `HTTP/1.1 201 Created` handshake. `FilesAcceptor.CancelFileUpload` returned `{}`. Unfinished uploads also disappeared on session closure (`FT 1681`).
