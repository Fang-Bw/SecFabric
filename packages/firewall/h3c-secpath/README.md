# h3c-secpath

RESTCONF read operations with Basic authentication. All ten reference methods are present. Optional filters are forwarded verbatim. No pagination cursor or complete-inventory claim exists in the reference; configuration datasets retain one native response tree. A 404 is an unsupported endpoint, not an empty successful inventory. No write methods are evidenced.

Facts: `octobus@fe5f59b:services/h3c__secpath#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/firewall/h3c-secpath` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

## R20 配置模型迁移 / Configuration model migration

包版本 0.1.2 → 0.1.3。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-policy` → `policy`；新增标准字段：无，来源仅证明对象身份 / 类别。
- `config-objects` → `address_group`；新增标准字段：无，来源仅证明对象身份 / 类别。
- `config-nat` → `nat`；新增标准字段：`nat_type`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.
