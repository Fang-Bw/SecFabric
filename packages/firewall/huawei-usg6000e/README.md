# Huawei USG6000E

原生 RESTCONF 地址组替换包，版本 `1.0.1`，验证等级 `octobus-impl`。接口事实来自固定版本 `octobus@fe5f59b:services/huawei__fw-usg6000e#UpdateAddressGroup` 的实现、proto 和测试；本包及 mock 独立编写，不包含其源码、proto、注释或文档文字。未验证任何真实设备或固件。

## 支持范围

参考服务只有 `UpdateAddressGroup` 一个方法。本包将其可表达的固定 XML 结构拆为四个原语，均为 **L2 mutation / raw**，替换整个地址组，绝非追加单个地址：

| 操作 | ipv4_list 长度 | ipv6_list 长度 | 用途 |
| --- | ---: | ---: | --- |
| `address_group.replace.empty` | 0 | 0 | 清空地址组 |
| `address_group.replace.ipv4` | 1 | 0 | 替换为一个 IPv4 |
| `address_group.replace.ipv6` | 0 | 1 | 替换为一个 IPv6 |
| `address_group.replace.dual` | 1 | 1 | 替换为一个 IPv4 和一个 IPv6 |

两个数组、`device_name` 和 `book_name` 都必须显式提供。地址须为不带掩码的合法 IP；IPv4 在 XML 中附加 `/32`，IPv6 附加 `/64`。IPv4 排在 IPv6 前，`elem-id` 从 1 连续编号。名称限定为 ASCII 字母、数字、下划线、点、连字符及词间单个空格，避免宽松名称编码存在字节差异；不会静默裁剪列表或忽略多余字段。名称不允许首尾空格、斜杠或逗号。可选 `desc` 默认 `API Block_IP`，去除首尾空白后为空也使用该默认值；XML 插值经过执行器转义，不接受原始 XML。

请求为 `PUT /restconf/data/huawei-address-set:address-set/addr-group={device_name},{book_name}`，名称按路径片段编码；Basic 认证；Content-Type 与 Accept 均为 `application/yang-data+xml`。保留 `Cache-Control: no-cache,no-store`。执行器管理连接，不允许声明参考客户端的 hop-by-hop `Connection: Keep-Alive`。成功接受 2xx，返回设备原始响应（XML 保持字符串，204 为空）；不伪造 OctoBus RPC 的 `success/http_status/request_url` 等投影信封。HTTP 失败使用平台标准错误，禁用自动写请求重试。

## 凭证和安全边界

配置：`base_url` 为 HTTPS URL；`tls_verify` 默认 `true`。`username` 和 `password` 均为必填 secret，无默认值。5 秒请求超时。自签名证书测试可显式关闭 TLS 校验；生产应提供可信证书。没有读取、快照、核验、所有权或回滚依据，因此无标准写能力、数据集或封禁动作绑定。UI / OAPI 普通查询路径不能调用这些 mutation；包测试直接执行仅用于作者验证。

### 健康探测与演示设备

参考没有只读方法。当前加载器强制要求 `tests/probe.yaml` 引用存在的操作，因此该文件引用真实的 `address_group.replace.empty` mutation，输入为缺少必填字段的 `{}`。这只是满足现有包结构校验，**不是可执行的健康探针**。`device.Service` 在发请求前返回 `SF_MUTATION_REQUIRES_CHANGE`；即便低层直接用该空输入调用，也会因输入校验失败而不触网。测试覆盖 ad-hoc probe 的拒绝和零请求。没有编造只读操作，也没有把写操作改名为只读。

mock 在批次注册表中以 `firewall/huawei-usg6000e` 注册，CLI 可调用；**不声明 Demo**，不加入演示设备、不宣称健康成功。mock 使用用户名 `demo` 和运行时提供的测试密码，只检查合成写请求并返回合成 XML，不模拟设备策略生效或预置故事地址。

## 不支持的方法 / 输入形状

| 原生方法 | sourceRef | 未支持的部分与原因 |
| --- | --- | --- |
| `UpdateAddressGroup` | `octobus@fe5f59b:services/huawei__fw-usg6000e#UpdateAddressGroup` | 任一地址族有两个或更多地址的任意长度替换（参考总数上限 1000）；当前 XML 模板结构必须是字面量，不能通过插值生成可变数量的兄弟元素。四种固定结构只覆盖上述子集。 |
| `UpdateAddressGroup` | `octobus@fe5f59b:services/huawei__fw-usg6000e#UpdateAddressGroup` | 包未暴露参考 RPC 的 camelCase 别名、config 业务字段回退、预览 metadata、请求级认证字段、任意额外 header、超时别名及更宽松的名称字符集合。使用本文声明的 SFP 输入与凭证。 |

不使用 text 编码绕过 XML 转义，不接受原始 XML，不截断地址列表。完整任意长度替换需要后续 XML 模型能力，不能由本包伪装支持。

## 验证

```sh
GOTOOLCHAIN=local go test ./internal/mock -run '^TestB2Huawei' -count=1
secfabric pkg validate packages/firewall/huawei-usg6000e
secfabric pkg test packages/firewall/huawei-usg6000e
```

离线用例验证四种操作的路径、方法、请求头、204 响应和错误；Go 功能测试额外逐字检查 XML、认证和零请求拒绝。`tests/parity/*.json` 使用 `upstreamTLS: true` 的独立合成 upstream；实际参考比较结果在 `tests/parity/report.json`：4/4 用例两端均实际发出一个请求，均为 `different`，无运行时错误，参考检出指纹未改变。比较录制器只提供 JSON 响应体，本组 parity 使用明确的合成 JSON acknowledgment；原生 XML 响应和 204 由 Go / 离线用例验证。数字引用 `&#34;` / `&#39;` 与参考的 `&quot;` / `&apos;` 解码值等价，但仍是可见字节差异；RPC 输出投影差异同样保留；Connection 头由执行器管理且不参与录制器比较，不能据此声称完整等价或真机兼容。

本包 Apache-2.0；无新增依赖。所有用例凭证均为明显假值。
