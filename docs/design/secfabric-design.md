# SecFabric：开源安全设备能力编排平台 设计方案

> 本文是 SecFabric 安全自动化与响应控制平台的架构设计主文档，面向**独立部署、开源的通用产品**。
>
> 已拍板的架构决策（核心决策摘要）：
>
> | 项 | 决策 |
> |---|---|
> | 项目名 | **SecFabric**，module `github.com/JimWen/secfabric` |
> | 许可证 | **Apache-2.0** |
> | 后端栈 | go-zero `.api` DSL + goctl 模板 + gorm/gen + golang-migrate（SQLite/PostgreSQL 双方言内嵌） |
> | 前端栈 | TypeScript + React 19 + Tailwind CSS v4 + shadcn/ui，**Vite SPA，go:embed 打进单二进制** |
> | 协议 | **自定义 SFP v1 标准包协议**；flocks / OctoBus 已有对接**通过转换器转成 SFP 包**导入，转换本身即扩展性验证 |
> | 扩展层次 | 声明式 JSON/YAML 为主；**部分 go-plugin 兜底**（本轮预留接口，不实现） |
> | 导入来源（本轮） | flocks 设备插件、OctoBus（经其公开 OpenAPI，运行时互操作） |
> | 本轮实现范围 | **只读闭环 + OctoBus 转换 + 响应控制**；不含 go-plugin、MCP、CIM 归一化 |
> | 数据面（2026-10-06 追加） | 告警/日志事件/资产/漏洞/风险/基线/情报的**统一定义与查询**，本期 API 实时查询、采集入库预留，定义统一、执行分离，详见 [`data-query.md`](data-query.md)（D19–D22） |
> | 包目录与接口归类（2026-10-07 追加） | 四大块菜单、厂商包目录（内置 / 可选）、只读接口分流、OctoBus 移植与等价验证，详见 [`package-catalog.md`](package-catalog.md)（D23–D28；D27 取代 D4） |

---

## 0. 定位

**secfabric 是安全设备的「能力织网」**：把防火墙、WAF、EDR、负载均衡、工单系统等异构设备的 API，统一成**可声明、可治理、可审计**的标准能力，对人（Web 控制台）、对系统（标准 OAPI）、对 AI Agent（后续 MCP）提供一致的查询与响应控制。

### 0.1 要成为标杆，必须同时做到的四件事

| 维度 | 标准 | 对应设计 |
|---|---|---|
| **简洁** | 单二进制、零外部依赖起步（内置 SQLite）、10 分钟从下载到第一次查询 | §3 部署形态、§12 演示模式 |
| **扩展性** | 接一个新设备 = 写一个声明式包，不改平台代码、不重新编译；第三方能独立发布包 | §4 SFP 协议、§6 转换器 |
| **安全治理** | 任何写操作都经过护栏、分级审批、可回滚、可审计（防篡改） | §8 响应控制、§10 审计 |
| **生产化** | RBAC + 数据范围、凭证加密、限流、部分失败显式化、标准 OAPI 契约 | §9 权限、§11 OAPI、§13 安全 |

### 0.2 与 OctoBus / flocks 的根本区别

| | OctoBus | flocks | **secfabric** |
|---|---|---|---|
| 定位 | Agent 能力网关 | Agent 平台的设备插件 | **设备能力控制面** |
| 契约 | protobuf + Node 代码 | YAML 外壳 + Python 代码 | **纯声明式 SFP（CEL 表达式）** |
| 多实例 | 有 | 无 | 有，标签选择器路由 |
| 能力抽象 | 无 | 无 | 标准能力字典 + 厂商绑定 |
| 写操作治理 | 无 | 确认弹窗 | 护栏 + L0/L1/L2 审批 + 回滚 + 防篡改审计 |
| 测试 | 各包自写 | `_test.yaml`（仅真机） | 包内离线用例 + 内置 mock，CI 可跑 |
| 运行时 | Go + Node + protoc | Python | **Go 单二进制** |

---

## 1. 设计原则

1. **协议优先**：SFP 规范先于代码。平台只是 SFP 的一个参考实现，规范独立成文档（`docs/spec/package-v1.md`）并配 JSON Schema。
2. **声明式优先，代码兜底**：90% 的设备用纯声明式包接入；剩余的走 go-plugin（预留）。声明式包里**没有可执行代码**，只有受限表达式，这是安全与可审查性的前提。
3. **默认安全**：写操作默认最高风险（L2），由能力绑定显式降级；凭证只写不读；包不能把请求发到设备地址以外的主机。
4. **失败显式化**：多设备扇出必然部分失败，结果里逐设备给出状态，绝不静默吞掉。
5. **单一事实来源**：API 契约来自 `.api` DSL（生成 handler 与 OpenAPI）；数据库来自 migration（生成 model）；能力契约来自字典文件。
6. **可离线验证**：每个包自带离线测试用例，`secfabric pkg test` 在无真实设备的 CI 中可跑。

---

## 2. 领域模型

```
Package（SFP 包，版本化，不可变）
  ├── Connector        传输 + 认证 + 凭证 schema + 请求模板
  ├── Operation[]      厂商原子操作（readonly | mutation）
  ├── Binding[]        标准能力 → 操作编排（steps / verify / rollback）
  └── Tests            离线用例 + 探针

Capability（标准能力字典，平台内置 + 包可扩展 x-<vendor>.*）

Device（设备实例）= Package@version + config + 加密 secret + labels

Change（变更事务）
  └── ChangeTarget[]   每台设备一条：steps 结果 / before / after / drift

User ─< RoleBinding(scope selector) >─ Role(permissions)
ApiToken（隶属用户，scopes ⊆ 用户权限，可选 selector）
AuditLog（哈希链）
ProtectedTarget（永不可封清单）
```

与前序 `-codex` 文档的映射：`connector`/`operation`/`capability_binding` 合并进 **Package**（包是不可变的发布单元）；`device_instance` → **Device**；`capability_set` 的 `device_selector + risk_ceiling` 下沉到 **RoleBinding 的数据范围 + 权限**（更符合企业 RBAC 心智）。

---

## 3. 总体架构

```
                     浏览器（Web 控制台）        外部系统 / SOAR / 脚本          （后续）AI Agent
                            │                          │                              │
                    /api/v1  会话 Cookie         /oapi/v1  API Token              /mcp（预留）
                            └────────────┬─────────────┘
                                         │
┌────────────────────────────── secfabric（单二进制）──────────────────────────────┐
│  go-zero REST                                                                    │
│   ├─ 中间件：RequestID → 认证（会话/Token）→ RBAC → 审计 → 限流                       │
│   ├─ 静态资源：go:embed web/dist（SPA）                                             │
│   └─ 领域服务                                                                      │
│       ├─ auth / rbac / audit(哈希链) / secret(AES-GCM)                              │
│       ├─ registry   包导入/校验/版本管理                                             │
│       ├─ device     设备 CRUD / 健康检查                                             │
│       ├─ query      统一查询（能力扇出 / 操作直调）                                     │
│       ├─ change     变更管道（护栏→plan→审批→apply→verify→rollback）+ TTL 调度器        │
│       └─ notify     Webhook                                                        │
│  执行内核                                                                          │
│   ├─ pkgspec  SFP 解析/校验      ├─ expr  CEL 环境 + ${} 插值                        │
│   └─ executor HTTP 执行：认证策略 / 会话缓存 / 限流 / 重试 / 分页 / 响应映射 / 脱敏         │
│  元数据库：SQLite（默认）| PostgreSQL       调度：进程内 ticker + DB 租约（多副本安全）       │
└──────────────────────────────────────────────────────────────────────────────────┘
                                         │ HTTPS（仅设备 base_url 主机）
          山石 / 安恒 / 迪普 / 深信服 / F5 / 长亭 / 青藤 / ITSM / OctoBus（作为上游）…
```

**部署形态**：
- `secfabric serve` 单进程，默认 `127.0.0.1:8080`（对外监听须显式配置 Host；生产使用反向代理、TLS 与 CookieSecure）、数据目录 `./data`（SQLite + master.key）
- 生产：`--config` 指定 PostgreSQL；多副本时调度与设备锁靠 DB 租约保证单执行
- Docker 镜像：distroless，非 root

---

## 4. SFP v1：SecFabric Package 协议规范（核心）

### 4.1 包结构

```
<package>/
  package.yaml            # 清单（必需）
  connector.yaml          # 连接器：传输/认证/凭证/请求模板（必需）
  operations/*.yaml       # 操作定义，按业务域拆分（必需，≥1 个操作）
  capabilities.yaml       # 能力绑定（可选）
  tests/probe.yaml        # 连通性探针（必需）
  tests/cases/*.yaml      # 离线用例（每个 mutation 操作必需 ≥1）
  README.md               # 说明（必需）
  LICENSE / NOTICE        # 来源许可（转换包必需）
  CONVERSION_REPORT.md    # 转换报告（转换包自动生成）
```

**分发格式**：目录 或 `.sfpkg`（tar.gz）。导入时计算全包 SHA-256 digest，同 `name@version` 内容不同则拒绝（包不可变）。

**命名**：`name` 为 `<vendor>-<product>`，小写 kebab，例 `sangfor-af`；`version` 为包自身 semver；设备固件版本范围放 `productVersions`。

### 4.2 package.yaml

```yaml
apiVersion: secfabric.io/v1
kind: Package
metadata:
  name: sangfor-af
  version: 1.0.0
  displayName: { zh: 深信服 AF 下一代防火墙, en: Sangfor AF NGFW }
  description: { zh: ..., en: ... }
  vendor: sangfor
  product: af
  productVersions: ">=8.0.48 <8.1"
  deviceTypes: [firewall]
  license: Apache-2.0
  redistributable: true          # false 时不得随平台分发（如 OctoBus 转换包）
  source:
    kind: converted              # native | converted
    from: flocks                 # flocks | octobus | openapi | manual
    ref: "AgentFlocks/flocks@dde8faa:.flocks/flockshub/plugins/tools/device/sangfor_af_v8_0_85"
    upstreamLicense: Apache-2.0
  maintainers: [{ name: secfabric }]
spec:
  engine: ">=0.1.0"              # 兼容的 secfabric 版本
```

