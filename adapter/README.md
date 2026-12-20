# ksc-api-adapter

A community Go library and HTTPS service for reading standalone Kaspersky Security Center Linux 17. This module lives in [KSC in a Box](../README.md). The [lab launcher](../README.md#first-start) builds it by default. Run the standalone commands below from this directory. No release has been published.

| HTTP | Go | Result |
| --- | --- | --- |
| `GET /v1/groups/roots` | `client.Groups().Roots(ctx)` | Managed and unassigned roots with stable references |
| `GET /v1/devices/fields` | `client.Devices().DescribeFields(ctx, query)` | Enabled fields by name and intended use |
| `GET /v1/devices/{ref}` | `client.Devices().Get(ctx, ref, nil)` | One current device with verified identity and group access |
| `POST /v1/devices/search` | `client.Devices().Search(ctx, query)` | Direct members of one root with display names, identity evidence and coverage |

Search accepts `group`, optional `fields` (defaults to `display_name`, `fqdn`, `status` and `last_seen`), an optional `display_name` equality filter, native display name ordering and optional `limit`. Always inspect `coverage`. An empty root says nothing about subgroups. The server owns KSC sessions and result handles. Each HTTP request can run on a fresh instance with the same configuration.

## Start here

For the Docker lab, follow the [integrated quick start](../README.md#read-only-rest-api).
Run the standalone commands below from this module directory.

Build with Go 1.27.5. The adapter has no third-party Go dependencies.

```sh
go build -trimpath -o ksc-api-adapter ./cmd/ksc-api-adapter
go test -race -count=1 ./...
```

Follow [local setup](docs/operations.md) for `init`, `serve` and `healthcheck`. For Docker, [build both Linux images](docs/quality-and-release.md#local-linux-candidates) and [start the local container](docs/operations.md#run-a-local-linux-image). Then try the [bounded search](docs/device-search-http.md). The server exposes local liveness and readiness probes. A probe does not test the KSC account.

- [OpenAPI](docs/openapi.yaml) and [Go usage](docs/public-api.md) describe the implemented profile.
- [KSC 17 lab results](docs/standalone-validation.md#adapter-verification) and [verification commands](docs/quality-and-release.md#evidence-per-change) separate tested configurations from release requirements.
- The [documentation index](docs/README.md) links to the architecture and longer-term design. Child navigation, richer filters, and MCP remain future work.
