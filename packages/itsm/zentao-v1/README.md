# 禅道（ZenTao）RESTful v1 工单 / ITSM

包版本 1.0.4：修复未编辑 Bug 的空编辑时间；保留 21.7.9 的 Token 状态码、关闭补偿、时间映射及模块探测修正。

本包依据禅道官方二次开发手册 RESTful API v1.0（2026-10-19 核对）独立编写；官方说明该接口从开源版 16.5 后加入。文档涉及 2024 年更新的 v1 工单接口以及 Bug 流转接口，21.7.9 Bug 模式的验证范围与原生工单未覆盖项见下节。v2 不在范围内。

This package uses official RESTful v1 contracts and an independently written stateful mock. Its 21.7.9 Bug-mode laboratory evidence is scoped below. Availability and privileges vary by edition; API v1 was introduced after open-source 16.5 according to the vendor guide.

## 连接 / Connection

- `base_url`：实例根地址，可含部署前缀，不包含 `/api.php/v1`；`account`、秘密字段 `password` 为集成账号。认证 `POST /api.php/v1/tokens` 使用 JSON `account/password`，后续 `Token` 请求头；会话缓存十分钟，401 重新获取。不将 token 映射到输出。
- `product_id`：必需的正整数产品 ID，每连接一个产品。`resource` 为 `bugs`（默认）或 `tickets`；工单模块缺失时应显式选 Bug 模式，不会静默把写请求送到另一个模块。
- `issue_type` 默认 `security`。原生工单允许 code / data / stuck / security / affair；Bug 允许 codeerror / config / install / security / performance / standard / automation / designdefect / others。两套枚举不可混用，由上游和严格 mock 拒绝。
- `module_id` 默认 0；`severity` 是 Bug 严重程度，1–4，默认 3；`resolved_build` 默认 `trunk`，用于 Bug 解决流转；`tls_verify` 默认 true。
- 最小权限：查看目标产品和相应模块、创建、修改；Bug 关闭还需解决、关闭及激活权限。创建回滚需要删除权限。只读采集可用只读账号，但写能力会因权限不足失败。

Credentials use a session token; all mutations go through the existing platform ticket governance. Required reasons remain in the platform audit. Generic reason is not inserted into vendor fields without a documented field. Neither TTL nor package-defined guard exemptions are added.

## 数据与映射 / Data mapping

`incident-tickets` 为状态数据集：采集时间是 `event_time`；`openedDate` → `created_time`；Bug 的 `lastEditedDate` 或工单的 `editedDate` → `updated_time`；合法 `resolvedDate` → `resolved_time`。不把采集时间窗口当作上游修改时间。时间过滤留给平台本地处理，不宣称厂商时间下推。

| 厂商字段 / Value | 标准字段 / Mapping |
| --- | --- |
| id | ticket_id / ticket_number 的十进制字符串；没有另造编号 |
| title | title |
| Bug active / resolved / closed | new / resolved / closed |
| 工单 wait / doing / done | new / in_progress / resolved |
| pri 1 / 2 / 3 / 4 | p1 / p2 / p3 / p4 |
| assignedTo / openedBy | assignee / requester；支持账号对象、字符串和 null |
| type | category |
| Bug / 原生工单 | task / incident 子类型 |

官方 v1 产品 Bug 列表（720）返回 `status: {code, name}`，详情与创建/修改响应（721–723）使用状态字符串；本包两种形态均按状态代码归一化，`raw` 保留完整对象，`status_raw` 保存代码。严格 mock 的 Bug 列表与详情分别重现这两种官方形态。

未知状态和优先级保留在 `status_raw` / `priority_raw`，标准枚举留空。原生创建返回的默认 pri=0 也不冒充 p4。只映射官方公开字段，不生成未经文档确认的 URL、资产关系、外部告警引用或处理组。

Bug 查询 `/products/{product_id}/bugs`；v1 工单列表只有 `/tickets`，文档中的 `param` 是模块 ID，不是产品 ID，因此本包在每页响应中按 `product_id` 本地过滤。分页继续条件使用上游 page × limit < total，某一页全部属于其他产品时仍继续；每页 100，最多 100 页，最多 10,000 条。上游并发修改不提供快照一致性。

## 能力与回滚 / Capabilities

| 能力 | 原生 tickets | Bug 模式 |
| --- | --- | --- |
| ticket.read | 支持 | 支持 |
| ticket.create | 创建后用 PUT 写 desc；优先级保留上游默认值 | title / steps / severity / pri / type / module |
| ticket.update | 拒绝：v1 未公开 pri 或 assignedTo 写字段 | 修改优先级；其他必填字段从执行前记录保留 |
| ticket.close | 拒绝：v1 没有公开关闭或激活路由 | active → resolve(fixed) → close；已 resolved 时直接 close |
| ticket.comment | 不绑定：没有公开独立 v1 评论接口 | 不绑定；流转 comment 不等同独立评论 |

