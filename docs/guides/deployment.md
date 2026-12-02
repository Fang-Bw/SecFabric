# Deployment and recovery

Use a single process with SQLite for evaluation and small installations. Use
PostgreSQL for shared metadata across replicas. In both cases, preserve the
master key, terminate TLS at a reverse proxy, and restrict access to the service
and its device network. See [quick start](quickstart.md) for the local demo.

## Binary and container configuration

An extracted release can run `./secfabric serve` with its adjacent
`secfabric.yaml`. Demo, default and example configurations bind **127.0.0.1**.
Leaving `Host` out also uses loopback. Remote access requires explicitly setting
`Host` to a reachable interface; non-loopback startup prints one notice to use a
reverse proxy, TLS and `Security.CookieSecure: true` in production.

Use an explicit configuration for a managed service:

```sh
./secfabric serve --config /path/to/secfabric.yaml
./secfabric healthcheck --url http://127.0.0.1:8080/readyz
```

`/healthz` reports liveness and `/readyz` checks metadata readiness. The server
contains the web assets; it does not require Node, a separate static server or
CGO at runtime. Run it as a dedicated unprivileged account with write access to
its `DataDir`. Keep configuration and secrets outside the checkout.

Build the Docker image with `docker build -f deploy/docker/Dockerfile -t
secfabric:local .`. Its default command runs `serve --config
/etc/secfabric/secfabric.yaml`, listens on 8080, and uses `/data`. It runs as UID/GID
65532 and contains no shell. A custom mounted configuration or key must be
readable by that account. Keep `/data` in a persistent named volume or correctly
owned bind mount. Changing the internal port also requires overriding the image's
health-check URL; changing only the published host port does not. The image also
keeps the default loopback listener: port publishing alone cannot reach it.
To opt into container access, mount a configuration with an explicitly chosen
`Host` (usually the container wildcard interface), while limiting the published
host address. The quick start shows this deliberate override.

The R6 validation machine had a Docker CLI but no running daemon, so container
build/run was not executed there. The local release matrix verifies the four
binary targets; it does not replace a container runtime test. Container runtime validation remains a deployment prerequisite.

## SQLite and PostgreSQL

The default database is `<DataDir>/secfabric.db`. SQLite uses WAL and a single
connection per process. Prefer one server process per SQLite database; a shared
SQLite file on network storage is not the production multi-replica model.

Example PostgreSQL configuration:

```yaml
Name: secfabric
Host: 127.0.0.1
Port: 8080
DataDir: /var/lib/secfabric
Metadata:
  Dialect: postgres
  DSN: ""
  DisableMigrations: false
  MaxOpenConns: 20        # per process; keep below the server's max_connections
  MaxIdleConns: 10
  ConnMaxLifetime: 30m
Security:
  CookieSecure: true
  TrustedProxies: ["127.0.0.1/32", "::1/128"]
  SecretEnvPrefix: SF_DEVICE_SECRET_
  OAPIRatePerMinute: 600
  PasswordMinLength: 12
  LoginMaxFailures: 10
  LoginLockDuration: 15m
  EgressProxy: ""
  EgressAllowlist: []
DevServer:
  Enabled: false
```

Supply `SF_META_DSN` through your deployment's secret mechanism; it overrides
`Metadata.DSN`. Configure the PostgreSQL driver's TLS options for your database,
for example `sslmode=verify-full` with the appropriate CA. Only use the proxy
CIDRs above when that proxy really connects from loopback.

Embedded migrations run on startup by default. Before an upgrade, back up the
database and master key; verify the migration and restore procedure in a staging
copy. `secfabric migrate version --config …` reports the current version.
`migrate down` is destructive and is not a substitute for restoring a backup.

## Master key and device secrets

Device and webhook signing secrets use AES-256-GCM with a 32-byte master key.
Selection order is:

1. `SF_MASTER_KEY`: base64-encoded 32 bytes.
2. `SF_MASTER_KEY_FILE`: a regular file containing that base64 value, mode `0600`.
3. `<DataDir>/master.key`: generated automatically at mode `0600` if absent.

Use your secret manager or a protected file for production. Back up the original
key independently of the database and restrict both to the service identity.
Losing the key makes encrypted credentials unreadable. Replacing the key is not
a migration or rotation procedure. Every replica must use the same key.

