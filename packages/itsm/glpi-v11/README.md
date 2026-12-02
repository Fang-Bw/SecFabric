# GLPI 11 工单 / GLPI 11 tickets

Native Apache-2.0 package. No GLPI code, plugins, or GPL dependencies are included.

## Evidence and versions / 依据与版本

Checked on 2026-10-19: the official [high-level API guide](https://help.glpi-project.org/documentation/modules/configuration/general/api/restful-api-v2), the official **11.0.11** [Swagger schema and route declarations](https://github.com/glpi-project/glpi/blob/11.0.11/src/Glpi/Api/HL/Controller/ITILController.php), and the official [11.0.6 release notice](https://www.glpi-project.org/en/glpi-new-versions-11-0-6-and-10-0-24/). Only API facts were extracted; all package definitions and fixtures were written independently. Laboratory verification against 11.0.11 is described below, alongside offline fixtures and an independent mock.

GLPI 11.0.5 has known visibility / permission-check defects involving linked ITIL objects and entities; 11.0.6 includes the correction [#22851](https://github.com/glpi-project/glpi/pull/22851). Use **11.0.6 or later**, preferably the currently maintained patch. This recommendation is a minimum compatibility baseline, not a claim that every later patch is free of defects. Upstream [#24506](https://github.com/glpi-project/glpi/issues/24506) documents a followup / solution POST redirect defect on 11.0.7: a write may succeed despite a returned 404. This package never retries a non-idempotent write blindly; reconcile the timeline before retrying an uncertain write.

## Connection / 连接

- `base_url`: installation origin, optionally including its GLPI subdirectory, without `/api.php` or a trailing slash; keep TLS verification enabled.
- `username`, secret `password`, OAuth `client_id`, secret `client_secret`: create an OAuth client allowing the password grant and `api` scope. A dedicated user needs ticket read/create/update/delete and followup/solution permissions in its selected entity/profile.
- Optional `entity` / `profile`: numeric IDs sent as `GLPI-Entity` / `GLPI-Profile`. Empty values omit the headers. These select an authorized scope; they grant no additional rights.

Session authentication sends an URL-encoded password grant to `/api.php/token` with scope `api`. The resulting access token is applied as Bearer authorization, cached for ten minutes (default upstream lifetime is one hour), and reacquired after a 401. If the server shortens its token lifetime, 401 recovery handles early expiry. Probe authenticates and enumerates visible tickets; it cannot prove write permissions, workflow configuration, or installed patch version.

## Mapping / 映射

`incident-tickets` is an incident-kind dataset; native ticket type 1 maps to `incident`, type 2 to `service_request`. Its stable native ID is also the ticket number. Titles use `name`; category uses `category.id`; the external reference uses `external_id`. Creation, modification and resolution times use `date_creation`, `date_mod`, and nullable `date_solve` from the versioned API. These are parsed as RFC3339 timestamps. `event_time` is collection time. Native IDs and payload remain in `raw`.

| GLPI status.id | Standard status |
| --- | --- |
| 1 | new |
| 2 | assigned |
| 3 | in_progress |
| 4 | pending |
| 5 | resolved |
| 6 | closed |

| Standard priority | Written urgency / impact / priority | Read GLPI priority |
| --- | --- | --- |
| p1 | 5 / 5 / 5 | 5 |
| p2 | 4 / 4 / 4 | 4 |
| p3 | 3 / 3 / 3 | 3 |
| p4 | 2 / 2 / 2 | 1 or 2 |

The checked 11.0.11 high-level API schema returns `status` as an object with numeric `id` and a display `name`; `priority`, `urgency`, and `impact` are numeric values with declared enum 1–5. Status uses the native lifecycle IDs shown above. Unknown status or priority values normalize to null in the dataset, preserving the ticket and native values in `status_raw` / `priority_raw` and `raw`; they are not guessed. This includes priority 6, which is outside the checked API enum. `ticket.read` uses empty standard strings for unknown values under its separate capability output contract. An installation's business rules or priority matrix can override writes; verification detects a mismatch. `ticket.update` restores all three original numeric values, including priority 1, when rolled back.

Enumeration uses `/api.php/v2/Assistance/Ticket`, `start` / `limit` pagination, `sort=date_mod,id`, and RSQL `filter=is_deleted==false`. `updated_time` gte/lte predicates push down as inclusive `date_mod=ge=` / `date_mod=le=` filters; local filtering enforces the precise predicate. Pagination has no snapshot isolation during concurrent upstream changes.

## Capabilities and limits / 能力与边界

All five standard ticket capabilities are bound and reuse platform collaboration governance: reason, rate limits, idempotency and audit remain enforced by the platform.

- `ticket.create`: incident or service request; category is an optional numeric ID. Description is escaped as literal HTML text. Verification reads the created ticket. Compensation soft-deletes it using the documented DELETE endpoint, retaining upstream audit history; it does not purge it.
- `ticket.read`: returns mapped fields and raw data. Browser links use `/front/ticket.form.php?id=<id>`.
- `ticket.update`: priority only, with a pre-write snapshot and exact urgency/impact/priority restoration. Explicit assignment inputs are rejected.
- `ticket.comment`: POSTs `content` and `is_private` to `/{id}/Timeline/Followup`, then reads that followup by ID; `internal` means private, `public` means public. Irreversible: comments are retained as evidence.
- `ticket.close`: adds a timeline Solution using the resolution text, then PATCHes `status.id=6`, and reads the ticket to verify closure. Irreversible: a reopen cannot undo the permanent solution. The selected GLPI profile's lifecycle rules must allow resolution and closure. A failure after solution creation can leave the ticket resolved; reconcile before retrying.

Team actors (requester, assignee and assignment group) require separate Team resources. Their linking and updates are deliberately outside this package's supported subset: non-empty create inputs and any update inputs are rejected rather than silently ignored. `assets` linking is likewise rejected. Those fields are not mapped from invented flat attributes. Change/Problem workflows, legacy `apirest.php`, OAuth authorization-code/refresh grants, SLAs, attachments, task execution, ticket validation, approvals, and portals are not covered. Visibility in the dataset follows the OAuth user's actual GLPI rights.

## Offline verification / 离线验收

`tests/cases/contracts.yaml` covers authentication, read/probe, RSQL, native priority/status preservation, create/verify/delete, update/verify/snapshot rollback, private followups, solution/close, and unsupported input rejection. The independent strict mock additionally rejects missing credentials/fields, unauthorized entity/profile selection, invalid priorities, unknown query fields, and direct closure before resolution. No real-instance compatibility is claimed.

## 实验室验证 / Laboratory verification

GLPI 11.0.11：只读 6 项及四项写能力通过实验室验证；使用高权限 profile，未验证普通 profile。

GLPI 11.0.11: six readonly cases and all four write bindings passed laboratory verification; ordinary profiles remain unverified.

四项写能力均通过 plan/apply/verify；创建与更新补偿通过，评论和关闭不可逆。新增 followups.list 以发现评论 ID，再验证详情读取。创建补偿是软删除，回收站记录可能保留。未新增或修改已有账号、OAuth 客户端或全局配置。

D40 binding evidence is in `tests/lab/report-11.0.11.json`. Cleanup soft-deletes created tickets; comments and close are irreversible. Permission behavior for ordinary profiles and earlier patches is not verified.
