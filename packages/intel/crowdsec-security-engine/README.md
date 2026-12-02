# CrowdSec Security Engine

This optional Apache-2.0 SFP package is independently authored from protocol facts in `octobus@fe5f59b:services/crowdsec__security-engine`. It contains no reference implementation, proto text or reference documentation. It is not live-device certification. Every native operation records its exact method sourceRef.

## Setup

Use `base_url` for the intended device origin. Configure only the credentials declared by `connector.yaml`; all fixtures use conspicuously fake values. TLS verification is enabled. Probe calls are read-only. No story IP/domain is preinstalled in the simulator.

## Coverage and governance

Read surface: alerts.list, alerts.get, decisions.list, decisions.bouncer.

network.block_ip supports individual IPv4 addresses, snapshots current decisions, skips a live existing exact ban, verifies live state and rolls back only the decision found under its created alert ID. Rollback re-reads that alert to recover from a transient post-create detail failure.

Unbound mutation matrix: decisions.unblock and direct decisions.delete are not response bindings: broad deletion could remove protection owned by another actor. decisions.delete is used only as the precise compensation for network.block_ip.

Machine credentials obtain a bearer session; decisions.bouncer independently uses X-Api-Key. Alert event_time is the vendor start_at occurrence time. The mock includes two unrelated synthetic alerts and decisions; story targets begin absent. If both detail reads fail, the shared runner reports rollback failure/drift; it never falls back to deletion by IP.

State datasets use collection time (`event_time: now`), with no event-window pushdown. CrowdSec alerts retain occurrence time. Unknown vendor facts are not mapped to inferred severity or reputation. Raw JSON is retained by operation responses, subject to the executor's secret redaction.

## Verification

Run `secfabric pkg validate packages/intel/crowdsec-security-engine` and `secfabric pkg test packages/intel/crowdsec-security-engine`. Tests cover exact requests, normalized rows, API errors and governed mutations. The independent mock is registered by `internal/mock/registry_b1-intel.go` and can be started with `secfabric mock intel/crowdsec-security-engine --listen 127.0.0.1:0`.

`tests/parity/report.json` is actual local-reference evidence. Output differences are retained: native JSON is intentionally preserved while the reference projects/wraps protobuf fields. The computed package grade and all request differences/errors remain in that report. It does not assert real-vendor availability. See the B1 batch report for runner limits and standardization proposals.

## Mock inventory / 模拟库存

Two synthetic alerts and decisions use `192.0.2.240` and `192.0.2.241`, separately from story targets. Reads use stable ordering; exact IP filters still return empty for absent targets. The existing owned-decision rollback preserves these unrelated records. / 两条告警及决策使用独立合成地址；排序稳定，未命中目标仍为空，已有回滚流程保留无关记录。

## Alert severity

The vendor's [Local API documentation](https://docs.crowdsec.net/docs/local_api/intro/)
links to the [LAPI Swagger](https://crowdsecurity.github.io/api_doc/lapi/).
Its `Alert` model, used by `GET /v1/alerts`, has no severity field. `scenario`
identifies the detection, `remediation` is a boolean, and decision types such as
`ban` describe actions; none is a severity scale. Free-form metadata does not
establish a standard severity contract.

| Vendor field | Standard severity |
| --- | --- |
| No severity field in the LAPI Alert model | Empty |

The vendor does not provide alert severity through this endpoint. Severity-based
dispatch rules do not match these alerts; use alert type or name rules instead.
The `alerts` dataset and independent mock retain this absence without inventing
a grade from the scenario or decision. The existing `alert occurrence normalization`
and `M3 alerts two inventory rows` cases verify rows without an invented severity.
This conclusion is limited to
the LAPI Alert model, not other CrowdSec products or scores.
