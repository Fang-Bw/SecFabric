# venus-maf

Venus MAF 原生原语，固定 `/api/v3`。请求 JSON；登录密码 SHA-256。所有写操作 raw L2。

HealthCheck 的原生行为是登录并签发凭据，故 `health.login` 为 mutation/L2，只返回 success，不泄露新 token。框架支持操作级 `auth: none`；本包当前选择 connector `auth: none` 和手动授权凭据。业务调用需要操作者通过设备认可渠道取得 `secret.authorization`；登录结果不会自动桥接后续调用。username/password 与 authorization 均由操作者配置；device_type 默认 api，auth_token 默认 CMCC_NFV，TLS 校验默认开启。未提供 Demo：本包尚未实现从新随机密码取得业务 authorization 的自动桥接。

| 原方法 | SFP 原语 | 边界 |
|---|---|---|
| HealthCheck | health.login | POST login，脱敏输出；不是只读健康探针 |
| CreateSite | sites.create + sites.list | create 仅原生写入；操作者再按名称查验，未自动忽略原生错误 |
| DeleteSite | sites.list + sites.delete + sites.list | 显式正整数 id；名称解析和删除验证由调用者完成 |
| ListSites | sites.list | page/page_size/name；page 与 page_size 缺省均为 1，显式 page_size 1–100 保持原值；单页，不宣称自动遍历 |

只读能力 `x-venus.sites.read` 每次读取一页全局站点，范围无隐藏配置。输入 `page`、`page_size` 缺省均为 1，`page_size` 范围 1–100；返回 `{page, pageSize, total, items}`，其中前两项为请求页码和页大小，`total` 为原生总数，`items` 仅含当前页。调用者递增 `page` 读取后续页；本能力不自动遍历。原生总数位于 `data.total`，外层 `total` 为当前页条目数，`truncated` 仅反映执行限制，不表示已读完所有页。无设备日志数据集或事件时间推断。Schema 仅接受 IPv4 监听/上游地址；IPv6 站点输入不在当前声明范围。

## 不支持的方法

| 原生方法 | sourceRef | 原因 |
|---|---|---|
| UploadCustomSensitiveWords | `octobus@fe5f59b:services/venus__maf#UploadCustomSensitiveWords` | multipart 文件上传不在现有 SFP 请求编码范围；无可调用操作或接口归类 |

Facts: `octobus@fe5f59b:services/venus__maf#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/venus-maf` and the local `tools/octobus-parity` command. Read fields follow the documented native projection; mutation credentials are suppressed. Parity reports retain RPC and workflow differences.

连接地址必须是 HTTP(S) origin（可选端口），不支持用户名、密码、查询串、片段或路径前缀。只接受明确成功的原生响应：Venus JSON code=0（写入亦接受先去除首尾空白、再忽略大小写比较的文本 success；真正失败文本仍拒绝），Riversec err_no=0；其他缺省或未识别响应失败关闭。

创建站点数值缺省遵循实际参考 RPC 发送的 proto3 零值：enable、net_mode、safe_mode、upstream.server_addr[].weight 均为 0；使用时应显式选择期望的启用状态、模式和权重。参考 JS 直接调用的 fallback 值不会覆盖 protobuf 已补入的零值，本包不把 fallback 误当线上请求缺省。

ListSites 省略 page_size 时，实际 RPC 的 protobuf 默认零值经原 wrapper 下界限制后发送 pageSize=1；本包据此缺省为 1，而非 JS 直接调用对 undefined 的 fallback 10。显式 page_size 不受该缺省影响。

## M1 mock coverage / M1 模拟覆盖

The catalog uses `waf/venus-maf-inventory`, a populated variant of the existing protocol fixture. The original mock ID retains its empty or minimal initial state. Inventory targets use reserved documentation addresses or `.test` domains; response-story targets are not preloaded. These fixtures demonstrate package behavior, not real-device verification.

目录使用带合成库存的独立 mock 变体，原 mock 保留空状态或最小初始状态。离线黄金用例与真实执行器测试覆盖读取、分页（适用时）及受控写入；合成对象不代表设备实测证据，也不预置响应故事目标。
