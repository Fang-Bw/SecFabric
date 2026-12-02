# 奇安信天眼 / Qi-An-Xin SkyEye

包标识 `qianxin-skyeye-v4-0-14-0-sp2`，发布版本 `1.0.7`，设备 / API 版本 `4.0.14.0 SP2`。本包是独立编写的单层 SFP 包。

Package `qianxin-skyeye-v4-0-14-0-sp2` release `1.0.7` provides 9 native operations for device/API version `4.0.14.0 SP2`.

## 能力与数据 / Capabilities and datasets

能力 / Capabilities: `device.health`。

数据集 / Datasets: `alert-detections`。

## 使用边界 / Limits

告警字段跨版本沿用，未经本版本运行验证；需预签发会话与预编码 IP 过滤值，二进制下载隐藏。

Alert fields reused across versions; not runtime-verified on v4. Preissued session and encoded IP filters required; binary downloads hidden.

离线用例使用合成数据，只证明请求与映射契约。未完成真实设备验证的接口不提升验证等级。原生写操作必须通过已声明的受治理能力使用；未绑定写操作不因此开放。批量接口的 ID 按资源与动作组织，HTTP/RPC 路由以操作请求为准。

Offline fixtures verify request and mapping contracts with synthetic data. They do not certify appliance behavior. Only declared governed bindings expose mutations; raw write primitives do not enable arbitrary changes.

## sources

- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/skyeye_v4_0_14_0_SP2/skyeye_alarm_list.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/skyeye_v4_0_14_0_SP2/skyeye_alarm_params.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/skyeye_v4_0_14_0_SP2/skyeye_dashboard_view.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/skyeye_v4_0_14_0_SP2/skyeye_download_alarm_report.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/skyeye_v4_0_14_0_SP2/skyeye_download_pcap.yaml` — operation-level `sourceRef` records the method/action.
- `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/skyeye_v4_0_14_0_SP2/skyeye_download_uploadfile.yaml` — operation-level `sourceRef` records the method/action.

## 告警等级映射 / Alert severity mapping (R28b)

`alert-detections` 保持既有 `hazard_level` 映射。
依据是 [`merged-001-002` 离线用例](tests/cases/merged-001.yaml) 中已采用的字段契约；
该字段沿用已有跨版本证据，仍未完成 v4 真机验证，不新增任何枚举假设。

| `hazard_level` | 归一化 `severity` / Normalized severity |
|---|---|
| `高危` | 3（高危 / high） |
| 其他值（包括数字、未知标签） / Other values, including numbers | `null` |
| 缺失或 `null` / Missing or null | `null`，保留整条告警 / Retain the alert row |

`tests/cases/r28b-severity.yaml` 覆盖高危、未知、缺失与 null；既有演示 mock
已使用 `高危`。本次只修复缺失字段导致告警映射失败的问题，不提升验证等级。

The existing mapping is preserved, with a presence guard so a missing severity
cannot discard the alert. No new enum, appliance validation or reference-run
claim is introduced.
