# 华为云 Web 应用防火墙 / Huawei Cloud Web Application Firewall

包标识 `huaweicloud-waf`，发布版本 `1.0.8`，设备 / API 版本 `unspecified`。本包是独立编写的单层 SFP 包。

Package `huaweicloud-waf` release `1.0.8` provides 44 native operations for device/API version `unspecified`.

## 能力与数据 / Capabilities and datasets

能力 / Capabilities: `allowlist.read`, `blocklist.read`, `network.block_ip`, `network.unblock_ip`, `waf.rule.read`, `waf.site.read`。

数据集 / Datasets: `config-ip-rule`, `config-policy`, `config-site`。

## 使用边界 / Limits

仅管理 secfabric 创建的黑名单规则；真实设备与租户权限未验收，需确认项目、策略及策略生效状态。

Only secfabric-created blacklist rules are managed. Live devices and tenant permissions are not certified; confirm project, policy and policy enforcement.

离线用例使用合成数据，只证明请求与映射契约。未完成真实设备验证的接口不提升验证等级。原生写操作必须通过已声明的受治理能力使用；未绑定写操作不因此开放。批量接口的 ID 按资源与动作组织，HTTP/RPC 路由以操作请求为准。

Offline fixtures verify request and mapping contracts with synthetic data. They do not certify appliance behavior. Only declared governed bindings expose mutations; raw write primitives do not enable arbitrary changes.

产品版本未确认；本包使用 `/v1/{project}/waf` 与 `/v1/{project}/composite-waf` API。来源目录中的数字不作为产品版本。

The cloud service release is unspecified. This package uses the v1 WAF and composite-WAF API families.

## sources

- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/huaweicloud_waf_v39/hw_waf_event.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/huaweicloud_waf_v39/hw_waf_host.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/huaweicloud_waf_v39/hw_waf_overview.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/huaweicloud_waf_v39/hw_waf_policy.yaml` — operation-level `sourceRef` records the method/action.
- `octobus@fe5f59b:services/huawei__waf` — operation-level `sourceRef` records the method/action.

比对限制：签名重算通过，但参考请求与本包请求跨秒时，`x-sdk-date` 不同仍按差异记录；验证级别保守记为实现事实级。

Comparison limit: valid signatures can carry different wall-clock seconds. The strict runner retains the `x-sdk-date` difference, so this release does not claim complete semantic parity.

## R19 gateway signing / 网关签名

[SC-S19](https://support.huaweicloud.com/devg-apisign/api-sign-algorithm-001.html) applies to these API gateway requests independently of the service version. Signing normalizes path segments and query components using RFC 3986, then adds a trailing slash to the canonical URI. The transmitted path is unchanged. Fixed fake-key/time vectors cover both slash forms, empty bodies, Unicode, reserved characters and query encoding. No cloud API was contacted.

网关签名修复适用于本包；不会更改请求路径或据此宣称设备接口全面兼容。已核对的数据集字段标为 `vendor-docs`，包级验证仍保留原等级；其他字段与未核对操作保留原证据。

The files under `tests/parity` describe the historical reference run. Its exact-path signature is superseded by SC-S19; those reports are not evidence of current signature equality. `TestR19HuaweiCanonicalSignatures` and the strict local mocks validate the corrected algorithm.
