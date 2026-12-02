# 实时数据检索

控制台「数据检索」（`/data-search`）提供实时检索、字段分布、时间直方图与行级调查；
后端通过 SFP 数据集接入五个本地演示源。
启动 `secfabric demo --config <isolated-config.yaml>` 会创建三台防火墙、五个数据源和
一台 `demo-ndr-fault` 故障源。所有 mock 仅监听 `127.0.0.1` 的随机端口，凭证随机生成。
配置文件应指定独立数据目录和未使用的端口。开发单个包可用：

```bash
secfabric mock hids --listen 127.0.0.1:0 --seed 42
secfabric pkg test packages/demo/demo-hids
```

可选源为 `hids`、`edr`、`scanner`、`ndr`、`intel`。CLI 输出一次性随机凭证，添加设备时
使用该地址、用户名 `demo` 和凭证。`demo --data-sources=false` 保留防火墙专项测试场景。
数据由种子、来源和 UTC 小时桶确定性生成，当前最近 7 天始终有数据，翻页稳定。
世界包含 60 台 Linux/Windows 主机，同一主机、账号和软件在多源之间一致。
外部地址仅使用文档保留网段，域名仅使用 `.example`。

## 控制台调查

打开「数据检索 → 实时检索（外部 API）」，选择「日志事件 / 进程启动」、最近 1 小时，
输入 `host_ip=10.20.0.10 pname=curl` 后检索。数据源状态显示 HIDS 下推两个条件，
EDR 只下推时间，两个源都会在本地重新验证完整条件。

- 「添加筛选」提供类型化运算符、枚举、CIDR 和 AND / OR 条件组；OR、多网段等无法表示为文本的条件保留为 chip。
- 字段栏取值分布可加入或排除值，直方图可拖动选区；键盘可用绝对区间的开始/结束选择框。
- 每行「调查」可在新查询标签查看该主机告警、网络连接、资产、漏洞、风险或基线；在网络连接记录中选择 `203.0.113.66` 查情报。
- 情报结果中选择「封禁 IP」，在响应向导选择 `demo-fw-1`，核对目标与原因，再预览并执行 L1 计划。护栏与审批流程不变。
- 查询标签、筛选、列、排序、时间按用户保存在当前浏览器；不要在公用浏览器保留敏感条件。
  保存的查询和最近 50 条查询记录存于服务端。共享查询仅所有者能改删，其他用户可在新标签恢复为自己的查询。
- 导出使用当前列，并报告获取依据与独立导出截断状态。部署侧决定实际导出上限；不要把样本数量当成设备端总量。
- 无设备/包目录权限的自定义角色仍可检索授权范围内全部源；源选择与预估下推需要 `device:read`、`package:read`。检索后的状态总是显示实际执行情况。

「日志分析（内置采集）」仅为占位，当前不支持 SPL 管道或采集入库。

## API 调用

控制台 API 使用登录会话；OAPI 使用带 `data:search` 的 API Token。内置角色仅 admin 与 operator 默认具备该权限；approver、auditor、viewer 默认不能使用数据检索接口，需要时由管理员通过自定义角色授权。
将 `$BASE` 指向自己启动的独立实例，`$TOKEN` 从该实例创建，不要把真实 Token 写进脚本。

```bash
curl -H "Authorization: Bearer $TOKEN" "$BASE/oapi/v1/data/kinds"
curl -H "Authorization: Bearer $TOKEN" -H 'Content-Type: application/json' \
  "$BASE/oapi/v1/data/search" --data '{"kind":"event","dataTypes":["process_start"],"time":{"earliest":"-1h","latest":"now","tz":"UTC"},"q":"host_ip=10.20.0.10 pname=curl","limit":1000}'
```

`POST /api/v1/data/searches` 返回进程内检索会话 `id`。之后的事件翻页、时间直方图、
字段分布、分组和导出均使用同一批结果，不重复请求设备。默认 TTL 为 10 分钟；会话
只对创建用户开放，数据范围变化后旧会话也不可读取。会话不存在、已过期或不属于本人均为 404。

| 接口（控制台前缀 `/api/v1/data`） | 请求 |
|---|---|
| `GET /kinds` | 种类、子类、字段和运算符 |
| `POST /searches` | `kind, dataTypes, selector, time, filter` 或 `q`、`sort`、`limit` |
| `GET /searches/{id}/events` | `page=1&pageSize=100`；可选 `sort` 为 URL 编码的 JSON 数组 |
| `GET /searches/{id}/timeline` | `span=auto`，或 `1m`、`1h`、`1d` 等 |
| `GET /searches/{id}/fields/{field}/top` | `limit=10`；数组按每行去重后的元素计数 |
| `GET /searches/{id}/groups` | `by=host_ip,pname`，最多 3 字段，`limit=50` |
| `GET /searches/{id}/export` | `format=csv` 或 `json`；可选逗号分隔的 `columns` |
| `POST /parse` | `{kind,q}` 或 `{kind,filter}`；诊断含 UTF-8 字节偏移（从 0 起），不能还原时 `representable:false` |
| `GET /queries` | 本人和共享查询 |
| `POST /queries` | `{name,shared,spec}` |
| `PATCH /queries/{id}` | `{name,shared,spec}`，仅所有者 |
| `DELETE /queries/{id}` | 仅所有者 |
| `GET /history` | 本人最近 50 次查询 |