### 4.3 表达式与插值（全协议唯一的动态机制）

**表达式语言：CEL**（`github.com/google/cel-go`，Apache-2.0）。非图灵完备、无副作用、可设执行成本上限，K8s 准入策略同款。**协议中没有任何其他可执行代码。**

三种字段形态：

| 形态 | 写法 | 语义 |
|---|---|---|
| **Expr** | `success: resp.status == 200 && resp.body.code == 0` | 整个字段是一条 CEL |
| **模板串** | `path: "/api/v1/ipgroups/${input.uuid}"` | `${...}` 内为 CEL，结果转字符串拼接；`path` 字段内自动做路径段转义 |
| **值** | `body: { ips: "${input.ips}" }` | 字符串叶子**整串**是 `${...}` 时保留原类型（list/map/number）；另支持 `$expr: <cel>` 整值表达式 |

**变量命名空间**：

| 变量 | 含义 | 可用阶段 |
|---|---|---|
| `input` | 操作输入（已按 input schema 校验并填默认值） | 请求构建、响应映射 |
| `config` | 设备非敏感配置 | 全部 |
| `secret` | 设备敏感凭证 | **仅**认证与请求构建；输出、日志、审计中一律禁止 |
| `auth` | 会话状态（如 `auth.token`） | 请求构建 |
| `vars` | 签名等阶段的临时变量 | 签名 |
| `request` | 已构建请求：`method/path/query/bodyText/headers` | 签名 |
| `resp` | **原始 HTTP 响应** `status / headers / body`（JSON 自动解析，否则字符串） | 操作响应映射、会话认证（login.success / reloginWhen） |
| `result` | **操作结果** `data / items / total / status / latencyMs` | verify 断言、probe、离线用例断言 |
| `op.params` | 操作引用请求模板时传入的参数 | 请求模板 |
| `cap` / `steps` | 能力输入 / 前序步骤结果 | 能力绑定 |
| `now` | 当前时间 | 全部 |

**内置函数**（白名单，未注册即拒绝）：`uuid()`、`unixSeconds(t)`、`unixMillis(t)`、`rfc3339(t)`、`hmacSHA256Hex(key,msg)`、`hmacSHA256Base64`、`sha256Hex`、`md5Hex`、`base64Encode/Decode`、`urlQueryEscape`、`jsonCompact(v)`、`default(v, d)`、`has()`，以及 cel-go `ext.Strings`（join/split/lower/...）、`ext.Lists`、`ext.Encoders`。

**限制**：单条表达式成本上限（cel `CostLimit`）、单请求总求值时间上限；`secret.*` 出现在 `response.*` / `output` / 绑定 `output` 中时**校验期即报错**。

### 4.4 connector.yaml

```yaml
transport: http                   # v1 仅 http；plugin 预留（§14）
http:
  baseURL: "${config.base_url}"
  tlsVerify: "${default(config.tls_verify, true)}"
  timeout: 30s
  headers: { Accept: application/json }
  rateLimit: { rps: 5, burst: 10 }     # 每设备实例；设备可覆盖
  maxConcurrency: 4
  maxResponseBytes: 20MiB

credentials:                      # 一份 JSON Schema 同时驱动：存储分层 + 表单渲染 + 校验
  type: object
  required: [base_url, username, password]
  properties:
    base_url:   { type: string, format: uri, title: 设备地址, x-sf-input: url }
    username:   { type: string, title: 用户名 }
    password:   { type: string, title: 密码, x-sf-secret: true, x-sf-input: password }
    tls_verify: { type: boolean, title: 校验证书, default: true }

auth: { ... }                     # §4.5
templates: { ... }                # §4.6 可复用请求模板
```

`x-sf-secret: true` 的字段进入加密存储并在 CEL 中归入 `secret.*`，其余进入 `config.*`。

**出站约束（硬规则，执行器强制）**：最终 URL 的 scheme+host+port 必须等于 `baseURL` 求值结果；`path` 不允许是绝对 URL。包作者无法把请求导向设备以外的主机。

### 4.5 认证策略（6 种内置）

```yaml
# 1. none
auth: { type: none }

# 2. basic
auth: { type: basic, basic: { username: "${config.username}", password: "${secret.password}" } }

# 3. bearer
auth: { type: bearer, bearer: { token: "${secret.token}" } }

# 4. apikey —— 长亭雷池/洞鉴/牧云
auth:
  type: apikey
  apikey: { in: header, name: API-TOKEN, value: "${secret.api_token}" }   # in: header | query

# 5. session —— 深信服 AF、网神 SecGate3600
auth:
  type: session
  session:
    login:
      method: POST
      path: /api/v1/namespaces/public/login
      body: { name: "${config.username}", password: "${secret.password}" }
      success: resp.status == 200 && resp.body.code == 0
      extract: { token: resp.body.data.loginResult.token }
    apply:
      cookies: { token: "${auth.token}" }       # 或 headers: { X-Auth: "${auth.token}" }
    ttl: 20m
    reloginWhen: resp.status == 401 || (has(resp.body.code) && resp.body.code == 401)
    logout: { method: POST, path: /api/v1/namespaces/public/logout }    # 可选

# 6. sign —— 深信服 aTrust（HMAC-SHA256）
auth:
  type: sign
  sign:
    vars:
      ts: string(unixSeconds(now))
      nonce: uuid()
      msgParts: "[request.query, request.bodyText].filter(s, s != '')"
    headers:
      X-Ca-Key: "${config.app_id}"
      X-Ca-Nonce: "${vars.nonce}"
      X-Ca-TimeStamp: "${vars.ts}"
      X-Ca-Sign: >-
        ${hmacSHA256Hex(
          'appId=' + config.app_id + '&appSecret=' + secret.app_secret +
          '&timestamp=' + vars.ts + '&nonce=' + vars.nonce,
          request.path + (vars.msgParts.size() > 0 ? '?' + vars.msgParts.join('&') : ''))}
```

执行器语义：
- **session**：按设备实例缓存，`singleflight` 防并发重复登录；命中 `reloginWhen` 时重登并**重试一次**；TTL 到期惰性重登。
- **sign**：`request.bodyText` 是**实际发送的字节**（紧凑 JSON 只序列化一次，签名与发送共用），避免签名与报文不一致。

### 4.6 请求模板（connector.templates）

用于 SecGate3600 这类「所有接口共用一个 RPC 信封」的设备，消除重复：

```yaml
templates:
  rest_envelope:
    method: POST
    path: /v1.0/rest
    body:
      - head:
          module: "${op.params.module}"
          function: "${op.params.function}"
          page_index: "${default(input.page, 1)}"
          page_size: "${default(input.page_size, 20)}"
        body: "${default(input.body, {})}"
    response:
      success: resp.status == 200 && resp.body[0].head.error_code == 0
      error: { code: "string(resp.body[0].head.error_code)", message: "resp.body[0].head.error_string" }
      data: resp.body[0].body
```

操作引用：`request: { template: rest_envelope, params: { module: firewall, function: get_policy } }`。操作内字段覆盖模板同名字段。

### 4.7 operations/*.yaml

```yaml
operations:
  - id: ipgroup.get                     # 包内唯一，小写点分
    title: { zh: 查询 IP 组详情, en: Get IP group }
    kind: readonly                      # readonly | mutation
    risk: L0                            # readonly 恒为 L0；mutation 默认 L2
    idempotent: true
    tags: [object]
    sourceRef: "深信服 AF 8.0.85 OpenAPI 手册 §4.2"   # 来源追溯（转换包可填 upstream 位置）
    input:
      type: object
      required: [uuid]
      properties: { uuid: { type: string, title: IP 组 UUID } }
    output: { type: object }            # 可选，供 OAPI/表单/文档使用
    request:
      method: GET
      path: "/api/v1/namespaces/public/ipgroups/${input.uuid}"
      query: {}
      headers: {}
      body: null
    response:
      success: resp.status == 200 && resp.body.code == 0      # 缺省：2xx
      error: { code: "string(resp.body.code)", message: "resp.body.message" }
      data: resp.body.data                                     # 缺省：resp.body
      items: resp.body.data.items                              # 列表型操作（统一查询表格化用）
      total: resp.body.data.total
    pagination:                         # 可选
      type: offset                      # offset | page | cursor
      offsetParam: _start
      limitParam: _length
      pageSize: 100
      maxPages: 50
```

**校验规则（validator 强制）**：
- `kind: readonly` 不得声明为 `risk` L1/L2
- `mutation` 操作必须有 ≥1 条离线用例
- `secret.*` 不得出现在 `response` 中
- 所有 CEL 在导入时预编译，类型/语法错误即拒绝导入

### 4.8 capabilities.yaml（能力绑定）

```yaml
bindings:
  - capability: blocklist.read
    steps:
      - id: list
        operation: ipgroup.get
        input: { uuid: "${config.block_group_uuid}" }
    output:        # 归一化到能力字典规定的输出 schema
      items: "${steps.list.data.ipRanges.map(r, {'target': r.start, 'kind': 'ip', 'raw': r})}"

  - capability: network.block_ip
    precheck:      # 可选：前置条件
      - expr: config.block_group_uuid != ''
        message: 设备未配置封禁 IP 组
    snapshot:      # 变更前快照（写入 before）
      operation: ipgroup.get
      input: { uuid: "${config.block_group_uuid}" }
    steps:
      - id: current
        operation: ipgroup.get
        input: { uuid: "${config.block_group_uuid}" }
      - id: patch
        operation: ipgroup.update
        skipIf: "steps.current.data.ipRanges.exists(r, r.start == cap.ip)"     # 幂等：已存在则跳过
        input:
          uuid: "${config.block_group_uuid}"
          ipRanges: "${steps.current.data.ipRanges + [{'start': cap.ip}]}"
    verify:
      operation: ipgroup.get
      input: { uuid: "${config.block_group_uuid}" }
      assert: "result.data.ipRanges.exists(r, r.start == cap.ip)"
    rollback:
      - id: current
        operation: ipgroup.get
        input: { uuid: "${config.block_group_uuid}" }
      - id: patch
        operation: ipgroup.update
        input:
          uuid: "${config.block_group_uuid}"
          ipRanges: "${steps.current.data.ipRanges.filter(r, r.start != cap.ip)}"
    onVerifyFail: rollback              # rollback | alert
```

