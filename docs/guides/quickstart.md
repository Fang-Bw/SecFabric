# Your first query and response

[简体中文](quickstart.zh-CN.md)

This walkthrough runs entirely against three local simulated firewalls. It covers
login, a query with partial failure, a reversible L1 response and rollback. No
real device or external service is required.

## Start a binary

From the repository root, with Go 1.24.x, Node 22.17.1 and npm available:

```sh
export GOTOOLCHAIN=local
npm --prefix web ci
make build
./bin/secfabric demo --config internal/app/restful/etc/secfabric.yaml
```

The first build downloads dependencies. Later runs need only the binary and its
configuration. `demo` embeds its simulator and demo package; it does not load
files from the checkout at runtime.

To produce distributable archives locally:

```sh
make release VERSION=0.1.0
make release-smoke VERSION=0.1.0
```

Select your platform's `dist/secfabric_0.1.0_<os>_<arch>.tar.gz`. `os` is `linux`
or `darwin`; `arch` is `amd64` or `arm64`. Check its SHA-256 against
`dist/checksums.txt`, then extract it into a new directory and run:

```sh
./secfabric version
./secfabric demo
```

The archive includes `secfabric.yaml` beside the executable, which is also found
when launching the binary from another working directory. `DataDir: ./data` is
relative to your working directory. Use `--config /absolute/path/secfabric.yaml`
to select an explicit configuration. No public release URL is assumed here.

## Multi-vendor response walkthrough

Start `./bin/secfabric demo --vendors --config <your-demo-config.yaml>` from a
checkout, or `./secfabric demo --vendors --config secfabric.yaml` from a release.
Use a dedicated `DataDir` and an unused console `Port`; vendor mocks always bind
random ports on `127.0.0.1`. No vendor service or network access is needed.
`--data-sources=false`, `--devices` and `--fault-device` retain their existing
meaning and do not disable or fault the extra vendor devices. Restarting with the
flag reuses their device IDs and rotates mock addresses and secrets. Continue
using the flag with that demo database; without it, existing vendor records are
retained but their simulators are not started.

The nine devices are SafeLine WAF, Sangfor AF 8.0.48 / 8.0.85, SecGate3600,
Huorong EDR, aTrust, OneSIG D20250710 / D20260321 and Huawei Cloud WAF. Packages
come from the embedded optional catalog via normal validation, offline tests and
installation audit. Each device has `site=vendor-demo` and its catalog `vendor`
ID. The startup summary lists package version, verification and supported writes.

1. Open **Device access**, select a vendor device, and check **Capabilities and
   data support** for risks, verification evidence and limitations.
2. In **Defense policies → Guardrails**, set the batch threshold to `2` for this
   demo. Create another user with approval permission covering the devices; sign
   that user in using a separate browser profile. Requesters cannot self-approve.
3. Open **Data queries → Data search**, choose **Alert / C2**, and search
   `dst_ip=203.0.113.66`. Use **Investigate → Block IP** on a matching row.
4. Select the seven supported devices labelled `site=vendor-demo` (all except
   Huorong and aTrust), provide a reason and TTL, and review every device's plan.
   Submit, approve as the second user, inspect each verification result, then
   choose **Roll back**. `blocklist.read` queries return the same standard shape
   across those seven devices.
5. The story IP `203.0.113.66` and domain `c2.attack.example` are absent from all
   initial deny/allow lists. Check that all seven devices executed successfully,
   then query `blocklist.read` before and after rollback to confirm removal.
   A separate repeat request while the IP is blocked shows per-device skip
   reasons and a skipped-device count; rolling that request back preserves the
   first request's rule. Roll back the original request to remove its rule.
6. From an **Asset / Account** row, launch **Kick out account sessions** on aTrust.
   Its plan is always L2, has no TTL and offers no rollback after execution.

Demo-only configuration uses SafeLine group `17`, AF group `story-deny`, and
Huawei project `fake-project` / policy `fake-policy`. Declared interface,
managed-group and policy confirmation flags are set for these controlled mocks;
they are not evidence of live compatibility. Public mock key IDs are fixed,
while passwords, signing secrets and tokens are randomly generated per instance.
Huorong isolation, release and scan only confirm submission, not task completion.
No verification level is upgraded by this walkthrough. Exit the process to stop
all simulators. See the [vendor support matrix](../catalog/vendors.md).

## Or use Docker

From a checkout:

