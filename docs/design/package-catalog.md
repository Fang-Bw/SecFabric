# secfabric 厂商包目录、接口归类与 OctoBus 移植设计

> 主设计 `secfabric-design.md` 定义 SFP 协议与控制面，`data-query.md` 定义数据面。本文解决「怎么把大量真实厂商接入组织好、归好类、验证好」，并重新梳理控制台信息架构。
>
> 已拍板的核心设计决策：
>
> | 项 | 决策 |
> |---|---|
> | 菜单 | 四大块（设备管理 / 数据查询 / 响应控制 / 系统）+ 概览；相关页面合并为页内标签（D23） |
> | 包目录 | 本期实现：按分类 / 厂商目录维护，catalog 元数据标注内置 / 可选、来源、验证级别、mock；控制台浏览并一键安装；生成数据集与 mock 清单文档（D24） |
> | 接口归类 | 安全数据 → 数据集；响应状态 → 只读能力；设备运行状态 → `device.status.read`；配置 → 新增 `config` 种类；统计 → 新增 `metric` 种类；设备审计 → `event/audit`；敏感凭据接口 → 隐藏（D25） |
> | 事实来源 | flocks（Apache-2.0）+ OctoBus（实现 / proto / mock_upstream，可运行观察）+ 厂商公开文档；逐字段标注来源与验证级别，无来源字段不映射（D26、D27） |
> | OctoBus | 按类别分批移植为原生 SFP 包，并运行 OctoBus 对同一输入抓取上游请求做等价比对（D28） |
> | 采集查询引擎 | 采集模式启用前暂不引入外部 SPL 查询引擎（D21 不变） |

---

## 1. 信息架构（D23）

```
概览                      /
数据查询
  ├ 数据检索              /data-search        [实时检索] [日志分析]
  └ 能力查询              /query              按能力实时查询设备（含只读能力与原始只读操作）
响应控制
  ├ 发起响应              /response
  ├ 变更与审批            /changes            [待我审批 (n)] [全部变更]；详情 /changes/:id
  └ 防护策略              /policies           [保护清单] [护栏参数]
设备管理
  ├ 设备接入              /devices            设备列表 / 新建 / 详情（健康、运行状态、能力、数据集）
  └ 能力包                /packages           [已安装] [包目录] [导入] [能力目录]
系统
  ├ 用户与角色            /iam                [用户] [角色]；用户详情 /iam/users/:id
  ├ 开放接口              /openapi            [API Token] [API 文档]
  ├ 审计日志              /audit
  └ 系统配置              /settings           [Webhook] [关于]
```

- 分组顺序：概览 → 数据查询 → 响应控制 → 设备管理 → 系统，日常使用的检索与响应在前
- 18 个入口收为 12 个；分组可折叠，记住展开状态；标签页状态体现在 URL（`?tab=`），可直接链接
- **旧路径全部重定向**到新位置（`/approvals → /changes?tab=pending`、`/capabilities → /packages?tab=capabilities`、`/protected`、`/guardrails`、`/users`、`/roles`、`/tokens`、`/api-docs`、`/webhooks`、`/about`、`/packages/import`），书签与文档链接不失效
- 权限：分组只在用户至少能访问其中一项时显示；合并页面的标签按各自原权限显隐（例如只有 `change:approve` 的审批人进入「变更与审批」只看到可访问的标签）；后端权限不变
- 「待我审批」在导航上显示待办数徽标；命令面板同步新结构

## 2. 包目录（D24）

### 2.1 目录结构

```
packages/
  <category>/<vendor>-<product>[-<version>]/      # 一个产品版本一个包
    package.yaml  connector.yaml  operations/  capabilities.yaml  datasets.yaml  tests/
    interfaces.yaml                               # 接口归类清单（§3.2）
    upstream/                                     # 转换器原始产物（可重复生成，不手改）
    NOTICE  LICENSE  README.md
  catalog.json                                    # 生成：目录索引
mocks/   →  internal/mock/vendors/<category>/<vendor>-<product>/   # Go 实现，按包命名注册
docs/catalog/
  packages.md   datasets.md   capabilities.md   mocks.md            # 生成：清单文档（测试检查漂移）
```

分类（`category`）：`firewall`、`waf`、`ids-ips`、`ndr`、`apt-sandbox`、`hids`、`edr`、`vuln`、`asset`、`intel`、`honeypot`、`siem`、`identity`（零信任 / 堡垒机 / 审计）、`cloud`、`gateway`、`notify`、`demo`。现有 `packages/official/*`、`packages/converted/flocks/*`、`examples/packages/demo-*` 迁入该结构；转换器黄金测试的夹具路径随之调整。

