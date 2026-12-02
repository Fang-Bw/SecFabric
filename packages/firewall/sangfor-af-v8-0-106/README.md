# 深信服 AF 8.0.106 / Sangfor AF 8.0.106

包版本 / Package: `1.0.5` · 产品版本 / Firmware: `8.0.106`

AF 8.0.106 通过 name/password 登录并使用 token Cookie。只读探针读取固件信息。告警配置、通知、消息、排行、接口与网络读取保持原生响应。

AF 8.0.106 authenticates with name/password and a token cookie. The read-only probe retrieves firmware information. Alarm settings, notifications, messages, rankings, interfaces and network reads retain native responses.

资料没有确立告警记录和运行指标字段，因此不生成告警、指标数据集或设备状态能力。变更均为原生 L2，无所有权及回滚保证。与 35R1 的接口比对只说明重叠请求，不证明 8.0.106 真机兼容。

Evidence does not establish alarm-record or runtime-metric fields, so these reads do not become datasets or device-status capabilities. Mutations are native L2 with no ownership or rollback guarantee. Comparison with 35R1 covers overlapping requests only, not appliance compatibility.

提供 60 个操作、0 个数据集、0 个能力绑定。 / 60 operations, 0 datasets, 0 capability bindings.

| 数据集 / Dataset |
| --- |
| 无 / None |

| 能力 / Capability |
| --- |
| 无 / None |

离线用例和自有 mock 验证协议行为，未做设备实测。实际参考运行及差异见 `tests/parity/report.json`（如提供）。
Offline fixtures and independent mocks exercise protocol behavior. There is no appliance certification. See `tests/parity/report.json`, when supplied, for actual reference results.

```sh
secfabric pkg validate packages/firewall/sangfor-af-v8-0-106
secfabric pkg test packages/firewall/sangfor-af-v8-0-106
```

接口来源坐标 / Interface evidence:

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/sangfor_af_v8_0_106`
