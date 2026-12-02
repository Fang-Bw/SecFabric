# 长亭雷池应用防护 / Chaitin SafeLine Application Protection

包标识 `chaitin-safeline-v1-0-0`，发布版本 `1.0.11`，设备 / API 版本 `1.0`。本包是独立编写的单层 SFP 包。

Package `chaitin-safeline-v1-0-0` release `1.0.11` provides 92 native operations for device/API version `1.0`.

## 能力与数据 / Capabilities and datasets

能力 / Capabilities: `blocklist.read`, `device.health`, `network.address_group.add_member`, `network.address_group.read`, `network.address_group.remove_member`, `network.block_ip`, `network.unblock_ip`, `x-chaitin.waf.attack_log.read`。

数据集 / Datasets: `alert-attack-aggregate`, `config-address-group`, `config-detector`, `metric-attack`。

## 使用边界 / Limits

仅已确认并关联阻断策略的托管组用于 IP 封禁；关闭检测器等削弱防护操作不绑定。

IP blocking requires a confirmed managed group enforced by a deny policy. Detector disabling and other protection-weakening operations remain unbound.

离线用例使用合成数据，只证明请求与映射契约。未完成真实设备验证的接口不提升验证等级。原生写操作必须通过已声明的受治理能力使用；未绑定写操作不因此开放。批量接口的 ID 按资源与动作组织，HTTP/RPC 路由以操作请求为准。

Offline fixtures verify request and mapping contracts with synthetic data. They do not certify appliance behavior. Only declared governed bindings expose mutations; raw write primitives do not enable arbitrary changes.

## sources

- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/chaitin_safeline_waf_v1_0_0/chaitin_safeline_waf_api_mutation.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/chaitin_safeline_waf_v1_0_0/chaitin_safeline_waf_api_readonly.yaml` — operation-level `sourceRef` records the method/action.
- `octobus@fe5f59b:services/chaitin__safeline-waf` — operation-level `sourceRef` records the method/action.
- `octobus@fe5f59bf46f12ee24e945864a37cf91c757b4aa6:services/chaitin__safeline-waf` — operation-level `sourceRef` records the method/action.

## R20 配置模型迁移 / Configuration model migration

包版本 1.0.9 → 1.0.10。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-address-group` → `address_group`；新增标准字段：`members`。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.

## 告警等级证据 / Alert severity evidence (R28b)

`alert-attack-aggregate` 使用 `GET /api/DetectLogAggregateView`。
[`attack.aggregate` 操作](operations/merged-001.yaml) 与
[`merged-001-004` 夹具](tests/cases/merged-001.yaml) 未证明该聚合响应的等级字段。
长亭公开的 [Syslog 说明](https://bbs.chaitin.cn/topic/97) 描述了攻击日志
`risk_level` 的 `high`、`medium`、`low`、`none`、`unknown`，但 Syslog 字段
不能证明该聚合 API 也提供相同字段和语义。本包不把 Syslog 枚举直接套到聚合响应。

| 目标响应条件 / Target response condition | 归一化等级 / Normalized severity |
|---|---|
| 聚合接口尚无已证实的等级字段 / No verified aggregate severity field | 未映射（空） / Unmapped (empty) |
| 缺失或未证实字段/值 / Missing or unverified fields/values | 保持为空 / Remain empty |

这是目标接口证据待补，不是“厂商不提供告警等级”。按等级写的派单规则不会命中，
建议按 `alert_name` / `vendor_type`（攻击类型）写规则。mock 不添加未经目标接口
证实的等级字段。`tests/cases/r28b-severity.yaml` 覆盖缺失字段与故意注入的未知
扩展；扩展只是负向测试，不是厂商响应证据。

SafeLine documents severity for Syslog, but the target aggregate API's field
contract remains unverified. This dataset leaves severity empty, so
severity-based dispatch rules do not match. Use `alert_name` / `vendor_type`
until aggregate-response evidence is available. The demo mock does not
invent that field; the negative test extension is not vendor evidence.
