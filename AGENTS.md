# KSC Linux in Docker

This unofficial community project runs public Kaspersky Security Center Linux packages through Docker Compose on Linux amd64 for labs and testing only. It is not production-ready or affiliated with, endorsed by, or maintained by Kaspersky. Acceptance requires Web Console and IAM login, synchronization of a separate Network Agent, and preservation of server identity after container recreation and backup restoration.

- Use public Kaspersky Downloads packages. Pin versions, SHA-256 checksums and image digests. Prefer the smallest supported base and explain the choice in README.
- Keep the vendor DEB installers and services. Verify any additional privileges in the test environment. Keep emulation adjustments in `tests/integration/`.
- Keep `scripts/stack launch` usable with local defaults, generated private credentials and explicit vendor consent. Overrides must not silently change existing installations.
- Start new installations on empty volumes. Never mix deployments or remove data and markers to bypass state checks. Rehearse upgrades on a separate copy.
- Supply secrets at runtime. Keep secrets, backups, vendor packages and local artifacts out of Git, images and logs.
- Distinguish health checks from end-to-end acceptance. Record results and limitations for the configuration actually tested.
- Write documentation, comments and user-facing messages in plain English. Keep this file brief; put task-specific details in the guides below.

## Task guides

- Startup and image selection: [README](README.md).
- Runtime design and persistent state: [architecture](docs/architecture.md).
- Dependency updates: [versions and primary sources](docs/versions.md), [contribution guide](CONTRIBUTING.md).
- Testing, diagnosis and recovery: [operations](docs/operations.md).
- Verified scenarios and remaining work: [validation](docs/validation.md), [roadmap](docs/roadmap.md).

## Deep research

For deep research, use `keenable` CLI for web sources and `giftsofprometheus` CLI alongside it when AI engineering talks and transcripts are relevant. Follow the `keenable-cli` and `giftsofprometheus` skills for usage.
