# 深信服 SIP data API / Sangfor SIP data API

包版本 / Package: `1.0.2` · 产品版本 / Firmware: `unspecified`

SIP data API 使用 /sangforinter/v1/data/ 路径；固定资料中的 v92 读接口与此系列重叠，固件兼容性尚未确认，所以产品版本保持 unspecified。配置 username、password、platform_name；登录后使用查询参数 token。

The SIP data API uses /sangforinter/v1/data/. The v92 read endpoints overlap, but firmware compatibility is unconfirmed, so productVersions remains unspecified. Configure username, password and platform_name; business requests carry the session token in query.

九条读取操作合并为一套有参数约束、错误处理和字段映射的定义。七个状态数据集以采集时间记录快照；安全事件缺少发生时间，因此只开放原生能力。max_count 最大 10,000，未确认续页机制，不能保证超大历史数据完整。保留当前登录挑战协议，不因另一资料的 verify/desc 差异改变认证。

Nine reads share one constrained contract each. Seven state datasets use collection timestamps; security events lack an evidenced occurrence time and remain a native capability. max_count is limited to 10,000 without a confirmed continuation mechanism. The existing challenge protocol is retained despite differing verify/desc facts.

提供 9 个操作、7 个数据集、2 个能力绑定。 / 9 operations, 7 datasets, 2 capability bindings.

| 数据集 / Dataset |
| --- |
| `sip-get-plaintext-transmissions` |
| `sip-get-risk-business` |
| `sip-get-risk-terminals` |
| `sip-get-servers` |
| `sip-get-terminals` |
| `sip-get-vulnerabilities` |
| `sip-get-weak-passwords` |

| 能力 / Capability |
| --- |
| `x-sangfor.sip.get_ipgroups.read` |
| `x-sangfor.sip.get_security_events.read` |

离线用例和自有 mock 验证协议行为，未做设备实测。实际参考运行及差异见 `tests/parity/report.json`（如提供）。
Offline fixtures and independent mocks exercise protocol behavior. There is no appliance certification. See `tests/parity/report.json`, when supplied, for actual reference results.

```sh
secfabric pkg validate packages/ndr/sangfor-sip
secfabric pkg test packages/ndr/sangfor-sip
```

接口来源坐标 / Interface evidence:

- sourceRef: `octobus@fe5f59b:services/sangfor__sip`

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/sangfor_sip_v92`