### 2.2 catalog 元数据（`package.yaml` 加法式字段）

```yaml
catalog:
  category: waf
  vendor: { id: chaitin, title: { zh: 长亭科技, en: Chaitin } }
  product: { id: safeline-waf, title: { zh: 雷池 WAF, en: SafeLine WAF } }
  tier: optional               # builtin | optional
  sources: [flocks, octobus, vendor-docs]     # 事实来源
  verification: octobus-parity # device | vendor-docs | octobus-parity | octobus-impl | flocks | none（取最高已达成级别）
  mock: waf/chaitin-safeline-waf
  tags: [需求清单]
```

- **tier**：`builtin` 包随二进制首次启动自动安装（可禁用）；`optional` 包在「能力包 › 包目录」中浏览、查看能力 / 数据集 / 验证级别后一键安装。本期只有 demo 包为 builtin，常用厂商以后改一个字段即可
- 所有目录包 go:embed 进二进制（报告二进制体积变化；超过阈值再讨论外置目录）；安装仍走现有导入流程（校验、离线用例、审计），等价于导入同一份包
- **重复转换不得覆盖人工补充**：转换器只写 `upstream/`；包根目录的 operations / capabilities / datasets / interfaces 为人工维护层，按 operation id 覆盖或补充 upstream；重新转换产出差异报告供审阅
- `docs/catalog/*.md` 由 catalog 生成，包含：包（分类、厂商、版本、tier、来源、验证级别、操作数 / 能力数 / 数据集数）、数据集（种类 / 子类、可下推字段、字段来源级别、mock）、只读能力映射、mock 清单（认证 / 分页风格、故障注入）

## 3. 只读接口归类（D25）

### 3.1 去向

| 类别 | 去向 | 说明 |
|---|---|---|
| 安全数据（告警 / 事件 / 资产 / 漏洞 / 风险 / 基线 / 情报） | `datasets.yaml` → 数据种类 | 现有机制 |
| 响应状态（黑白名单、ACL、策略、地址组、WAF 站点 / 规则、隔离状态） | 响应控制的**只读能力** | 新增能力字典：`allowlist.read`、`network.address_group.read`、`network.policy.read`、`waf.site.read`、`waf.rule.read`、`host.isolation.read`（`blocklist.read` 已有）；与写能力配对用于 precheck / snapshot / verify，也在「能力查询」中可用 |
| 设备运行状态（CPU / 内存 / 磁盘 / 接口 / HA / 许可 / 版本） | 只读能力 `device.status.read` | 标准输出 schema；在「设备接入 › 详情 › 运行状态」展示，与 `device.health`（连通性）区分 |
| 网络 / 系统配置（路由、DNS、接口、VPN、对象、日志外发等） | 新增数据种类 **`config`** | 配置项归一，供配置核查与合规；泛化原预留的 `cloud_config` |
| 流量 / 攻击统计（Top-N、趋势、概览） | 新增数据种类 **`metric`** | 聚合值记录，可筛选、可导出，后续可做看板 |
| 设备审计日志（管理员登录、配置变更） | `event` 新增子类 **`audit`** | SOC 可查「谁动了设备」 |
| 身份 / 账号（零信任用户、组、在线会话） | `asset/account`、`event/login` | 现有种类 |
| 扫描任务 / 报告 | 能力（后续 `vuln.scan.*`） | 本期保留为原始操作 |
| 敏感凭据（API 密钥明文、恢复码、验证码、公钥下发等） | **隐藏** | `exposure: hidden`：不出现在能力查询、直调接口、OAPI 与界面 |
| 其他 | 原始只读操作 | 可在「能力查询 › 原始操作」直调 |

### 3.2 `interfaces.yaml`（每个包的归类清单）

```yaml
interfaces:
  - operation: abnormallogineventservice.geteventlist
    class: dataset            # dataset | capability | device-status | config | metric | audit | raw | hidden
    target: event/login       # 数据集 id、能力 id 或种类
    fieldSource: octobus-impl # 字段事实来源级别（§4）
    note: ...
```

`secfabric pkg classify <dir>` 输出覆盖率报告（各类数量、未归类、hidden 列表），catalog 文档引用该报告。

