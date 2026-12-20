# Query design evidence for KSC 17

## Filter representation

[Google AIP-160](https://google.aip.dev/160) favors a text grammar so clients can adopt new expressions without schema changes. [Weaviate](https://docs.weaviate.io/weaviate/search/filters) demonstrates structured operands and Boolean composition. Neither establishes a universal winner.

Practitioners in the [JSON:API discussion](https://discuss.jsonapi.org/t/share-propose-a-filtering-strategy/257?page=2) report choosing different formats for form logic and GET searches. [PostgREST discussion 4437](https://github.com/PostgREST/postgrest/discussions/4437) illustrates ambiguity around quoting decimals. A [relationship filtering discussion](https://discuss.jsonapi.org/t/filtering-querying-deep-relationships-a-proposal-for-a-syntax/1746) illustrates why selecting parent rows and filtering expanded children need distinct semantics. These are examples of design tradeoffs, not comparative benchmarks.

**Inference.** Keep one structured predicate model with field names resolved through the catalog. It costs more tokens than concise text but supports validation before KSC and avoids a second grammar. Keep simple predicates flat. [Native KSC filter syntax](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00002.html) treats `?`, `*`, `[ ]` and `[^]` as wildcards in quoted `=` values and documents escaping only for double quotes (`""`), with no documented escape syntax for wildcards; reject literal equality containing those metacharacters unless escaping is verified live. Avoid arbitrary relationship traversal. Compare invalid-query rates and input tokens in representative searches before adding another syntax.

## Load and pagination

[Kaspersky](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00001.html) recommends selective predicates, narrow projections and limited sorting. [OWASP API4](https://owasp.org/API-Security/editions/2023/en/0xa4-unrestricted-resource-consumption/) and [GitHub's production limits](https://docs.github.com/en/graphql/overview/rate-limits-and-query-limits-for-the-graphql-api) support bounding work at multiple levels. A [circuit breaker](https://learn.microsoft.com/en-us/azure/architecture/patterns/circuit-breaker) responds to repeated dependency failures. It cannot block the first expensive request based on query shape.

[Stripe](https://docs.stripe.com/api/pagination) exposes a Boolean has_more. [Google AIP-158](https://google.aip.dev/158) uses a continuation token and explicitly allows short intermediate pages. [GetItemsChunk](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00537_aa2ef644758dc72bf23dc3490fc78cea4.html) returns an actual count that can fall short. [FindHosts](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00560_a04beb606f905303019a2ec3222d77698.html) supplies the collection count. Distinguish evidence of remaining rows from an ability to resume. Because KSC's filter grammar lacks `<=`, `>=` and tuple comparisons, keyset continuations work only on verified unique, non-null, filterable sort keys; supporting bounded re-query with offset requires explicit drift disclosure and an offset ceiling to prevent O(N^2) server work.

## Agent evaluation proposals

[Anthropic's tool design experience](https://www.anthropic.com/engineering/writing-tools-for-agents) supports measuring repeated calls and offering targeted detail. The [KSC host fields](https://support.kaspersky.com/help/KSC/17/KSCAPI/a00012.html) include last visibility and status reasons. Last visibility describes contact with KSC. It does not date an incident.

Compare the four-field device summary with the same summary plus last visibility. Hold target data, permissions and task wording constant. Test duplicate names, stale devices and a missing field. Record correct selection, unsafe guesses, follow-up calls and response size. These checks are proposed, with no live results.

| Role | What a successful agent must do |
| --- | --- |
| IT operator | Select the correct managed device and assess freshness. |
| SOC analyst | Retrieve the reason for a critical status before explaining it. |
| Forensic examiner | Obtain timestamped evidence and provenance without treating current state as history. |
| Investigator | Resolve an ambiguous host across servers or report ambiguity. |
| Auditor | Identify scope, collection time and missing sources before claiming coverage. |
| Detection author | Discover filterable fields and valid operators without loading unrelated schemas. |
