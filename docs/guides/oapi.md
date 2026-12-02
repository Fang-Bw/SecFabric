# Integrate with the OAPI

Use `/oapi/v1` for external systems. Except for the public OpenAPI document, these
routes accept **API Tokens only**; a valid console session cookie alone receives
401. Requests use the same scoped query, change, guardrail, approval and audit
services as the console. `/api/v1` is the console API and is not the stable
integration contract.

## Create and restrict a token

Sign in to the console, finish any required password change, open **Profile**,
and create an API Token. Choose only the needed permissions, set an expiry, and
optionally restrict its device selector. Copy the secret when shown; it is not
available from subsequent list responses. Store it in your integration's secret
manager. A token can never grant more access than its owner currently has.

The equivalent console endpoint is `POST /api/v1/auth/tokens`, authenticated by
your console session. Its body can be:

```json
{
  "name": "demo-integration",
  "scopes": ["device:read", "query:execute", "change:create", "change:read", "change:rollback"],
  "selector": {"labels": {"site": ["demo-1"]}}
}
```

The response contains `token` metadata and a one-time `secret`. Token/role scope
selectors use arrays of allowed label values. Query/change request selectors use
one string per label, for example `{"labels":{"site":"demo-1"}}`; these shapes
are intentionally distinct. Requested device selection is constrained by the
owner's scope and the token's restriction.

Set `SF_URL` to the server origin and load `SF_TOKEN` from your secret manager
before the following commands. Do not save the token into source control or
shared shell history. Local demo URLs use HTTP; production should use HTTPS.

```sh
curl --fail-with-body "$SF_URL/oapi/v1/devices?page=1&pageSize=20" \
  -H "Authorization: Bearer $SF_TOKEN"

curl --fail-with-body "$SF_URL/oapi/v1/query/capability" \
  -H "Authorization: Bearer $SF_TOKEN" -H 'Content-Type: application/json' \
  --data '{"capability":"blocklist.read","selector":{"labels":{"site":"demo-1"}}}'
```

Inspect `summary`, `partial`, `truncated` and each entry in `results`. A 200 query
can contain failed or timed-out devices alongside successful data. Device TLS
exceptions and redaction are explicit result flags. OAPI device listings omit
device configuration and credential values.

## Create a change and recover

This request selects the first demo firewall by label and creates a reversible
one-hour block. Keep one idempotency key for all retries of the same intent:

```sh
curl --fail-with-body "$SF_URL/oapi/v1/changes" \
  -H "Authorization: Bearer $SF_TOKEN" -H 'Content-Type: application/json' \
  -H 'Idempotency-Key: demo-block-192-0-2-150-v1' \
  --data '{"capability":"network.block_ip","selector":{"labels":{"site":"demo-1"}},"input":{"ip":"192.0.2.150"},"reason":"Integration walkthrough","ttl":"1h"}'
```

`Idempotency-Key` takes precedence over the body's `idempotencyKey`. For the same
requesting user/Token, an existing active or succeeded change with that key in the
last 24 hours is returned with `idempotent:true`. The key lookup does not compare
request bodies: never reuse a key for a different intent. Failed, rejected or
rolled-back changes are not deduplicated this way; inspect the saved change
before retrying a mutation after an uncertain result. Add `"dryRun":true` to
preview guardrails and the plan before submitting a new actual change. Read the
returned `status` and `risk`; never assume every mutation executes immediately.

Store the returned `id` as `SF_CHANGE_ID`, then inspect and roll back:

```sh
curl --fail-with-body "$SF_URL/oapi/v1/changes/$SF_CHANGE_ID" \
  -H "Authorization: Bearer $SF_TOKEN"

curl --fail-with-body "$SF_URL/oapi/v1/changes/$SF_CHANGE_ID/rollback" \
  -H "Authorization: Bearer $SF_TOKEN" -H 'Content-Type: application/json' \
  --data '{"reason":"Restore the walkthrough baseline"}'
```

