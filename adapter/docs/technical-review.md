# Technical design review before implementation

18 December 2026 · Maintainer review of the proposed standalone profile and schema. No independent reviewer or running adapter was involved.

## Findings

| Priority | Finding | Disposition |
| --- | --- | --- |
| High | Two clients with different MAC keys can reject each other's references without exercising authorization. | The [release test](quality-and-release.md#ci-and-the-live-lab) now holds keys and target generation constant in an isolated fixture. Actual role enforcement remains unverified. |
| High | The release profile includes device detail while the [identity evidence](resource-references.md#evidence-and-remaining-checks) covers only fresh sessions. | Keep GET in the draft. Require move, reinstall, stale identity and changed-permission tests before shipping the four-operation profile. |
| High | The sidecar needs dedicated KSC rights and file access for its runtime UID. Network reachability alone cannot demonstrate either. | Gate the demo independently. Never inherit administrator credentials to simplify installation. |
| Medium | The schema accepted empty truncated pages and display name predicates containing NUL or line breaks. | Tightened the draft and examples of expected behavior. Verify both schema and implementation reject them. |
| Medium | A structurally valid field response can advertise unsupported sorting and filtering on last_seen. | Require a catalog comparison in [contract tests](quality-and-release.md#contract-first). The schema deliberately leaves allowed combinations to the catalog. |
| Medium | Health checks can pass while the first authenticated call fails. | Keep probes independent of KSC and require an authenticated roots read in acceptance. |
| Medium | MFA cancellation returned HTTP 401 on EndSession. | Keep remote cleanup unconfirmed. Verify actual disposal before claiming reliable MFA cancellation. |

## Recommendation

Proceed to the first read-only implementation slice. Keep publication blocked until the [release criteria](quality-and-release.md#first-community-release-decision) are evidenced. Start with the restricted-account fixture, roots and the two-agent search. These checks exercise the authorization assumptions before adding further resources.