**硬约束（validator）**：
- 能力字典中 `risk: L1` 的写能力，绑定**必须**同时有 `verify` 与 `rollback`；缺任一则该绑定在本包内被**强制提升为 L2**并在导入报告中告警
- 绑定 `output` 必须通过能力字典的 output schema 校验（离线用例中验证）

### 4.9 tests

```yaml
# tests/probe.yaml —— 设备「测试连接」与健康检查使用
probe:
  operation: system.profile
  input: {}
  assert: "has(result.data.version)"
  versionExpr: "result.data.version"      # 可选：上报固件版本

# tests/cases/ipgroup.yaml
cases:
  - name: 查询 IP 组
    operation: ipgroup.get
    config: { base_url: "http://mock", username: admin }
    secret: { password: test }
    input: { uuid: g1 }
    mock:                               # 内置 mock 服务按顺序匹配
      - match: { method: POST, path: /api/v1/namespaces/public/login }
        respond: { status: 200, body: { code: 0, data: { loginResult: { token: t1 } } } }
      - match: { method: GET, path: /api/v1/namespaces/public/ipgroups/g1, cookies: { token: t1 } }
        respond: { status: 200, body: { code: 0, data: { uuid: g1, ipRanges: [] } } }
    expect:
      success: true
      assert: "output.uuid == 'g1'"

  - name: 封禁 IP 能力端到端
    capability: network.block_ip
    config: { base_url: "http://mock", username: admin, block_group_uuid: g1 }
    secret: { password: test }
    input: { ip: 1.2.3.4, ttl: 24h, reason: test }
    mock: [ ... ]
    expect: { success: true, verify: true }
```

`secfabric pkg test <dir>`：启动内置 mock，逐用例执行，校验请求是否命中 `match`（含认证头/Cookie/签名存在性）、断言输出。**这是包的 CI 门禁**。另有 `tests/live/*.yaml`（转换自 flocks 真机 fixtures），仅在 `--live --device <id>` 时执行。

### 4.10 包的生命周期与信任

- 导入：上传 `.sfpkg` / zip → 解析 → JSON Schema 校验 → CEL 预编译 → 语义校验（§4.7/§4.8）→ 跑离线用例（可配置为导入门禁）→ 落库（不可变）
- 状态：`active | disabled`；被设备引用的版本不可删除，只能禁用
- 升级：新版本独立导入，设备在 UI 上「切换包版本」（会先对比操作差异）
- 信任等级（展示用）：`official`（随平台发布）/ `converted` / `community`；`redistributable: false` 的包在 UI 标注且导出时警告

---

## 5. 标准能力字典 v1

内置于平台（`internal/capability/dict/*.yaml`，go:embed），版本化；包可声明 `x-<vendor>.<name>` 扩展能力。

| 能力 | 类型 | 风险 | 输入 | 归一化输出 |
|---|---|---|---|---|
| `device.health` | readonly | L0 | — | `{status, version, raw}` |
| `blocklist.read` | readonly | L0 | `{target?}` | `{items: BlockEntry[]}` |
| `network.block_ip` | mutation | L1 | `{ip, ttl, reason}` | `{applied: bool}` |
| `network.unblock_ip` | mutation | L1 | `{ip, reason}` | `{applied: bool}` |
| `network.block_domain` | mutation | L1 | `{domain, ttl, reason}` | `{applied: bool}` |
| `network.unblock_domain` | mutation | L1 | `{domain, reason}` | `{applied: bool}` |
| `host.isolate` | mutation | L1 | `{host, mode, ttl, reason}` | `{applied: bool}` |
| `host.release` | mutation | L1 | `{host, reason}` | `{applied: bool}` |

`BlockEntry = {target, kind: ip|cidr|domain, expiresAt?, source?, raw}`。

`ip` 支持 IPv4/IPv6/CIDR（字典 schema 用 `format`），`ttl` 为 Go duration，默认 `24h`，上限由系统设置（默认 `720h`）。

策略/NAT/VS/WAF 站点等 CIM 归一化模型**不在本轮**，字典结构已为其预留。

---

## 6. 转换器：把 flocks / OctoBus 变成 SFP 包（扩展性验证）

### 6.1 架构

```go
type Converter interface {
    Name() string                                   // flocks | openapi | octobus
    Convert(ctx context.Context, src Source, opt Options) (*pkgspec.Package, *Report, error)
}
```

CLI：
```bash
secfabric convert flocks  <plugin-dir> -o <out-dir>
secfabric convert openapi <spec.json|url> --name x-y -o <out-dir>
secfabric convert octobus --url http://octobus:9000 --capset dev [--token-env OCTO_TOKEN] -o <out-dir>
```

输出 = SFP 包目录 + `CONVERSION_REPORT.md`（机器可读的 `conversion-report.json` 同时生成）。**转换器只产出 SFP，从不被导入器直接识别**——导入器只认 SFP。

### 6.2 flocks 转换器

实测输入（`AgentFlocks/flocks@dde8faa`，13 个设备插件）：

| 插件 | 接口清单 | 清单条目（总/变更） | 认证实现 |
|---|---|---|---|
| chaitin_safeline_waf_v1_0_0 | 有 | 82 / 58 | 静态头 `API-TOKEN` |
| chaitin_dongjian_v2_8 | 有 | 121 / 43 | 静态 Token |
| chaitin_muyun_api_v3 | 有 | 778 / 370 | 静态 Token |
| sangfor_atrust_v3 | 有 | 96 / 68 | HMAC-SHA256 签名 |
| secgate3600_v3_6_6_0 | 有 | 400 / 239 | 登录会话 + RPC 信封 |
| sangfor_af_v8_0_48 / 85 | 无（代码内） | — | 登录会话（Cookie token） |
| 360_fw_v5_5 / 360_waf_v5_5 | 无（代码内 dict） | — | custom |
| huaweicloud_waf_v39 | 无 | — | custom（华为云签名） |
| huorong_edr_v1_0 | 无 | — | custom |
| onesig ×2 | 无 | — | custom |

**全部 13 个插件的 `_provider.yaml` 都是 `auth: custom`，认证逻辑在 handler.py 中。**

**分级转换策略**：

| 级别 | 适用 | 做法 |
|---|---|---|
| **T1 全自动** | 有 `*_api_catalog.json` 的 5 个 | 每条清单 → 一个操作（`id` 由 method+path 生成，`kind` 直接沿用，mutation 定为 L2）；分组工具 YAML 中 `- action: METHOD /path` 描述行 → 具名操作；`credential_fields` → credentials schema（`storage: secret` → `x-sf-secret`） |
| **T2 半自动** | 路径写在 handler.py 的插件 | 静态抽取 `_call("METHOD", f"{CONST}/path/{...}", action="name")`、`ACTION_SPECS`/`GET_ACTIONS` 字典字面量，解析常量拼接；抽不出的列入报告 |
| **T3 需人工/插件** | 华为云签名等无法声明的 | 生成骨架包 + 报告标注 `requires: plugin`（本轮不实现 plugin，作为扩展性缺口记录） |

**认证映射表**（转换器内置，按 flocks provider 名匹配；认证是代码，无法通用推断）：

| provider | 映射 |
|---|---|
| chaitin_safeline_waf / chaitin_dongjian / chaitin_muyun | `apikey`（header 名按插件实测） |
| sangfor_atrust | `sign`（§4.5 示例） |
| secgate3600 | `session` + `templates.rest_envelope` |
| sangfor_af | `session`（Cookie token） |
| 其余 | `none` + 报告标注「认证需人工补全」 |

`_test.yaml` 的 `connectivity` → `tests/probe.yaml`；`fixtures` → `tests/live/*.yaml`（真机用例，无 mock 响应）。

**旗舰包人工精修（本轮交付）**：`chaitin-safeline-waf`、`sangfor-af` 两个包在转换结果基础上补齐 `capabilities.yaml`（`blocklist.read` / `network.block_ip` / `network.unblock_ip` 含 verify+rollback）和离线 mock 用例。它们是响应控制端到端的真实样板。接口细节需真机验证的在 `sourceRef` 中标注。

**合规**：flocks 为 Apache-2.0。被转换的插件源文件 vendored 到 `third_party/flocks/`（保留 LICENSE），转换包 `NOTICE` 写明来源与修改声明。

### 6.3 OpenAPI 转换器（通用基座）

OpenAPI 3.x → SFP：
- 每个 `paths × method` → 操作；`operationId` → `id`（无则由 method+path 生成）
- 参数（path/query/header）+ requestBody schema 合并为 input schema；请求构建按参数位置生成
- 2xx 响应 schema → output schema
- `securitySchemes` → 认证策略（http basic/bearer、apiKey header/query 可直接映射；oauth2 记为缺口）
- `kind` 推断：`GET/HEAD` → readonly；其余 → mutation（L2），报告中列出供人工复核

### 6.4 OctoBus 转换器（= OpenAPI 转换器 + OctoBus 配置）

> 2026-10-07 修订：本节的源码隔离规定已由 D27 取代——允许阅读 OctoBus 实现 / proto / mock_upstream 并本机运行以提取厂商接口事实，仍不得复制其代码与文字；原生移植见 [`package-catalog.md`](package-catalog.md) §4–§5。以下为原「公开 OpenAPI 桥接」转换器说明，作为运行时互操作路径保留。