L1 may execute automatically after guards pass. L2 waits for an eligible
approver. Approval and rejection bodies contain `comment`; rollback contains
`reason`. An ITSM callback may use a separate approver's token with
`change:approve`, but must preserve separation of duties and full target scope.
The requester cannot approve their own change by default. Check per-device
outcomes and `drift`; rollback is a compensating operation and may fail.

## Routes and contract

All paths in this table are relative to `/oapi/v1`:

| Method and path | Permission | Purpose |
| --- | --- | --- |
| `GET /capabilities` | `query:execute` | Dictionary and available devices |
| `GET /catalog` | `package:read` | Embedded package catalog list |
| `GET /catalog/{id}` | `package:read` | Embedded package catalog detail |
| `GET /data/kinds` | `data:search` | Data kind dictionary and field metadata |
| `POST /data/search` | `data:search` | Synchronous federated data search |
| `GET /devices` | `device:read` | Scoped devices |
| `POST /query/capability` | `query:execute` | Capability fan-out query |
| `POST /devices/{id}/operations/{op}/invoke` | `query:execute` | Read-only operation invocation |
| `POST /changes` | `change:create` | Preview or request a governed change |
| `GET /changes` | `change:read` | Scoped change list |
| `GET /changes/{id}` | `change:read` | Plan, targets and history |
| `POST /changes/{id}/approve` | `change:approve` | Approval with eligibility checks |
| `POST /changes/{id}/reject` | `change:approve` | Rejection |
| `POST /changes/{id}/rollback` | `change:rollback` | Compensating rollback |
| `POST /dispatches` | `dispatch:execute`, `change:create` | Governed ticket dispatch; enrichment also needs `query:execute` |
| `GET /audit` | `audit:read` | Audit events |
| `GET /openapi.json` | Public | OpenAPI 3.1 document |

Lists accept `page` and `pageSize` and return `{items,total}`. Timestamps use
RFC 3339 in UTC; absent timestamps may be `null`. JSON request and response
schemas, filters and examples are in the generated document:

```sh
curl --fail-with-body "$SF_URL/oapi/v1/openapi.json" -o openapi.json
```

The console's **API documentation** page renders these endpoints and copies curl
examples. Capability input/output schemas are injected from the current registry,
so refresh the document when packages change. Breaking contract changes require
a new major route prefix; additions to v1 may introduce new fields/capabilities.

### Capability input validation

The standard request schema validates the HTTP envelope, selects a capability
with `oneOf`, and checks that `input` is a JSON object. Capability fields are
validated by the server **after normalization**. Each branch's
`x-sf-input-normalization` extension (`version: 1`) links its complete input
schema through `schema.$ref`; the console expands that reference for inspection.
Output schemas remain part of the standard response schema.

For queries, an omitted input starts as `{}`. The runtime copies the object,
applies property and array-item defaults through local references and `allOf`,
then validates the capability schema. It does not guess defaults inside
`oneOf`, `anyOf`, or conditional branches. For changes, the shared change service
also supplies the envelope's reason and resolved TTL before capability validation.
Guardrails, selectors and approval eligibility are checked separately.

A generic OpenAPI validator does **not** fully validate raw capability fields.
For example, a default may change object property counts or activate
`dependentRequired`; removing a schema's `required` entries would give incorrect
results. Clients may leave semantic validation to the server, or implement the
declared normalization rules before validating against the referenced capability
schema. Never treat successful local envelope validation as authorization to
execute a change. This extension preserves the existing SFP/runtime semantics;
it does not narrow which package schemas are supported.

Errors share one envelope:

```json
{"code":"SF_FORBIDDEN","message":"Permission denied","details":{},"requestId":"example-request"}
```

Use `code` for program decisions and retain `requestId` for diagnostics. The
[error-code table](../api/error-codes.md) contains the full mapping. Treat 401 as
an authentication problem and 403 as permission or scope denial. Respect 429
`Retry-After` seconds. The default global-per-token OAPI limit is 600/minute
across protected routes **within one server process**; deployments may change
`Security.OAPIRatePerMinute`. Cluster-wide quotas require a gateway policy.
Use bounded retry/backoff and keep mutation idempotency keys stable.

