# Validation results

> [!WARNING]
> **Community lab deployment only. Not production-ready.** This project is unofficial and is not affiliated with, endorsed by, or maintained by Kaspersky. See the [project disclaimer](../README.md).

Recorded on December 9, 2026. These results apply to the configuration below. The baseline suite predates the two-account bootstrap; the later login and readiness checks are recorded separately. They do not certify the Docker topology or cover every KSC feature.

## Configuration

- Public Administration Server / IAM 17.0.0.3992, Web Console 17.0.14734 and a separate Network Agent 17.0.0.3992. URLs and SHA-256 checksums are listed in [versions](versions.md).
- Product images based on Ubuntu 26.04 LTS, with PostgreSQL 18.7 Alpine 3.25. Tests used empty volumes and a new deployment ID, without migrating the old cluster.
- Linux amd64 containers emulated on ARM, Docker Engine 29.8.2, Compose 5.5.0, cgroup v2 and VM kernel 7.2.12-orbstack. The override in `tests/integration/emulation/` adjusts journald only.
- Browser tests used Node.js 26.14.0, Playwright 1.65.2 and Chromium from Debian trixie. Tests read addresses from the deployment configuration and use Compose network DNS.

## Dependency baseline acceptance

| Scenario | Result |
|---|---|
| Both DEB image builds | Downloaded files match their SHA-256 checksums; Ubuntu 26.04 builds separate server and console dependencies |
| Clean installation | PostgreSQL, KSC/IAM and Web Console complete bootstrap and become healthy |
| Database roles | Separate owners; DDL and temporary tables work; SUPERUSER, CREATEDB and CREATEROLE are absent; wrong passwords are rejected |
| PostgreSQL secrets | Root-owned mode 0600 files are copied into tmpfs for `postgres`, without a fixed numeric UID |
| Database readiness | A temporary postmaster listening only on a Unix socket is not marked ready |
| Required-service health check | Stopping the local Network Agent makes the server health check fail |
| Payload permissions | Service accounts can read and execute the required files in an unconfigured container |
| IAM and OpenAPI | Test TOTP enrollment, MFA login, and creation and retrieval of a test group succeed with certificate and DNS name verification |
| Web Console | A separate Chromium instance completes password and TOTP login and opens the authenticated dashboard |
| Separate Network Agent | TLS on port 13000, successful ping and synchronization, and HostId confirmed through klnagchk and OpenAPI |
| Vendor backup | klbackup exports server data and both databases, including IAM, using a nonempty password |
| Full restoration onto empty volumes | KSC/IAM certificates, group, administrator and MFA are retained; a fresh Web Console passes browser login; the same separate agent connects to the restored server |
| PostgreSQL outage and recovery | Server health fails while the database is stopped and recovers when it returns |
| Full recreation after restoration | All three containers are recreated with the same images and volumes; certificates and objects survive; later checks below address first-request readiness |
| Static checks | Python unit tests, Bash syntax and the main and test Compose configurations pass |

Uncompressed image sizes are 746 MB for the server, 596 MB for Web Console and 316 MB for PostgreSQL. Applying payload permissions in the extraction layer reduced the server image from 1.22 GB by removing a duplicate payload layer. [README](../README.md) explains the bases and measurement method.

## Documentation and layout verification

The English documentation and test-directory changes were checked on a fresh isolated deployment using the configuration above. All 16 unit tests, local documentation links, Bash and Python syntax, JavaScript syntax, image builds and Compose configurations passed. Runtime checks covered database permissions and readiness, required services, IAM/TOTP enrollment, OpenAPI group creation, browser login, separate agent synchronization and a vendor backup. The documented network selection also worked with two networks attached to the server.

Container recreation preserved the KSC/IAM certificate hashes, administrator MFA, group and agent HostId. Browser login passed after recreation. The first authenticated OpenAPI request reproduced the startup failure below. That documentation-only pass did not repeat restoration; the later authentication-specific restoration is recorded below.

## Lab login and startup readiness

A fresh isolated installation created `kscadmin` and `kscmfaadmin`. OpenAPI verified password-only `kscadmin` login with TLS and DNS name verification. Chromium reached the authenticated console as `kscadmin` with its password alone and as `kscmfaadmin` with password and TOTP. Explicit enrollment by `kscadmin` restored its MFA challenge, and both OpenAPI and browser MFA login passed. The supported opt-in sequence first uses the MFA administrator to remove the lab exception and allow enrollment.

KSC rejected self-exclusion with error 1184 (`KLSTD`, subcode 0), even with two enrolled administrators. The separate MFA administrator successfully excluded `kscadmin` through the public per-account API. Bootstrap checks that the helper has registered 2FA and verifies the target account's password-only session. Global 2FA is not disabled.