A device secret may use a reference such as
`env:SF_DEVICE_SECRET_FIREWALL_PASSWORD`. `Security.SecretEnvPrefix` defaults to
`SF_DEVICE_SECRET_`; references are checked when stored and again before device
execution. The prefix may be replaced with an explicit namespace such as
`ACME_DEVICE_`; it must be a valid environment identifier of at least eight
characters. Invalid or explicitly empty prefixes prevent startup.

`SF_MASTER_KEY*`, `SF_META_DSN` and `SF_BOOTSTRAP_ADMIN_PASSWORD` are always
forbidden. Keep platform/cloud credentials outside the device-secret namespace:
a user allowed to configure devices can send an allowed device secret to an
endpoint that they configure. When migrating old references, rename variables
and update devices; do not broaden the prefix to expose unrelated process secrets.

## TLS, trusted proxies and login limits

Terminate HTTPS at a reverse proxy and set `Security.CookieSecure: true`. Preserve
the original `Host` and forward the client chain in `X-Forwarded-For`. Configure
only the proxy's actual source CIDRs in `Security.TrustedProxies`; the default is
`[]`, which ignores forwarding headers and uses the direct TCP peer.

The resolver walks a valid forwarding chain from right to left through trusted
hops and stops at the first untrusted address. A malformed chain falls back to
the direct peer. `X-Real-IP` and the standardized `Forwarded` header are not used.
The resulting source IP is shared by login throttling, session metadata and audit
records. A gateway should overwrite or correctly append forwarded headers and
prevent direct access around the intended proxy path.

Login has two in-memory limits per server: **10 requests/minute per IP** and
**5/minute per IP/account pair**. Throttled requests do not count as password
failures. An account is locked after **10 failed password checks**, for **15
minutes** by default (`LoginMaxFailures`, `LoginLockDuration`). Multiple attacking
IPs can still cause an account lock; network access controls remain useful. This
is a deliberate tradeoff, not a guarantee against account denial of service.
Errors do not disclose whether an account exists.

OAPI requests share a per-token bucket across protected OAPI routes, default
**600/minute**, set by `Security.OAPIRatePerMinute`. These ingress buckets are
per process and reset on restart. For a cluster-wide limit, enforce one at the
gateway; adding replicas does not preserve a single global bucket. A 429 includes
`Retry-After` in seconds.

## Device egress

The executor never implicitly uses `HTTP_PROXY`, `HTTPS_PROXY` or `ALL_PROXY`.
`Security.EgressProxy` is empty by default. Configure an explicit `http`, `https`
or `socks5` URL to route device traffic through a proxy. `SF_EGRESS_PROXY`
overrides the YAML setting and is appropriate for protected proxy credentials.
Treat the whole proxy URL as a secret; keep it out of source control and shell
history. It is deployment configuration, not a public settings response.

For example, a configuration without credentials could contain:

```yaml
Security:
  EgressProxy: "http://proxy.internal.example:3128"
  EgressAllowlist:
    - "192.0.2.0/24"
    - "2001:db8::/32"
    - "firewall.internal.example"
    - "*.devices.internal.example"
```

An empty allowlist permits any otherwise-valid device base URL. With rules set:

- CIDRs match **literal IP hosts**, not the addresses to which a DNS name resolves.
  Use `/32` or `/128` for one IP.
- Exact domains match that hostname. `*.devices.internal.example` matches child
  domains and excludes the apex `devices.internal.example`.
- The allowlist checks device creation, updates and execution, including records
  stored before the policy was enabled. It applies to the device base URL,
  regardless of the configured proxy's address.

Operation and login requests remain locked to the device's base URL origin.
Device TLS verification exceptions do not disable HTTPS proxy certificate checks.
Domain rules express a hostname policy, not DNS pinning; use controlled DNS and
network/proxy ACLs where the resolved destination also needs enforcement.
This device policy is not a blanket restriction on all server networking:
webhook destinations are separately administrator-controlled.

## Backup, restore and audit anchors

For a simple SQLite backup, stop the server cleanly, copy the entire data directory
and the effective master key, and retain the configuration and device-secret
reference inventory. Copying only a live `.db` file can omit WAL contents; use a
SQLite-aware online backup mechanism if stopping is unsuitable. For PostgreSQL,
use a consistent database backup together with the same key/configuration set.
Practice restoring into an isolated environment with device execution blocked
until the recovery state has been inspected.