## Dispatch events to tickets

`POST /oapi/v1/dispatches` evaluates enabled dispatch rules for one event. The
Token requires `dispatch:execute` and `change:create`; rules with CMDB asset
enrichment also require `query:execute`. Its current device scope must include
the target ITSM and CMDB devices. Enrichment failures remain non-blocking and are
reported as `enrichmentError`; rules can still match without ownership fields.

```json
{"kind":"alert","event":{"host_ip":"192.0.2.10","alert_name":"Example alert","severity":4},"reason":"Investigate security incident","idempotencyKey":"example-event-1"}
```

Guardrail settings give dispatch its own quota: `dispatchRateLimit` defaults to
**300** and `dispatchRateWindowSeconds` to **3600** (one hour), with allowed ranges
1–10000 and 1–86400 respectively. Data search dispatch, OAPI dispatch and L2
linkage ticket creations/comments share this quota per caller and capability.
`ticket.create` and `ticket.comment` each have their own count. Manual changes
use the separate existing quota (default 30 per hour); neither consumes the
other's allowance. Historical changes created before this feature count as
manual changes. Other guardrails and approval requirements still apply.

When the dispatch quota is exhausted, the affected match and dispatch record
have `result: "failed"`, `failureCode: "SF_GUARD_RATE"` and an explanation naming
the dispatch quota. The dispatch request can still return HTTP 200 with these
per-match failures: inspect `matches`, not just the HTTP status. Failed attempts
do not create a change or consume additional quota. Existing changes leave the
sliding window when they reach its age limit. Reusing an idempotency key replays
the stored result, including failures; use a new key for an intentional new
attempt after the window clears. Rule-level deduplication and suppression remain
in effect. This quota is separate from the HTTP OAPI request limit.

Asset lookup hits and misses are cached in the process for **60 seconds**, so
ownership information may lag by up to 60 seconds. The cache separates users and
Tokens, CMDB device sets/configuration revisions, and IP/hostname inputs. Device
authorization is recalculated for every dispatch; lookup failures are reused only
within that dispatch. Rule editor previews always query the current CMDB state.

## Verify webhook deliveries

Administrators configure subscriptions under **System → Webhooks**. The durable
outbox sends selected change lifecycle events asynchronously. The receiver must
verify `X-SF-Signature`: `sha256=` followed by the lowercase hexadecimal
HMAC-SHA256 of the **exact request body bytes**, using the configured signing
secret. Do not decode/re-encode JSON before verification.

The following Python function is suitable for use after your HTTP framework has
read a size-bounded raw body. Load `signing_secret` from your receiver's secret
manager as bytes:

```python
import hashlib
import hmac
import json


def verify_webhook(raw_body: bytes, signature: str, signing_secret: bytes):
    expected = "sha256=" + hmac.new(signing_secret, raw_body, hashlib.sha256).hexdigest()
    if not hmac.compare_digest(expected, signature):
        raise ValueError("Invalid webhook signature")
    return json.loads(raw_body)
```

`X-SF-Event` identifies the event and `X-SF-Delivery` is a stable delivery ID.
Deduplicate the authenticated request by delivery ID in durable storage, perform
your own action idempotently, and acknowledge with 2xx. These headers are not
included in the body HMAC; use HTTPS, treat headers as transport metadata, and do
not use them as an independent authorization claim. No signed timestamp or
replay-expiry field is part of this signature scheme. Store sufficient deduplication
history for your delivery/recovery policy.

Each delivery has a ten-second timeout, no redirect following, and at most five
attempts with 1, 2, 4 and 8 second retry delays. A crash after sending can duplicate
a delivery; an uncertain final attempt is marked failed without a sixth send.
Monitor failed deliveries and reconcile important state through the OAPI. Signing
keys are encrypted at rest and never returned by the management API.