The previous health check reproduced an authentication-startup failure after recreation: the HTTPS listener answered 401 before KSC accepted GUI/OpenAPI sessions. MFA session completion then returned error 1195 (`KLSTD`, subcode 1, application startup or shutdown in the [error reference](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00351.html)). Initialization was waiting for the bundled local Network Agent. The public package's `klnagchk -nagwait` provides the initialization wait now used by bootstrap and health checks. This flag was verified against the pinned DEB; it is not shown in that binary's help output.

The controlled regression freezes the local agent before server startup. The old health check incorrectly passed once OpenAPI returned 401; the corrected check fails until initialization can finish. On the rebuilt images, three full stack recreations each passed the first authenticated OpenAPI request after Compose readiness, with no request retries. Certificates, the test group and the operator-enabled `kscadmin` MFA policy survived. The obsolete installer error-text retry was removed in favor of the vendor initialization wait. Restoration needs an explicit wait too: the vendor restarts services inside an existing container, whose previous healthy status can remain visible during startup.

All 20 unit tests pass, including the two-account policy, retained private seed and rejection of an unenrolled MFA helper. Python, Bash and JavaScript syntax, README's TOTP snippet, local documentation links and all four Compose file combinations pass.

The existing lab deployment also received the two-account policy and readiness fix without changing installed packages. Password-only `kscadmin`, MFA administrator browser login, the test group and the separate agent HostId were verified after recreation. Its older Ubuntu 24.04 image is retained for compatibility with its persisted OS state; new installations use Ubuntu 26.04.

An additional restore check caught an incomplete opt-in flow: registering a TOTP secret while `kscadmin` remained excluded produced an MFA challenge but restoration deleted that secret. The fixture and README now require removal of the exception by the MFA administrator before enrollment, matching KSC's documented exclusion rules.

With that corrected sequence, a new vendor backup was restored onto empty volumes. The fresh target first passed the revised opt-in fixture. After restoration and the separate seed transfer, its first authenticated OpenAPI check passed; both administrators completed password-and-TOTP browser login through a newly installed Web Console. The test group and both certificate hashes matched the source. This repeat covers the two-account authentication changes; the earlier baseline suite covers separate-agent restoration.

## Local-default launcher

The one-command launcher was checked on a fresh isolated deployment using the
same Ubuntu 26.04, PostgreSQL 18.7 and amd64 emulation baseline. Server and
console names were left at `ksc.localhost` and `console.localhost`, with port
8080. Only the Compose project name was changed for isolation; an explicit
no-ports test override avoided collisions with the existing lab. Vendor consent
was supplied through both CLI flags. All three services became healthy.

Chromium completed password-only `kscadmin` login and password-and-TOTP
`kscmfaadmin` login through IAM. The browser fixture resolves `.localhost`
aliases through Docker DNS because its loopback differs from the host browser's.
A separate Network Agent connected over TLS and reported successful
synchronization. OpenAPI verified the password-only session and acceptance group.

A repeat launch retained all private files, KSC/IAM certificate hashes and all
three container IDs. The same result held with conflicting ambient server, port,
deployment ID and project variables. No rebuild or recreation occurred.

The host tests exercise default generation, explicit address/port/project
settings, interactive consent and refusal, unattended refusal, saved agreement,
partial files, failed Compose startup and preservation of existing credentials.
Regressions also cover changed shell defaults, `COMPOSE_PROJECT_NAME` precedence
and a failed consent write that must retain the original deployment settings.
The Docker boundary is simulated in those unit tests; the deployment above
checks the actual engine path. All 36 unit tests, Bash and JavaScript syntax,
local documentation links and anchors, and all four Compose file combinations
pass. This change adds no host package dependencies.

These checks do not establish native Linux or host-browser certificate trust.
The no-ports test does not check published-port reachability. Existing backup
and restoration results above cover the unchanged container runtime.

## Limits and unresolved checks

Missing or mixed volumes and interrupted installation were previously tested at runtime on Ubuntu 24.04 with PostgreSQL 15. Python tests cover the corresponding state checks on the current build, but the complete destructive runtime suite has not been repeated on it.

Native Linux amd64 with AppArmor or SELinux has not been tested. Other untested areas include rootless Docker, cgroup v1, custom TLS certificates, scaling, load, the full managed-product feature set and upgrades over existing volumes. Administration Server hierarchy setup, connection gateways and distribution-point traffic are documented from KSC 17 port references and static Compose checks, but have not been tested end-to-end between deployments. The separate agent test establishes connectivity and identity preservation, not hardware inventory accuracy inside a container.

The browser fixture accepts self-signed HTTPS. It does not establish that a user's browser trusts the PKI. OpenAPI tests and IAM readiness verify the certificate and server name. Health checks do not perform a user MFA login and cannot replace browser acceptance.

