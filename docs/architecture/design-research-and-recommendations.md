# SecFabric 综合行业调研与架构演进提案

> **文档性质声明**：本文为行业横向调研与**非约束性架构演进提案**，不覆盖既有决策 D1–D40。其中涉及协议扩展、新运行时或新对外入口（如 OCSF 投影、Wasm、NETCONF、`/mcp`）的建议，正式采纳落地前均须经评审并登记新决策（D41+）。
> 外部产品信息核对日期：2026-12（基于各项目公开官网与文档）。

---

## 1. 行业坐标与横向能力对照

当前安全设备接入与自动化编排领域分化为四类典型架构，下表仅做有限维度的架构与能力对照（非排名）：

| 参考产品 / 开源项目 | 核心定位 | 连接器范式 | 联邦查询与归一化 | 写操作安全治理 | 部署形态（核对日期 2026-12） | 对 SecFabric 的启示 |
|---|---|---|---|---|---|---|
| **Synqly**（`synqly.com`） | 商业统一安全 API 与 AI Agent 集成平台 | 托管/内嵌适配器 + 分类统一 API | 实时联邦查询 + **OCSF** 归一化 | 租户隔离、凭据保险库、MCP 集成 | 云 SaaS + **Synqly Mesh Embedded**（支持 Kubernetes / 自托管 / 隔离网络） | 验证了「统一能力 API + 零拷贝联邦查询 + OCSF/MCP 生态」方向；SecFabric 在开源单二进制与变更事务治理上形成差异化对照 |
| **Query.ai**（`query.ai`） | 商业联邦安全调查平台 | 托管连接器 + 联邦查询计划 | FSQL / OCSF 联邦检索 | 只读调查为主 | 云 SaaS / 混合连接器 | 验证了「下推计划 + 统一结果模型」在跨源安全调查中的实用价值 |
| **OCA STIX-Shifter**（`github.com/opencybersecurityalliance/stix-shifter`） | 开源联邦查询翻译标准与库 | Python 翻译器模块 | STIX 2 Pattern → 原生查询（KQL/SPL/AQL）→ STIX 观察 | 只读调查 | Python 库 | Python 模块维护成本高，反衬出纯声明式 `datasets.yaml` 在多厂商长期维护上的优势 |
| **Airbyte Low-Code CDK**（`docs.airbyte.com`） | 开源声明式 REST 连接器框架 | YAML + 表达式（Requester / Paginator / `HttpResponseFilter` / `BackoffStrategy`） | 增量游标抽取 | 只读抽取 | 容器 / Python | 在**声明式错误处理**（`HttpResponseFilter`）与退避策略设计上成熟，值得 SFP v1 参考 |
| **Tines / Torq / Shuffle / Cortex XSOAR** | 现代与传统 SOAR 编排平台 | Tines/Shuffle 偏声明式 HTTP/OpenAPI；XSOAR 偏 Python Content Pack | 偏剧本上下文流转 | 人工审批节点（通常缺少设备级 precheck/snapshot/verify/rollback/drift 原语） | SaaS / 多容器 | SOAR 擅长复杂流程编排；SecFabric 应坚守「设备能力控制面」定位，**不要演化成重型可视化工作流引擎** |
| **SecFabric（当前）** | 开源安全设备能力控制面 + 联邦数据面 | **纯声明式 SFP v1（YAML + 有界 CEL）** | 联邦 API 下推 + `datakind` 归一（106 包 / 294 数据集） | 护栏 + L0/L1/L2 + 职责分离 + 设备租约 + 回读验证 + 自动补偿/TTL 回滚 + 防篡改哈希链 | **Go 单二进制**（SQLite / PG） | 单二进制 + 150 可选/6 演示纯声明式包 + 内置变更治理是核心差异化优势 |

