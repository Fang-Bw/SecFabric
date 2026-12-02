# NSFOCUS WAF 6.0.7

SFP package version: `1.0.4`.

The three pinned methods use `/rest/v3/l4acl`. Session authentication obtains `token` and `seceret_key`; every request signs its actual body bytes using the observed SHA-1/MD5 protocol. TLS verification defaults on.

Standard writes accept one IPv4 and manage one enabled any-protocol source-only deny rule named `secfabric-<ip>`. Full native snapshots and exact shape checks reject broadened selectors, allow actions, foreign rules and duplicates. Creates allocate max observed index plus one; a device-side concurrent index conflict fails safely. Rollback restores the original rule fields/index and refuses an index occupied by another rule. Unrelated policies survive. Block rollback uses the persisted create-result policy ID. A replacement with the same selectors but a different ID is preserved and rollback reports drift; missing creation receipts fail closed. Same-ID reuse cannot be excluded without revision metadata.

Raw create requires an explicit complete policy/index; raw delete requires an explicit ID, avoiding the reference wrapper’s broad deletion of all policies sharing an IP. The raw response retains native fields instead of the reference protobuf Value/Struct wrappers. A 403 is never treated as successful deletion. These semantic differences remain in parity reports.

Four HTTP operations represent the three methods: `policy.list` and `policy.get` cover collection and explicit-ID forms of ListBlockedIPs. `blocklist.read` maps only enabled all-protocol, unrestricted-destination, zero-port selectors with single-host masks. Other masks and selector shapes remain in native operations and the config dataset. Device and platform clocks must be aligned; automatic adjustment from a JWT `iat` is not implemented by this package.

Any enabled non-deny policy prevents standard changes because its precedence and overlap cannot be safely inferred. Ownership/allow checks also run for idempotent requests before a write is skipped.

Creation verification also checks its returned policy ID. Unblock rollback creates a new identity even when restoring identical policy fields and index; an older block change cannot delete it.

## M1 mock coverage / M1 模拟覆盖

The catalog uses `waf/nsfocus-waf-v6-0-7-inventory`, a populated variant of the existing protocol fixture. The original mock ID retains its empty or minimal initial state. Inventory targets use reserved documentation addresses or `.test` domains; response-story targets are not preloaded. These fixtures demonstrate package behavior, not real-device verification.

目录使用带合成库存的独立 mock 变体，原 mock 保留空状态或最小初始状态。离线黄金用例与真实执行器测试覆盖读取、分页（适用时）及受控写入；合成对象不代表设备实测证据，也不预置响应故事目标。

## R20 配置模型迁移 / Configuration model migration

包版本 1.0.3 → 1.0.4。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-policy` → `policy`；新增标准字段：`rule_seq`、`rule_action`、`enabled`、`src_addrs`、`dst_addrs`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.
