# AI Agent 接入指南（Codex / DSH / Claude Code / ZCode）

> **核心理念**：企业安全设备过于分散，AI 安全落地的第一关不是堆叠复杂编排，而是先把异构安全设备整理成 AI 能够直接理解、并且受护栏与审批保护的统一中间层。只要具备 **统一安全数据（Data Fabric）+ 受治理响应能力（Response Center）**，主流 AI Agent（**Codex、DSH、Claude Code、ZCode** 以及各类自定义 Agent）即可灵活接入并完成安全分析、资产定责、工单协同与受控处置闭环。

## 1. 为什么用 SecFabric 对接 AI Agent

| 直接让 Agent 调厂商 API | 经 SecFabric `/oapi/v1` 接入 |
|---|---|
| 每家厂商协议/认证/字段各不相同，Prompt 与脚本极难维护 | **10 类统一数据 Schema + 29 项标准能力**，Agent 只需理解一套契约 |
| Agent 直接持有高权限设备密钥，存在提示注入或误封核心业务风险 | **凭据不暴露给 Agent**；Token 仅授予最小权限与设备标签范围 |
| 误封核心 IP / 全网段难以阻止，且事后难以追溯回滚 | **护栏强制拦截**保护清单与宽网段，高危自动升级 **L2 人工审批**，支持 **TTL 自动回滚**与防篡改审计 |
| 单点脚本缺乏资产上下文与工单闭环 | 内置 **CMDB `asset.lookup`** 归属查询与规则化 **ITSM 派单** |

---

## 2. 为 AI Agent 创建最小权限 API Token

1. 登录 SecFabric 控制台，进入 **系统 → 开放接口 → API Token**（或通过个人资料页创建）。
2. 按 Agent 职责分配最小权限：
   - **只读研判型 Agent**：仅授予 `device:read`、`data:search`、`query:execute`（无法发起任何设备变更）。
   - **研判 + 工单协同型 Agent**：追加 `dispatch:execute`、`change:create`、`change:read`。
   - **全闭环响应型 Agent**：按需追加 `change:rollback`，并强烈建议通过 **设备标签选择器**（如 `{"labels":{"zone":["edge"],"env":["prod"]}}`）收窄可作用设备范围。
3. 设置合理的过期时间，将生成的一次性 Token 存入 Agent 运行环境的密钥变量（如 `SF_TOKEN`），不要写入代码仓库或明文 Prompt。

---

## 3. AI Agent 标准调用闭环

### 第一步：动态发现契约与环境范围

Agent 启动或初始化工具描述时，读取当前实例的动态 OpenAPI 3.1 与可用资源目录（包含已安装 156 包中的实际启用能力）：

```sh
# 获取完整动态 OpenAPI 3.1 文档（公开只读）
curl -s "$SF_URL/oapi/v1/openapi.json"

# 获取数据种类与标准字段字典
curl -s -H "Authorization: Bearer $SF_TOKEN" "$SF_URL/oapi/v1/data/kinds"

# 获取当前 Token 权限范围内的设备与标准能力
curl -s -H "Authorization: Bearer $SF_TOKEN" "$SF_URL/oapi/v1/devices?page=1&pageSize=50"
curl -s -H "Authorization: Bearer $SF_TOKEN" "$SF_URL/oapi/v1/capabilities"
```

### 第二步：联邦检索与资产定责（只读 L0）

Agent 无需区分底层是哪家厂商的 HIDS、EDR、WAF 或 CMDB，直接按统一 Schema 查询：

```sh
# 1. 查询近 1 小时高危告警
curl -s -X POST "$SF_URL/oapi/v1/data/search" \
  -H "Authorization: Bearer $SF_TOKEN" -H "Content-Type: application/json" \
  -d '{
    "kind": "alert",
    "time": {"earliest": "-1h", "latest": "now"},
    "q": "severity=high"
  }'

# 2. 按可疑主机查询进程启动事件，完成上下文取证
curl -s -X POST "$SF_URL/oapi/v1/data/search" \
  -H "Authorization: Bearer $SF_TOKEN" -H "Content-Type: application/json" \
  -d '{
    "kind": "event",
    "dataTypes": ["process"],
    "time": {"earliest": "-1h", "latest": "now"},
    "q": "host_ip=10.20.0.10 pname=curl"
  }'

# 3. 通过统一能力查询 CMDB 资产归属（责任人、业务线、处理组）
curl -s -X POST "$SF_URL/oapi/v1/query/capability" \
  -H "Authorization: Bearer $SF_TOKEN" -H "Content-Type: application/json" \
  -d '{"capability": "asset.lookup", "input": {"ip": "10.20.0.10"}}'
```

