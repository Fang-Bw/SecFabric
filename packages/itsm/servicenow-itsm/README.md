# ServiceNow ITSM — Table API v1

独立编写的工单包，覆盖 `incident`、`change_request`、`problem`。依据官方 Australia 文档核对 Table API 和基础状态模型，字段来源为 `vendor-docs`。离线用例和有状态 mock 验证协议与执行器行为，尚未连接真实 ServiceNow 实例。

Configure `base_url`, `username`, secret `password`, and `table`. This version uses Basic authentication and `/api/now/v1/table`; OAuth token acquisition is not implemented. Use a dedicated integration account with only the selected table's read/create/update ACLs and read access to `sys_journal_field`. Keep TLS verification enabled. Instance business rules and field ACLs still apply; broad administrator permissions are not required by this package.

每个连接只对应一张表。`ticket_id` 必须为该表的 32 位小写十六进制 `sys_id`，不是工单号。创建时 `type` 必须分别为 `incident`、`change`、`problem`；不支持 `service_request`、`task` 或服务目录的 `sc_req_item`。请求人及配置项引用字段使用 sys_id；最多接受一个 `assets` 元素映射到主配置项 `cmdb_ci`，多元素直接拒绝。问题单创建须给出处理人，以便取消时先进入 Assess。

## Assignment references (1.0.1) / 处理组与处理人

`assignment_group` and `assignee` accept a 32-character lowercase `sys_id` or an exact display name. For example, `${asset.owner_group}` may render to `Example Operations`. Display names are resolved against `sys_user_group.name` / `sys_user.name` with a bounded Table API name-value query (`sysparm_fields=sys_id,name`, `sysparm_limit=2`) before any mutation. Exactly one matching record is required; missing or duplicate names fail without creating a ticket. The integration account needs read access to these two reference tables when names are used. Read results and rollback snapshots continue to contain sys_ids.

处理组和处理人可使用 sys_id 或精确显示名；创建和更新前先解析为唯一 sys_id，查无结果或重名均拒绝写入，避免错误指派。显示名查找需要 `sys_user_group` 与 `sys_user` 的只读 ACL；原始 sys_id 输入不增加目录查询。其他引用字段仍要求 sys_id。更新省略字段会保留原值，显式空字符串仍清空指派。

The official Table API also documents `sysparm_input_display_value=true`: reference display names are converted to stored sys_ids. That switch applies to the whole request, including choice fields. This package keeps raw-value writes and resolves only assignment names beforehand, so numeric priority choices, mixed name/ID inputs and exact snapshot restoration retain their existing behavior. The strict simulator covers both the documented switch and exact reference queries using a synthetic directory; customer ACLs and reference qualifiers remain instance-specific.

## Priority and state mapping

写优先级只设置 `impact` / `urgency`，不直接修改计算字段 `priority`：

| 标准优先级 | impact | urgency | 默认计算结果 |
|---|---:|---:|---:|
| p1 | 1 | 1 | 1 |
| p2 | 1 | 2 | 2 |
| p3 | 2 | 2 | 3 |
| p4 | 2 | 3 | 4 |

Reads map vendor priority 1–4 to p1–p4; vendor 5 (Planning) also maps to p4. `priority_raw` always retains the original value. Administrator-defined priority lookup rules may differ; verify these four pairs before production use. Unknown states/priorities retain their raw values and have no known normalized value.

| 表 | 原状态 → 标准状态 |
|---|---|
| incident | 1→new, 2→in_progress, 3→pending, 6→resolved, 7→closed, 8→canceled |
| change_request | -5→new, -4/-3→pending, -2→assigned, -1→in_progress, 0→resolved, 3→closed, 4→canceled |
| problem | 101→new, 102→assigned, 103/104→in_progress, 106→resolved, 107→closed |

Change Review is mapped to `resolved` as a normalization choice; it still requires the upstream review stage. Problem cancellation uses Closed with resolution code Canceled; raw `resolution_code=canceled` normalizes to `canceled`, while `status_raw` remains `107`. Cancellation sends display labels, so the integration account must use English choice labels. Modern problem states require the Madrid best-practice state model; legacy problem workflows are not supported.

## Governed lifecycle

