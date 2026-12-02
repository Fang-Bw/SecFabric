# Changelog

All notable changes to SecFabric will be documented in this file.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and [Semantic Versioning](https://semver.org/).

## v0.1.0

Initial public open-source release of **SecFabric** — unified security data normalization and governed response control center for AI Agents and security operations.

### Highlights

- **Single Binary & Bilingual Console**: Self-contained Go 1.24 binary embedding the refreshed React 19 + Tailwind CSS v4 + shadcn/ui Light/Dark bilingual console (Chinese & English), SQLite storage, PostgreSQL multi-replica support with 9 reversible migrations (`0001_init`–`0009_dispatch_quota`), local auth (Argon2id, password policy D18, dual-bucket login throttling D17), 21 RBAC permissions, per-permission data scopes, API Tokens, and tamper-evident audit chains with external checkpoints.
- **Declarative SFP v1 Protocol & Execution Engine**: 8 draft-2020-12 JSON Schemas, bounded CEL expressions, 6 declarative HTTP auth strategies (including pre-login `session.before` and post-session signing), JSON/Form/XML/Text request encoding, cursor/offset pagination, retry & rate-limit handling, egress host locking, secret redaction, `pkg validate/test/pack/import` CLI, read-only live verification (`pkg test --live`), and lab write verification (`tools/labverify`).
- **Unified Security Data Center (Data Fabric)**: 10 active normalized data kinds (`alert`, `event`, `asset`, `vulnerability`, `risk`, `baseline`, `config`, `intel`, `incident`, `metric`), SPL-subset search synchronized with structured `FilterSpec`, pushdown + local filtering, event vs. state time semantics (D32), histograms, field facets, CSV/JSON export, saved queries, investigation pivoting, and CMDB `asset.lookup` attribution with 60s caching.
- **Governed Response Control & ITSM Dispatch**: 29 standard capabilities across read-only L0, auto-verified/reversible L1, and separation-of-duties L2 approvals; protected target lists (IP/CIDR/bidirectional domain matching), prefix-width limits (D16), manual & dispatch dual rate quotas (R28a), idempotency keys, database device leases, post-change verification, TTL auto-rollback, drift detection, signed webhooks, deterministic ITSM dispatch rules with floodgates, and one-way L2 approval ticket linkage.
- **156 Standard SFP Packages & Full Mock Suite**: 150 optional vendor/open-source/cloud/intel/CMDB/ITSM packages + 6 builtin demo packages across 65 vendors and 19 categories (4,628 operations, 294 datasets, 306 capability bindings), all embedded in the binary with 156/156 mock coverage (`demo --vendors` launches 143 vendor mocks).
- **AI Agent & OAPI Integration**: Scoped bearer-token `/oapi/v1` API (17 endpoints) with dynamically generated OpenAPI 3.1 (`/oapi/v1/openapi.json`) and in-console API documentation.
- **Open-Source Release & Docs Automation**: GitHub Actions CI, tag-driven multi-platform GitHub Releases (`darwin`/`linux` × `amd64`/`arm64` + `checksums.txt`), distroless non-root Dockerfile, fail-closed Go/npm license gate, and GitHub Pages documentation site.

### Security & Stability Hardening (Pre-0.1.0 Review)

- Enforced per-permission RBAC data scope narrowing (`ScopeFor`) to prevent cross-role-binding scope escalation, and restricted scoped `role:manage` against self-binding and privilege escalation.
- Bound webhook delivery to `egress.Policy` (disabling ambient proxy fallback) with save-time and delivery-time validation, starvation-free scheduling, and atomic status updates.
- Hardened domain protected-target matching with case/trailing-dot/IDNA/wildcard normalization and bidirectional subdomain containment.
- Added bounded compilation caching across JSON Schema, CEL environments, package specs, and OpenAPI documents; hardened `singleflight` login cancellation isolation and cursor pagination termination.
- Added route-level UI error boundaries, 4xx non-retry handling, polling termination on terminal/error states, and full Light/Dark visual polish across all console views.

### Known Limits & Real-Device Coverage

- **Real-device verification is limited**: Most of the 156 catalog packages were authored from protocol facts in ThreatBook `flocks` and Chaitin `OctoBus` and verified via offline cases, mocks, and request-parity checks; 8 packages currently hold `device`-level lab/real-device verification. Always verify firmware compatibility with `pkg test --live` before enabling write actions in production.
- **Multi-replica limits**: Federated search sessions and per-process rate limiters currently reside in process memory; multi-replica PostgreSQL deployments require sticky sessions for active search pagination.
- **Planned future work**: Collected-mode log analysis (SPL engine), native MCP export, out-of-process `go-plugin` transport, NETCONF transport, and OIDC/LDAP identity providers remain planned extension points.
