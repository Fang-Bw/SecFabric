# MISP

This optional Apache-2.0 SFP package is independently authored from protocol facts in `octobus@fe5f59b:services/misp__misp`. It contains no reference implementation, proto text or reference documentation. It is not live-device certification. Every native operation records its exact method sourceRef.

## Setup

Use `base_url` for the intended device origin. Configure only the credentials declared by `connector.yaml`; all fixtures use conspicuously fake values. TLS verification is enabled. Probe calls are read-only. No story IP/domain is preinstalled in the simulator.

## Coverage and governance

Read surface: events.search, events.get, attributes.search, tags.search.

x-misp.attribute.add is irreversible L2: the pinned surface has no delete-attribute RPC.

Unbound mutation matrix: events.create has no governance binding: event publication/distribution is an authoring workflow, not a response action.

Search filters use native MISP JSON; returnFormat is json and limit/page are explicit string fields. A full native page is marked incomplete, without guessing a continuation. Unsupported attribute types remain in raw data but are excluded from normalized IOC items; an all-unsupported full page fails closed rather than claiming completeness.

State datasets use collection time (`event_time: now`), with no event-window pushdown. CrowdSec alerts retain occurrence time. Unknown vendor facts are not mapped to inferred severity or reputation. Raw JSON is retained by operation responses, subject to the executor's secret redaction.

## Verification

Run `secfabric pkg validate packages/intel/misp-misp` and `secfabric pkg test packages/intel/misp-misp`. Tests cover exact requests, normalized rows, API errors and governed mutations. The independent mock is registered by `internal/mock/registry_b1-intel.go` and can be started with `secfabric mock intel/misp-misp --listen 127.0.0.1:0`.

`tests/parity/report.json` is actual local-reference evidence. Output differences are retained: native JSON is intentionally preserved while the reference projects/wraps protobuf fields. The computed package grade and all request differences/errors remain in that report. It does not assert real-vendor availability. See the B1 batch report for runner limits and standardization proposals.

## Mock inventory / 模拟库存

The simulator starts with synthetic event `7` and two domain attributes (`inventory-one.example`, `inventory-two.example`). The attribute capability sample refers to this existing parent. Missing parents still return 404, and unrelated searches remain empty. Page/limit requests can traverse both records. Writes remain L2 and irreversible; no deletion API is invented. / 预置合成父事件与两条域名属性，覆盖查询、分页和添加属性；缺失父事件仍报错，保留不可逆治理限制。
