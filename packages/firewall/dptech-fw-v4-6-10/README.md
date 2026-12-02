# dptech-fw-v4-6-10

SFP package version: `1.0.4`.

原生 Apache-2.0 包。仅使用 `octobus@fe5f59b:services/dptech__fw_v4-6-10` 的接口事实，未包含参考代码或文字。

认证为 HTTP Basic。API 固定 IPv4、PublicSystem；地址组使用逗号分隔的 IPv4/CIDR 字符串。写绑定只允许配置中的 secfabric- 专用组、固定托管描述及 /32 成员；拒绝排除项和未知字段。必须确认该组已被拒绝策略引用。安全策略创建/覆盖/删除及即时生效开关保留原始操作，不绑定标准写能力。空成员列表由同版本自带上游模拟器的更新结构支持；参考 RPC 对非空输入的要求不被当成设备语义。

验证：`secfabric pkg test packages/firewall/dptech-fw-v4-6-10`。参考比对：设置本机登记的只读检出与专用编译器后，执行 `GOTOOLCHAIN=local go run ./tools/octobus-parity packages/firewall/dptech-fw-v4-6-10`。比对报告不代表实体设备认证。

## M2 mock 验证

独立 mock 的托管组含两个中立合成成员（198.51.100.241 / 198.51.100.242），故事目标保持不存在。M2 用例先实际添加目标，再执行解除 / 删除成员、校验与真实回滚，并检查 PUT 请求计数和恢复状态。按名称读取组或策略以及全局过滤状态属于单对象查询，不为凑行数改变接口或映射；通用审计没有前置写入，解除类空初态跳过项需合并方登记。

## R20 配置模型迁移 / Configuration model migration

包版本 1.0.3 → 1.0.4。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-policy` → `policy`；新增标准字段：`rule_action`、`src_addrs`。
- `config-address-group` → `address_group`；新增标准字段：`members`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.

R26 1.0.5: offline fixtures now require no compensation reads after local pre-write validation rejects a mutation; device protocol definitions are unchanged. / 本版本修正黄金用例：本地写入前校验拒绝时不执行补偿查询，设备协议定义不变。
