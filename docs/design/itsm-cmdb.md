# secfabric CMDB 与工单（ITSM）对接设计

> 日期：2026-10-18。决策记录见 `secfabric-design.md` §18 的 D36（CMDB：asset 扩展与 `asset.lookup`）、D37（工单能力与协作类写能力）、D38（派单规则引擎）。
>
> 实施轮次：R21（CMDB）、R22a / R22b（工单能力与 ITSM 包）、R23（派单规则引擎与 L2 审批联动工单）。
>
> 约束：只依据官方公开文档；对方许可证不影响我方（只调用其 API，不引入代码）；新包 mock 按官方文档自写，字段来源标为 `vendor-docs`。

# 第一部分：CMDB

### 0. 结论

1. **CMDB 在 secfabric 里的用途是「资产归属」**：IP / 主机 → 责任人、团队、业务系统、部门、环境、重要性。它服务三件事：
   - 派单路由（第二部分）
   - 暴露面叠加责任人（暴露面路径（暂缓））
   - 告警研判上下文

   后续还可以和已接入的安全设备比对，找出未接入清单（企业需求汇总 B5）。
2. **选型**：
   - 优先国内开源事实标准：**蓝鲸 CMDB**
   - 另调研「大厂 + 头部开源」综合 Top 3：**ServiceNow CMDB、NetBox、iTop**
   - 后续候选：BMC Helix CMDB（随第二部分的 BMC 包）、Jira Service Management Assets（随 Jira 包）、优维 EasyCMDB（需公开或社区提供接口文档）、i-doit、CMDBuild
3. **落地方式**：
   - 数据：asset 种类新增「业务」「IP 台账」两个子类型，以及归属类标准字段。
   - 能力：新增只读标准能力 `asset.lookup`，按 IP / 主机名查询归属，任何 CMDB 包都可以绑定。派单和后续的暴露面只依赖这一个能力，不依赖具体厂商。
4. **数据走 API 模式**：采集入库维持 D21，暂缓。CMDB 数据通过联邦实时检索和 `asset.lookup` 实时查询。
5. **验证**：
   - 本期：按官方文档自写 mock 和离线用例，字段来源标为 vendor-docs。
   - 可选：NetBox、iTop 可通过本地 Docker 自建实验室实例，ServiceNow 有个人开发者实例（PDI），用于真实实例验证。

### 1. 调研

#### 1.1 选型口径

| 维度 | 说明 |
|---|---|
| 市场地位 | 国际：Gartner ITSM 魔力象限 2026 领导者（ServiceNow、Atlassian、BMC Helix、Freshworks）。国内：金融、运营商的实际部署 |
| 开源热度 | GitHub 星数、社区活跃度、许可证（只调用对方 API，不引入代码，对方许可证不影响我方） |
| API 可用性 | **官方文档公开、可匿名读取**（R18 规则），版本可对应 |
| 安全场景契合 | 是否有主机 / IP / 业务 / 责任人 / NAT 等安全运营需要的对象 |
| 可验证 | 能否自建实例做真实验证 |

#### 1.2 候选全景

| 产品 | 类型 | 地位 | API | 公开文档 | 安全场景契合 |
|---|---|---|---|---|---|
| **ServiceNow CMDB** | 商业（大厂） | 全球 CMDB / ITSM 第一，Gartner 连续领导者 | Table API、CMDB Instance API、IRE | 开发者文档公开 | 高：CI 类完整，有 owned_by / support_group / 业务服务 / 关系 |
| BMC Helix CMDB | 商业（大厂） | ITSM 领导者（第 10 次），金融电信存量多 | CMDB REST API | 公开（docs.bmc.com） | 高 |
| Jira Service Management Assets | 商业（大厂） | Atlassian，ITSM 领导者 | Assets REST（Cloud / DC 不同） | 公开 | 中：对象模型完全自定义 |
| **蓝鲸 CMDB（bk-cmdb）** | 开源（腾讯，MIT）＋嘉为商业版 | 国内最主流的开源 CMDB，政企、游戏、互联网大量使用 | APIGW / ESB | GitHub `docs/apidoc` 公开 | 高：业务-集群-模块-主机拓扑，主机有主备维护人，业务有运维 / 开发 / 测试负责人 |
| 优维 EasyCMDB | 商业（国内） | 原需求客户在用；金融案例多 | 未见公开 API 手册 | 否 | 高，但需要客户文档 |
| **NetBox** | 开源（Apache-2.0） | 开源 CMDB / IPAM 第一（约 21.7k 星），网络自动化事实标准 | REST + GraphQL，OpenAPI | 公开 | 高：设备、虚拟机、IP（含 **NAT 内外映射**）、网段、租户、联系人 |
| **iTop** | 开源（AGPL）＋商业版 | 开源 ITIL CMDB + ITSM 一体，欧洲中小企业广泛使用 | REST / JSON 1.3 | 公开 | 高：服务器、虚拟机、应用方案、业务流程、联系人；**同时覆盖工单** |
| i-doit / CMDBuild | 开源（AGPL） | 文档型 / 高度可定制 | JSON-RPC / REST | 公开 | 中：部署和定制成本高 |
| GLPI（资产） / Snipe-IT | 开源 | 偏资产台账 | REST | 公开 | 中（GLPI 在第二部分作为工单入选） |

#### 1.3 选型结论

