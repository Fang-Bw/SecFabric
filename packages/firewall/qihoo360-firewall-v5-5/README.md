# 360 防火墙 / 360 Firewall

包标识 `qihoo360-firewall-v5-5`，发布版本 `1.0.7`，设备 / API 版本 `V5.5R605P000B20240625`。本包是独立编写的单层 SFP 包。

Package `qihoo360-firewall-v5-5` release `1.0.7` provides 482 native operations for device/API version `V5.5R605P000B20240625`.

## 能力与数据 / Capabilities and datasets

能力 / Capabilities: 无；仅提供原生操作 / none; native operations only。

数据集 / Datasets: 无；尚无足够字段证据 / none; response field evidence is insufficient。

## 使用边界 / Limits

先核实目标设备权限与接口兼容性。

Review target permissions and API compatibility before use.

离线用例使用合成数据，只证明请求与映射契约。未完成真实设备验证的接口不提升验证等级。原生写操作必须通过已声明的受治理能力使用；未绑定写操作不因此开放。批量接口的 ID 按资源与动作组织，HTTP/RPC 路由以操作请求为准。

Offline fixtures verify request and mapping contracts with synthetic data. They do not certify appliance behavior. Only declared governed bindings expose mutations; raw write primitives do not enable arbitrary changes.

## sources

- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/360_fw_v5_5/360_fw_api_mutation.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/360_fw_v5_5/360_fw_api_readonly.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/360_fw_v5_5/360_fw_auth_security.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/360_fw_v5_5/360_fw_network.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/360_fw_v5_5/360_fw_objects.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/360_fw_v5_5/360_fw_observability.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/360_fw_v5_5/360_fw_policy.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/360_fw_v5_5/360_fw_system.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/360_fw_v5_5/360_fw_vpn_bgp.yaml` — operation-level `sourceRef` records the method/action.

## 本地 mock / Local mock

`catalog.mock` 对应独立注册的模拟器，支持现有只读 probe 与以下代表性读取：

- `addressgroup.get`
- `addressobj.get`

认证、方法和路径沿用包中的接口事实；响应对象为我方合成数据，资源字段与外层集合形状仅用于原始透传测试，不作为厂商响应字段证据，不新增标准数据集或能力映射。未列出的原始接口返回明确错误；不预置故事 IP，不模拟未绑定写能力。

The independent simulator supports the existing read-only probe and the reads listed above. Authentication, methods and paths follow the package contracts. Resource fields and collection shapes are synthetic raw passthrough fixtures, not appliance field evidence. Other raw routes return errors. No story targets or governed write bindings are introduced.
