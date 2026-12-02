# SecFabric

<p align="center">
  <strong>面向 AI Agent 与安全运营的统一安全数据整理与受治理响应控制中心</strong>
</p>

<p align="center">
  <a href="README.en.md">English</a> ·
  <a href="https://jimwen.github.io/SecFabric/">在线文档 (GitHub Pages)</a> ·
  <a href="https://github.com/JimWen/SecFabric/releases">版本发布 (Releases)</a> ·
  <a href="docs/guides/quickstart.zh-CN.md">快速开始</a> ·
  <a href="docs/guides/oapi.md">OAPI / AI Agent 接入</a> ·
  <a href="docs/guides/package-authoring.md">编写设备包</a>
</p>

<p align="center">
  <a href="https://github.com/JimWen/SecFabric/actions/workflows/ci.yml"><img src="https://github.com/JimWen/SecFabric/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/JimWen/SecFabric/releases"><img src="https://img.shields.io/github/v/release/JimWen/SecFabric?include_prereleases" alt="Release"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-Apache--2.0-blue.svg" alt="License: Apache-2.0"></a>
  <img src="https://img.shields.io/badge/Go-1.24-00ADD8.svg" alt="Go 1.24">
</p>

国内企业安全设备高度分散——防火墙、WAF、EDR、HIDS、NDR、SIEM、漏扫、CMDB、工单系统厂商众多，接口协议、认证方式与字段命名千差万别。**AI 安全落地的第一关，不是堆砌复杂的 Agent 框架，而是先把碎片化的安全设备整合为 AI 能够理解、并且可以安全调用的统一中间层。**

**SecFabric** 定位于**「安全数据整理中心 + 受治理的响应控制中心」**：
- **统一安全数据整理**：通过声明式 **SFP（SecFabric Package）** 与 10 类标准数据 Schema，把异构安全设备的告警、事件、资产、漏洞、风险、配置、情报与工单收敛到同一套规范和目录中。
- **受治理响应控制**：将封禁、隔离、会话踢除、地址组变更、工单派单等处置动作抽象为统一标准能力，内建护栏校验、L0/L1/L2 风险分级、职责分离审批、执行回读验证、TTL 自动回滚与防篡改审计链。
- **AI Agent 灵活接入**：只要具备**统一的数据查询 + 受治理的响应能力**，主流 AI Agent（如 **Codex、DSH、Claude Code、ZCode** 以及各类自建 Agent / SOAR 编排）即可通过标准 `/oapi/v1` 与动态 OpenAPI 3.1 灵活接入，直接完成研判调查、资产归属查询、工单协同与安全处置闭环。

单 Go 二进制即内嵌 React 双语控制台、SQLite（生产支持 PostgreSQL）与 156 个标准设备包目录，零外部依赖起步，采用 **Apache-2.0** 协议开源。

![SecFabric 控制台概览](docs/images/overview-zh-light.png)

## 快速体验