| 序号 | 产品 | 入选理由 |
|---|---|---|
| 优先 | **蓝鲸 CMDB** | 国内开源事实标准；商业版在政企信创场景常见 |
| Top 1 | **ServiceNow CMDB** | 大厂第一，外企和大型金融集团常用；与第二部分的 ServiceNow 工单在同一平台 |
| Top 2 | **NetBox** | 开源第一，网络与 IP 台账最强；IP 的 NAT 内外映射可以直接用于暴露面（`config-model.md`） |
| Top 3 | **iTop** | 开源 CMDB + ITSM 一体，一个产品同时验证 CMDB 和工单两条线；可以自建验证 |

没有入选 Top 3 的大厂 CMDB（BMC Helix、Jira Assets）分别随第二部分中对应工单包的第二期补充。优维待公开或社区提供接口文档。

**补充（R25）**：蓝鲸完整验证需要整套蓝鲸基础平台（APIGW），实验室只能做 API 层部分验证。为此补充可以自建验证的开源 CMDB：

| 产品 | 入选理由 |
|---|---|
| **维易 CMDB**（veops） | 国内开源，模型与关系可自定义，内置 IPAM / DCIM，贴近「业务归属」用法；REST + `_key` / `_secret` sha1 签名；docker compose 一键部署 |
| **Ralph**（Allegro） | Apache-2.0，数据中心资产 + CMDB；服务带业务负责人 / 技术负责人，环境与 IP 一等对象；REST + Token |

GLPI 资产（R25c）评估后不做：GLPI 11 高层 API v2 没有暴露 IP 关联（NetworkPort 只有 schema 无路由，没有 NetworkName / IPAddress），只能按主机名 / CI 查询，而按 IP 查询归属是 `asset.lookup` 的主要用途；维易与 Ralph 已覆盖按 IP 查询。

评估过但不选：Nautobot（与 NetBox 重叠）、Snipe-IT（面向终端与许可证，IP 非标准字段）、微众 WeCMDB（活跃度低、依附 WeCube）、RackTables（无正式 REST API）；JumpServer、Spug 是堡垒机 / 运维平台而非 CMDB。

### 2. 各产品对接要点

字段名以各产品对应版本的官方文档为准。实现时逐字段记录来源（D26），文档里没有的字段不映射。

#### 2.1 蓝鲸 CMDB（3.x）

| 项 | 要点 |
|---|---|
| 版本线 | 3.10+（社区版 / 嘉为商业版）。新版走蓝鲸 API 网关（APIGW），旧版走 ESB `/api/c/compapi/v2/cc/{接口名}/`。**两者入口与认证位置不同，按两条版本线处理**：本期先做 APIGW，ESB 作为第二期 |
| 认证 | APIGW：请求头 `X-Bkapi-Authorization`，值为包含 `bk_app_code` / `bk_app_secret` / `bk_username` 的 JSON。ESB：同样三个参数放在请求体 |
| 核心接口 | 业务 `search_business`；拓扑 `search_set` / `search_module`；业务下主机 `list_biz_hosts`（分页 start / limit，单页上限 500；`host_property_filter` 规则过滤）；主机拓扑 `find_host_topo_relation`；资源池主机 `list_hosts_without_biz` |
| 关键字段 | 主机：`bk_host_id`、`bk_host_innerip`、`bk_host_outerip`、`bk_host_name`、`bk_os_type` / `bk_os_name`、`operator`（主维护人）、`bk_bak_operator`（备份维护人）、`bk_cloud_id`（管控区域）<br>业务：`bk_biz_id`、`bk_biz_name`、`bk_biz_maintainer`（运维）、`bk_biz_developer`、`bk_biz_productor` |
| 注意 | 字段可由用户扩展（自定义属性），包只映射内置字段，扩展字段保留在原始记录；多管控区域下内网 IP 可能重复，按 `bk_cloud_id` + IP 定位 |
| 文档 | `github.com/TencentBlueKing/bk-cmdb` → `docs/apidoc/`（apigw / cc 两个目录） |

#### 2.2 ServiceNow CMDB

| 项 | 要点 |
|---|---|
| 版本线 | Table API 在各版本间稳定（Yokohama / Zurich / Australia，当前为 2026-05 GA 的 Australia）；包按「Table API v1」声明，README 注明已核对的版本 |
| 认证 | Basic；或 OAuth 2.0（`/oauth_token.do`，password / client_credentials 授权），用会话认证策略获取并刷新 token |
| 核心接口 | `GET /api/now/table/{table}`，参数 `sysparm_query`（编码查询，配 `ORDERBY` 保证分页稳定）、`sysparm_fields`、`sysparm_limit`、`sysparm_offset`、`sysparm_display_value`；响应头 `Link` 提供下一页。关系用 `cmdb_rel_ci` |
| 主要表 | `cmdb_ci_server` 及子类（`cmdb_ci_linux_server`、`cmdb_ci_win_server`）、`cmdb_ci_vm_instance`、`cmdb_ci_service` / `cmdb_ci_business_app`（业务）、`sys_user_group`（支持组）、`cmn_department` |
| 关键字段 | `sys_id`、`name`、`ip_address`、`fqdn`、`os` / `os_version`、`owned_by`、`managed_by`、`assigned_to`、`support_group`、`department`、`location`、`operational_status`、`sys_updated_on`；业务服务的重要性字段（ServiceNow 原字段名拼写为 `busines_criticality`，以文档为准） |
| 注意 | 引用字段默认返回 sys_id 和链接，用 `sysparm_display_value=all` 同时取显示值；实例有限流（HTTP 429），按 `Retry-After` 退避 |
| 文档 | ServiceNow 开发者文档 REST API Reference：Table API、CMDB Instance API |

