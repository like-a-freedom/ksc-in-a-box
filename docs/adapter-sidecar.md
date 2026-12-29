# REST adapter

The [quick start](../README.md#read-only-rest-api) builds the
[KSC API adapter](https://github.com/like-a-freedom/ksc-api-adapter) from the commit pinned in [compose.yaml](../compose.yaml).
BuildKit fetches the source from GitHub. You only need the lab checkout.
For an offline lab, load a trusted image and select it with `--adapter-image`.

## Startup sequence

1. The launcher waits for the database, KSC and console. The [Compose profile](../compose.yaml)
   keeps the adapter out of the initial startup until its files exist. A raw
   Compose invocation alone does not provision these files.
2. Compose builds the host-platform adapter from its own restricted build context.
   The launcher stages the generated lab password and copies the public KSC
   certificate from the project's running server through Docker. This trusts
   the local Docker daemon and server container. The adapter never mounts
   the server trust volume, console bootstrap token or Docker socket.
3. An offline initializer creates the private configuration under
   `secrets/adapter/`. The long-running service uses the launching UID and GID,
   a read-only filesystem and config mount, no capabilities and no new privileges.
   Port 8443 is bound to host loopback. Containers on the shared bridge can also
   reach the internal listener. HTTPS and bearer authentication are required.
4. Repeat launches preserve the configuration. The stack wrapper includes the
   adapter profile for lifecycle commands once the directory exists. Use the same
   user, project, Compose files and emulation settings. The legacy `--with-adapter`
   flag remains accepted. `--without-adapter` skips setup without removing state.

## Use a dedicated reader

For a new installation first run `scripts/stack launch --without-adapter`.
Create a dedicated internal reader in KSC with Basic read access on the
Administration Server. The unattended service requires an account permitted
to sign in without an interactive second factor. Do not disable global MFA.
Obtain the public KSC certificate from the trusted installation and verify it.
Use a private single-line password file and a PEM certificate.

```bash
scripts/stack launch --adapter-account reader \
  --adapter-password-file /private/path/reader-password \
  --adapter-ca-file /private/path/verified-ksc.pem
```

Supply all three options together on first initialization only. Later launches
reuse the copies. For an existing adapter stop it, change the account and
password together following the [configuration guide](https://github.com/like-a-freedom/ksc-api-adapter/blob/d8b9017141d20e85173d4a0f8e2b5a5dd00c4478/docs/operations.md),
then start it and check roots. The adapter never falls back to another identity.

## Existing installations

If the original administrator password has changed or MFA is enabled, use the
reader options above on the first adapter launch. Until then use
`scripts/stack launch --without-adapter`. If initialization already copied
obsolete credentials, stop the adapter and update `ksc.account` in
`secrets/adapter/config.json` and the matching `secrets/adapter/ksc-password`
(mode 0600). Keep the TLS and reference keys. Repeat launch and verify roots.
The adapter does not enroll accounts or grant MFA exceptions.

If the console already occupies 8443, save this override as `api-port.yaml`
using Compose 2.24.4 or newer. Keep the same files on later launches and
recreation. Replace 8443 with 18443 in the host API examples only.

```yaml
services:
  adapter:
    ports: !override ["127.0.0.1:18443:8443"]
```

```bash
scripts/stack launch -f compose.yaml -f api-port.yaml
```

## Image selection

To use a trusted prebuilt local image, add `--adapter-image IMAGE`.
Successful launch saves the choice in `secrets/adapter.image` for repeat
launches and lifecycle commands. Supply another verified image to switch.
Remove only this selection file and rerun launch to return to the pinned build.
Avoid explicit Compose builds with a custom tag, which could overwrite it.
Initializing a new configuration with a custom image requires explicit credentials and CA.
An image can read all mounted secrets. Verify its origin before use.

## Verification

Run the [README example](../README.md#first-api-request) after launch. A healthy
container establishes local readiness only. Run host tests with
`python3 -B -m unittest discover -s tests/unit` from the checkout. Run
[adapter tests](https://github.com/like-a-freedom/ksc-api-adapter/blob/d8b9017141d20e85173d4a0f8e2b5a5dd00c4478/docs/quality-and-release.md) in the adapter repository.
The earlier [standalone evidence](https://github.com/like-a-freedom/ksc-api-adapter/blob/d8b9017141d20e85173d4a0f8e2b5a5dd00c4478/docs/standalone-validation.md)
records the KSC version, identity checks and restricted-reader experiments.
