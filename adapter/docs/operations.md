# Operating the standalone adapter

19 December 2026 · Source builds and local unsigned images. No published release.

## Zero-config policy

A first run needs a KSC endpoint, a restricted account, its password file and a trusted certificate if the system roots cannot validate KSC. Generate the adapter's local identity and safe defaults once. Never infer an administrator account, silently trust a certificate fetched over the network, or generate a new identity on restart.

Build the [binary](../README.md#start-here) and run it from a private directory. Replace the illustrative DNS name, account and file paths with your own. The password file must be private. Omit `--ca-file` when the system roots already verify KSC. The supplied endpoint must match a name on the server certificate.

```sh
./ksc-api-adapter init --dir ./adapter \
  --endpoint https://ksc.example.invalid:13299 --account reader \
  --password-file ./reader-password --ca-file ./verified-ksc.pem
./ksc-api-adapter serve --config ./adapter/config.json
```

By default `init` writes `127.0.0.1:8443`. To choose another listener, pass `--listen host:port` to `init`. This changes only the listening address. The generated certificate still covers loopback and localhost. See the [container instructions](#run-a-local-linux-image) before binding a wildcard address.

From a second terminal in the same directory, run the local probe.

```sh
./ksc-api-adapter healthcheck --config ./adapter/config.json
```

Run the [authenticated roots and search example](device-search-http.md#start-with-a-scope) to verify KSC access. Probes check only the local server. The first authenticated operation initiates KSC login. For [sanitized RPC timings](observability.md#standalone-defaults) start the server with `serve --debug`.

## One configuration contract

Serve and healthcheck select `--config`, then `KSC_API_ADAPTER_CONFIG`, then the legacy `KSC_ADAPTER_CONFIG`. Both commands default to `./adapter/config.json`. Paths in the file resolve against its own directory. Serve rejects missing required settings, unknown or duplicate keys, explicit nulls, insecure origins and inconsistent limits before listening. The following illustrates the generated structure. Keep the actual random generation value.

```json
{
  "listen": "127.0.0.1:8443",
  "tls_cert_file": "tls.crt",
  "tls_key_file": "tls.key",
  "operator_token_file": "operator.token",
  "reference_key_file": "reference.key",
  "target_generation": "example-installation-id",
  "ksc": {
    "endpoint": "https://ksc.example.invalid:13299",
    "account": "reader",
    "password_file": "ksc-password",
    "ca_file": "ksc-ca.pem"
  }
}
```

- Init creates a private directory, generates independent random operator and reference secrets, a random installation generation and a local self-signed HTTPS server certificate with loopback IP SANs and a localhost DNS SAN. The generated key has no [certificate signing authority](https://www.rfc-editor.org/rfc/rfc5280.html#section-4.2.1.9). Use 32 random bytes for each secret, stored as unpadded base64url text. Decode the reference key before passing it to Go. The operator uses the token text directly. Generate files with owner-only access. Abort on an existing destination and never overwrite partial state.
- Init copies the supplied password and optional public CA file into that directory under the names shown. Use a UTF-8 account name and a single UTF-8 password line. Spaces in the password are preserved. Keep the original file under the operator's control. Omit `ca_file` or use the generated empty string for system trust. A configured bundle replaces system roots for KSC. Validate the KSC hostname against its certificate. No trust bypass or automatic fallback. MFA challenges without an interactive provider fail explicitly.
- Replace the local certificate with an operator-issued pair for a remote deployment. Serve and healthcheck require a DNS or IP subject alternative name on the first certificate in the PEM chain. A [Common Name alone](https://pkg.go.dev/crypto/x509#Certificate.VerifyHostname) is insufficient. Require an explicit listener change. No plaintext listener, permissive CORS, anonymous business calls, arbitrary target URLs or write access. Construct the [service client](client-contract.md#rest-service-construction) with an explicit read policy restricted to the configured target and supported operations. KSC must enforce the restricted account's actual rights.
- Replace files atomically and restart for rotation. Serve requires the generated 32-byte unpadded base64url format for both operator token and reference key. It rejects all-zero values and reuse of either secret as the other or as the KSC password. Generate fresh random bytes on rotation. Replacing the bearer token invalidates that caller credential. Retire the KSC session on password rotation. Preserve the reference key and target generation across normal updates. Follow the [reference invalidation rules](resource-references.md#target-changes-and-limits) after restore or replacement. Back up the directory as secret material.

After a rights change, retire the affected client and verify visibility with a known record before relying on empty searches. In the [two-reader test](standalone-validation.md#changes-in-visibility-during-a-session), restoring an ACL did not immediately restore visible rows, even with a fresh login. Keep each operator on a separate deployment with its own credentials and keys.

### Optional limits

All timeouts are in milliseconds. Use positive integers except that `max_queue` may be zero to disable waiting. A single client performs one operation at a time.

| Setting | Default | Scope |
| --- | --- | --- |
| `operation_timeout_ms` | 15000 | Ordinary work including HTTP admission |
| `cleanup_timeout_ms` | 3000 | Detached release or total client close |
| `server_read_header_timeout_ms` | 5000 | Request headers |
| `server_read_timeout_ms` | 10000 | Reading the request |
| `server_write_timeout_ms` | 20000 | Writing the response |
| `shutdown_timeout_ms` | 20000 | Drain and client cleanup |
| `max_rows` | 100 | Output ceiling, also subject to the 100-row API maximum |
| `max_bytes` | 4194304 | Cumulative KSC response body budget |
| `max_rpcs` | 16 | Cumulative KSC attempts including cleanup |
| `max_queue` | 8 | Waiting business requests (0–1024) |

When the active operation and all waiting slots are occupied, the service returns HTTP 503 with `service_saturated` and `Retry-After` in seconds. Respect that delay and reduce concurrency. Rejected requests issue no KSC calls. Search admission precedes body decoding. A slow upload holds a slot until completion, cancellation or timeout. A waiting request still consumes its operation deadline. See [admission under load](standalone-validation.md#admission-under-load).

Cleanup must be shorter than the operation. Write timeout must cover operation plus cleanup. Shutdown must allow at least 15 seconds of draining plus cleanup and stay below the assumed 30-second stop grace period. The server reserves one RPC and the smaller of one quarter of `max_bytes` and 64 KiB for resource cleanup. Small budgets can prevent a new login or search. The HTTP request body has its own 1 MiB cap.

### Secret checks at startup

Init checks inherited permissions before writing generated files. Serve validates the password, operator token, reference key and TLS private key on the descriptor it reads. Each must be a regular file. Final symlinks are refused. Accepted modes are service-owned `0400` or `0600` and root-owned `0440` with the service's primary GID. Keep ancestors and external secret directories protected against replacement.

Linux checks effective POSIX ACL permissions against root, the runtime UID and the runtime GID. On macOS extra allow entries on secrets are rejected conservatively because a GUID alone cannot establish the expected principal. Deny entries are permitted. Filesystems reporting unsupported ACL metadata fall back to mode and ownership checks. Public certificates, the config file and its immediate directory must be protected against untrusted writes. Replace files atomically and restart to apply changes.

## Packaging and lifecycle

### Run a local Linux image

The [candidate build](quality-and-release.md#local-linux-candidates) loads an amd64 and an arm64 image into the local Docker engine. The [image](../Dockerfile) contains the static executable, license notices and system CA bundle. Its default user is `65532:65532`. The default command is `serve`. The image runs from `/`, so the default configuration path resolves to `/adapter/config.json`. Its [health check](https://docs.docker.com/reference/dockerfile/#healthcheck) runs the same executable every second during startup, then every 30 seconds.

Use a local Linux container engine with [loopback port publishing](https://docs.docker.com/engine/network/port-publishing/) on Docker 28 or later. Select the local image from the `adapter/` directory after building it.

```sh
revision=$(git rev-parse HEAD | cut -c1-12)
image="ksc-api-adapter:local-$revision-$(docker version --format '{{.Server.Arch}}')"
```

In that shell, change to a private directory containing only `reader-password` and `verified-ksc.pem`. Replace the endpoint and reader below. The example uses a non-root host UID and GID preserved by the bind mount. Run initialization **once**. Only this short-lived container can write the directory. It has no network access.

```sh
docker run --rm --pull=never --network=none --read-only \
  --cap-drop=ALL --security-opt=no-new-privileges --user "$(id -u):$(id -g)" \
  --mount "type=bind,src=$PWD,dst=/work" "$image" \
  init --dir /work/adapter --listen 0.0.0.0:8443 \
  --endpoint https://ksc.example.invalid:13299 --account reader \
  --password-file /work/reader-password --ca-file /work/verified-ksc.pem
```

For startup and subsequent restarts, mount only the generated directory. The explicit wildcard listener is inside the container. Host access is published on loopback. Other containers on the same bridge can also reach the listener, so use a trusted network. If KSC is another container, add `--network <bridge-name>` to the following command and use a certificate-matching DNS name from that network during initialization.

```sh
docker run --detach --rm --pull=never --name ksc-api-adapter \
  --read-only --cap-drop=ALL --security-opt=no-new-privileges \
  --user "$(id -u):$(id -g)" --stop-timeout=30 \
  --mount "type=bind,src=$PWD/adapter,dst=/adapter,readonly" \
  --publish 127.0.0.1:8443:8443 "$image"
docker inspect --format '{{.State.Health.Status}}' ksc-api-adapter
```

Wait for `healthy`. To check readiness immediately, run `docker exec ksc-api-adapter /ksc-api-adapter healthcheck`. Run the [authenticated example](device-search-http.md#start-with-a-scope) in the same directory. Stop the service with `docker stop ksc-api-adapter`. Reuse the directory on the next run. Do not run that wildcard configuration directly on the host.

On mounts that remap identities, provision files with [supported permissions](#secret-checks-at-startup) for the actual container identity. To use the default image user, provision the directory and files for `65532:65532` or grant the runtime group read access to root-owned `0440` secrets. The process must also be able to traverse and read the private configuration directory. Keep the root filesystem and configuration read-only, drop all capabilities and leave the Docker socket unmounted.

For the bundled lab see [default launch](../../README.md#read-only-rest-api) and [reader setup](../../docs/adapter-sidecar.md). The standalone binary has no Docker dependency.

### Startup and shutdown

| Event | Required behavior |
| --- | --- |
| Local startup error | Exit nonzero with a sanitized field name and reason before listening |
| GET /livez | Return 200 while the HTTPS process can respond |
| GET /readyz | Return 200 after local initialization while accepting work, 503 during drain |
| KSC unavailable | Keep local probes independent of KSC. Report the upstream failure on calls and in telemetry. Never create a login loop. |
| SIGINT or SIGTERM | Mark unready, stop admission, drain requests, reserve time for client cleanup, finish local logging within the remaining grace period and exit |

Probes are outside the business OpenAPI and return empty bodies with no-store. `healthcheck` parses the strict config, uses only `listen` and `tls_cert_file` and never opens secret files. Wildcard listeners map to the corresponding loopback address. The probe verifies the configured leaf's validity, server usage and a configured DNS or IP SAN, requires an exact DER match and calls `/readyz` with a five-second timeout. An operator-issued certificate can use a non-loopback DNS SAN.

During shutdown the service waits for active requests until the shutdown budget minus the cleanup allowance. It then closes remaining connections and retires the client. Configure the process supervisor with at least the assumed 30-second grace period. See the [local adapter run](standalone-validation.md#adapter-verification) and [release gates](quality-and-release.md).

## Release checks

Exercise a clean binary install, an existing private directory, a missing secret, a mismatched CA, an expired certificate, operator token replacement, restart with the same references and shutdown with a live accessor. Repeat in Docker. Verify no KSC calls from probes, no service restart loop during an outage and no credential exposure in process arguments, logs or traces. Measure time to first successful roots call and document the KSC permissions actually needed. See [observability acceptance](observability.md#acceptance).
