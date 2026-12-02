# prometheus-alertmanager-v0-27-0

Native, read-only SFP package for prometheus__alertmanager_0-27-0. All 6 reference methods are declared and classified. Authentication: Bearer token.

The connector bounds requests to 4 MiB, 10 seconds, 2 concurrent calls and 20 requests per second. Datasets are bounded to 5,000 rows and 20 seconds. Configuration records use collection time and retain observed creation/update times separately. Metrics and alerts retain source occurrence times.

Verification is recorded in `tests/parity/report.json`; the published manifest reflects the achieved evidence level. Offline and mock checks do not certify an appliance. Independently authored parity fixtures preserve native outputs; reference protobuf projections may differ.

No write methods exist in the pinned service, so no mutation capabilities or simulated rollback are introduced.

The `alerts` dataset maps occurrence time from `startsAt`; `silences` and `receivers` are current configuration. Optional `active`, `silenced` and `inhibited` inputs are omitted when not specified, preserving native API defaults. The reference RPC materializes omitted booleans as false. Both omitted-input and explicit-filter parity cases are retained; this difference prevents a request-equivalence claim. No silence creation or deletion exists in the pinned reference service.

Offline checks: `secfabric pkg validate packages/siem/prometheus-alertmanager-v0-27-0` and `secfabric pkg test packages/siem/prometheus-alertmanager-v0-27-0`. Browser/mock inputs are in `tests/smoke.json`; `$credential` is replaced by the local mock credential.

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
