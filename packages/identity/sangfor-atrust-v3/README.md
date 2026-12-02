# 深信服 aTrust 3 / Sangfor aTrust 3

包版本 / Package: `1.0.9` · 产品版本 / Firmware: `3`

aTrust v3 提供用户、终端、在线状态和身份配置检索。配置 app_id 与 app_secret，lang 默认 zh-CN；请求以 HMAC-SHA256 签名。

aTrust v3 exposes user, endpoint, online-presence and identity-configuration queries. Configure app_id and app_secret; lang defaults to zh-CN. Requests use HMAC-SHA256.

八个数据集均为采集快照，不推断设备事件时间。GET 分页位于 query，POST 分页位于 body，均用 pageIndex/pageSize。不把在线账户状态当作设备健康；未定义 CPU、审计或登录事件映射。会话下线不可撤回，需要显式确认接口和目标账户。

All eight datasets are collection snapshots. GET and POST pagination use pageIndex/pageSize in query and body respectively. Online presence is not appliance health; CPU, audit and login-event mappings are absent. Session termination is irreversible and requires explicit interface and target confirmation.

提供 96 个操作、8 个数据集、7 个能力绑定。 / 96 operations, 8 datasets, 7 capability bindings.

| 数据集 / Dataset |
| --- |
| `asset-account` |
| `asset-host` |
| `asset-online-account` |
| `config-group` |
| `config-resource` |
| `config-resource-group` |
| `config-role` |
| `config-user-directory` |

| 能力 / Capability |
| --- |
| `identity.session.kickout` |
| `x-sangfor.device_details.read` |
| `x-sangfor.directory_details.read` |
| `x-sangfor.group_details.read` |
| `x-sangfor.resource_details.read` |
| `x-sangfor.role_details.read` |
| `x-sangfor.user_details.read` |

离线用例和自有 mock 验证协议行为，未做设备实测。实际参考运行及差异见 `tests/parity/report.json`（如提供）。
Offline fixtures and independent mocks exercise protocol behavior. There is no appliance certification. See `tests/parity/report.json`, when supplied, for actual reference results.

```sh
secfabric pkg validate packages/identity/sangfor-atrust-v3
secfabric pkg test packages/identity/sangfor-atrust-v3
```

接口来源坐标 / Interface evidence:

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/sangfor_atrust_v3`

- sourceRef: `octobus@fe5f59b:services/sangfor__atrust-openapi_v3`

## R19b 手册修正 / Manual corrections

连接表单的 `directory_domain` 默认 `local`，表示本地用户目录的唯一标识。用户、组织、角色三个列表每次只查询这个目录；外部目录请填设备提供的唯一标识（不带 `@`）。对应三个详情能力可用可选输入 `directoryDomain` 覆盖连接设置。不做跨目录枚举，也不保证单目录结果代表全设备所有账号。目录列表显式发送 `isPage=1`，记录取 `data.data`，用 `count` 和末页长度终止分页；缺失 `count` 明确报错，避免将未知总数当作零而静默漏页。

`directory_domain` defaults to `local`, the built-in directory identifier. User, group and role inventories query one configured directory; use the appliance's external directory identifier without `@` for another directory. Their detail capabilities accept an optional `directoryDomain` override. Multi-directory enumeration is outside this release. Directory-list paging explicitly requests `isPage=1`, reads `data.data`, and stops at `count` or a short page. A missing `count` fails explicitly instead of silently assuming an empty inventory.

终端名称来自 `deviceName`，`os` 映射到 `os_type`，`onlineStatus=1` 映射到 `online=true`，`externalId` 保存在 `x-sangfor.external_id`。终端详情能力保留输入名 `id` 兼容已安装版本，其值必须是列表中的 `externalId`；原始 `endpoint.get` 输入名为 `externalId`。两者实际均发送 `externalId`，本轮不提供 `mac` 查询。采集时间仍为 `event_time`，不使用 `lastActiveTime` 冒充采集时间。

Endpoint records map `deviceName`, `os`, and `onlineStatus` to `host_name`, `os_type`, and `online`. `x-sangfor.external_id` supplies the external identifier for endpoint details. The capability retains its public input name `id` for installed-version compatibility; the raw operation takes `externalId`. Both send `externalId` on the wire. MAC selectors are not supported. State `event_time` remains collection time.

在线账号的 `account_id` 来自 `userId`；`x-sangfor.session_id` 和原始记录保留会话 `id`。踢出接受账号 ID、会话 ID 或名称，必须唯一匹配一个会话才执行，向 `idList` 发送会话 ID。同一账号存在多个会话时须明确选择会话 ID；操作仍不可逆、L2、无 TTL 和回滚。

Online `account_id` comes from `userId`, while `x-sangfor.session_id` retains the session `id`. Kickout resolves an account ID, session ID, or name to exactly one session and sends its session ID in `idList`. Select a session ID when an account has multiple sessions. Termination remains irreversible L2 with no TTL or rollback.

字段依据：R18 `CN-SF-userlist/grouplist/rolelist/userget/groupget/roleget/directorylist/devicelist/deviceget/online/kick`。已核对映射标为 `vendor-docs`；资源等其余映射保持原来源，包级验证等级保持不变。历史 parity 报告未复跑，不代表本补丁手册差异已通过参考等价比对。

Field evidence uses the listed R18 official sources. Reviewed mappings use `vendor-docs`; other mappings and the package verification grade retain their prior evidence. Historical parity reports have not been rerun for this patch.
