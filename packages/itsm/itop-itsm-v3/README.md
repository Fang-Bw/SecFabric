# iTop ITSM 3.2 / REST/JSON 1.3

独立编写的工单包，字段来源为 `vendor-docs`。核对了 iTop **3.2** 官方文档与 **3.2.2** 官方模型中的字段代码；UserRequest 已在 3.2.2 实验室验证，范围见下节。UserRequest 使用 ITIL V3 服务请求模型，Incident 使用 Incident Management ITIL V3；Simple Ticket Management 的混合事件类型、定制审批流不在本版兼容范围。

## 连接

与 `itop-cmdb-v3` 一致：`base_url` 为安装根地址，支持安装子目录；`auth_mode=password` 使用用户名及 secret `password` 表单认证，`token` 模式使用 secret `token` 的 `Auth-Token` 头。实例需开启相应登录模式与 REST scope。必须填写 `organization_id`、默认 `caller_id`、默认 `service_id`，选择 `ticket_class=UserRequest|Incident`。报告人和服务必须属于目标组织可用范围；团队须在该客户的 delivery model 中，处理人须属于团队。

使用 HTTPS 和专用 REST Services User，授予所选工单类别的 bulk read、write、bulk write 及 Support Agent 所需权限。probe 只读取所选类别、组织，不修改数据，也不宣称探测出了产品版本。

## 协议与字段来源

所有请求 POST `/webservices/rest.php?version=1.3`，表单 `json_data`；对象读取及写入用组织加单个 ID 限定的 OQL，列表同样限定组织。成功同时检查顶层和每个对象的 `code`。

| 官方资料 | 本包事实 |
| --- | --- |
| [3.2 REST/JSON](https://www.itophub.io/wiki/page?id=3_2_0:advancedtopics:rest_json) | core/get、core/create、core/update、core/apply_stimulus；表单认证；对象 key/class/fields；日志 add_item + format=text；状态用 stimulus，不直接改 status |
| [3.2 User Request](https://www.itophub.io/wiki/page?id=3_2_0:datamodel:itop-request-mgmt) | 组织、报告人、标题、描述；团队与处理人；优先级矩阵；服务、服务子类别；本地时间与日志 |
| [3.2 Incident](https://www.itophub.io/wiki/page?id=3_2_0:datamodel:itop-incident-mgmt-itil) | 事件单字段与基础生命周期；解决时需要服务、解决码、方案 |
| [3.2.2 官方模型字段定义](https://github.com/Combodo/iTop/tree/3.2.2/datamodels/2.x) | 数字枚举与字段代码；仅提取接口事实，无源码复用 |
| [Token authentication](https://www.itophub.io/wiki/page?id=published-extensions:authent-token) | Auth-Token 与账户/scope 配置 |

读出 `ref`、`title`、`status`、`priority`、`impact`、`urgency`、组织/报告人/团队/处理人/服务/服务子类别与案例日志；对象 key 是 `ticket_id`。事件时间为采集时刻。原始本地时间 `start_date`、`last_update`、`resolution_date` 留在 raw，时区未明确时不伪装为 UTC；本版不绑定时间过滤下推。

| 标准优先级 | impact | urgency | 厂商计算 priority |
| --- | --- | --- | --- |
| p1 | 1（部门） | 1 | 1 |
| p2 | 2（服务） | 2 | 2 |
| p3 | 2（服务） | 3 | 3 |
| p4 | 3（个人） | 4 | 4 |

priority 为计算字段，不直接写入；读取未知值保留 raw，数据集标准值置 null（能力读取返回空字符串）。状态 new→new、assigned→assigned、pending/waiting_for_approval→pending、resolved→resolved、closed→closed、escalated_tto/approved→new、escalated_ttr→in_progress、rejected→canceled。未知状态不猜测。

## 五项工单能力与恢复边界

创建支持标题、纯文本描述（转义为 HTML）、优先级、报告人。可同时提供团队和处理人的数字 ID，创建后调用 `ev_assign`，缺少任一项拒绝。创建类型必须与连接类别一致，服务来自连接配置。

更新支持优先级以及已指派工单的团队/处理人，保留状态并支持快照恢复；新建但未指派的单据只可更新优先级。拒绝在 update 中首次指派，避免把不可恢复的生命周期流转声称为快照回滚。解决/关闭状态不允许修改这些字段。

评论只追加到 public_log（公开）或 private_log（内部），使用 text 格式并回读验证日志改变；iTop 未提供独立评论 ID，`comment_id` 为空。日志不可撤销。

关闭只接受 assigned 或 resolved，前者先 `ev_resolve`（service_id、resolution_code=assistance、solution；纯文本方案转义为 HTML），再 `ev_close`。关闭为最终状态，不把 resolved 阶段的 `ev_reopen` 当作最终关闭后的回滚。创建、评论、最终关闭均如实标为不可撤销；本包不执行删除工单来模拟撤销。

本版不写关联资产、外部关联号和服务子类别；创建显式提供这些非空字段会拒绝，避免静默丢弃。关联 CI 自动计算、审批、多租户跨组织查询、附件、SLA、定制模型和门户接口未覆盖。REST 1.3 无 1.4 的 limit/page；响应限制 4 MiB、最多 5,000 行，超限由执行器失败或标记截断，应按组织拆连接。自写 mock 严格校验表单认证、必填字段、字段白名单与状态流转；所有凭证均为假值。

## 实验室验证 / Laboratory verification

iTop 3.2.2：UserRequest 只读 4 项与四项写能力通过；Incident 未覆盖，创建/评论/关闭不可逆。

iTop 3.2.2: four readonly cases and four UserRequest write bindings passed; Incident untested; create/comment/close irreversible.

使用既有客户合同、服务、调用人及交付团队完成 UserRequest 生命周期；更新回滚通过，创建/评论/关闭不可逆。自建工单最终关闭，历史保留。未验证 Incident、定制工作流、普通权限 profile 或 Token 认证。

D40 evidence is in `tests/lab/report-3.2.2.json`. Created UserRequests finish closed and remain as laboratory history; Incident and customized workflows are untested.