**只使用 OctoBus 公开文档化的网络接口，不读取、不复制其任何源码（GPL-3.0）**：
- 输入：运行中的 OctoBus 地址 + capset（+ 可选 Token）
- 拉取 `GET /capsets/{capset}/openapi.json`（OctoBus README 文档化的标准 OpenAPI）
- 交给 OpenAPI 转换器，叠加 OctoBus 配置：
  - 路径 `/capsets/{capset}/connect/{instance}/{full_service}/{method}` 中的 `capset`、`instance` 参数化为设备配置 `config.capset`、`config.octobus_instance` → **一个 OctoBus service 生成一个 SFP 包，多台设备对应多个 OctoBus instance**
  - Connect RPC 均为 POST，`kind` 改按方法名推断：`Get|List|Query|Search|Describe|Count|Check|Fetch|Lookup|Stat` 前缀 → readonly，其余 → mutation（L2）
  - 错误映射：Connect 错误体 `{code, message}`
  - 认证：capset 有 Token 时为 `bearer`
- 元数据：`source.from: octobus`、`upstreamLicense: GPL-3.0`、**`redistributable: false`**（仅本地使用，不随 secfabric 发布）
- 测试：单元测试使用**自行编写**的仿 OctoBus OpenAPI 夹具；可选集成测试用官方镜像 `ghcr.io/chaitin/octobus` + 其 calculator 示例真实跑通

**这一设计本身就是扩展性证明**：OctoBus 转换出的包不需要任何特殊传输或平台改动，就是普通 SFP HTTP 包。

### 6.5 验收指标（扩展性的量化证据）

| 指标 | 目标 |
|---|---|
| 13 个 flocks 插件转换后通过 `pkg validate` | 13/13 |
| T1 插件（5 个）操作覆盖率 | 100%，认证完成映射 |
| sangfor_af T2 抽取覆盖率 | ≥ 80% action |
| 旗舰包 `pkg test` | 全绿，含能力端到端用例 |
| OctoBus 夹具转换 golden 测试 | 通过 |
| 汇总报告 `docs/conversion-coverage.md` | 列出每个插件的覆盖率与缺口分类（认证/路径/需插件） |

---

## 7. 执行引擎与统一查询

### 7.1 HTTP 执行器

- 每设备实例独立 `http.Client`（TLS 校验/自定义 CA/超时），连接复用
- 每设备令牌桶限流 + 并发上限（包默认值，设备可覆盖）
- 重试：仅 `idempotent: true` 的操作，在超时/5xx 时指数退避，最多 2 次
- 分页：按 `pagination` 自动翻页，受 `maxPages` 与调用方 `limit` 双重约束
- 响应体上限，超限截断并标记
- 脱敏：日志与审计只记 method/path/status/耗时；`secret.*` 值在任何错误信息中替换为 `***`
- 出站约束：§4.4 硬规则

### 7.2 统一查询

两种入口：

**能力查询（主入口）**
```
POST /api/v1/query/capability
{ "capability": "blocklist.read",
  "selector": { "labels": { "zone": "boundary" }, "deviceIds": [], "deviceTypes": ["firewall"] },
  "input": {}, "limit": 500, "timeout": "30s" }
```
→ 解析选择器 ∩ 调用者数据范围 ∩ 支持该能力的设备 → 并发扇出 → 返回：

```json
{
  "capability": "blocklist.read",
  "summary": { "matched": 16, "ok": 13, "failed": 2, "timeout": 1, "unsupported": 0 },
  "partial": true,
  "results": [
    { "deviceId": "fw-bd-01", "deviceName": "边界FW-01", "status": "ok",
      "latencyMs": 230, "data": { "items": [ ... ] } },
    { "deviceId": "fw-bd-07", "status": "error", "error": { "code": "SF_UPSTREAM_AUTH", "message": "登录失败" } }
  ]
}
```

**操作直调（调试台）**：`POST /api/v1/devices/{id}/operations/{opId}/invoke`，**仅允许 readonly**；mutation 返回 `SF_MUTATION_REQUIRES_CHANGE` 并提示走变更流程。

---

## 8. 响应控制

### 8.1 变更状态机

```
            ┌──────── rejected / canceled
created ─► prechecked ─► planned ─► pending_approval ─► approved ─► applying ─► verifying ─► succeeded
   │            │                        (L2)                              │             │
   └─ 护栏拒绝 ──┘                                                         └► partially_failed / failed
                                                                                          │
                                       succeeded/partially_failed ──(TTL 到期 / 手动)──► rolling_back ─► rolled_back / rollback_failed(drift)
```

L1：`planned → approved` 自动跳过审批（事后通知）。

### 8.2 执行管道

```
请求（capability + selector + input + reason + ttl）
 1. 鉴权：change:create 权限；selector ∩ 数据范围（越权设备直接拒绝，不静默过滤）
 2. 护栏（§8.3）
 3. 设备解析：支持该能力 + enabled + 健康状态非 down
 4. 幂等：idempotencyKey（缺省 = hash(capability, 规范化 input, 设备集合)），窗口内命中返回原 change
 5. plan：逐设备求值 precheck；执行 snapshot 写 before；渲染步骤摘要（脱敏）
 6. 风险定级：max(能力风险, 绑定风险, 护栏升级)
 7. 审批：L1 自动；L2 等待 approvals_required 个批准（审批人 ≠ 发起人）
 8. apply：每设备获取 DB 租约锁；设备间并发（上限可配）；逐步骤执行，记录结果
 9. verify：断言失败按 onVerifyFail 处理（默认自动回滚该设备）
10. 结果汇总：全成 succeeded；部分 partially_failed；回滚失败或结果未知 → drift=true
11. 通知 + 审计
```

### 8.3 护栏（硬拦截，位于 API 之下，任何调用方不可绕过）

| 护栏 | 规则 | 处理 |
|---|---|---|
| 保护清单 | `sf_protected_target` 中的 IP/CIDR/域名（DNS、办公出口、专线、核心业务、设备自身） | 拒绝 |
| 目标合法性 | `0.0.0.0/0`、`::/0`、环回、组播、本机；私网地址需 `allowInternal: true` 且有 `change:internal_target` 权限 | 拒绝 |
| TTL | 封禁类能力缺省注入 `24h`；超过系统上限拒绝 | 补全/拒绝 |
| 速率 | 每用户/Token、每能力的窗口上限（默认 30 次/小时） | 拒绝 |
| 批量规模 | 目标设备数 > 阈值（默认 20） | 升级 L2 |
| reason | 写操作必填，长度 ≥ 4 | 拒绝 |

### 8.4 TTL 调度与回滚

- 进程内调度器每 30s 扫描到期 change，通过 DB 租约（`sf_lease`）保证多副本下只执行一次
- 回滚按绑定 `rollback` 步骤逐设备执行，仅对 apply 成功的设备
- 手动回滚需 `change:rollback` 权限
- 回滚失败 → `rollback_failed` + `drift=true`，UI 醒目标识，可「重试回滚」

### 8.5 通知

Webhook（HMAC-SHA256 签名头 `X-SF-Signature`），事件：`change.created / pending_approval / approved / rejected / succeeded / partially_failed / failed / rolled_back / rollback_failed`。

---

## 9. 用户、角色与权限

### 9.1 认证

| 方式 | 用途 | 实现 |
|---|---|---|
| 会话 | Web 控制台 | 用户名密码登录 → 不透明会话 Token（仅存 SHA-256），`HttpOnly; Secure; SameSite=Strict` Cookie；空闲 2h / 绝对 12h 过期；可在「我的会话」中吊销 |
| API Token | OAPI、自动化 | `sfp_` 前缀 + 32 字节随机，仅创建时显示一次，库中存 SHA-256；可设过期、scopes、selector |

- 密码：argon2id；统一密码策略见 D18；首次登录强制改密；默认每 IP 10/min + 每（IP、账户）5/min 组合限速；账户连续 10 次失败锁定 15 分钟（D17）
- 引导管理员：首次启动若无用户，读取 `SF_BOOTSTRAP_ADMIN_PASSWORD`，未设置则随机生成并**只打印一次**到日志；或 `secfabric admin create`
- 身份源接口（`IdentityProvider`）预留 OIDC/LDAP，本轮只实现 local
- 状态改变类请求要求 `Content-Type: application/json`（配合 SameSite 防 CSRF）

### 9.2 权限模型

**权限点**（`resource:action`）：

```
device:read  device:write          package:read  package:import  package:manage
query:execute                      change:read   change:create   change:approve
change:rollback  change:internal_target
audit:read  user:manage  role:manage  token:manage  settings:manage  protected:manage
```

**内置角色**（不可删，可复制为自定义角色）：

| 角色 | 权限 |
|---|---|
| admin | 全部 |
| operator | device:read, package:read, query:execute, change:read, change:create, change:rollback |
| approver | device:read, change:read, change:approve |
| auditor | 所有 `*:read`、audit:read（只读） |
| viewer | device:read, package:read, change:read |

**数据范围**：`RoleBinding = (user, role, scope)`，`scope` 为可选设备标签选择器（如 `{zone: boundary}`）。有效设备集 = 各绑定范围之并；查询、变更、设备列表一律在该集合内执行。**越权目标显式拒绝**。

**职责分离**：审批人不得为发起人；admin 也不例外（可在设置中对单人部署场景关闭，并记审计）。

**Token**：scopes 必须是所属用户权限的子集，selector 与用户数据范围取交集；用户被禁用则其 Token 全部失效。

---

## 10. 审计（防篡改）

- `sf_audit_log` 仅追加；每条 `hash = SHA-256(prev_hash ‖ 规范化 JSON(记录))`，形成哈希链
- `GET /api/v1/audit/verify` 校验全链，报告首个断点
- 事件覆盖：登录/登出/失败、用户/角色/Token 变更、包导入/禁用、设备增删改（**不含凭证值**）、查询执行（能力、设备集、结果统计）、变更全生命周期、审批、回滚、设置修改、保护清单修改
- 字段：时间、操作者（类型/ID/名称）、动作、资源、结果、详情、来源 IP、请求 ID

