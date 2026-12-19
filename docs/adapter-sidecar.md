# Optional REST adapter for the community lab

19 December 2026. The launcher supports locally built unsigned adapter images. No published image is assumed. The default launch retains the three core services. Only `--with-adapter` loads the [optional profile](compose.adapter.example.yaml).

Build an image in the sibling ksc-api-adapter checkout following its operations guide. Verify the KSC public certificate through a trusted channel and supply a dedicated reader account with Basic read access on the server. Account creation, permission grants and MFA policy remain operator tasks. Never reuse the lab administrator for normal operation.

```sh
scripts/stack launch --with-adapter \
  --adapter-image ksc-api-adapter:local-REVISION-arm64 \
  --adapter-account reader \
  --adapter-password-file /private/path/reader-password \
  --adapter-ca-file /private/path/verified-ksc.pem
```

Keep the same `-f` and `--emulation` options used for the existing lab. The image must already exist locally; startup never pulls it. A published digest may be supplied once available. The adapter architecture is independent of the server's amd64 requirement.

The launcher uses the image's offline `init` command once, with the actual server network alias and internal port 13299. Only a disposable private staging directory is writable. The resulting seven files are saved in `secrets/adapter`, excluded from Git. No server volume, bootstrap token or Docker socket is mounted in the adapter. The supplied public certificate is never fetched or trusted automatically.

The adapter runs with the host's numeric UID and GID so private bind-mounted files retain their owner; the default overlay user outside the launcher is 65532:65532. The image validates permissions at startup. Provision compatible ownership when operating the overlay directly. Do not relax secret permissions or add ACL readers to bypass checks.

The service has a read-only root filesystem and config mount, no capabilities, no-new-privileges and a 30-second stop grace period. HTTPS is published only on 127.0.0.1:8443. Other trusted containers on the bridge can reach its internal listener; TLS and bearer authentication remain required. Startup prints certificate and bearer-token file paths, never their contents. Local health does not prove upstream authorization: follow the adapter's authenticated roots and device search example.

Repeat with only `--with-adapter --adapter-image IMAGE` and the normal lab options. Initialization inputs are rejected once `secrets/adapter` exists. Files, tokens and references persist. Rotate files explicitly and restart; a CA replacement requires operator verification. A failed initialization or health check retains the running core services and reports a nonzero exit. Existing core services use `--no-recreate`; adapter startup uses `--no-deps`. Partial existing adapter state is preserved for diagnosis and rejected by the adapter.

To disable, stop and remove only the adapter container using the same Compose files and profile. Keep `secrets/adapter` for reuse. Never remove lab volumes. A normal core-only launch can report the stopped sidecar as an orphan; do not use `--remove-orphans` when preserving it.

## Local verification

On 19 December 2026, OrbStack with adapter local image `4b126201f9a6-arm64` passed real launcher initialization, Compose health, anonymous 401 and an authenticated two-root response. Repeat launch reused the private configuration. The existing core containers remained running and were not recreated. This disposable check used the authorized lab administrator and the server's public certificate; it does not establish restricted-reader rights. Unit tests cover missing inputs before Docker calls, offline initialization boundaries and identity preservation. No image was published. Cross-platform production use and a signed release remain unverified.