#### 2.3 NetBox（4.x）

| 项 | 要点 |
|---|---|
| 版本线 | 4.x。令牌：4.5 引入 v2 令牌，请求头为 `Authorization: Bearer nbt_<key>.<token>`；v1 令牌为 `Authorization: Token <token>`，4.7 起移除。**包同时支持两种写法**，按令牌前缀选择 |
| 核心接口 | `/api/dcim/devices/`、`/api/virtualization/virtual-machines/`、`/api/ipam/ip-addresses/`、`/api/ipam/prefixes/`、`/api/tenancy/tenants/`、`/api/tenancy/contact-assignments/`；`limit` / `offset` 分页，响应带 `next` 和 `count`；`/api/status/` 可用作 probe |
| 关键字段 | 设备 / 虚拟机：`name`、`role`、`site`、`tenant`、`platform`、`primary_ip4` / `primary_ip6`、`status`<br>IP：`address`（CIDR 形式）、`vrf`、`tenant`、`status`、`role`、`assigned_object`、`dns_name`、**`nat_inside` / `nat_outside`**<br>联系人分配：`object_type` / `object_id`、`contact`、`role` |
| 注意 | 简要模式（brief）不含 NAT 字段，取 IP 时用完整序列化；同一 IP 可能在不同 VRF 中重复 |
| 文档 | `netboxlabs.com/docs/netbox/`（REST API Overview、IP Addresses 模型）；实例自带 `/api/schema/` |

#### 2.4 iTop（3.x）

| 项 | 要点 |
|---|---|
| 版本线 | 3.1+（REST / JSON 接口版本 1.3）。iTop 也是第二部分的工单产品，CMDB 与工单分成两个包，用同一套连接配置 |
| 认证 | `auth_user` / `auth_pwd` 或 HTTP Basic；3.1+ 支持令牌（请求头 `Auth-Token` 或参数 `auth_token`，需开启 `rest-token`） |
| 调用方式 | `POST /webservices/rest.php?version=1.3`，表单字段 `json_data` 承载操作。查询用 `core/get`，`key` 为 OQL（如 `SELECT Server WHERE managementip = '10.1.1.10'`），`output_fields` 指定字段 |
| 主要类 | `Server`、`VirtualMachine`、`ApplicationSolution`（应用方案）、`BusinessProcess`、`Organization`、`Person`、`Team`、`lnkContactToFunctionalCI` |
| 关键字段 | `name`、`org_id` / `org_name`、`managementip`、`osfamily_name`、`business_criticity`（iTop 原字段名，high / medium / low）、`move2production`、`contacts_list` |
| 注意 | 数据模型可扩展；`core/get` 的分页能力以 1.3 文档为准，不支持时按组织 / 类别分片 |
| 文档 | `itophub.io/wiki` → REST/JSON services；Authentication by Token |

### 3. 在 secfabric 中的落地设计

#### 3.1 数据种类扩展（asset）

| 项 | 内容 |
|---|---|
| 新增子类型 | `business`（业务系统 / 应用服务）、`ip_address`（IP 台账）；主机继续用已有的 `host` |
| 新增标准字段 | `ci_id`、`ci_class`、`owner`（责任人）、`owner_group`（团队 / 支持组）、`department`、`business_name`、`business_id`、`environment`、`criticality`（critical / high / medium / low）、`location`、`contacts`（数组）、`nat_ip`（对应的公网 / NAT 地址） |
| 时间语义 | 状态类（D32）：`event_time` 为采集时刻；厂商更新时间映射到 `updated_time` |
| 枚举归一 | 各产品的重要性取值映射到四档，未知值保留原值并不填标准字段 |

#### 3.2 标准能力 `asset.lookup`（只读，L0）

```text
输入：ip | hostname | ci_id（至少一个）
输出：items[]，每项包含
      ci_id, ci_class, name, ips[],
      owner, owner_group, department,
      business_name, environment, criticality,
      contacts[], raw
```

- 派单（第二部分）用它取「资产归属」，暴露面（暴露面路径（暂缓））用它叠加责任人。调用方只认这个能力，不关心背后是哪家 CMDB。
- 各包用多步绑定实现：
  - 蓝鲸：`list_biz_hosts` 按 IP 过滤，再取业务负责人
  - ServiceNow：`ip_address=` 查询，引用字段取显示值
  - NetBox：IP → 分配对象（设备 / 虚拟机）→ 租户和联系人
  - iTop：OQL 按 `managementip` 查询
- 有多台 CMDB 时，按设备标签或优先级选择，结果附带来源设备。

#### 3.3 包与目录

| 项 | 内容 |
|---|---|
| 目录 | 新建分类目录 `packages/cmdb/` |
| 目录分组 | 新增第 6 组「运维与流程（CMDB / ITSM）」（id `operations`），排在「开源与通用数据源」之后、「公共情报服务」之前，工单包同组 |
| 包 | `blueking-cmdb-v3`、`servicenow-cmdb`、`netbox-v4`、`itop-cmdb-v3` |
| 每个包交付 | asset 种类数据集（host / business / ip_address，按产品实际支持）、`asset.lookup` 绑定、`device.health`、probe、离线用例、自写 mock、README（核对过的版本、未覆盖范围、自定义字段的处理方式） |
| 凭据 | 只读账号；README 写明最小权限 |

#### 3.4 与其他事项的关系

