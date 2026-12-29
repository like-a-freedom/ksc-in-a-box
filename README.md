# Kaspersky Security Center Linux in Docker

> [!WARNING]
> **For labs and testing only. Not production-ready.**
>
> This is an unofficial community project. This repository and its Docker installation method are not affiliated with, endorsed by, or maintained by Kaspersky. Do not use this deployment in production.

Run the public KSC Linux 17 packages with Docker Compose: Administration Server and its bundled IAM, Web Console, PostgreSQL and a read-only HTTPS API for device inventory. You can also add an optional managed Linux endpoint with Network Agent and Kaspersky Endpoint Security for Linux (KESL). The images use DEB installers from Kaspersky Downloads and the product's own services.

Vendor downloads have pinned versions and SHA-256 checksums. Base images are pinned by digest. The stack uses KSC 17.0.0.3992, Web Console 17.0.14734, PostgreSQL 18.7, Network Agent 17.0.0.3992 and KESL 12.5.0.1569. See [versions and primary sources](docs/versions.md) for the full dependency reference.

> [!NOTE]
> Installation, browser login, separate Network Agent synchronization, recreation and backup restoration have been tested with amd64 emulation on ARM. Native Linux amd64, including AppArmor and SELinux, remains unverified. Read the [validation results and limits](docs/validation.md) before deploying. Kaspersky's support for an OS or database does not establish support for this Docker topology.

