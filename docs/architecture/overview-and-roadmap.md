# SecFabric 整体架构、文档地图与状态清单

> 基线快照：基线提交 `530a35b`（R28a/R28b 合并后）+ 当前工作区评审加固与界面迭代（2026-12）。
> 本文档作为 SecFabric 当前全貌的单一索引，涵盖**最新架构视图、全仓文档地图、已完成能力矩阵、活跃 TODO 与技术债、以及明确暂缓项登记簿**。
> 指标统计与清单明细以 `make catalog` 生成的 `docs/catalog/*` 文件为权威来源。

---

## 1. 系统总体架构（Post-R28b）

SecFabric 已从最初的「安全响应控制面」（R1–R6）演进为**控制面 + 联邦数据面 + CMDB/ITSM 派单闭环 + 156 包目录**四位一体的单二进制开源平台：

```mermaid
flowchart TB
  subgraph Clients["调用方"]
    UI["Web 控制台 (React 19 SPA / go:embed)"]
    OAPI["外部 SOAR / 脚本 / ITSM (/oapi/v1 Token)"]
    MCP["AI Agent (/mcp 预留提案)"]
  end

  subgraph Edge["HTTP 入口层 (go-zero REST)"]
    MW["Middleware: RequestID -> 限流(有界周期释放) -> 认证(Session/Token) -> 默认拒绝RBAC -> CSRF/Body限制"]
  end

  subgraph Domains["核心领域服务"]
    IAM["IAM / RBAC(按权限隔离作用域) / Audit 哈希链 / AES-GCM 密钥环"]
    Cat["包目录 (156 内嵌包) & Registry / Device 管理"]
    DataQ["联邦数据检索 (10 活跃数据种类, 下推+CEL归一+本地过滤+进程内会话缓存)"]
    Query["能力查询扇出 (29 标准能力 + 厂商扩展)"]
    Change["响应变更管道 (护栏 -> Plan -> L1/L2 审批 -> Apply -> Verify -> Rollback/TTL)"]
    Dispatch["派单规则引擎 (FilterSpec -> CMDB asset.lookup 缓存 -> 防洪闸 -> 协作变更/L2联动)"]
    Notify["Signed Webhook 投递器 (接入 egress 策略)"]
  end

  subgraph Kernel["声明式执行内核"]
    Spec["pkgspec (SFP v1 / 8 JSON Schema 缓存)"]
    Expr["expr (CEL 成本上限 / Stage Env 缓存)"]
    Exec["executor (HTTP / 6 认证策略 / Singleflight 会话 / 分页 / 重试 / 同源出站锁定 / 脱敏)"]
  end

  subgraph Storage["元数据与并发协调"]
    DB[("SQLite 默认(单写连接+WAL) / PostgreSQL (9 迁移, 20 sf_* 表, DB 租约)")]
  end

  subgraph Targets["外部目标系统"]
    SecDev["防火墙 / WAF / EDR / HIDS / NDR / SIEM / 漏洞 / 情报 / LB / 云安全"]
    Ops["CMDB (NetBox / 蓝鲸 / ServiceNow / iTop / 维易 / Ralph)"]
    ITSM["ITSM (ServiceNow / Jira / 禅道 / GLPI / 蓝鲸 / iTop)"]
  end

  UI --> MW
  OAPI --> MW
  MCP -.-> MW
  MW --> IAM & Cat & DataQ & Query & Change & Dispatch & Notify
  DataQ & Query & Change & Dispatch --> Exec
  Dispatch --> Query
  Dispatch --> Change
  Change --> Notify
  Exec --> Spec & Expr
  Exec --> SecDev & Ops & ITSM
  IAM & Cat & Change & Dispatch & Notify --> DB
```

### 关键运行时边界与多副本已知限制
1. **单二进制零外部依赖起步**：内嵌 React 控制台、156 个可安装 SFP 目录包（`packages/catalog.zip`）、8 份 SFP JSON Schema、29 项标准能力字典、10 项活跃数据种类字典、OpenAPI 3.1 基础文档及纯 Go SQLite。
2. **PostgreSQL 多副本（状态：`done-with-limits`）**：
   - 支持切换 PostgreSQL 并由 `sf_lease` 数据库租约协调后台调度（TTL 回滚、健康探测、Webhook 投递、协作变更恢复）。
   - **已知限制**：(a) 联邦数据检索会话（`internal/dataquery/session.go`）存放在进程内存中，多副本部署需开启实例粘性会话（切换副本时需重新检索）；(b) 内存限流桶与设备登录 `singleflight` 仅在单进程内生效；(c) `auth.Transaction` 当前在 PostgreSQL 上持全局咨询锁 `lockIdentity`，且需完成多副本护栏状态与 fencing 审计（均已列入 §5 TODO）。
