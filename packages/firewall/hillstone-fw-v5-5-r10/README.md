# hillstone-fw-v5-5-r10

原生 Apache-2.0 包。仅使用 `octobus@fe5f59b:services/hillstone__fw_v5-5-r10` 的接口事实，未包含参考代码或文字。

R4 登录使用 ifVsysId/vrId；R6 登录使用 encodeUserName/encodePassword；R10 路径为 /rest/api。Cookie 含 fromrootvsys、role、vsysId、token、username、lang。查询按名称；不声称全局地址组清单。

仅允许 secfabric- 前缀且与 managed_group 完全相同的专用组；封禁还要求 block_group_enforced。拒绝复杂范围、嵌套对象、未知组字段与非 /32 成员，避免覆盖未识别配置。空组回滚依据同版本 mock 的全量更新行为；参考 R10 RPC 对空输入的额外限制与输出包装差异单独保留。

验证：`secfabric pkg test packages/firewall/hillstone-fw-v5-5-r10`。参考比对：设置本机登记的只读检出与专用编译器后，执行 `GOTOOLCHAIN=local go run ./tools/octobus-parity packages/firewall/hillstone-fw-v5-5-r10`。比对报告不代表实体设备认证。

## M2 mock 验证

独立 mock 的托管组含两个中立合成成员（198.51.100.241 / 198.51.100.242），故事目标保持不存在。M2 用例先实际添加目标，再执行解除 / 删除成员、校验与真实回滚，并检查 PUT 请求计数和恢复状态。按名称读取组或策略以及全局过滤状态属于单对象查询，不为凑行数改变接口或映射；通用审计没有前置写入，解除类空初态跳过项需合并方登记。

## R20 配置模型迁移 / Configuration model migration

包版本 1.0.2 → 1.0.3。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-address-group` → `address_group`；新增标准字段：`members`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.

R26 1.0.4: offline fixtures now require no compensation reads after local pre-write validation rejects a mutation; device protocol definitions are unchanged. / 本版本修正黄金用例：本地写入前校验拒绝时不执行补偿查询，设备协议定义不变。