Audit hashes detect edited records and interior deletions. Export a verified
chain-tail anchor to independently protected storage:

```sh
secfabric audit checkpoint --config /path/to/secfabric.yaml > checkpoint.json
secfabric audit verify --config /path/to/secfabric.yaml --checkpoint checkpoint.json
```

The checkpoint is exactly `{id,hash,ts}`; timestamps are UTC. Verification checks
the complete present chain and the anchored record. Later appends are accepted;
a missing or replaced anchored tail fails with a nonzero exit and `ok:false`.
`audit verify` without a checkpoint checks only internal consistency. An anchor
from an empty chain cannot protect rows added later. Protect the checkpoint
against the database attacker and refresh it regularly; an attacker who can
replace both the database and the anchor defeats this protection.

## Replicas, recovery and operational limits

With PostgreSQL, replicas share database leases for device changes and scheduler
work. Use identical master keys, security policy and accessible device networks.
Package contents live in metadata storage; local frontend assets are embedded.
Session state is database-backed, while HTTP client/session caches and ingress
rate buckets are per process.

`Changes.Interval` defaults to `30s`. TTL rollback and recovery require a running
scheduler; expiry is not an exact external-device deadline during an outage.
A crash during a write can leave an uncertain device outcome. Recovery marks it
`unknown` with drift rather than replaying it. Inspect the actual device; an
interrupted rollback can become `rollback_failed` and be retried. Rollback is
compensation and can itself fail.

Guardrail settings include protected targets, maximum TTL, batch escalation,
approvals and execution concurrency. Private targets require both the explicit
allow flag and `change:internal_target`; protection entries still win. The
requester cannot approve their own L2 change by default. Review official package
firmware assumptions before enabling mutations on production devices.

Webhook deliveries are asynchronous and may be duplicated after a crash. Verify
the exact-body signature and deduplicate deliveries as described in the
[OAPI guide](oapi.md). Review `/readyz`, the console's per-device outcomes, change
states, drift and failed deliveries alongside your normal process monitoring.

## Package metadata upgrades

Package versions remain immutable. For managed devices, install the new catalog
package and preview/switch the device package explicitly; existing devices keep
their installed version until switched. Restarting with `serve` does not reseed
devices or replace their package bytes.

The `sf_package.storage_version` migration marks existing records as format 0;
new imports use format 1. Both use the historical SHA-256 checksum over sorted
filenames, a NUL separator and each file's exact bytes. Stored files are already
flattened and are checked before parsing, without normalization or rewriting the
stored digest. Format 0 accepts historical state-dataset time mappings; format 1
and all new imports enforce the current state-time contract. Other validation
(including file boundaries, secret outputs and operation references) still
applies. Unknown storage versions or altered bytes fail closed. The migration
does not reinterpret old packages as new versions or overwrite their contents.

To reproduce the synthetic upgrade smoke test, build the current binary and run
`python3 tools/acceptance/upgrade.py --baseline 46aaa74 --binary bin/secfabric`.
Set `TMPDIR` to an isolated batch directory and `GOTOOLCHAIN=local GOFLAGS=-p=2`;
use `--go` for a local Go 1.24 executable. The harness builds the baseline in a
temporary source copy, creates synthetic state with its binary, stops it, then
starts the current binary on the same database. It probes old devices before
installing catalog updates, switches versions and probes again. All upstreams
and application servers use temporary loopback ports; it never accepts an
existing instance or production database.

## Password policy

`Security.PasswordMinLength` defaults to 12 Unicode characters; configure a value
from 8 through 1024. Passwords must also fit within 1024 UTF-8 bytes, cannot contain
the account username (case insensitive), and cannot equal an entry in the embedded
1,000-entry common-password list. The rules apply to account creation, CLI
`admin create`, first-login password changes, self-service changes and an explicit
`SF_BOOTSTRAP_ADMIN_PASSWORD`. An invalid bootstrap password prevents startup with
`SF_PASSWORD_POLICY`; randomly generated bootstrap and recovery passwords satisfy
the policy. Keep password values in your secret mechanism rather than this YAML.
