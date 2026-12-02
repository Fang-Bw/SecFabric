# SecFabric 开发规范与工程最佳实践

> 适用范围：SecFabric 后端（Go）、前端（React / TypeScript）、SFP 设备包、数据迁移、CLI 与工具链。
> 本规范面向所有核心维护者与外部贡献者，总结自 R1–R28b 演进与全仓评审，重点约束**功能正确性、性能、安全边界与扩展性**，与仓库根目录 `AGENTS.md`、`CONTRIBUTING.md` 配套执行。
>
> **条目分级**：
> - **[MUST]**：现行强约束，所有新改动与 Code Review 必须满足。
> - **[TARGET]**：明确的目标演进方向（现状缺口已登记在 `docs/architecture/overview-and-roadmap.md` §5），新增代码按此方向对齐，不反向扩大技术债。

---

## 1. 工程哲学与复杂度闸门

SecFabric 的核心竞争力是**单二进制、声明式扩展、默认安全、易维护**。任何设计与评审均须通过以下复杂度闸门：

1. **拒绝为小功能引入极高复杂度 [MUST]**：
   - 不为单一边缘场景引入分布式组件（Redis / MQ / etcd）、新运行时或重量级抽象层。
   - 新增抽象前必须满足「至少 2 个真实调用方」；若引用设计文档 §14 预留扩展点提前建设，须在对应轮次报告或决策记录中给出依据，一次性场景优先直白、可读的局部实现。
2. **协议与契约先于代码（Single Source of Truth）[MUST]**：
   - JSON REST 接口先写 `internal/app/restful/api/*.api` → `make api` → `make oapi`。
   - 平台元数据表只经 `deploy/migrations/{sqlite,postgres}/` → `make model`；严禁手改 `*.gen.go` 与自动生成的 routes/types。
   - 能力、数据种类、包目录清单均由字典/元数据生成，并由自动化测试拦截漂移。
3. **默认安全、失败显式化 [MUST]**：
   - 宁可显式拒绝（403 / 400）或标明 `partial` / `unknown` / `drift`，绝不静默降级、吞错或绕过护栏。
4. **控制面与数据面职责不混 [MUST]**：
   - 平台元数据只走 GORM；外部安全设备/CMDB/ITSM 调用一律只走 `internal/executor`；Webhook 通知复用 `internal/egress` 出站策略；禁止直接使用 `http.DefaultClient`。

---

## 2. 功能开发与契约规范

### 2.1 分层与代码组织
- **[MUST] 职责边界**：`handler` 只做参数解析与响应封装，`logic` 只做薄适配器，`internal/<domain>` 承载全部领域逻辑与事务边界。
- **[MUST] 函数复杂度与类型安全**：控制缩进深度（≤ 3 层为目标）与单函数职责单一；避免复制粘贴重复逻辑；禁止对未校验的 `any` 做无保护类型断言（如 `v.(map[string]any)` 必须使用 comma-ok）。
- **[MUST] 两套 API 前缀契约**：
  - `/api/v1`：控制台接口，接受会话 Cookie 或 API Token，可随版本演进。
  - `/oapi/v1`：对外稳定契约，业务端点**仅接受 API Token**（唯一例外为只读公开契约文档 `GET /oapi/v1/openapi.json`）；禁止破坏性修改已有字段语义，只能加法扩展或升至 `/oapi/v2`。
  - 对静态结构 DTO（如 `ChangeDetail`、`CapabilityEntry`），禁止在 `.api` 中用 `[]map[string]interface{}` 隐藏已知结构；动态能力 I/O、数据检索行等由 JSON Schema 或 `datakind` 驱动的开放负载除外。
- **[MUST] 统一错误信封**：HTTP 失败响应一律返回 `{"code":"SF_xxx","message":"...","details":{},"requestId":"..."}`；多设备扇出查询/数据检索（200 `partial` 场景）中按设备或数据源返回的局部失败使用同套 `SF_*` 错误码。所有新增 `SF_*` 码必须登记到 [错误码表](../api/error-codes.md) 并通过 `TestErrorCodeTableMatchesProduction`。