从项目的 [GitHub Releases](https://github.com/JimWen/SecFabric/releases) 下载对应系统与架构的发布包 `secfabric_<version>_<os>_<arch>.tar.gz` 与 `checksums.txt`，校验 SHA-256 后解压并在解压目录中运行：

```sh
./secfabric demo
```

浏览器打开 <http://127.0.0.1:8080>，使用账号 `admin` 与首次启动时终端打印的一次性随机密码登录并修改密码。

演示模式会自动启动 5 类模拟安全数据源（HIDS、EDR、漏扫、NDR、威胁情报）、3 台模拟防火墙（其中 `demo-fw-3` 模拟设备不可达，用于演示显式部分失败）以及演示 CMDB / ITSM：

1. **统一安全数据检索**：打开 **数据查询 → 数据检索**（`/data-search`），选择 **日志事件 / 进程启动**、**最近 1 小时**，输入 `host_ip=10.20.0.10 pname=curl`。HIDS 自动下推过滤条件，EDR 自动本地补充过滤；展开任意记录并点击 **调查**，即可串联同一主机的告警、网络外联、威胁情报、资产与漏洞，详见 [攻击调查演练指南](docs/guides/data-search.md)。
2. **跨设备能力查询**：打开 **能力查询**，运行 `blocklist.read`，观察两台设备成功返回、一台故障明确展示的结果视图。
3. **受治理响应与回滚**：打开 **发起响应**，选择 `network.block_ip` 与 `demo-fw-1`，填写目标 `192.0.2.150`、操作原因与 `1h` TTL；预览 L1 执行计划并下发，再在变更详情页点击 **回滚** 并再次查询确认规则已清除。

如需体验覆盖多厂商设备的联动编排，可启动内置厂商模拟集群（143 个厂商 Mock，含 `site=vendor-demo` 联动组：雷池 WAF、深信服 AF/aTrust、奇安信 SecGate3600、火绒 EDR、微步 OneSIG、华为云 WAF 等）：

```sh
./secfabric demo --vendors --config secfabric.yaml
```

> 默认仅监听本机回环地址 `127.0.0.1`。对外提供服务须显式配置 `Host`，生产环境请配合反向代理、TLS 及 `Security.CookieSecure: true`（详见 [部署指南](docs/guides/deployment.md)）。

## 核心定位与架构

```mermaid
flowchart LR
  Agents["AI Agents<br/>(Codex / DSH / Claude Code / ZCode)"] -->|"Token OAPI / OpenAPI 3.1"| Core
  Human["Web 双语控制台"] --> Core
  SOAR["SOAR / 外部自动化"] -->|"Token OAPI"| Core

  subgraph Core["SecFabric 核心平台（单二进制）"]
    Data["统一安全数据整理<br/>10 类标准 Schema · 联邦检索 · CMDB 归属"]
    Resp["受治理响应控制中心<br/>29 项标准能力 · 护栏 · L1/L2 审批 · 验证回滚 · 派单引擎"]
    Audit["RBAC 作用域 · 防篡改审计链 · SQLite / PostgreSQL"]
  end

  Core --> Exec["SFP 声明式执行内核<br/>6 种认证 · 有界 CEL · 出站锁定 · 脱敏"]
  Pkg["156 个标准 SFP 设备包<br/>65 厂商 · 19 分类"] --> Exec
  Exec --> Devices["防火墙 / WAF / EDR / HIDS / NDR<br/>SIEM / 漏扫 / 情报 / CMDB / ITSM"]
```

### 1. 安全数据整理（统一 Schema 规范与目录）

- **10 类活跃标准数据种类**：`alert`（告警）、`event`（日志事件）、`asset`（资产与 CMDB 归属）、`vulnerability`（漏洞）、`risk`（风险）、`baseline`（基线）、`config`（安全策略/NAT/地址组/负载均衡/WAF 站点配置）、`intel`（威胁情报）、`incident`（工单）、`metric`（指标）；严格区分事件类与状态类时间语义。
- **定义统一、执行分离**：通过 `datasets.yaml` 声明厂商过滤下推与 CEL 归一化映射，联邦实时检索支持类 SPL 搜索栏、字段分布、时间直方图、分组统计、CSV/JSON 导出与行级调查跳转。

![SecFabric 统一安全数据检索](docs/images/data-search-zh-light.png)

### 2. 受治理响应控制中心（统一能力 + 编排 + 审批 + 工单）

- **分级安全治理**：只读操作为 **L0**；写操作默认 **L2**（需职责分离人工审批），具备执行回读验证与自动补偿能力的绑定经护栏通过后可降为 **L1**。
- **纵深安全护栏**：内置保护清单（IP/CIDR/双向域名匹配）、网段宽度阈值拦截、批量规模升级、速率限制（手工响应与自动派单独立额度）、幂等键去重、数据库设备租约锁、TTL 自动回滚与漂移告警。
- **规则化派单与审批联动**：支持基于标准字段与 CMDB `asset.lookup` 归属补齐的确定性派单规则（带去重合并、限流与抑制防洪闸），支持 L2 审批单向联动 ServiceNow / Jira / 禅道 / GLPI / iTop / 蓝鲸 ITSM 建单与状态追加。

## AI Agent 接入（Codex / DSH / Claude Code / ZCode）

SecFabric 的 `/oapi/v1` 开放接口专为自动化系统与 AI Agent 设计：

- **Token 最小权限隔离**：API Token 仅在服务端以哈希存储，继承创建者权限并可进一步收窄功能权限与设备标签范围（例如只允许某 AI Agent 查询 `env=prod` 数据、只允许对 `zone=edge` 发起受护栏约束的封禁请求）。
- **动态自描述契约**：公开端点 `GET /oapi/v1/openapi.json` 实时输出当前实例已安装设备包的全部能力输入/输出 JSON Schema 与数据种类定义，AI Agent 无需硬编码厂商接口即可理解并调用。
- **人机协同安全兜底**：AI Agent 可以自主完成跨设备检索、关联取证与工单派发；涉及高危或批量封禁/隔离时，SecFabric 自动触发护栏阻断或转入 L2 审批队列，由安全工程师一键复核确认，失败时自动补偿回滚。

```sh
# 1. 让 AI Agent 发现当前实例的全部数据种类、能力契约与设备范围
curl -s http://127.0.0.1:8080/oapi/v1/openapi.json | head -n 30
curl -s -H "Authorization: Bearer $SF_TOKEN" http://127.0.0.1:8080/oapi/v1/data/kinds

# 2. 联邦检索统一 Schema 下的安全数据（无需关心底层是哪家 HIDS/EDR/WAF）
curl -s -X POST http://127.0.0.1:8080/oapi/v1/data/search \
  -H "Authorization: Bearer $SF_TOKEN" -H "Content-Type: application/json" \
  -d '{"kind":"alert","time":{"earliest":"-1h","latest":"now"},"q":"severity=high"}'

# 3. 发起受护栏与审批保护的标准响应能力（dryRun 预览计划，正式下发移除 dryRun 并携带幂等键）
curl -s -X POST http://127.0.0.1:8080/oapi/v1/changes \
  -H "Authorization: Bearer $SF_TOKEN" -H "Content-Type: application/json" \
  -H "Idempotency-Key: ai-block-192-0-2-150-v1" \
  -d '{"capability":"network.block_ip","selector":{"labels":{"site":"demo-1"}},"input":{"ip":"192.0.2.150"},"ttl":"1h","reason":"AI triage: C2 outbound confirmed","dryRun":true}'
```

> 详见 [OAPI 与 AI Agent 集成指南](docs/guides/oapi.md) 与 [错误码说明](docs/api/error-codes.md)。原生 MCP（Model Context Protocol）出口已列入后续演进路线图。

## 设备包目录与真机验证现状

全部 **156 个标准 SFP v1 设备包**（150 个可选厂商/开源/云/情报/CMDB/ITSM 包 + 6 个内置演示包，覆盖 **65 家厂商、19 个分类**，含 4,628 个操作、294 个数据集、306 项能力绑定）均已嵌入二进制并随发布归档提供。在控制台 **设备管理 → 能力包 → 包目录**（`catalog`）中可按分组、分类、厂商与验证级别筛选并一键安装。

![SecFabric 156 个标准设备包目录](docs/images/catalog-zh-light.png)

详细覆盖清单（由工具自动生成，与代码保持同步）：
- [设备包完整清单](docs/catalog/packages.md) · [厂商覆盖清单](docs/catalog/vendors.md)
- [数据集清单](docs/catalog/datasets.md) · [能力绑定清单](docs/catalog/capabilities.md)
- [真机 / 实验室验证记录](docs/catalog/lab-verification.md) · [Mock 覆盖清单](docs/catalog/mocks.md)

也可以通过 CLI 自行打包并导入自定义或修改后的设备包：

```sh
./secfabric pkg pack /path/to/packages/firewall/qihoo360-firewall-v5-5 -o qihoo360-firewall-v5-5.sfpkg
./secfabric pkg import qihoo360-firewall-v5-5.sfpkg --config secfabric.yaml
```

> [!IMPORTANT]
> **关于真机验证现状的坦诚说明（欢迎实测与反馈！）**
>
> 当前目录中**相当一部分安全数据源与设备包来自上游开源项目的协议事实转换**，虽然全部 156 个包均已通过声明式 Schema 校验、离线用例、Mock 审计与请求形态/等价比对，但**目前缺少广泛的真实设备接入验证**（156 包中目前仅 8 个包完成了实验室或真机环境验证，详见 [真机验证记录](docs/catalog/lab-verification.md) 与 [转换覆盖率](docs/conversion-coverage.md)）。
>
> 在生产环境启用响应写能力前，请务必先使用 `./secfabric pkg test --live` 核对目标设备固件版本与接口行为。**非常欢迎大家在真实环境中试用、反馈接口差异、补充脱敏响应样本或直接提交 PR 完善设备包！**

## 致谢

衷心感谢以下优秀开源项目为国内安全设备标准化接入所做的开创性工作：

- **微步在线（ThreatBook）— [AgentFlocks/flocks](https://github.com/AgentFlocks/flocks)**：SecFabric 中部分安全设备数据源与工具动作的协议事实原始参考了 `flocks` 的设备插件定义。
- **长亭科技（Chaitin）— [chaitin/OctoBus](https://github.com/chaitin/OctoBus)**：SecFabric 中大量国产防火墙、WAF、EDR、NDR、SIEM 等设备包的接口路径、认证与请求参数事实原始参考了 `OctoBus` 生态。

> **许可证与 Clean-Room 边界说明**：SecFabric 仓库内**不包含**任何 `flocks` 或 `OctoBus` 的源码、proto 原文或文档文件；所有设备包均为我方按 SFP v1 规范独立编写的单层标准包，仅在包元数据中通过 `sourceRef` / `sources` 保留客观的协议事实来源标注。SecFabric 自身采用 **Apache-2.0** 协议发布，第三方依赖许可证明细见 [NOTICE](NOTICE) 与 [docs/licenses/](docs/licenses/)。

## 从源码构建与部署

### 本地构建

需要 Go **1.24.x**、Node.js **22.x**、npm 与 Make：

```sh
export GOTOOLCHAIN=local
npm --prefix web ci
make build
./bin/secfabric demo --config internal/app/restful/etc/secfabric.yaml
```

### Docker 部署

```sh
docker build -f deploy/docker/Dockerfile -t secfabric:local .
sed -e 's/^Host: .*/Host: 0.0.0.0/' -e 's|^DataDir: .*|DataDir: /data|' \
  internal/app/restful/etc/secfabric.yaml > secfabric-docker.yaml
docker run --rm --name secfabric-demo -p 127.0.0.1:8080:8080 \
  -v secfabric-demo:/data \
  -v "$PWD/secfabric-docker.yaml:/etc/secfabric/secfabric.yaml:ro" secfabric:local \
  demo --config /etc/secfabric/secfabric.yaml
```

容器基于非 root `distroless/static-debian12` 镜像，内置 `/secfabric healthcheck` 无 shell 健康检查。

### 常用开发命令

```sh
make api                        # goctl 1.9.2: .api DSL → go-zero REST 骨架
make model                      # 可逆迁移 → gorm/gen 模型
make oapi / make oapi-check     # 生成 / 校验内嵌 OpenAPI 3.1 契约
make catalog                    # 重新生成字典文档、catalog.zip 与 docs/catalog/*
make mock-audit-check           # 156 包全量 Mock 覆盖审计
make check                      # 全量 lint + Go/前端测试 + 许可证 + 发布单测 + 验收单测
make release VERSION=0.1.0      # 构建四平台发布归档与 checksums.txt
```

## 文档与参与贡献

- **在线文档站（GitHub Pages）**：<https://jimwen.github.io/SecFabric/>
- **使用与集成**：[中文快速开始](docs/guides/quickstart.zh-CN.md) · [数据检索演练](docs/guides/data-search.md) · [OAPI 指南](docs/guides/oapi.md) · [生产部署指南](docs/guides/deployment.md) · [真机测试指南](docs/live-testing.md)
- **协议与开发**：[SFP v1 规范](docs/spec/package-v1.md) · [设备包开发指南](docs/guides/package-authoring.md) · [工程开发规范](docs/guides/development-standards.md) · [架构与路线图总览](docs/architecture/overview-and-roadmap.md)
- **治理与发布**：[变更日志](CHANGELOG.md) · [贡献指南](CONTRIBUTING.md) · [安全策略](SECURITY.md)

欢迎通过 [GitHub Issues](https://github.com/JimWen/SecFabric/issues) 反馈真实设备兼容问题、提交新设备包 PR 或讨论 AI Agent 安全编排场景。

本项目基于 [Apache License 2.0](LICENSE) 开源。
