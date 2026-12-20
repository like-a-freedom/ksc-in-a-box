# IAM, personal access tokens and KSC sessions

18 December 2026 · Design evidence and open questions for KSC 17 Linux

## What introspection answers

A personal access token (PAT) describes a credential. IAM can issue or validate credentials. A deployment can use both. [RFC 7662](https://www.rfc-editor.org/rfc/rfc7662.html#section-2.2) defines an active flag and optional metadata. Even an active token may lack sufficient evidence for a particular operation. Introspection alone establishes neither a KSC session nor a permission mapping.

[Kaspersky's earlier Web Console port reference](https://support.kaspersky.com/ksc/14/en-us/199308.htm) identifies an IAM introspection endpoint. The exact KSC 17 Linux deployment URL, authorized introspection clients, accepted token families and returned claims still need verification. Do not copy a port or path from another release.

The [standalone lab](../standalone-validation.md) rejected direct Bearer authentication on build `17.0.0.3992`. Bundled IAM discovery omitted the introspection endpoint. Its availability to trusted clients remains open.

## Testing restricted access

The decisive PAT check is end-to-end. Can a restricted user issue a suitable PAT in the relevant product, configure it through a secret provider, access the intended KSC route and observe only authorized resources? Compare an allowed and denied group, a scope-restricted PAT for the same user, a second tenant, expiry, revocation and server audit identity. Repeat independently for standalone and embedded KSC. Confirm that a PAT with narrower rights than its owner cannot acquire the owner's full authority. Login success alone is insufficient.

## Three independent decisions

1. **Who called the host?** For HTTP MCP, validate the credential intended for this MCP resource under [MCP authorization](https://modelcontextprotocol.io/specification/2026-07-28/basic/authorization). A local CLI using its own KSC account needs no inbound OAuth token.
2. **May that caller perform this operation?** The host maps verified identity, tenant and grants to the normalized intent. The library enforces the decision on every call. Do not infer a KSC virtual server from a tenant name. A PAT accepted by another API may have route-specific grants without any corresponding KSC rights.
3. **Who acts in KSC?** Use a separately configured KSC principal or a verified user delegation mechanism. [StartSession](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00622_a82b059280c14360dfb6cce382fbe791a.html) accepts authentication material. [CreateToken](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00622_ab638e4e9f30f862e5c6e31a3dddfe173.html) produces a short-lived, single-use credential for an existing security context. It cannot bootstrap an arbitrary IAM user. The [OAuth2 management API](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00598.html) and [product backend token issuance](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00608_a185db016f915cb41eee8e44fee1fbf87.html) do not establish that a PAT or generic IAM bearer token works for Administration Server login.

The [KSC 17 protocol](https://support.kaspersky.com/help/KSC/17/KSCAPI/index.html) lists WebToken separately from KSC-Token. The [older KSC 15 reference](https://support.kaspersky.com/help/KSC/15/KSCAPI/index.html) describes a Kaspersky UIS token for KSCWT. Verify the supported issuer, scheme, audience and Linux availability on version 17 before considering WebToken for IAM delegation. Do not equate similarly named tokens across products.

## Proposed host behavior

| Deployment | Inbound evidence | Outbound KSC identity |
| --- | --- | --- |
| Direct CLI | Local operator supplies KSC credentials | Operator |
| Remote MCP with service access | Host verifies caller and checks each operation | Least-privilege service account. Record both identities. |
| Delegated access | Verified caller plus a supported downstream credential bound to that user and target | Verified KSC user. Disable this path until demonstrated. |

Choose the outbound identity before dispatch. Never try a service account after delegated access fails. Never forward a token issued for MCP to KSC. Keep IAM URLs, token parsing, introspection credentials and token acquisition in the trusted host. The adapter receives an authorization callback and its separate KSC credential provider. Keep a user-configured downstream PAT as a candidate credential provider. Bind it to a verified route and principal. Do not expose a generic bearer pass-through. A shared service must not reuse one operator PAT as the identity of every caller.

For shared services require an authorizer at construction. An absent policy must deny reads too. Bind the client to a verified initiator and target. Recheck access for discovery, continuation, cached reads and changes even while a KSC session remains valid. Start without a token cache. Validate token activity and intended recipient, trusted issuer, validity and required grants using the configured issuer contract. Deny when required facts cannot be established. Distinguish inactive tokens from introspection outages. Neither permits dispatch. Never log tokens, introspection bodies or secrets.

## Verification before enabling a profile

- Identify which IAM deployment owns each token and obtain the supported introspection client authentication method. Test separately with a PAT and a user access token intended for the host. Record only claim names and sanitized authorization outcomes.
- Compare two users with disjoint permissions under one service account. Switch tenant, present a foreign reference, revoke one token during an active KSC session and simulate IAM unavailability. Require zero unauthorized target calls, including reads with cached state.
- For delegation require a documented downstream credential flow. Compare effective KSC identity, visible groups and audit attribution with each user's direct login. Test expiry, wrong audience and denied delegation. Disable delegation if any mapping is ambiguous.
