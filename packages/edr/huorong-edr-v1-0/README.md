# 火绒终端防护 / Huorong Endpoint Protection

包标识 `huorong-edr-v1-0`，发布版本 `1.0.9`，设备 / API 版本 `1.0`。本包是独立编写的单层 SFP 包。

Package `huorong-edr-v1-0` release `1.0.9` provides 18 native operations for device/API version `1.0`.

## 能力与数据 / Capabilities and datasets

能力 / Capabilities: `endpoint.scan`, `host.isolate`, `host.release`, `x-huorong.client_details.read`, `x-huorong.online_macs.read`。

数据集 / Datasets: `asset-high-risk-host`, `asset-host`, `config-group`, `metric-virus-events`。

## 使用边界 / Limits

1.0 与参考 2.0.19.3 兼容性未证明；无任务结果查询 / 取消方法，三个任务能力均 L2、不可自动回滚。

Compatibility between 1.0 and reference 2.0.19.3 is unproven. No task result/cancel method is established; all three task capabilities require L2 and have no automatic rollback.

离线用例使用合成数据，只证明请求与映射契约。未完成真实设备验证的接口不提升验证等级。原生写操作必须通过已声明的受治理能力使用；未绑定写操作不因此开放。批量接口的 ID 按资源与动作组织，HTTP/RPC 路由以操作请求为准。

Offline fixtures verify request and mapping contracts with synthetic data. They do not certify appliance behavior. Only declared governed bindings expose mutations; raw write primitives do not enable arbitrary changes.

## sources

- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/huorong_edr_v1_0/huorong_clnts.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/huorong_edr_v1_0/huorong_group.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/huorong_edr_v1_0/huorong_task.yaml` — operation-level `sourceRef` records the method/action.
- `octobus@fe5f59b:services/huorong__endpoint-security-management-system_v2-0-19-3` — operation-level `sourceRef` records the method/action.
- `octobus@fe5f59bf46f12ee24e945864a37cf91c757b4aa6:services/huorong__endpoint-security-management-system_v2-0-19-3` — operation-level `sourceRef` records the method/action.