### 2.2 权限、作用域、重试与生命周期规范
- **[MUST] 默认拒绝路由表**：每个新增 HTTP 路由必须在 `internal/rbac/routes.go` 显式声明权限与公开性；未声明路由默认 `403`。
- **[MUST] 按权限隔离的数据作用域与双重校验**：
  - `auth.WithActor(ctx, permission, ...)` 按实际校验的 `permission` 收窄 `p.Scope`（`p.ScopeFor(permission)`），防止宽范围读绑定（如 `viewer@all`）把范围溢出到受限写/管理绑定（如 `operator@staging`）。
  - 更新或删除受作用域约束的资源（设备、变更、派单规则及其 Target/CMDB 引用）时，必须同时校验**原有资源**与**目标输入**都在调用方 `p.Scope` 内；跨作用域全局重排及全局角色定义变更要求 `p.Scope.All`。
  - 对作用域外资源的单条读取统一返回 `404`（避免暴露存在性），绝不把底层 `gorm.ErrRecordNotFound` 暴露为 `500`。
- **[TARGET] 外键冲突映射**：对有 `ON DELETE RESTRICT` 外键约束的删除操作，应先检查引用或将外键冲突映射为 `409 SF_CONFLICT`，禁止直接暴露为 `500 SF_INTERNAL`。
- **[MUST] 委托凭据只收窄不放大**：API Token 创建子 Token 时，权限、设备选择器、有效期三者均必须 ≤ 父 Token；作用域受限的 `role:manage`（`!p.Scope.All`）不得自绑定、不得绑定超出自身范围或含全局管理权限的角色、不得删除超范围绑定。
- **[MUST] 写操作禁止自动重试与单设备扇出限流**：
  - 对外部设备的**写操作严禁自动重试**（防止网络超时后重放导致重复封禁或双建工单）；仅声明为 `readonly` 且幂等的操作允许有界退避重试，遇 `429` 必须尊重 `Retry-After` 并受最大等待上限约束。
  - 多设备扇出执行必须受全局及单设备并发上限约束，避免大批量查询打爆厂商 API 配额。
- **[MUST] 优雅停机与共享上下文隔离**：
  - 优雅停机目标效果为「先停止接收新 HTTP 请求并排空在途请求 → 再取消并等待后台调度器退出 → 最后关闭 `Executor` 与日志」；注意 go-zero v1.10 的 `rest.Server.Stop()` 仅关闭 `logx`（HTTP 排空由框架信号监听驱动），因此在 `Application.Close()` 中须保持 `Server.Stop()` 在后台 Worker 与 `Executor.Close()` 之后调用，避免提前截断关闭阶段日志。
  - 异步写状态落库（变更 `drift`/`unknown`、Webhook 投递终态）须使用 `context.WithoutCancel(ctx)` + 有界超时，防止优雅停机丢失状态记录。
  - `singleflight` 共享操作（如设备登录会话获取）须用 `DoChan` + `select` 尊重调用方 `ctx`，并在共享任务内使用 `context.WithoutCancel` + 按步骤数计算的独立超时预算（多步登录为 `steps × http.timeout`，遵守 [SFP v1 规范](../spec/package-v1.md) 的单次 HTTP attempt 超时契约），防止首个调用方取消连累并发等待者。
- **[MUST] 多副本滚动升级迁移纪律**：变更数据库结构时优先遵循 expand/contract 原则（先加可空列/新表，待所有副本升级后再清理旧结构），保持 SQLite 与 PostgreSQL 双方言迁移可逆且语义一致。

### 2.3 测试与 TDD 规范
- **[MUST]** 先失败测试、再实现、再重构；每个修复的 Bug 或安全缺口必须附带回归单元测试；禁止在非测试 goroutine（如 `httptest.Server` handler）内调用 `t.Fatalf` / `require.*`，并发同步用 channel 而非脆弱 `time.Sleep`。
- **[MUST]** 新增测试按领域命名（如 `hardening_test.go`、`pagination_test.go`），不再新增按轮次编号的 `rN_*_test.go` 与独立 `web/playwright.rN.config.ts`。
- **[TARGET]** 慢速全量测试支持 `testing.Short()` 快速路径，核心包在 CI 启用 `-race` 检测。
- **[MUST]** 真实报告原则：未运行过的检查不得标注通过，失败用例须如实记录原因。

---

## 3. 安全红线与边界规范

