# Quality and release plan

19 December 2026 · Checks for the implemented standalone profile and gates for a future release

The current [contract](openapi.yaml) covers roots, device field discovery, direct lookup and bounded direct search with native display name filtering and ordering. The [CI workflow](../../.github/workflows/adapter.yml) and [local KSC verification](standalone-validation.md#adapter-verification) exercise that scope. There is no published release or production image. Additional filters, sort keys and child navigation require separate evidence before inclusion.

## Evidence per change

Run from the module root with Go 1.27.5 and golangci-lint v2.16.0. Use Python 3.13 in a temporary environment for the contract check. Python is used by verification and local packaging. The adapter runs without Python.

```sh
test -z "$(gofmt -l .)"
go vet -tags=live,contract ./...
golangci-lint run --build-tags=live,contract ./...
go test -race -count=1 -tags=live ./...
go mod verify
go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 -show version ./...
```

```sh
venv=$(mktemp -d)
python3 -m venv "$venv"
"$venv/bin/python" -B -m unittest discover -s scripts -v
"$venv/bin/python" -m pip install -r internal/httpapi/testdata/requirements.txt
PATH="$venv/bin:$PATH" go test -count=1 -tags=contract -run '^TestOpenAPIContract$' ./internal/httpapi
```

The `live` tag compiles three opt-in tests. Unset `KSC_LIVE_TEST`, `KSC_TEST_BINARY` and `KSC_TEST_IMAGE` for the ordinary suite. Use `-v` to see the skips. Only the [lab test](#ci-and-the-live-lab) needs a KSC account.

| Check | Exercise | Block on |
| --- | --- | --- |
| Unit and fuzz | Reference codec, query translation, typed KSC values, budgets, outcome classification | Wrong target accepted, wildcard expansion, panic, loss of a present zero or unbounded input |
| Integration | Real Go client and handlers against a controlled TLS peer with scripted replies and call counts | Unexpected login or replay, leaked handle, deadline overrun, missing cleanup evidence or secret in a log |
| HTTP contract | Exercise every enabled route, including failures, through the HTTP handler and compare with direct Go results | Schema, status, header or semantic mismatch |
| End to end | Run the built binary and image against an isolated standalone KSC installation | Unauthorized disclosure, wrong results, missing evidence or installation requiring undeclared infrastructure |

Write a failing regression test for each defect. Run deterministic checks on every change. Seed fuzz tests with real shapes stripped of identifiers. Run longer fuzz campaigns on trusted builds and retain minimized failing inputs. Use bounded waits, fake clocks where practical and explicit synchronization for shutdown and cancellation races. A skipped lab test must remain visible as skipped.

## Contract first

Keep [OpenAPI](openapi.yaml) authoritative for paths, parameters and wire shapes. The [contract test](../internal/httpapi/openapi_test.go) checks the handwritten net/http handlers and validates captured requests and responses with a [test-only validator](../internal/httpapi/testdata/check_openapi.py). No runtime schema engine or generated domain types. Reconsider generating private HTTP bindings when repeated drift or mapping work justifies the cost. Require deterministic regeneration and a clean diff before adopting a generator.

1. Parse the document with a 3.1 validator. Validate examples and resolve references. Compare the set of registered method/path pairs and operation IDs with the contract in both directions. Check authentication and no-store headers on errors too.
2. Run a pinned [oasdiff](https://www.oasdiff.com/) locally against the merge base and the last published specification for each supported major. Until a release exists, use the merge base only. Fail if an expected baseline is missing. Do not send private specifications to an external service.
3. Exercise behavior invisible to schema comparison. Check direct membership, projection defaults, stable reference round trips, field permissions, exact returned count, unknown coverage, error classification and omitted versus explicit zero limits. Replay old client fixtures against the candidate. A green schema diff cannot waive a behavior regression.
4. Compare each advertised type, operator and sort capability with the authorized catalog for the fixture. Verify advertised operations execute and unavailable ones are rejected before native search. Keep this table in one place in the Go implementation.
5. For an incompatible change follow the [major migration and EOL policy](rest-conventions.md#moving-to-another-major). Maintain the previous contract through its published support window.

oasdiff v1.46.0 reported no breaking schema changes against unpublished revision `6285b72`. There is a behavioral change. Clients requesting literal constraints must now send both `name` and `include=constraints`. A named query alone returns compact metadata.

An earlier implementation review compared the specification to the unpublished draft at `bf103ed` with oasdiff v1.46.0. Its nine breaking changes remove three unrouted operations (children, fields and detail), two unsupported search members (`filter` and `sort`) and three unavailable field values, and limit the projection to one field. Four warnings cover the group-reference pattern and composition of response schemas. That historical comparison predates field discovery, direct lookup, filtering and ordering. Repeat the comparison for each candidate. Clients generated from the older draft need regeneration.

## Review regression checks

The [independent review](independent-technical-review.md) and [second-round technical review](independent-technical-review-round-2.md) supply the reproductions. Require these checks for the corresponding features before publication. Additional filter operators remain future work.

| Area | Acceptance |
| --- | --- |
| Authority | With unchanged keys and active session, move a device into a denied scope. Verify concealed detail. Compare one visible row at limit one with and without a hidden row. Require identical public data and coverage. Reject a wrong-owner lookahead without disclosing any page. Verify operation-level denial (`403`) runs before reference MAC verification so invalid and valid tags return identical `403` to unauthorized callers. |
| Construction and login | Reject named virtual servers without provider or network access. Script an explicit password rejection with queued and sequential calls. Expect one StartSession until client replacement. Test MFA, proactive idle/age rotation, single pre-handle `401` session renewal and transient failures separately. Verify `Request.GetBody == nil` prevents hidden transport POST replays. |
| JSON and HTTP | Reject case variants, escaped duplicate keys, invalid nested members, trailing values, malformed query percent-encoding, non-decimal `limit` (`+50`, `050`), invalid `Content-Type` (`415`) and oversized filter values (`>256`) before KSC. Accept exact integral JSON spellings. Reject a fraction that would round to an integer in float64. Verify unauthenticated unknown paths and wrong methods return `401` Problem JSON (never plain-text `ServeMux`) and authenticated `404`/`405` return Problem JSON with `X-Request-ID` and `Cache-Control: no-store`. Verify fixed-length digest comparison for Bearer tokens. |
| Diagnostics | Reject fixtures with mismatched returned count, embedded error or warning `status`, problem status different from HTTP, duplicate `Device.issues` entries for one field, or an `issues` entry for a populated field. Preserve Get success on later Close failure. |
| Cleanup | Consume the last ordinary RPC and bytes acquiring a handle. Cancel and shut down. Observe one bounded release before session close (bounded by `Limits.CleanupTimeout` on `Close()`) and an independent warning if release fails. |
| Discovery and status | Run the published Go query and equivalent HTTP request. Compare compact and expanded field responses. Match `minLength`, `maxLength` and ECMA-262 `pattern` against Go rune/RE2 validation in Search for a literal, empty string, `>256` chars, wildcard and NUL. Deny hidden fields without leaking constraints. Repeat the [live status check](standalone-validation.md#device-search) for the three documented codes on a new build. Exercise unrecognized codes with a controlled peer. |
| Installation and probes | Exercise [fd-based secret checks](operations.md#secret-checks-at-startup) on first startup and after rotation in binary and container (including `0400`/`0600`, `0:65532` `0440`, `0644` rejection and `EOPNOTSUPP` ACL fallback). Verify `healthcheck` against both wildcard container listeners and operator-replaced CA-signed certificates without secret-file access, and verify startup timeout-ordering validation. |

## Local Linux candidates

Use a clean tracked checkout, Git, Go 1.27.5, Python 3.13 and a local Docker engine with Buildx. Run from the `adapter/` directory. The [packager](../scripts/build_candidate.py) uses a Git archive of `HEAD`, which excludes untracked files. It checks that BuildKit exposes only `go.mod`, `NOTICES.txt` and production Go sources to `COPY`, excluding test files and the controlled KSC peer.

The packager refuses to overwrite an existing output directory. It checks both local tags for conflicts before creating either. If tagging or the final directory rename fails, it attempts to remove only the tags it created that still point to the same images. Run one build at a time for a given revision on a shared daemon.

```sh
docker buildx build --check .
python3 -B scripts/build_candidate.py
revision=$(git rev-parse HEAD | cut -c1-12)
(cd "dist/$revision" && shasum -a 256 -c SHA256SUMS)
```

On Linux, `sha256sum --check SHA256SUMS` also works. The [Dockerfile](../Dockerfile) uses a digest-pinned Go builder for [cross-compilation](https://docs.docker.com/build/building/multi-platform/#cross-compilation). Compilation has no network access. The builder fixes runtime file and directory timestamps, and [SOURCE_DATE_EPOCH](https://github.com/moby/buildkit/blob/master/docs/build-repro.md#source_date_epoch) sets image metadata from the commit time.

For each of `linux/amd64` and `linux/arm64`, two uncached builds must produce the same local image ID. The packager checks every saved layer and compares the embedded binary byte for byte with a separate host Go build. It creates local tags `ksc-api-adapter:local-<12-hex-commit>-<arch>` and writes two executable archives with license notices, `openapi.yaml`, `build.json` and `SHA256SUMS` in `dist/<12-hex-commit>/`. The manifest records local image IDs, binary and CA bundle hashes and the source revision. These are unsigned local results. A local image ID does not identify a published registry manifest.

Run the image test once per executable platform. Use a matching host or configured emulation. Replace `amd64` with `arm64` for the other image.

```sh
revision=$(git rev-parse HEAD | cut -c1-12)
KSC_TEST_IMAGE="ksc-api-adapter:local-$revision-amd64" \
go test -race -count=1 -tags=live -timeout=3m -v -run '^TestContainerImage$' ./cmd/ksc-api-adapter
```

The [image test](../cmd/ksc-api-adapter/image_test.go) checks startup permissions, TLS refusal, local readiness during an upstream failure and clean Docker stop. It compiles a separate test process into an ephemeral volume to exercise the exact image executable with a loopback-only TLS peer. The [signal test](../cmd/ksc-api-adapter/binary_test.go) holds an active search while sending SIGTERM, then verifies delivery, release and session close. To run it directly against a native executable, use the following command after the [local build](../README.md#start-here).

```sh
KSC_TEST_BINARY="$PWD/ksc-api-adapter" \
go test -race -count=1 -tags=live -v -run '^TestBinaryShutdownDuringSearch$' ./cmd/ksc-api-adapter
```

## Offline signed preview

The local preview adds release metadata, per-platform SPDX SBOMs and in-toto SLSA provenance to the reproducible candidates. It uses Syft v1.58.0 and Cosign v3.1.7. Keep both tools on `PATH`. The provenance identifies this local operator build; it does not claim a hosted builder or SLSA assurance level. Image subjects use local immutable image configuration digests. Registry manifest signatures require publication and remain a promotion step.

Use a separate local test key outside the checkout. The key is never copied into artifacts. For example, generate one in a private temporary directory with `cosign generate-key-pair --output-key-prefix /private/path/preview-test`, then run:

```sh
python3 -B scripts/prepare_preview.py \
  --key /private/path/preview-test.key \
  --public-key /private/path/preview-test.pub
revision=$(git rev-parse HEAD | cut -c1-12)
python3 -B scripts/prepare_preview.py \
  --verify "dist/$revision-v0.1.0-local-preview" \
  --public-key /private/path/preview-test.pub
```

The script starts the candidate builder if necessary, checks its checksums, scans the exact archived executables and local image IDs, signs `SHA256SUMS` without a transparency-log upload, and verifies before finalizing. Verification requires an independently trusted public key; the bundled `local-test.pub` is only a convenience copy. It checks the complete artifact inventory, rejecting additions, changed artifacts and an unexpected signing key. Keep the public key's trust channel separate from the artifact directory. A local test signature is evidence of this offline verification, not a protected production release identity.

Reproduction compares two uncached image builds and a separate host binary build for each platform. SBOM timestamps, signatures and provenance are not claimed byte-for-byte reproducible. `release.json` records the preview distribution and Go module version, REST major, exact specification hash, tested KSC build and tool versions. The signed manifest covers that metadata, binary archives, specification, SBOMs, provenance and public key. Neither this command nor verification creates Git tags, release objects or registry writes.

## CI and the live lab

**Opt-in verification.** Select an isolated KSC Linux 17 installation with a known certificate and an explicitly authorized internal reader. The test passes the password file through the [startup permission checks](operations.md#secret-checks-at-startup). Replace each example value. No password is passed on the command line.

```sh
KSC_LIVE_TEST=1 \
KSC_LIVE_ENDPOINT=https://ksc.example.invalid:13299 \
KSC_LIVE_ACCOUNT=reader \
KSC_LIVE_PASSWORD_FILE=/private/path/reader-password \
KSC_LIVE_CA_FILE=/private/path/verified-ksc.pem \
go test -race -count=1 -tags=live -run '^TestLiveKSCMilestone1$' -v ./cmd/ksc-api-adapter
```

The default run starts the service in the test process. To test a local image, additionally set `KSC_TEST_IMAGE` to its tag or ID and `KSC_LIVE_NETWORK` to a trusted Docker bridge with access to the configured endpoint. Use a KSC name resolvable inside that network. The host must reach the ephemeral loopback port published by Docker. Only use a trusted Docker daemon and a verified local image, since the test stages credentials in a private temporary volume.

The [test](../cmd/ksc-api-adapter/live_ksc_test.go) initializes temporary configuration, starts the service twice, probes readiness, reads both roots and checks bounded searches. After rotation it verifies a 401 for the old token and uses the saved reference before reading roots again. It checks zero KSC calls on readiness and rejected authentication, log redaction, release of each observed accessor and session shutdown without editing KSC policy. Inventory size is installation-specific. Use a fixture with at least two unassigned devices to exercise truncation.

**Pull request.** Run formatting, go vet, lint, race tests on a supported runner, contract checks and the redaction suite. Verify module contents, run go mod verify and [govulncheck](https://go.dev/doc/security/vuln/). Record scanner and database versions. Separate reachable findings from inventory reports. Untrusted changes get read-only permissions, no signing identity, no KSC credentials and no access to the lab host.

**Push to main.** The separate packaging job checks both image builds, validates the archives and runs the amd64 image on the native runner. It does not publish artifacts, run the arm64 image or use KSC credentials. Execute the other platform and the live lab separately.

**Trusted candidate.** Build once from a clean immutable revision. Pin the Go toolchain, build tools, CI actions and image bases. Execute the following checks on an isolated runner with an operator-approved KSC installation or a separately consented ksc-in-a-box project. Never accept vendor terms on behalf of arbitrary CI users. Use a unique project, fresh volumes, explicit network isolation and runtime secrets. Do not reuse a developer installation or grant untrusted code access to Docker.

- Record lab revision, product build, CPU architecture, emulation, account rights and certificate provenance. Assert KSC reachability with verified TLS, then exercise the adapter over HTTPS. A health check is insufficient.
- Create two visible test devices and a denied scope. With two differently restricted KSC accounts use separate single-operator deployments. Verify the denied scope with a known valid reference in the same test key and target generation, so a failed MAC cannot masquerade as an authorization check. Verify denial after a rights change as well. Snapshot explicit and inherited ACLs separately and verify [restoration of inheritance](standalone-validation.md#two-readers-on-the-candidate-images) after cleanup.
- Exercise roots, targeted field discovery and search at limit one. Read a returned device by reference. Restart with the same configuration. Test stale references, operator token replacement, timeout, cancellation, partial data and shutdown. Use a controlled peer for faults that cannot be produced reliably in KSC. Label simulated evidence.
- Run the same smoke path against the exact release image. Validate the optional lab overlay separately before advertising the sidecar. Retain sanitized evidence and clean up only resources created by this run, even on failure.

The [live matrix](validation-strategy.md#live-verification-matrix) remains authoritative for additional capabilities. Unshipped features such as uploads, gateway actions, telemetry export and writes are outside this release.

## Version and publication

Use SemVer for the adapter distribution, starting with a proposed v0.1.0 preview. Keep the REST major, specification revision, Go module version and tested KSC builds explicit in each release manifest. A preview tag does not declare v1 stable. Keep the Go module aligned with the distribution while both ship together. Check exported Go compatibility independently of HTTP.

1. Produce platform binaries with fixed flags, trimmed paths and deterministic archive metadata. Record source revision, toolchain, flags and dependency digests. Rebuild on a clean runner and compare unsigned binary SHA-256 values. Compare image contents per architecture separately from timestamps, signatures and attestations. Investigate differences before claiming reproducibility.
2. Generate an SPDX SBOM per binary distribution and [image platform](https://docs.docker.com/build/metadata/attestations/sbom/). Include OS packages and embedded Go dependencies as applicable. Produce SHA-256 checksums and provenance linking the exact artifacts to their source and build. Exclude KSC packages, test data and secrets.
3. Sign the checksum manifest covering archives, specifications, SBOMs and provenance. Sign the image by immutable digest. Use a protected release identity and [Cosign verification](https://docs.sigstore.dev/cosign/verifying/verify/) with the expected issuer and signer identity. Verify from a clean environment before promotion. Reject a modified artifact and an unexpected signer. Publish verification instructions and bundles alongside the release.
4. Promote the tested digests without rebuilding. Publish supported platforms, known limits, upgrade and rollback instructions, and any deprecation notice with its explicit EOL instant. Never overwrite an existing version. Roll back to a previously verified digest and compatible configuration while preserving keys and target generation for an unchanged installation.

## First community release decision

The [child group gate](resource-references.md#child-group-release-gate) was evaluated on KSC Linux 17.0.0.3992. The [observed identifiers and permissions](standalone-validation.md#child-group-identity) support a root-only release. Keep child navigation, child schemas and selectors out of the contract, Go exports, route registration and examples. Reconsider them only after the missing evidence is available. Verify the exact published profile before promotion.

Require a recorded pass for every published operation, local install and container smoke tests, restricted-account isolation, TLS rejection, lifecycle and [diagnostic acceptance](observability.md#acceptance). Verify finite defaults and overload behavior under representative load. Include the current identity and MFA limitations in the release notes. Do not advertise unattended MFA, PAT or multi-user delegation without separate evidence. Block publication on an unresolved authorization bypass, secret leak, unbounded resource use, failed artifact verification or missing evidence for a claimed platform.
