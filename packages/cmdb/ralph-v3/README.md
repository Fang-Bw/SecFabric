# Ralph NG 3.x

Ralph 数据中心资产、虚拟机、云主机、IP 台账与业务服务的只读 CMDB 包。认证仅使用 `Authorization: Token`，API 版本为 `Accept: application/json; version=v1`。包不获取令牌、不保存密码、不包含写操作。

## 核对版本与官方来源

2026-10-28 核对 Ralph `ng` 分支提交 `39d1d45f8cd3d987b9adbdfdf22dfe15da921fad`，该提交声明版本 `3.0.0`。实验室为当日拉取的 `allegro/ralph:latest`；无法从这些只读 API 确认镜像摘要或精确构建提交，因此证据版本标为 `3.0.0-ng-20261028`，不声称验证全部 3.x 发行版。

所有字段来源均为 `vendor-docs`。源码仅用于核对接口事实；本包、夹具和 mock 均独立编写。

| 操作 / 数据集 | 路径 | 字段事实来源 |
| --- | --- | --- |
| `dc.list` / `dc`（asset/host） | `/api/data-center-assets/` | [DataCenterAssetSerializer](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/src/ralph/data_center/api/serializers.py) |
| `vm.list` / `vm`（asset/host） | `/api/virtual-servers/` | [VirtualServerSerializer](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/src/ralph/virtual/api.py) |
| `cloud.list` / `cloud`（asset/host） | `/api/cloud-hosts/` | [CloudHostSerializer](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/src/ralph/virtual/api.py) |
| `ips.list` / `ips`（asset/ip_address） | `/api/ipaddresses/` | [IPAddressSerializer](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/src/ralph/networks/api.py) |
| `services.list` / `services`（asset/business） | `/api/services/` | [ServiceSerializer / ServiceEnvironmentSimpleSerializer / NetworkComponentSerializerMixin](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/src/ralph/assets/api/serializers.py) |
| `environments.list`（lookup 辅助） | `/api/services-environments/` | [路由](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/src/ralph/assets/api/routers.py)、同上序列化器 |

认证与过滤见 [官方 API 文档](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/docs/user/api.md)；分页见 [REST 设置](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/src/ralph/settings/base.py)，排序见 [RalphAPIViewSet](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/src/ralph/api/viewsets.py)。每页 `limit=100`、`offset` 递增、`ordering=id`，每操作最多 50 页；不跟随响应 URL。

## 字段与归属规则

- 主机 `ci_id` 为 `datacenterasset:<id>` / `virtualserver:<id>` / `cloudhost:<id>`，避免类型混淆；IP 与服务使用 `ipaddress:<id>` / `service:<id>`。`ci_class` 为上述类名。
- 主机名来自 `hostname`，数据集的 `host_ip` 取 `ipaddresses` 第一个值；lookup 的 `ips` 保留全部地址并去重。没有地址时数据集 `host_ip` 为 null，lookup 的 `ips` 为空数组。
- 资产的 `service_env.service` / `environment` 是服务名和环境名字符串。业务服务数据集 `business_id` 取服务的数值 ID 转字符串；lookup 通过资产 `service_env.id` → 服务环境 `service.id` → 服务 ID 补齐 `business_id` 与负责组，不凭同名服务猜测关系。
- `owner` 为全部技术负责人的 `username` 去重后以逗号连接；没有技术负责人时使用全部业务负责人。两种角色都保留在 `contacts`（`id`、`name`、`role=technical/business`）中。同一个用户可以保留两个角色。不会把业务负责人覆盖到技术负责人之上。
- `owner_group` 只取服务的 `support_team.name`。资产列表中的简要服务环境不包含团队，因此主机数据集不伪造该字段，lookup 通过服务补齐。无团队时 lookup 返回空字符串。
- 用户简要序列化器只有 ID、用户名、姓名：[官方定义](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/src/ralph/accounts/api_simple.py)。本包不请求完整用户目录，不映射 email、电话、department 或 criticality，不把 cost_center / business_segment 当作部门。
- `event_time` 始终为采集时刻。`created` / `modified` 仅在自带 `Z` 或明确偏移时映射到 `first_seen` / `updated_time`；无时区时间保留于 raw，标准时间字段为 null，避免猜测时区。
- 只映射内置字段，自定义字段不提升为标准字段，保留在 raw。云主机输出使用明确字段白名单，保留 `custom_fields`，排除整个 `cloudprovider`，包括可能携带连接凭据的 `client_config`；原始操作输出与 lookup 也遵守此限制。

