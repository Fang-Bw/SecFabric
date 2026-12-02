# secfabric 统一数据查询设计（数据面）

> 主设计文档 `secfabric-design.md` 覆盖控制面（设备、能力、响应控制）。本文是数据面：告警、日志事件、资产、漏洞、风险、基线、情报等安全数据的**统一定义、转换与查询**。
>
> 已拍板的核心设计决策：
>
> | 项 | 决策 |
> |---|---|
> | 本期获取方式 | **外部 API 实时检索**（直接调用各数据源 API），统一一层「标准定义 + 转换」 |
> | 后续获取方式 | **内置采集入库**。本期把标准与协议定义好、预留字段，后续直接扩展 |
> | 统一的边界 | **定义统一、执行分离**（D19）：两种模式共用数据种类字典、转换定义、条件模型、结果格式与页面组件；API 模式由联邦检索器执行，采集模式由可插拔 SPL 查询引擎执行 |
> | 查询引擎 | 采集模式复用可插拔 SPL 查询引擎（SPL / QuerySpec → IR → 方言 SQL）；本期不引入 |
> | 存储 | 采集模式默认 SQLite，可切 PostgreSQL / ClickHouse / Doris；API 模式不落库 |
> | 页面 | 「实时检索（外部 API）」与「日志分析（内置采集）」两个入口，参考 Splunk / XDR 日志调查；本期实现前者，后者占位 |
> | 数据种类 | 告警、日志事件、资产、漏洞、风险、基线，以及推荐扩展的威胁情报；其余种类在字典中预留 |

---

## 1. 总体架构

```
   查询页面                                   /oapi/v1/data/*               （后续）MCP
   ├─ 实时检索（外部 API，本期）                     │
   └─ 日志分析（内置采集，后续）                     │
          │ FilterSpec（+ 后续 SPL）                │
          ▼                                         ▼
 ┌──────────────────────── 共用定义层 ────────────────────────┐
 │ 数据种类字典（标准字段）· SFP datasets.yaml（下推与转换）     │
 │ FilterSpec 条件模型（与 QuerySpec 同构）· 标准结果格式        │
 └────────────────────────────────────────────────────────────┘
          │                                         │
          ▼ api 模式（本期）                         ▼ collected 模式（后续）
 联邦检索器 internal/dataquery                 可插拔 SPL 查询引擎
  1. 按种类 + 设备范围选出数据集                  持久表（SQLite / PG / ClickHouse / Doris）
  2. 逐设备：可下推条件 → 操作输入               SPL / QuerySpec 全量精确执行
  3. 调用只读操作（自动分页，上限截断）            （采集器按 datasets.yaml collect 段入库，
  4. 归一化：厂商字段 → 标准字段（CEL）            归一化复用同一份 map / enums）
  5. Go 本地补充过滤（不可下推的条件）
  6. 合并、排序；检索会话缓存供分页 / 分布 / 直方图
```

**为什么 API 模式不经查询引擎（D19）**：API 模式每设备有拉取上限，在截断数据上执行 `stats` / `timechart` 等聚合会给出错误统计；把数据灌进内存库再执行 SQL 只是在补偿各厂商过滤能力的差异，却要承担方言、时间存储约定、会话内存与私有依赖的成本。API 模式真正的价值在「下推给厂商过滤 + 统一归一化」，补充过滤在 Go 中对标准类型值直接求值即可。精确统计分析留给采集模式。

---

## 2. 标准数据种类字典（标准定义）

内置于平台（`internal/datakind/dict/*.yaml`，go:embed），版本化；包可通过 `x-<vendor>.*` 扩展私有字段（与能力字典扩展规则一致，D13）。

### 2.1 种类与子类

