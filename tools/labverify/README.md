# ITSM laboratory verification

This development tool starts an isolated real `secfabric serve`, imports each
reviewed package, creates a device, and exercises the platform's governed
`ticket.create`, `ticket.update`, `ticket.comment`, and `ticket.close` bindings.
Each operation has a dry-run plan followed by apply/verify; declared compensations
are exercised through the rollback API. Phase assessment is shared with
`internal/mockaudit`. A skipped mutation never counts as exercised.

Build the current binary first. Use private env files as described in
[readonly live testing](../../docs/live-testing.md). Provide each destination
explicitly; only literal-IP HTTP origins with explicit ports are supported by
this laboratory-only tool. The examples below are documentation addresses:

```sh
GOTOOLCHAIN=local go run ./tools/labverify \
  --binary bin/secfabric \
  --allow-origin http://192.0.2.10:18080 \
  --target glpi-v11,11.0.11,.cache/live/glpi.env \
  --output docs/catalog
```

Repeat `--allow-origin` and `--target` for the other deployed packages. The four
supported ITSM packages are GLPI, iTop, ZenTao and BlueKing ITSM. Omitted packages
are explicitly unexecuted. This tool does not provision an absent instance or
change its authentication protocol. ZenTao needs an existing laboratory product;
iTop needs an existing customer contract, caller, service and delivery team.
Do not supply production objects or credentials.

An optional mode-0600 `--inputs` JSON file supplies create inputs keyed by package,
for example iTop's `assignee` and `assignment_group` from the selected delivery
team. The tool always owns the generated `secfabric-lab-` title; overrides cannot
remove the prefix. Resource creation prerequisites belong to the laboratory
operator, who must remove any prerequisites they create after the run.

The egress proxy permits only the exact allowed origins, refuses CONNECT/DNS
origins, and serializes all forwarded requests with at least 510 ms between
starts. It does not follow redirects. The binary's ordinary same-origin executor
rules remain active. Loopback ports 8080–8083 are rejected before connection.
Environment proxy settings are not inherited by HTTP clients. The independent
`pkg test --live` command runs while the created ticket is available, using the
same reviewed package and prevalidated destination; its existing readonly guard,
2 req/s limit, bounded results and same-origin checks remain unchanged.

Results contain package/capability identifiers, versions and fixed phase/status
categories only. Upstream errors, bodies, addresses, accounts, ticket identities
and secrets are not logged or included. Binary stdout/stderr is discarded. Its
private temporary SQLite store/configuration are removed after shutdown.

Cleanup restores updates and reactivates ZenTao close tests before compensating
the created ticket. GLPI's create compensation soft-deletes; ZenTao's documented
DELETE may retain a recycle-bin record. iTop create/comment/close are irreversible,
so successful tickets finish closed and remain as laboratory history. Cleanup uses
an independent bounded context, reconciles existing compensation, retries a failed
rollback through the retry API, and reads an owned irreversible ticket before
closing it after cancellation. A failed
or ambiguous create is reported as `unknown`, never claimed clean; reconcile its
`secfabric-lab-` title before retrying. D40 write evidence is emitted only here into each executed package's
`tests/lab/report-<product-version>.json`. Matching connector/operation/binding
SHA-256 digests and successful phases promote only the corresponding binding to
`device`. Reversible bindings need rollback success; irreversible bindings need
successful plan/apply/verify and retain their irreversible label. Failed and
unexecuted capabilities are preserved without promotion.

Run the tool with all intended targets in one invocation to produce
`lab-verification.json` and `.md`. Any phase failure or cleanup failure returns
nonzero. Unexecuted targets and declared irreversible rollback phases are not
successes. Retain failed attempts separately when rerunning after a fix.

```sh
GOTOOLCHAIN=local go test ./tools/labverify ./internal/pkglive
```

## BlueKing CMDB partial verification

Supply `--cmdb-target 3.13.7,.cache/live/blueking-cmdb.env` and an explicit
`--allow-origin` for the apiserver. The private env uses the ordinary connector
schema; laboratory-only placeholder app credentials are acceptable because the
local random-port adapter removes `X-Bkapi-Authorization`. It injects the private
`bk_username` as `BK_User` and `bk_supplier_account` as
`HTTP_BLUEKING_SUPPLIER_ID`. Only the three reviewed CMDB readonly POST paths can
reach the allowlisted upstream. Redirects are rejected.

The unmodified package runs its readonly suite through this adapter. Results
cover API path/body/pagination/envelope mapping, not gateway authentication.
They appear only under `partial` in the laboratory inventory and never produce
`tests/live/report-*.json` or elevate the package to `device`.