### 核心判断
SecFabric 当前架构中四项值得长期坚守的决策：
1. **纯声明式 SFP + 非图灵完备 CEL（D1/D2）**：避免在设备包内引入任意代码执行与多语言运行时依赖；已发布的 156 个可安装包实现了 0 `plugin-required` 缺口（需客观说明：需 NETCONF 或非标 HTTP/验证码流程的产品已归入 `packages/deferred.yaml` 暂缓）。
2. **定义统一、执行分离的数据面（D19）**：避免在截断的实时 API 响应上做误导性聚合，同时通过同构 `FilterSpec` 保留向采集入库演进的兼容层。
3. **写操作治理作为一等公民（D7/D16/D30/D37）**：护栏、快照、回读验证、可逆/不可逆分离、漂移告警与防篡改审计，构成相对传统 SOAR 的核心控制面原语。
4. **单二进制起步 + 双库迁移**：显著降低开源社区试用与隔离内网交付门槛。

---

## 2. 六大架构议题的调研与演进提案

### 2.1 数据归一化：保留扁平 `datakind`，按需评估 OCSF 子集投影 Spike
- **行业趋势**：OCSF（Open Cybersecurity Schema Framework，Linux Foundation，获 AWS Security Lake / Datadog / Snowflake / Synqly 支持）在安全数据湖与 AI SOC 中生态最广，同时 ECS/OTel SemConv、ASIM、UDM 也在不同生态中并存。
- **对比评估**：
  - OCSF 生态互通强，但对象嵌套深；SecFabric 现有 10 类扁平 `datakind` 在实时检索表格展示、SPL 搜索栏简写与 294 数据集维护成本上更轻量。
  - **客观复杂度提醒**：`datakind` → OCSF 并非零成本全量直映——`event` 属于宽泛事件集合，映射到具体 OCSF Event Class 需要子类判别字段；`intel`/`metric`/`risk` 缺乏直接等价类；D32 将状态类的 `event_time` 定义为采集时刻，不能直接混作 OCSF 事件 `time`；还涉及 `severity_id`/`type_uid` 枚举与 OCSF 版本钉定。
- **推荐提案**：
  - **内部保持 `datakind` 扁平模型不变**，不重写现有 294 个数据集。
  - 仅在有明确下游数据湖/SIEM 集成需求时，优先以 **`alert`、`vulnerability`、`asset` 三类**做定版本 OCSF（例如 `v1.3`）外层投影 Spike（通过 `POST /oapi/v1/data/search` 的可选 `format: "ocsf"` 请求参数输出），并附 OCSF 官方 JSON Schema 校验测试，先验证成本与收益再决定是否扩面。

### 2.2 SFP 声明式执行内核加法增强（低复杂度提案）
结合真机/实验室验证及 156 包维护中暴露的真实痛点，提出 3 项低复杂度增量提案：
1. **声明式 HTTP 响应分流规则（`response.statusPolicy`，借鉴 Airbyte `HttpResponseFilter`）**：
   - 依据（≥2 真实包）：`f5-bigip-ltm-gtm` 未授权 GTM 模块、`zentao-v1` 未启用工单模块及多款国产防火墙空列表返回 `400`/`404` 业务码，目前难以在硬编码 `upstreamStatusError` 中区分。
   - **安全约束**：`ignore_empty` 与 `retry` **仅允许声明在 `readonly` 操作上**；写操作（`mutation`）只允许细化错误分类，严禁将失败写请求静默判为成功或触发自动重试。
2. **老旧设备页长控制（优先设备级覆盖，谨慎降页长）**：
   - 痛点：部分旧固件防火墙/SIEM 在默认 `pageSize=100` 时超时或报响应体超限。
   - 方案：优先提供**设备级/操作级静态 `pageSize` 覆盖**（零语义风险）；若进一步支持只读分页自动降页长，首版必须**严格限制在首个成功页面之前**（避免在 `offset/page` 分页中途改变 `PageSize` 导致 `page * PageSize` 跳过记录）。
3. **CMDB `asset.lookup` 进程内并发去重与负缓存**：
   - 痛点：R28a 的 60s `asset.lookup` 缓存尚未加并发去重，单副本内同一 IP 突发重复告警会并发击穿到 CMDB。
   - 方案：在 `internal/dispatch/asset_cache.go` 引入 `golang.org/x/sync/singleflight`（仓库已有依赖），**收益限定为单进程内去重**；同时配合单 CMDB 并发上限、未命中短负缓存与错误短缓存，覆盖「不同 IP 告警风暴」场景。

### 2.3 扩展机制与逃生舱重新评估（需新决策 D41+）
设计文档 §14（D9）最初预留了 HashiCorp `go-plugin`（OS 子进程 + gRPC）。结合实操成本与 D1/D2 安全哲学，重新排序扩展优先级：