**兼容性（SFP v1 加法式，2026-10-07 复核补充）**：`interfaces.yaml` 对外部导入的包是**可选**的——缺失或不完整时照常导入，未归类的只读操作按 `raw` 处理并给出提示；已安装的旧包照常执行，不要求迁移。「每个 readonly 操作必须归类」只约束仓库内的目录包（由 catalog 构建与测试强制）。存在 `interfaces.yaml` 时：`hidden` 操作不得被任何能力或数据集引用，且不可直调。

### 3.3 新增种类字段模型（摘要）

- `config`：`config_type`（route / dns / interface / vpn / object / log_forward / ntp / ha …）、`object_name`、`object_id`、`enabled`、`summary`、`attributes`（JSON，原样保留结构化配置）、`last_modified`、公共字段；`event_time` 取采集时刻或配置修改时刻
- `metric`：`metric_name`（字典枚举：`traffic.bytes`、`session.count`、`attack.count`、`qps` …）、`dimension` / `dimension_value`（如 src_ip=1.2.3.4）、`value`、`unit`、`window_start`、`window_end`、`event_time`（= window_end）、公共字段
- `event/audit`：`operator`、`operator_ip`、`action`（login / logout / config_change / policy_change / user_change …）、`object`、`result`、`detail`

## 4. 字段事实来源与验证级别（D26、D27）

| 级别 | 含义 |
|---|---|
| `device` | 已在真实设备上用 live 用例验证 |
| `vendor-docs` | 来自厂商公开 API 文档 |
| `octobus-parity` | OctoBus 实现可运行，且请求等价比对通过（§5） |
| `octobus-impl` | 来自 OctoBus 实现 / proto / mock_upstream 的事实，未做运行比对 |
| `flocks` | 来自 flocks 插件定义：请求侧来自工具定义；响应字段仅当插件 `*.handler.py` 有明确解析逻辑，或工具 YAML `response_hints` 写明记录路径与字段名时可用（D33） |
| `first-party` | 我方自有定义（demo 与自有 mock：mock 本身即接口规范） |
| `none` | 无来源：**不得映射该字段**，只保留原始操作 |

- 包级 `verification` 取已达成的最高级别；数据集与能力绑定逐个标注；控制台与清单文档显示该级别，低于 `octobus-parity` 的显示「未经运行验证」
- **OctoBus 复用边界（D27，取代 D4 与 AGENTS §3 原规定）**：允许阅读 OctoBus 的实现、proto、测试与 mock_upstream，允许在本机运行以观察实际请求；只提取事实（路径、方法、参数、认证、分页、响应字段与结构、错误码）；**不得复制其代码、proto 原文、注释、文档文字**到本仓库，仓库内不包含任何 OctoBus 文件；我方 mock 自行实现（可参照其 mock_upstream 的数据结构事实）；`sourceRef` 标注 `octobus@<commit>:services/<name>#<Method>`
- 参考检出位置与固定提交登记在 `AGENTS.local.md`（不入库）

## 5. OctoBus 移植与请求等价验证（D28）

```
             同一组输入（由 proto 与 mock_upstream 推导的用例）
                 │                                   │
   OctoBus 服务（本机运行）                     secfabric 执行器（SFP 包）
                 │                                   │
                 ▼                                   ▼
          记录型上游（我方实现的 HTTP 录制器，返回 mock 响应）
                 │
                 ▼
        逐字段比对：method / path / query / 头（去除易变值）/ body（规范化 JSON）
        + 用同一上游响应比对两侧输出（OctoBus 输出 vs 我方 result 映射）
```

- 工具：`tools/octobus-parity/`（我方代码），通过环境变量指向本机 OctoBus 检出；不入库任何 OctoBus 文件；产出 `parity-report.json` 写入包目录的 `tests/parity/`（只含我方生成的比对结果）
- 签名 / 时间戳 / nonce 等易变部分按规则掩码后比对；无法运行的服务（缺运行依赖）降级为 `octobus-impl` 并在报告注明
- 每个移植包同时提供：operations（全部方法）、只读能力 / 写能力绑定（与能力字典语义一致的）、数据集（有字段来源的）、interfaces 归类、mock、离线用例

### 5.1 分批

**接入原则**：OctoBus 与 flocks 都没有对应事实的厂商 / 接口**暂时不接**（不以厂商公开文档单独补接）；**已接入的常用厂商先完善支持**，再推进新批次。

**优先级原则**：优先主流 / 常用厂商；相对小众、尚未支持的厂商暂缓，按需再迁移。各批次内先做主流厂商（国内：深信服、奇安信、华为、绿盟、天融信、山石、启明星辰、安恒、长亭、微步、360；云：阿里云、腾讯云；国外：Fortinet、Cloudflare、F5 等），小众厂商列入暂缓清单并在 `docs/catalog/packages.md` 标注。

