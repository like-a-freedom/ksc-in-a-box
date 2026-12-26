# Full read and write contract

25 December 2026 · Draft for discussion · Extends the [integration concept](integration-concept.md) · [Native coverage map](native-coverage.md)

The [implemented profile](public-api.md) reads roots, field metadata and devices. This draft defines how the adapter grows into a contract that reaches every administrator outcome of the KSC 17 Open API, including changes. It applies the agreed [mutation rules](integration-concept.md#mutation-safety-and-reconciliation), [outcome rules](integration-concept.md#failures-and-observable-outcomes) and [long-running work rules](integration-concept.md#long-running-work-and-cancellation). Nothing here is implemented or verified live. The [decision record](contract-decisions.md) explains each choice.

## 1. What "full" means

The goal is outcome coverage, not method coverage. The KSC 17 reference has 127 classes and 899 methods. The [coverage map](native-coverage.md) gives each one exactly one disposition:

| Disposition | Methods | Rule |
| --- | --- | --- |
| expose | 704 | Reachable through a typed domain operation |
| internal | 69 | Used by the adapter to implement operations, such as `Session`, `ChunkAccessor`, `SrvView`, `SsContents` and `AsyncActionStateChecker` |
| exclude | 126 | Out of scope with a stated reason, such as direct Network Agent calls (`Nag*`), local crypto helpers, cloud and MSP features, and console plumbing |

The contract is complete when every exposed method is reachable through a documented operation, or is explicitly merged into another operation. There is still no generic RPC tunnel, no raw `params` passthrough and no native method names in public routes. Several native methods can serve one operation (`AddGroup`, `UpdateGroup`, `GetGroupInfoEx` behind group create and update). One native method can serve several operations when its effect depends on state (`RemoveHosts` behind "move to Unassigned" and "delete device").

## 2. Operation descriptor

Every public operation, read or write, has one descriptor. The descriptor is the single source for the OpenAPI document, policy checks, discovery responses and future MCP annotations. It is declared in Go next to the operation, in the same way as the existing [field catalog](integration-concept.md#field-catalog-coverage-and-authority).

| Property | Values | Used for |
| --- | --- | --- |
| `id` | Stable dotted name, for example `tasks.run` | Operator switches, audit, discovery, OpenAPI `operationId` |
| `impact` | `read`, `update`, `execute`, `destructive` | Operator switches, MCP `readOnlyHint` and `destructiveHint` |
| `replay` | `idempotent`, `non_idempotent`, `unknown` | Retry ownership, MCP `idempotentHint`. Writes default to `unknown` until evidence exists |
| `blast_radius` | `target`, `group_subtree`, `server`, `fleet` | Preview content and bound checks. A policy assigned to a group has radius `group_subtree` |
| `precondition` | `native_revision`, `fingerprint`, `none` | How the change detects a concurrent edit (section 4) |
| `guarantee` | `accepted`, `persisted`, `verified`, `applied` | The strongest outcome the operation can prove on success (section 5) |
| `duration` | `bounded`, `ksc_task`, `async_action` | Whether the call returns a final result or a reference (section 6) |
| `secrets` | `none`, `write_only` | Whether input carries secrets that must be protected before dispatch and never echoed |
| `evidence` | `documented`, `observed`, `inferred`, `unknown` | Evidence for each claimed property. Exposure requires at least `observed` for `replay`, `precondition` and `guarantee` |

An operation without a complete descriptor cannot be routed. A test checks that every exposed native method from the coverage map is referenced by at least one descriptor.

## 3. Routes and verbs

Routes extend the existing [REST conventions](rest-conventions.md) with the same strict decoding, problem responses, references and `no-store` caching.

| Intent | HTTP | Example |
| --- | --- | --- |
| Read one | `GET /v1/{collection}/{ref}` | `GET /v1/policies/pol_…` |
| Search | `POST /v1/{collection}/search` | `POST /v1/tasks/search` |
| Create | `POST /v1/{collection}` | `POST /v1/groups` |
| Change selected fields | `PATCH /v1/{collection}/{ref}` with `application/merge-patch+json` or a typed change body | `PATCH /v1/groups/grp_…` |
| Delete | `DELETE /v1/{collection}/{ref}` | `DELETE /v1/tasks/tsk_…` |
| Domain action | `POST /v1/{collection}/{ref}/{action}` | `POST /v1/tasks/tsk_…/run` |
| Bulk action | `POST /v1/{collection}/{action}` with explicit targets | `POST /v1/devices/move` |
| Preview any change | Same route with `/preview` appended. Optional. No effect | `POST /v1/tasks/tsk_…/run/preview` |

Rules:

- `PUT` and whole-object replacement are not offered by default. A projection is never a basis for replacement. Full replacement, where KSC needs it, is a separate action with explicit intent, such as `policies/{ref}/settings/replace`.
- Each reference type gets its own prefix: `grp_`, `dev_`, `tsk_`, `pol_`, `prf_` (policy profile), `pkg_`, `rpt_`, `usr_`, `rol_`, `srv_`, `vsr_` and others as domains land. References stay self-contained and MAC-protected under the [reference design](resource-references.md).
- Bulk requests list every target explicitly and are bounded per descriptor. There is no "all devices matching a filter" write. A consumer searches, inspects the result and then sends explicit references.

## 4. Change lifecycle

Human approval is out of scope for the adapter. The agent or its host decides whether to ask a person, as the [mutation rules](integration-concept.md#mutation-safety-and-reconciliation) already state. The adapter supplies the facts that decision needs and protects the change itself.

```mermaid
sequenceDiagram
    participant C as Consumer (agent, MCP, CLI)
    participant A as Adapter
    participant K as KSC
    opt Consumer wants to know the effect first
        C->>A: POST …/preview (target, change)
        A->>K: Read current state and revision
        A-->>C: Current, proposed, blast radius, risks, revision
    end
    C->>A: POST … (change, optional If-Match)
    A->>A: Check operator switches, scope, input
    A->>K: Recheck revision, then dispatch
    A->>K: Reread where the guarantee allows
    A-->>C: Outcome, guarantee reached, per-target results
```

### Preview

Preview is optional and side-effect free. It returns the resolved targets, current values of the touched fields, the proposed values, the blast radius with counts where KSC can count cheaply, risks (for example "the policy is inherited by 3 subgroups" or "2 targets are already in Unassigned and will be deleted"), unknowns and the current revision. The adapter stores nothing between preview and execution.

### Precondition

Every changeable object returns an `ETag` header and an `etag` field. The consumer may send it back in `If-Match` (RFC 9110). Execution aborts with `412 Precondition Failed` before any KSC call if the object changed. Bulk writes carry a per-target `etag` in the body. The operator can make the check mandatory per impact class, and a missing header then returns `428 Precondition Required`.

- `native_revision`: use a native revision where one exists. Policies carry `KLEXTAUD_OBJ_REVISION` (via `ExtAud.GetRevision`), and task revisions are available through `GroupTaskControlApi.GetTaskByRevision`.
- `fingerprint`: where KSC has no revision, the adapter returns a hash of the fields the change touches as the etag and rechecks it immediately before dispatch. The residual race window is disclosed as `race: possible`.
- `none`: only for operations whose outcome does not depend on prior state, such as a Wake-on-LAN send.

Without `If-Match` the change applies to the current state, as KSC itself would. The descriptor and preview still disclose the risk.

### Operator switches

The operator who runs the adapter enables operation groups in configuration, for example `read` only, everything except `destructive`, or a list of operation IDs. Disabled operations return `403` before any KSC call. This is a capability switch, not an approval step. The default for a new installation is read only.

### Execute and reconcile

Execution checks the switches, scope, input and precondition, then dispatches. When a response is lost after dispatch, the outcome is `unknown` and the response tells the caller how to reconcile, usually by reading the resource or the task run. The adapter never resubmits a write on its own. It does not offer `Idempotency-Key` replay, because that needs a persistent result store, and rejects the header with `400` so no caller believes it is protected.

## 5. Write outcomes

One envelope for every change, alongside the existing problem responses for rejection before execution.

```json
{
  "operation": "devices.move",
  "outcome": "partially_succeeded",
  "guarantee": "persisted",
  "targets": [
    {"ref": "dev_…", "outcome": "succeeded"},
    {"ref": "dev_…", "outcome": "unknown", "recovery": "reconcile"}
  ],
  "counts": {"succeeded": 1, "failed": 0, "unknown": 1},
  "warnings": [],
  "result_ref": null,
  "request_id": "…"
}
```

- `outcome` uses the agreed values: `succeeded`, `accepted`, `in_progress`, `partially_succeeded`, `failed`, `confirmed_cancelled`, `unknown`. Rejection before dispatch stays a `4xx` problem with no envelope.
- `guarantee` reports what was demonstrated, not what was intended. `accepted` means KSC returned success. `persisted` means a read after the write saw the new state. `verified` means the full touched state, including untouched siblings, matched the plan. `applied` means endpoint application was confirmed, for example through task run statuses. Only task runs and selected device operations can reach `applied`.
- `targets` appears for bulk operations. Native bulk calls that return `void` or only failed IDs (`MoveHostsToGroup`, `RemoveHosts`, `UpdateHostsMultiple`) are either split into bounded per-target calls or reported per target as `unknown` with a reconciliation hint.
- HTTP status: `200` for a final outcome including partial, `202` for `accepted` or `in_progress` with `result_ref`, `400` for an `Idempotency-Key` header, `403` for a disabled operation, `409` for a state conflict such as a non-empty group, `412` for a stale `If-Match`, `428` for a missing mandatory `If-Match`.

## 6. Long-running work

The concept forbids a job queue or persistent execution store in the adapter. Native work falls into three shapes.

| Shape | Native examples | Contract |
| --- | --- | --- |
| Bounded | `UpdateGroup`, `AddTag`, `SetTaskStartEvent` | Final outcome in the response |
| KSC task | `Tasks.RunTask`, tasks created by `AddTask` | Return `tsk_` and, where KSC can identify it, a run reference. Status is read through `GET /v1/tasks/{ref}/runs/…` and per-device statuses through the host status iterator. Cancellation is `POST …/cancel` and reports a confirmed result only after observation |
| Async action | `ReportManager.ExecuteReportAsync`, `PackagesApi.RecordNewPackageAsync`, `CreateExecutablePkgAsync`, `HostGroup.FindHostsAsync`, `VapmControlApi.DownloadPatchAsync`, `SsContents.Ss_ApplyAsync` | Native action state is bound to the originating connection and is consumed by the final poll. The adapter polls within the HTTP invocation up to its deadline. The caller may set the wait with `Prefer: wait=<seconds>`, capped by the descriptor maximum and an operator ceiling that defaults to 120 seconds. If the deadline passes, it attempts the native cancel, reports `unknown` or `confirmed_cancelled`, and states how to reconcile by reading the resulting resource |

Work that routinely outlasts the ceiling goes through KSC's own task mechanism where KSC has a matching task type, and returns `202 Accepted` with `Location` and `Retry-After`. KSC is the job store, so status survives adapter restarts and works across instances. Resources with their own status, such as packages being recorded, may return `202` with `Location` of the resource only after a live check shows the work continues once the adapter stops polling. The adapter keeps no table of running actions. See [D3](contract-decisions.md#d3-long-running-work).

## 7. Settings and policy edits

Policies, policy profiles, task settings, package settings and server settings share the settings storage model (`SsContents`, `SrvSsRevision`, `HostGroup.SS_*`, `PackagesApi.SS_*`). The adapter exposes typed edits over a path, never a whole container.

```json
{
  "edits": [
    {"path": "/KLWFAPolicy/EnableAntivirus", "op": "set", "value": true, "lock": "locked"},
    {"path": "/KLWFAPolicy/Exclusions", "op": "append", "value": {"…": "…"}},
    {"path": "/KLWFAPolicy/ScanSchedule", "op": "inherit"}
  ]
}
```

- Operations: `set`, `remove`, `append` (concatenated arrays only), `inherit`, `lock`, `unlock`. Omitted paths stay unchanged. Unknown enumeration values and mask bits are rejected on write.
- The adapter reads the full section, applies the edits, preserves unknown siblings, `KLPRSS_ValConcatArray` metadata, lock metadata and untouched protected blobs, writes once through `Ss_Update`, then `Ss_Apply`, rereads and compares. If preservation cannot be proved, the edit is refused before dispatch.
- New secrets in edits are protected through `DataProtectionApi` before dispatch and never echoed in previews, outcomes or logs. Previews show `"value": "<protected>"`.
- The configured value and the effective value are separate reads (`GetPolicyContents` and `PolicyProfiles.GetEffectivePolicyContents`). A successful edit reports `persisted` or `verified` for configured state only.
- Product setting paths are discoverable per product and version through the catalog, under the [progressive disclosure](integration-concept.md#required-progressive-disclosure) rule. An unknown path is read-only until its type is established.
- Policy revisions give rollback: `POST /v1/policies/{ref}/revert` with a target revision maps to `RevertPolicyToRevision` and is itself a previewed change.

## 8. Domain catalog

Phases are ordered by administrator value and by how far each phase reuses earlier mechanics. Each phase reaches exposure only after its gate in section 10. Counts come from the [coverage map](native-coverage.md).

| Phase | Domain | Resources and key operations | Native methods |
| --- | --- | --- | --- |
| W0 | Mechanics | Descriptor registry, preview, revision checks, outcome envelope, settings edit engine, async action runner, operator switches | 25 |
| W1 | Groups and devices | Group tree navigation, create, rename, move, delete. Device move, delete from Unassigned, update attributes, tags, custom params. Move rules, scan ranges, subnets, AD OUs, inventory and hardware reads | 126 |
| W2 | Tasks | Search, read, create, update, delete. Run, suspend, resume, cancel. Runs, per-device statuses, history. Export, import, revisions | 45 |
| W3 | Policies | Policies per group, effective policy, create, copy, move, delete, activate, roaming, outbreak. Profiles and priorities. Settings edits, revisions and revert, export and import | 49 |
| W4 | Events, incidents and reports | Event search with checkpoints, event deletion, notification settings, SIEM export settings. Incidents. Report types, reports CRUD, report execution, stored queries, statistics | 67 |
| W5 | Delivery | Installation packages, standalone packages, distributives. Updates, update agents, traffic rules. Vulnerabilities, patch approval, EULAs. License keys and usage. Wake-on-LAN | 161 |
| W6 | Access and topology | Internal users, security groups, roles, ACLs, effective rights, 2FA settings. Secondary servers, virtual servers, group sync | 92 |
| W7 | Server and specialist | Server certificates, web server, KSN, database info, migration export and import, OAuth clients, SSO. Application categories, Adaptive Security. Mobile devices, MDM certificates | 208 |

W6 changes who can act, so its operations are `destructive` or `update` with `blast_radius: server` and stay disabled by default. W7 includes server-wide settings with `blast_radius: server`. Mobile management (`UserDevicesApi`) is a large surface that most standalone labs cannot exercise. It sits last until a lab can verify it.

## 9. Decisions

All decisions are resolved. The [decision record](contract-decisions.md) gives sources and reasoning.

| # | Topic | Decision |
| --- | --- | --- |
| D1 | Approval | Left to the consumer. The adapter supplies facts and switches |
| D2 | Concurrency | `ETag` and optional `If-Match`, `412` on mismatch, operator can require it (`428`) |
| D3 | Long work | Wait inside the request up to a capped deadline. Beyond that only KSC tasks or self-tracking resources, with `202` and `Location`. No in-process action table |
| D4 | Replay | No `Idempotency-Key`. The header is rejected |
| D5 | Identity | One least-privilege KSC account per instance plus an adapter audit record per write |
| D6 | Settings | Generic JSON Pointer paths, type-checked against stored values. Merge Patch for flat objects |
| D7 | Routes | Subpath actions and `/preview` |
| D8 | Exclusions | Kept. `NagRdu` deferred, not excluded |
| D9 | Phases | W0 to W7 unchanged |

## 10. Exposure gate per operation

An operation is exposed only when all of these hold for the build in the lab:

- A complete descriptor with `observed` evidence for replay, precondition and guarantee.
- Unit tests for preview, `If-Match` mismatch, missing mandatory precondition, `Idempotency-Key` rejection, a `Prefer: wait` above the ceiling, deadline cancel, lost reply after dispatch and a disabled operation.
- A live lab check that records the native calls, the observed result, the reread and the cleanup, following the [validation strategy](validation-strategy.md).
- For bulk and destructive operations, a live check of per-target outcomes and of the state-dependent split, for example `RemoveHosts` on managed and unassigned devices.
- An OpenAPI entry generated from the descriptor and a consumer contract test that compares Go and HTTP results.
