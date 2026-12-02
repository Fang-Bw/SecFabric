# Bounded readonly operation composition

R20 adds optional `operation.compose` to SFP v1 for configuration reads whose
vendor objects live in separate HTTP collections. Datasets still select one
operation; capabilities and datasets can share the same joined result. This
extension requires an engine implementing R20. Existing HTTP operations are
unchanged.

```yaml
operations:
  - id: inventory.read
    kind: readonly
    risk: L0
    input: {type: object, additionalProperties: false}
    compose:
      steps:
        - id: servers
          operation: server.list
          input: {}
        - id: pools
          operation: pool.list
          input: {}
      items: >-
        steps.servers.items.map(s, {
          'id': s.id,
          'pools': steps.pools.items.filter(p, p.serverId == s.id)
        })
```

`compose` replaces `request`, `response`, `pagination`, and operation-level
`auth`; combining them is invalid. The existing `output` field remains a JSON
Schema and is not a result template. `compose.items` must return a list. The
executor returns that list in `Result.items` and `Result.data.items`, HTTP status
200, and the number of joined rows in `Result.total` before final truncation.

A composition has 1–16 ordered steps with unique nonempty IDs. Each step uses the
existing `id`, `operation`, `input`, and optional `skipIf` format. Every target
must be a visible, non-composed, readonly L0 operation. Nesting, direct or
indirect recursion, mutation targets, hidden targets, and mixed HTTP/composition
configuration are rejected both by package validation and at runtime.

Step inputs, predicates and the final list use the binding CEL stage: `cap` is
the validated composition input; `config`, `steps` and `now` have their existing
binding meanings. `steps.<id>` exposes the child result fields `data`, `items`,
`total`, `status`, `latencyMs`, `pages`, `truncated`, `redacted`, and `insecureTLS`.
Skipped steps have no result. Secret and authentication namespaces are not
available. Standard expression cost limits apply.

Every child invocation uses the original executor, including egress checks,
sessions, authentication retries, rate limits, response byte limits and
redaction. Composition never creates HTTP requests itself. Errors and context
cancellation stop the chain; partial rows are not returned as a successful
join. Child HTTP 401/403 remain access failures; child HTTP 404 remains
`SF_UPSTREAM_NOT_FOUND` and retains the data-query `unsupported` classification.

Each child must produce a complete collection of at most 5,000 items. A child
marked truncated, or exceeding that budget, fails with `SF_UPSTREAM_PROTOCOL`:
a partial side of a join cannot establish that an unmatched object is absent.
Child pagination uses its declared bounded pagination; response bodies remain
subject to the connector byte limit. `pages` sums executed child pages.

The final result is limited to 5,000 joined items, or the caller's smaller
positive row limit; final truncation sets `truncated`. That caller limit is not
pushed into child collections. Redaction and insecure-TLS flags propagate from
every child. Sensitive child results are redacted before any subsequent step
or the final list can inspect them.

The extension is deliberately limited to readonly collection joins needed by
R20. It introduces no script runtime, custom network transport, loops over
outbound requests, or mutation composition.
