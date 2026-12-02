# 深信服 AF 8.0.45 / Sangfor AF 8.0.45

包版本 / Package: `1.0.3` · 产品版本 / Firmware: `8.0.45`

AF 固件线独立维护；配置设备地址和会话凭据，TLS 校验默认开启。名册、地址组、策略及会话字段仅在已有接口证据时映射。

AF firmware lines remain independent. Configure the API origin and session credentials; TLS verification defaults on. List, address-group, policy and session fields are mapped only where interface evidence exists.

托管对象写入需要显式确认接口与所有权，现场应核验对应固件。跨固件来源保留在每个操作的 sourceRef 中；不同请求包装、分页和会话终止行为不视为等价。未绑定的写接口只提供原生操作，不隐含安全回滚。

Managed-object writes require explicit interface and ownership confirmation for the target firmware. Per-operation sourceRef records cross-firmware evidence. Different envelopes, pagination and session termination are not treated as equivalent. Unbound native writes carry no implied safe-rollback promise.

提供 4 个操作、0 个数据集、0 个能力绑定。 / 4 operations, 0 datasets, 0 capability bindings.

| 数据集 / Dataset |
| --- |
| 无 / None |

| 能力 / Capability |
| --- |
| 无 / None |

离线用例和自有 mock 验证协议行为，未做设备实测。实际参考运行及差异见 `tests/parity/report.json`（如提供）。
Offline fixtures and independent mocks exercise protocol behavior. There is no appliance certification. See `tests/parity/report.json`, when supplied, for actual reference results.

```sh
secfabric pkg validate packages/firewall/sangfor-af-v8-0-45
secfabric pkg test packages/firewall/sangfor-af-v8-0-45
```

接口来源坐标 / Interface evidence:

- sourceRef: `octobus@fe5f59b:services/sangfor__fw_v8-0-45`
