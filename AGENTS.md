# AGENTS.md — SecFabric

SecFabric 是一个独立部署、Apache-2.0 开源的**安全数据整理与受治理响应控制中心**：用自定义的 SFP（SecFabric Package）声明式包协议整合碎片化的防火墙/WAF/EDR/HIDS/NDR/CMDB/ITSM 设备，提供统一数据 Schema 规范与目录、受治理的响应控制（护栏 + 分级审批 + 回滚 + 防篡改审计）、RBAC 与标准 OAPI，让 AI Agent（Codex、DSH、Claude Code、ZCode 等）能够灵活接入并完成安全闭环。

**设计依据与配套文档（冲突时按下列优先级生效）**：
1. 架构决策依据：`docs/design/secfabric-design.md`（含 §18 决策记录 D1–D40，已拍板不重开讨论）> 各子领域设计文档（`docs/design/{data-query,package-catalog,config-model,itsm-cmdb}.md`）。
2. 工程开发规范：`docs/guides/development-standards.md`（功能、性能、安全、扩展性最佳实践与复杂度闸门）。
3. 状态快照与参考：`docs/architecture/overview-and-roadmap.md`（整体架构、文档地图与当前已完成/TODO/暂缓状态，仅作现状索引）；`docs/architecture/design-research-and-recommendations.md`（行业调研与演进提案，**不具约束力**，采纳其中任意演进提案前须经评审并登记新决策 D41+）。
- 若实现中发现设计缺陷，按最小必要修改实现，并在变更说明或 PR 描述中写明偏离原因，不要静默偏离。

---

## 1. 开发与验收流程

1. **只做本轮范围**，不提前实现后续阶段功能（预留接口可以）。
2. **TDD**：先写失败测试，再实现，再重构。黄金用例与代码同提交。
3. **完成定义（每次合并/发布前必须全部满足）**：
   - `gofmt -l .` 输出为空
   - `go vet ./...` 通过
   - `go test ./...` 全绿
   - 前端（存在时）：`npm run lint`、`npm test`、`npm run build` 全绿
   - `make oapi-check mock-audit-check check` 全绿
   - 严禁把本机路径、内网地址、企业邮箱或真实凭据写入代码、文档或提交历史
4. **未获维护者明确授权不执行 `git commit` / `git push` / `git tag`**；当维护者明确指示发版时，严格遵守 §8 版本发布与 CI/CD 规则。

## 2. 工程纪律

- **API 先写 DSL**：所有 JSON REST 接口先写 `internal/app/restful/api/*.api`（go-zero DSL），用 `make api` 生成 handler/logic/types/routes，**禁止手写本应生成的代码**。goctl 模板在 `deploy/goctl/1.9.2/`。非 JSON 接口（文件上传、静态资源）放 `internal/app/restful/internal/handler/customroutes.go`。
- **表结构只经 migration**：`deploy/migrations/{sqlite,postgres}/NNNN_name.{up,down}.sql`，双方言、可逆，go:embed，服务启动自动 up。
- **model 只经 gorm/gen**：`make model` 先把迁移应用到临时 SQLite，再反向生成 `internal/dal/{model,query}`；**不手改 `*.gen.go`**。
- 平台元数据表统一前缀 `sf_`。
- **两层访问不混淆**：gorm 只管平台元数据库；对设备的调用只走 `internal/executor`。
- 缩进 ≤ 3 层、函数单一职责、可读命名；禁止复制粘贴重复代码；关键路径显式错误处理。
- 错误对外统一为 `{"code":"SF_xxx","message":"...","details":{},"requestId":"..."}`。

## 3. 安全与许可证红线

