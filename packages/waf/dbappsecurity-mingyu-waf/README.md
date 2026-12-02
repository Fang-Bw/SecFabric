# DBAppSecurity Mingyu WAF

Nine native methods follow the pinned reference paths and request fields. Login uses the advertised public key and RSA PKCS#1 v1.5. TLS verification defaults on.

Standard block/unblock manages only one permanent, enabled, all-sites source-IP deny rule with a `secfabric-<ip>` name and `secfabric:managed` description. Full native snapshots preserve every rule field. Any allow rules, duplicate target rules or noncanonical target rule prevents mutation. Unrelated rules remain unchanged. Readbacks, ownership checks and reverse operations accompany each write. Block rollback requires the persisted `_pk` returned by its create request and matching fresh readback; a later same-IP rule with a different ID is preserved and rollback fails with drift. Missing creation receipts fail closed. Same-ID reuse or unobserved same-ID changes cannot be ruled out without revision metadata.

Create/update/delete allow rules and arbitrary rule updates remain unbound raw mutations because they can change inspection scope. Read fields retain upstream names. No appliance compatibility claim is made.

`blocklist.read` and `allowlist.read` map only enabled permanent all-site rules composed of non-negated source-IP exact matches; conditional, timed, destination-IP or site-scoped rules remain available in raw list operations. This avoids representing a conditional rule as an unconditional IP response state.

Ownership and allow-rule checks run even when an idempotent request would skip its mutation.

Creation verification checks the returned ID against readback, so a missing or mismatched receipt cannot be reported as a verified reversible write. An unblock rollback recreates a new rule ID; the older block change has no authority to delete that replacement.

## M1 mock coverage / M1 模拟覆盖

The catalog uses `waf/dbappsecurity-mingyu-waf-inventory`, a populated variant of the existing protocol fixture. The original mock ID retains its empty or minimal initial state. Inventory targets use reserved documentation addresses or `.test` domains; response-story targets are not preloaded. These fixtures demonstrate package behavior, not real-device verification.

目录使用带合成库存的独立 mock 变体，原 mock 保留空状态或最小初始状态。离线黄金用例与真实执行器测试覆盖读取、分页（适用时）及受控写入；合成对象不代表设备实测证据，也不预置响应故事目标。

The default inventory keeps the allowlist empty because the existing mutation guard requires it. `waf/dbappsecurity-mingyu-waf-allowlist` supplies two readable allows and demonstrates that the same guard rejects mutations. The single-fixture audit therefore reports `allowlist.read` as an expected empty result; the separate scenario is covered by `TestM1MingyuAllowlistRefusesWrites`.

默认库存保留空白名单以满足既有写护栏；独立 allowlist 变体覆盖非空白名单读取及写入拒绝。审计器每项均从同一初始状态启动，因此该空结果需要由合并方登记为预期不适用。

## R20 配置模型迁移 / Configuration model migration

包版本 1.0.2 → 1.0.3。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-site` → `waf_site`；新增标准字段：`enabled`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.
