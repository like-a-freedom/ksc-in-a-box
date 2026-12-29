# Architecture and persistent state

The stack consists of PostgreSQL, Administration Server with its bundled IAM, a separate Web Console and the [read-only REST adapter](adapter-sidecar.md). You can also enable an optional managed Linux endpoint with Network Agent and KESL. Product containers run Linux amd64. See [versions](versions.md) for pinned dependencies and [README](../README.md) for startup instructions.

## Launch and defaults

`scripts/stack launch` prepares a local lab and starts Compose in detached mode,
waiting up to 1800 seconds for readiness. On a new checkout it generates a
deployment ID and five private passwords, then builds the product images.
Later launches retain those private files and reuse the product images. The launcher builds the adapter from the Git commit pinned in Compose. BuildKit fetches the source from GitHub and caches build layers. The defaults are
`ksc.localhost`, `console.localhost`, console port 8080 and project `kscl17`.
The browser runs on the Docker host; access from another machine requires
explicit server and console addresses before installation.

Fixed local defaults avoid dependence on external wildcard DNS or guessing the
host's LAN address. Manual configuration remains available for remote labs.
Host discovery would be ambiguous with VPNs and multiple interfaces.

The launcher asks for explicit EULA and Privacy Policy acceptance before creating
a new installation, or accepts the corresponding CLI flags for automation.
Saved acceptance is reused. It never replaces existing credentials, repairs
partial configuration, changes an installed address, or deletes volumes.
CLI options override the documented environment defaults for new configuration;
saved values remain in `stack.env`. Repeat launches resolve that file without
ambient `KSCL_*` overrides, except explicit vendor consent. `COMPOSE_PROJECT_NAME`
is ignored by the launcher. Consent updates use a private temporary file and an
atomic replacement. Other Compose commands retain normal environment precedence.

The Compose wrapper continues to pass other commands through unchanged. Optional
emulation and isolated-test Compose files are explicit launch options; the
launcher does not identify or depend on a virtualization platform.

## Installation and services

The build verifies the public DEB's SHA-256 checksum and extracts it with `dpkg --unpack`. Addresses and passwords are supplied at runtime. At first start, the entrypoint validates settings and volumes, prepares private files in tmpfs, then starts systemd. The `kscl-bootstrap.service` unit runs the vendor's DEB configuration and checks the result.

PostgreSQL first creates separate roles and databases, `kscdb` and `iamdb`. Each product role owns its database without SUPERUSER, CREATEDB or CREATEROLE. The server checks both connections, configures the product and waits for initialization with the installed vendor `klnagchk -nagwait` command. It then creates `kscadmin` and `kscmfaadmin`, enrolls the latter in 2FA and uses its authenticated OpenAPI session to add `kscadmin` to the per-account exception list. A new password-only session verifies the result. This lab default is applied once; the ready-state path never resets operator authentication choices. Web Console starts after the server is ready and reads KSC/IAM certificates and the initial OAuth client registration token from `trust`. Database readiness uses TCP so the temporary postmaster used during initdb is not mistaken for the final server.

Server service accounts use fixed IDs: UID 1999 for `ksc`, UID 1998 for `ksciam`, and GID 1999 for `kladmins`. The console installer creates its own accounts. Systemd manages the vendor services. Generated server units are copied to `/etc/systemd/system` because the installer writes some of them to `/usr/lib/systemd/system`, which is not persisted.

The vendor installer also changes permissions under `/opt/kaspersky/ksc64`. The image applies those permissions during the build because `/opt` belongs to the image and loses runtime changes when the container is recreated. Product payload, signatures and binaries are retained.

The optional `endpoint` image uses the same Ubuntu systemd base and unpacks both `klnagent64` and `kesl` with `dpkg --unpack`. At first start, preflight checks explicit EULA and Privacy Policy acceptance and writes private answer files in `/run/kscl`. `kscl-bootstrap.service` then configures `klnagent64` against `KSCL_SERVER_ADDRESS` over TLS on port 13000, configures `kesl` and runs `kesl-setup.pl --autoinstall`. It copies `klnagent64.service` and `kesl.service` into `/etc/systemd/system`, updates their `multi-user.target.wants` links and waits for `klnagchk -sendhb`. Because `dpkg --configure kesl` creates symlinks under `/opt/kaspersky/kesl` and `/usr/bin/kesl-control` in the image layer, preflight restores those symlinks from `/var/opt/kaspersky/kesl/install-current` before systemd starts on container recreation.

## Networking and privileges

| Connection | Port | Exposure |
|---|---|---|
| Browser → Web Console | HTTPS 8080 by default | Published on the host; configurable with `KSCL_CONSOLE_PORT` |
| Browser / console → IAM OAuth | HTTPS 4444 | Published on the host |
| Network Agent → server | TCP TLS 13000 and UDP 13000 | Published on the host |
| Primary ↔ secondary Administration Server | TCP TLS 13000 | Published on the host; either side initiates depending on the hierarchy mode |
| Web Console / OpenAPI / hierarchy setup → server | TCP TLS 13299 | Published on the host |
| Managed devices → installation package server | TCP 8060 (HTTP) / 8061 (TLS) | Published on the host |
| Managed devices → activation proxy | TCP TLS 17000 | Published on the host |
| Managed devices → KSN proxy | TCP 13111, UDP 15111, HTTPS 17111 | Published on the host; active when the KSN proxy service runs |
| Console → IAM proxy | 9050 | Compose network only |
| Server / IAM → PostgreSQL | 5432 | Compose network, SCRAM password authentication |

