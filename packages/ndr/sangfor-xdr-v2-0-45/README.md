# 深信服 XDR 2.0.45 / Sangfor XDR 2.0.45

包版本 / Package: `0.1.5` · 产品版本 / Firmware: `2.0.45`

XDR 2.0.45 使用独立的分页和签名契约，不能与 apps API 或 2.2 混用。配置 access_key、secret_key；签名按有符号 UTF-8 字节排序。

XDR 2.0.45 has its own pagination and signing contract. It is separate from apps API and 2.2. Configure access_key and secret_key; signing uses signed UTF-8 byte ordering.

13 个原生读接口通过七个厂商能力提供检索及上下文。响应资料只确立通用容器，没有足够的记录字段及发生时间依据，因此不声明数据集。事件上下文能力依次读取证据和六类实体；参考实现的并发顺序及响应封装差异保留在 parity 中。

Thirteen native reads support seven vendor capabilities. Evidence establishes response containers but insufficient record/time semantics for datasets. Incident context combines proof with six entity collections. Reference request-order and response-wrapper differences remain visible in parity.

提供 13 个操作、0 个数据集、7 个能力绑定。 / 13 operations, 0 datasets, 7 capability bindings.

| 数据集 / Dataset |
| --- |
| 无 / None |

| 能力 / Capability |
| --- |
| `x-sangfor.v2.search_incidents.read` |
| `x-sangfor.v2.search_alerts.read` |
| `x-sangfor.v2.search_assets.read` |
| `x-sangfor.v2.search_risk_hosts.read` |
| `x-sangfor.v2.search_vulnerabilities.read` |
| `x-sangfor.v2.get_alert_context.read` |
| `x-sangfor.v2.get_incident_context.read` |

离线用例和自有 mock 验证协议行为，未做设备实测。实际参考运行及差异见 `tests/parity/report.json`（如提供）。
Offline fixtures and independent mocks exercise protocol behavior. There is no appliance certification. See `tests/parity/report.json`, when supplied, for actual reference results.

```sh
secfabric pkg validate packages/ndr/sangfor-xdr-v2-0-45
secfabric pkg test packages/ndr/sangfor-xdr-v2-0-45
```

接口来源坐标 / Interface evidence:

- sourceRef: `octobus@fe5f59b:services/sangfor__xdr_v2-0-45`