| 种类 kind | 子类 data_type（v1） | 说明 |
|---|---|---|
| `alert` 告警 | 统一告警分类：`malware` 恶意文件、`brute_force` 暴力破解、`webshell`、`c2` 外联、`exploit` 漏洞利用、`lateral_movement` 横向移动、`privilege_escalation` 提权、`suspicious_process` 可疑进程、`recon` 扫描探测、`data_exfiltration` 数据外泄、`other` | 厂商告警类型经包内枚举映射归一到统一分类，保留原始类型 `vendor_type` |
| `event` 日志事件 | `process_start` 进程启动、`login` 登录、`network_connection` 网络连接、`dns` DNS 查询、`file` 文件操作、`audit` 设备操作审计（2026-10-07 追加） | 截图「进程启动日志」即 `event/process_start` |
| `asset` 资产 | `host` 主机、`process` 进程、`port` 端口、`account` 账号、`software` 软件包 | |
| `vulnerability` 漏洞 | — | CVE、CVSS、等级、影响资产、修复状态、可利用性 |
| `risk` 风险 | `weak_password` 弱口令、`exposure` 暴露面、`misconfiguration` 配置风险、`risky_account` 风险账号 | |
| `baseline` 基线 | — | 检查项、标准（等保 / CIS）、结果、等级、主机 |
| `intel` 威胁情报 | `ip`、`domain`、`hash`、`url` | IOC 信誉、标签、置信度、来源 |
| `config` 配置（2026-10-07 追加，D25） | route / dns / interface / vpn / object / log_forward / ntp / ha … | 设备与云配置项归一，供配置核查；泛化原预留的 `cloud_config`（[`package-catalog.md`](package-catalog.md) §3.3） |
| `metric` 指标（2026-10-07 追加，D25） | traffic / session / attack / qps … | 厂商侧聚合统计（Top-N、趋势、概览）的标准记录 |
| 预留 | `incident` 事件工单、`flow` 流量、`email` 邮件 | 字典中定义种类元信息，本期不提供字段与数据源 |

### 2.2 字段模型

```yaml
- key: host_ip                       # 标准字段名（snake_case，全局语义一致）
  title: { zh: 主机IP, en: Host IP }
  type: IP                           # STRING | NUMBER | IP | TIME | BOOL | ARRAY | JSON
  tier: core                         # common 公共 | core 核心 | other 其他（字段侧栏分组与默认列）
  description: { zh: ..., en: ... }
  enum:                              # 可选：枚举值与显示名
    - { value: 3, title: { zh: 高危, en: High } }
  facet: true                        # 是否展示取值分布
  default_column: true               # 默认显示为结果列
```

字段类型决定可用运算符（§4.1），前端筛选器、搜索栏校验、联邦检索器本地求值与后续 QuerySpec 编译共用这张表。

**时间语义（D32，2026-10-07）**：事件类种类（alert / event / metric）的 `event_time` 为发生时间；状态类种类（asset / vulnerability / risk / baseline / config / intel）的 `event_time` 为本次采集时刻，厂商发现 / 更新时间映射到 `first_seen` / `last_seen`，检索界面对状态类显示「当前状态」。

默认列（2026-10-07 补充）：种类级有序 `default_columns`，子类可声明自己的 `default_columns` 覆盖种类级（如 `event/audit` 默认显示操作人、动作、对象、结果）；都未声明时回退字段标志。

**所有种类共有的公共字段**（tier: common）：`event_time` 时间、`kind`、`data_type` 子类、`severity` 统一等级（0 信息 / 1 低 / 2 中 / 3 高 / 4 危急）、`source_device_id` / `source_device` 数据来源设备、`source_vendor` / `source_product`、`host_ip`、`host_name`、`os_type`、`vendor_type` 厂商原始类型、`raw` 原始记录（JSON，不参与筛选）。

字段规模参考现有 XDR 元数据（资产 252 字段、对象 91、漏洞 62、告警 59），**v1 只纳入查询与调查高频字段**（每个子类 15–40 个），其余经 `x-<vendor>.*` 或 `raw` 访问；字典只增不改语义。

`GET /api/v1/data/kinds` 返回种类、子类、字段（含中英文标题、类型、可用运算符、枚举），供字段侧栏、筛选器、搜索栏补全使用。

---

## 3. 转换定义：SFP `datasets.yaml`（在现有包协议上扩展）

数据源能力仍由 SFP 包声明，复用包内已有的 `operations`（请求、认证、分页、响应映射）。新增可选文件 `datasets.yaml`，声明「这个包能提供哪些标准数据、哪些条件能下推、怎么转换」。**API 检索与后续采集共用同一份定义。**