TCP 14000 is the optional non-TLS Network Agent port, closed by default and not configured or published here. Managed devices use Network Agent TLS on 13000. Managed devices need local inbound UDP 15000 for management signals and UDP 15001 when receiving updates and packages from a distribution point; a distribution point also needs local inbound TCP 13000 (TLS), TCP 13295 (TLS) when acting as a push server, TCP 8060/8061 and the KSN proxy ports listed above. Optional mobile device management (TCP 13292, TCP 443 for iOS MDM), remote device tunneling (TCP 19170) and klakaut automation (TCP 13291, closed by default) are not configured or published. The Compose network assigns the configured server and console DNS names as aliases. Default `.localhost` names serve a browser on the Docker host without external DNS. Remote browsers, devices and hierarchy peers require operator-supplied reachable names and host firewall policy around the published ports. PostgreSQL connections currently do not use TLS; mutual TLS requires separate configuration following [Kaspersky's documentation](https://support.kaspersky.com/ksc-linux/17/257050). HA, external PostgreSQL and reverse proxies are outside this configuration.

Product containers use private cgroup v2 namespaces. The entrypoint remounts only the container's cgroup tree as writable, which requires SYS_ADMIN. The server's local Network Agent requires NET_ADMIN and NET_RAW. The host cgroup tree is not mounted. Systemd and the installer start as root; product processes use service accounts. Host security policies require their own validation.

## Persistent volume set

| Volume | Purpose |
|---|---|
| `pg_data` | `/var/lib/postgresql`; PGDATA is `/var/lib/postgresql/18/docker`, holding both databases and their roles |
| `server_data` | `/var/opt/kaspersky`: KSC identity, IAM, certificates and application data |
| `server_etc`, `server_dpkg` | `/etc` and `/var/lib/dpkg`: accounts, configuration, units and package state |
| `server_state` | Manifest, installation markers, database instance binding and the private MFA administrator seed |
| `console_data`, `console_lib` | `/var/opt/kaspersky`, `/var/lib/ksc-web-console`: console payload and state |
| `console_etc`, `console_dpkg`, `console_state` | Console accounts, settings, units, DEB state and installation markers |
| `endpoint_data` | `/var/opt/kaspersky` on the optional endpoint: Network Agent HostId and KESL installation tree |
| `endpoint_etc`, `endpoint_dpkg`, `endpoint_state` | Optional endpoint accounts, units, DEB state, manifest and pairing markers |
| `trust` | Public KSC/IAM certificates and the secret initial OAuth registration token |
| `backup_work` | Shared `klbackup` staging, mounted at `/backup` in the server and PostgreSQL containers |

Persisting all of `/etc` and the dpkg database is a constraint of configuring the DEB at runtime. The installer modifies accounts, units and package state; a handpicked file list can miss state introduced by a later product release. This model supports recreation with the same image, but does not provide a safe automatic OS upgrade. APT can install newer packages even when rebuilding from the same base digest, so preserve the exact built images.

The manifest records the deployment ID, product version, addresses, port and installed-package fingerprint. Shared random markers bind the volumes together. A database instance ID also binds PostgreSQL to `server_state`. Missing or mismatched state blocks startup before services run. These checks do not replace backups or detect every form of file corruption.

An `initializing` marker means the first configuration did not finish. The runtime neither deletes data nor reruns the installer automatically in this state. See [operations](operations.md) for diagnosis and recovery.

## Secrets

Compose secrets mount five passwords from private host files at runtime. This is a file mount, not an encrypted secrets vault. Before starting the official PostgreSQL entrypoint, a root wrapper copies the passwords into tmpfs with owner `postgres` and mode 0600. It resolves the account's UID and GID dynamically.

Generated passwords meet the wrapper's constraints: 16 to 128 ASCII letters, digits, underscores or hyphens. Both administrator passwords must contain at least three character classes and must not contain `kscadmin`. Manually supplied files must meet the same constraints and use mode 0600. Password rotation for an existing deployment is not automated.

Installer answer files and the product's runtime environment are prepared under `/run/kscl` with private permissions. Installer output is redacted for known passwords. IAM stores its database password in the vendor configuration inside a private volume. `kladduser` and `klbackup` require a password in a child process argument; the wrappers keep it out of host command lines and redact output, but container root can still inspect it. Review product traces separately before sharing them.

## Readiness

A running service and an OpenAPI 401 response precede authenticated-session readiness. KSC completes that initialization when its bundled local Network Agent connects. The pinned public package's `klnagchk -nagwait` waits for this boundary through vendor IPC. Bootstrap bounds the wait to 600 seconds; health checks use a five-second timeout and also require active services, both databases, IAM discovery and the HTTPS listener. The readiness check does not authenticate a user or change MFA policy. Login and browser acceptance remain separate tests.

The MFA administrator's seed is created with mode 0600 before registration is committed and retained in `server_state`. It is not part of a vendor `klbackup`; [operations](operations.md#backup) describes the additional private backup and restoration step. Missing or interrupted initial setup fails closed instead of creating replacement accounts over existing state.

Endpoint health checks require active `kscl-bootstrap.service`, `klnagent64.service` and `kesl.service`, a passing `klnagchk` check and a passing `kesl-control --get-app-settings` IPC check. `kesl-control --app-info` is not used as a readiness probe because it returns exit code 66 before anti-malware databases load.