**原生工单优先级限制**：标准 `ticket.create` 需要 priority，但官方 v1 原生创建接口只公开 product/module/title/type，没有 pri；本包接收标准输入，明确不发送未公开字段，不承诺执行该优先级。如必须精确设置优先级，应使用 Bug 模式。原生描述通过官方 PUT 的 desc 字段追加，创建完成后会读取核验。账号、处理组、关联资产、requester、external_ref、category 覆盖等未支持的非空输入会在写入前拒绝。

创建回滚调用官方 DELETE，仅使用本次创建返回的 ID，而不使用调用方 ticket_id；这是删除补偿，会删除已创建内容，需要相应权限，不能恢复外部随后追加的数据。修改回滚恢复执行前优先级（以及为满足 Bug PUT 必填契约保留的 title/severity/type）；并发编辑可能被覆盖，部署方应限制同一工单的并发写入。关闭在计划和执行前检查工单必须是 active 或 resolved，重复关闭在任何流转前失败。只有本次成功解决或关闭后才允许激活补偿，避免把失败尝试当作已执行变更。关闭回滚是 Bug 激活补偿，恢复 active，而不是重建任意历史工作流节点或删除已发生的日志。

Probe 认证后对配置的模块做只读探测：tickets 模式读取 `/tickets?page=1&limit=1`，模块缺失返回明确的 `SF_UPSTREAM_NOT_FOUND`；bugs 模式读取 `/products/{product_id}/bugs?page=1&limit=1`，支持显式选定的 Bug 承载。成功响应 `items[0]` 包含 `configured_resource` 与 `module_available: true`。执行器将 404 作为权威错误，本包不伪装模块缺失为成功，也不会在 Bug 模式声称已探测原生工单模块。401/403 不被当作模块缺失。不保证账号具有产品级写权限，也不从响应猜测版本。

The native v1 API does not document ticket workflow actions, priority writes, assignment writes or standalone comments. Bug mode supports priority updates and documented resolve/close/active transitions. Native creation leaves priority at the vendor default. Unsupported optional fields are rejected. Create rollback deletes only the returned object; update rollback restores the captured fields; close rollback reactivates the Bug. Concurrent upstream edits can prevent or change compensation effects.

## 官方字段来源 / Official provenance

仅提取接口事实；文档正文和厂商代码均未复制进仓库。操作 `sourceRef` 指向对应页面，跨模块差异在下列页面核对：

- [v1 配置和版本要求](https://www.zentao.net/book/api/1397.html)、[Token](https://www.zentao.net/book/api/664.html)
- 原生工单：[列表与字段](https://www.zentao.net/book/api/1266.html)、[详情](https://www.zentao.net/book/api/1267.html)、[修改字段](https://www.zentao.net/book/api/1268.html)、[创建字段](https://www.zentao.net/book/api/1269.html)、[删除](https://www.zentao.net/book/api/1270.html)
- Bug：[产品列表](https://www.zentao.net/book/api/720.html)、[创建](https://www.zentao.net/book/api/721.html)、[详情](https://www.zentao.net/book/api/722.html)、[修改](https://www.zentao.net/book/api/723.html)、[删除](https://www.zentao.net/book/api/724.html)、[解决](https://www.zentao.net/book/api/1181.html)、[关闭](https://www.zentao.net/book/api/1121.html)、[激活](https://www.zentao.net/book/api/1142.html)

未覆盖附件、工时、反馈转换、任意表单扩展、批量工作流、v2、自动派单规则或审批联动。只读字段中的富文本原样保留 raw；不在本包执行 HTML。自写 mock 只监听测试框架分配的随机端口，测试凭据均是假值。

## 实验室验证 / Laboratory verification

禅道 21.7.9：Bug 模式只读 7 项及三项写能力通过；原生工单列表与探测返回空对象，失败保留。

ZenTao 21.7.9: seven Bug-mode readonly cases and three write bindings passed; native ticket list/probe returned empty objects and remain failed.

Token 创建实际返回 HTTP 201，现兼容 200/201；Bug 关闭后的激活补偿必须带原 openedBuild。未编辑 Bug 的 lastEditedDate/editedDate 可以为空，ticket.read 依次取非 null 值，均缺失时输出空字符串；不填造更新时间，raw 保留原值。数据集对无时区日期、零日期与空日期输出标准时间 null，避免推断时区导致归一化失败。原生 tickets 端点 HTTP 200 返回空对象，探测现在检查预期列表结构；原因未确定，不猜测是版本还是实例配置。

只读复验使用持久的 `secfabric-lab-seed*` 种子产品与 Bug，由私有 env 配置种子产品；这些对象不得修改或删除。写验收仅创建 `secfabric-lab-` 前缀且不使用 `seed` 前缀的临时 Bug，结束后仅删除本次创建的对象，不删除产品；上游回收站/审计历史可能保留。

Create/update/close all passed plan/apply/verify/rollback in Bug mode. The native ticket module is not verified. Timestamp mapping requires an explicit RFC3339 timezone. D40 evidence is in `tests/lab/report-21.7.9.json`.

Never-edited Bugs may have null edit dates. Read output falls back to the alternate edit date, then an empty string, while raw data remains unchanged. Readonly replay uses persistent `secfabric-lab-seed*` fixtures. These fixtures and their product are never modified or deleted; write checks clean up only their own temporary Bugs.
