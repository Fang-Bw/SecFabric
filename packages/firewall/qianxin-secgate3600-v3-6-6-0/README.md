# 奇安信 SecGate3600 / Qi-An-Xin SecGate3600

包标识 `qianxin-secgate3600-v3-6-6-0`，发布版本 `1.0.12`，设备 / API 版本 `3.6.6.0`。本包是独立编写的单层 SFP 包。

Package `qianxin-secgate3600-v3-6-6-0` release `1.0.12` provides 402 native operations for device/API version `3.6.6.0`.

## 能力与数据 / Capabilities and datasets

能力 / Capabilities: `blocklist.read`, `network.block_ip`, `network.policy.read`, `network.unblock_ip`, `device.health`。

数据集 / Datasets: `config-blacklist`, `config-policy`。

## 使用边界 / Limits

仅处理单 IP 和 secfabric 管理的条目；无可信完整地址组读取结构，暂缓 UpdateAddressGroup 绑定。覆盖策略、调整优先级不绑定。

Only individual IPs and secfabric-managed entries are changed. Address-group replacement is deferred without a verified complete read structure. Policy replacement and priority changes remain unbound.

离线用例使用合成数据，只证明请求与映射契约。未完成真实设备验证的接口不提升验证等级。原生写操作必须通过已声明的受治理能力使用；未绑定写操作不因此开放。批量接口的 ID 按资源与动作组织，HTTP/RPC 路由以操作请求为准。

Offline fixtures verify request and mapping contracts with synthetic data. They do not certify appliance behavior. Only declared governed bindings expose mutations; raw write primitives do not enable arbitrary changes.

地址与策略接口来自未标固件版本的参考服务，因共享 `/v1.0/login` 与 token cookie 合并。策略读取兼容已记录的 `data` 与 `body.sec_policy` 响应，保留配置数据集 ID；地址组替换、策略替换和移动仍无通用响应绑定。

Address and policy APIs have unspecified firmware provenance. They share `/v1.0/login` and the token cookie. Policy reads retain the recorded `data` and `body.sec_policy` envelopes; dataset identities are unchanged. Administrative replacements and priority changes remain unbound.

## sources

- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/secgate3600_v3_6_6_0/secgate3600_api_mutation.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/secgate3600_v3_6_6_0/secgate3600_api_readonly.yaml` — operation-level `sourceRef` records the method/action.
- `octobus@fe5f59b:services/qianxin__fw-secgate3600` — operation-level `sourceRef` records the method/action.
- `octobus@fe5f59b:services/qianxin__fw-secgate3600-policy` — operation-level `sourceRef` records the method/action.
- `octobus@fe5f59b:services/qianxin__fw-secgate3600_v3-6-6` — operation-level `sourceRef` records the method/action.
- `octobus@fe5f59bf46f12ee24e945864a37cf91c757b4aa6:services/qianxin__fw-secgate3600-policy` — operation-level `sourceRef` records the method/action.
- `octobus@fe5f59bf46f12ee24e945864a37cf91c757b4aa6:services/qianxin__fw-secgate3600_v3-6-6` — operation-level `sourceRef` records the method/action.

## M1 mock coverage / M1 模拟覆盖

The catalog retains the stable `firewall/qianxin-secgate3600-v3-6-6-0` demo identity with populated inventory. The batch registry selects its populated builder; the original vendor constructor still provides an empty or minimal fixture for direct protocol tests. Inventory targets use reserved documentation addresses or `.test` domains; response-story targets are not preloaded. These fixtures demonstrate package behavior, not real-device verification.

目录保留原有演示身份，由本批次注册带合成库存的构造器；原厂商构造器仍为直接协议测试提供空状态或最小初始状态。离线黄金用例与真实执行器测试覆盖读取、分页（适用时）及受控写入；合成对象不代表设备实测证据，也不预置响应故事目标。

## R20 配置模型迁移 / Configuration model migration

包版本 1.0.11 → 1.0.12。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-policy` → `policy`；新增标准字段：`rule_action`、`src_zones`、`dst_zones`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.
