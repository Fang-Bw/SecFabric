# TheHive Cortex

This optional Apache-2.0 SFP package is independently authored from protocol facts in `octobus@fe5f59b:services/thehive__cortex`. It contains no reference implementation, proto text or reference documentation. It is not live-device certification. Every native operation records its exact method sourceRef.

## Setup

Use `base_url` for the intended device origin. Configure only the credentials declared by `connector.yaml`; all fixtures use conspicuously fake values. TLS verification is enabled. Probe calls are read-only. No story IP/domain is preinstalled in the simulator.

## Coverage and governance

Read surface: analyzers.list, analyzers.by_type, jobs.list, jobs.report, jobs.status.

x-thehive.observable.analyze creates an upstream analysis job and is irreversible L2.

Unbound mutation matrix: No additional write method is present.

Native operation inputs preserve analyzer payload parameters, TLP and message through the observable object. The raw status operation addresses one job; callers can repeat it for multiple IDs instead of pretending there is a batch upstream endpoint. Job inventory normalizes only ip/domain/url/hash values, using collection time and preserving native status without inventing a reputation verdict. Other job types remain in raw data.

State datasets use collection time (`event_time: now`), with no event-window pushdown. CrowdSec alerts retain occurrence time. Unknown vendor facts are not mapped to inferred severity or reputation. Raw JSON is retained by operation responses, subject to the executor's secret redaction.

## Verification

Run `secfabric pkg validate packages/intel/thehive-cortex` and `secfabric pkg test packages/intel/thehive-cortex`. Tests cover exact requests, normalized rows, API errors and governed mutations. The independent mock is registered by `internal/mock/registry_b1-intel.go` and can be started with `secfabric mock intel/thehive-cortex --listen 127.0.0.1:0`.

`tests/parity/report.json` is actual local-reference evidence. Output differences are retained: native JSON is intentionally preserved while the reference projects/wraps protobuf fields. The computed package grade and all request differences/errors remain in that report. It does not assert real-vendor availability. See the B1 batch report for runner limits and standardization proposals.

## Mock inventory / 模拟库存

The simulator has two completed synthetic domain jobs. The offline capability sample uses the registered `synthetic-analyzer`; unknown analyzer IDs still return 404. Explicit ranges return separate records, and new analysis jobs remain queryable. Submitting analysis remains L2 and irreversible. / 预置两条已完成的域名任务，样例分析器 ID 与模拟注册一致；未知 ID 仍报错，创建后的任务可查询，保留不可逆限制。
