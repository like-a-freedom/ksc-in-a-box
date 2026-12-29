# Pinned versions and sources

Checked on December 9, 2026 (KESL checked on December 29, 2026). These are the current public `en-INT`, Debian x64 packages selected from Kaspersky Downloads at those dates. Server, console and KESL versions are independent. The catalog reports the KSC release number for Web Console; its DEB version is 17.0.14734.

## Kaspersky packages

| Component | Package version | Public download | SHA-256 |
|---|---|---|---|
| Administration Server | 17.0.0.3992 | [ksc64_17.0.0-3992_amd64.deb](https://products.s.kaspersky-labs.com/administrationkit/ksc10/17.0.0.3992/english-INT-33392268-en/aebb484b2e3545279a4dc0d3ea9c2adf/ksc64_17.0.0-3992_amd64.deb) | `e39a2df991638d309da6af7b766e28943321dd534b8f693907da227078bc5d37` |
| Web Console | 17.0.14734 | [ksc-web-console-17.0.14734.x86_64.deb](https://products.s.kaspersky-labs.com/administrationkit/ksc10/17.0.0.3992/english-INT-47003992-en/32ae17775474446299ee2707f0658199/ksc-web-console-17.0.14734.x86_64.deb) | `44256df45ce5a4eb13eec6b82ca3708cc8dd123098eb2c4f4ced98696acf994b` |
| Network Agent | 17.0.0.3992 | [klnagent64_17.0.0-3992_amd64.deb](https://products.s.kaspersky-labs.com/administrationkit/ksc10/17.0.0.3992/english-INT-33392268-en/5bad0ec1688b4d6ab0a28ab5a2c32c6f/klnagent64_17.0.0-3992_amd64.deb) | `af171821101efa19fe51239993a2d3a47c27fc33fdbfccb073314d5152d68bd1` |
| Kaspersky Endpoint Security for Linux | 12.5.0.1569 | [kesl_12.5.0-1569_amd64.deb](https://products.s.kaspersky-labs.com/endpoints/keslinux10/12.5.0.1569/multilanguage-INT-12.5.0.1569/bea1bdf31c994da9b2ff31980a4c2f44/kesl_12.5.0-1569_amd64.deb) | `ad1c5cfd7e14a704a3727e6ae04caec747bde09867805d175f7055bc073382ef` |

Checksums were calculated from downloaded files and match the `SHA256` fields in the [public JSON catalog](https://api-router.kaspersky-labs.com/downloads/search/v5/b2b?productcode=2911379&sites=https%3A%2F%2Fwww.kaspersky.com). Package `Architecture` is `amd64`. See the [download page and EULA](https://www.kaspersky.com/small-to-medium-business-security/downloads/endpoint).

## Base and test images

Each digest below identifies a multi-platform index. Product builds explicitly select `linux/amd64`.

| Purpose | Tag | Index SHA-256 |
|---|---|---|
| Server, console, endpoint and test agent | `ubuntu:26.04` | `a8417def3fc37c2d8cf513fe69ef871d415a45a27847779fae461c5047710edd` |
| Database | `postgres:18.7-alpine3.25` | `4239b4eefbca93fc6c8acc998198c6fdccfdf74d1c05f4aebf882998bdc01411` |
| Browser test only | `node:26.14.0-trixie-slim` | `0266f6c9d930c7e62881a56f737231ea23fc02b0e96703da0784a09032f71389` |

At the check date, PostgreSQL matched `18-alpine` and Node.js was the current LTS. Playwright is pinned to 1.65.2; Chromium comes from the base image's Debian repository. APT packages are not pinned to a snapshot repository, so the base digest and DEB checksums do not make the entire build bit-for-bit reproducible. Preserve the resulting images by immutable digest. The [update procedure](../CONTRIBUTING.md) requires fresh-volume validation.

## Primary documentation

- [Administration Server requirements](https://support.kaspersky.com/KSCLinux/17/en-US/255791.htm) and [Web Console requirements](https://support.kaspersky.com/ksc-linux/17/255792) list Ubuntu 26.04 LTS.
- [KSC 17 changes](https://support.kaspersky.com/ksc-linux/17/12521) include PostgreSQL 18 support and certificate management. This project makes no claim that its Docker/Alpine topology is separately certified.
- [PostgreSQL settings](https://support.kaspersky.com/ksc-linux/17/241223), [database and role preparation](https://support.kaspersky.com/ksc-linux/17/242538), and [restore account permissions](https://support.kaspersky.com/ksc-linux/17/156275).
- [Silent server installation](https://support.kaspersky.com/ksclinux/17/en-US/246025.htm), [console installation JSON](https://support.kaspersky.com/ksc-linux/17/181969), and [ports](https://support.kaspersky.com/ksc-linux/17/158830).
- [Adding a secondary Administration Server](https://support.kaspersky.com/ksc-linux/17/178059), [hierarchy traffic](https://support.kaspersky.com/ksc-linux/17/158529), [secondary server in DMZ](https://support.kaspersky.com/ksc-linux/17/158530), [connection gateway traffic](https://support.kaspersky.com/ksc-linux/17/183058), and [distribution point traffic](https://support.kaspersky.com/ksc-linux/17/158532).
- [Backup contents and restore conditions](https://support.kaspersky.com/ksc-linux/17/92439), [migration to a new server](https://support.kaspersky.com/ksc-linux/17/294125), and [product upgrades](https://support.kaspersky.com/ksc-linux/17/235425).
- [OpenAPI error definitions](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00351.html), including the startup/shutdown meaning of error 1195, subcode 1.
- [KSC 17 two-factor authentication requirements](https://support.kaspersky.com/ksc-linux/17/211333), [per-account exclusions](https://support.kaspersky.com/ksc-linux/17/211462), and the [TotpUserSettings OpenAPI interface](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00640.html). Keep an administrator with configured 2FA to manage exceptions and enrollment permissions.
- [KESL 12.5 documentation](https://support.kaspersky.com/kes-for-linux/12.5.0/264265), [initial configuration script](https://support.kaspersky.com/ca/kes-for-linux/12.4.0/197909), [autoinstall parameters](https://support.kaspersky.com/ca/kes-for-linux/12.4.0/197289), and [command-line reference](https://support.kaspersky.com/kes-for-linux/12.5.0/264964).
- [Official PostgreSQL image](https://github.com/docker-library/docs/blob/master/postgres/README.md): from version 18, mount the volume at `/var/lib/postgresql`; the default PGDATA includes the major version.

The launcher adds no third-party host dependencies beyond Python 3.12+, Bash
and Docker Compose 2.24.4+. Its local names follow [RFC 6761, section 6.3](https://www.rfc-editor.org/rfc/rfc6761#section-6.3).
Compose's [image/build rules](https://docs.docker.com/compose/compose-file/build/)
allow missing product images to be built. A fresh launch explicitly requests a
build from the checkout; repeat launches reuse images unless `--build` is given.
