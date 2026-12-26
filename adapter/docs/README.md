# ksc-api-adapter documentation

The [standalone service](../README.md) implements root and field discovery, bounded direct device search and lookup by reference on KSC Linux 17. Start with [setup](operations.md), the [HTTP example](device-search-http.md), [OpenAPI](openapi.yaml) or the [Go API](public-api.md). See the [adapter verification record](standalone-validation.md#adapter-verification) for tested versions and limitations.

The [integration concept](integration-concept.md) and [REST priorities](http-api-assessment.md) describe the wider design. The [full read and write contract](full-contract.md) drafts mutations across the whole [KSC 17 Open API](native-coverage.md). The [decision record](contract-decisions.md) explains its choices. The [validation matrix](validation-strategy.md#live-verification-matrix) covers current and future work.

- The [technical assessment](ksc-open-api-17-assessment.md) explains why the API is usable and where KSC retains state.
- The [glossary](../GLOSSARY.md) defines the terms used across the contract.
- The [architecture review](validation-strategy.md#architecture-review) records the consistency checks and limits of this design. All findings from both the [first independent review](independent-review.md#decision) and the [second-round critical review](independent-review-round-2.md#decision) are resolved at design level.
- For future MCP work, start with [progressive disclosure](integration-concept.md#required-progressive-disclosure) and [adapter acceptance](validation-strategy.md#future-mcp-acceptance). MCP tools and an end-user query CLI remain open. The existing binary manages the service.

## Operations

The [operator guide](operations.md) covers local setup, secrets, TLS, [Docker](operations.md#run-a-local-linux-image) and shutdown. See [local Linux candidates](quality-and-release.md#local-linux-candidates) for the unsigned builds and their verification steps. The [observability contract](observability.md) defines structured logs, local tracing and redaction. [Platform telemetry](observability.md#optional-telemetry) is deferred.

## Technical design

The [Go architecture](go-design.md) defines package responsibilities, dependency checks and the lifetime of a request. The [client contract](client-contract.md) covers configuration and authority. The [transport design](ksc-transport.md) documents KSC protocol, recovery and cleanup. [REST conventions](rest-conventions.md) cover versioning, errors and identity. The [stack selection](stack-selection.md) explains the Go decision.

The [reference design](resource-references.md) covers root roles, device identity and cross-process resolution. The [resource model](resource-model.md) proposes typed snapshots, references and field presence rules.


## Engineering and release

The [implementation review](implementation-review.md) links the corrected findings to code, regression tests and live verification.

The [quality and release plan](quality-and-release.md) covers testing, compatibility, the isolated lab and artifact verification. The [maintainer review](technical-review.md) records the first release risks. The [first independent review](independent-technical-review.md) and [second-round technical review](independent-technical-review-round-2.md) record decisions and regression tests for the standalone profile.

## Research

| Question | Evidence and open issues |
| --- | --- |
| How do PATs, IAM and KSC sessions interact? | [Authorization](research/authorization.md) |
| Which server owns this object? | [Identity and scope](research/identity-and-scope.md) |
| What survives a disconnect? | [Resource lifetimes](research/resource-lifetimes.md) |
| Can a projected value be edited safely? | [Data and settings](research/data-and-settings.md) |
| What can a failed call establish? | [Errors](research/errors.md) |
| Can a reader resume without losing events? | [Events](research/events.md) |
| How can a transfer be verified? | [Files](research/files.md) |
| How should callers filter and select fields? | [Query design and agent evaluation](research/query-design.md) |

The [decision map](integration-research/map.md) preserves the discussion history. Maintain agreed behavior in the concept, supporting evidence in research and acceptance criteria in the validation strategy.
