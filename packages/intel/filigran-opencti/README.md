# OpenCTI

This optional Apache-2.0 SFP package is independently authored from protocol facts in `octobus@fe5f59b:services/filigran__opencti`. It contains no reference implementation, proto text or reference documentation. It is not live-device certification. Every native operation records its exact method sourceRef.

## Setup

Use `base_url` for the intended device origin. Configure only the credentials declared by `connector.yaml`; all fixtures use conspicuously fake values. TLS verification is enabled. Probe calls are read-only. No story IP/domain is preinstalled in the simulator.

## Coverage and governance

Read surface: indicators.search, observables.search, reports.search.

x-filigran.observable.create is irreversible L2: no compensating deletion exists in the pinned surface.

Unbound mutation matrix: indicators.create and reports.create remain unbound authoring mutations.

GraphQL interpolation JSON-quotes user strings and permits only static field names. Search returns one explicit page; hasNextPage marks truncation and no cursor is invented because the pinned selection has no endCursor. An all-unsupported page with more results fails closed. Only IP/domain/URL observables become normalized IOC rows; raw data retains other entity types. The File operation accepts canonical full hexadecimal hashes; malformed hash-like names are preserved as file values.

State datasets use collection time (`event_time: now`), with no event-window pushdown. CrowdSec alerts retain occurrence time. Unknown vendor facts are not mapped to inferred severity or reputation. Raw JSON is retained by operation responses, subject to the executor's secret redaction.

## Verification

Run `secfabric pkg validate packages/intel/filigran-opencti` and `secfabric pkg test packages/intel/filigran-opencti`. Tests cover exact requests, normalized rows, API errors and governed mutations. The independent mock is registered by `internal/mock/registry_b1-intel.go` and can be started with `secfabric mock intel/filigran-opencti --listen 127.0.0.1:0`.

`tests/parity/report.json` is actual local-reference evidence. Output differences are retained: native JSON is intentionally preserved while the reference projects/wraps protobuf fields. The computed package grade and all request differences/errors remain in that report. It does not assert real-vendor availability. See the B1 batch report for runner limits and standardization proposals.

## Mock inventory / 模拟库存

Two synthetic IPv4 observables (`192.0.2.240`, `192.0.2.241`) support nonempty dataset reads and explicit `first`/`cursor` paging. Story observables are not preloaded. The package retains its bounded-page contract and marks additional results truncated. Creation remains L2 and irreversible. / 两条非故事目标的合成可观测对象覆盖数据集与显式分页；保留分页截断及不可逆写入限制。
