# fortinet-fw

Native Fortinet address/address-group API. All ten RPCs are represented as HTTP primitives. CreateAddrGroup/AddAddrGroupMember parity includes the separate address creation; group.attach/group.detach accept an explicit complete member snapshot, with the reference pre-read in parity setup. No group write capability is bound: group membership alone does not prove deny policy enforcement, address creation may collide with an existing object, and whole-group replacement is unsafe under concurrent writers. The read capability and state dataset query group_name; a successful group probe requires that existing group. Strict success rejects reference soft-success -23 still-referenced deletes and -5 duplicate creates. Firmware is unspecified. vdom is optional. No all-group inventory is implied.

Facts: `octobus@fe5f59b:services/fortinet__fw#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/firewall/fortinet-fw` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

## M2 mock 验证

Mock 默认保留空地址组集合；先通过 `group.create` 创建配置指定的组，再执行 probe、`config-address-group` 和 `network.address_group.read`。组详情接口按名称返回一个对象，不伪造多行。M2 有状态测试实际建立两个组并分别归一化；通用审计尚无前置 setup，空初态的三项 `not_found` 需要合并方登记。

## R20 配置模型迁移 / Configuration model migration

包版本 0.1.3 → 0.1.4。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-address-group` → `address_group`；新增标准字段：`members`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.