```yaml
datasets:
  - id: hids-process-events                 # 包内唯一
    kind: event
    data_types: [process_start]             # 本数据集产出的子类（每行子类由 map.data_type 决定）
    operation: events.process.list         # 包内只读操作（自动分页）
    time:
      field: event_time                     # 时间范围作用的标准字段
      pushdown:                             # 时间范围 → 操作输入（q.time.from / q.time.to 为 RFC3339）
        start_time: "${q.time.from}"
        end_time: "${q.time.to}"
    pushdown:                               # 可下推的条件：标准字段 + 运算符 → 操作输入
      host_ip:  { ops: [eq, in], input: { ip: "${q.value}" } }
      pname:    { ops: [eq],     input: { process_name: "${q.value}" } }
      severity: { ops: [gte],    input: { min_level: "${['info','low','medium','high','critical'][q.value]}" } }
    limits: { maxRows: 5000 }               # 包声明的单次拉取上限；运行时取它与部署配置 MaxRowsPerDevice、本次检索剩余额度的最小值（截断显式标记）
    map:                                    # 标准字段 ← CEL（r 为厂商单条记录）
      event_time:  "timestamp(r.ts)"
      host_ip:     "r.agent.ip"
      host_name:   "r.agent.hostname"
      pname:       "r.proc.name"
      cmdline:     "r.proc.cmd"
      euser:       "r.proc.user"
      ppname:      "default(r.parent.name, '')"
      data_type:   "'process_start'"
      vendor_type: "r.type"
    enums:                                  # 厂商枚举 → 标准枚举（map 中以 enumMap('alert_type', r.category) 引用）
      alert_type: { "C2-001": c2, "BF-002": brute_force, "*": other }
    collect:                                # 预留：采集模式（本期只做结构校验，不执行）
      cursor: { field: event_time, input: { start_time: "${cursor}" } }
      interval: 1m
```

**校验规则（pkgspec 扩展，导入时执行）**：
- `kind` / `data_types` 必须在种类字典中（或以 `x-<vendor>.` 开头的包内扩展种类，规则同 D13）
- `operation` 必须是包内 `readonly` 操作
- `map` 的键必须是该种类的标准字段（或 `x-<vendor>.*`）；`event_time` 与 `data_type` 必填；CEL 加载时预编译；`secret.*` 禁止出现在 `map`（沿用 R2）
- `pushdown` 的键必须是标准字段，`ops` ⊆ 该字段类型允许的运算符（§4.1）
- 离线用例：每个 dataset 至少一条，mock 返回厂商数据，断言归一化后的标准行（新增 `expect.rows`）；下推用例断言条件被翻译成预期的操作输入
- `collect` 只做结构校验

**转换器**：flocks / OpenAPI / OctoBus 转换器本期不自动生成 datasets（需要语义映射），报告中把「可作为数据集的只读接口」列为待映射清单。

---

## 4. 查询

### 4.1 FilterSpec：统一条件模型

与标准 QuerySpec 的 `FilterNode` **同构**（JSON 形态与运算符名称一致），后续采集模式可原样编译为 QuerySpec，保存的查询跨模式可用（D20）。

```json
{
  "mode": "api",
  "kind": "event",
  "dataTypes": ["process_start"],
  "selector": { "labels": {}, "deviceIds": [] },
  "time": { "earliest": "-1h", "latest": "now" },
  "filter": {
    "logic": "and",
    "children": [
      { "field": "host_ip", "op": "cidr", "value": ["10.0.0.0/8"] },
      { "field": "pname", "op": "eq", "value": "nginx" },
      { "logic": "or", "children": [
        { "field": "euser", "op": "eq", "value": "root" },
        { "field": "cmdline", "op": "contains", "value": ["curl", "wget"] } ] }
    ]
  },
  "sort": [{ "field": "event_time", "desc": true }],
  "limit": 5000
}
```

