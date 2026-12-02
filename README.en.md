# SecFabric

<p align="center">
  <strong>Unified Security Data Normalization &amp; Governed Response Control Center for AI Agents</strong>
</p>

<p align="center">
  <a href="README.md">简体中文</a> ·
  <a href="https://jimwen.github.io/SecFabric/">Documentation (GitHub Pages)</a> ·
  <a href="https://github.com/JimWen/SecFabric/releases">Releases</a> ·
  <a href="docs/guides/quickstart.md">Quick Start</a> ·
  <a href="docs/guides/oapi.md">OAPI / AI Agent Integration</a> ·
  <a href="docs/guides/package-authoring.md">Package Authoring</a>
</p>

<p align="center">
  <a href="https://github.com/JimWen/SecFabric/actions/workflows/ci.yml"><img src="https://github.com/JimWen/SecFabric/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/JimWen/SecFabric/releases"><img src="https://img.shields.io/github/v/release/JimWen/SecFabric?include_prereleases" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache--2.0-blue.svg" alt="License: Apache-2.0"></a>
  <img src="https://img.shields.io/badge/Go-1.24-00ADD8.svg" alt="Go 1.24">
</p>

Enterprise security environments are highly fragmented — firewalls, WAFs, EDRs, HIDS, NDRs, SIEMs, vulnerability scanners, CMDBs, and ITSM tools each expose incompatible APIs, authentication schemes, and schemas. **The first hurdle to making AI security practical is integrating these disparate security devices into a clean, unified layer that AI Agents can understand and invoke safely.**

**SecFabric** is positioned as a **Unified Security Data Center + Governed Response Control Center**:
- **Security Data Normalization**: Declarative **SecFabric Packages (SFP)** and 10 normalized data kinds unify heterogeneous alerts, events, assets, vulnerabilities, risks, configs, threat intelligence, and tickets under one consistent schema and catalog.
- **Governed Response Control**: Abstracts blocking, host isolation, session kickout, address-group edits, and ticket dispatching into standard capabilities backed by guardrails, L0/L1/L2 risk tiers, separation-of-duties approval, post-change verification, TTL auto-rollback, and a tamper-evident audit chain.
- **Flexible AI Agent Integration**: Once unified data and governed response capabilities are in place, modern AI Agents (**Codex, DSH, Claude Code, ZCode**, and custom SOAR/Agent workflows) can connect via `/oapi/v1` and dynamic OpenAPI 3.1 to run end-to-end threat investigation, asset attribution, ticketing, and guarded containment.

A single Go binary embeds the bilingual React console, SQLite (PostgreSQL supported for multi-replica deployments), and a 156-package catalog with zero external runtime dependencies. Licensed under **Apache-2.0**.

![SecFabric Console Overview](docs/images/overview-zh-light.png)

## Try it