`asset.lookup` 接受 IP、主机名或上述主机 CI ID，组合输入按 AND 匹配；同一 IP 的多个主机均返回。主机名向服务端下推，IP 与 CI ID 在分页取得三类主机后精确筛选，再读取服务环境与服务补齐归属。未分配 IP 不冒充主机。当前 SFP 没有动态按每个关联 ID 执行步骤，本包使用有界列表关联：大库存应检查 truncated、分页与超时限制，不能据空结果推断整库不存在。

`device.health` 与 probe 读取服务列表，空列表也可证明认证和 API 可达。API 不提供已核实的运行版本字段，health 的 `version` 留空，不伪造产品版本。

## 最小只读权限

使用独立 API 用户的个人令牌，设置 `is_staff=true`、`is_superuser=false`（Ralph API 会拒绝没有 staff 标记的普通用户），仅授予 data center asset、virtual server、cloud host、IP address、service、service environment 及所需关联对象的查看权限，并授予归属字段的查看范围。不要授予新增、修改、删除、transition、扫描或同步权限。对象/字段 ACL 会缩小可见范围。

[权限实现](https://github.com/allegro/ralph/blob/39d1d45f8cd3d987b9adbdfdf22dfe15da921fad/src/ralph/lib/permissions/api.py) 支持 `view_*`；部署管理员需核对具体模型与字段 ACL。实验室使用提供的令牌验证功能，没有创建或修改只读账号，最小权限账号组合仍待独立部署验收。配置文件遵循 [live testing](../../../docs/live-testing.md)，只在本机保存 `SF_CONFIG_BASE_URL` 与 `SF_SECRET_TOKEN`，权限 0600。

## 实验室结果与差异

只读套件覆盖 probe、五个数据集、全部六个操作、health，以及按 IP / 主机名 / CI ID 的 lookup。对应无具体值报告见 `tests/live/report-3.0.0-ng-20261028.json`；实际通过项以该报告为准。

- 正确路由是 **`services-environments`**。旧文档示例中的单数 `service-environments` 返回 404。
- 文档示例把 `service_env` 展开为嵌套服务/环境对象；实际主机端点返回简要字符串，需通过服务环境列表补齐服务 ID。
- 实例时间戳没有时区，不能直接归一化为标准时间。
- 实例 `fields` 稀疏选择还会作用于嵌套负责人列表，导致 username 丢失。本包不使用该参数，云供应商配置在响应映射阶段排除。
- 已建立 `secfabric-lab-` 合成主机、虚拟机、云主机、服务/环境、团队和 IP 关联，保留供复验。用户接口禁止 POST，且本轮禁止账号变更；合成服务的业务/技术负责人均只引用既有用户，没有新建或修改用户，身份不进入本包或报告。

## 范围与验证

未覆盖后勤资产、网络拓扑、任意自定义模型、NAT、资产写入、transition、云同步与账号管理。只查询三类主机；服务或 IP 的 CI ID 不能用于主机 lookup。多 IP 的数据集只展示首地址，完整数组在 raw / lookup 中。

```sh
secfabric pkg validate packages/cmdb/ralph-v3
secfabric pkg test packages/cmdb/ralph-v3
GOTOOLCHAIN=local go test ./internal/mock/vendors/cmdb/ralph
```

严格 mock 使用原创合成数据，校验 Token、API 版本、方法、尾斜杠、分页及过滤参数。离线用例与运行时测试覆盖字段归一化、缺时区时间、空关系、负责人回退、选择器交集、多候选、分页、认证拒绝、旧路径拒绝及云配置排除。没有新增依赖；本包许可证 Apache-2.0。