- `time`：相对（`-15m` / `-24h` / `-7d@d`）或绝对 RFC3339；`mode: collected` 本期返回 `SF_MODE_UNAVAILABLE`
- `filter`：叶子 `{field, op, value}` 或分支 `{logic: and|or, children}`；也接受叶子数组（视为 AND）
- 运算符按字段类型开放（v1 子集）：

| 类型 | 运算符 |
|---|---|
| STRING | `eq ne in not_in contains not_contains startswith endswith regexp not_regexp exists not_exists is_empty is_not_empty` |
| NUMBER | `eq ne gt gte lt lte in not_in between not_between exists not_exists` |
| IP | `eq ne in not_in cidr ip_range is_local is_public exists not_exists` |
| TIME | `gt gte lt lte between`（时间范围优先用 `time`） |
| BOOL | `eq ne exists not_exists` |
| ARRAY | `array_has array_has_any array_has_all` |

**搜索栏语法**：SPL `search` 命令的子集，与筛选器双向同步——`field=value`、`field!=value`、`field>=n`、`field IN (a, b)`、`field="a b"`、`host_ip=10.0.0.0/8`（IP 字段自动为 `cidr`）、`pname=ngin*`（`startswith`），空格分隔的项为 AND；不支持 OR 与管道（OR 用筛选器构建；管道属于采集模式）。不带字段的裸词为全文包含，只在本地过滤。后续采集模式中同一段文本仍是合法 SPL。

### 4.2 联邦检索（API 模式执行）

1. **选源**：设备范围 = 数据范围（scope）∩ selector（显式越权 403，同 R3）；保留具备该 kind / dataType 数据集的设备
2. **下推规划**（逐设备）：取 `filter` 顶层 AND 下的叶子条件，凡数据集 `pushdown` 声明了该字段与运算符的，翻译为操作输入；OR、NOT、嵌套分支一律不下推。时间范围按 `time.pushdown` 下推
3. **获取**：经 R2 执行器调用只读操作，自动分页，达到 `maxRows` 或全局上限即停止并标记截断；设备间并发，单设备超时与限流沿用执行器
4. **归一化**：`map` / `enums` 生成标准行，补公共字段（来源设备、厂商、产品），保留 `raw`
5. **本地过滤**：**完整 `filter` 在 Go 中对标准类型值再求值一次**（已下推的条件再验证一次，防止厂商过滤语义差异），正则使用 RE2 并限制长度
6. **合并**：按 `sort` 排序（默认 `event_time` 降序），写入检索会话

**检索会话**：进程内缓存归一化结果（按用户隔离，TTL 默认 10 分钟，总行数与内存上限可配），用于翻页、字段分布、直方图、分组计数与导出，不重复调用设备。改变条件或时间即发起新的检索。

**逐数据源状态**（随结果返回并在页面展示）：设备、数据集、已下推条件、本地过滤条件、拉取行数、命中行数、是否截断、耗时、错误码（沿用 R3 本地化）。部分设备失败时结果为 `partial`，其余设备结果照常返回。

### 4.3 API

| 接口 | 说明 |
|---|---|
| `GET /api/v1/data/kinds` | 数据种类字典（§2） |
| `POST /api/v1/data/searches` | 发起检索（FilterSpec 或 `{"q": "<搜索栏文本>", ...}`），返回会话 id、状态、逐源状态、首屏结果 |
| `GET /api/v1/data/searches/{id}/events?page&pageSize&sort` | 明细分页 |
| `GET /api/v1/data/searches/{id}/timeline?span=auto` | 时间直方图（基于已获取结果） |
| `GET /api/v1/data/searches/{id}/fields/{field}/top?limit=10` | 字段取值分布（数量与占比，基于已获取结果） |
| `GET /api/v1/data/searches/{id}/groups?by=f1,f2&limit=50` | 分组计数（≤3 个字段，基于已获取结果） |
| `GET /api/v1/data/searches/{id}/export?format=csv\|json` | 导出 |
| `POST /api/v1/data/parse` | 搜索栏文本 ⇄ FilterSpec 互转与诊断（供编辑器实时校验） |
| 保存的查询 / 查询历史 | 存 FilterSpec + 模式 + 时间 + 设备范围；个人 / 共享；历史每用户最近 50 条 |