所有统计都带 `basis:{fetched,matched,truncated}`。ARRAY 分布的百分比以命中行数为分母，
多个元素的占比之和可能超过 100%。CSV 用 `X-Data-Basis` 和 `X-Export-Truncated`
响应头携带依据；JSON 文件在正文携带 `basis` 和 `exportTruncated`。CSV 会转义公式前缀。
导出默认使用字典默认列；可显式要求 `raw`。映射和原始记录均经过执行器凭证脱敏。

配置块 `DataQuery` 的默认值：`MaxRowsPerDevice:5000`、`MaxRowsPerSearch:50000`、
`MaxSessionsPerUser:10`、`MaxSessionRows:250000`、`MaxSessionBytes:268435456`、
`MaxExportRows:50000`、`SessionTTL:10m`、`Timeout:30s`、`DeviceTimeout:10s`、
`MaxTimeSpan:720h`、`Concurrency:16`。包的上限不能突破部署侧预算。
`limit` 控制返回首屏行数，获取预算由配置决定。OAPI 同步返回上限为 1000 条。

## 贯穿多源的攻击故事

种子 42 的故事主机为 `10.20.0.10`（Linux），攻击地址为 `203.0.113.66`，
C2 域名为 `c2.attack.example`。每个 UTC 小时重复一条独立演示链，查询最近 1 小时或
最近 7 天都可调查；故事时间分布固定为以下顺序：

| 时点 | 证据 | 检索种类 / 子类 | 搜索文本 |
|---|---|---|---|
| 第 5 分钟起 | SSH 登录失败突发 | event / login | `host_ip=10.20.0.10 login_result=failure` |
| 第 6 分钟 | NDR 暴力破解告警 | alert / brute_force | `host_ip=10.20.0.10` |
| 第 15 分钟 | 登录成功 | event / login | `host_ip=10.20.0.10 login_result=success` |
| 第 20 分钟 | 下载并执行脚本；HIDS/EDR 命名不同 | event / process_start | `host_ip=10.20.0.10 pname=curl` |
| 第 24–26 分钟 | DNS、外联连接及 C2 告警 | event / network_connection；alert / c2 | `dst_ip=203.0.113.66`；`host_ip=10.20.0.10` |
| 第 27 分钟 | 地址和域名均判定恶意 | intel / ip、domain | `ioc_value=203.0.113.66`；`ioc_value=c2.attack.example` |
| 同一主机 | Log4j 2.14.1、CVE-2021-44228、弱口令风险 | asset / software；vulnerability；risk / weak_password | `host_ip=10.20.0.10` |

HIDS 支持时间、主机 IP、进程名（进程数据集）和等级下推；EDR 只支持时间。
NDR、扫描器支持主机 IP 和等级；情报源支持 IOC 值。响应逐源列出 `pushed`、完整本地
校验 `local`、拉取/命中数、截断、映射错误数和耗时。故障 NDR 返回 `partial`，其余源继续返回。

裸词只搜索 STRING 字段；`field=value`、`!=`、数值比较、`IN (...)`、IP 网段、末尾 `*`
均可使用。空格为 AND，OR 使用 FilterSpec 条件组；本期不支持管道或 collected 模式。
缺失或 null 字段仅命中 `not_exists` / `is_empty`，否定运算符也不命中缺失值。
时间支持 RFC3339、`now`、`-15m`、`-7d@d`；`tz` 默认 UTC，日对齐遵守 IANA 时区。

`data.search` 审计仅记录条件字段和运算符，不记录条件值或记录内容；导出另记 `data.export`。
所有结果受已有设备 scope 约束；显式指定范围外设备返回 403。


## Current inventory and device conditions

Asset, vulnerability, risk, baseline, configuration and intelligence queries show
current state at collection time. Saved event windows remain readable but do not
exclude current state. Use **Filter discovery time** or TIME field filters for
`first_seen` / `last_seen`; **updated_time** can also be filtered when supplied.
Event/alert/metric queries retain their event time range and histogram.

Source cards and their details show **Not configured**, **Unsupported**, **Timed out**
or **Failed**, with localized device reasons. Configure the listed field names for
unconfigured sources. Unsupported or unconfigured sources do not make the search
partial; failed sources, normalization failures and truncated results still do.
