# 深信服 AF 8.0.48 / Sangfor AF 8.0.48

包版本 / Package: `1.0.11` · 产品版本 / Firmware: `8.0.48`

AF 固件线独立维护；配置设备地址和会话凭据，TLS 校验默认开启。名册、地址组、策略及会话字段仅在已有接口证据时映射。

AF firmware lines remain independent. Configure the API origin and session credentials; TLS verification defaults on. List, address-group, policy and session fields are mapped only where interface evidence exists.

托管对象写入需要显式确认接口与所有权，现场应核验对应固件。跨固件来源保留在每个操作的 sourceRef 中；不同请求包装、分页和会话终止行为不视为等价。未绑定的写接口只提供原生操作，不隐含安全回滚。

Managed-object writes require explicit interface and ownership confirmation for the target firmware. Per-operation sourceRef records cross-firmware evidence. Different envelopes, pagination and session termination are not treated as equivalent. Unbound native writes carry no implied safe-rollback promise.

提供 40 个操作、4 个数据集、12 个能力绑定。 / 40 operations, 4 datasets, 12 capability bindings.

| 数据集 / Dataset |
| --- |
| `config-address-group` |
| `config-blacklist` |
| `config-policy` |
| `event-network-session` |

| 能力 / Capability |
| --- |
| `allowlist.read` |
| `blocklist.read` |
| `device.health` |
| `network.address_group.add_member` |
| `network.address_group.read` |
| `network.address_group.remove_member` |
| `network.block_ip` |
| `network.policy.read` |
| `network.session.block` |
| `network.unblock_ip` |
| `x-sangfor.block_time.read` |
| `x-sangfor.policy_details.read` |

离线用例和自有 mock 验证协议行为，未做设备实测。实际参考运行及差异见 `tests/parity/report.json`（如提供）。
Offline fixtures and independent mocks exercise protocol behavior. There is no appliance certification. See `tests/parity/report.json`, when supplied, for actual reference results.

```sh
secfabric pkg validate packages/firewall/sangfor-af-v8-0-48
secfabric pkg test packages/firewall/sangfor-af-v8-0-48
```

接口来源坐标 / Interface evidence:

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/sangfor_af_v8_0_48`

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/sangfor_af_v8_0_85`

- sourceRef: `octobus@fe5f59b:services/sangfor__af_v8-0-35r1`

- sourceRef: `octobus@fe5f59b:services/sangfor__fw_v8-0-95`

## M1 mock coverage / M1 模拟覆盖

The catalog uses `firewall/sangfor-af-v8-0-48-inventory`, a populated variant of the existing protocol fixture. The original mock ID retains its empty or minimal initial state. Inventory targets use reserved documentation addresses or `.test` domains; response-story targets are not preloaded. These fixtures demonstrate package behavior, not real-device verification.

目录使用带合成库存的独立 mock 变体，原 mock 保留空状态或最小初始状态。离线黄金用例与真实执行器测试覆盖读取、分页（适用时）及受控写入；合成对象不代表设备实测证据，也不预置响应故事目标。

## R20 配置模型迁移 / Configuration model migration

包版本 1.0.10 → 1.0.11。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-policy` → `policy`；新增标准字段：`src_zones`、`dst_zones`。
- `config-address-group` → `address_group`；新增标准字段：`members`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.
