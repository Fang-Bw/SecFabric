# Jira 工单包 / Jira issue package

版本：SFP 1.0.0；接口核对日期：2026-10-19。字段来源为 `vendor-docs`。
本包与 mock 均由 secfabric 独立编写，只提取官方公开接口事实；未连接真实实例。

## 连接与最小权限

Cloud 使用邮箱 `email` 与秘密字段 `api_token` 组成 Basic 认证。正文与评论由纯文本构造 ADF。

账号需要项目的 Browse Projects、Create Issues、Edit Issues、Add Comments、Transition Issues 权限；指定报告人还需要 Modify Reporter，指派需要 Assign Issues。内部评论使用项目角色限制，因此账号还必须能够看到该角色评论。只读部署只需读取权限。
`base_url` 为 Jira 根地址（DC 可包含应用 context path），`project_key` 指定查询与创建的项目。
接口调用范围、字段可编辑性与工作流规则以该项目配置为准。

## 映射与工作流

- `priority_p1`–`priority_p4` 是 Jira 优先级名称，示例默认 Highest / High / Medium / Low；请按实例配置修改。读写均使用同一映射；未识别的标准优先级不填，原值保留在 `priority_raw`。
- `issue_type_incident/service_request/change/problem/task` 指定 Jira 问题类型名称，默认 Task；这只是普通问题类型映射，不会创建门户请求。
- `assignee` / `requester` 使用 Cloud 的 accountId；`requester` 写入 reporter。
- `assignment_group_field` / `category_field` / `external_ref_field` 仅支持可编辑的 Jira **文本**自定义字段 ID（`customfield_<number>`）。未配置而传入非空值会在写入前拒绝；不猜测字段，也不映射为项目组件。`assets` 非空会拒绝，Assets 关联暂缓。
- 创建后回读工单核验标题/编号。回滚按 `cancel_transition` 名称查找并执行取消流转。
- 更新先读取快照，仅恢复本次修改的优先级、处理人、处理组；原未指派状态和空自定义字段也可恢复。
- 关闭按 `resolve_transition`（默认 Resolve Issue）先解决（已有 resolution 时跳过），再按 `close_transition`（默认 Close Issue）关闭；`resolution_name`（默认 Done）为 Jira 解决分类，输入的 `resolution` 正文追加到解决流转评论；已解决工单直接关闭并在关闭流转追加本次说明。工作流需在解决流转界面允许 resolution 和 comment。
- 关闭回滚按 `reopen_transition`（默认 Reopen Issue）重新打开；该流转应同时清除 resolution。`canceled_status` / `reopened_status` 配置补偿完成后的状态名称（默认 Canceled / Open），重复回滚会先回读并跳过已完成的补偿。这是重新打开补偿，并不声称能恢复任意历史状态。
- 每次执行与回滚都先 GET 当前允许的流转，再以**唯一匹配名称**对应的 ID POST；没有该流转、名称不唯一或状态不允许时失败，不使用固定 ID。
- `ticket.comment` 的 `internal` 表示仅配置的 `internal_role` 项目角色可见（默认 Administrators）；`public` 表示普通 Jira 问题评论，不代表门户客户可见。评论不可撤销。
- 状态映射覆盖 Open/To Do、Assigned、In Progress、Pending、Resolved、Done/Closed、Canceled/Cancelled；实例自定义状态保留在 `status_raw`，不猜测标准值。

## 查询、探测与验证

`incident-task` 提供当前普通问题（子类型 task）。`event_time` 是本次查询时间，Jira 的 created / updated / resolutiondate 独立映射为相应时间字段，支持 `+0000` 时区格式。`updated_time` 的 gte/lte 下推到 JQL；查询账号时区需设置为 **UTC**，JQL 使用分钟精度；上界向后取整至下一分钟并用 `<`，避免遗漏上界分钟内的秒级记录，平台保留字段级本地过滤。搜索始终限定项目，并按 updated、key 稳定排序。
Cloud 使用 `/rest/api/3/search/jql`，通过 `nextPageToken` 分页，不依赖总数；不会调用已移除的旧 `/search`。

probe 读取 `serverInfo` 检查连通性和版本；流转是否对特定工单可用由写操作的实时名称解析检查，不能由全局版本探测证明。运行前需按测试工单核验项目工作流。

离线用例覆盖认证、CRUD、ADF/wiki、分页和流转；`internal/mock/r22a_jira_test.go` 覆盖 plan/apply/verify/rollback 生命周期、优先级与字段恢复、未知流转拒绝。数据集浏览链接根据 Jira self 的站点/context 前缀和 issue key 构建，不使用 self 中的 numeric ID 作为浏览编号。

mock 严格拒绝缺失必填字段、错误正文格式、不存在的优先级、未解决直接关闭及空 JQL。

## 未覆盖范围

Jira Service Management 门户请求、Assets、附件上传、自定义对象/用户/多选字段、动态表单发现、OAuth、删除工单、复杂 ADF 富文本均未实现。Cloud 从纯文本逐行构造 ADF 段落（空行保留），DC 保留 wiki 文本；不接收外部 ADF 原文。

## 官方事实来源

- [问题与流转](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issues/)
- [检索](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issue-search/)
- [Cloud 评论](https://developer.atlassian.com/cloud/jira/platform/rest/v3/api-group-issue-comments/)
- [ADF 结构](https://developer.atlassian.com/cloud/jira/platform/apis/document/structure/)
- [Cloud Basic 认证](https://developer.atlassian.com/cloud/jira/platform/basic-auth-for-rest-apis/)
- [Data Center PAT](https://confluence.atlassian.com/enterprise/using-personal-access-tokens-1026032365.html)

未新增任何第三方依赖。
