# Device search over HTTP

19 December 2026 · [OpenAPI](openapi.yaml) · [Go equivalent](public-api.md)

## Start with a scope

Start the [local service](operations.md#zero-config-policy). Run the following in a second shell from the same directory with curl and jq. This example searches the unassigned root. Change `unassigned` to `managed` to search the other root. The temporary file contains a readable inventory reference and is removed on exit.

```sh
(
  set -eu
  set +x
  umask 077
  request_file=$(mktemp)
  trap 'rm -f "$request_file"' EXIT

  adapter_http() {
    printf 'Authorization: Bearer %s\n' "$(cat ./adapter/operator.token)" |
      curl --noproxy '*' --fail-with-body --silent --show-error \
        --cacert ./adapter/tls.crt --header @- "$@"
  }

  adapter_http https://127.0.0.1:8443/v1/groups/roots |
    jq -e '.items[] | select(.role == "unassigned") |
      {group: .ref, fields: ["display_name"], limit: 1}' > "$request_file"

  adapter_http --header 'Content-Type: application/json' \
    --data-binary "@$request_file" https://127.0.0.1:8443/v1/devices/search
)
```

`GET /v1/groups/roots` returns the managed and unassigned entry points in that order. Select by role. Localized names and numeric group IDs can differ. The operator must be authorized for both roots. A saved group reference can be used as the first request after a restart with the same configuration.

`POST /v1/devices/search` takes one JSON object. The group is required. Omitting `fields` selects `display_name`, `fqdn`, `status` and `last_seen`. Send a nonempty subset for a smaller response. Status contains `state` (ok, critical, warning or unknown). Only unknown states include `raw_code`. Last seen is the UTC time of last visibility to KSC. Neither new field accepts a filter or sort. KSC may supply a single label as the FQDN. Omit `limit` for the configured default. Requests with unknown fields, duplicates, explicit nulls, query parameters or pagination fail validation. Order is unspecified unless you supply `"sort":[{"field":"display_name","order":"asc"}]`. KSC orders before the result limit. Only one key is supported with asc or desc. Tie order is unspecified.

Use one optional predicate. KSC applies its native equality comparison together with direct group membership before the row limit. Case comparison follows KSC. The field used in the predicate need not be returned.

```json
{"group":"<root reference>","fields":["fqdn"],"filter":{"field":"display_name","op":"eq","value":"workstation-1"}}
```

The value must contain 1–256 Unicode code points. The adapter rejects C0 and C1 controls, DEL and the [KSC wildcard characters](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00002.html) `?`, `*`, `[` and `]` before dispatch. Send quotes as ordinary JSON string content. The adapter handles KSC quoting. Unsupported predicates return 422.

Each returned device includes `origin: standalone` and either `ref` or `unresolved: identity_unresolved`. An empty projected string is a value. If the property was missing or explicitly null, the row carries an issue with reason `unknown` or `null`. References contain readable identifiers. Keep them out of logs.

## Lookup by reference

Send the returned reference in `GET /v1/devices/{ref}` without a query or body. Redact the path in proxy logs. The response is a single device with the default projection. The adapter verifies the current host key, agent instance, server and group access. An inaccessible or replaced device returns 404. The lookup never enumerates the group.

## Child navigation

Search covers direct members only, with no descendants or other servers. An empty root does not imply an empty inventory. The [KSC 17 experiment](standalone-validation.md#child-group-identity) could not establish a durable child identifier. The first profile omits child navigation.

## Field discovery

Use `GET /v1/devices/fields?name=display_name&use=select&include=constraints` with the operator token. Name and use combine with AND. The response describes adapter capabilities without contacting KSC. Search still checks the group and current authority.

```json
{"items":[{"id":"display_name","type":"string","operators":["eq"],"constraints":{"minLength":1,"maxLength":256,"pattern":"^[^?*\\[\\]\\x00-\\x1f\\x7f-\\x9f]+$"},"sortable":true}],"returned":1,"coverage":"complete","has_more":false}
```

Omit all parameters for the enabled catalog. Name is exact and case-sensitive (1–64 Unicode code points). Unknown names and valid uses with no matches return a complete empty list. Supported uses are `select`, `filter` and `sort`. Only `display_name` supports `eq`. Only display_name supports sorting. Request `include=constraints` with an exact name to include literal restrictions. Empty or repeated values, other parameters and invalid uses return 422. Additional filters, sort keys and other projections require [separate checks](quality-and-release.md#review-regression-checks). The adapter never emulates unsupported filters with an inventory scan.

## Work and result bounds

The default is the smaller of 50 and `max_rows`. Explicit HTTP limits are integers from 1 through 100 within that configured ceiling. A row cap limits collection size. KSC execution time also depends on the server and inventory.

1. Authenticate and authorize the requested scope, predicate and projection. Verify the reference and resolve the current root ID. Recheck the resolved scope before FindHosts.
2. Request at most `limit + 1` direct members in the primary server context. Advance by the actual chunk count. A short chunk alone does not establish exhaustion.
3. Validate group and server ownership on all observed rows including the extra one. Discard the whole page on contradiction. Release each known accessor under a finite cleanup deadline.
4. Return at most `limit` rows. `returned` equals the item count. Each search starts a fresh traversal. No total, continuation or offset is available.

| Evidence | coverage | has_more |
| --- | --- | --- |
| The bounded result was exhausted with all matches delivered | complete | false |
| An additional authorized match was observed | truncated | true |
| Traversal stopped making progress before exhaustion could be established | unknown | omitted |
| A later read failed after usable rows arrived | partial | omitted |

Coverage applies only to rows KSC makes visible to the configured account. An empty `complete` page cannot establish that the group contains no devices. A [restricted reader](standalone-validation.md#changes-in-visibility-during-a-session) could still see both roots while KSC filtered out every device in one of them.

Inspect `coverage` even on HTTP 200. Partial pages include a structured `error`. Independent `warnings` report unconfirmed cleanup. A failed operation with no usable data returns a problem. The [lab record](standalone-validation.md#adapter-verification) shows how the limit affected two observed devices.

## Failure examples

A request with an explicit zero limit receives HTTP 422 and `application/problem+json`. The request ID also appears in the `X-Request-ID` header.

```json
{
  "type": "urn:ksc-api-adapter:problem:invalid_request",
  "title": "Limit must be positive",
  "status": 422,
  "code": "invalid_request",
  "path": "limit",
  "request_id": "req_example"
}
```

| HTTP | Meaning |
| --- | --- |
| 401 / 403 | Missing or invalid operator token / operation denied |
| 404 | Unknown route, invalid tag, missing or inaccessible resource |
| 405 | Wrong method, with `Allow` |
| 413 / 415 | Body over 1 MiB / unsupported media type or content coding |
| 422 | Invalid query, reference syntax, JSON, projection or limit |
| 429 | Native response-byte or RPC budget exceeded |
| 500 | Internal failure |
| 502 | KSC protocol, TLS or configured authentication failure |
| 503 | Upstream unavailable, service saturated, draining or request cancelled |
| 504 | Ordinary deadline exceeded, including time queued |

The [REST error contract](rest-conventions.md#failures-and-diagnostics) applies to all routes. A configured login failure never challenges the HTTP caller for KSC credentials. No general retry or fallback identity is used.
