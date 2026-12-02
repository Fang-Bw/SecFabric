# Api7 ENTERPRISE 3.10.2

Native SFP authored independently from interface facts at `octobus@fe5f59b:services/api7__enterprise_v3-10-2`. No upstream source, protobuf or fixtures are included.

36 HTTP operations; 3 current-state configuration datasets. All readonly interfaces are confirmed. Collection time is `event_time`; source dates remain in attributes.

Use `tests/smoke.json` for the matching local simulator. Fake credentials are test-only. Run `secfabric pkg validate` and `secfabric pkg test` on this directory.

The isolated reference run establishes `octobus-request` for mapped operations; complete output projections remain different. A passing offline fixture does not establish vendor compatibility. Generic writes remain unbound when they can change routing, credentials, DNS, or protection. See the B5 gateway report for method and parameter limitations.

The six credential-bearing readonly operations are hidden. Dynamic labels query keys and non-JSON audit export responses remain unsupported; see tests/unsupported-variants.json. Only API-key authentication is selected. All eight generic creates remain unbound. Fixtures now explicitly bind the required `api7_base_url`. All 29 callable RPCs reach the isolated recorder and have matching requests; the six hidden credential operations and the text/binary export remain unavailable. R13g request-body encoding does not add response decoding for these export formats.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.

Pagination follows page length until a short page, empty page or collection limit. Vendor counters remain unchanged in `result.data`, including nested `data.count` and `pagination.total`; no absent counter is presented as a proven zero or used to end collection. `result.total` is not mapped because the available envelopes do not consistently contain a count.

## R20 配置模型迁移 / Configuration model migration

包版本 0.1.2 → 0.1.3。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-global_rules` → `policy`；新增标准字段：无，来源仅证明对象身份 / 类别。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.