3. **四层隔离**：
   - 控制面写操作经「护栏 → 计划预览 → L1 自动 / L2 职责分离审批 → 设备租约锁执行 → 回读验证 → 失败自动补偿 / TTL 到期回滚 → 漂移告警」。
   - 协作类写能力（`ticket.*`，D37）豁免封禁目标护栏与不可逆强制 L2，默认 L1，保留 `reason`、独立派单速率额度（R28a）、幂等、审批与审计。
   - 数据面坚持「定义统一、执行分离」（D19）：当前为外部 API 联邦实时检索（不落库），采集入库模式（可插拔 SPL 查询引擎）已预留 `collect` 协议段与 `FilterSpec` 同构条件模型。
   - 凭据与出站隔离：AES-256-GCM 加密存储 + `env:` 白名单前缀（D14）+ `egress.Policy` 统一约束设备执行器与 Webhook 通知。

---

## 2. 全仓文档地图（单一事实来源）

| 类别 | 权威文档 | 维护策略 |
|---|---|---|
| **项目入口与贡献** | [README.md](../../README.md)、[README.en.md](../../README.en.md)、[CONTRIBUTING.md](../../CONTRIBUTING.md)、[SECURITY.md](../../SECURITY.md)、[CHANGELOG.md](../../CHANGELOG.md)、[AGENTS.md](../../AGENTS.md) | 随大版本/核心能力演进同步更新 |
| **工程规范与架构演进** | [开发规范](../guides/development-standards.md)、**本文档**（架构与状态总览）、[综合调研与架构建议（非约束性提案）](design-research-and-recommendations.md) | 长期演进的活文档（Living Docs） |
| **对外规范与使用指南** | [SFP v1 规范](../spec/package-v1.md)、[只读组合规范](../spec/readonly-composition.md)、[能力字典（生成）](../spec/capabilities-v1.md)、[数据种类字典（生成）](../spec/data-kinds-v1.md)、[OAPI 指南](../guides/oapi.md)、[错误码表](../api/error-codes.md)、[包开发指南](../guides/package-authoring.md)、[部署指南](../guides/deployment.md)、[快速开始](../guides/quickstart.zh-CN.md)、[数据检索指南](../guides/data-search.md)、[真机测试](../live-testing.md) | 对外契约与用户文档；带「生成」标记的由 `make catalog` 维护 |
| **目录清单（全自动生成）** | [包清单](../catalog/packages.md)、[数据集清单](../catalog/datasets.md)、[能力绑定](../catalog/capabilities.md)、[厂商清单](../catalog/vendors.md)、[Mock 清单](../catalog/mocks.md)、[Mock 审计](../catalog/mock-coverage.md)、[数据源验收](../catalog/datasource-acceptance.md)、[实验室验证](../catalog/lab-verification.md)、[告警等级映射](../catalog/alert-severity.md) | **禁止手改**，由 `make catalog` / `make mock-audit-check` / `make datasource-acceptance` 生成 |
| **历史设计档案** | [主设计（含 D1–D40）](../design/secfabric-design.md)、[数据面设计](../design/data-query.md)、[包目录设计](../design/package-catalog.md)、[配置 CIM](../design/config-model.md)、[CMDB & ITSM](../design/itsm-cmdb.md)、`docs/conversion/` | **决策记录（D1–D40）与设计留档**；当前实现细节以活文档与生成清单为准 |

> **说明**：`docs/deployment.md` 仅为指向 [docs/guides/deployment.md](../guides/deployment.md) 的兼容跳转桩；历史设计文档中涉及 R1–R6 早期边界、旧 `third_party/flocks/` 与 `upstream/` 分层模型的段落已被 **D27 / D34** 取代。

---

## 3. 已完成能力全景矩阵（R1–R28b）

### 3.1 平台与基础设施

