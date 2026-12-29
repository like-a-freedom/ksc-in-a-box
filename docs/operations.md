# Testing, maintenance and recovery

> [!WARNING]
> **Community lab deployment only. Not production-ready.** This project is unofficial and is not affiliated with, endorsed by, or maintained by Kaspersky. See the [project disclaimer](../README.md).

Run commands from the repository root after [first start](../README.md). `scripts/stack launch` reuses saved settings and passwords; use `--build` only when intentionally rebuilding images. If an initial image build failed, retry with `--build` after resolving the failure. Use your own `stack.env`, the same built images and a complete, matching volume set. Tests that create objects or enroll test MFA belong in an isolated test project.

## Optional amd64 emulation

The main Compose file does not depend on a virtualization platform. For a fresh local lab, `scripts/stack launch --emulation` generates the defaults and starts with the test override. Repeat that option on subsequent launches. On an ARM host with Docker emulation configured, test the amd64 build with:

```bash
scripts/stack -f compose.yaml -f tests/integration/emulation/compose.yaml up -d --wait --wait-timeout 1800
```

This override relaxes executable-memory and syscall restrictions for journald only. Those restrictions caused SIGTRAP in the tested emulation environment. Native Linux does not need the override. The launcher also accepts repeated `-f` options for an explicit Compose file set. Use the same file combination for every subsequent `up` or recreation of an emulated test environment. For restoration, the order is `-f compose.yaml -f tests/integration/emulation/compose.yaml -f tests/integration/compose.no-ports.yaml`.

## IAM, MFA and OpenAPI

