---
name: sfp-package-authoring
description: >-
  Guide and automate onboarding new third-party security or IT/CMDB/ITSM systems into SecFabric
  as declarative SFP v1 packages under packages/<category>/<package>/. Use when the user provides
  a vendor API document (.doc/.docx/.pdf/.md/OpenAPI), sample responses, or asks to create,
  enhance, validate, test, or pack a SecFabric device package (.sfpkg).
---

# SecFabric 外部系统接入与 SFP 包生成指南

将第三方安全设备或运维系统（防火墙、WAF、EDR/HIDS、NDR、漏扫、情报、SIEM、CMDB、ITSM 等）的接口文档与报文样本，转化为符合 SecFabric SFP v1 规范的可校验、可离线测试、可热导入设备包（`packages/<category>/<name>/` 与 `.sfpkg`）。

> 详细字段字典、CEL 表达式避坑及 `interfaces.yaml` 规则见 [SFP 映射与避坑速查](./references/sfp-mapping-cheatsheet.md)。

---

## 工作流总览（7 步闭环）

### 1. 先核对存量包与厂商登记（避免重复造轮子）
1. 在 `packages/` 下按分类检查是否已有同厂商或相近版本包（如 `packages/vuln/`、`packages/waf/`），同时查看 `packages/deferred.yaml` 确认是否有已知协议阻塞。
2. 若已有相近版本包，优先对比现有包的 `connector.yaml`、`operations/*.yaml`、`datasets.yaml`、`capabilities.yaml`、`interfaces.yaml`，识别可复用部分与缺口（例如缺少标准数据集、误屏蔽普通 Form 接口、认证方式可从 URL Query 升级为 Basic/Bearer Header）。
3. 核对 `packages/vendors.yaml` 确认规范的 `vendor.id` 及中英文标题（入库目录包必须与之一致）。

### 2. 提取厂商文档与真实响应样本（切勿遗漏嵌入式附录）
- **若提供 OpenAPI / Swagger 文档**：优先在 Linux/macOS/WSL 运行内置转换器生成基础操作骨架：
  ```bash
  GOTOOLCHAIN=local go run . convert openapi <spec-file-or-url> \
    --name <vendor>-<product> --vendor <vendor> --product <product> -o <out-dir>
  ```
- **若提供 Word（`.doc`/`.docx`）、PDF 或 Markdown 文档**：运行配套提取脚本 [extract_doc.py](./scripts/extract_doc.py) 提取正文、表格及**嵌入式 OLE 附件**（国内安全厂商文档常将 JSON/XML 响应样例以 OLE 对象嵌在附录中，常规转文本会漏掉）：
  ```bash
  python .agents/skills/sfp-package-authoring/scripts/extract_doc.py <doc-path> -o <out-dir>
  ```
- **原则（无事实不臆造）**：只依据文档或真机观测到的真实路径、参数与响应字段建立映射；没有响应字段依据的只读接口保留为 `raw` 原始操作，不凭空编造字段。

### 3. 协议边界与能力定性
逐接口确认以下分类，形成接入范围清单：
1. **支持直接接入**：标准 HTTP/HTTPS，请求体编码为 `json`、`form`（`application/x-www-form-urlencoded`）、`xml` 或 `text`；认证落在 `none`、`basic`、`bearer`、`apikey`、`session`（含多步 `before` 预检与 `reloginWhen`）、`sign`（含内置 HMAC/AES-CBC/RSA-OAEP 函数）范围内。
2. **注意区分普通表单与 Multipart**：纯字符串表单参数用 `encoding: form` 正常接入；**真正需要 `multipart/form-data` 文件上传或二进制文件流下载的接口当前 SFP v1 不支持**，不声明为可调用操作（或在 `README.md` 限制节显式说明）。
3. **安全隐藏项**：返回明文密码字典、API 密钥或 Agent 授权密钥的接口，必须在 `interfaces.yaml` 中标为 `class: hidden`（或不声明），严禁对外暴露。

### 4. 生成标准 SFP 包目录结构
标准目录位于 `packages/<category>/<vendor>-<product>[-<version>]/`（外部测试可先放临时目录）：

```text
<package-name>/
├── package.yaml          # 必填：包名(小写短横线)、SemVer、engine；目录包加 catalog 节
├── connector.yaml        # 必填：HTTP 配置、限流、认证、公共 templates、credentials Schema
├── operations/*.yaml     # 必填：厂商原子操作与只读 compose 组合展平操作
├── capabilities.yaml     # 按需：绑定至 internal/capability/dict/*.yaml 标准能力
├── datasets.yaml         # 按需：映射至 internal/datakind/dict/*.yaml 标准数据种类
├── interfaces.yaml       # 目录包必填：对全部 readonly 操作 100% 归类
├── tests/
│   ├── probe.yaml        # 必填：连通性探针（驱动控制台「测试连接」）
│   └── cases/*.yaml      # 必填：离线黄金用例（每个 dataset 和 mutation 至少 1 条）
└── README.md             # 必填：支持范围、配置说明与已知限制
```

