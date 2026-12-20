# Remaining work

These are unresolved checks and implementation limits for the [unofficial community lab deployment](../README.md). This roadmap does not make it a production installation option. For the current evidence, see [validation](validation.md). For commands, see [operations](operations.md).

## Lab reliability and compatibility checks

1. Repeat end-to-end acceptance on native Linux amd64 with cgroup v2. Record Engine, Compose and kernel versions, AppArmor/SELinux behavior, service shutdown, database outage and recovery, and the required capabilities. Any host policy adjustment should address a reproduced failure.
2. Repeat destructive tests for missing or mixed volumes and interrupted installation on the current base. Unit tests alone do not establish runtime recovery behavior. Extend startup fault injection beyond the local-agent readiness regression in [validation](validation.md).
3. Test infrastructure-issued certificates and document replacement through KSC 17, including IAM and Web Console trust. Bootstrap currently automates only the initial self-signed certificates.
4. Have a second operator use the one-command launcher from README on empty volumes, checking both local defaults and a remote-address override. Size resources for the intended workload and define backup retention and restore checks.
5. Test an Administration Server hierarchy between two deployments on separate Docker hosts, including certificate exchange, both join modes, firewall restrictions, and the documented ports for connection gateways and distribution points.

## Further changes

- Design and rehearse product and base OS upgrades. The package fingerprint currently blocks package changes over persisted `/etc` and dpkg state. Until a tested upgrade procedure exists, use a vendor backup to restore onto a separate installation.
- Add opt-in runtime CI on native amd64, with explicit operator acceptance of the EULA and Privacy Policy, timeouts and cleanup limited to that run's resources. Default CI runs static checks only.
- Assess narrower privileges and a smaller persisted `/etc` based on observed vendor installer behavior, while retaining identity checks. Replacing the service manager or removing vendor payload solely to reduce image size is outside the current work.

Migration of unrelated existing installations, HA, external PostgreSQL and reverse proxies are outside the validated workflow. Each needs its own design and tests.

## REST API

The [bundled adapter](adapter-sidecar.md) starts by default. Verify the complete first launch on native Linux amd64 and repeat the [inventory example](../README.md#first-api-request) after a restore.