| 维度 | 状态 | 当前事实（已核实） |
|---|---|---|
| **迭代轮次与架构决策** | `done` | 完成 **R1–R28b**（含并行批次 B1–B5、C1–C3、M1–M3、S1），已沉淀 **D1–D40** 架构决策 |
| **数据库与迁移** | `done` | **9** 组 SQLite / PostgreSQL 双方言可逆迁移（`0001_init`–`0009_dispatch_quota`），**20** 张 `sf_*` 平台表 |
| **身份与权限（IAM/RBAC）** | `done` | 本地认证（Argon2id + 密码策略 D18 + 登录组合限速 D17 + 会话/Token）、**21** 个权限点、**5** 个内置角色、**按权限隔离的数据作用域（`ScopeFor`）**、作用域化 `role:manage` 防提权边界、职责分离审批、防篡改哈希链审计与外部 Checkpoint |
| **HTTP / OAPI 契约** | `done` | `internal/rbac/routes.go` 全量默认拒绝路由登记、**/oapi/v1 共 17 个端点**（其中 `openapi.json` 为公开只读契约端点，其余 16 个仅接受 API Token）、内嵌动态 OpenAPI 3.1 文档与控制台 API 文档页 |
| **响应控制与派单闭环** | `done` | 护栏（保护清单/合法性/私网权限/网段宽度 D16/TTL/手动与派单双速率额度 R28a/批量规模）、L0/L1/L2 分级与审批、设备租约锁、回读校验与失败补偿、TTL 自动回滚、漂移检测、Webhook 签名投递、派单规则引擎（FilterSpec + `asset.lookup` 60s 缓存 + 去重合并/限流/抑制防洪闸 + L2 审批单向联动工单） |
| **多副本高可用（PG）** | `done-with-limits` | 支持 PostgreSQL 与 `sf_lease` 租约协调；尚需拆解 `lockIdentity` 全局读锁、审计内存态护栏与引入租约 fencing（见 §5） |
| **数据面（API 实时联邦）** | `done` | **10** 个活跃数据种类（`alert`/`asset`/`baseline`/`config`/`event`/`incident`/`intel`/`metric`/`risk`/`vulnerability`）+ 2 个预留（`email`/`flow`）；SPL 搜索栏子集 ⇄ FilterSpec 双向同步、条件下推 + 本地校验、状态类/事件类时间语义（D32）、字段分布/时间直方图/分组计数/CSV&JSON 导出、保存查询与历史 |
| **SFP 内核与开发工具** | `done` | **8** 份 draft-2020-12 Schema、6 种声明式认证（含 `before`/`skipIf`/`apply.sign`）、多编码请求体（JSON/Form/XML/Text）、`compose` 只读组合、离线测试 `pkg test`、只读真机 `pkg test --live`、实验室写验证 `tools/labverify`（D40）、OctoBus 等价校验 `tools/octobus-parity`、flocks/OpenAPI 转换器、离线许可证门禁（100 Go 模块 + 421 npm 包） |

### 3.2 设备包目录、能力与验证覆盖（口径统一，以 `docs/catalog/*` 为准）

| 指标 | 数值 | 明细 |
|---|---|---|
| **可安装目录包** | **156** | **150 可选厂商/开源/云/情报包 + 6 内置演示包**；覆盖 **65** 家厂商、**19** 个分类、**6** 大分组（安全 93 / 开源 21 / 云 17 / 运维流程 13 / 公共情报 6 / 演示 6）；`versions.lock` 历史记录 3,317 条 |
| **操作 / 数据集 / 能力绑定** | **4,628 / 294 / 306** | 294 个数据集覆盖 **106** 个包（config 98、asset 77、alert 26、intel 25、vuln 24、event 17、risk 11、incident 7、metric 4、baseline 3、厂商扩展 2）；29 项内置能力中 27 项有绑定（306 条绑定覆盖 111 包，其中写能力 95 条：可逆 63 / 不可逆 32） |
| **验证级别分布（156 包）** | 7 级透明标注 | `octobus-request` 60、`octobus-impl` 57、`flocks` 11、`vendor-docs` 9、**`device` 8**、`first-party` 6、`octobus-parity` 5 |
| **已达 `device` 级真机/实验室验证（8 包）** | **8**（注：能力级覆盖存在差异） | `qingteng-hids-v3-4`（只读真机）、`netbox-v4`、`itop-cmdb-v3`、`veops-cmdb-v2`、`ralph-v3`（CMDB 只读）、`glpi-v11`、`itop-itsm-v3`、`zentao-v1`（ITSM 读写实验室验证；其中 `zentao` 原生工单、`glpi` 普通权限待补测，详见 [lab-verification.md](../catalog/lab-verification.md)） |
| **Mock 与验收覆盖** | **156 / 156** | 全部 156 个可安装包配备 Mock（`internal/mock/vendors/` 含 159 个子包目录，其中 143 个可选包接入 `demo --vendors`）；`make mock-audit-check` 912 项检查 **0 缺口**；[datasource-acceptance.md](../catalog/datasource-acceptance.md) 覆盖 131 个数据源包 **0 未解释失败** |