| 领域 | 强制要求 |
|---|---|
| **凭据与密钥 [MUST]** | 禁止硬编码任何真实或看似真实的密钥/口令（测试使用明显假值 `fake-*`）；`secret.*` 永不出现在 API 响应、错误详情、审计详情、日志、工单正文；`env:` 引用必须通过 `Security.SecretEnvPrefix` 白名单与平台敏感变量黑名单双重校验（D14）。 |
| **出站安全 / SSRF [MUST]** | 所有出站 HTTP 客户端（设备执行器、Webhook 通知）均须接入 `internal/egress.Policy`，禁止继承进程环境 `HTTP_PROXY`/`HTTPS_PROXY`；设备请求锁定 `base_url` 同源且禁止跨源重定向；Webhook 保存与投递双阶段校验 `EgressAllowlist` 且不跟随重定向。 |
| **护栏与保护清单 [MUST]** | 写操作护栏位于领域层（API 之下），任何调用方不可绕过；域名保护清单须做大小写/尾点/IDNA/通配前缀归一后按标签边界执行**双向包含匹配**（保护 `api.corp.example` 时拦截 `corp.example` 与 `*.corp.example`，但不误伤 `evilcorp.example`）；IP/CIDR 做 IPv4-mapped `Unmap` 后执行 `Overlaps` 双向重叠检查。 |
| **限流与抗 DoS [MUST]** | 内存限流桶必须有容量上限：被拒绝请求不得刷新活跃时间戳，空闲满周期桶立即释放；客户端 IP 仅从显式配置的 `TrustedProxies` 解析；高消耗公共端点（如 `/oapi/v1/openapi.json`）必须缓存。**[TARGET]** 桶满回落策略评估与多副本护栏状态审计见状态清单。 |
| **表达式与输入安全 [MUST]** | CEL 表达式一律受确定性成本上限（`CostLimit`）与调用级 `context` 约束（D29）；安全敏感入站 JSON（如 RBAC 选择器、包清单）拒绝重复键与未知字段；解包严格防路径穿越、绝对路径、符号链接与体积/文件数炸弹。 |
| **供应链与合规 [MUST]** | 严禁 GPL / AGPL / LGPL / SSPL / BUSL 依赖进入构建，全部依赖通过 `make license-check`；现行基线保持 `go.mod` 为 `go 1.24.0`（`GOTOOLCHAIN=local`，不写 `toolchain` 指令），升级 Go 基线须作为显式决策评估（需定期跟进受支持安全补丁版本）；仓库内不得包含任何 OctoBus / flocks 文件或原文（D27 / D34），亦不得写入任何本机绝对路径或内网主机名。 |

---

## 4. 性能最佳实践

### 4.1 不可变编译与解析产物必须缓存 [MUST]
下列操作在热路径上开销极高，严禁在每次请求或循环内重复构造：
- **JSON Schema 编译**：统一走 `internal/schema.Compile`（内置有界编译缓存），静态包规范 Schema（`docs/spec/schemas/*.schema.json`）在 `pkgspec` 内只解析编译一次。
- **CEL 环境与程序**：禁止在热路径函数内临时调用 `expr.New(...)` 或 `cel.NewEnv(...)`（如健康探针、派单目标能力推导）。`expr.Engine` 按 `Stage` 复用 `*cel.Env`，使用 `sync.RWMutex` 读快路径，编译动作放锁外，并设置缓存条目上限防止 OOM。
- **OpenAPI 动态文档**：`internal/oapi.Document` 按能力定义集合摘要缓存文档，避免未认证高并发请求反复构造全部能力 Schema。
- **已存储包解码**：只通过 `registry.Decode`（带摘要校验的不可变缓存）读取包定义；只需要元数据时使用 `SELECT id, name, version, status` 等显式列投影，**禁止 `SELECT *` 拉取多 MB 的 `spec` 大字段**。

### 4.2 数据库查询、索引与锁粒度
- **[MUST] 先作用域过滤并分页，再解密/水合**：列表接口必须先完成作用域过滤与条件筛选（确保 `total` 准确且不泄露范围外数量），再切出当前页，最后仅对当前页做关联批量查询（`WHERE id IN ?`）或必要字段解密（列表接口不得无故解密敏感凭据，只需展示配置状态）。
- **[MUST] 后台扫描必须命中索引**：定时调度扫描（TTL 到期回滚、Webhook 投递队列）必须在 SQL `WHERE` 中带上状态、到期时间与启用条件（如 `JOIN sf_webhook ON ... AND enabled = true`、`status IN (...) AND expire_at <= ?`），禁用 Webhook 时取消其未投递 `pending` 任务，防止队列饥饿或重新启用时陈旧事件洪泛。
- **[MUST] 重 CPU / 重 IO 操作尽量放锁外**：
  - 大结果集序列化（如检索会话大小估算）、全链审计校验 `VerifyAudit`（通过 `auth.ReadSnapshot` 只读 `REPEATABLE READ` 事务执行）不得持有全局身份写锁或进程内大锁；**[TARGET]** 将 `ChangePassword` / `CreateUser` / `ResetPassword` 的 Argon2id 移出写事务并拆解 PostgreSQL 全局咨询锁。
  - 频繁触发的非关键活跃时间更新（Session `last_seen_at`、API Token `last_used_at`）统一按 1 分钟节流（同时兼容时钟回拨），避免每次只读认证触发写事务。