| 事项 | 关系 |
|---|---|
| 第二部分 派单规则 | 规则条件可以引用 `asset.*` 归属字段，由 `asset.lookup` 实时补齐 |
| 配置归一化（`config-model.md`） | NetBox 的 IP NAT 映射可以作为 `config/nat` 数据来源之一 |
| 暴露面路径（暂缓） 暴露面 | 路径拼接完成后，用 `asset.lookup` 叠加责任人 |
| 采集入库（暂缓） 采集入库 | 维持 D21；未来入库后可做 CMDB 与安全设备资产比对（未接入清单） |

### 4. 实施（R21）

| 内容 | 验收 |
|---|---|
| asset 子类型与字段扩展；`asset.lookup` 字典定义 | 字典测试；数据种类文档自动生成无漂移 |
| 4 个 CMDB 包 + mock + 离线用例 | 每包 `pkg test` 全过；mock 审计与数据源验收纳入新包，0 个未解释失败 |
| 目录新分组与厂商元数据 | 目录页按新分组显示；厂商名按「中文（英文）」规范 |
| `asset.lookup` 端到端 | 数据源验收中对每个 CMDB 包按 IP 查询返回归属字段 |

可选：NetBox / iTop 本地 Docker 实验室实例、ServiceNow PDI 的真实实例验证，通过后验证等级标为 `device`。

### 5. 风险

| 风险 | 应对 |
|---|---|
| 字段高度可定制（ServiceNow、蓝鲸自定义属性、iTop 数据模型扩展） | 只映射内置字段；扩展字段保留在原始记录；连接配置允许指定「责任人字段」等少量覆盖项（后续） |
| 版本线差异（蓝鲸 ESB / APIGW、NetBox v1 / v2 令牌） | 按版本线分包或在 connector 内按配置切换，README 写明 |
| 数据量大、限流 | 分页上限、检索截断显式标注；遵守 429 / Retry-After |
| 多管控区域、多 VRF 下 IP 重复 | 查询结果返回全部候选，附带区域 / VRF，调用方据此选择 |

### 6. 来源