- **任何依赖都不得是 GPL/AGPL/LGPL/SSPL/BUSL**。优先 Apache-2.0 / MIT / BSD / MPL-2.0。新增依赖时在报告中列出其许可证。
- **OctoBus（chaitin/OctoBus，GPL-3.0）复用边界（D27，2026-10-07 起，取代原「不得读取源码」规定）**：允许阅读其实现、proto、测试与 mock_upstream，允许在本机运行（检出位置见 `AGENTS.local.md`）以观察实际请求，**只提取事实**（路径、方法、参数、认证、分页、响应字段与结构、错误码）；**不得把其代码、proto 原文、注释、文档文字复制进本仓库**，仓库内不得包含任何 OctoBus 文件；我方实现与 mock 一律自行编写；`sourceRef` 标注 `octobus@<commit>:services/<name>#<Method>`。
- **flocks（AgentFlocks/flocks，Apache-2.0）与 OctoBus 同等对待（D34，2026-10-08 起，取代原「插件 vendored 到 `third_party/flocks/`」）**：只从本机固定检出（位置与提交见 `AGENTS.local.md`）读取事实；**仓库内不得包含任何 flocks 文件或原文**（插件源码、YAML 描述文字、handler 代码、许可声明副本）；设备包一律是我方标准包（单层、我方命名与中英文标题、我方 README），flocks 只出现在 `sourceRef`（`flocks@<commit>:<插件路径>#<工具>.<动作>`）与 `sources` 来源标注中；转换器是开发工具，其测试使用自写夹具，真实插件回归仅在配置了本机检出时运行。
- 禁止硬编码任何密钥、密码、Token；测试凭证用明显的假值。
- `secret.*` 值不得出现在日志、审计、错误信息、API 响应中。

## 4. 工具链

| 工具 | 要求 |
|---|---|
| go | **Go 1.24.x**。go.mod 固定 `go 1.24.0`，不写 toolchain 指令；**所有 go 命令必须带 `GOTOOLCHAIN=local`**，禁止切换到模块缓存里的其他工具链。新增依赖必须选兼容 Go 1.24 的版本；若某依赖要求更高版本，换版本或换库，不得抬高 go 指令 |
| goctl | 1.9.2（`go install github.com/zeromicro/go-zero/tools/goctl@v1.9.2`） |
| node / npm | Node 22.x 与配套 npm |

Makefile 中引用工具时允许通过变量覆盖（`GO ?= go`、`GOCTL ?= goctl`、`NPM ?= npm`），并在 Makefile 顶部 `export GOTOOLCHAIN=local`：

```bash
export GOTOOLCHAIN=local
make check GO=go GOCTL=goctl NPM=npm
```

**本机环境**：若仓库根目录存在 `AGENTS.local.md`（不入库），先阅读它；其中的工具绝对路径、代理等本机配置优先于上面的默认命令。入库文件中**不得**写入任何开发机绝对路径、内网主机名或个人信息（仓库测试会扫描）。

## 4.1 本机全权限运行守则

codex 可能以无沙箱模式在本机运行（为了跑 PostgreSQL 实库测试与 Playwright 浏览器）。此时必须遵守：

- **写操作只限**：本仓库目录、`/tmp`（或 `$TMPDIR`）下以 `secfabric-` 开头的临时目录、Go/npm/Playwright 缓存目录。不得修改其他项目、`~/.codex`、`~/.claude`、shell 配置、系统配置。
- **不得**：`git commit/push/reset --hard/clean`、`rm -rf` 仓库外路径、`sudo`、全局安装（`npm -g`、`brew install`）、修改全局 git/npm/go 配置（`go env -w` 等）。需要的环境变量一律在命令前临时设置。
- **PostgreSQL 实库测试**：用本机 `/opt/homebrew/bin/initdb` 在 `/tmp/secfabric-pg-*` 初始化临时实例，`pg_ctl` 在随机空闲端口启动（只监听 127.0.0.1），测试完 `pg_ctl stop` 并删除该临时目录。不得连接或改动任何已有的数据库实例。
- **启动的后台进程**（PG、测试用后端、Vite）在本轮结束前必须全部停止。
- 网络只用于拉取依赖（goproxy / npm registry）；不得向其他外部服务发送任何项目数据。

## 5. 技术选型（已拍板，不更换）

