# File transfer evidence for KSC 17

## Documented

The [protocol](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) supports ranged downloads. A partial response can cover a different range from the request. For uploads, the protocol requires partial PUT requests with a mandatory `Expect: 100-continue` header (the client must wait for `100 Continue` or a final response before sending the body), recommends chunks not exceeding 1 MB, specifies an optional whole-file `Sha256` header, returns `201 Created` when data is accepted or already present, and closes the TCP connection on HTTP `413` (requiring reconnect with a shorter range).

[InitiateFileUpload](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00553_ad3c780e24cd3212e7ffb5636e5ed93fa.html) supplies a temporary URL and identifier. Completion, cancellation or server restart invalidates the URL. The temporary file can expire. [CancelFileUpload](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00553_a3ffde5d0185520dc0db827045fbfc50c.html) removes uploaded parts. [SaveFile](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00552_aa53adbcba2e6b8481ff5c2584dabae43.html) makes a temporary file permanent.

## Inferred and unknown

Range support alone cannot establish that the source stayed unchanged. A part acknowledgement alone cannot establish integrity or persistence of the complete file. Because `413` closes the TCP connection, interleaving uploads with connection-bound state (such as active async actions) risks losing that state.

## Observed on KSC Linux 17.0.0.3992 (26 December 2026)

See the [standalone verification record](../standalone-validation.md#filesacceptor-chunked-upload) for exact inputs and outcomes.

- **Exact RPC shapes.** `InitiateFileUpload` takes `bIsArchive` (boolean) and `qwFileSize` (unsigned long) and returns `wstrFileId` and relative `wstrUploadURL` (`/FTFU/<32-hex-id>`). `CancelFileUpload` takes `wstrFileId` and returns `200 {}`.
- **Silent default on omitted `qwFileSize`.** Passing `nFileSize` instead of `qwFileSize` succeeded at initiation, defaulted file size to `0`, and failed at `PUT` time with HTTP `500`, `X-KSC-ErrorModule: FT`, `X-KSC-ErrorId: 1717` (`Checksum verification failure`).
- **Auth and `Expect: 100-continue`.** Active URLs answered `HTTP/1.1 100 Continue` before body transmission and `HTTP/1.1 201 Created` (`Content-Length: 0`) on valid ranges. Omitting `X-KSC-Session` returned `100 Continue`, read the body and then returned HTTP `401 Authentication required`.
- **Cancellation and session closure.** After `CancelFileUpload`, a subsequent `PUT` with `Expect: 100-continue` returned HTTP `403 Forbidden` before `100 Continue`. Unfinished uploads disappeared on session closure (`FT 1681`).
- **`201 Created` does not prove digest enforcement or URL invalidation.** Replaying part 1 after uploading all `2048` bytes, sending an all-zero `Sha256`, sending a chunk-only `Sha256` on part 1 of 2 and omitting `Sha256` all returned HTTP `201 Created`. A single `PUT` of `1 MiB + 1` byte (`1,048,577` bytes) also returned HTTP `201 Created` without HTTP `413`.

## Remaining unknowns

Check the exact server-side HTTP `413` threshold and reconnect recovery, whether `Sha256` is verified on downstream consumption (`SaveFile` or package import) rather than during `PUT`, whether matching `Sha256` deduplicates or skips ranges, lost final responses, offset recovery and cleanup after server restart before promising recovery.
