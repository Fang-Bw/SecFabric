# 深信服 XDR apps API / Sangfor XDR apps API

包版本 / Package: `1.0.2` · 产品版本 / Firmware: `unspecified`

XDR apps API 是 /apps/asset、/apps/incident 等路径的接口系列，名称不代表最新固件。产品版本未确认；与 2.0.45 和 2.2 独立维护。配置 access_key 和 secret_key。

XDR apps API identifies the /apps/asset and /apps/incident interface family, not a latest-firmware designation. Its firmware version is unspecified, separate from 2.0.45 and 2.2. Configure access_key and secret_key.

七个数据集保留原身份；资产和漏洞用采集时间，告警和事件用已确认的发生时间。page/pageSize 最多 500 页、10,000 行。IP 阻断和主机隔离仅提交异步任务，L2、不可回滚，无 TTL；需 interface_verified。弱口令证据和认证密钥读取隐藏。签名按 UTF-16 字符排序事实实现；多个补充平面字符的排序存在兼容限制，写入文本应使用 BMP 字符。

The seven dataset identities remain stable. State rows use collection time; alert and incident rows use evidenced occurrence times. page/pageSize retrieval is capped at 500 pages and 10,000 rows. IP blocking and host isolation submit irreversible L2 tasks without TTL; interface_verified is required. Credential evidence is hidden. The UTF-16-based signing contract has a known supplementary-character ordering limitation; use BMP text for writes.

提供 83 个操作、7 个数据集、5 个能力绑定。 / 83 operations, 7 datasets, 5 capability bindings.

| 数据集 / Dataset |
| --- |
| `asset-list-assets` |
| `asset-list-assets-v1` |
| `asset-list-assets-saas` |
| `asset-get-active-assets` |
| `incident-list-incidents` |
| `incident-list-alerts` |
| `vulnerability-list-vulnerabilities` |

| 能力 / Capability |
| --- |
| `x-sangfor.threatexpert.get_product_info.read` |
| `x-sangfor.response.get_task_status.read` |
| `x-sangfor.response.get_task_result.read` |
| `network.block_ip` |
| `host.isolate` |

离线用例和自有 mock 验证协议行为，未做设备实测。实际参考运行及差异见 `tests/parity/report.json`（如提供）。
Offline fixtures and independent mocks exercise protocol behavior. There is no appliance certification. See `tests/parity/report.json`, when supplied, for actual reference results.

```sh
secfabric pkg validate packages/ndr/sangfor-xdr-apps-api
secfabric pkg test packages/ndr/sangfor-xdr-apps-api
```

接口来源坐标 / Interface evidence:

- sourceRef: `octobus@fe5f59b:services/sangfor__xdr`

## 告警等级证据 / Alert severity evidence (R28b)

`incident-list-incidents` 与 `incident-list-alerts` 暂不映射 `severity`。
[`operations/main.yaml`](operations/main.yaml) 中 `incident.list` / `alert.list`
的请求参数是小写 `severity`、类型为字符串；`Severity` 仅为参数的英文展示标题。
输入定义未给出枚举，响应 schema 也未声明等级字段；
[`tests/cases/contracts.yaml`](tests/cases/contracts.yaml) 的 scenario 092/093
均没有等级字段。因此不能从请求筛选参数推断响应字段、大小写或数字等级顺序。

厂商[检测响应手册](https://support.sangfor.com.cn/productDocument/read?category_id=203839&product_id=141&version_id=736)
介绍事件/告警模块，但未为本包固件未指定的 apps API 提供响应等级枚举。
此结论是接口证据待补，不是“厂商没有告警等级”。其他 XDR 版本的 `riskLevel`
映射不适用于本包。

| 数据集 / Dataset | 归一化等级 / Normalized severity |
|---|---|
| `incident-list-incidents` | 未映射（空） / Unmapped (empty) |
| `incident-list-alerts` | 未映射（空） / Unmapped (empty) |
| 缺失字段或未证实的扩展值 / Missing or unverified fields/values | 保持为空 / Remain empty |

按等级写的派单规则不会命中这些数据，建议先按告警名称或来源/类型写规则
（当前归一化子类型为 `other`）。mock 不添加未经证实的响应等级。
`tests/cases/r28b-severity.yaml` 覆盖缺失字段与故意注入的未知扩展；扩展值仅为
负向测试，不作为厂商响应证据。

The request filter alone does not establish the response field or its enum.
Both alert datasets leave severity empty; severity-based dispatch rules cannot
match. Use alert-name or source/type rules until the target response contract
is verified. No new vendor severity is invented in the demo mock. The offline
negative extension fixture is not vendor evidence.
