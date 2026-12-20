# KSC 17 integration for MCP and CLI

Label: wayfinder:map
Status: resolved

The [documentation index](../../docs/README.md) leads to the current contract and evidence. This map preserves the decision history.

## Destination

Agree on a technology-neutral integration contract for KSC 17 Linux that lets a future MCP server and CLI use KSC without implementing protocol workarounds. The map is complete when responsibilities, guarantees, limits and verification criteria are clear enough to write a specification.

## Notes

- Start from the [technical assessment](../../docs/ksc-open-api-17-assessment.md). Distinguish documented behavior, observations and proposals.
- Apply KISS and YAGNI. Start with the simplest behavior that meets an agreed guarantee. Require a concrete failure or current consumer need before adding machinery.
- Apply DRY and SOLID. Give each rule one owner, reference existing decisions and split responsibilities when they change independently. A conceptual distinction need not become a separate module or required field.
- Examine the full range of KSC mechanisms. Coverage of every method is optional. The contract may depart from KSC method names, data shapes and call sequences.
- Use technical examples to test decisions. Keep project documents in English and discussions in Russian.

### Agreed constraints

- The integration owns KSC authentication, session and resource lifetimes, validation, paging, action tracking, error interpretation and normalization. Consumers own presentation, interaction, model context limits and workflow orchestration. Raw RPC stays internal.
- Expose resource operations. Compose native calls where one logical operation requires them. Ordinary calls are self-contained. Cross-call progress uses explicit continuation references, operation references or event checkpoints. Consumers never manage KSC handles.
- Define domain names, types and relationships. Preserve unknown product attributes without loss. Consider single, independent, hierarchical and virtual servers with multiple authorization contexts.
- Treat reads and mutations equally. Examine concurrency, retries, partial effects, uncertain outcomes, verification, cancellation and compensation without assuming transactions.
- Mark evidence as Documented (primary source), Observed (identified live build), Inferred (reasoning from evidence) or Unknown (requires investigation). Track critical unknowns before relying on them.
- Require [progressive disclosure](issues/16-catalog.md#required-progressive-disclosure) for future MCP use. Keep the shared catalog selectively queryable.

## Decisions

- [Server scope and object identifiers in KSC 17](issues/01-scope-evidence.md) — A gateway endpoint can address different targets, and searches can span visible virtual servers.
- [Lifetime of KSC results and actions](issues/02-lifetime-evidence.md) — Collections expire with the session. Action polling requires the originating connection and consumes the final result.
- [Resource identity and authority](issues/03-identity.md) — Opaque references identify scoped objects independently of route and permissions. Search expansion is explicit.
- [Ownership of a resource operation](issues/04-boundary.md) — Domain capabilities define outcomes, adapters own KSC mechanics and consumers own workflows and presentation.
- [Domain values and product extensions](issues/05-values.md) — Typed reads preserve uncertainty and unknown values. Explicit edits must protect untouched data.
- [Failures and observable outcomes](issues/06-errors.md) — Separate outcome, cause, completeness and recovery. Replay requires evidence of safety.
- [Resolving and validating resource references](issues/14-reference-resolution.md) — Self-contained references need no registry. Ambiguous ownership prevents targeted changes.
- [Session isolation and recovery](issues/07-sessions.md) — Each fixed-context client lazily owns one explicit session and serializes calls. Restoring access never implies replay.
- [Long-running work and cancellation](issues/09-actions.md) — KSC owns durable work. Temporary actions stay within the invocation. Future MCP Tasks belong at the adapter boundary.
- [File transfer integrity and interruption](issues/12-files.md) — Stream within the owning operation. Resume only from a confirmed position on an unchanged source.
- [Field catalog coverage and authority](issues/16-catalog.md) — Define supported fields once and expose capabilities per operation, separately from authorization.
- [Bounded reads and continuation](issues/08-queries.md) — Structured server filters, narrow projections, bounded work and explicit continuation guarantees.
- [Mutation safety and reconciliation](issues/10-writes.md) — The host owns human approval. The integration enforces scope and replay safety. Future MCP tools must reflect these semantics in annotations.
- [Event delivery and resumption](issues/11-events.md) — Consumers retain checkpoints. Report continuity gaps and keep optional notifications separate from history.
- [Independent server aggregation](issues/15-aggregation.md) — Optional reads preserve per-source provenance, coverage and ordering under shared limits.
- [Evidence required for contract guarantees](issues/13-validation.md) — Separate design acceptance from live guarantees and agent evaluation.

## Deferred verification

Revisit product-specific exceptions when representative policies expose incompatible schemas. Revisit any limits that depend on the actual server build or inter-server configuration once those environments are known.

## Out of scope

MCP tool design, CLI commands, product workflows, MVP selection, implementation stack, deployment choices and implementation work.
