# File transfer integrity and interruption

Type: grilling
Label: wayfinder:grilling
Status: resolved
Assignee: solovey
Blocked by: 07

## Question

How should transfer identity, size limits, completion, integrity and partial cleanup behave when a connection breaks? Decide when resumption is safe.

## Answer

1. Separate the server reference, file metadata and streamed content. Avoid requiring whole-file buffering or text encoding.
2. Consumers choose local paths, sources and destinations. The integration owns the KSC transfer protocol.
3. Check actual byte counts, range coverage, available trusted digests and applicable completion acknowledgements. Report completion separately from verified integrity. Respect documented per-request limits. The [file evidence](../../../docs/research/files.md) establishes no universal total size limit.
4. Resume only within the current operation with a confirmed position and unchanged source. Otherwise restart only if safe under the [recovery rules](06-errors.md). A lost final acknowledgement alone cannot justify replay. No persistent progress store.
5. The creating operation owns temporary files. Use them within that operation, attempt supported cancellation for interrupted uploads and report cleanup failures separately. Permanent storage requires explicit intent.
6. Share transfer behavior internally among resource operations. Defer a public file storage interface until a consumer needs it.

**Boundary check.** If the server returns fewer bytes than requested, advance by the verified range. Never report success with gaps or silently concatenate data from different source versions.