---

## 11. 标准 OAPI

### 11.1 两套前缀

| 前缀 | 调用方 | 认证 | 稳定性 |
|---|---|---|---|
| `/api/v1` | Web 控制台 | 会话 Cookie 或 Token | 随版本演进 |
| `/oapi/v1` | 外部系统 | **仅 API Token** | **稳定契约**，破坏性变更只能进 `/oapi/v2` |

### 11.2 /oapi/v1 端点

```
GET    /oapi/v1/capabilities                       能力字典 + 当前可用设备数
GET    /oapi/v1/devices                            设备列表（数据范围内）
POST   /oapi/v1/query/capability                   能力查询
POST   /oapi/v1/devices/{id}/operations/{op}/invoke  只读操作直调
POST   /oapi/v1/changes                            发起变更
GET    /oapi/v1/changes/{id}                       变更详情
GET    /oapi/v1/changes                            变更列表
POST   /oapi/v1/changes/{id}/approve | /reject     审批（供 ITSM 回调）
POST   /oapi/v1/changes/{id}/rollback              回滚
GET    /oapi/v1/audit                              审计查询
GET    /oapi/v1/openapi.json                       OpenAPI 3.1 文档（公开）
```

### 11.3 契约约定

- 错误：`{"code":"SF_xxx","message":"...","details":{},"requestId":"..."}`，错误码表随文档发布
- 分页：`page/pageSize` → `{items, total}`
- 时间：RFC 3339 UTC
- OpenAPI 生成链：`.api` DSL → `goctl api swagger` → kin-openapi `openapi2conv` → OpenAPI 3.1 → 嵌入二进制；能力的 input/output schema 动态注入文档

---

## 12. 前端

### 12.1 技术栈

Vite + React 19 + TypeScript + Tailwind CSS v4 + shadcn/ui（radix）+ TanStack Query + TanStack Table + React Router + react-hook-form + zod + react-i18next（zh-CN / en）+ lucide 图标。构建产物 go:embed 进二进制；开发态 Vite 代理到后端。

### 12.2 信息架构

```
概览        设备健康、待审批、进行中/最近变更、漂移告警
查询        统一查询工作台
响应        发起响应（向导）
审批        待我审批
变更        变更列表 / 详情（时间线、逐设备步骤、回滚）
设备        列表 / 新建编辑（表单由包 credentials schema 生成）/ 测试连接 / 操作调试台
包          列表 / 详情（操作、能力绑定、认证、用例、来源许可、转换报告）/ 导入 / 校验
能力        能力字典浏览 + 支持的包与设备
审计        日志查询 + 哈希链校验
系统        用户、角色、API Token、保护清单、护栏参数、Webhook、关于
API 文档    OpenAPI 渲染
```

### 12.3 关键交互

- **查询工作台**：选能力（或设备+操作）→ 标签选择器（chip 输入，实时显示命中设备数）→ JSON Schema 自动表单 → 结果：汇总条（成功/失败/超时）+ 合并表格（带设备列）+ 逐设备 Tab + 原始 JSON；导出 CSV/JSON
- **响应向导**：能力 → 目标（选择器 + 命中设备预览，越权设备高亮）→ 参数（TTL、reason）→ **计划预览**（逐设备步骤、before 快照、风险等级、是否需审批）→ 提交
- **审批页**：计划差异 + 发起人 + 理由 + 风险，批准/驳回需填意见
- **风险视觉语言**：L0 中性、L1 琥珀、L2 红；所有破坏性动作二次确认（L2 需输入目标名确认）
- **通用**：⌘K 命令面板、暗色模式、空状态给出下一步指引、表格列配置与密度切换
- **JSON Schema 表单渲染器**：基于 shadcn 自研，支持 string（format: uri/ipv4/ipv6/password/duration）、number、boolean、enum、string 数组、嵌套 object；`x-sf-secret` 字段编辑态显示「已设置/重新设置」，永不回显

---

## 13. 安全设计

| 项 | 做法 |
|---|---|
| 凭证加密 | AES-256-GCM；主密钥 `SF_MASTER_KEY`（base64 32 字节）或 `SF_MASTER_KEY_FILE`；缺省在数据目录生成 `master.key`（0600）并告警；凭证字段 API 只写不读 |
| 凭证引用 | secret 值可写为 `env:NAME`，运行时从环境变量取，适配外部密钥管理。**仅允许前缀为 `Security.SecretEnvPrefix`（默认 `SF_DEVICE_SECRET_`）的变量**；`SF_MASTER_KEY*`、`SF_META_DSN`、`SF_BOOTSTRAP_ADMIN_PASSWORD` 等平台变量永远拒绝；写入时与执行时双重校验（D14） |
| 出站 | §4.4 主机锁定；可选全局出站白名单（CIDR/域名） |
| 表达式 | CEL 成本上限 + 函数白名单 + secret 输出禁令 |
| 包导入 | 包大小上限、文件数上限、路径穿越防护（解包时拒绝 `..` 与绝对路径、符号链接） |
| Web | 安全响应头（CSP、X-Frame-Options、Referrer-Policy）、登录限速、会话吊销 |
| 日志 | 结构化日志、请求 ID；任何层不输出 secret |
| 供应链 | 依赖许可证检查（禁止 GPL/AGPL 依赖进入二进制） |

---

## 14. 预留扩展点（本轮不实现，接口先定）

| 扩展点 | 预留方式 |
|---|---|
| **go-plugin 传输** | `connector.transport: plugin`；包内 `plugins/<os>_<arch>/<name>` + SHA-256；gRPC 接口 `Describe() / Invoke(op, input, config, secret) → (data, error)`；平台负责进程生命周期与超时。T3 转换缺口（华为云签名等）由此兜底 |
| **MCP 出口** | 按「Token + 数据范围」暴露能力为 MCP tools；只暴露能力不暴露厂商操作 |
| **CIM 归一化** | 能力字典增加 `policy.read / nat.read / lb.read / waf.site.read`，output schema 即 CIM；安全数据（告警/事件/资产/漏洞等）的统一字段模型已由数据面的数据种类字典承担（[`data-query.md`](data-query.md) §2） |
| **采集入库** | 数据集 `collect` 段 + 持久表（SQLite/PG/ClickHouse/Doris）+ 可插拔 SPL 查询引擎，与 API 模式共用字典、转换定义与条件模型（[`data-query.md`](data-query.md) §4.4、D19–D21） |
| **身份源** | `IdentityProvider` 接口：OIDC、LDAP |
| **通知** | `Notifier` 接口：企业微信、钉钉、飞书、邮件 |
| **转换器** | `Converter` 接口：新增来源 = 新增实现 |
| **NETCONF 传输**（2026-10-07 记录） | `connector.transport: netconf`：SSH 子系统 + NETCONF 1.0/1.1 帧、subtree get / edit-config、主机密钥校验与出站限制、XML 映射；用于绿盟 NGFW 及华为 / H3C 等 NETCONF 设备，按需单独立项 |

---

## 15. 数据库设计

统一前缀 `sf_`；`deploy/migrations/{sqlite,postgres}/` 双方言、可逆；启动自动 up。

```
sf_user            id, username(uniq), display_name, email, password_hash, status,
                   must_change_password, failed_attempts, locked_until, last_login_at, created_at, updated_at
sf_role            id, name(uniq), display_name, description, builtin, permissions(json), created_at, updated_at
sf_role_binding    id, user_id, role_id, scope(json, nullable), created_at
sf_session         id, user_id, token_hash(uniq), ip, user_agent, created_at, last_seen_at, expires_at, revoked_at
sf_api_token       id, user_id, name, prefix, token_hash(uniq), scopes(json), selector(json),
                   expires_at, last_used_at, revoked_at, created_at

sf_package         id, name, version, display_name(json), vendor, product, device_types(json),
                   license, redistributable, source(json), digest, status, spec(json 全量规范化包),
                   test_report(json), imported_by, imported_at          uniq(name, version)
sf_package_operation  package_id, op_id, kind, risk, title(json), tags(json)        （列表/检索用的冗余）
sf_package_binding    package_id, capability, risk, has_verify, has_rollback        （能力路由用的冗余）

sf_device          id, name(uniq), package_name, package_version, labels(json), config(json),
                   secret_cipher(blob), health_status, health_message, product_version,
                   last_checked_at, enabled, created_by, created_at, updated_at

sf_protected_target id, kind(ip|cidr|domain), value, reason, created_by, created_at

sf_change          id, capability, input(json), selector(json), reason, risk, status,
                   requester_kind, requester_id, idempotency_key, approvals_required,
                   expire_at, drift, plan(json), error, created_at, updated_at, finished_at
sf_change_target   id, change_id, device_id, status, steps(json), before(json), after(json),
                   rollback_steps(json), error, attempts, drift, updated_at
sf_approval        id, change_id, approver_id, decision, comment, created_at
sf_lease           name(pk), holder, expires_at          （设备锁 device:<id>、调度器锁 scheduler:ttl）

sf_audit_log       id, ts, actor_kind, actor_id, actor_name, action, resource_kind, resource_id,
                   result, detail(json), ip, request_id, prev_hash, hash
sf_setting         key(pk), value(json), updated_by, updated_at
sf_webhook         id, name, url, events(json), secret_cipher, enabled, created_at
```

---

## 16. 工程结构