1. **第一优先级（最推荐）**：**平台内置、经代码审查的 CEL 纯函数原语**（如国密 SM2/SM3/SM4、常见时间戳/HMAC/XML 辅助函数）。零第三方二进制供应链风险、零跨边界 secret 传递、完全符合 D1/D2 可审计性。
2. **第二优先级（仅当内置原语无法覆盖复杂非标变换时再评估）**：**纯 Go Wasm 沙箱（如 `wazero`，Apache-2.0）** vs `go-plugin`。
   - `wazero` 优势：纯 Go 零 CGO、跨平台单份 `.wasm`、默认拒绝文件系统与网络系统调用（通过 `WithCloseOnContextDone` + 内存页上限约束资源，注意 wazero 本身无指令级 fuel 计量）。
   - **客观局限**：Go/TinyGo 编译的 `.wasm` 模块通常为 MB 级内存与体积，编译期有毫秒至秒级开销且编译模式仅限 `amd64`/`arm64`；包内携带不透明二进制本质上引入了供应链审计、许可证溯源与签名密钥透传风险，与 D1/D2 精神存在张力，须谨慎立项。
3. **非 HTTP 协议（如 NETCONF over SSH）**：单独立项（如阻塞绿盟 NGFW），绝不污染 HTTP 执行内核；落地须同步补齐 **SSH 主机密钥 pinning、非 HTTP 出站策略校验、会话生命周期与 `confirmed-commit` 回滚语义**。

### 2.4 Agentic SOC 方向：受治理的 MCP 网关（提案，需先完成前置安全治理）
2025–2026 年 SOC AI Agent 落地最突出的工程挑战是 MCP 工具治理：**间接提示注入（Indirect Prompt Injection）**、权限越权（Confused Deputy）与缺少人工审批/回滚。

- **现有优势**：SecFabric 已具备版本化能力 Schema、按权限隔离作用域的细粒度 API Token（本轮已补齐 `ScopeFor(permission)` 与子 Token 有效期约束）、护栏、`dryRun`、L2 职责分离审批、回读校验、自动补偿/TTL 回滚与防篡改审计。
- **头号威胁与强制前置设计**：
  - **间接提示注入**：`data_search` 返回的告警与日志字段受攻击者控制，可能诱导 Agent 对“护栏允许但业务关键”的目标发起封禁。因此，MCP 入口的写工具必须**默认**限制为仅提案（`dryRun` 或强制 L2 人工审批，禁止默认自动执行 L1）并使用独立低速率额度，而非留作可选开关。
  - **网络与协议防护**：Streamable HTTP 默认监听 loopback，严格校验 `Origin` 头（防 DNS rebinding），显式钉定 MCP 规范版本并规划静态 Bearer Token 与 OAuth 元数据的兼容边界；绝不宣称「绝对免疫」工具劫持或越权，仍需配合外部审计与最小权限。
- **推荐最小工具面**（待前置多副本护栏审计完成后单独立项）：仅暴露 `secfabric_data_search`、`secfabric_query_capability`、`secfabric_propose_change` / `secfabric_get_change` 三类标准能力，不暴露原始厂商操作。

### 2.5 持久化、并发与多副本架构演进
按投入产出比排序的持久化与多副本改进提案：
1. **拆解 PostgreSQL 全局独占咨询锁**：拆分 `WithActorRead`（MVCC 无锁读）与写事务（实体级 `FOR SHARE`/`FOR UPDATE` 行锁，保留身份吊销竞态保护），仅留「最后管理员保护」与「审计链追加」窄锁；将 `ChangePassword`/`CreateUser`/`ResetPassword` 的 Argon2id 移出事务（写回时对密码哈希版本做 CAS）。
2. **SQLite 并发读优化**：若单机高并发只读成为瓶颈，将 SQLite 拆分为只读连接池（`N` 连接 + `query_only`）与单写者连接（`MaxOpenConns=1` + `_txlock=immediate` + `busy_timeout`），释放 WAL 真正的并发读能力（单连接下 WAL 并发读收益为零）。
3. **索引补齐、审计防分叉与租约 fencing**：
   - `0010` 迁移补齐高频索引；评估 `UNIQUE(prev_hash)` 时必须把唯一冲突映射为重试而非 `500`；明确数据库触发器仅防应用 bug（无法防 DB owner 删改且影响 `migrate down`/归档），**外部 Checkpoint 仍是防篡改唯一信任根**。
   - `lease.With` 拆出非阻塞 `lease.TryWith` + PG `CURRENT_TIMESTAMP`；**引入 lease generation 作为 fencing token，续约失败须在 TTL 安全余量之前中止写入**（避免脑裂双执行）。
   - 明确多副本下 `dataquery` 检索会话需实例粘性亲和，并完成所有内存态护栏（限流、派单防洪闸）的多副本语义审计。
