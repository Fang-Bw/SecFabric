# 深信服 EDR session API / Sangfor EDR session API

包版本 / Package: `1.0.5` · 产品版本 / Firmware: `unspecified`

EDR 会话接口，固件版本未确认。配置现有会话 Cookie 和 login_token；两者必须匹配。此包不执行交互式登录、验证码或会话续期。

This EDR session API has no confirmed firmware version. Supply a matching existing cookie and login token. Interactive login, challenges and session renewal are outside its contract.

advanced-warnings 与 advanced-incidents 提供 alert/other。事件时间取 foundTime；缺失时间会导致映射失败。事件查询按毫秒下推时间，警告查询在本地过滤时间；pageNo/pageLimit 分页最多 100 页、5,000 行。仪表盘、分类和分区只提供原生读取，无主机或指标字段映射。

The two threat datasets use foundTime as occurrence time and reject missing timestamps. Incident windows are sent in milliseconds; warning windows are filtered locally. pageNo/pageLimit retrieval stops at 100 pages or 5,000 rows. Dashboard, classification and zone calls remain raw reads.

提供 14 个操作、2 个数据集、0 个能力绑定。 / 14 operations, 2 datasets, 0 capability bindings.

| 数据集 / Dataset |
| --- |
| `advanced-incidents` |
| `advanced-warnings` |

| 能力 / Capability |
| --- |
| 无 / None |

离线用例和自有 mock 验证协议行为，未做设备实测。实际参考运行及差异见 `tests/parity/report.json`（如提供）。
Offline fixtures and independent mocks exercise protocol behavior. There is no appliance certification. See `tests/parity/report.json`, when supplied, for actual reference results.

```sh
secfabric pkg validate packages/edr/sangfor-edr
secfabric pkg test packages/edr/sangfor-edr
```

接口来源坐标 / Interface evidence:

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/sangfor_edr_asset_inventory.yaml`

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/sangfor_edr_webcli`

## 等级刻度待核实 / Severity scale pending verification

`advanced-incidents` 与 `advanced-warnings` 的历史映射直接返回 `threatLevel`。
既有 `operations/merged-001.yaml` 的 `threat_levels` 查询默认值为
`[5, 4, 3, 2, 1]`，夹具仅覆盖原值 3 / 4，不能证明它们对应平台 0–4 的严重程度。
[官方 EDR 3.5.26 用户手册](https://www.sangfor.com.cn/download/product/helpdoc/EDR/EDR_V3.5.26.pdf)
说明了界面威胁等级，但没有提供此会话接口 `threatLevel` 的数值映射表；本包固件
版本也尚未确认。缺失值继续为空，已有数值透传保留，本轮不猜测重排或增删等级。
在取得该接口的枚举定义前，按等级的跨厂商派单可能误判，建议按告警名称或类型派单。

Both alert datasets historically pass through the vendor `threatLevel`. The
operation definitions request values 1–5 and fixtures only demonstrate 3 and 4;
these do not establish correspondence with the platform's 0–4 scale. The linked
official user manual describes UI grades but supplies no numeric contract for
this session API, whose firmware version is unspecified. Missing values remain
empty and the existing numeric pass-through is retained pending evidence. Use
alert name or type rules until the vendor enumeration is verified; cross-vendor
severity thresholds may otherwise misclassify these alerts.