- `ticket.create` creates one record, verifies it by sys_id, and returns its number and UI URL. Rollback cancels rather than deletes. Problem rollback moves a newly created record from New to Assess, then cancels; it never bypasses an existing resolved/closed workflow. Cancellation may fail if another operator advances the record to a state where cancellation is disallowed.
- `ticket.update` snapshots and reads the current values, updates only priority/assignment fields, verifies them, and restores impact, urgency, group and assignee on rollback. A missing optional field preserves its existing value; an explicit empty assignee/group clears it.
- `ticket.comment` writes public text to `comments`, internal text to `work_notes`, then queries the latest matching journal row and verifies its content. `comment_id` is that journal row's sys_id. Journal entries are irreversible. Concurrent journal writers may cause verification to fail conservatively; retrying can append another entry.
- `ticket.close` resolves incidents with `close_code=Solution provided` and the supplied resolution, then closes them. Change requests must already be in Review; the package supplies successful close code and notes. Problems must already be Resolved. This package offers no automatic reopening/reanalysis and marks final closure irreversible. It does not advance approvals, implement a change, or manufacture problem investigation/fix data.

All writes require a reason and remain subject to collaboration governance, auditing and rate limits. There is no TTL. Comments and final closure have no rollback. Upstream permissions, mandatory fields and workflow restrictions are enforced by ServiceNow; the mock intentionally rejects missing fields and invalid transitions.

## Data and field provenance

The `incident-tickets` state dataset uses collection time as `event_time`. Explicit `updated_time` comparisons are pushed to `sys_updated_on` using encoded queries; stable ordering is by update time then sys_id, with offset pagination. Strict upper bounds use an inclusive comparison at the API's second precision, followed by the platform's exact local filter, so fractional-second bounds do not lose matching rows. UTC vendor timestamps are converted to RFC 3339. Concurrent changes can move rows during offset pagination; this API does not provide a consistent snapshot.

| Standard field | Upstream field / source |
|---|---|
| ticket_id, ticket_number, title | sys_id, number, short_description — Table API |
| status / status_raw | state — table-specific state references below |
| priority / priority_raw | priority — priority lookup rules |
| assignee, assignment_group | assigned_to, assignment_group — Table API |
| requester | caller_id (incident), requested_by (change), opened_by (problem) — table forms and Table API |
| category, related_assets, external_ref | category, cmdb_ci, correlation_id — Table API |
| created_time, updated_time, resolved_time | sys_created_on, sys_updated_on, resolved_at — Table API; absent resolution time remains empty |
| raw | Original readable Table API record |
| URL | Constructed from the configured origin, selected table and sys_id |

Official references, assignment behavior reviewed 2026-10-28; other workflows reviewed 2026-10-19 (facts only; no vendor text or code is distributed):

- [Table API](https://www.servicenow.com/docs/r/api-reference/rest-apis/c_TableAPI.html): methods, envelopes, raw/display values, references, filtering, paging and common record fields.
- [Priority lookup rules](https://www.servicenow.com/docs/r/it-service-management/incident-management/def-prio-lookup-rules.html): impact/urgency combinations and administrator customization.
- [Closed incident reopening limitation](https://www.servicenow.com/docs/r/it-service-management/service-operations-workspace/reopen-incident-sow.html).
- [Incident default state values](https://www.servicenow.com/docs/r/healthcare-life-sciences/cto-it-modify-decision-tables.html) and [incident resolution/closure](https://www.servicenow.com/docs/r/it-service-management/incident-management/resolve-and-close-an-incident.html).
- [Change state model](https://www.servicenow.com/docs/r/it-service-management/change-management/c_ChangeStateModel.html) and [process a change request](https://www.servicenow.com/docs/r/it-service-management/change-management/t_ProcessAChangeRequest.html).
- [Problem state mapping](https://www.servicenow.com/docs/r/it-service-management/problem-management/map-problem-state.html), [workspace state identifiers](https://www.servicenow.com/docs/r/de-DE/washingtondc/it-service-management/service-operations-workspace/customize-header-label-second-level-card.html), [problem assessment](https://www.servicenow.com/docs/r/it-service-management/problem-management/assess-a-problem.html), and [problem cancellation tests](https://www.servicenow.com/docs/r/it-service-management/problem-management/quick-start-tests-pm.html).
- [Journal table fields](https://www.servicenow.com/docs/r/api-reference/web-services/retrieving-journal-entries.html): sys_journal_field, element_id and element. This package accesses that documented table through the Table API, subject to its ACLs.

Not covered: OAuth refresh, attachments, additional affected-CI relations, custom fields/state models, service catalog requests, automatic approval transitions, or bidirectional synchronization. No new runtime dependency is introduced; package and independently authored simulator use Apache-2.0 project licensing.
