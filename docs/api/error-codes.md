# Error codes

The console and OAPI share the same domain errors. HTTP failures use
`{"code":"SF_INVALID_ARGUMENT","message":"...","details":{},"requestId":"..."}`.
Keep `requestId` when reporting a failure. Messages and details are diagnostic;
branch on `code`, not message text. Never put credentials in logs or tickets.

A successful HTTP response can still contain per-device failures: inspect query
`partial`, `summary` and `results[].error`, and change `status`, `drift` and
`targets[].errorCode`. A row marked **result** is carried in such a response
(usually HTTP 200), or in a probe/package-validation/delivery result. **CLI**
codes are package validation diagnostics, not standalone HTTP error envelopes.
Executor errors raised directly by the invoke endpoint normally use 502; the
same code may instead be embedded in a multi-device result. Do not retry a
mutation blindly: retrieve its change first and reuse the idempotency key.

| Code | HTTP status / location | Meaning | Caller action |
| --- | --- | --- | --- |
| `SF_ASSET_LOOKUP_EMPTY` | dispatch result | CMDB lookup returned no matching asset. Dispatch continues without enrichment. | Check the event identity and CMDB data. |
| `SF_ASSET_LOOKUP_FAILED` | dispatch result | CMDB lookup failed. Dispatch continues without enrichment. | Check CMDB health, access and the selected lookup capability. |
| `SF_ASSET_LOOKUP_UNAVAILABLE` | dispatch result | No authorized CMDB lookup source is available. Dispatch continues without enrichment. | Review the rule CMDB selector and device scope. |
| `SF_BINDING_INVALID` | 502 / result | Capability binding violates execution rules. | Fix the package binding and run `pkg test`. |
| `SF_CAPABILITY_CONFLICT` | 409 | An imported capability ID has a different contract. | Use a new vendor capability ID or reconcile schemas. |
| `SF_CAPABILITY_NOT_FOUND` | 502 / result | Capability is not registered or is unavailable. | Refresh the capability catalog and check package status. |
| `SF_CAPABILITY_TARGET_INVALID` | CLI / validation result | A target annotation has an unsupported kind, shape or location. | Follow the explicit `x-sf-target` paths in the package specification. |
| `SF_CAPABILITY_TARGET_REQUIRED` | 400 / CLI | A mutation has no enumerable target annotation. | Annotate its input target before importing. |
| `SF_CAPABILITY_UNSUPPORTED` | 502 / result | The selected device package does not bind the requested capability. | Select supporting devices or add a tested binding. |
| `SF_CATALOG_DEFERRED` | 409 | The catalog service is registered but has no installable package. | Review the deferral reason and source references; install only after an implementation is published. |
| `SF_CHANGE_OBSERVER` | internal log | A durable change lifecycle event could not be delivered to its observer. | Check ITSM availability and allow the scheduler to replay pending events. |
| `SF_CONFLICT` | 409 | Resource state or identity uniqueness conflicts with the request. | Read the current state and resolve the conflict. |
| `SF_CREDENTIAL_SCHEMA` | 400 | Device configuration or credentials fail the package schema. | Correct the fields identified in safe details. |
| `SF_CSRF_REQUIRED` | 403 | A session-authenticated package upload lacks the CSRF header. | Send `X-SF-CSRF: 1` with the upload. |
| `SF_DEVICE_CHANGED` | result | A device revision changed after the plan was created. | Review the new configuration and submit a new plan. |
| `SF_DEVICE_CONFLICT` | 409 | Device name already exists. | Choose another name or update the existing device. |
| `SF_DEVICE_DISABLED` | 409 / result | Device is disabled. | Have an authorized operator enable it. |
| `SF_DISPATCH_RECOVERY` | internal log | A batch of pending dispatch lifecycle deliveries could not complete. | Inspect dispatch records, current initiator access and ITSM availability; recovery retries pending work. |
| `SF_EGRESS_DENIED` | 403, 502 / result | Device URL is outside the allowlist or a request/redirect leaves the original origin. | Correct the device/package URL or have an administrator adjust outbound policy. |
| `SF_EXECUTION_FAILED` | result | A mutation stage failed without a more specific code. | Inspect its safe step results and recovery state. |
| `SF_EXECUTION_INTERRUPTED` | result | An executing change was interrupted or recovered after lease expiry. | Inspect persisted state before retrying recovery. |
| `SF_EXPR_EVAL` | 502 / result | A package expression cannot be evaluated. | Correct the expression using the reported stage and offline tests. |
| `SF_EXPR_LIMIT` | 502 / result | Expression evaluation exceeds the configured cost limit. | Simplify the expression or input. |
| `SF_FORBIDDEN` | 403 | Token/user lacks the required permission. | Request the minimum required role or token scope. |
| `SF_GUARD_PROTECTED` | 400 / result | Target overlaps a protected address or domain. | Exclude the protected target; do not retry unchanged. |
| `SF_GUARD_RATE` | 400 / result | The caller/capability change quota is exhausted. | Wait for the guardrail rate window and retrieve previous changes. |
| `SF_GUARD_REASON` | 400 | Change reason is missing, too short or too long. | Supply a meaningful reason of 4 characters to 4096 bytes. |
| `SF_GUARD_RISK_CHANGED` | 400 / result | Current policy requires approval for a previously lower-risk plan. | Create a new change and obtain approval. |
| `SF_GUARD_TARGET` | 400 / result | Target is invalid, unsafe, private without authorization, or a device control address. | Correct the target; use explicit internal-target authorization where appropriate. |
| `SF_GUARD_TARGET_BROAD` | 400 / result | CIDR is broader than the configured rejection threshold. | Narrow the network range. |
| `SF_GUARD_TTL` | 400 | TTL is invalid or exceeds the maximum. | Supply a positive duration within configured limits. |
| `SF_INPUT_INVALID` | 400 / result | Capability/operation input does not match its schema. | Fetch the current schema and correct the input. |
| `SF_INTERNAL` | 500 / result | An internal operation failed; sensitive details were withheld. | Preserve requestId and consult administrator logs. |
| `SF_INVALID_ARGUMENT` | 400 | Request syntax, pagination, field type or value is invalid. | Correct the request using the published contract. |
| `SF_LEASE_LOST` | result | Execution lost its device lease. | Inspect change and device state before recovery; avoid concurrent writes. |
| `SF_LIVE_READONLY` | result | Live verification rejected a non-readonly operation. | Select a readonly operation; mutation overrides are unavailable. |
| `SF_METHOD_NOT_ALLOWED` | 405 | The path does not accept this method. | Use the documented method. |
| `SF_MUTATION_REQUIRES_CHANGE` | 409 / result | A write was attempted through a readonly entry point. | Submit through `POST /oapi/v1/changes`. |
| `SF_NOT_FOUND` | 404 | Resource or route was not found. | Check ID/path and refresh the resource list. |
| `SF_OPERATION_NOT_FOUND` | 502 / result | Package or operation cannot be resolved for execution. | Check the pinned package version and operation ID. |
| `SF_OUTPUT_SCHEMA` | 502 / result | Device output does not satisfy the capability output schema. | Inspect safe results and fix the package mapping. |
| `SF_PACKAGE_CONFLICT` | 409 | Directory installation or import found the same package name/version with different content. Existing content is preserved. | Ask the package author to publish a new version, then install it. |
| `SF_OPERATION_HIDDEN` | 400 / validation | A capability or dataset references a hidden operation. | Remove the reference; hidden interfaces cannot execute. |
| `SF_PACKAGE_CORRUPT` | 500 / result | Stored package fails integrity validation. | Restore it from a verified backup and investigate storage. |
| `SF_PACKAGE_DISABLED` | 409 / result | Pinned package version is disabled. | Enable a reviewed version or switch the device package. |
| `SF_PACKAGE_INVALID` | 400 | Imported package fails validation. | Run `pkg validate --json` and fix the reported files. |
| `SF_PACKAGE_IN_USE` | 409 | Devices still reference the package version. | Switch/remove references or disable the version. |
| `SF_PACKAGE_TEST_FAILED` | 400 | Package offline tests failed during import. | Fix the package and rerun `pkg test`. |
| `SF_PASSWORD_POLICY` | 400 | New password violates local policy. `details.rules` contains `min_length`, `max_bytes`, `username`, or `common_password`; numeric limits are `minLength` and `maxLength`. | Show all rules before input. Read authenticated `/api/v1/auth/password-policy` for the configured minimum and embedded common-password list; never echo the submitted password. |
| `SF_PASSWORD_CHANGE_REQUIRED` | 403 | Account must change its initial/reset password. | Complete the console password change before creating tokens. |
| `SF_PRECHECK_FAILED` | result | Mutation precondition failed. | Review current device state and submit a fresh plan. |
| `SF_PROBE_ASSERT` | 502 / result | Connectivity probe assertion failed or is invalid. | Check connectivity and package probe expressions. |
| `SF_PROBE_VERSION` | 502 / result | Probe product-version extraction failed. | Correct the probe version expression or device response. |
| `SF_RATE_LIMITED` | 429, 502 / result | Ingress token/login quota or device executor wait budget was exceeded. | For 429 respect `Retry-After`; for device results reduce concurrency or wait. |
| `SF_REQUEST_TOO_LARGE` | 413 | JSON body exceeds 64 KiB or upload exceeds 20 MiB. | Reduce the request/archive size. |
| `SF_ROLLBACK_UNAVAILABLE` | 502 / result | Binding has no rollback implementation. | Follow a reviewed manual recovery procedure. |
| `SF_SCOPE_DENIED` | 403 | Explicit target or device labels are outside effective data scope. | Narrow the selector or obtain an appropriate scoped role/token. |
| `SF_SECRET_INVALID` | 500 / result | Stored device credentials cannot be decrypted. | Restore the matching master key; do not overwrite credentials blindly. |
| `SF_SECRET_REF_DENIED` | 400 / result | Device credential references a forbidden environment variable. | Move it under the configured device-secret prefix. |
| `SF_SECRET_UNRESOLVED` | 409 / result | An allowed device-secret environment reference is unset. | Configure the secret in the service process and retry. |
| `SF_SELF_APPROVAL` | 403 | Requester attempted to decide their own change. | Have a different authorized user approve or reject it. |
| `SF_UNAUTHENTICATED` | 401 | Missing/invalid/expired/revoked credentials, locked account, or Cookie-only OAPI access. | Use a valid API Token for OAPI; do not infer account existence from login errors. |
| `SF_UNAVAILABLE` | 503 | Readiness cannot access the metadata database. | Check database health and service configuration. |
| `SF_UNSUPPORTED_MEDIA_TYPE` | 415 | Endpoint requires JSON or the upload requires multipart. | Use the documented Content-Type. |
| `SF_UPSTREAM_AUTH` | 502 / result | Device authentication or session setup failed. | Verify device credentials and connector authentication. |
| `SF_UPSTREAM_ERROR` | 502 / result | Device operation or transport failed. | Inspect safe device diagnostics and connectivity; query before retrying a write. |
| `SF_UPSTREAM_FORBIDDEN` | 502 / result | Device returned HTTP 401/403: permissions or module authorization. | Check the device account and licensed modules. |
| `SF_UPSTREAM_NOT_FOUND` | 502 / result | Device returned HTTP 404: unsupported route/version. | Check package compatibility; search marks the source unsupported. |
| `SF_UPSTREAM_UNAVAILABLE` | 502 / result | Device returned HTTP 5xx. | Check device service health; retry read-only requests later. |
| `SF_DATA_KIND_CONFLICT` | 409 | An imported extension has a different field contract. | Preserve the existing field contract or use a new key. |
| `SF_DATA_PUSHDOWN` | result | Dataset condition translation failed. | Fix dataset templates and run pkg test. |
| `SF_DATA_SESSION_LIMIT` | 413 | Search exceeds configured session rows or bytes. | Narrow the range or increase the configured cache budget. |
| `SF_DATA_UNCONFIGURED` | search source | Required non-secret dataset configuration is missing. | Fill the `requiredConfig` fields on the device. |
| `SF_FILTER_INVALID` | 400 | Invalid field, operator, value or search expression. | Check /data/kinds and /data/parse diagnostics. |
| `SF_FILTER_REQUIRED` | search source | Required filter or time pushdown guard was not satisfied for the dataset. | Supply one of `requiredFilters` or narrow the filter expression before querying. |
| `SF_TIME_RANGE_EXCEEDED` | search source | Requested query time window exceeds the dataset `limits.maxTimeSpan`. | Shorten `time.earliest` / `time.latest` to fit within the dataset window limit. |
| `SF_MODE_UNAVAILABLE` | 400 | Collected mode is not available in this release. | Select api mode. |
| `SF_UPSTREAM_HTTP` | 502 / result | Upstream HTTP status indicates failure. | Check the device API response/status and package expectations. |
| `SF_UPSTREAM_PROTOCOL` | 502 / result | Device response, cookies or wire format is invalid. | Correct connector/request mapping or verify firmware compatibility. |
| `SF_UPSTREAM_TIMEOUT` | 502 / result | Device call, login or query deadline expired. | Check device latency and use a bounded timeout/retry. |
| `SF_VERIFY_FAILED` | result | Post-write verification failed. | Inspect automatic compensation and drift before any retry. |
| `SF_WEBHOOK_DISABLED` | delivery result | Pending delivery was canceled because the webhook was disabled. | Re-enable the webhook and trigger a fresh test or event if needed. |
| `SF_WEBHOOK_INTERRUPTED` | delivery result | Notification worker was interrupted during delivery. | Inspect retry state and deduplicate by event identifier. |
| `SF_WEBHOOK_REQUEST` | delivery result | Webhook request could not be constructed. | Correct the configured endpoint URL. |
| `SF_WEBHOOK_SECRET` | delivery result | Signing secret could not be decrypted. | Restore the correct master key or rotate the webhook secret. |
| `SF_WEBHOOK_STATUS` | delivery result | Receiver returned a non-success HTTP status. | Check receiver logs and allow scheduled retries. |
| `SF_WEBHOOK_TRANSPORT` | delivery result | Receiver connection or response processing failed. | Check DNS/TLS/network access and retry delivery. |

`go test ./internal/oapi -run TestErrorCodeTableMatchesProduction` checks the
production-code/table sets in both directions. Scheduler log categories and
configuration environment variable names are deliberately excluded.