- **[MUST] 双库方言纪律**：SQLite 当前默认单连接（`MaxOpenConns=1` + WAL，写安全但读写串行；**[TARGET]** 后续可拆只读池 + 单写者连接以释放 WAL 并发读）与 PostgreSQL 多副本共存；新增高频过滤/排序或外键删除检查时，须在双方言迁移中同步建立对应索引。
- **[MUST] 循环内零不必要分配**：大批量字段归一化（如 `Dataset.Normalize`）须在行级复用 activation map（且确保返回值不保留对复用 map 的引用），并预估输出 map 容量。

### 4.3 交付产物与前端性能
- **[MUST] 构建产物瘦身**：生产二进制与 Docker 镜像构建必须带 `-trimpath` 与 `-ldflags "-s -w"`（剥离调试符号约缩小 16 MB）。
- **[MUST] 静态资源零额外拷贝**：嵌入式静态资源响应使用 `bytes.NewReader(data)`，路由层与内层 Handler 同步支持 `GET` 与 `HEAD`（适配负载均衡健康探针）。
- **[MUST] 前端网络与轮询规范**：
  - `QueryClient` 设置默认 `staleTime`（10s），但 `['me']` 身份查询保持 `staleTime: 0`，登录/登出/改密必须 `queryClient.clear()` 杜绝跨账号缓存残留；按 HTTP 状态码跳过非瞬态 4xx 重试（`400 <= status < 500 && status !== 408 && status !== 429`）。
  - 详情页/投递队列轮询必须使用条件 `refetchInterval`：请求报错后停止轮询；变更仅在 `failed`/`rejected`/`canceled`/`rolled_back`/`rollback_failed`，或**无 `expireAt` 的 `succeeded`/`partially_failed`** 时停止（带 `expireAt` 的临时封禁需持续观察 TTL 自动回滚）；Webhook 历史在禁用时停止轮询，触发测试/保存后主动失效缓存。
  - **[TARGET]** 文本筛选输入框防抖（250–300ms）；页面级路由与重型模块通过 `React.lazy` 隔离，禁止跨模块静态引入重型 CSS/词典击穿代码分割边界。

---

## 5. 扩展性最佳实践

### 5.1 SFP v1 声明式协议演进
- **[MUST] 严格加法演进**：SFP v1 新增字段、CEL 函数、编码格式或认证选项必须向后兼容已安装包；破坏性语义变更必须升级格式版本或存储版本（`storage_version`）。
- **[MUST] 单层标准包规范（D34）**：仓库内设备包一律为单层标准包，置于 `packages/<category>/<vendor>-<product>[-<version>]/`，命名、中英文标题与 README 按我方统一规范编写；外部参考仅以坐标形式记录在 `sourceRef` 与 `sources`。
- **[MUST] 事实来源与验证级别透明（D26 / D31 / D40）**：无字段事实来源不映射；写能力晋升至 `device` 级别仅能由 `tools/labverify` 经真实变更管道产出的摘要绑定证据背书，`pkg test --live` 始终保持只读。
- **[MUST] 时间语义强约束（D32）**：事件类（`alert`/`event`/`metric`）的 `event_time` 为事件发生时间；状态类（`asset`/`vulnerability`/`risk`/`baseline`/`config`/`incident`/`intel`）的 `event_time` 恒为本次采集时刻（`now`），厂商发现/更新时间映射到 `first_seen`/`last_seen`/`updated_time`。

### 5.2 能力字典与扩展边界
- **[MUST]** 跨厂商通用能力沉淀至平台内置字典（`internal/capability/dict/*.yaml`）；单厂商特有能力使用 `x-<vendor>.*`（D13）。
- **[MUST]** `effect: collaboration`（豁免封禁目标护栏与不可逆 L2 强制升级，D37）**仅允许平台内置能力字典声明**，严禁设备包自行声明以防绕过护栏。
- **[TARGET] 协议扩展优先级**：
  1. 90%+ REST/JSON/XML/Form/签名/多步会话设备：纯声明式 SFP v1（必要时加法补充受审查的平台内置 CEL 原语，如国密 SM2/SM3/SM4 摘要签名）。
  2. 仅涉及无状态复杂变换且无法用内置原语覆盖的缺口：评估沙箱化方案（需新决策 D41+）。
  3. 必须使用长连接二进制协议（如 NETCONF/SSH）或闭源 SDK：单独立项独立传输层或进程外插件（§14），不污染 HTTP 执行内核。

