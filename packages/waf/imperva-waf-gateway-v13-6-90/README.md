# imperva-waf-gateway-v13-6-90

Four reference RPCs decomposed into twelve native HTTP operations. Version is fixed to v13.6.90 interface facts. Basic-auth login returns an opaque Cookie string; it is applied only within the session. IP groups are configuration, not proof that traffic is blocked. The reference BlockIP additionally discovers all web services and creates/changes a global block policy; these primitives are exposed but unbound because that broad policy scope is unsafe for automatic response. Group membership writes likewise need policy/ownership evidence before a governed capability can be added. No fabricated rollback, TTL or blocklist.read. Parity deliberately records the decomposed-versus-compound sequence difference. The configured base_url must include its actual management port; no default 8083 is contacted.

Facts: `octobus@fe5f59b:services/imperva__waf-gateway_v13-6-90#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/imperva-waf-gateway-v13-6-90` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

The mock provides the configured `secfabric-managed` group with two documentation-only synthetic members. `config-ip-group` intentionally remains one configuration row containing the complete group, matching the single-object read and `maxRows: 1`; member counts do not become fabricated group rows. Offline `expect.rows` checks both members. Health output preserves the native version response in `raw`.

模拟器预置托管组及两个合成成员；单组读取仍映射为一行完整配置对象，离线断言覆盖两个成员，不把成员伪装成多条组记录。健康能力保留实际版本响应。

## R20 配置模型迁移 / Configuration model migration

包版本 0.1.3 → 0.1.4。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-ip-group` → `address_group`；新增标准字段：`members`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.