- Gartner ITSM 魔力象限 2026 领导者：[itsm.tools 解读](https://itsm.tools/the-2026-gartner-magic-quadrant-for-it-service-management-platforms-what-changed-between-2022-and-2026/)、[Atlassian](https://www.atlassian.com/gartner/magic-quadrant-itsm-platforms)
- 蓝鲸 CMDB：[GitHub](https://github.com/TencentBlueKing/bk-cmdb)（`docs/apidoc`）、[BKDocs 集成案例](https://github.com/TencentBlueKing/BKDocs/blob/master/ZH/6.0/%E9%85%8D%E7%BD%AE%E5%B9%B3%E5%8F%B0/%E4%BA%A7%E5%93%81%E7%99%BD%E7%9A%AE%E4%B9%A6/%E5%9C%BA%E6%99%AF%E6%A1%88%E4%BE%8B/CMDB_integration.md)
- ServiceNow：开发者文档 Table API / CMDB Instance API；[分页最佳实践 KB2296506](https://support.servicenow.com/kb?id=kb_article_view&sysparm_article=KB2296506)
- NetBox：[REST API Overview](https://netboxlabs.com/docs/netbox/integrations/rest-api/)、[v4.5 发布说明](https://netboxlabs.com/docs/netbox/release-notes/version-4.5)、[IP Addresses](https://netboxlabs.com/docs/netbox/models/ipam/ipaddress/)
- iTop：[REST/JSON services](https://www.itophub.io/wiki/page?id=latest%3Aadvancedtopics%3Arest_json)、[Authentication by Token](https://www.itophub.io/wiki/page?id=extensions%3Aauthent-token)
- 开源 CMDB 对比：[Faddom](https://faddom.com/top-9-open-source-cmdb-solutions-and-their-pros-cons/)、[NetBox 2 万星](https://netboxlabs.com/blog/netbox-community-hits-20000-github-stars/)
- 国内市场：IDC《2024 中国 IT 智能运维软件市场》（IOMP 约 7.9 亿元，无 CMDB 单独份额）；嘉为、优维公开资料

# 第二部分：工单（ITSM）

### 0. 结论

1. **选型**：
   - 首批重点：ServiceNow、Jira、禅道、蓝凌
   - 另调研「大厂 + 头部开源」综合 Top 3：**BMC Helix ITSM、GLPI、蓝鲸 ITSM**
   - iTop 作为第一部分已入选的 CMDB + ITSM 一体产品，顺带做工单包
   - **蓝凌没有官方公开的接口文档**（只有第三方转载），待具备合法接口说明后再补充
2. **平台增量**：
   - 激活预留的 incident（工单）数据种类
   - 新增 5 个工单标准能力：`ticket.create / comment / update / close / read`
   - 新增「协作类写能力」：工单、评论这类**不改变设备安全状态**的外部写操作，不受针对封禁目标的护栏约束，默认 L1，仍然必填 reason、受速率限制、幂等、审计。这是设计规则的加法式补充，记为D37
3. **派单规则引擎**沿用原文档的原则：「派不派、派给谁」由规则决定，不交给模型。
   - 规则条件复用检索的 FilterSpec，可以引用 CMDB 归属字段（第一部分的 `asset.lookup`）。
   - 动作是「在哪个 ITSM 建什么单、派给谁、优先级怎么映射」。
   - 配有防洪闸：时间窗上限、同类合并成评论、抑制窗口。
   - 每次派单都是一次受治理的变更，有审计、可撤销。
4. **L2 审批联动工单**：L2 变更进入待审批时，可以按规则在 ITSM 建变更单，并把审批和执行结果单向追加为评论。审批动作仍然在 secfabric 内完成；双向同步（工单双向同步（暂缓））不在本期。
5. **范围边界**：
   - 告警降噪聚合成事件（告警降噪聚合（暂缓））不在本期。派单的输入是单条事件，或上游调用方（SOC / SIEM / AI Agent）给出的已聚合事件。
   - 定时检索自动触发派单依赖采集入库（维持 D21），本期只做手动、OAPI、变更事件三种触发。

### 1. 调研

#### 1.1 候选全景

| 产品 | 类型 | 地位 | API / 认证 | 公开文档 | 备注 |
|---|---|---|---|---|---|
| **ServiceNow ITSM** | 商业（大厂） | 全球第一，Gartner 2026 领导者 | Table API；Basic / OAuth 2.0 | 公开 | 指定 |
| **Jira（Software / Service Management）** | 商业（大厂） | Atlassian，Gartner 2026 领导者 | Cloud REST v3（邮箱 + API Token、OAuth）；Data Center REST v2（个人访问令牌） | 公开 | 指定；Cloud 与 DC 分两条版本线 |
| **禅道** | 开源 + 商业（国内） | 国内研发管理普及率最高之一；有工单、Bug 模块 | RESTful v1（`/api.php/v1`，Token 头）；新版有 v2 | 公开（zentao.net 二次开发手册） | 指定 |
| **蓝凌 EKP** | 商业（国内 OA / 流程） | 国内大型政企 OA 头部 | RestService（后台配置访问策略，常见 Basic） | **无官方公开文档** | 指定；待客户提供接口说明 |
| **BMC Helix ITSM（Remedy）** | 商业（大厂） | Gartner 领导者（第 10 次），金融、电信存量大 | 平台 REST（JWT，`/api/arsys/v1/entry/{表单}`）；简化 REST（23.3+） | 公开（docs.bmc.com / docs.helixops.ai） | **Top 1** |
| Freshservice | 商业 SaaS | 2026 新晋领导者 | REST v2 | 公开 | 国内存量少，后续候选 |
| ManageEngine ServiceDesk Plus | 商业 | 挑战者，国内中小企业常见 | REST v3 | 公开 | 后续候选 |
| **GLPI** | 开源（GPL） | 开源 ITSM 用户量最大（欧洲、拉美、政府） | 11.x 高层 API v2（OAuth 2.0）；旧 `apirest.php`（会话令牌） | 公开 | **Top 2**；可以自建验证 |
| **蓝鲸 ITSM（bk-itsm）** | 开源（腾讯，MIT） | 与蓝鲸 CMDB 同生态，国内政企常见 | 蓝鲸 API 网关 / ESB | GitHub `docs/itsm_bkapi/apidocs` 公开 | **Top 3**；与第一部分蓝鲸 CMDB 配套 |
| iTop | 开源（AGPL） | 开源 CMDB + ITSM 一体 | REST / JSON 1.3 | 公开 | 随第一部分一并做工单包 |
| Zammad / Znuny（OTRS） | 开源 | 客服工单 / 传统 ITSM | REST / GenericInterface | 公开 | 后续候选 |
| 飞书 / 钉钉 / 企业微信审批 | SaaS | 国内常被当作轻量工单通道 | 开放平台 API | 公开 | 后续随通知中心（企业需求汇总 ST10）评估 |

#### 1.2 选型结论

| 序号 | 产品 | 入选理由 |
|---|---|---|
| 优先 | ServiceNow、Jira、禅道 | 主流工单系统，文档公开，可以直接接入 |
| 预留 | 蓝凌 EKP | **待具备公开/社区接口说明**，本期只预留 |
| Top 1 | **BMC Helix ITSM** | 大厂领导者中未被指定的一家；国内大型金融、电信大量存量 Remedy |
| Top 2 | **GLPI** | 开源 ITSM 第一；11.x 新 API 规范；可以自建实例做真实验证 |
| Top 3 | **蓝鲸 ITSM** | 大厂开源、国内适配好；与蓝鲸 CMDB 组成完整的国产开源组合 |
| 附带 | iTop | 第一部分已入选，工单部分边际成本低 |

### 2. 各产品对接要点

字段与取值以对应版本的官方文档为准，实现时逐字段记录来源（D26）。

#### 2.1 ServiceNow ITSM

| 项 | 要点 |
|---|---|
| 接口 | Table API：`incident`、`change_request`、`problem`、`sc_req_item`；创建 `POST`，更新 `PATCH /api/now/table/{表}/{sys_id}` |
| 认证 | 同第一部分（Basic / OAuth 2.0） |
| 关键字段 | `number`、`short_description`、`description`、`impact` / `urgency`（1–3，优先级由二者计算）、`priority`、`state`（新建 / 处理中 / 挂起 / 已解决 / 已关闭 / 已取消，数值以文档为准）、`assignment_group`、`assigned_to`、`caller_id`、`category`、`cmdb_ci`；评论写 `comments` / `work_notes`（日志字段，写入即追加） |
| 关闭 | 先解决（`close_code` + `close_notes`），再关闭；「撤销」对应「已取消」状态 |

#### 2.2 Jira（Cloud v3 / Data Center v2）

| 项 | Cloud | Data Center |
|---|---|---|
| 认证 | 邮箱 + API Token（Basic）；OAuth 2.0 | 个人访问令牌（Bearer） |
| 创建 / 更新 | `POST /rest/api/3/issue`、`PUT /rest/api/3/issue/{key}` | `/rest/api/2/issue` |
| 正文格式 | **ADF（Atlassian 文档格式）** | wiki 文本 |
| 评论 | `POST /rest/api/3/issue/{key}/comment`（ADF） | `/rest/api/2/issue/{key}/comment` |
| 流转 | `GET/POST /rest/api/3/issue/{key}/transitions`；**流转 ID 随工作流而变**，连接配置要给出「关闭 / 取消」对应的流转名称 | 同 |
| 检索 | `GET/POST /rest/api/3/search/jql`，按 `nextPageToken` 分页、不返回总数；旧 `/search` 已在 Cloud 移除；JQL 不能为空 | `/rest/api/2/search`（`startAt` 分页） |
| 优先级 | 名称可自定义，连接配置提供 P1–P4 到优先级名称的映射 | 同 |

Service Management 的客户门户请求（`/rest/servicedeskapi/request`）和 Assets（CMDB）放到第二期。

#### 2.3 禅道

| 项 | 要点 |
|---|---|
| 版本线 | RESTful v1（开源版 16.x+，各版本起点以文档为准）；新版本另有 v2（`/api.php/v2`），第二期 |
| 认证 | `POST /api.php/v1/tokens`（account / password）取 token，之后请求头 `Token: <token>` |
| 工单 | 创建、修改 `PUT /tickets/{id}`、详情 `GET /tickets/{id}`、按产品列表、关闭、激活、删除；类型 code / data / stuck / **security** / affair；字段 `title`、`type`、`status`、`pri`、`assignedTo`、`openedDate`、`deadline`、`product`、`module` |
| Bug | 产品 Bug 列表 `GET /products/{id}/bugs`（page / limit / total），以及创建、解决、关闭；**未启用工单模块的版本用 Bug 承载安全问题** |
| 注意 | 版本之间的模块可用性有差异（工单模块的版本起点以文档为准），包在 probe 中探测模块是否可用 |

#### 2.4 BMC Helix ITSM

| 项 | 要点 |
|---|---|
| 版本线 | **平台 REST API**（AR System，通用）作为第一期；**简化 REST API**（23.3+，Innovation Suite 登录 + Cookie）作为第二期 |
| 认证 | `POST /api/jwt/login`，表单体 username / password，**返回纯文本 JWT**；之后请求头 `Authorization: AR-JWT <token>`；令牌 1 小时有效，`/api/jwt/logout` 注销 |
| 接口 | 创建 `POST /api/arsys/v1/entry/HPD:IncidentInterface_Create?fields=values(Incident Number)`；查询 / 更新 `HPD:IncidentInterface`；工作日志（评论）表单以文档为准 |
| 字段 | `Description`、`Impact`、`Urgency`（带编号的文本枚举，如「1-Critical」）、`Status`、`Reported Source`、`Service_Type`、`First_Name` / `Last_Name`（报告人）、`Assigned Group` |
| 注意 | 表单字段可由管理员定制，包只映射文档中的标准字段；纯文本令牌响应如果超出现有会话认证的表达能力，按协议缺口登记，或做加法式补充 |

#### 2.5 GLPI（11.x）

| 项 | 要点 |
|---|---|
| 版本线 | **高层 API v2**（`/api.php/v2.x/...`，11.0.6+ 推荐，11.0.5 有权限缺陷）作为第一期；旧 `apirest.php`（10.x 及以前）作为第二期 |
| 认证 | OAuth 2.0：`POST /api.php/token`（password 授权，scope=api）→ `Authorization: Bearer`；多实体 / 多权限配置时附带 `GLPI-Entity` / `GLPI-Profile` 头 |
| 接口 | 工单 `/Assistance/Ticket`（RSQL 过滤 `filter=`）；跟进（评论）走工单时间线子资源；实例自带 Swagger（`/api.php/doc`） |
| 字段 | `name`、`content`、`status`（新建 / 处理中 / 挂起 / 已解决 / 已关闭，数值以文档为准）、`urgency` / `impact` / `priority`、`category`、`entity`；关联字段写成对象（`{"id": n}`） |

#### 2.6 蓝鲸 ITSM

| 项 | 要点 |
|---|---|
| 版本线 | **经典 API**（`create_ticket` / `get_ticket_info` / `get_tickets` / `operate_ticket` 等，以 `service_id` 定位服务）作为第一期；**ITSM V4**（以 `workflow_key` 定位，返回结构不同）作为第二期 |
| 认证 | 蓝鲸 API 网关：`X-Bkapi-Authorization`（bk_app_code / bk_app_secret / bk_username），与第一部分蓝鲸 CMDB 一致 |
| 接口 | 创建单据（`service_id`、`creator`、`fields[{key, value}]`），返回 `id`、`sn`、`ticket_url`；单据详情；单据列表；操作单据（撤单、终止、挂起等，取值以文档为准）；单据日志 |
| 注意 | 字段 key 由各服务的表单定义，连接配置提供「标题 / 描述 / 优先级 / 关联资产」到表单 key 的映射 |

#### 2.7 iTop（工单）

| 项 | 要点 |
|---|---|
| 接口 | REST / JSON 1.3（同第一部分）：`core/create` 建 `UserRequest` / `Incident`；`core/update` 追加案例日志（`public_log` / `private_log`）；`core/apply_stimulus` 推进状态（`ev_assign`、`ev_resolve`、`ev_close`、`ev_reopen` 等），**一次只能作用于一个对象** |
| 字段 | `org_id`、`caller_id`、`title`、`description`、`impact`、`urgency`、`team_id` / `agent_id`（指派时必填）、`status` |

#### 2.8 蓝凌 EKP（待资料）

- 第三方资料显示，通常用流程管理 RestService 的「发起流程」接口：流程模板 ID、文档标题、创建人、表单数据 JSON、流程参数等。
- 这些资料没有官方出处，按 R18 规则**不据此实现**。
- 需要客户从 EKP 后台「集成管理 → RestService 服务」导出对应服务的接口说明。拿到后按 `ticket.create`（发起流程）、`ticket.read`（查询流程状态）实现，连接配置提供模板 ID 和表单字段映射。

### 3. 平台设计

#### 3.1 incident（工单）数据种类

| 项 | 内容 |
|---|---|
| 子类型 | `incident`（事件单）、`service_request`（服务请求）、`change`（变更单）、`problem`（问题单）、`task`（任务 / 缺陷，承载 Jira 普通问题、禅道 Bug） |
| 标准字段 | `ticket_id`、`ticket_number`、`title`、`status`（new / assigned / in_progress / pending / resolved / closed / canceled）、`status_raw`、`priority`（p1–p4）、`priority_raw`、`assignee`、`assignment_group`、`requester`、`category`、`related_assets`、`created_time`、`updated_time`、`resolved_time`、`url`、`external_ref`（关联的告警 / 变更 / 派单 ID） |
| 时间语义 | 状态类（D32）：`event_time` 为采集时刻；按 `created_time` / `updated_time` 筛选，能下推的下推给厂商 |

#### 3.2 工单标准能力

| 能力 | 类型 | 输入（要点） | 输出 | 回滚 |
|---|---|---|---|---|
| `ticket.create` | 协作写 | title、description、priority（p1–p4）、type、category、assignment_group、assignee、requester、assets[]、external_ref、reason | ticket_id、number、url | 可选：取消或撤销（产品支持时） |
| `ticket.comment` | 协作写 | ticket_id、body、visibility（internal / public）、reason | comment_id | 不可撤销 |
| `ticket.update` | 协作写 | ticket_id、priority、assignment_group、assignee、reason | applied | 按执行前快照恢复 |
| `ticket.close` | 协作写 | ticket_id、resolution、reason | applied | 可选：重新打开 |
| `ticket.read` | 只读 L0 | ticket_id | 标准工单字段 + raw | — |

各包的绑定负责 p1–p4 与厂商优先级的映射：

- ServiceNow：impact / urgency
- Jira：优先级名称，由连接配置给出
- 禅道：pri 1–4
- BMC：Impact / Urgency 文本枚举
- GLPI：urgency / impact
- 蓝鲸 ITSM：表单字段，由连接配置给出

#### 3.3 协作类写能力（D37）

现行规则有两条与工单冲突：

- D16：写能力必须标注至少一个目标字段，标注为 opaque 的强制 L2。
- D30：不可逆的写操作强制 L2。

工单没有 IP / 域名这类目标，评论天然不可撤销。按现行规则，建单和评论都会被强制 L2 审批，这与原文档「工单创建 L1」不符。

**补充规则**：能力字典新增 `effect: collaboration`，用于不改变受管设备安全状态的外部协作写操作。

| 规则 | 协作类 | 设备类（现行，不变） |
|---|---|---|
| 目标字段（x-sf-target） | 不要求 | 必须 |
| 保护清单 / 目标合法性 / 网段宽度 / TTL | 不适用 | 适用 |
| reason 必填、幂等、审计、通知 | 适用 | 适用 |
| 速率护栏 | 适用（同时作为派单防洪闸的底线） | 适用 |
| 批量规模护栏（目标设备数超阈值升 L2） | 适用 | 适用 |
| 默认风险 | L1 | 写能力默认 L2，有 verify + rollback 才能降级 |
| 不可逆 | **允许 L1**（豁免 D30），界面明示「不可撤销」 | 强制 L2 |

`effect` 只能出现在平台内置能力字典中，包的自定义能力不能声明为协作类，防止被用来绕过设备护栏。

#### 3.4 派单规则引擎（D38）

```text
触发（手动 / OAPI / 变更事件）
  → 事件标准化（字段沿用数据种类字典）
  → 归属补齐：asset.lookup（第一部分），得到 asset.owner / owner_group / business / criticality / department
  → 规则匹配：按顺序求值 FilterSpec，首个命中生效（可配置继续匹配）
  → 防洪闸：去重键（模板）+ 时间窗
      命中已有工单 → ticket.comment 追加
      超过时间窗上限 → 抑制并计数
  → 渲染工单（标题 / 描述模板、优先级映射、处理组：固定值或取自 asset.owner_group）
  → 以变更方式执行 ticket.create（审计、可撤销）
  → 写派单记录（规则、去重键、工单引用、变更 ID）
```

| 项 | 内容 |
|---|---|
| 规则字段 | 名称、启用、顺序、条件（FilterSpec，可以引用事件字段和 `asset.*` 字段）、目标 ITSM（设备或标签选择器）、工单类型、模板（标题 / 描述插值、分类、处理组、处理人、优先级映射）、去重键模板与时间窗、时间窗上限、抑制窗口 |
| 预览 | 给样例事件，展示命中的规则和渲染出的工单，不实际下发 |
| 触发 | ① 检索结果行或详情抽屉中的「派单」<br>② OAPI `POST /oapi/v1/dispatches`（上游 SOC / SIEM / AI Agent 提交事件，或已聚合的事件）<br>③ 变更事件（见 3.5） |
| 存储 | 规则表、派单记录表（去重键索引）；不存储事件原始数据 |
| 权限 | 新增 `dispatch:read` / `dispatch:write` / `dispatch:execute`；派单执行仍受 `change:create` 和数据范围约束 |
| 界面 | 响应控制 → 派单规则（列表、编辑、预览）、派单记录 |

#### 3.5 L2 审批联动工单

- 规则类型「变更审批单」：变更进入 `pending_approval` 时，在指定 ITSM 建 `change` 类工单，正文包括能力、目标设备、计划摘要（脱敏）、发起人、原因。
- 变更后续状态以评论追加到同一张工单：批准 / 拒绝 / 成功 / 部分失败 / 失败 / 已回滚 / 回滚失败。
- 审批动作仍在 secfabric 内完成。ITSM 侧审批回写属于双向同步（工单双向同步（暂缓））。

### 4. 实施轮次

| 轮次 | 内容 | 依赖 |
|---|---|---|
| R22a | incident 种类；5 个工单能力；协作类写能力规则（D37）；包：`servicenow-itsm`、`jira-cloud-v3`、`jira-dc-v2` | 无，与 R21（CMDB）并行 |
| R22b | 包：`zentao-v1`、`glpi-v11`、`blueking-itsm`、`itop-itsm-v3`（BMC Helix 暂缓） | R22a |
| R23 | 派单规则引擎（D38）、OAPI、界面、L2 审批联动工单 | R21、R22a |
| 待资料 | 蓝凌 EKP | 待接口说明 |
| 第二期 | Jira Service Management 门户请求与 Assets、禅道 v2、GLPI 旧 API、蓝鲸 ITSM V4、BMC 简化 REST、Freshservice、ManageEngine、飞书 / 钉钉 / 企微审批 | — |

每个包的交付物：incident 数据集、工单能力绑定（verify：回读工单）、probe、离线用例、按官方文档自写的 mock（严格校验必填字段和状态流转）、README（版本、优先级映射、流转配置、未覆盖范围）。

可选：GLPI、iTop 本地 Docker 实验室实例，ServiceNow PDI，Jira Cloud 免费站点，用于真实实例验证。

### 5. 风险

| 风险 | 应对 |
|---|---|
| 表单与工作流高度可定制（Jira 流转、BMC 表单、蓝鲸 ITSM 服务表单） | 连接配置给出映射（流转名称、字段 key、优先级名称）；probe 校验映射有效 |
| 派单风暴 | 规则级时间窗上限与合并、抑制窗口，加能力级速率护栏两层兜底；超限计数可见 |
| 工单内容泄露敏感信息 | 模板只允许引用标准字段；计划摘要脱敏；凭据永不进入工单 |
| 协作类规则被滥用绕过护栏 | `effect` 只允许平台内置字典声明；包不可声明 |
| 版本线多（Jira Cloud / DC、GLPI 新旧 API、蓝鲸 V3 / V4） | 按版本线分包；README 写明 |

### 6. 来源

- Gartner ITSM 魔力象限 2026：[itsm.tools](https://itsm.tools/the-2026-gartner-magic-quadrant-for-it-service-management-platforms-what-changed-between-2022-and-2026/)、[Freshworks 公告](https://www.freshworks.com/theworks/company-news/gartner-mq-itsm-2026-leader/)
- ServiceNow：开发者文档 Table API；[KB2296506](https://support.servicenow.com/kb?id=kb_article_view&sysparm_article=KB2296506)
- Jira：[JQL 检索迁移说明](https://confluence.atlassian.com/jirakb/run-jql-search-query-using-jira-cloud-rest-api-1289424308.html)；Jira Cloud REST v3 / Data Center REST v2 官方参考
- 禅道：[RESTful API v1 手册](https://www.zentao.net/book/api/956.html)、[获取 Token](https://www.zentao.net/book/api/664.html)、[工单详情](https://www.zentao.net/book/api/1267.html)、[修改工单](https://www.zentao.net/book/api/1268.html)、[产品 Bug 列表](https://www.zentao.net/book/api/720.html)
- BMC Helix ITSM：[平台 REST 创建事件单示例](https://docs.bmc.com/xwiki/bin/view/Service-Management/IT-Service-Management/BMC-Helix-ITSM/itsm213/Developing/Integrating-third-party-applications-with-BMC-Helix-ITSM-by-using-the-platform-REST-API/Example-of-using-the-platform-REST-API-to-create-an-incident-entry/)、[简化 REST API](https://docs.bmc.com/xwiki/bin/view/Service-Management/IT-Service-Management/BMC-Helix-ITSM/itsm233/Developing/Integrating-third-party-applications-with-BMC-Helix-ITSM-by-using-the-simplified-REST-API/)
- GLPI：[RESTful API (V2)](https://help.glpi-project.org/documentation/modules/configuration/general/api/restful-api-v2)、[旧 API apirest.md](https://github.com/glpi-project/glpi/blob/main/apirest.md)
- 蓝鲸 ITSM：[GitHub](https://github.com/TencentBlueKing/bk-itsm)（`docs/itsm_bkapi/apidocs`）、[版本说明](https://github.com/TencentBlueKing/bk-itsm/blob/develop/docs/RELEASE_EN.md)
- iTop：[REST/JSON services](https://www.itophub.io/wiki/page?id=latest%3Aadvancedtopics%3Arest_json)
- 蓝凌：仅有第三方资料（不作为实现依据），官方《RestService 服务管理》手册需客户提供
