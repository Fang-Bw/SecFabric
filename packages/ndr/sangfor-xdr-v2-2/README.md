# 深信服 XDR 2.2 / Sangfor XDR 2.2

包版本 / Package: `1.0.5` · 产品版本 / Firmware: `2.2`

XDR 2.2 独立使用无符号 UTF-8 字节排序签名，配置解码后的 access_key、secret_key；不处理加密接入码。告警和事件分页为 pageNum/pageSize，其他列表使用 page/pageSize。

XDR 2.2 uses unsigned UTF-8 byte ordering for signatures. Supply decoded access_key and secret_key; encrypted linkage codes are unsupported. Alerts and incidents use pageNum/pageSize; other lists use page/pageSize.

alerts 数据集只映射已有记录字段。lastTimestamp 为事件时间，firstTimestamp 保留到 x-sangfor.first_seen；来源未给出单位，按 >= 1e11 为毫秒、否则为秒归一，保留毫秒精度。缺失或无效事件时间报错。riskLevel 0–4 映射严重性 4–0，原始 severity 分数保留在 raw。告警最多 250 页、5,000 行；其他接口原生返回，变更为未绑定 L2，未声明回滚。

The alerts dataset maps established record fields only. lastTimestamp supplies occurrence time; firstTimestamp becomes x-sangfor.first_seen. Unspecified units are normalized by magnitude (at least 1e11 means milliseconds), retaining millisecond precision. Invalid times fail mapping. riskLevel 0–4 maps to severity 4–0; raw severity is preserved. Alert retrieval is capped at 250 pages and 5,000 rows. Other calls remain raw; mutations are unbound L2 without rollback guarantees.

提供 26 个操作、1 个数据集、0 个能力绑定。 / 26 operations, 1 datasets, 0 capability bindings.

| 数据集 / Dataset |
| --- |
| `alerts` |

| 能力 / Capability |
| --- |
| 无 / None |

离线用例和自有 mock 验证协议行为，未做设备实测。实际参考运行及差异见 `tests/parity/report.json`（如提供）。
Offline fixtures and independent mocks exercise protocol behavior. There is no appliance certification. See `tests/parity/report.json`, when supplied, for actual reference results.

```sh
secfabric pkg validate packages/ndr/sangfor-xdr-v2-2
secfabric pkg test packages/ndr/sangfor-xdr-v2-2
```

接口来源坐标 / Interface evidence:

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/sangfor_xdr_v2_2`