---

## 4. 本轮代码与界面评审已落地加固（摘要）

> 详细测试证据见最终验收报告与对应回归测试文件；正式发布前安全相关修复须同步写入 `CHANGELOG.md` Security 段。

1. **安全与权限边界**：
   - **跨角色绑定作用域隔离**（`rbac/principal.go`、`auth/common.go`、`auth/token.go`）：`WithActor` 按校验的 `permission` 使用 `ScopeFor(permission)` 收窄作用域，消除 `viewer@all + operator@staging ⇒ operator@all` 跨绑定权限范围溢出（`/auth/me` 继续返回并集保持 DTO 兼容）。
   - **作用域化 `role:manage` 防提权与并集包含**（`rbac/scope.go`、`admin/bindings.go`、`admin/roles.go`）：支持多绑定并集覆盖检查（保留跨标签键相关性）；作用域受限管理者禁止自绑定、禁止绑定全局管理权限角色、禁止修改全局角色定义及删除超范围绑定。
   - **未认证限流器防锁死**（`middleware/limiter.go`）：被拒请求不再刷新 `seen`，满周期空闲桶立即释放。
   - **Webhook 出站隔离与队列健壮性**（`notification/webhook.go`、`svc/servicecontext.go`）：接入 `egress.Policy`（禁用环境代理、保存与投递双校验）、`JOIN enabled = true` 消饥饿、禁用时取消 `pending` 投递、投递结果用条件 `Updates` 避免复活已删记录、落库使用 `WithoutCancel`。
   - **保护清单双向域名匹配**（`change/guards.go`）：大小写/尾点/IDNA/通配前缀归一 + 双向父子域拦截；`change.scoped` 批量查询且缺设备返回 `404`；`dispatch` `ruleInScope` 同时校验 `Target` 与 `CMDB`；子 Token 有效期受父 Token 约束。
2. **执行内核与核心路径性能**：
   - `executor/auth.go` `singleflight` 登录隔离首个等待者取消并按 `steps × http.timeout` 保留多步登录单次 attempt 预算；`executor/response.go` 修复 `cursor + hasMore` 游标推进；`capability/runner` 消除类型断言 panic；`webui` + `customroutes.go` 贯通 `HEAD` 支持并消除额外拷贝。
   - `schema.Compile`、`pkgspec` 8 份静态 Schema、`expr.Engine`（`RWMutex` + Stage `*cel.Env` + 锁外编译 + 有界缓存）、`device/execute.go`、`dispatch/targets.go`、`oapi/document.go`、`pkgspec/datasets.go` 热路径缓存与复用；`change.scan` 索引化条件查询（含空 `ids` 防护）、`catalog/service.go` 显式列投影、`device.List` 先作用域分页再转 DTO、`auth.AuthenticateToken` 1 分钟节流 + 只读快照、`admin.VerifyAudit` 通过 `auth.ReadSnapshot` 移出全局写锁、`dataquery/session.go` 锁外估算大小。
3. **发布、前端容错与整体 UI 迭代**：
   - 修复 `tools/release/smoke.py`（9 台默认 demo 设备 + 数据检索冒烟）与 `tools/release/build.py`（动态纳入 19 个分类）；`-s -w` 使二进制从 59 MB 降至 43 MB。
   - 修复 `dispatch` `/data/kinds` 无权限 403、`ChangePage` 尊重 `expireAt` 与报错停轮询、`DeliveryList` 禁用停轮询与测试后刷新、`QueryClient` 按 HTTP 4xx 状态跳过重试且 `['me']` `staleTime: 0`、布局内路由级 `ErrorBoundary`；并联合完成全站 Light/Dark 整体界面设计迭代。

---

## 5. 活跃 TODO 与优先级化技术债

> 原则：按安全/正确性/工程效率排序，**不提前过度设计，按需分批推进**。

