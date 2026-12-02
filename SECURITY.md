# Security policy

SecFabric controls security devices. Deployments should treat its service account,
master key, metadata database, package import privileges and administration
permissions as privileged assets. The v0.1.0 implementation includes scoped
identity, governed mutations and audit hardening; it is not a boundary against
an attacker who owns its host or every trust anchor.

## Report a vulnerability

A dedicated private reporting address is **not yet published**. Use the
repository's **Security → Report a vulnerability** facility if enabled. Otherwise,
ask the maintainer for a private contact channel without including exploit
details, credentials or customer data in a public issue. Do not assume private
reporting is enabled merely because the repository is hosted on GitHub.

Provide the affected revision, impact, a minimal reproduction using fake data,
and any proposed mitigation. Response is best effort; there is no published
support window or response-time guarantee yet.

## Threat model

The platform applies RBAC and device scope to users and Tokens. Protected OAPI
routes require Tokens rather than browser cookies; console sessions use HttpOnly,
SameSite=Strict cookies, JSON-only writes (a custom CSRF header for multipart
package uploads) and first-login password changes. Login
throttling combines source IP and IP/account limits with persistent account
locking. Trusted proxy configuration controls whether forwarded client IPs count.

Device credentials and webhook signing secrets are AES-256-GCM encrypted.
Device-secret environment references have a dedicated allowlisted namespace and
cannot read platform master keys, the metadata DSN or the bootstrap password.
Declarative packages use bounded CEL, prohibit secret output expressions, and
execute HTTP calls within the configured device origin. Optional explicit proxies
and destination allowlists further constrain device traffic.

Mutations pass through target protection, risk assessment, approvals, database
leases, execution verification and compensation. Audit events form a hash chain;
external checkpoints can reveal truncation or replacement of an anchored tail.
See [deployment](docs/guides/deployment.md) for configuration and recovery.

## Operational limits

- A database/host attacker who can also change the external checkpoint or master
  key is outside the audit/encryption protection boundary. Store trusted anchors
  and key backups independently.
- Account locking limits guessing but permits distributed attempts to deny an
  account temporarily. Default limits are 10 login requests/minute per IP,
  5/minute per IP/account, and a 15-minute lock after 10 failed password checks.
  Restrict console exposure and configure proxy trust precisely.
- Ingress rate buckets are per server process, not a distributed quota. A
  cluster-wide limit belongs at the gateway.
- A domain egress rule matches the configured hostname, not a pinned DNS result.
  Device destination rules do not govern administrator-configured webhooks or all
  other service traffic. Apply network controls where needed.
- Package authors and device writers influence outbound requests. Keep only
  credentials they may use in the device-secret namespace, and review imported
  packages before allowing production writes.
- Multi-device response is not an atomic distributed transaction. Device failures,
  process crashes and unavailable rollback endpoints can leave `unknown`, failed
  rollback or drift. Inspect actual device state before recovery actions.
- TTL rollback requires a running scheduler. Webhooks may be duplicated; their
  HMAC authenticates the body but contains no signed timestamp or replay expiry.
  Receivers need HTTPS, durable deduplication and state reconciliation.
- Official adapter offline tests do not replace real-device/firmware validation.
  Out-of-process plugins, MCP and event normalization are not implemented.

Use HTTPS with secure cookies, least-privilege Tokens and protected backups.
Disable unused accounts/Tokens, review drift and failed deliveries, and retain
external audit checkpoints. Never include actual secret values in bug reports.
