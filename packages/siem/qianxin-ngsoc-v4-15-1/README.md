# 奇安信安全运营中心 / Qi-An-Xin NGSOC

包标识 `qianxin-ngsoc-v4-15-1`，发布版本 `1.0.9`，设备 / API 版本 `4.15.1`。本包是独立编写的单层 SFP 包。

Package `qianxin-ngsoc-v4-15-1` release `1.0.9` provides 35 native operations for device/API version `4.15.1`.

## 能力与数据 / Capabilities and datasets

能力 / Capabilities: `device.health`。

数据集 / Datasets: 无；尚无足够字段证据 / none; response field evidence is insufficient。

**待补充（需求方 2026-10-11 确认暂不做） / Pending**：告警、工单（映射 `incident`）、资产、风险、漏洞等数据集。现有参考资料尚无记录字段事实，需取得厂商 NGSOC 4.15.1 API 手册或真机响应样本后再补；在此之前可通过原始操作查询。 Alert, ticket (incident), asset, risk and vulnerability datasets require the vendor API manual or real-device response samples; raw operations remain available meanwhile.

## 使用边界 / Limits

无归一数据集：固定 handler 未解析记录字段。二进制与 SSE 操作隐藏。

No normalized datasets: pinned handler does not parse record fields. Binary/SSE operations are hidden.

离线用例使用合成数据，只证明请求与映射契约。未完成真实设备验证的接口不提升验证等级。原生写操作必须通过已声明的受治理能力使用；未绑定写操作不因此开放。批量接口的 ID 按资源与动作组织，HTTP/RPC 路由以操作请求为准。

Offline fixtures verify request and mapping contracts with synthetic data. They do not certify appliance behavior. Only declared governed bindings expose mutations; raw write primitives do not enable arbitrary changes.

## sources

- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/ngsoc_v4_15_1/ngsoc_alarms.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/ngsoc_v4_15_1/ngsoc_assets.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/ngsoc_v4_15_1/ngsoc_bigscreens.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/ngsoc_v4_15_1/ngsoc_risks.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/ngsoc_v4_15_1/ngsoc_storage.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/ngsoc_v4_15_1/ngsoc_users.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/ngsoc_v4_15_1/ngsoc_vuls.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/ngsoc_v4_15_1/ngsoc_workorders.yaml` — operation-level `sourceRef` records the method/action.