```
secfabric/
  LICENSE  NOTICE  README.md  README.en.md  CONTRIBUTING.md  SECURITY.md  AGENTS.md  CLAUDE.md
  go.mod                         module github.com/JimWen/secfabric
  main.go                        → cmd.Execute()（cobra：serve / migrate / admin / pkg / convert / demo / version）
  Makefile                       api / model / migrate / oapi / web / build / test / lint / check
  internal/
    app/restful/
      api/*.api                  go-zero DSL：auth user role token device package query capability change approval audit setting oapi
      etc/secfabric.yaml         默认配置（SQLite）
      internal/{handler,logic,svc,types,config,middleware}
    dal/{model,query}            gorm/gen 生成（make model：迁移到临时 SQLite 后反向生成）
    pkgspec/                     SFP 类型、加载、JSON Schema 校验、语义校验
    expr/                        CEL 环境、内置函数、${} 插值
    executor/                    HTTP 执行器、6 种认证、会话缓存、限流、分页、mock 服务（测试与 pkg test 共用）
    capability/                  能力字典（dict/*.yaml embed）+ 绑定解析执行
    registry/                    包导入/存储/版本
    device/  query/  change/  rbac/  auth/  audit/  secret/  notify/  lease/
    convert/{flocks,openapi,octobus}/
    webui/                       go:embed web/dist
  deploy/
    migrations/{sqlite,postgres}/ + embed.go
    goctl/1.9.2/                 定制 goctl 代码生成模板
    docker/Dockerfile
  docs/
    spec/package-v1.md           SFP 规范（对外）
    spec/schemas/*.json          包文件 JSON Schema
    spec/capabilities-v1.md      能力字典
    guides/package-authoring.md  包开发指南
    conversion-coverage.md       转换覆盖率报告
    design/secfabric-design.md   本文档副本
  packages/                      标准 SFP 设备包目录
  web/                           Vite 前端
```

**工程纪律**：
- API 先写 `.api` DSL，`make api` 生成，禁止手写生成代码；非 JSON 接口（文件上传）放 `customroutes.go`
- 表结构只经 migration；model 只经 gorm/gen
- 平台元数据走 gorm；设备调用走执行器，二者不混
- TDD；每轮 `gofmt -l .` 为空、`go vet ./...`、`go test ./...`、前端 `lint/test/build` 全绿

### 12 补充：演示模式

`secfabric demo` 启动一个内置的「演示防火墙」模拟器（实现 `examples/packages/demo-firewall` 包的接口：登录会话、黑名单增删查、健康检查，可注入故障与延迟），并自动导入演示包、创建 3 台演示设备（其中 1 台可配置为故障）。**无真实设备即可完整体验查询、响应、审批、回滚。**这也是 e2e 测试的底座。

---

## 17. 实施计划（codex 执行，6 轮）

每轮流程：codex 按本轮任务 TDD 实现 → 本地全量验证 → **codex review → 修复 → 再 review，直至无有效意见** → Claude 独立复核（跑验证 + 审查 diff）→ 进入下一轮。

### R1 工程骨架 + 认证与权限

- 仓库初始化（Apache-2.0、NOTICE、README 双语骨架、AGENTS.md/CLAUDE.md 写入本节工程纪律）
- go-zero 骨架、goctl 模板、配置、migration 0001（用户/角色/绑定/会话/Token/审计/设置/租约）、gorm/gen
- 认证中间件（会话 + Token 统一 Principal）、argon2id、登录锁定、引导管理员、RBAC 中间件 + 数据范围解析器
- 审计哈希链（基础写入与校验）
- 前端：Vite 脚手架、shadcn、布局（侧边栏/顶栏/⌘K 占位）、i18n、暗色模式、登录页、用户/角色/Token 管理页
- go:embed 前端，`secfabric serve` 单二进制可用

**验收**：`make check` 全绿；单二进制启动后可登录；RBAC 拒绝用例、会话吊销、Token 作用域、审计链校验均有测试；Playwright 登录冒烟通过。

### R2 SFP 协议 + 执行内核

- `pkgspec`：类型、加载（目录/.sfpkg）、包文件 JSON Schema、语义校验（§4.7/§4.8 全部规则）
- `expr`：CEL 环境、白名单函数、`${}` 插值三种形态、secret 输出禁令、成本上限
- `executor`：HTTP 执行、6 种认证（session 的 singleflight 与重登重试、sign 的 bodyText 一致性）、请求模板、分页、响应映射、限流、重试、出站主机锁定、脱敏
- 内置 mock 服务 + `secfabric pkg validate | test | pack`
- `examples/packages/demo-firewall` 演示包 + 演示设备模拟器
- `docs/spec/package-v1.md` 完整规范 + schemas

**验收**：每种认证策略有 httptest 用例；aTrust 风格签名有固定向量 golden 测试；session 过期重登重试有测试；出站越界被拒有测试；demo-firewall `pkg test` 全绿。

### R3 包管理 + 设备 + 统一查询 + 审计

- 包导入/列表/详情/禁用 API 与页面（导入时可选跑离线用例）
- 设备 CRUD（schema 驱动表单、AES-GCM 加密、`env:` 引用）、测试连接、健康检查调度
- 只读操作直调、能力查询扇出（部分失败显式化）
- 能力字典加载 + 能力页面；审计页面 + 链校验
- `secfabric demo` 一键演示

**验收**：e2e：导入 demo 包 → 建 3 台设备（1 台故障）→ `blocklist.read` 查询显示 2 成功 1 失败；凭证 API 不回显；越权设备被拒。

### R4 转换器（扩展性验证）

- `convert openapi`（通用）、`convert octobus`（OpenAPI + OctoBus 配置）、`convert flocks`（T1/T2/认证映射/fixtures）
- vendored `third_party/flocks/`（固定 commit `dde8faa`）；13 个插件全部转换到 `packages/`
- 精修旗舰包 `chaitin-safeline-waf`、`sangfor-af`：能力绑定 + 离线用例
- `docs/conversion-coverage.md`；转换器 golden 测试

**验收**：§6.5 全部指标。

### R5 响应控制

- 能力绑定执行（steps/skipIf/precheck/snapshot/verify/rollback）
- 变更管道、护栏、幂等、DB 租约设备锁、审批（L1 自动/L2 人工、职责分离）、TTL 调度器、回滚、drift、Webhook
- 页面：响应向导、审批、变更列表/详情（时间线 + 逐设备步骤 + 回滚）、保护清单、护栏设置

**验收**（基于 demo 设备的流程测试）：L1 封禁自动执行且 TTL 到期自动回滚（时钟可注入）；L2 需审批且发起人不能自批；保护清单 IP 被拒；同幂等键返回同一变更；3 台中 1 台失败 → partially_failed；verify 失败自动回滚；回滚失败标 drift；Playwright 响应全流程。

### R6 标准 OAPI + 发布就绪

- `/oapi/v1` 路由与 Token 认证、错误码表、OpenAPI 3.1 生成链与内嵌、API 文档页面
- Dockerfile（distroless 非 root）、发布脚本、README 双语完整版、CONTRIBUTING、SECURITY、包开发指南
- 全量 e2e；100 台演示设备扇出性能冒烟；依赖许可证检查

**验收**：OpenAPI 文档通过 kin-openapi 校验；OAPI 契约测试；`docker build && docker run` 可用；许可证检查无 GPL/AGPL。

### R7 及之后

| 轮 | 内容 |
|---|---|
| R7 | 真实浏览器操作验收问题修复（22 项，含 D18 密码策略、默认回环监听、发布包内容） |
| R8a | 浏览器复验遗留：审批人看到的能力显示名、命令面板 ARIA 语义 |
| R9 | 数据面后端：数据种类字典、SFP `datasets.yaml`、FilterSpec 与搜索栏语法、联邦检索器与 API、5 个 mock 数据源（[`data-query.md`](data-query.md) §9） |
| R10 | 数据面页面：实时检索（Splunk 式筛选、字段侧栏与取值分布、时间直方图、行级调查与响应联动）+ 日志分析占位 |
| R11a / R11b | 信息架构重组与包目录 / 种类与能力扩展、接口归类、mock 框架、OctoBus 等价验证工具（[`package-catalog.md`](package-catalog.md) §7） |
| R12–R17 | flocks 全量归类与数据集、OctoBus 分批移植（§5.1） |
| R18 | 对照厂商公开手册复核数据集、能力、范围与字段 |
| R19 | 修复 R18 已确认的手册差异（R19a 云与情报、R19b 设备与开源） |
| R20 | 配置归一化模型（D35，[`config-model.md`](config-model.md)）+ F5 BIG-IP LTM / GTM 新包 |
| R21 | CMDB：asset 扩展与 `asset.lookup`（D36）+ 蓝鲸 CMDB、ServiceNow CMDB、NetBox、iTop 包（[`itsm-cmdb.md`](itsm-cmdb.md)） |
| R22a / R22b | 工单：incident 种类、`ticket.*` 能力、协作类写能力（D37）+ ServiceNow、Jira Cloud / DC（R22a）；禅道、GLPI、蓝鲸 ITSM、BMC Helix、iTop（R22b） |
| R23 | 派单规则引擎与 L2 审批联动工单（D38） |
| R24a / R24b | 实验室真实实例验证与登记：CMDB / ITSM 六个包的只读真机报告、工单写能力实验室结果（R24a）；负载下不稳定测试的修复（R24b） |
| R25a / R25b | 补充开源 CMDB（[`itsm-cmdb.md`](itsm-cmdb.md) 第一部分 §1.3 补充）：维易 CMDB（R25a）、Ralph（R25b），并行实施，均含实验室真机只读验证；GLPI 资产（R25c）评估后不做 |
| R26 | 派单与联动工单的功能修正和界面完善：归属补齐、防洪闸、原因校验、失败原因、补偿误报、ServiceNow 处理组、规则校验；联动工单内容；派单规则 / 记录 / 变更详情界面 |
| R27 | 派单规则保存时校验处理组 / 处理人；撤回变更时联动工单追加「已取消」评论；派单规则与记录页说明文案 |
| R27b | 演示环境中 ITSM mock 提供只读工单页，派单记录中的工单链接可以打开（含评论） |
| R28a / R28b | 派单独立速率额度、资产补齐查询缓存（R28a）；告警数据集等级映射补齐，厂商无等级的明确标注（R28b）；并行实施 |

