# 蓝鲸 ITSM 经典 API / BlueKing ITSM classic API

本包按 TencentBlueKing/bk-itsm `develop` 中经典 2.x API 文档核对（2026-10-19），不包含 ITSM V4。验证等级为 `vendor-docs`：独立编写的 mock 和离线用例，不代表真实实例兼容性验收。

## Connection / 连接

`base_url` 为网关 origin，资源固定在经典组件前缀 `/api/c/compapi/v2/itsm`。其他资源发布路径尚未覆盖。认证使用与 CMDB 包相同的 `X-Bkapi-Authorization` JSON 头：`bk_app_code`、加密保存的 `bk_app_secret`、`bk_username`。需要 API 授权及对应服务的提单/读取/撤单权限；不接受直接连接 SaaS 的替代认证。

每个连接指定 `service_id`、`ticket_type`（默认 service_request）、`title_key`（默认 title）、`description_key`、`priority_key`。`priority_p1`–`priority_p4` 默认为字符串 1–4，需与实际表单选项对应且互不相同。`assets_key` 可选：关联资产写成 JSON 字符串数组，目标表单须为接受该文本的字段；不推断 CMDB 实体关系。标题、描述、优先级和资产 key 不得重复。probe 查询服务详情并检查映射 key 是否存在；创建时再次检查服务类型和映射。复杂表单及其他必填字段未覆盖。

列表时间没有时区信息；`timezone_offset` 默认 +08:00，部署方必须按服务所在时区配置。`event_time` 为采集时刻；`create_at` / `update_at` 转换为 created_time / updated_time。没有将无时区文本伪装成 UTC。当前版本采用本地精确过滤，不使用文档中方向说明相互矛盾的 create_at 范围参数。

## Capabilities / 能力

- `ticket.create`：服务表单建单，读取详情验证标题、描述与优先级，返回稳定单号作为 ticket_id/number（详情与操作 API 以 sn 定位），原生数值 ID 保留在 raw。reason 由平台审计；撤销备注使用同一原因。
- 创建回滚：只撤销本次返回的 sn，使用 WITHDRAW；已撤销时跳过，可重复调用。它是补偿撤单，不删除原有记录。外部流程已经结束或操作者不具备撤单权限时会失败，不能保证任意时刻恢复。
- `ticket.read`：单号、标题、状态、请求人、配置的优先级字段及 raw。
- 不绑定 `ticket.comment`：经典文档的评价信息不构成有稳定 comment_id 的追加评论协议。
- 不绑定 `ticket.update`：节点处理/转单不能等同通用优先级与分配快照恢复。
- 不绑定 `ticket.close`：TERMINATE 表示终止，不能宣称为解决后关闭；不自动审批节点。

建单的 assignee、assignment_group、category、external_ref 非空时明确拒绝。requester 可指定原生 creator；调用账号必须有代提及相应撤单权限。类型与配置服务一致：event→incident、request→service_request、change→change、question→problem。

## Dataset / 状态与优先级

`incident-tickets` 使用 `get_tickets` 的 page/page_size/count/total_page，读取原生分页后按 service_id 筛选。API 没有文档支持的服务过滤参数，因此单次连接可能遍历授权范围内其他服务，但只返回本服务记录。每页 100 条、最多 50 页 / 5,000 行；命中限制时按平台报告截断。

| 原生单据状态 | 标准状态 |
| --- | --- |
| RUNNING | in_progress |
| FINISHED | closed |
| SUSPENDED | pending |
| TERMINATED、REVOKED | canceled |
| 其他 | 不填标准值，保留 status_raw |

原生优先级不是固定字段：详情从 `fields` 中按 `priority_key` 查找，值通过配置的 p1–p4 选项逆向映射；未知值保留 priority_raw。列表文档不返回 fields，因此数据集不编造优先级、处理人或关联资产字段。end_at 只表示流程结束，不映射为解决时间。

## Sources / 官方事实来源

- [接口入口和方法](https://github.com/TencentBlueKing/bk-itsm/blob/develop/docs/itsm_bkapi/ee/itsm.yaml)
- [建单](https://github.com/TencentBlueKing/bk-itsm/blob/develop/docs/itsm_bkapi/apidocs/zh_hans/create_ticket.md)、[详情](https://github.com/TencentBlueKing/bk-itsm/blob/develop/docs/itsm_bkapi/apidocs/zh_hans/get_ticket_info.md)、[列表](https://github.com/TencentBlueKing/bk-itsm/blob/develop/docs/itsm_bkapi/apidocs/zh_hans/get_tickets.md)
- [操作](https://github.com/TencentBlueKing/bk-itsm/blob/develop/docs/itsm_bkapi/apidocs/zh_hans/operate_ticket.md)、[单据状态](https://github.com/TencentBlueKing/bk-itsm/blob/develop/docs/itsm_bkapi/apidocs/zh_hans/get_ticket_status.md)、[服务表单](https://github.com/TencentBlueKing/bk-itsm/blob/develop/docs/itsm_bkapi/apidocs/zh_hans/get_service_detail.md)
- [网关认证头](https://github.com/TencentBlueKing/blueking-apigateway/issues/325)

所有包定义、说明及夹具为本项目自写，厂商材料仅用于接口事实核对；没有复制厂商文件或文档段落。

## 实验室验证 / Laboratory verification

本轮未部署蓝鲸 ITSM，创建及回滚未执行；保持厂商文档级。

BlueKing ITSM is not deployed in this laboratory; create and rollback unexecuted; vendor-documentation evidence only.

`docs/catalog/lab-verification.*` 明确列出未执行原因；没有产品版本或可提升的写证据。蓝鲸 CMDB 的部分验证不能替代 ITSM 验证。

No runtime or write evidence is claimed for this package; CMDB results do not establish ITSM compatibility.