凡基于已获取结果的统计，响应都带 `basis: {fetched, matched, truncated}`，前端显式标注「基于已获取的 N 条」，截断时提示缩小时间范围或增加可下推条件。

权限：新增 `data:search`，内置角色中只授予 admin 与 operator（与 `query:execute` 一致：实时调用设备 API 且返回敏感数据，按最小权限默认不授予 approver / auditor / viewer，需要时由管理员建自定义角色）；数据范围沿用设备 scope；导出复用同一权限并写审计。

### 4.4 采集模式（后续，本期只定接口）

- 采集器按 `collect` 段定时增量拉取，复用同一份 `map` / `enums` 归一化，写入按种类建表的持久存储（默认 SQLite，可切 PG / ClickHouse / Doris；表结构由字典生成）
- 查询经可插拔 SPL 查询引擎：FilterSpec → QuerySpec（同构，直接映射），并开放完整 SPL（stats / timechart / eventstats / join 等）与「添加数据处理」
- 前置工作（启用时再做，D21）：引入支持 SQLite 方言且许可证与 Apache-2.0 兼容的查询引擎实现

---

## 5. 查询页面

两个入口：**实时检索（外部 API）**——本期；**日志分析（内置采集）**——占位，说明「即将推出：采集入库后支持 SPL 全量统计分析」。两者共用字段侧栏、结果表、行级调查组件。

```
┌ 实时检索 │ 日志分析(即将推出) ─────────────────────── 字段说明 语法说明 查询记录 保存的查询 ┐
│ [查询标签页：进程启动（最近 1 小时）] [+]                                                     │
│ 种类/子类：事件 › 进程启动   设备：全部(3) ▾   时间：最近 1 小时 ▾                     [保存] │
│ 搜索：host_ip=10.0.0.0/8 pname=nginx                                              [检索] │
│ + 添加筛选    [主机IP 属于 10.0.0.0/8 ×] [进程名 = nginx ×] [本地] [(执行用户=root 或 ...) ×]  │
├ 数据源：demo-hids ✓ 1,204（下推 2 项）  demo-edr ✓ 380（本地过滤 2 项）  demo-ndr ✗ 连接失败   │
├──────────── 时间直方图（基于已获取的 1,584 条；可框选回填时间范围）─────────────────────┤
├ 字段侧栏 ───────────┬ [事件 1,584] [分组计数] ───────────────────────────────── 导出 ┤
│ 搜索字段            │ ▸ 时间   主机IP   进程名   命令行   执行用户   来源     [调查 ▾]      │
│ 已选字段 / 可选字段  │   （展开：全部标准字段 + 厂商原始 JSON + 来源设备）                    │
│ 字段 > 前 10 取值    │   调查 ▾：按此主机筛选 / 查看该主机资产 / 查漏洞 /                    │
│ 及占比，点选加入筛选 │          发起响应：封禁该 IP、隔离主机（跳转响应向导并预填）            │
└─────────────────────┴───────────────────────────────────────────────────────────────────┘
```

要点：
- **筛选器**：字段下拉（英文键 + 中文名），运算符随字段类型变化，枚举字段值为下拉；支持条件组（AND / OR）；每个条件 chip 标注是否会被下推（按所选设备的数据集计算，「本地」表示只能在已获取数据上过滤）
- **搜索栏**：§4.1 语法，与 chip 双向同步，实时诊断（未知字段、类型不匹配的运算符）；「语法说明」列出语法与示例
- **基于已获取数据的统计**（直方图、字段分布、分组计数）始终显示依据；截断时给出提示
- **行级调查**：从结果直接发起响应，把数据面和控制面连起来
- **数据源状态条**：逐源展示下推 / 本地过滤 / 截断 / 失败，可展开详情
- **查询记录与保存的查询**；多标签页

---

## 6. Mock 数据源（本期数据来源）

在 `secfabric demo` 中与演示防火墙一同启动，也可单独 `secfabric mock <name>` 运行。所有 mock 共享一份**确定性种子**生成的「虚拟环境」（同一批主机、IP、账号在不同数据源中一致出现），保证跨种类、跨数据源的关联有意义。

