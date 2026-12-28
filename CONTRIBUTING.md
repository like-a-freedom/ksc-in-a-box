# Contributing

Contributions are for an unofficial community lab deployment, not a production installation method. Read the [project disclaimer](README.md), [architecture](docs/architecture.md) and [validation limits](docs/validation.md) first. The deployment must work independently of Docker Desktop, OrbStack and any particular host directory. Optional emulation adjustments belong in `tests/integration/emulation/`.

## Repository layout

This repository owns Compose, the launcher and lab credentials.
The [adapter repository](https://github.com/like-a-freedom/ksc-api-adapter) owns the Go module, HTTP contract, Dockerfile and tests.

## Update the adapter

1. Publish the change in the adapter repository and check its CI results.
2. Copy the full commit ID from `git -C ../ksc-api-adapter rev-parse HEAD` into the adapter build URL in `compose.yaml`. Update the same commit ID in the adapter links in `README.md` and `docs/adapter-sidecar.md`.
3. Run the checks below and `docker compose --env-file stack.env.example --profile adapter build adapter`. Verify the [first API request](README.md#first-api-request) on a disposable lab.
4. To roll back, restore the previous commit ID and run `scripts/stack launch`. An explicit image selection takes precedence. See the [adapter guide](docs/adapter-sidecar.md) before switching back to source builds.

## Quick checks

Run from the repository root. These checks do not download KSC or require EULA acceptance:

```bash
python3 -m unittest discover -s tests/unit -v
for script in container/*.sh scripts/stack tests/integration/*.sh tests/integration/agent/*.sh; do bash -n "$script"; done
docker compose --env-file stack.env.example config --quiet
docker compose --env-file stack.env.example -f compose.yaml -f tests/integration/compose.no-ports.yaml config --quiet
docker compose --env-file stack.env.example -f compose.yaml -f tests/integration/emulation/compose.yaml config --quiet
```

CI runs these checks. They do not install KSC or replace [end-to-end acceptance](docs/operations.md). For behavior changes, reproduce the failure in a test before applying a small fix. Test the full runtime in a separate project with its own secrets and empty volumes.

The launcher tests use real private files and a disposable Docker command boundary; they do not start an engine. Cover consent, local defaults, explicit overrides and preservation of existing credentials when changing startup behavior.

`tests/unit/` contains independent Python checks. `tests/integration/` contains checks that require Docker images or a running stack, plus browser and agent fixtures. Its `compose.no-ports.yaml` override suppresses published ports for a second installation on the same host. It is also used during restoration.

## Updating packages and images

1. Check the public catalog and component compatibility using the [primary sources](docs/versions.md). Under `ksc → Build → Debian;;x64`, select Administration server, Web console and Network agent separately, with the intended region and language. Download each package, compare its SHA-256 checksum with the catalog and read `Package`, `Version` and `Architecture` using `dpkg-deb -f`.
2. Pin URLs, checksums and versions in the Dockerfiles, and base tags and digests in Compose and Dockerfiles. Check the current supported LTS, PostgreSQL and test dependencies. Explain any larger base image in README.
3. Build for `linux/amd64`. Inspect `docker image inspect` and `docker history` for payload duplication caused by permissions in a later layer. Remove libraries only after checking installation, binary dependencies and user workflows.
4. Repeat clean installation, default password-only login, the separate MFA administrator, opt-in `kscadmin` MFA and Web Console login, separate agent synchronization, database outage, recreation and full restoration. Run the isolated local-agent authentication-readiness regression. Compare certificates, the test group, both account policies and the agent HostId; retain the private MFA seed with backup secrets. Preserve the original images before testing existing state.
5. Update [versions](docs/versions.md), [validation](docs/validation.md) and the [roadmap](docs/roadmap.md) with the code. Results from an older base or PostgreSQL major version do not establish that the new configuration works.

APT builds are not guaranteed to be bit-for-bit reproducible. Archive the resulting images or pin them by digest in your registry. Automated in-place upgrades of existing volumes are not implemented.

## Preparing sources for publication

Use the same checkout for development and local labs. The launcher creates `stack.env` and `secrets/` there; these are ignored deployment files, not release assets. No separate copy of the source tree is needed.

Publish the root documents, `compose.yaml`, `stack.env.example`, `container/`, `scripts/`, `tests/`, `docs/`, `.github/workflows/`, `.gitignore`, `.dockerignore` and `.gitattributes`. Builds download the vendor packages. Exclude `stack.env`, `.stack.env-*`, `.env*`, `secrets/`, `db_data/`, `backups/`, `.work/`, logs, MFA seeds and QR codes, and private TLS keys. `.dockerignore` admits only `container/` into product build contexts.

Before publishing through Git, inspect `git status --short --untracked-files=all`, then `git diff --cached --stat` and the staged contents. `.gitignore` does not remove secrets already tracked in the index or history. Keep deployment data and unredacted diagnostics outside the published source tree. Check every outgoing URL, hostname, email address and absolute host path. Retain required license notices and attribution.

For source releases, use `git archive` from a reviewed commit instead of compressing a working deployment directory. `.gitattributes` excludes common local deployment files from these archives; it does not protect a Git push or replace review of tracked files and history. Publish the wrapper sources separately from any built image containing Kaspersky software. The repository's Apache-2.0 license does not authorize redistribution of that software.

Include Docker, Compose and kernel versions, architecture, reproduction steps and redacted diagnostics in issues and pull requests. Report vulnerabilities through a private channel provided by the published repository's owner before opening a public issue. Contributions to the repository's own code and documentation use [Apache-2.0](LICENSE); Kaspersky's terms remain separate.