### P0 / P1 — 下一阶段重点治理

| 项 | 问题与位置 | 建议方案 |
|---|---|---|
| **PostgreSQL 锁粒度拆解** | `auth/common.go` 多数 `WithActor`（含纯读接口）仍持单一全局独占咨询锁 `lockIdentity`；`ChangePassword`/`CreateUser`/`ResetPassword` 在锁内跑 Argon2id | 拆分 `WithActorRead`（MVCC 无锁读）与写事务（行锁 `FOR SHARE`/`FOR UPDATE`）；Argon2id 移出事务并用哈希版本 CAS 更新 |
| **多副本内存态与护栏审计** | 进程内限流桶、租约续约无 fencing token、数据检索会话在内存 | 审计各护栏在多副本下的落库/租约语义；写入携带 lease generation fencing 并在 TTL 安全余量前停工；限流器桶满回落与分布式文档明确 |
| **Webhook 与出站 DNS 重绑定纵深防御** | `egress/policy.go` 仅按 URL `Hostname()` 校验，无直连 `DialContext` 解析 IP 拦截 | 无代理直连场景在 `DialContext` 增加可选私网/元数据 IP (`169.254.169.254`) 防护开关 |
| **缺失数据库索引、外键 409 与租约 `TryWith`** | `sf_webhook_delivery(webhook_id, id)`、`sf_change_target(device_id)`、`sf_approval(approver_id)`、`sf_dispatch_record(rule_id, created_at)` 等缺索引；部分 FK 删除返回 500；备节点租约忙轮询 | 新增 `0010_indexes` 双方言迁移（含 `UNIQUE(prev_hash)` 冲突重试评估）；FK 删除映射 `409 SF_CONFLICT`；`lease.TryWith` + PG 数据库时间；清理过期 `sf_session` / 历史投递；SQLite 读写连接池拆分 |
| **变更与派单列表 SQL 分页优化** | `change.List`、`dispatch.ListRecords`、`dispatch.ListRules` 仍先全表查询再水合与内存分页 | 结合作用域过滤改为 SQL 分页 + `WHERE change_id IN ?` 批量水合 |
| **Go 工具链基线评估与 CI 门禁补齐** | `go 1.24.0` 需跟进受支持安全补丁版本；`.github/workflows/ci.yml` 缺 `catalogbundle/cataloggen -check`、`mock-audit-check`、`tools/vectors`、`internal/webui/dist` 漂移、离线文档断链与 Playwright 冒烟；41% 前端 TS 未被 `tsc -b` 覆盖 | 登记 Go 版本演进决策；扩展 `tsconfig` 覆盖测试文件；拆分为并行 CI Job 并纳入漂移与冒烟门禁 |

### P2 — 工程效能、可观测性、前端架构与数据质量

| 项 | 现状 | 建议方案 |
|---|---|---|
| **生产运维与供应链完备度** | 缺统一 `/metrics`（Prometheus）、多密钥轮换与 K8s Secret `0440` 挂载兼容、备份恢复演练文档、发布签名/SBOM 与第三方导入包信任模型说明 | 按需分批补齐（`secret.Keyring` 多密钥 + `&0007` 权限检查、基础指标暴露、发布产物 SBOM 与签名） |
| **前端代码分割、轮询与 i18n 收敛** | `App.tsx` / `merged.tsx` 急切导入大部分页面；`dispatch/editor.tsx` 引入 `data-search/`；首页 `ChangeOverview` 多请求轮询；12 份分散 `*-i18n.ts`；43 份 `playwright.*.config.ts` | 全路由 `React.lazy` + 抽离轻量 `filter-builder`；合并首页状态查询；收敛 `locales/{en,zh-CN}` + 键值一致测试；收敛为 1 份 `playwright.config.ts` + 4 个领域 project |
| **生产镜像裁剪（`-tags nomock`）** | 生产二进制内置 159 个厂商 Mock 目录包 | 增加 `//go:build !nomock` 标签（`nomock` 构建下 `demo --vendors` 明确报错），CI 双 tag 验证 |
| **R18 差异、告警等级与真机验证扩面** | R18 仍有 13/30 条差异未处理（含 `nist-nvd-v2` CVSS v4.0、`first-epss-v1`）；148/156 包未做真机/实验室验证；`blueking-cmdb`/`blueking-itsm`/`zentao` 原生工单/`glpi` 普通权限待补测 | 按厂商优先级与真机环境逐步补齐，并让 `make catalog` 产出统一统计摘要减少手写数字漂移 |
| **CMDB `asset.lookup` 进程内去重与细节打磨** | `asset_cache.go` 缺进程内 `singleflight` 与负缓存；部分 R26/R27 合并复核细节（OAPI 字段补齐、`migrate down` 二次确认等） | 结合功能迭代顺手消化，不单独开重型重构 |