- 后端：go-zero（REST）、gorm + gorm/gen、golang-migrate、`github.com/glebarez/sqlite`（纯 Go SQLite）、`gorm.io/driver/postgres`、`github.com/google/cel-go`、`github.com/spf13/cobra`、`golang.org/x/crypto/argon2`、`golang.org/x/sync/singleflight`、`golang.org/x/time/rate`、`github.com/santhosh-tekuri/jsonschema/v6`、`sigs.k8s.io/yaml`、`github.com/getkin/kin-openapi`、`github.com/stretchr/testify`
- 前端（`web/`）：Vite + React 19 + TypeScript + Tailwind CSS v4 + shadcn/ui + TanStack Query + TanStack Table + React Router + react-hook-form + zod + react-i18next + lucide-react；测试 vitest + Testing Library + Playwright
- 前端构建产物 go:embed 进二进制（`internal/webui`），SPA 路由回退到 index.html

## 6. 常用命令

```bash
make api               # .api → go-zero 代码
make model             # migrations → 临时 SQLite → gorm/gen
make oapi / oapi-check # .api → 内嵌 OpenAPI 3.1 文档 / 漂移检查
make catalog           # 重新生成字典文档、packages/catalog.zip、catalog.json 与 docs/catalog/*
make mock-audit-check  # 全目录包与 mock 覆盖审计
make web               # 前端构建并拷贝到 internal/webui/dist
make build             # 单二进制 bin/secfabric（CGO_ENABLED=0，含 -trimpath 与 -s -w）
make test              # go test ./...
make check             # lint + test + web-check + license-check + release-test + acceptance-test
./bin/secfabric serve --config internal/app/restful/etc/secfabric.yaml
```

## 7. 质量要求

- 这是开源、对标行业标杆的项目：代码可读性、错误信息、文档、UI 细节都按「第一次见到它的外部贡献者」的标准来写。
- UI：shadcn 组件为基础，统一页面头部、空状态带下一步指引、加载与错误态完整、暗色模式、中英文 i18n（文案不硬编码在组件里）。
- 不为假想需求设计；只为设计文档 §14 列出的扩展点预留接口。

## 8. 版本发布与 GitHub CI/CD / Pages 规则（后续版本统一遵守）

1. **语义化版本（SemVer）**：采用 `vMAJOR.MINOR.PATCH`（初始公开发布为 `v0.1.0`），预发布使用 `vX.Y.Z-rc.N`。
2. **发布前门禁**：
   - 更新 `CHANGELOG.md`，为目标版本编写 `## vX.Y.Z` 变更说明（含 Highlights / Security / Known Limits）；若新增包或修改接口，确保 `make catalog`、`make oapi`、`make web` 已同步且无漂移。
   - 执行敏感信息扫描（零企业邮箱、零本机绝对路径、零内网 IP/主机名、零内部代号、零真实密钥/Token）；开源仓库提交作者统一使用 GitHub noreply 邮箱（仅在仓库级 `.git/config` 配置，不修改全局 git 配置）。
   - 本地跑通 `make oapi-check mock-audit-check check` 与 `make release VERSION=X.Y.Z && make release-smoke VERSION=X.Y.Z`。
3. **Tag 驱动自动发布（GitHub Releases）**：
   - 推送主分支 `main` 并打带注释 Tag：`git tag -a vX.Y.Z -m "Release vX.Y.Z" && git push origin main vX.Y.Z`。
   - `.github/workflows/release.yml` 在监听到 `v*` Tag 后自动运行全量校验、构建 `darwin/linux × amd64/arm64` 四平台归档与 `checksums.txt`、执行发布包冒烟测试、从 `CHANGELOG.md` 提取对应版本说明并自动创建 GitHub Release（`https://github.com/JimWen/SecFabric/releases`）。**禁止手工上传未经过 CI 校验的本地二进制产物。**
4. **文档站自动部署（GitHub Pages）**：
   - 使用仓库根目录 `mkdocs.yml` + `docs/` 维护对外文档，由 `.github/workflows/pages.yml` 在 `main` 分支变更 `docs/**`、`mkdocs.yml`、`README*` 或 `CHANGELOG.md` 时自动构建并发布到 `https://jimwen.github.io/SecFabric/`。
   - 新增面向用户的文档页面时，须同步将其加入 `mkdocs.yml` 导航树，并确认不影响 `tools/release/test_release.py` 对发布归档文档白名单的约束。