4. **多密钥轮换与 K8s 友好权限**：`secret.Keyring` 按 `secret_key_id` 支持多历史密钥解密 + `secfabric secret rotate`；`loadFile` 检查改为仅拒绝 other 位（`Perm()&0007 == 0`，兼容 Kubernetes Secret `0440` `fsGroup` 挂载与符号链接）。

### 2.6 前端、测试与交付工程化
1. **生产镜像裁剪（`-tags nomock`）**：用 `//go:build !nomock` 将 159 个厂商 Mock 子包设为可选（`nomock` 构建下执行 `demo --vendors` 明确报错，CI 双 tag 验证）；具体体积降幅以实测为准，不作未经测量的百分比承诺。
2. **前端与 E2E 收敛**：全路由 `React.lazy` + 抽离 `filter-builder` 切断跨模块耦合；12 份 `*-i18n.ts` 收敛为键值对齐 JSON 并加一致性单测；扩展 `tsconfig` 覆盖全部前端 TS；43 份 `playwright.*.config.ts` 收敛为单配置多 project 并把核心冒烟接入 CI；从 `internal/oapi/openapi.json` 生成 TS 契约类型。

---

## 3. 务实取舍矩阵（践行「小功能极高复杂度暂不考虑」）

| 策略 | 具体事项 | 理由 |
|---|---|---|
| **已完成（本轮落地）** | 跨角色绑定 `ScopeFor(perm)` 隔离、作用域 `role:manage` 防提权、限流周期释放、Webhook `egress`/取消 `pending`/队列防饥饿、父域名/通配/大小写保护清单、Schema/CEL/OpenAPI 缓存、索引化 TTL 扫描、Token 节流与只读快照、`-s -w` 瘦身（59 MB → 43 MB）、`release-smoke`/19 分类打包、前端容错与整体 UI 迭代 | 改动集中、零架构破坏、直接闭环 P0/P1 安全、性能与核心体验问题 |
| **下一阶段优先（高 ROI，需逐项验收）** | 拆解 `lockIdentity` 全局读锁与 Argon2id 出锁、多副本护栏审计与租约 `TryWith` + fencing、补齐 DB 索引与 FK 409、Go 工具链安全基线升级评估、CI 漂移与冒烟门禁、`tsconfig` 全覆盖、`-tags nomock`、前端懒加载与 i18n/Playwright 收敛、`asset.lookup` 进程内去重；待上述前置稳固后再立项受治理 `/mcp` | 聚焦生产并发、多副本正确性与工程交付效率，复杂度可控 |
| **刻意不做（小功能极高复杂度，暂不考虑）** | 1. 引入 Redis / Kafka / etcd 做分布式缓存或队列（单二进制与 PG 租约已足够）<br>2. 把全部 294 个数据集推倒重写为原生 OCSF（按需做外层子集投影 Spike）<br>3. 内嵌可视化拖拽 SOAR 编排器（坚持控制面边界，交由外部 SOAR / Agent 调用 OAPI/MCP）<br>4. 在无真实刚需时提前引入 `go-plugin` 或 Wasm 插件运行时（优先内置受审 CEL 原语）<br>5. 为少数老旧页面设备内嵌无头浏览器过验证码/抓 HTML（维护极脆且攻击面大）<br>6. 分布式两阶段提交（2PC）强一致跨设备写事务（安全设备 API 天生无事务，坚持显式部分失败 + 回读校验 + 补偿） | 复杂度与运维成本极高，边际安全收益低，违背 SecFabric「简洁、可靠、可维护」原则 |
