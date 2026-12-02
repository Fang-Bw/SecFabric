# prometheus-prometheus-v3-0-1

Native, read-only SFP package for prometheus__prometheus_3-0-1. All 15 reference methods are declared and classified. Authentication: Bearer token.

The connector bounds requests to 4 MiB, 10 seconds, 2 concurrent calls and 20 requests per second. Datasets are bounded to 5,000 rows and 20 seconds. Configuration records use collection time and retain observed creation/update times separately. Metrics and alerts retain source occurrence times.

Verification is recorded in `tests/parity/report.json`; the published manifest reflects the achieved evidence level. Offline and mock checks do not certify an appliance. Independently authored parity fixtures preserve native outputs; reference protobuf projections may differ.

Prometheus metric collection expects instant-vector samples; range matrices, scalar and histogram results remain raw operations. Configure `promql` for the desired expression. No metric unit or severity is invented.

No write methods exist in the pinned service, so no mutation capabilities or simulated rollback are introduced.

Generic metric names and dimensions use `x-prometheus.metric`: the standard metric dictionary currently has only four fixed names and no generic subtype. The native sample timestamp is preserved, including fractional seconds. Units, severity and traffic/QPS classifications are not inferred. The other datasets are `alert` and current `config`. The historical release has reference request-equivalence evidence for all 15 operations; it has not been rerun for the manual corrections in 0.1.3 or the severity mapping in 0.1.4. Complete outputs differ because this package retains native HTTP JSON while the reference projects fields through protobuf; the verification grade is `octobus-request`, not full output parity or appliance certification.

Offline checks: `secfabric pkg validate packages/siem/prometheus-prometheus-v3-0-1` and `secfabric pkg test packages/siem/prometheus-prometheus-v3-0-1`. Browser/mock inputs are in `tests/smoke.json`; `$credential` is replaced by the local mock credential.

## Float sample boundary / 浮点样本边界 (0.1.3)

The `samples` dataset includes only instant-vector records containing `value`. Native histogram records are skipped: a histogram-only query returns zero sample rows, and a mixed query returns only float samples. Bucket counts and sums are never converted into sample values. Use raw `query.instant` for the complete vector, or `query.range` for complete matrices, including `histogram` / `histograms`. Range results are not flattened into this dataset. This limitation follows the v3.0.1 API facts in R18 `OS-S25`; it does not indicate that a histogram-only query matched no series.

`samples` 只收包含 `value` 的即时向量记录。纯直方图查询返回零条数值样本，混合查询只返回浮点部分；桶和计数不会硬转为样本值。需完整结果时使用原始 `query.instant` 或 `query.range`，其中保留 `histogram` / `histograms`。范围矩阵不展开到样本数据集。零条数值样本不表示没有直方图序列。

The optional input `scrape_pool` sends the documented `scrapePool` query key for `targets.list`. 目标筛选输入仍为 `scrape_pool`，实际请求键为 `scrapePool`。本补丁只将上述核对过的字段来源改为 `vendor-docs`，包级验证等级保留原值。

## Alert severity normalization (R28b)

The `alerts` dataset reads `labels.severity`. Prometheus alert labels are user-defined, so the package recognizes only these exact, case-sensitive values; this is a package normalization policy, not a universal Prometheus severity vocabulary.

| Native `labels.severity` | Platform `severity` |
|---|---|
| `warning` | `2` (medium) |
| `critical` | `4` (critical) |
| Other values (including `page`), missing, empty, null or non-string | `null` |

Unknown values are retained in the raw record. Rows with `severity: null` do not match numeric severity rules; use alert names/types or configure a recognized label when appropriate. Severity is never inferred from alert names or firing state.

Sources: the existing `tests/cases/datasets.yaml` fixture has `labels.severity: warning`; the official [alerting rules documentation](https://prometheus.io/docs/prometheus/latest/configuration/alerting_rules/) describes custom labels, and [Alertmanager matcher examples](https://prometheus.io/docs/alerting/latest/configuration/#composition-of-matchers) use `warning` and `critical`. The numeric mapping follows the platform scale; the source documents do not prescribe these platform numbers. `tests/cases/severity.yaml` covers both recognized labels and unknown/missing/invalid values. The existing demo mock already provides the native `warning` label, and its executor test checks the normalized value.

This patch does not rerun or alter historical parity evidence. The dataset's existing provenance remains recorded; the severity facts above add public-document evidence without claiming live-device verification.