| mock 数据源 | 模拟对象 | 提供的种类 | 设计意图 |
|---|---|---|---|
| `demo-hids` | 主机安全平台（HIDS） | 资产（主机/进程/端口/账号/软件）、事件（进程启动/登录/文件）、告警、基线、风险（弱口令） | 字段命名风格 A；支持时间、主机 IP、进程名、等级下推 |
| `demo-edr` | 另一家终端安全（EDR） | 事件（进程启动/网络连接）、告警 | **字段命名与告警分类完全不同**，验证统一转换；只支持时间下推（其余条件本地过滤） |
| `demo-scanner` | 漏洞扫描器 | 漏洞、风险（暴露面/配置风险） | 漏洞按 CVE 关联 demo-hids 的主机与软件 |
| `demo-ndr` | 流量检测（NDR） | 事件（网络连接/DNS）、告警（C2/扫描/外泄） | 可配置为故障，演示部分失败 |
| `demo-intel` | 威胁情报平台 | 情报（IP/域名/哈希信誉） | 与 NDR 告警中的外联 IP/域名关联 |

数据量：最近 7 天，事件每源每小时数百到数千条（可配置），告警数十到数百条，资产数百条；时间分布带昼夜规律与突发。mock 接口实现各自厂商风格的认证、分页与过滤参数，并有对应的 SFP 包（`examples/packages/demo-*`）及 `datasets.yaml`、离线用例。

---

## 7. 对外与扩展

- `/oapi/v1/data/kinds`、`/oapi/v1/data/search`（同步：一次返回明细与逐源状态，限额更严）供外部系统与后续 MCP 使用；契约测试同 R6
- 审计：检索记录种类、条件摘要、设备数、拉取 / 命中行数、截断、耗时（不记录数据内容）；导出单独审计
- 性能基线：5 个 mock 源 × 最近 1 小时 × 每源 5000 行上限，端到端检索 p95 < 3s（本机），记录在报告中

---

## 8. 决策记录（数据面）

| # | 决策 | 理由 | 被否方案 |
|---|---|---|---|
| D19 | **定义统一、执行分离**：两种模式共用字典、转换定义、FilterSpec、结果格式与页面组件；API 模式由联邦检索器执行（下推 + Go 本地过滤 + 合并），采集模式由可插拔 SPL 查询引擎执行 | API 模式数据受拉取上限截断，聚合统计不可靠；经内存库执行 SQL 只是补偿厂商过滤差异，却引入方言、时间存储约定、会话内存与外部引擎依赖成本；精确分析属于采集模式 | API 模式也把归一化数据写入内存 SQLite 再由查询引擎执行完整 SPL |
| D20 | FilterSpec 与标准 QuerySpec `FilterNode` 同构（JSON 形态与运算符名称一致）；搜索栏语法为 SPL `search` 子集 | 保存的查询与使用习惯跨模式延续；采集模式直接映射，无需二次转换 | 自定义条件格式；API 模式也开放完整 SPL |
| D21 | 采集入库 SPL 查询引擎推迟到采集模式阶段引入（需具备内置 SQLite 方言与 Apache-2.0 兼容许可证） | 本期不引入未确定开源许可证的外部查询引擎依赖 | 本期即引入 |
| D22 | 数据种类字典（标准字段）+ 包内 `datasets.yaml`（下推与转换）两层；`collect` 段本期只校验 | 标准与实现分离；后续采集复用同一份转换定义 | 每个数据源自定义字段 |

---

## 9. 实施轮次

| 轮 | 内容 |
|---|---|
| R9 | 数据种类字典；SFP `datasets.yaml` 规范、校验与离线用例；FilterSpec 与搜索栏语法解析；联邦检索器（下推、归一、本地过滤、合并、会话）与 API；5 个 mock 数据源与对应包；OAPI；审计与权限 |
| R10 | 查询页面全部交互（实时检索 + 日志分析占位）；行级调查与「发起响应」联动；查询记录与保存；字段说明与语法说明；浏览器实际操作验收 |
| 后续 | 采集模式：可插拔 SPL 查询引擎（含 SQLite 方言）→ 采集器与持久表 → 日志分析页 SPL |