New installations provide password-only `kscadmin` and a separate `kscmfaadmin` with 2FA. See [Sign-in credentials and 2FA in README](../README.md#sign-in-credentials-and-2fa) for both password files, the code-generation command and how to enable 2FA for `kscadmin`. Verify the redirect to IAM and return to the authenticated console.

On an isolated test server, first verify the default policy:

```bash
scripts/stack exec -T server python3 - --password-only --create-group < tests/integration/api-smoke.py
scripts/stack exec -T server python3 - --password-only --expect-group --hosts < tests/integration/api-smoke.py
```

Optionally test the operator's choice to enable 2FA after the password-only browser check below:

```bash
scripts/stack exec -T server python3 - < tests/integration/enroll-totp.py
scripts/stack exec -T server python3 - --require-mfa --expect-group < tests/integration/api-smoke.py
```

The fixture first uses the MFA administrator to remove `kscadmin` from the exception list and allow enrollment. It then enrolls the account and saves its test seed in `server_state:/var/lib/kscl-state/admin-totp.json` with mode 0600. Bootstrap does not run this fixture or replace an enrolled authenticator. Recreation and restoration preserve the selected policy. The OpenAPI test verifies the certificate and DNS name using `/trust/klserver.cer`. Keep seeds, QR codes and cookies private. Do not rerun enrollment to obtain a code.

## Browser test

Run the default check before optional `kscadmin` test enrollment. Read addresses, the port and the default Compose network from the running stack. No external gateway or fixed deployment names are needed:

```bash
docker build -t kscl-browser-test tests/integration/browser
server_id=$(scripts/stack ps -q server)
project=$(docker inspect "$server_id" --format '{{index .Config.Labels "com.docker.compose.project"}}')
network=$(docker network ls --filter "label=com.docker.compose.project=$project" \
  --filter 'label=com.docker.compose.network=default' --format '{{.Name}}')
test -n "$network"
console_address=$(scripts/stack exec -T console printenv KSCL_CONSOLE_ADDRESS)
console_port=$(scripts/stack exec -T console printenv KSCL_CONSOLE_PORT)
server_address=$(scripts/stack exec -T server printenv KSCL_SERVER_ADDRESS)
docker run --rm --network "$network" \
  -e TEST_CONSOLE_URL="https://$console_address:$console_port" \
  -e TEST_SERVER_ADDRESS="$server_address" \
  -v "$PWD/tests/integration/browser/login.cjs:/tests/login.cjs:ro" \
  -v "$PWD/secrets:/run/secrets:ro" kscl-browser-test node /tests/login.cjs
```

For `.localhost` aliases, the fixture resolves the console and IAM names through Docker DNS and passes their addresses to Chromium. Its loopback belongs to the test container, so it cannot use the host browser's local-name routing. This adjustment is confined to the browser fixture.

The fixture expects the public package's English UI. It accepts self-signed HTTPS and runs Chromium with `--no-sandbox` in a disposable test container. By default it checks password-only `kscadmin` login and the authenticated dashboard. It does not check browser trust in the PKI. Use test credentials only.

After the test enrollment above, export its private seed and add `-e TEST_REQUIRE_MFA=yes` to the same `docker run` command:

```bash
(umask 077; scripts/stack exec -T server cat /var/lib/kscl-state/admin-totp.json > secrets/admin_totp.json)
```

To test the MFA administrator instead, export `/var/lib/kscl-state/mfa-admin-totp.json` to `secrets/mfa_admin_totp.json` and pass both `-e TEST_USERNAME=kscmfaadmin` and `-e TEST_REQUIRE_MFA=yes`. The fixture must reach the dashboard; an unexpected MFA challenge fails the password-only test.

## Managed Linux endpoint (Network Agent and KESL)

Use the optional `endpoint` service to run a full end-to-end lab with Network Agent 17.0.0.3992 and KESL 12.5.0.1569 inside the Compose network. Start it on a fresh checkout or add it to an existing lab:

```bash
scripts/stack launch --with-endpoint
```

Check agent synchronization, KESL status and KSC registration:

```bash
scripts/stack exec -T endpoint /opt/kaspersky/klnagent64/sbin/klnagchk
scripts/stack exec -T endpoint /opt/kaspersky/kesl/bin/kesl-control --app-info
scripts/stack exec -T server python3 - --password-only --hosts < tests/integration/api-smoke.py
```

Recreate the endpoint container without losing its HostId or KESL state:

```bash
scripts/stack up -d --force-recreate --no-deps --wait --wait-timeout 1800 endpoint
```

Check `klnagchk` before and after recreation to confirm the same `HostId`. For emulation labs, pass `--emulation` on launch so the endpoint also receives the journald override from `tests/integration/emulation/compose.yaml`.

<details>
<summary>Standalone agent-only test container (without KESL)</summary>

The commands below run an independent Network Agent container outside Compose for isolated agent and restore tests. External Network Agent or Kaspersky Endpoint Security devices use the Docker host's address and the published server ports. Set `KSCL_SERVER_ADDRESS` to a host name or IPv4 address reachable from those devices before installation, allow the published ports listed in [README](../README.md) through the host firewall, and configure Network Agent with TLS on TCP 13000.

After selecting `network` as above:

```bash
server_address=$(scripts/stack exec -T server printenv KSCL_SERVER_ADDRESS)
docker build --platform linux/amd64 -t kscl-test-agent tests/integration/agent
docker run -d --name kscl-test-agent --hostname ksc-test-client \
  --platform linux/amd64 --network "$network" --cgroupns private \
  --cap-add SYS_ADMIN --cap-add NET_ADMIN --cap-add NET_RAW \
  --tmpfs /run --tmpfs /run/lock --tmpfs /tmp kscl-test-agent
# Once systemd is ready and you have accepted the test agent's EULA:
docker exec -e KSCL_SERVER_ADDRESS="$server_address" -e KSCL_ACCEPT_EULA=yes \
  -i kscl-test-agent bash -s < tests/integration/agent/configure.sh
# Run after the first synchronization; repeat if it has not completed yet:
docker exec kscl-test-agent /opt/kaspersky/klnagent64/sbin/klnagchk
scripts/stack exec -T server python3 - --hosts < tests/integration/api-smoke.py
```

For emulation, add this mount to `docker run`, before the image name:

```bash
-v "$PWD/tests/integration/emulation/journald.conf:/etc/systemd/system/systemd-journald.service.d/emulation.conf:ro"
```

Compare the HostId, successful synchronization and last connection time in OpenAPI. The server's bundled local agent does not replace this check. Recreating the client container without retaining its state creates a new identity. Keep the same client container for restore testing; switch its network without reinstalling the agent.

</details>

## Network connectivity and hierarchy

The server publishes its [ports](../README.md#first-start) on all host interfaces. Restrict them with the host firewall to the browsers, managed devices, OpenAPI clients and peer Administration Servers that need them:

- Managed devices connect inbound to TCP 8060/8061 for published packages, TCP 17000 for activation, TCP/UDP 13000 for Network Agent, and TCP 13111/UDP 15111/TCP 17111 for KSN proxy when it runs.
- A managed device needs local inbound UDP 15000 for management signals and UDP 15001 when receiving updates and packages from a distribution point. A device acting as a distribution point needs local inbound TCP 13000 (TLS), TCP 13295 (TLS) when acting as a push server, TCP 8060/8061 and the KSN proxy ports. A connection gateway is a Network Agent in a special mode on another device: managed devices connect to its TCP 13000, and in a DMZ deployment it waits for the Administration Server to connect to its TCP 13000. It is not installed or configured by this stack.
- The server container needs DNS and outbound HTTPS to Kaspersky servers for KSN, licensing and updates unless that data is managed manually. It also needs outbound TCP 13000 when it initiates a connection to a DMZ secondary Administration Server or a DMZ connection gateway. Domain controller polling uses TCP/UDP 389 or TCP 636, and configured notifications use the chosen SMTP port.
- The Web Console container needs outbound TCP 13299 to both Administration Servers during hierarchy setup, in addition to browser access on `KSCL_CONSOLE_PORT`.

A hierarchy uses separate installations, not shared volumes or a shared database. Every deployment runs one pinned KSC version with fixed server ports 13000 and 13299, and publishes them on all host interfaces. Use a separate Docker host for each Administration Server: two full stacks on one host collide on published ports. Choose distinct reachable `KSCL_SERVER_ADDRESS` names or IPv4 addresses before installation; each server certificate is issued for its configured name, and the state check rejects changing the address later.

By default, the secondary server connects to TCP 13000 of the primary server. With the "Connect primary Administration Server to secondary Administration Server in DMZ" option, the primary server initiates the connection to TCP 13000 of the secondary server instead. Publish TCP 13000 on both deployments and permit the direction required by the chosen mode. During setup, KSC requires TCP 13299 on both Administration Servers because Web Console connects to each server through that port. After the hierarchy is built, the servers communicate over TCP 13000; only the primary server's TCP 13299 remains required for Web Console access to the whole hierarchy. The public Administration Server certificate is `/var/opt/kaspersky/klnagent_srv/1093/cert/klserver.cer` in the server container and `/trust/klserver.cer` on the shared `trust` volume. Share only that public certificate for certificate exchange; do not copy private keys from the certificate directory.

In Web Console, add the secondary by its reachable address, server SSL port 13000, server API port 13299 and certificate, or configure the secondary side with the primary server address and the primary server's public certificate. Use the pinned KSC 17.0.0.3992 stack on both ends. Follow Kaspersky's [hierarchy setup](https://support.kaspersky.com/ksc-linux/17/178059), [hierarchy traffic](https://support.kaspersky.com/ksc-linux/17/158529) and [DMZ secondary server](https://support.kaspersky.com/ksc-linux/17/158530) instructions for the wizard and certificate trust; self-signed certificates may require manual upload or browser trust. Hierarchy setup is not automated by this repository and has not been tested end-to-end here; see [validation](validation.md).

## Backup

```bash
python3 scripts/vendor-backup.py backup backups/manual-001 --password-file secrets/backup_password
```

The command runs the vendor's `klbackup`, creates a password if the file is absent and exports the backup from a shared staging volume. The server and PostgreSQL both see staging at `/backup`; the PostgreSQL group is resolved dynamically. Failed staging is retained for diagnosis and successful staging is removed. An existing destination directory is never overwritten.

Store the backup directory, `stack.env`, runtime secrets and exact images away from the Docker host. The exported directory has mode 0700 and its files have mode 0600. The klbackup password protects sensitive server data, not the entire file set; use encrypted storage for the backup. Send its password through a separate channel. Copying the PostgreSQL volume alone does not replace a vendor KSC/IAM backup.

At the same backup point, also save the bootstrap MFA administrator's private seed. `klbackup` does not include this wrapper-owned file:

```bash
(umask 077; scripts/stack exec -T server cat /var/lib/kscl-state/mfa-admin-totp.json > secrets/mfa_admin_totp.json)
```

Store that file with the runtime secrets in encrypted backup storage. If you have replaced this account's authenticator, retain the current authenticator instead; the old seed is no longer useful. For fixture-enrolled `kscadmin`, also retain `admin-totp.json`. Never publish these files or paste their contents into logs.

## Restore onto empty volumes

Use a new project name, the original DNS names and runtime secrets, the same PostgreSQL version and the same built images. Retain the source stack and backup. Do not install the target Web Console yet: this procedure creates it after restoring certificates and IAM. This is the project's tested sequence. KSC 17 also provides certificate management tools that this deployment does not automate.

```bash
# Start a fresh server and database beside the source, without published ports:
scripts/stack -p kscl-restored -f compose.yaml -f tests/integration/compose.no-ports.yaml \
  up -d --wait --wait-timeout 1800 server
python3 scripts/vendor-backup.py restore backups/manual-001 \
  --password-file secrets/backup_password --project kscl-restored --replace-target
# Restore the saved MFA seed to match the restored account (not the target's temporary account):
scripts/stack -p kscl-restored exec -T server sh -c \
  'umask 077; cat > /var/lib/kscl-state/mfa-admin-totp.json' < secrets/mfa_admin_totp.json
# Release external ports while retaining the source volumes:
if [ -d secrets/adapter ]; then scripts/stack stop adapter; fi
scripts/stack stop console server
# Publish the restored server's ports and install a fresh console:
scripts/stack -p kscl-restored up -d --wait --wait-timeout 1800
```

The restore helper refuses a running target adapter or console. Keep both
stopped until KSC identity and certificates are restored. Include the matching
`secrets/adapter/` and any `secrets/adapter.image` in the protected backup.
Use the same verified image. Run the [inventory example](../README.md#first-api-request)
after cutover and check that the restored KSC identity is the intended one.
Never start source and target APIs on the same host port.

In an emulated test environment, also include the emulation override as described above. `tests/integration/compose.no-ports.yaml` requires Compose support for `!reset`. The source can keep running while the target's ports are suppressed. `--replace-target` permits overwriting the target server's data. The helper refuses a running console, restarts IAM after restoring its database, refreshes `trust` and explicitly waits for the restarted KSC instance before returning. Docker's previous healthy status can outlive an in-container service restart, so it is not used as the restore-completion signal. Never attach the source console volumes to the target.

After restoration, verify the saved `kscadmin` login policy, MFA administrator login, KSC/IAM certificates, group and synchronization of the same agent HostId. The command above replaces the fresh target's seed with the source seed because the restored database contains the source account's registration. If its authenticator was replaced, use the retained current authenticator. For fixture-enrolled `kscadmin`, also copy the private `admin-totp.json` to target `server_state` with mode 0600. Operators retain their existing authenticator and do not enroll MFA again. Switch the separate test client with `docker network disconnect` and `docker network connect`, then restart its agent service.

After accepting the restored installation, set `KSCL_PROJECT_NAME=kscl-restored` in `stack.env`. Remove the source project only after full acceptance. Check backup compatibility and restore permissions against the [Kaspersky references](versions.md). Do not grant permanent SUPERUSER to the product roles.

## Recreation and failures

```bash
scripts/stack stop console server
scripts/stack stop db
scripts/stack up -d --force-recreate --wait --wait-timeout 1800
```

Compare certificates, the group, both administrators' login policies and the separate agent's HostId before and after recreation. Removing individual volumes, changing the deployment ID or deleting markers is not a repair procedure. Rebuilding with newer APT packages changes the image and may fail the fingerprint check.

On a test installation, also run:

```bash
bash tests/integration/db-smoke.sh
bash tests/integration/db-secrets.sh
python3 tests/integration/db-health.py
bash tests/integration/server-permissions.sh
scripts/stack exec -T server bash -s < tests/integration/health-services.sh
scripts/stack exec -T server bash -s < tests/integration/auth-readiness.sh
```

These check database DDL, temporary tables and role privileges; wrong-password rejection; secret permissions; temporary-postmaster readiness; service-account payload access; and health failure when a required agent stops. The service test stops the local agent; the authentication-readiness test freezes it while the server starts, then confirms that an OpenAPI 401 response cannot pass readiness. Both restore services through traps. Run them only on an isolated project. To test a database outage, stop `db`, wait for the server health check to fail, start the database and verify login recovers without reinstalling the product.

## Diagnosis

```bash
scripts/stack ps
scripts/stack exec server systemctl --failed
scripts/stack exec server journalctl -u kscl-bootstrap.service --no-pager
scripts/stack exec console journalctl -u kscl-bootstrap.service --no-pager
scripts/stack exec endpoint journalctl -u kscl-bootstrap.service --no-pager
```

KSC error `1195` from `KLSTD`, subcode `1`, means application startup or shutdown according to the [KSC 17 error reference](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00351.html). Previously, the HTTPS listener answered 401 before the local Network Agent had completed server initialization, so health checks passed too early. Bootstrap and health checks now wait through the installed vendor `klnagchk -nagwait` command. This behavior was verified with the pinned public KSC package; see [validation](validation.md). If this error returns on a healthy container, collect service journals and agent diagnostics. Do not reset MFA or treat it as a bad TOTP code. Acceptance scripts fail the request without silent retries.

Healthy containers do not imply that every optional systemd unit is active. Emulation may cause unrelated OS units to fail; that does not make the same failures acceptable on native Linux.

After an interrupted first configuration, the `initializing` marker blocks another installation attempt. Preserve all volumes and inspect `/run/kscl/installer.log` as root while the container is still running. `/run` is temporary and disappears when the container stops. The wrapper redacts known passwords from output; review the product's own traces separately before sharing them. There is no automatic database reset or partial-install repair. Use another project with empty volumes for a new attempt. Keep the old project for diagnosis or restore a consistent backup.