---

## 18. 决策记录

| # | 决策 | 理由 | 被否方案 |
|---|---|---|---|
| D1 | 自定义 SFP 协议，外部格式只经转换器进入 | 平台只维护一种语义；转换覆盖率可量化扩展性 | 直接兼容 flocks/OctoBus 格式（被其局限绑死：flocks 无多实例、OctoBus 依赖 protobuf+Node） |
| D2 | 表达式统一 CEL | 安全（非图灵完备、成本上限）、成熟（K8s）、一种语言覆盖签名/信封/映射/断言 | Go text/template（无类型、易被滥用）、JSONata（Go 生态弱）、内嵌 JS/Lua（引入可执行代码） |
| D3 | 认证做成 6 种声明式策略 | 实测 flocks 的认证虽全是 custom 代码，但只落在 apikey/session/sign 三种模式 | 每设备写认证代码 |
| D4 | OctoBus 经其公开 OpenAPI 转换，包标记不可再分发（**已由 D27 修订**：可读实现提取事实；本条的 OpenAPI 桥接作为运行时互操作路径保留） | 网络互操作不复制 GPL 代码；转出即普通 HTTP 包，佐证协议通用 | 解析其 proto/JS 源码（GPL 接触风险，且 HTTP 路径不在 proto 中） |
| D5 | Vite SPA + go:embed | 单二进制部署；无需 Node 运行时 | Next.js（需 Node 运行时或静态导出受限） |
| D6 | 会话用不透明 Token + 服务端表 | 可吊销、可审计、HttpOnly Cookie 防 XSS 窃取 | 前端持有 JWT |
| D7 | 写操作默认 L2，由能力绑定（含 verify+rollback）降级 | 默认安全；无回滚能力的自动执行不可接受 | 由包作者自报风险 |
| D8 | 数据范围挂在角色绑定上 | 符合企业 RBAC 心智；Token 继承并可收窄 | 前序文档的 capability_set 独立概念 |
| D9 | go-plugin 作为兜底扩展（本轮预留） | 开源项目的第三方无法重编译主程序；声明式覆盖不了的设备需要逃生舱 | 前序文档的编译期接口（不适合开源生态） |
| D10 | 多副本一致性靠 DB 租约 | 单二进制起步不引入 Redis/etcd；PostgreSQL 下天然可用 | 引入分布式锁组件 |
| D11 | 能力绑定执行拆两轮：R3 做只读能力（steps/skipIf/output），R5 做写能力专属（precheck/snapshot/verify/rollback） | 统一查询依赖只读能力执行，原 §17 把绑定执行整体放在 R5 会让 R3 无法交付查询（2026-10-05 实施中调整） | 维持原排期，R3 只做操作直调 |
| D12 | `resp` 只表示原始 HTTP 响应；verify/probe/用例断言改用 `result`（操作结果） | 同名变量在协议中有两种含义，外部包作者易写错；开源后改名即破坏性变更，故在 R2 复核时修正（原 §4.8/§4.9 示例的歧义由设计文档引入） | 保持 `resp` 重载并靠文档说明 |
| D13 | `capabilities.yaml` 新增 `definitions:`，包可声明 `x-<vendor>.*` 自定义能力的 kind/risk/input/output schema；vendor 前缀须与包 vendor 一致，写能力无 verify+rollback 强制 L2，跨包同 id 不同 schema 导入冲突 | R3 发现 §5「包可扩展能力」在 SFP v1 中无处声明 schema，自定义能力只能解析不能执行；在 R4 扩展性验证中补齐 | 仅允许内置字典能力 |
| D14 | `env:` 凭证引用限定前缀白名单，平台自身敏感变量永远拒绝，写入与执行双重校验 | 原 §13 未加限制：持 `device:write` 者可引用 `env:SF_MASTER_KEY` 并把设备地址指向自己，经「测试连接」窃取主密钥进而解密全部凭证（R3 复核发现，越权提权） | 不限制，靠角色授权约束 |
| D15 | SFP v1 加法式补充：CEL 函数 `hmacSHA1Hex/hmacSHA1Base64/md5Base64/sha256Base64/utcFormat/rsaOAEPEncryptBase64`；签名阶段 `request.host/headerNames`、headers 键小写；`session.before` 登录前置请求。转换缺口区分 `converter-gap` 与 `protocol-gap` | R4 复核发现 6 个「plugin-required」插件实际均可声明式表达（360×2 为转换器未实现，火绒/华为云/OneSIG 只差上述小能力），原归因低估协议表达力并误导演进方向 | 为这些设备引入 go-plugin |
| D16 | 能力 input schema 以 `x-sf-target: ip/cidr/ip-or-cidr/domain/host/opaque` 标注目标字段，写能力必须至少标注一个，护栏遍历标注字段（含数组）校验并匹配保护清单，opaque 目标强制 L2；新增目标网段宽度阈值（IPv4 宽于 /24 升级 L2、宽于 /16 拒绝；IPv6 /64、/48，可配置） | R5 复核发现护栏写死 `ip/domain/host` 字段名，D13 自定义写能力可绕过保护清单；且设计未限制目标网段宽度，自动化误操作可一次封锁海量地址 | 维持固定字段名；只拒绝 /0 |
| D17 | 登录默认每 IP 10/min + 每（IP、账户）5/min；账户连续失败 10 次锁定 15 分钟 | 组合桶拒绝的请求不进入密码校验或账户失败计数，单一来源被限速时合法用户可从其他来源登录；多来源攻击仍受账户锁定约束；保留通用错误与真实/虚拟 Argon2 成本（R6） | 维持 5 次账户锁定，单 IP 易定向锁号 |
| D18 | 所有本地密码写入共用策略：最少 12 个 Unicode 字符（`Security.PasswordMinLength` 可配 8–1024），最多 1024 个 UTF-8 字节；不得包含用户名（不区分大小写）；拒绝内置 zxcvbn 4.4.2 历史频率 Top 1000 密码；不强制字符类别混合 | 创建用户、首次/自助改密、CLI 与引导密码必须一致；`SF_PASSWORD_POLICY` 用 `details.rules` 返回缺失规则，不回显密码；认证后的策略元数据供前端预显与实时校验，服务端始终复验；随机密码也按当前策略生成（R7） | 只在 UI 校验；任意短密码；依赖远端泄漏数据库；任意提升密码最小长度而无法生成引导凭证 |
| D19 | 数据面**定义统一、执行分离**：API 模式与采集模式共用数据种类字典、`datasets.yaml`、FilterSpec、结果格式与页面组件；API 模式由联邦检索器执行（下推 + Go 本地过滤），采集模式由可插拔 SPL 查询引擎执行 | API 数据受拉取上限截断，聚合不可靠；经内存库执行 SQL 只是补偿厂商过滤差异，成本高（[`data-query.md`](data-query.md) §1） | API 模式也写入内存 SQLite 由查询引擎执行 |
| D20 | FilterSpec 与标准 QuerySpec `FilterNode` 同构；搜索栏语法为 SPL `search` 子集 | 保存的查询与使用习惯跨模式延续 | 自定义条件格式 |
| D21 | 采集入库 SPL 查询引擎推迟到采集模式阶段引入（需具备内置 SQLite 方言与兼容开源许可证） | 本期不引入未确定许可证的外部查询引擎依赖 | 本期即引入 |
| D22 | 数据种类字典（标准字段）+ 包内 `datasets.yaml`（下推与转换）两层；`collect` 段本期只校验 | 标准与实现分离；采集复用同一份转换定义 | 每个数据源自定义字段 |
| D23 | 控制台四大块（设备管理 / 数据查询 / 响应控制 / 系统）+ 概览，相关页面合并为页内标签，旧路径重定向 | 入口由 18 收为 12，按用户任务组织（[`package-catalog.md`](package-catalog.md) §1） | 仅分组不合并 |
| D24 | 厂商包按分类 / 厂商目录维护，catalog 元数据控制内置 / 可选，嵌入二进制、一键安装；转换器只写 `upstream/` | 规模化维护；内置 / 可选零代码切换（§2） | 平铺目录、手写清单 |
| D25 | 只读接口分流：数据集 / 只读能力 / `device.status.read` / `config` / `metric` / `event/audit` / hidden / raw | 非安全数据有明确归宿，敏感接口默认不暴露（§3） | 只映射安全数据 |
| D26 | 字段级事实来源与验证级别，无来源不映射 | 防止臆造字段，验证程度透明（§4） | 推断字段统一视为可用 |
| D27 | OctoBus 可读实现 / proto / mock_upstream 并可运行，只取事实不复制表达；取代 D4 的源码隔离 | 厂商接口为协议事实标准；覆盖与准确性显著提升（§4） | 仅公开 OpenAPI |
| D28 | OctoBus 移植以请求等价比对为验证标准 | 用可运行参照实现证明请求构造（§5） | 只靠离线用例 |
| D29 | SFP v1 加法式补充（R12a）：操作级 `auth: none`（显式跳过 connector 会话/头，默认继承）、`pagination.in: body`（默认 query）、离线用例 `cases.now` 固定时钟；表达式安全边界改为**确定性 CEL 成本上限 + 调用级 context**，移除逐记录 / 逐调用的墙钟预算 | 同一设备新旧 API 共存（旧会话 + 新签名接口、POST 分页）需最小声明能力；墙钟预算在负载下把低成本记录误判为映射失败并静默丢行（R9 引入，R12a 修复），安全性由成本上限保证，超时由设备 / 检索 context 表达为 `timeout` | 维持逐记录 100ms 墙钟预算 |
| D30 | 能力字典新增 `network.address_group.add_member` / `remove_member`（L1，可逆）、`identity.session.kickout`（L2，不可回滚）、`network.session.block`（L2）、`endpoint.scan`（L1）；SFP 加法式 `binding.irreversible`（双语说明，与 rollback 互斥）：不可回滚绑定强制 L2、禁止 TTL、计划与界面明示且不提供回滚入口；`asset.account_id` 可选字段用于按稳定 ID 定位账号（R12c） | 已接入厂商的处置能力需要标准化；不可逆操作必须在治理上与可逆操作区分，避免「自动回滚」的错误预期 | 不可逆操作伪装为可回滚；按名称定位账号 |
| D31 | SFP v1 加法式补充（R13b）：CEL `sha1Hex`、`rsaPKCS1v15EncryptBase64`（受输入大小与成本约束）、`auth.session.apply.sign`（先取会话再对每个实际请求签名）；执行器对空 204 / 205 / HEAD 响应不做 JSON 解析。验证级别增加 **`octobus-request`**（位于 `octobus-parity` 与 `octobus-impl` 之间）：全部已映射操作的请求（含签名重算与多步工作流）语义等价即达到，输出差异逐项记录；目录压缩预算改为按包计算（平均每包上限 × 包数 + 余量，并设单包上限），不以静默放宽阈值应对增长 | 参考实现常对输出做投影 / 重命名 / protobuf 包装，「请求构造对齐」才是接口兼容性的关键证据；固定总预算无法随厂商批次扩展 | 输出不等即视为未验证；固定总预算 |
| D32 | 数据种类分「事件类」（alert / event / metric）与「状态类」（asset / vulnerability / risk / baseline / config / intel）。事件类的 `event_time` 为发生时间，时间范围作用于它；状态类的 `event_time` 一律为**本次采集时刻**，厂商的发现 / 更新时间映射到 `first_seen` / `last_seen`（及必要的 `updated_time`），按字段筛选；校验器强制该规则，检索界面对状态类显示「当前状态」语义 | 真机发现：以厂商更新时间作为状态数据的事件时间，导致长期存在的风险 / 漏洞被时间窗过滤（R13c） | 状态类沿用厂商时间作为事件时间 |
| D33 | flocks **内置**设备插件（`.flocks/plugins/tools/device/`，12 个：微步 TDP 3.3.10 / OneSEC / TIP / OneSandbox / OneSIG、奇安信天眼 4.0.14 SP2 / NGSOC、深信服 EDR / XDR 2.2 / SIP v92 / AF 8.0.106、青藤 3.4.1.66）与 hub 插件一样纳入转换输入，固定同一提交，登记于 `third_party/flocks/`；插件 `*.handler.py` 中的响应解析逻辑可作为响应字段事实（`flocks` 级）；工具 YAML 的 `response_hints` 中**明确写出记录路径与字段名**的条目同样计为 `flocks` 级响应事实（只有枚举含义、没有记录路径或时间字段的说明，不足以支撑映射）；无字段事实的仍不映射；与 OctoBus 重叠的产品逐项比对并修正。**同产品跨版本互证**：新版本插件无响应解析时，若旧版本有响应字段事实（OctoBus 实现 / 已验证包），且两版本同一接口路径、同一组请求过滤参数，可沿用旧版本字段事实，`fieldSource` 标原来源并注明「跨版本沿用，未经本版本运行验证」；路径或参数不一致的不沿用（R14） | 内置插件是 flocks SOC 链路的上游数据源，此前遗漏导致 TDP、天眼 4.0、深信服 EDR、OneSEC、NGSOC 的告警 / 资产数据面缺失 | 只转换 hub 插件 |
| D34 | flocks 与 OctoBus 同等对待：仓库不含任何 flocks 文件或原文（移除 `third_party/flocks/`，事实只从本机固定检出读取）；flocks 来源的设备包全部标准化为我方单层标准包——去掉 `upstream/` 转换层与转换产物、flocks 许可声明，操作 ID / 中英文标题 / 包名 / 产品版本 / README 按我方规范重写，flocks 只保留在 `sourceRef` 与 `sources`；同一产品已有 OctoBus 来源包的合并为一个标准包（同一版本线一个包），合并有困难的经评审裁定；转换器保留为开发工具，输出单层标准包，测试改用自写夹具（取代 D24 中「转换器只写 upstream/」的分层约定） | 设备包统一为项目自有单层标准包，保持干净的开源边界 | 保留 upstream 转换层与 vendored 源码 |
| D35 | 配置归一化模型 v1：config 种类新增 `policy` / `nat` / `address_group` / `load_balancer` / `gslb` / `waf_site` 子类型及对应标准字段（规则顺序、动作、源 / 目的区域与地址、服务、命中数、NAT 类型与转换地址、组成员、虚拟服务地址、池、域名、后端地址）；能力字典新增 `network.nat.read`、`lb.virtual_server.read`、`lb.gslb.read`，`network.policy.read` 与 `waf.site.read` 加法式补充可选输出；存量策略 / 地址组 / WAF 站点数据集按字段事实重新映射（[`config-model.md`](config-model.md)） | 读取 WAF / F5 / 防火墙配置与 NAT 及暴露面分析需要统一模型；86 个 config 数据集此前只有原始属性 | 每个包自定义字段；等暴露面实现时再定模型 |
| D36 | CMDB 接入：asset 种类新增 `business`、`ip_address` 子类型与归属字段（ci_id、ci_class、owner、owner_group、department、business_name、business_id、environment、criticality、location、contacts、nat_ip）；新增只读标准能力 `asset.lookup`（按 IP / 主机名 / CI ID 查询归属），派单与暴露面只依赖该能力；新增目录分组「运维与流程（CMDB / ITSM）」与分类目录 `cmdb` / `itsm`（[`itsm-cmdb.md`](itsm-cmdb.md) 第一部分） | 资产归属是派单路由与暴露面责任人的共同输入，按能力抽象可以替换任意 CMDB；采集入库维持 D21，CMDB 数据先走 API 模式 | 每个 CMDB 一套专用接口；先等采集入库 |
| D37 | 工单：激活 incident 数据种类（incident / service_request / change / problem / task 子类型与标准字段，状态类时间语义）；新增 `ticket.create / comment / update / close / read`；能力字典新增 `effect: collaboration`（只允许平台内置字典声明）：不改变受管设备安全状态的外部协作写操作，不要求 `x-sf-target`，保护清单 / 目标合法性 / 网段宽度 / TTL 护栏不适用，reason 必填、速率、批量规模、幂等、审计照常，默认 L1，不可逆时仍可为 L1（豁免 D16 的 opaque 升级与 D30 的不可逆强制 L2）（[`itsm-cmdb.md`](itsm-cmdb.md) 第二部分） | 按现行 D16 / D30，建单与评论会被强制 L2 审批，与「工单创建 L1」的需求不符；把豁免限定在内置字典，防止自定义能力借此绕过设备护栏 | 工单沿用设备写能力规则（全部 L2）；允许包自行声明协作类 |
| D38 | 派单规则引擎：规则（FilterSpec 条件，可引用 `asset.lookup` 补齐的归属字段）→ 目标 ITSM、工单模板、优先级映射、处理组；防洪闸（去重键 + 时间窗合并为评论、时间窗上限、抑制窗口）；每次派单以变更执行 `ticket.create` / `ticket.comment`（审计、可撤销）；触发方式为手动、OAPI、变更事件（L2 待审批建变更单并单向追加状态评论）；不存储事件原始数据；定时检索触发待采集入库（D21）后再做（[`itsm-cmdb.md`](itsm-cmdb.md) 第二部分 §3.4–3.5） | 「派不派、派给谁」由确定性规则决定（原需求）；复用 FilterSpec、变更管道与审计，不另起执行通道 | 由模型决定派单；告警直连建单 |
| D39 | 能力定义导入一致性的窄化例外（R19b）：**同一包**的不同版本之间，只读能力的闭合对象输入只允许**新增可选标量字段**；风险、输出、已有字段、required、默认值、引用与根约束必须不变，写能力与跨包同 id 仍要求完全一致（D13）。全局发现合并兼容字段，实际执行使用设备所绑定版本的不可变 schema | 包的补丁版本为只读能力增加可选输入（如 aTrust 详情能力的 `directoryDomain`）时，旧版本仍已安装会导致新版本导入冲突，补丁无法发布 | 要求重命名能力；放宽为任意 schema 变化 |
| D40 | 写能力的实验室验证证据（R24a）：只能由实验室验证工具（`tools/labverify`，必须显式给出主机允许列表）产生，工具经真实二进制与变更管道执行 plan / apply / verify / rollback。证据不含具体值，绑定连接器、操作与能力绑定定义的摘要，定义一变即失效。目录据此把通过的写能力绑定登记为 `device`，并注明产品版本；不可逆能力以 verify 通过为准，并标注不可逆。`pkg test --live` 仍然只读，不提供放开写操作的开关 | 形成真机验证闭环到验证级别。生产 / 客户设备的只读边界（R13c）不变，写验证只在合成数据的实验室实例上进行 | 写能力级别只停留在厂商文档；给 `pkg test --live` 增加写开关 |

---

## 19. 风险

| 风险 | 影响 | 缓解 |
|---|---|---|
| 旗舰包接口细节未经真机验证 | 上线后封禁失败 | `sourceRef` 标注待验证；离线用例 + `tests/live` 真机用例分离；首批上线前真机跑 live |
| CEL 学习成本影响社区贡献 | 包作者门槛 | 包开发指南 + 大量示例 + `pkg test` 即时反馈 + 报错指向具体字段 |
| T2 静态抽取脆弱 | 转换覆盖率不足 | 只作为一次性迁移工具，结果经人工复核后成为原生 SFP 包，不长期依赖 |
| SQLite 单写者 | 高并发变更时阻塞 | 设 `MaxOpenConns=1`；生产多副本推荐 PostgreSQL |
| 范围大（6 轮） | 质量失控 | 每轮独立验收与多视角审查，未过验收不进下一轮 |

---

*文档版本：v3（追加包目录与接口归类 D23–D40） ｜ 基线：go-zero 1.10 / goctl 1.9.2*
