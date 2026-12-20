# Bundled REST adapter

The [quick start](../README.md#read-only-rest-api) uses the code in [adapter/](../adapter/).
This directory contains the Go module, its Dockerfile, tests, [contract](../adapter/docs/openapi.yaml)
and design documentation. It was imported from ksc-api-adapter revision
`6297b66`. Maintain the lab implementation here. No sibling repository, external
adapter image, host Go toolchain or Git submodule is required.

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
password together following the [configuration guide](../adapter/docs/operations.md),
then start it and check roots. The adapter never falls back to another identity.

To use a trusted prebuilt local image, add `--adapter-image IMAGE` on each
launch. First use of a custom image requires explicit credentials and CA.
An image can read all mounted secrets. Verify its origin before use.

## Verification

Run the [README example](../README.md#first-api-request) after launch. A healthy
container establishes local readiness only. Run host tests with
`python3 -B -m unittest discover -s tests/unit` from the checkout. Run
[adapter tests](../adapter/docs/quality-and-release.md) from the adapter directory.
The earlier [standalone evidence](../adapter/docs/standalone-validation.md)
records the KSC version, identity checks and restricted-reader experiments.
