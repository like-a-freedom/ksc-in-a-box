# ksc-api-adapter glossary

This vocabulary distinguishes the interface KSC provides from the one its consumers use.

## Language

**KSC Open API**:
The native interface exposed by the Kaspersky Security Center Administration Server.

**KSC integration contract**:
The shared operations and observable guarantees that consumers can rely on when working with KSC. A single operation may involve several **KSC Open API** calls.

**Resource operation**:
One request about a KSC resource or collection with a defined outcome. Finding devices is a resource operation even when it requires several native calls.

**Workflow**:
A sequence of **resource operations** selected by a consumer to achieve a broader goal, such as finding devices and deciding which ones to remediate.

**Continuation reference**:
An explicit reference to progress through a result set. Its validity and the consistency of later results depend on the guarantees of the query.

**Operation reference**:
An explicit reference to work whose outcome a consumer can check after the initiating call returns.

**Resource identity**:
The combination of owning Administration Server, virtual server where applicable, resource type and native key that distinguishes a KSC object during its lifetime.

**Resource reference**:
An opaque, self-contained designation of a **resource identity** that consumers can pass across calls and sessions. It grants no permissions.

**Routing context**:
The information needed to reach the owning server directly or through a gateway.

**Authorization context**:
The effective KSC account and authority under which an operation runs, together with any additional access restrictions. The initiator may differ from the effective account.

**Search scope**:
The set of server contexts a query targets within the caller's **authorization context**.

**Resource capability**:
A distinct ability exposed by the **KSC integration contract**, such as searching devices or changing a policy.

**Product extension**:
A set of typed attributes and rules specific to a managed product or subsystem that supplements shared KSC concepts.

**Uninterpreted data**:
Native fields or values whose meaning the integration cannot yet establish for the managed product.

**Configured value**:
The value recorded for a setting at a particular policy or settings scope.

**Effective value**:
The value that applies to a particular target after applicable policy and inheritance rules are taken into account.

**Field catalog**:
The description of field meanings, types, supported operations, applicability and sensitivity across resources and product extensions.

**Operation outcome**:
What is known about fulfillment of a **resource operation**, measured against the result it promised.

**Reconciliation**:
Establishing the effect of an earlier **resource operation** using independent evidence when its outcome is uncertain.

**KSC task**:
An administrative task managed by KSC that can run multiple times.

**Task run**:
One execution of a **KSC task**. A task identifier alone does not distinguish its runs.

**Event checkpoint**:
A consumer-retained position for a later incremental event read from the same source, scope and filter. A **continuation reference** advances within an existing query.