---

## 6. 前端、i18n 与工具链规范

- **[MUST] 组件与容错**：布局内 `<Outlet />` 须以 `ErrorBoundary`（按 `location.pathname` 重置）兜底，根部保留全局兜底；所有页面提供加载态、错误态（含 `requestId` 与重试按钮）和带下一步指引的空态；禁止在无权限时发出注定 403 的预加载请求。
- **[MUST] 表单与交互可测性**：保留原生 `<select>` 语义控件（使用 CSS `appearance: none` 统一视觉外观与高度，确保无障碍访问与 Playwright `selectOption` 稳定）；焦点环统一使用单圈 `:focus-visible`；Light / Dark 双主题均须满足文本对比度与表面层级规范。
- **[TARGET] 组件与 i18n 收敛**：单 `.tsx` 超过 ~400 行按功能目录拆分；分页与翻页拉取统一复用公共组件；不再继续堆叠临时 `rN-*-i18n.ts` 补丁文件或反转 `[ZH, EN]` 顺序，逐步收敛为键对齐的 `locales/{en,zh-CN}` 资源并由单测检查零覆盖、零缺失。
- **[MUST] 工具链与发布**：`tools/release/build.py` 动态扫描打包全部分类目录；修改 `.api` / `migrations` / `packages` / `web` 后须运行对应生成命令与校验目标（以 `Makefile` 为唯一定义来源）。

---

## 7. 变更交付自检清单

提交评审前逐项确认：

- [ ] **契约同步**：`.api` / `migrations` / `catalog` / `oapi` / `web` 已通过对应 `make` 目标生成，无手改生成文件。
- [ ] **安全核查**：路由权限已登记；跨权限绑定作用域隔离与跨作用域读/写/删均受限；无凭据泄漏；出站请求受 `egress.Policy` 约束；无新增禁止许可证依赖。
- [ ] **性能核查**：无热路径重复编译 Schema / CEL；先作用域过滤分页再水合/解密；无持锁期间执行重 IO；前端无错误/终态无限轮询。
- [ ] **质量门禁**：执行 `make check`（含 `gofmt`、`go vet`、`go test`、前端 `lint/test/build`、`license-check`、`release-test`、`acceptance-test`）及 `make oapi-check`；核心并发包加 `-race`；触及目录或前端时补跑 `make mock-audit-check` / 核心 Playwright 冒烟。
- [ ] **文档同步**：接口、错误码、目录数量或能力边界变更时，同步更新受影响文档，不留本机绝对路径与断链。

---

## 8. 版本发布、GitHub CI/CD 与文档站规范

> 自 `v0.1.0` 起，所有公开版本发布与文档部署均遵守以下自动化流程（不得手工绕过 CI 门禁上传产物）：

| 环节 | 强制规范 `[MUST]` |
|---|---|
| **版本号与变更日志** | 遵循 SemVer（`vMAJOR.MINOR.PATCH`）；发版前在 `CHANGELOG.md` 新增对应 `## vX.Y.Z` 章节，安全修复须单独列出。 |
| **开源脱敏与身份** | 入库代码、文档、测试夹具及 Git 提交历史不得包含个人路径、内网 IP/主机名、企业邮箱、内部代号或真实密钥；开源提交使用 GitHub noreply 邮箱。 |
| **CI 门禁** | `.github/workflows/ci.yml` 在 `push` / `pull_request` 上运行 `make oapi-check mock-audit-check check`、生成代码漂移检查（`make api model`）与归档冒烟。 |
| **Tag 自动发布** | 推送 `v*` 带注释标签触发 `.github/workflows/release.yml`：校验通过后交叉构建 4 平台归档（`darwin`/`linux` × `amd64`/`arm64`）+ `checksums.txt`，执行 `release-smoke`，提取 `CHANGELOG.md` 对应版本说明并发布 GitHub Release。 |
| **GitHub Pages 文档站** | 由根目录 `mkdocs.yml` + `docs/` 维护，`.github/workflows/pages.yml` 在 `main` 文档更新时自动构建并部署到 `https://jimwen.github.io/SecFabric/`；新增用户文档须同步更新导航并保持 `tools/release/test_release.py` 发布白名单通过。 |