### 第三步：先 Dry-Run 预览，再受治理执行与人机协同

**最佳实践**：要求 AI Agent 在执行任何写操作前先带 `"dryRun": true` 预览变更计划与护栏评估结果，确认目标范围与风险级别后再携带稳定的 `Idempotency-Key` 正式提交：

```sh
# 1. Dry-Run 预览计划（零设备副作用，返回每台设备的拟执行步骤与 L1/L2 风险等级）
curl -s -X POST "$SF_URL/oapi/v1/changes" \
  -H "Authorization: Bearer $SF_TOKEN" -H "Content-Type: application/json" \
  -d '{
    "capability": "network.block_ip",
    "selector": {"labels": {"site": "demo-1"}},
    "input": {"ip": "192.0.2.150"},
    "ttl": "1h",
    "reason": "AI triage: confirmed C2 beacon from host 10.20.0.10",
    "dryRun": true
  }'

# 2. 正式提交受治理变更（务必提供唯一且可重试的 Idempotency-Key）
curl -s -X POST "$SF_URL/oapi/v1/changes" \
  -H "Authorization: Bearer $SF_TOKEN" -H "Content-Type: application/json" \
  -H "Idempotency-Key: incident-2026-001-block-192-0-2-150" \
  -d '{
    "capability": "network.block_ip",
    "selector": {"labels": {"site": "demo-1"}},
    "input": {"ip": "192.0.2.150"},
    "ttl": "1h",
    "reason": "AI triage: confirmed C2 beacon from host 10.20.0.10"
  }'
```

Agent 需要正确处理返回的 `status` 字段：
- `succeeded`：L1 变更已通过护栏、完成下发与回读验证。
- `pending_approval`：触发了 L2 高危审批（如不可逆操作、批量超阈值、宽网段等）。此时 **Agent 不应重试或绕过**，应将 `change.id` 与摘要汇报给安全值班人员在控制台审批（或自动联动 ITSM 变更单）。
- `partially_failed` / `failed`：部分或全部设备失败，Agent 应读取 `targets` 逐台错误详情决定告警或回滚。

### 第四步：触发确定性工单派单

Agent 研判确认事件后，可直接调用派单接口，由 SecFabric 的确定性规则引擎决定目标 ITSM（ServiceNow / Jira / 禅道 / GLPI / iTop / 蓝鲸）、自动补齐 CMDB 归属并应用防洪合并：

```sh
curl -s -X POST "$SF_URL/oapi/v1/dispatches" \
  -H "Authorization: Bearer $SF_TOKEN" -H "Content-Type: application/json" \
  -d '{
    "kind": "alert",
    "event": {"host_ip": "10.20.0.10", "alert_name": "Suspicious C2 Outbound", "severity": 4},
    "reason": "AI Agent confirmed curl outbound to C2 203.0.113.66",
    "idempotencyKey": "dispatch-inc-2026-001"
  }'
```

---

## 4. 面向 Codex / DSH / Claude Code / ZCode 的集成提示模板

将以下约定加入你的 Agent Skills、System Prompt 或工具包装器中，即可快速规范 Agent 行为：

```markdown
你可以通过环境变量 `$SF_URL` 与 `$SF_TOKEN` 调用 SecFabric `/oapi/v1` 接口完成安全调查与响应：
1. 调查阶段优先调用 `POST /oapi/v1/data/search`（kind 包括 alert/event/asset/vulnerability/risk/config/intel/incident）和 `POST /oapi/v1/query/capability`（如 `asset.lookup`、`blocklist.read`）。
2. 检查每个数据源的 `status`、`truncated` 与 `partial` 标志，明确区分「未发现」与「设备查询失败/截断」。
3. 发起写响应前，必须先以 `"dryRun": true` 调用 `POST /oapi/v1/changes` 检查风险等级与目标范围；正式下发必须填写清晰的 `reason`、`ttl`（适用时）与唯一 `Idempotency-Key`。
4. 当变更返回 `pending_approval` 时，停止自动推进并向人工汇报变更编号与影响面，等待人工审批。
5. 切勿在输出或日志中回显 `$SF_TOKEN`。
```

---

## 5. 延伸阅读与后续规划

- 完整端点与错误处理规范：[OAPI 集成指南](oapi.md) · [错误码表](../api/error-codes.md)
- 全部 10 类数据字段字典：[数据种类字典](../spec/data-kinds-v1.md)
- 全部 29 项标准能力定义：[能力字典](../spec/capabilities-v1.md)
- **后续演进**：基于当前已完备的 Token 作用域与动态 Schema，原生 **MCP（Model Context Protocol）** 协议出口已纳入演进规划（详见 [总体架构与路线图](../architecture/overview-and-roadmap.md)）。