[Requirements](#requirements) · [First start](#first-start) · [Managed endpoint](#managed-linux-endpoint-optional) · [REST API](#read-only-rest-api) · [Credentials and 2FA](#sign-in-credentials-and-2fa) · [Operation](#persistent-state-and-operation) · [Images](#images-and-size) · [Documentation](#documentation-and-contributing)

## Requirements

| Requirement | What you need |
|---|---|
| Host | Linux amd64, rootful Docker Engine, cgroup v2 and a private cgroup namespace |
| Tools | Docker Compose 2.24.4 or later, Python 3.12 or later and Bash |
| Memory | At least 12 GB for the default container limits: server 6 GB, console 4 GB, PostgreSQL 2 GB. Add 2 GB if you enable the optional managed endpoint, plus headroom for the adapter and host OS |
| CPU | Kaspersky specifies two cores at 2.5 GHz or higher for both the server and console |
| Storage | At least 10 GB for server data and 40 GB for console data, plus PostgreSQL, images and backups |
| Network | Default local names for a browser on the Docker host; reachable server and console DNS names or IPv4 addresses for remote access or a hierarchy |

Synchronize clocks for TLS and MFA. Configure host swap according to [Kaspersky's requirements](https://support.kaspersky.com/KSCLinux/17/en-US/255791.htm).

Rootless Docker, cgroup v1 and native ARM product containers are unsupported by this project. ARM hosts can run the optional [emulation tests](docs/operations.md#optional-amd64-emulation); those results do not verify native host compatibility.

## First start

A default launch gives you the KSC Web Console and a [read-only inventory API](#read-only-rest-api).
The API uses the lab administrator internally by default. To provision a separate
reader first, start with `scripts/stack launch --without-adapter` and follow
[reader setup](docs/adapter-sidecar.md).

For a new installation, use a fresh checkout and empty named volumes. From the
repository root, run:

```bash
scripts/stack launch
```

On a new checkout, the launcher asks you to accept the EULA and Privacy Policy
supplied with the [public Kaspersky packages](https://www.kaspersky.com/small-to-medium-business-security/downloads/endpoint).
It then generates private credentials, builds the product images and starts
Compose in the background, waiting up to 30 minutes for healthy services.
You do not need to copy an environment file, choose DNS names or create passwords.

Open **[https://console.localhost:8080](https://console.localhost:8080)** in a browser
on the Docker host. Sign in as `kscadmin` with the password in
`secrets/admin_password`, as described [below](#sign-in-credentials-and-2fa).
IAM uses `https://ksc.localhost:4444` during sign-in. Initial certificates are
self-signed; configure trust in your environment. Custom certificate management
is not yet automated.

| Setting | Default |
|---|---|
| Server address | `ksc.localhost` |
| Console address | `console.localhost` |
| Read-only REST API | `https://127.0.0.1:8443` · [First request](#first-api-request) |
| Console HTTPS port | `8080` |
| Compose project | `kscl17` |
| Configuration and credentials | Generated once in `stack.env` and `secrets/` |

Run `scripts/stack launch` again to start the same installation. It reuses the
saved agreement, deployment ID and passwords and reuses the product images. The adapter build uses the Docker cache. `scripts/stack ps` shows service status. The wrapper locates files
relative to its checkout, so it also works when called from another directory.

> [!NOTE]
> These defaults are for a browser on the Docker host. `.localhost` points back
> to the machine running the browser. For another computer or managed devices
> outside the Compose network, choose reachable DNS names or IPv4 addresses before installation.
> Local names do not restrict exposure: Compose publishes KSC and console ports on all host interfaces. The adapter binds to host loopback.

<details>
<summary>Override addresses, port or project for a new lab</summary>

```bash
scripts/stack launch --server ksc.example.com --console console.example.com \
  --port 18443 --project my-ksc-lab
```

Use DNS names or IPv4 addresses that point to the Docker host and resolve from browsers,
containers and managed devices. Open `https://console.example.com:18443`.
Server ports 13000 and 13299 and IAM port 4444 remain fixed.

CLI options override the corresponding `KSCL_*` environment values when creating
configuration. Unspecified values use those environment variables, then the
defaults above. The effective settings are saved in `stack.env`.
[stack.env.example](stack.env.example) lists all options.

For an existing deployment, launch options must match the saved effective
settings. Do not edit addresses or ports after installation; state checks reject
such changes. Use a separate checkout, project and empty volumes for a new lab.
For repeat launches, `stack.env` takes precedence over shell defaults; ambient
`KSCL_*` values cannot retarget the lab. Explicit consent variables remain
available. `COMPOSE_PROJECT_NAME` does not override the launcher's chosen project.
Other Compose commands retain their usual environment-variable precedence.

</details>

<details>
<summary>Unattended launch after accepting the vendor terms</summary>

```bash
scripts/stack launch --accept-eula --accept-privacy
```

These flags record your explicit agreement. Without explicit or saved
acceptance, unattended launch fails instead of assuming consent. Declining an
interactive prompt creates no new configuration or passwords.

</details>

<details>
<summary>Review configuration before starting, or test amd64 emulation</summary>

To generate files without starting Docker:

```bash
python3 scripts/configure.py
# Review stack.env, then launch and build the images:
scripts/stack launch --build
```

The generator also accepts `--server`, `--console`, `--port` and `--project`.
It refuses to overwrite an existing `stack.env` or `secrets/`. Password files
have mode 0600; their directory has mode 0700. Keep them private.

For an ARM host already configured for amd64 emulation, use
`scripts/stack launch --emulation`. This explicitly enables the optional
[integration-test override](docs/operations.md#optional-amd64-emulation).
Use the same option on later launches. The launcher does not configure emulation
or select a virtualization platform. See `scripts/stack launch --help` for options.

</details>

<details>
<summary>Published ports and OAuth callbacks</summary>

`KSCL_CONSOLE_PORT` sets both the internal and published console port so the OAuth callback matches. The server publishes ports for external managed devices, OpenAPI clients and Administration Server hierarchy peers on all host interfaces:

| Port | Purpose |
|---|---|
| TCP 4444 | IAM OAuth |
| TCP 8060, 8061 | Published installation packages; 8061 uses TLS and is recommended |
| TCP/UDP 13000 | Network Agent and secondary Administration Server connections over TLS (TCP), and Network Agent shutdown reports (UDP) |
| TCP 13111, UDP 15111, TCP 17111 | KSN proxy, when the KSN proxy service runs on the server |
| TCP 13299 | OpenAPI, external Web Console connections and Administration Server hierarchy setup |
| TCP 17000 | Activation proxy over TLS |

The non-TLS Network Agent port 14000 is closed by default and is not published; use Network Agent with TLS on 13000. PostgreSQL 5432 and IAM proxy 9050 stay within the Compose network. Local names such as `ksc.localhost` do not resolve from other devices: choose a reachable server DNS name or IPv4 address before installation, and restrict published ports with the host firewall. A second Administration Server needs its own Docker host, DNS name and empty volumes; see [network connectivity and hierarchy](docs/operations.md#network-connectivity-and-hierarchy). Managed devices also need local inbound UDP 15000 for management signals and UDP 15001 when receiving from a distribution point; distribution points need additional ports on the device itself. Other KSC features, such as mobile device management and remote device tunneling, may require additional [documented ports](https://support.kaspersky.com/ksc-linux/17/158830).

</details>

## Managed Linux endpoint (optional)

Add a managed Linux container with Network Agent 17.0.0.3992 and KESL 12.5.0.1569 to run end-to-end lab scenarios inside Docker. The image build only unpacks both DEB packages. Configuration, EULA acceptance and product setup run at container startup after you accept the vendor terms.

Start a full end-to-end stack on a new checkout, or attach the endpoint to an existing lab without recreating the server:

```bash
scripts/stack launch --with-endpoint
```

| Scenario | Command |
|---|---|
| Default lab (KSC, console, DB, REST API) | `scripts/stack launch` |
| End-to-end lab (adds Network Agent + KESL) | `scripts/stack launch --with-endpoint` |
| Unattended end-to-end launch | `scripts/stack launch --with-endpoint --accept-eula --accept-privacy` |
| Custom endpoint hostname | `scripts/stack launch --with-endpoint --endpoint-hostname linux-01` |
| Skip the endpoint for one launch | `scripts/stack launch --without-endpoint` |

Once the endpoint starts cleanly, `scripts/stack` saves `KSCL_ENDPOINT_ENABLED=yes` and `KSCL_ENDPOINT_HOSTNAME` in `stack.env`. Later `scripts/stack` commands (`ps`, `logs`, `exec`, `stop`, `down`, `launch`) include the `endpoint` profile automatically.

<details>
<summary>Check sync, KESL status and runtime defaults</summary>

Check Network Agent synchronization and KESL status from the repository root:

```bash
scripts/stack exec -T endpoint /opt/kaspersky/klnagent64/sbin/klnagchk
scripts/stack exec -T endpoint /opt/kaspersky/kesl/bin/kesl-control --app-info
```

Runtime bootstrap configures both products automatically with these lab defaults:

- Network Agent connects to `KSCL_SERVER_ADDRESS` over TLS on TCP 13000 (`KLNAGENT_GW_MODE=2`).
- KESL accepts the EULA and Privacy Policy at runtime, keeps KSN off (`USE_KSN=no`), selects `UPDATER_SOURCE=SCServer` and skips the initial database download (`UPDATE_EXECUTE=no`).
- KESL activates its built-in trial key and uses `fanotify` with fallback to limited mode (`INTERCEPTOR_FALLBACK_STRATEGY=FallbackToLimitedMode`).
- Because bootstrap skips database downloads, `kesl-control --app-info` reports missing databases and exits with status 66. Container health checks confirm active `klnagent64` and `kesl` services, `klnagchk` and `kesl-control --get-app-settings`.

Named volumes (`endpoint_etc`, `endpoint_data`, `endpoint_dpkg`, `endpoint_state`) keep the agent HostId and KESL state across container recreation. You cannot change `--endpoint-hostname` on an already initialized deployment.

</details>

## Why ksc-api-adapter?

You asked KSC for a list of devices. It gave you a chunk accessor.

If you miss the days before REST, you can still call `HostGroup.FindHosts`,
fetch the results with `ChunkAccessor.GetItemsChunk` and remember to call
`ChunkAccessor.Release` when you're done.

Or give [`ksc-api-adapter`](https://github.com/like-a-freedom/ksc-api-adapter) a group reference and send one
`POST /v1/devices/search` request. You get JSON. We get to remember
`ChunkAccessor.Release`. You're welcome.

<details>
<summary>What else have we been remembering for you?</summary>

**What's the field for a device's display name?**

`KLHST_WKS_DN`, obviously. We went with `display_name`.
If you forget that one too, ask `GET /v1/devices/fields`.

**Where do I find unassigned devices?**

Your script looks for "Unassigned devices". The next server speaks German.
`GET /v1/groups/roots` gives you the same `unassigned` role in every language.
Use its `ref` to search the group.

**Is that still the same laptop?**

Yesterday's laptop was called `RECEPTION`. So is the one that arrived this
morning. Try yesterday's `ref` with `GET /v1/devices/{ref}`. The adapter
checks the host key and agent instance. If the device has been replaced,
you get a 404. Even if both laptops answer to `RECEPTION`.

</details>

## Read-only REST API

`scripts/stack launch` builds `ksc-api-adapter` and starts it at
**https://127.0.0.1:8443** after KSC is healthy. This also works when adding the
API to an existing lab. One checkout is sufficient. Docker builds the binary,
so the host needs neither Go nor a prebuilt adapter image. The first build
needs access to GitHub and the pinned Go builder image. Keep loopback port 8443 free.
For a console already using 8443, retain its installed address and use
`--without-adapter` or [remap the adapter](docs/adapter-sidecar.md#existing-installations).
If you enabled administrator MFA or rotated the original password, configure
a reader before enabling the API. Local health does not validate KSC login.

Use the [OpenAPI 3.1 contract](https://github.com/like-a-freedom/ksc-api-adapter/blob/d8b9017141d20e85173d4a0f8e2b5a5dd00c4478/docs/openapi.yaml) to generate a client.
The adapter handles KSC login, sessions, result handles and cleanup. Each
request stands alone. The raw KSC OpenAPI remains available on port 13299.

| Method and path | Result |
|---|---|
| `GET /v1/groups/roots` | Managed and unassigned roots. Select by role and keep the returned reference. |
| `GET /v1/devices/fields` | Discover selectable fields, types, operators and sort support without querying inventory. |
| `POST /v1/devices/search` | Search direct members of one root with a bounded JSON request. |
| `GET /v1/devices/{ref}` | Read a device by its returned reference after checking its current identity and access. |

> [!IMPORTANT]
> The default lab uses the generated **kscadmin** password internally. The HTTP
> contract exposes reads only, but the upstream account has administrative
> privileges. The adapter holds a private copy of that password. Use only a
> trusted local Docker host and trusted images. Anyone holding the operator
> token can read the exposed inventory. Do not share the token, publish this
> port externally or log device references. For a separate reader or a lab
> with administrator MFA, follow [reader setup](docs/adapter-sidecar.md)
> before first adapter initialization. No KSC account or MFA policy is changed
> by the adapter.

### First API request

Run this Bash example from the checkout on the Docker host with curl and jq.
It verifies the local server certificate and passes the token through stdin.
The first request checks the actual KSC login. A new lab may have zero devices.

```bash
(
  set -euo pipefail
  set +x
  api() {
    local path=$1
    shift
    printf 'Authorization: Bearer %s\n' "$(cat secrets/adapter/operator.token)" |
      curl --silent --show-error --fail-with-body --noproxy '*' \
        --cacert secrets/adapter/tls.crt --header @- "$@" \
        "https://127.0.0.1:8443/v1/$path"
  }

  group=$(api groups/roots | jq -er '.items[] | select(.role=="unassigned") | .ref')
  api 'devices/fields?name=display_name&include=constraints' | jq .
  body=$(jq -n --arg group "$group" \
    '{group:$group, fields:["display_name","status","last_seen"],
      sort:[{field:"display_name",order:"asc"}], limit:10}')
  page=$(api devices/search -H 'Content-Type: application/json' --data-binary "$body")
  printf '%s\n' "$page" | jq .
  ref=$(printf '%s\n' "$page" | jq -r '.items[0].ref // empty')
  if [[ -n "$ref" ]]; then api "devices/$ref" | jq .; fi
)
```

Choose `managed` instead of `unassigned` for direct members of the managed
root. Child groups are excluded. The default projection also includes `fqdn`.
For exact name matching add `"filter":{"field":"display_name","op":"eq","value":"workstation-1"}`
to the search object. KSC applies filtering and ordering. The default limit is
50 and the maximum is 100. Check `coverage` even on HTTP 200. Only `complete`
establishes exhaustion of the visible scope. For `truncated`, narrow the search.
For `partial` or `unknown`, inspect diagnostics. There is no continuation token.
Rows without verified identity have no usable `ref`. See [query semantics](https://github.com/like-a-freedom/ksc-api-adapter/blob/d8b9017141d20e85173d4a0f8e2b5a5dd00c4478/docs/device-search-http.md).

### Operation and troubleshooting

- `scripts/stack ps` lists the adapter. `scripts/stack logs --tail 50 adapter`
  shows JSON logs. Match the response's `X-Request-ID` with `request_id`.
  `/livez` and `/readyz` check the local process only.
- HTTP 401 means the operator token is missing or invalid. HTTP 404 can
  mean a stale or inaccessible device. For 422 check the request against
  OpenAPI. For 502 check KSC reachability, certificate, account and MFA.
  For 503 reduce concurrency and check readiness.
- Repeating `scripts/stack launch` reuses `secrets/adapter/`, including TLS
  material, the operator token and reference key. Keep it private and back
  it up with the matching installation. After changing the upstream password,
  update the private copy and restart the adapter. Never carry the same
  reference identity to a different KSC installation.
- `scripts/stack launch --without-adapter` skips API setup for this invocation.
  To stop an existing API use `scripts/stack stop adapter`. The default launch
  starts it again. A failed API setup leaves the KSC services intact.
  Fix the reported problem and rerun launch with the same lab options.

## Sign-in credentials and 2FA

> [!WARNING]
> For lab convenience, a new deployment adds `kscadmin` to KSC's per-account 2FA exclusions. Its first sign-in needs only a password. This reduces account protection and is intended only for an isolated lab. Global 2FA remains enabled.

Bootstrap creates two internal KSC administrators:

| Account | Password on the Docker host | Sign-in |
|---|---|---|
| `kscadmin` | `secrets/admin_password` | Password only, until you enable 2FA |
| `kscmfaadmin` | `secrets/mfa_admin_password` | Password and a TOTP code; manages authentication settings |

Both passwords are generated automatically on first launch. There is no shared default password, and deployment does not print credentials. To read them locally, run from the repository root:

```bash
cat secrets/admin_password
cat secrets/mfa_admin_password
```

These defaults apply once, on a new installation with empty volumes. Restarts, recreation and backup restoration retain the operator's authentication settings. Bootstrap does not automatically change existing deployments.

### Get a 2FA code

`kscadmin` needs no code under the initial lab policy. For `kscmfaadmin`, expand the command below and run it from the repository root. It reads the saved seed without changing enrollment.

<details>
<summary>Generate the MFA administrator's current TOTP code</summary>

```bash
scripts/stack exec -T server python3 - <<'PYCODE'
import base64, hashlib, hmac, json, os, pathlib, struct, time
account = os.environ.get('KSCL_TOTP_ACCOUNT', 'kscmfaadmin')
files = {'kscmfaadmin': 'mfa-admin-totp.json', 'kscadmin': 'admin-totp.json'}
settings = json.loads(pathlib.Path('/var/lib/kscl-state', files[account]).read_text())
secret = settings['secret']
key = base64.b32decode(secret + '=' * ((-len(secret)) % 8))
counter = int(time.time()) // settings['period']
digest = hmac.new(key, struct.pack('>Q', counter), settings['algorithm']).digest()
offset = digest[-1] & 15
code = (struct.unpack('>I', digest[offset:offset + 4])[0] & 0x7fffffff) % 10 ** settings['digits']
print(str(code).zfill(settings['digits']))
PYCODE
```

Enter the code before it expires, normally within 30 seconds. Synchronize clocks. Neither the password file nor the IAM registration token is a 2FA code. If you replace this account's authenticator through Web Console, use that new authenticator; the bootstrap seed file will no longer match.

</details>

<details>
<summary>Seed storage, recovery and the optional kscadmin test fixture</summary>

KSC does not allow an administrator to add their own account to the [exclusion list](https://support.kaspersky.com/ksc-linux/17/211462). Bootstrap enrolls 2FA for `kscmfaadmin`, uses it to exclude `kscadmin`, then verifies a new password-only session.

The MFA administrator's seed is stored in `server_state` at `/var/lib/kscl-state/mfa-admin-totp.json`, readable only by container root. Keep a private recovery copy with the deployment's passwords. The [backup instructions](docs/operations.md#backup) cover this additional file, which the vendor backup does not include.

An isolated test may also enroll `kscadmin` through the [test fixture](docs/operations.md#iam-mfa-and-openapi), which saves a separate `admin-totp.json`. For that account, add `-e KSCL_TOTP_ACCOUNT=kscadmin` after `exec -T` in the command above. If you enrolled `kscadmin` yourself through Web Console, use your chosen authenticator; the test seed file will not exist.

</details>

### Enable 2FA for kscadmin

You can remove the lab exception and enroll an authenticator through Web Console. Keep access to `kscmfaadmin` while doing this.

<details>
<summary>Enable password-and-TOTP sign-in for kscadmin</summary>

Use `kscmfaadmin` to prepare enrollment, then sign in as `kscadmin`:

1. As `kscmfaadmin`, open the **Administration Server properties → Two-factor authentication** tab. Remove `kscadmin` from the **Two-factor authentication exclusions** table and add it to **Users allowed to generate secret keys** (the allowlist described in [KSC's enrollment requirements](https://support.kaspersky.com/ksc-linux/17/211333)). Save the changes.
2. Sign in as `kscadmin` with its password. Follow the enrollment prompt: scan the QR code or enter the secret in your authenticator, then confirm the current TOTP code.
3. Keep the enrollment secret privately for recovery and verify a new sign-in with password and TOTP before closing the administrator session.

Removing the exclusion without allowing enrollment can block access. Registering a secret while the account is still excluded is also insufficient: backup restoration can delete that secret according to KSC's [exclusion rules](https://support.kaspersky.com/ksc-linux/17/211462). Remove the exception as part of enabling 2FA. Keep `kscmfaadmin` with configured 2FA to manage exclusions and enrollment permissions, as [Kaspersky recommends](https://support.kaspersky.com/ksc-linux/17/211333).

</details>

## Persistent state and operation

Named volumes retain the databases, certificates, accounts, product settings and service configuration. Keep a complete, matching volume set. The `trust` volume also holds a secret console registration token. See [architecture](docs/architecture.md) for the state inventory.

> [!CAUTION]
> `down` retains named volumes; **`down -v` destroys the deployment**. Upgrading images over existing volumes is not implemented. State checks reject changes to packages or addresses. Never remove individual volumes or markers to bypass these checks.

Save the exact images, runtime secrets and a vendor KSC backup away from the Docker host. Follow the [backup and recovery guide](docs/operations.md#backup), including its separate MFA seed copy.

<details>
<summary>Recreate containers while retaining the installation</summary>

Use the same images, settings and complete set of volumes:

```bash
if [ -d secrets/adapter ]; then scripts/stack stop adapter; fi
if grep -qE "^KSCL_ENDPOINT_ENABLED=(yes|'yes'|\"yes\")$" stack.env 2>/dev/null; then scripts/stack stop endpoint; fi
scripts/stack stop console server
scripts/stack stop db
scripts/stack up -d --force-recreate --wait --wait-timeout 1800
```

For emulation tests, include the same [Compose override](docs/operations.md#optional-amd64-emulation) used at first start.

</details>

<details>
<summary>Start from archived images</summary>

Preserve built images in a registry or with `docker image save`. To use saved registry images, set `KSCL_SERVER_IMAGE` and `KSCL_CONSOLE_IMAGE` in `stack.env`, preferably to immutable digest references. Start them with `scripts/stack up -d --no-build --wait --wait-timeout 1800`. These variables select existing images; running `build` with an archive tag would overwrite that tag.

</details>

Healthy containers indicate service readiness. They do not prove that login, MFA, a separate agent or restoration works. Health checks cover required services, queries to both databases, IAM discovery with TLS verification, the vendor initialization wait for the local Network Agent, and an unauthenticated OpenAPI response. Use the [acceptance and diagnosis commands](docs/operations.md) for end-to-end checks.

## Images and size

Versions and digests were checked on December 9, 2026 (KESL on December 29, 2026). Downloads are pinned, and each DEB's SHA-256 checksum is verified during the build. The [version reference](docs/versions.md) lists the URLs and checksums.

| Component | Version / base | Image size¹ | Reason for this base |
|---|---|---|---|
| Administration Server + IAM | 17.0.0.3992 / Ubuntu 26.04 LTS | 746 MB | Current LTS listed as supported; the public package uses glibc, DEB and systemd |
| Web Console | 17.0.14734 / Ubuntu 26.04 LTS | 596 MB | Same supported OS, with console dependencies kept separate from server dependencies |
| PostgreSQL | 18.7 / Alpine 3.25 | 316 MB | Small official image for PostgreSQL 18, which KSC 17 supports |
| Managed Linux endpoint (optional) | Network Agent 17.0.0.3992 + KESL 12.5.0.1569 / Ubuntu 26.04 LTS | 1.13 GB | Same Ubuntu systemd base; unpacks both public DEBs and configures them at first start |

<details>
<summary>Size measurements, Ubuntu dependencies and test images</summary>

¹ Rounded, uncompressed `docker image inspect` size for linux/amd64, excluding data and volumes. Shared layers, compressed downloads and actual disk use produce different totals.

Ubuntu is installed without recommended APT packages, compilers or a desktop environment. Using Alpine or distroless for KSC would require adapting the runtime libraries, package installation or service management. Systemd runs the services supplied by the public DEB. Most of the image size comes from the product itself. Package extraction and file permissions are applied in one layer to avoid storing a second copy of the payload. Downloaded DEBs and APT caches are removed in the layers that create them.

Test images are separate from the deployed stack. The browser test uses Node.js LTS on Debian slim with system Chromium, about 1 GB in the tested build. Debian 13 is a [supported Playwright OS](https://playwright.dev/docs/test-intro). Chromium and its libraries account for most of this size; Playwright does not download another browser. The test Network Agent uses Ubuntu for the same reasons as the server.

Administration Server and Web Console run systemd as PID 1; the DEB packages are configured once, at first start. Both product containers receive `SYS_ADMIN` for their private cgroup namespaces. The server also receives `NET_ADMIN` and `NET_RAW` for its local agent. The stack uses neither privileged mode nor a bind mount of the host cgroup tree. Additional privileges require a reproduced need.

</details>

## Documentation and contributing

| Document | Use it for |
|---|---|
| [Operations](docs/operations.md) | Acceptance tests, backups, restoration and troubleshooting |
| [Architecture](docs/architecture.md) | Runtime design, persistent state and safeguards |
| [Versions](docs/versions.md) | Pinned dependencies, checksums and vendor references |
| [Validation](docs/validation.md) | Tested configurations, results and limits |
| [Roadmap](docs/roadmap.md) | Remaining work |
| [Contributing](CONTRIBUTING.md) | Local checks, dependency updates and publication checks |

For a problem report, include reproduction steps, the tested versions and redacted diagnostics as described in [Contributing](CONTRIBUTING.md). Keep passwords, MFA seeds, private keys and vendor backups out of reports.

<details>
<summary>Repository layout</summary>

| Path | Contents |
|---|---|
| `compose.yaml`, `stack.env.example` | Deployment definition and configuration reference |
| [KSC API adapter](https://github.com/like-a-freedom/ksc-api-adapter) | Self-contained Go module, HTTPS service, OpenAPI contract, tests and Dockerfile |
| `container/` | Product image build and runtime helpers, including PostgreSQL initialization |
| `scripts/` | Host commands for configuration, Compose and vendor backups |
| `docs/` | Architecture, pinned versions, operations, validation and roadmap |
| `tests/unit/` | Fast checks that do not install KSC |
| `tests/integration/` | Docker and running-stack checks, test images and Compose overrides |

Keep deployment configuration, secrets, backups and unredacted diagnostics out of published sources. Create source archives from a reviewed Git commit, not a working deployment directory. See [CONTRIBUTING](CONTRIBUTING.md#preparing-sources-for-publication) for the publication boundary.

</details>

## License

The repository's own code and documentation are licensed under [Apache-2.0](LICENSE). Kaspersky packages are downloaded during builds and are not included in the repository. They remain subject to Kaspersky's EULA, Privacy Policy and licensing terms. The repository license grants no rights to redistribute those packages or use Kaspersky trademarks. This is not an official Kaspersky container distribution.