Download the release archive `secfabric_<version>_<os>_<arch>.tar.gz` and `checksums.txt` for your platform from [GitHub Releases](https://github.com/JimWen/SecFabric/releases). Verify its SHA-256 checksum, extract it, and run from the extracted directory:

```sh
./secfabric demo
```

Open <http://127.0.0.1:8080>, sign in as `admin` with the one-time random password printed in the startup terminal, and update the password.

Demo mode launches 5 simulated security data sources (HIDS, EDR, Scanner, NDR, Threat Intel), 3 simulated loopback firewalls (`demo-fw-3` intentionally fails to demonstrate explicit partial-failure handling), plus demo CMDB and ITSM instances:

1. **Unified Data Search**: Open **Data search → Real-time search (external API)** (`/data-search`), select **Event / Process Start** and **Last 1 hour**, and search `host_ip=10.20.0.10 pname=curl`. HIDS pushes filters down while EDR filters locally; expand any row and choose **Investigate** to pivot across alerts, network connections, threat intelligence, assets, and vulnerabilities. See the [attack investigation walkthrough](docs/guides/data-search.md).
2. **Cross-device Capability Query**: Open **Query**, run `blocklist.read`, and inspect two successes alongside one explicit failure.
3. **Governed Response & Rollback**: Open **Response**, select `network.block_ip` on `demo-fw-1`, enter `192.0.2.150`, a reason, and `1h` TTL. Preview the L1 plan, execute it, then open the change and click **Rollback**.

To explore multi-vendor orchestration across 143 simulated vendor devices (including the `site=vendor-demo` set: SafeLine, Sangfor AF/aTrust, QiAnXin SecGate3600, Huorong, ThreatBook OneSIG, Huawei Cloud WAF):

```sh
./secfabric demo --vendors --config secfabric.yaml
```

> By default SecFabric binds to loopback `127.0.0.1`. Remote access requires setting `Host` explicitly behind a reverse proxy with TLS and `Security.CookieSecure: true` (see [deployment guide](docs/guides/deployment.md)).

## Architecture & Core Pillars

```mermaid
flowchart LR
  Agents["AI Agents<br/>(Codex / DSH / Claude Code / ZCode)"] -->|"Token OAPI / OpenAPI 3.1"| Core
  Human["Bilingual Web Console"] --> Core
  SOAR["SOAR / Automation"] -->|"Token OAPI"| Core

  subgraph Core["SecFabric Platform (Single Binary)"]
    Data["Unified Security Data Center<br/>10 Standard Schemas · Federated Search · CMDB Lookup"]
    Resp["Governed Response Control Center<br/>29 Capabilities · Guardrails · L1/L2 Approval · Rollback · ITSM Dispatch"]
    Audit["Scoped RBAC · Tamper-Evident Audit Chain · SQLite / PostgreSQL"]
  end

  Core --> Exec["Declarative SFP Executor<br/>6 Auth Modes · Bounded CEL · Egress Lock · Redaction"]
  Pkg["156 Standard SFP Packages<br/>65 Vendors · 19 Categories"] --> Exec
  Exec --> Devices["Firewall / WAF / EDR / HIDS / NDR<br/>SIEM / Scanner / Threat Intel / CMDB / ITSM"]
```

- **Unified Data Layer**: 10 active normalized data kinds (`alert`, `event`, `asset`, `vulnerability`, `risk`, `baseline`, `config`, `intel`, `incident`, `metric`) with SPL-subset search, filter pushdown, histograms, field facets, CSV/JSON export, and `asset.lookup` CMDB enrichment.
- **Governed Response Layer**: L0 read-only vs. L1 auto-verified/reversible vs. L2 dual-control approval; protected target lists (IP/CIDR/bidirectional domain matching), prefix-width caps, per-source rate quotas, database device leases, post-change verification, TTL auto-rollback, drift detection, and deterministic ITSM ticket dispatch.

## Connecting AI Agents (Codex / DSH / Claude Code / ZCode)

`/oapi/v1` uses least-privilege bearer API Tokens scoped by both permissions and device label selectors, paired with a dynamic `GET /oapi/v1/openapi.json` schema reflecting all installed packages:

```sh
# 1. Inspect available data kinds & capability schemas
curl -s http://127.0.0.1:8080/oapi/v1/openapi.json | head -n 30
curl -s -H "Authorization: Bearer $SF_TOKEN" http://127.0.0.1:8080/oapi/v1/data/kinds

# 2. Query normalized security data across heterogeneous devices
curl -s -X POST http://127.0.0.1:8080/oapi/v1/data/search \
  -H "Authorization: Bearer $SF_TOKEN" -H "Content-Type: application/json" \
  -d '{"kind":"alert","time":{"earliest":"-1h","latest":"now"},"q":"severity=high"}'

# 3. Preview or execute a governed response guarded by policies, approvals and rollback
curl -s -X POST http://127.0.0.1:8080/oapi/v1/changes \
  -H "Authorization: Bearer $SF_TOKEN" -H "Content-Type: application/json" \
  -H "Idempotency-Key: ai-block-192-0-2-150-v1" \
  -d '{"capability":"network.block_ip","selector":{"labels":{"site":"demo-1"}},"input":{"ip":"192.0.2.150"},"ttl":"1h","reason":"AI triage: C2 outbound confirmed","dryRun":true}'
```

See the [OAPI guide](docs/guides/oapi.md) and [error codes](docs/api/error-codes.md). Native MCP export is on the roadmap.

## Package Catalog & Real-Device Verification Status

All **156 standard SFP v1 packages** (150 optional + 6 builtin demo across **65 vendors and 19 categories**, covering 4,628 operations, 294 datasets, and 306 capability bindings) are embedded in the binary and distributed with release archives. Browse and install them in **Device management → Packages → Catalog**.

Auto-generated inventories:
- [Package catalog](docs/catalog/packages.md) · [Vendor list](docs/catalog/vendors.md)
- [Dataset inventory](docs/catalog/datasets.md) · [Capability bindings](docs/catalog/capabilities.md)
- [Lab / real-device verification](docs/catalog/lab-verification.md) · [Mock inventory](docs/catalog/mocks.md)

You can also pack and import packages from the CLI:

```sh
./secfabric pkg pack /path/to/packages/firewall/qihoo360-firewall-v5-5 -o qihoo360-firewall-v5-5.sfpkg
./secfabric pkg import qihoo360-firewall-v5-5.sfpkg --config secfabric.yaml
```

> [!IMPORTANT]
> **Real-Device Coverage Notice — Community Feedback Welcome!**
>
> Many device packages and data sources in this initial release were converted from protocol facts in upstream open-source projects and validated via offline fixtures, mocks, and request-parity checks — **most have not yet been verified against real physical/production appliances** (currently 8 of 156 packages carry `device`-level lab/real-device verification; see [lab-verification.md](docs/catalog/lab-verification.md) and [conversion-coverage.md](docs/conversion-coverage.md)).
>
> Please run `./secfabric pkg test --live` against your target firmware before enabling write capabilities in production. We warmly welcome real-device testing, feedback, sanitized response fixtures, and pull requests!

## Acknowledgments

We sincerely thank the following open-source projects for advancing security device integration:

- **ThreatBook — [AgentFlocks/flocks](https://github.com/AgentFlocks/flocks)**: Several security device data sources and action definitions originally referenced protocol facts from `flocks` device plugins.
- **Chaitin Tech — [chaitin/OctoBus](https://github.com/chaitin/OctoBus)**: Many firewall, WAF, EDR, NDR, and SIEM packages originally referenced endpoint paths, authentication flows, and request parameters from `OctoBus`.

> **Clean-Room & Licensing Boundary**: This repository contains **no source code, proto files, or documentation text** copied from `flocks` or `OctoBus`. All packages are independently authored single-layer SFP v1 packages retaining only factual `sourceRef` / `sources` provenance. SecFabric is licensed under **Apache-2.0**; see [NOTICE](NOTICE) and [docs/licenses/](docs/licenses/).

## Build from Source & Documentation

Requires Go **1.24.x**, Node.js **22.x**, npm, and Make:

```sh
export GOTOOLCHAIN=local
npm --prefix web ci
make build
./bin/secfabric demo --config internal/app/restful/etc/secfabric.yaml
```

- **Documentation site (GitHub Pages)**: <https://jimwen.github.io/SecFabric/>
- **Guides**: [Quick Start](docs/guides/quickstart.md) · [Data Search](docs/guides/data-search.md) · [OAPI](docs/guides/oapi.md) · [Deployment](docs/guides/deployment.md) · [Package Authoring](docs/guides/package-authoring.md) · [Live Testing](docs/live-testing.md)
- **Architecture & Governance**: [Overview & Roadmap](docs/architecture/overview-and-roadmap.md) · [Development Standards](docs/guides/development-standards.md) · [CHANGELOG](CHANGELOG.md) · [CONTRIBUTING](CONTRIBUTING.md) · [SECURITY](SECURITY.md)

Licensed under [Apache License 2.0](LICENSE).