| 批次 | 范围 |
|---|---|
| R12 | flocks 13 个包（11 个产品）：全部只读接口归类；数据集 / 只读能力 / 运行状态 / config / metric / audit 映射；mock；重叠产品（雷池、深信服 AF / FW、奇安信 SecGate3600、火绒、aTrust、微步 OneSIG）用 OctoBus 补字段并做等价比对 |
| R12b | 华为云 WAF（OctoBus `huawei__waf`：IP 黑白名单、规则、策略、实例、封禁 / 解封）。**暂缓**：牧云、洞鉴（非热门）、360 防火墙、360 WAF（OctoBus 无对应） |
| R12c | **已接入常用厂商完善支持**：雷池、深信服 AF、奇安信 SecGate3600、火绒、aTrust、微步 OneSIG、华为云 WAF——补齐 OctoBus 覆盖的写能力（封禁 / 解封、地址组成员、主机隔离、会话阻断 / 踢下线等，完整 precheck / snapshot / verify / rollback）与剩余只读方法；parity 差异逐项定性（我方错误 / 参考局限 / 版本差异）并修正我方错误；厂商支持矩阵文档；多设备联动响应端到端 |
| R13a | 菜单顺序调整；需求清单防火墙：山石 FW（R4 / R6 / R10）、迪普 FW、深信服 AF 8.0.35R1 / 8.0.45 / 8.0.95（OctoBus 的 FW 与 AF 为同一 API 产品线，纳入 AF 版本系列）。**绿盟 NGFW 暂缓**：OctoBus 实现为 SSH + NETCONF，SFP v1 仅 HTTP；待需要时以「NETCONF 传输」扩展单独立项（见主设计 §14） |
| R13b | 需求清单 WAF 与主机：山石 WAF、安恒明御 WAF、绿盟 WAF、F5 AWAF、青藤 HIDS v3.4 / v5 |
| R13c–R13g | 青藤真机（万相 3.4.1.58、深睿 5.1.6.22 / 5.1.9.0）与通用真机验证框架；状态类时间语义（D32）、限流等待、数据集超时；已存储包存储格式版本（升级兼容）；并行批次共享改造（测试与数量无关、Demo 显式 opt-in）；协议补齐：请求体 form / xml / text、AES-CBC / HMAC-MD5、TC3 / 火山 / BCE 签名比对、参考进程强制网络隔离、目录暂缓服务登记（`packages/deferred.yaml`） |
| B1–B5（原 R14–R17，2026-10-08 合并） | 5 个 worktree 并行：B1 情报 / 沙箱 / 蜜罐 22 包；B2 防火墙 / WAF 27 包；B3 IDS / IPS / NDR / APT / EDR 20 包；B4 漏洞 / 资产 / 身份 / 堡垒机 18 包；B5 SIEM / 日志 / 网关 / 云 18 包。目录合计 137 个可安装包 + 14 个暂缓登记。multipart / 二进制上传方法不支持（不声明可调用操作，README 登记）；通知 / IM 仍归入通知扩展点评估 |
| R14（D7 / D33） | flocks 内置 12 个设备插件纳入：微步 TDP 3.3.10（告警流水线上游，优先）/ OneSEC 2.8.2；奇安信天眼 4.0.14 SP2 / NGSOC 4.15.1（工单映射 `incident`）；深信服 EDR / XDR 2.2 / SIP v92 / AF 8.0.106；TIP / OneSandbox / OneSIG / 青藤 3.4.1.66 与已有包交叉核对。与 OctoBus 重叠者比对并修正；按厂商分 3 个并行 worktree |
| R15（D34） | flocks 内容清理与标准化：移除 `third_party/flocks/`；25 个 flocks 来源包标准化为单层标准包（命名 / 标题 / README 重写），与 OctoBus 同产品包合并；360 / 洞鉴 / 牧云在代价不大时同样标准化保留 |

## 6. 决策记录