```sh
docker build -f deploy/docker/Dockerfile -t secfabric:local .
# Explicitly expose the listener inside this container; publish only to host loopback.
sed -e 's/^Host: .*/Host: 0.0.0.0/' -e 's|^DataDir: .*|DataDir: /data|' \
  internal/app/restful/etc/secfabric.yaml > secfabric-docker.yaml
docker run --rm --name secfabric-demo -p 127.0.0.1:8080:8080 \
  -v secfabric-demo:/data \
  -v "$PWD/secfabric-docker.yaml:/etc/secfabric/secfabric.yaml:ro" secfabric:local \
  demo --config /etc/secfabric/secfabric.yaml
```

Keep this terminal open for the bootstrap password and logs. In another terminal:

```sh
docker inspect --format '{{.State.Health.Status}}' secfabric-demo
docker exec secfabric-demo /secfabric healthcheck
```

The image has no shell. The named volume retains the database and local master
key after the container stops. For a clean demo use another volume name; deleting
a volume deletes its stored data. Production uses `serve`, a protected key and
TLS as described in [deployment](deployment.md).

## Sign in

Open <http://localhost:8080>. An empty database creates `admin` and prints a
random password once. Sign in, then complete the required password change.
Alternatively, supply `SF_BOOTSTRAP_ADMIN_PASSWORD` through your process or
container secret environment before first startup. It does not reset an existing
administrator's password on later starts.

The default configuration is for local HTTP (`Security.CookieSecure: false`).
Do not reuse that setting for an HTTPS deployment. The console supports English,
Chinese, and light/dark themes from the top bar.

## Investigate data across sources

Open **Data search → Real-time search (external API)** (`/data-search`). Choose
**Event / Process Start**, **Last 1 hour**, and enter
`host_ip=10.20.0.10 pname=curl`. The status cards show HIDS pushdown and EDR local
verification. Use **Investigate** on a row to follow host alerts, network
connections, intelligence, assets and vulnerabilities. A compatible write
capability opens the response wizard with target and reason prefilled; complete
its device selection, guardrails and approvals. The [data search guide](data-search.md)
contains the full demo attack story and explains sampling limits.

## Query three devices

Open **Devices** and find `demo-fw-1`, `demo-fw-2` and `demo-fw-3`. Demo startup
reuses these records and refreshes their random loopback addresses. The third
simulator is deliberately unavailable.

Open **Query**, choose `blocklist.read`, leave the selector empty and run it.
The expected result is **2 succeeded / 1 failed**. Successful rows remain usable;
the failed device has a separate error. Expand a device result to see its raw
mapped data. A partial response is a successful HTTP request, so integrations
must also inspect `partial`, `summary` and per-device status.

## Apply and roll back

1. Open **Response** and choose `network.block_ip`.
2. Select only `demo-fw-1`, enter `192.0.2.150`, a reason such as `Local demo`,
   and TTL `1h`. This documentation address affects only the simulator.
3. Preview the plan. It should show **L1**, an automatic approval path,
   verification and a rollback step. Submit the change.
4. Open the change detail and confirm `succeeded`; query the blocklist to see
   the new address.
5. Choose **Rollback**, enter a reason, and confirm `rolled_back` without drift.
   Query again to confirm the address was removed.

A successful L1 change also has a persisted TTL deadline. The scheduler attempts
rollback after expiry while the server is running. For L2, another eligible
approver must approve by default. Do not enable self-approval merely to bypass
normal production review.

The automated archive smoke runs this sequence and checks the device state
before and after rollback:

```sh
make release-smoke VERSION=0.1.0
```

## Next steps and common problems

- **Port 8080 is occupied:** change `Port` in your YAML and open that port; for
  Docker, changing only the host mapping to `8081:8080` preserves the health check.
- **No bootstrap password appears:** this database already has an administrator.
  Use its existing account or the local `admin create --username recovery` command
  with the same `--config`; generated recovery passwords require a first change.
- **Demo query is partially failed:** `demo-fw-3` is intentional. Two successful
  devices are the expected baseline.
- **Login returns 429:** wait for `Retry-After`; login is throttled by source IP
  and IP/account pair. Repeated account failures can also trigger a 15-minute lock.
- **The key cannot be loaded:** preserve the original master key; a replacement
  key cannot decrypt existing credentials. Key files must be regular files with
  mode `0600`.

Create a token in your **Profile** for the [OAPI walkthrough](oapi.md), adapt the
[example package](package-authoring.md), or review [production deployment](deployment.md).
