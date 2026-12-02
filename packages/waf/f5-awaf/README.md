# F5 Advanced WAF

All seven pinned RPC methods are represented by native HTTP operations; the reference multi-request IP methods are deliberately split into policy/read/mutation/apply steps. Password login is a cached session and session operations return status only. No token is returned in API results.

Standard writes require an explicitly confirmed, exclusively secfabric-owned `secfabric-` policy, its configured immutable policy ID, active blocking state, and a single IP. The observed exception read selects only ID, IP and block mode; it does not prove description ownership. Consequently allowlist writes are unbound, and existing `never` exceptions or unexpected fields refuse standard changes. Block rollback uses its persisted creation-receipt ID and fresh selected-field readback. It preserves unrelated entries and rejects a different-ID replacement even when its IP and block mode match. A missing or mismatched create receipt cannot verify successfully; missing rollback receipts fail closed. Same-ID edits to unselected fields remain unobservable.

`SetEnforcementMode` remains unbound because transparent mode weakens inspection. Raw `exception.allow`, `exception.update`, `policy.mode` and session operations remain explicit L2 operations. Apply-policy HTTP failures are surfaced instead of silently ignored. Pagination nextLink is rejected rather than treating a partial policy/exception list as complete. Native outputs and explicit-ID mutation inputs differ from the reference orchestration; see parity evidence.

| Reference method | Native operation(s) |
| --- | --- |
| Login | `session.login`; automatic session login for normal calls |
| BlockIP | `policy.list`, `exception.list`, `exception.block` or raw `exception.update`, `policy.apply` |
| UnblockIP | `exception.list`, `exception.delete`, `policy.apply` |
| AllowIP | `exception.allow` or `exception.update`, `policy.apply`; no standard binding |
| SetEnforcementMode | `policy.mode`, `policy.apply`; no standard binding |
| ListPolicies | `policy.list` |
| Logout | `session.logout` |

The configured policy ID replaces the reference name-lookup orchestration. Governed writes separately verify the ID/name/active/enforcement tuple. The HTTP apply task is checked for request success; the pinned facts contain no asynchronous task-status endpoint, so the adapter does not claim an appliance-side completion receipt beyond subsequent configuration readback.

`network.unblock_ip` is explicitly irreversible and is elevated to L2 with independent approval, no TTL and no rollback. It retains the available selected-field snapshot and verifies that the target is absent. The exception projection cannot snapshot description or other unreturned fields; exclusive-policy confirmation does not establish their values and cannot justify reconstructing an arbitrary existing exception. Readback proves removal, not restorability. `network.block_ip` retains reversible L1 governance because rollback removes only the exact object identified by its own creation receipt.

The mock starts with two synthetic policies and two block/two allow exceptions on documentation-only addresses. The configuration dataset has two-row offline `expect.rows` evidence. Lifecycle tests create the story target through the real binding, verify block rollback and perform an actual unblock while preserving unrelated entries. Unblock rollback remains explicitly unavailable for the native selected-field limitation above.

模拟器预置两条合成策略及各两条黑白名单，策略数据集有两行离线断言。故事目标通过真实封禁建立，测试验证封禁回滚和实际解封，并保留其他条目；解封不伪造回滚。

## R20 配置模型迁移 / Configuration model migration

包版本 1.0.2 → 1.0.3。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-policy` → `policy`；新增标准字段：`enabled`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.