---

## 6. 明确暂缓项登记簿

以下能力明确暂缓，架构已按需预留边界，触发对应前置条件并经决策拍板前不投入实现：

| 暂缓项 | 依据（决策 / 来源 / 日期） | 暂缓原因与解冻前提 |
|---|---|---|
| **采集入库模式与内置 SPL 查询引擎（日志分析页 / 完整 SPL）** | 已拍板：D19–D21 | 依赖可插拔 SPL 查询引擎（含 SQLite 方言与 Apache-2.0 兼容许可证明确） |
| **定时检索自动触发派单** | 已拍板：D38、`itsm-cmdb.md` §3.4 | 依赖采集入库（D21）；当前支持手动、OAPI 与 L2 变更事件三种触发 |
| **暴露面路径拼接与影响面预检** | 已拍板：D35、D36、`config-model.md` §0 | 依赖采集入库汇聚全网配置与 CMDB 资产；R20/R21 已完成输入模型归一化 |
| **CMDB 与安全设备未接入资产比对** | `itsm-cmdb.md` §0 | 依赖采集入库持久化资产台账 |
| **告警降噪聚合 / 事件关联引擎** | `itsm-cmdb.md` §0 | 由上游 SOC / SIEM 或 AI Agent 承担；SecFabric 接收单条或已聚合事件 |
| **ITSM 审批双向同步** | 已拍板：D38、`itsm-cmdb.md` §3.5 | 本期单向建变更单与追加状态评论，审批动作保留在 SecFabric 内（外部 ITSM 可经 OAPI `/approve` 回调） |
| **进程外插件传输（`go-plugin` / Wasm）** | 已拍板：D9、D15、`secfabric-design.md` §14 | 当前已发布的 156 包无插件缺口（暂缓清单中部分受阻项待独立评估）；出现真实刚需时另立决策 D41+ |
| **MCP 出口（`/mcp`）** | 预留待立项：`secfabric-design.md` §14（未决，需新 D 决策） | 待完成多副本护栏审计与间接提示注入防护设计（见 [调研提案](design-research-and-recommendations.md) §2.4）后再立项 |
| **NETCONF over SSH 传输** | 预留待立项：`secfabric-design.md` §14、`packages/deferred.yaml` | 独立协议族（需 SSH 主机密钥 pinning 与非 HTTP 出站策略），阻塞绿盟 NGFW 及部分华为/H3C 设备，按需单独立项 |
| **外部身份源（OIDC / LDAP）与多通道通知（企微/钉钉/飞书/邮件）** | 预留待立项：`secfabric-design.md` §14、`itsm-cmdb.md` §4 | 已预留接口；当前以本地身份 + 签名 Webhook 为基线 |
| **SFP 协议非标准扩展缺口（Backlog）** | `package-catalog.md` §8.2、`conversion-coverage.md` §3 | Multipart 上传、二进制/PCAP 下载、SSE 流式响应、HTML 登录+CSRF/表格解析、验证码/交互登录、完整 CookieJar 语义、操作级独立连接配置（B5 提议） |
| **预留数据种类与未绑定能力（Backlog）** | `data-kinds-v1.md`、`capabilities-v1.md` | `email` / `flow` 数据种类；`vuln.scan.*` 能力族；`network.block_domain` / `unblock_domain`（待厂商绑定） |
| **暂缓厂商包与待资料产品** | `packages/deferred.yaml`、`itsm-cmdb.md`、`package-catalog.md` §8.1 | 14 个 `deferred.yaml` 小众/受阻服务；蓝凌 EKP / 优维 EasyCMDB（待客户文档）；BMC Helix（2026-10-19 决定不做）；GLPI 11 资产（R25c 评估不做）；3 个 flocks 来源包（TDP/OneSEC/NGSOC）待字段事实数据集；山石/深信服/迪普/安恒 NAT 手册；ITSM 第二期版本线 |