编写各文件时的关键要求：
- **`connector.yaml`**：
  - `credentials` JSON Schema 直接驱动前端「新建设备」表单；所有密码/密钥/Token 必须标 `"x-sf-secret": true`（仅允许 `type: "string"`）。
  - 按厂商文档要求设置合理的 `http.rateLimit` 与 `timeout`；把公共响应信封（如 `resp.status == 200 && resp.body.code == 0`）抽到 `templates` 供操作复用。
  - 优先使用 Header 认证（如 `basic`/`bearer`/`apikey` in header），避免把密码暴露在 URL Query 中。
- **`operations/*.yaml`**：
  - 列表接口声明标准分页（`page`/`offset`/`cursor`），由执行器自动翻页。
  - 当厂商数据分散在多接口（如“先查最新已完成任务 ID，再拉该任务结果”或“将两层嵌套 JSON 拍平为单条记录”）时，使用 **`operation.compose`**（最多 16 个只读步骤 + CEL `.flatten()` 拍平），注意单子集上限 5,000 行。
- **`datasets.yaml`**：
  - 核对目标种类的权威字典文件 `internal/datakind/dict/<kind>.yaml` 与 `common.yaml`，确保字段名、类型和允许的 `pushdown` 运算符精确匹配。
  - **严格遵守时间语义（D32）**：事件类（`alert`/`event`/`metric`）下推时间窗口并映射真实发生时间到 `event_time`；状态类（`asset`/`vulnerability`/`risk`/`baseline`/`config`/`intel`/`incident`）必须设 `event_time: "now"` 且**禁止**写 `time.pushdown`，厂商发现/更新时间映射到 `first_seen`/`last_seen`/`updated_time`。
  - 厂商独有高价值字段在顶层 `extensions` 声明 `x-<vendor>.*`；严禁把弱口令明文密码等敏感字段映射到输出列。
- **`capabilities.yaml`**：
  - 核对 `internal/capability/dict/<id>.yaml` 的 Input/Output Schema。
  - 写能力必须完整编排 `precheck`、`snapshot`、`steps`（配合 `skipIf` 保幂等）、`verify`、`rollback`；自定义写能力目标参数必须标注 `x-sf-target`。
- **`tests/cases/*.yaml`**：
  - 凭证统一使用明显假值（如 `demo-user` / `fake-password`），URL 填 `http://mock`。
  - 数据集用例必须提供 `expect.rows`（**全字段严格 JSON 匹配**）；状态类数据集用例必须指定 `"now": "2026-01-01T00:00:00Z"` 固定时钟。

### 5. 静态校验、离线测试与 `.sfpkg` 打包
- **Linux / macOS / WSL 环境（原生 CLI）**：
  ```bash
  GOTOOLCHAIN=local go run . pkg validate <pkg-dir>
  GOTOOLCHAIN=local go run . pkg test <pkg-dir>
  GOTOOLCHAIN=local go run . pkg pack <pkg-dir> -o <pkg-name>-<version>.sfpkg
  ```
- **Windows 本机环境（规避 `internal/pkgspec/files.go` Unix `syscall.Stat_t` 编译限制）**：
  1. 运行跨平台打包与预检脚本 [pack_sfpkg.py](./scripts/pack_sfpkg.py) 生成标准 `.sfpkg` 并执行结构、语法与脱敏自检：
     ```bash
     python .agents/skills/sfp-package-authoring/scripts/pack_sfpkg.py <pkg-dir> -o <pkg-name>-<version>.sfpkg
     ```
  2. 将生成的 `.sfpkg` 上传至运行中的 SecFabric 控制台（`/packages?tab=import`），由服务端执行权威的 `pkgspec.Load` 全量校验与 `pkgtest.Run` 全部离线 Mock 用例测试，直至 `0 错误 · 0 警告` 且全部用例通过。

### 6. 控制台设备接入与功能验证
1. 在 `/devices/new` 选择新导入的 `<name> @ <version>`，确认动态连接配置表单渲染正确。
2. 有真实测试设备时，填写设备地址与凭据并点击「测试连接」（或在 CLI 运行受限只读真机测试 `secfabric pkg test <pkg-dir> --live --env-file <0600-env>`）。
3. 分别在 `/data-search`（验证 `datasets.yaml` 下推与归一化列）与 `/query`（验证只读标准能力）完成端到端核验。

### 7. 仓库目录归档与安全门禁（入库必查）
将包归档至 `packages/<category>/<name>/` 时，必须确认：
1. **零敏感信息**：扫描全包文件，确保无客户名称、企业邮箱、本机绝对路径、内网真实 IP/域名或真实密钥。
2. **元数据完整**：`package.yaml` 的 `catalog.vendor` 与 `packages/vendors.yaml` 精确一致；`interfaces.yaml` 完成全部 `readonly` 操作归类。
3. **版本不可变**：若包内容发生任何变更并需重新导入或重新生成 catalog，必须递增 `metadata.version`。
4. **目录与 Mock 同步**（Linux / macOS / WSL）：若要编入二进制内嵌目录并通过全量门禁，需在 `internal/mock/vendors/<category>/<name>/` 注册对应 Mock 并在 `package.yaml` 填入 `catalog.mock`，然后执行 `make catalog mock-audit-check`。