Private logs, backups, local configuration, certificates and MFA seeds are excluded from published sources. Reproducible commands are in [operations](operations.md). A klbackup password does not encrypt the entire backup file set.

## Bundled REST API

20 December 2026. On OrbStack with the existing emulated KSC Linux 17.0.0.3992
installation, the default launch built the local arm64 adapter, initialized
its private directory and brought up four healthy services. No adapter image,
reader or CA flags were supplied. The existing lab used the generated
administrator with its original lab MFA policy.

The [README example](../README.md#first-api-request) returned one expanded field
definition, two unassigned devices and a matching device lookup. An anonymous
roots request returned 401. On a repeat launch all adapter file hashes and
the three core container IDs remained unchanged. The isolated no-ports
override removed the API host binding. Fresh setup and consent paths were
also exercised with a simulated Docker boundary. This run did not reinstall
the vendor products, test a restore or verify native Linux amd64.

### Isolated installation and recreation

A second OrbStack run on 20 December 2026 used a fresh source archive,
unique project and images, new secrets, empty volumes, the amd64 emulation
override and host port 18443 for the adapter only. The first launch completed
with four healthy services. The README example returned field metadata and
a complete empty device list. An anonymous roots request returned 401.

Switching to a prebuilt arm64 adapter, repeating launch without the image flag
and forcing recreation retained that image and the hashes of all adapter
configuration files. The same authenticated example passed. With the console
stopped and the adapter running, the restore helper rejected the operation
before staging data. This tests the guard only. A complete restore with the
bundled API and a native Linux amd64 installation remain unverified.

## Managed Linux endpoint (Network Agent and KESL)

29 December 2026. On OrbStack with the running KSC Linux 17.0.0.3992 lab (`kscl17`,
amd64 emulation on ARM), `scripts/stack launch --with-endpoint` built the
1.13 GB Ubuntu 26.04 endpoint image with unpacked `klnagent64` 17.0.0.3992 and
`kesl` 12.5.0.1569 DEBs. Both downloaded packages matched their pinned SHA-256
checksums.

At first start, `kscl-bootstrap.service` configured `klnagent64` over TLS on
TCP 13000, configured `kesl` and ran `kesl-setup.pl --autoinstall` with
`fanotify` and `UPDATE_EXECUTE=no`. KESL activated its built-in trial key.
Bootstrap persisted both systemd units into `/etc/systemd/system`, completed
`klnagchk -sendhb` and reached `healthy` in about 28 seconds.

KSC OpenAPI `HostGroup.GetHostProducts` reported both `Kaspersky Network Agent`
`17.0.0.3992` and `Kaspersky Endpoint Security 12.5 for Linux` `12.5.0.1569`
(tasks `ODS`, `Update`, `oas`) on the endpoint HostId. The REST adapter
(`POST /v1/devices/search`) returned `kscl-endpoint` with `status.state = ok`
and `coverage = complete`.

A forced recreation (`--force-recreate`) replaced the container ID and kept the
exact HostId. Both `klnagent64.service` and `kesl.service` started active,
preflight restored `/opt/kaspersky/kesl` and `/usr/bin/kesl-control`, and both
`kesl-control --get-app-settings` and `klnagchk -sendhb` succeeded. Stopping
either `kesl.service` or `klnagent64.service` caused `healthcheck.sh` to fail,
and starting it again restored health. A repeat `scripts/stack launch` kept all
five container IDs and `stack.env` unchanged.

A separate from-scratch isolated run on empty volumes (`--project kscl-e2e-fresh`,
`--emulation`, `--with-endpoint`, `--endpoint-hostname fresh-linux-01`,
`--without-adapter`, no-ports override) built fresh `server`, `console` and
`endpoint` images and brought all four services to `healthy`. OpenAPI confirmed
`fresh-linux-01` with both Network Agent `17.0.0.3992` and KESL `12.5.0.1569`,
`journalctl -u kscl-bootstrap.service` worked with the emulation override and
forced endpoint recreation kept the exact HostId.

Observed limits:

- `kesl-control --app-info` exited with status 66 because bootstrap skipped
  anti-malware databases (`UPDATE_EXECUTE=no`) and because OrbStack's Rosetta
  emulation path (`/mnt/rv/[rosetta]`) triggered KESL's system-directory
  permissions check.
- Real-time protection tasks stay unavailable until you update databases from
  KSC or Kaspersky update servers.
- Native Linux amd64 (including AppArmor, SELinux and ULKM) and backup
  restoration with the Compose endpoint service remain unverified. All 63 unit
  tests, Bash syntax checks and all six Compose configurations passed.