| # | 决策 | 理由 | 被否方案 |
|---|---|---|---|
| D23 | 控制台四大块 + 概览，相关页面合并为页内标签，旧路径重定向 | 入口从 18 个收为 12 个，按用户任务组织 | 仅分组不合并 |
| D24 | 包按分类 / 厂商目录维护，catalog 元数据控制 builtin / optional，嵌入二进制，一键安装走现有导入流程；转换器只写 `upstream/`，人工层不被覆盖；清单文档生成 | 规模化维护数百个包；内置 / 可选切换零代码 | 平铺目录；手写清单 |
| D25 | 只读接口分流（数据集 / 只读能力 / device.status.read / config / metric / event/audit / hidden / raw） | 非安全数据也有明确归宿；敏感接口默认不暴露 | 只映射安全数据，其余忽略 |
| D26 | 字段级来源与验证级别，无来源不映射 | 防止臆造字段；验证程度对用户透明 | 推断字段并统一视为可用 |
| D27 | OctoBus 可读实现 / proto / mock_upstream 并可运行，只取事实不复制表达；取代 D4 | 厂商接口是标准协议事实；覆盖面与准确性显著提升 | 仅用公开 OpenAPI（原 D4） |
| D28 | OctoBus 移植以请求等价比对为验证标准 | 用可运行的参照实现证明请求构造正确 | 只靠离线用例 |

## 7. 实施轮次

| 轮 | 内容 |
|---|---|
| R11a | 信息架构重组（§1）；包目录结构迁移、catalog 元数据、目录 API、「能力包」页（已安装 / 包目录 / 导入 / 能力目录）、一键安装、builtin 自动安装；清单文档生成；转换器 upstream / 人工层分离 |
| R11b | 种类与能力扩展（event/audit、config、metric、`device.status.read`、响应只读能力族）；`interfaces.yaml` 与 `pkg classify`、hidden 执行拦截；mock 框架（按包注册、`secfabric mock <pkg>`）；`tools/octobus-parity` 并在雷池、深信服 AF 两个现有包上跑通 |
| R12–R13g、B1–B5 | §5.1 分批 |

## 8. 待办登记（暂缓处理）

### 8.1 待事实来源的数据集

以下产品只交付原始操作。插件（flocks）与 OctoBus 都没有记录字段事实，按 D26 / D33 不做归一化；需要取得厂商 API 手册或真机响应样本后再补。在此之前，可以通过原始操作查询。

| 产品 | 包 | 待补数据集 |
|---|---|---|
| 微步 TDP 3.3.10 | `threatbook-tdp-v3-3-10` | MDR 告警、主机威胁告警、外部攻击（alert）；日志检索（event）；登录弱口令、接口风险（risk）；域名 / 主机资产（asset） |
| 微步 OneSEC 2.8.2 | `threatbook-onesec-v2-8-2` | EDR 告警、威胁（alert）等 |
| 奇安信 NGSOC 4.15.1 | `qianxin-ngsoc-v4-15-1` | 告警、工单（映射 `incident`）、资产、风险、漏洞 |

另：除青藤外，其余厂商都只有 mock 与参考比对，没有真机验证；青藤万相 3.4.1.66 与蜂巢暂不处理。

### 8.2 平台能力缺口（已登记，暂不排期）

| 缺口 | 影响 | 当前处理 |
|---|---|---|
| HTML 登录 + CSRF 会话 | 奇安信天眼（Tianyan）等 | 隐藏占位，外部提供会话 |
| RSA 浏览器登录、验证码 / 交互式登录 | 360 EPP、深信服 EDR 等 | 隐藏占位 |
| HTML 表格等非 JSON 响应解析 | 绿盟 IDS 等 | 隐藏占位 |
| multipart 上传、二进制文件下载、SSE 流式响应 | 多个包的上传、PCAP / 报告下载、AI 研判流 | 不声明可调用操作，或保留 hidden 占位，并在 README 登记（D34 / R13g 规范） |
| NETCONF 传输 | 绿盟 NGFW | 暂缓（主设计 §14 预留扩展点） |
| 采集模式（内置 SPL 引擎） | 内置采集与日志分析 | 维持 D21（不拆分为先入库），待可插拔查询引擎引入 |
| 按操作区分连接配置、受控服务发现、通用指标 / 应用日志子类型 | Wazuh Manager、Kibana space、OpenStack、Prometheus / OpenObserve | B5 批次提议，未排期 |
| 转换器剩余缺口 | 18 条转换器缺口（动态路径、二进制结果）、11 条协议缺口 | 见 `docs/conversion-coverage.md` |
| 参考实现比对剩余报错或无法比对 | 约 95 例，多为 OctoBus 自身缺陷 | 已逐例定性，暂不反馈上游 |
| 审计工具的前置状态场景 | mock 审计中依赖前置状态的「预期不适用」项 | 由独立测试证明，审计工具暂不支持场景准备 |
