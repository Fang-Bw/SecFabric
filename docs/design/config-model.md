# secfabric 配置归一化模型（CIM）

> 日期：2026-10-18。决策记录见 `secfabric-design.md` §18 的 D35。实施轮次：R20。

## 0. 结论

1. **现状**：
   - config 种类下有 86 个数据集，全部是子类型 `object` 加原始属性（`attributes`），没有标准字段。
   - `network.policy.read` 的输出已经有 id / name / enabled / action / sources / destinations / services，但没有区域、顺序、命中数。
   - 整个目录只有 H3C 一个 NAT 数据集；F5 LTM / GTM 没有包。
2. **做法**：
   - config 种类新增 6 个子类型：策略、NAT、地址组、负载均衡虚拟服务、全局负载均衡、WAF 站点。
   - 配套一组标准字段，覆盖原文档的 SecurityPolicy / NATRule / VirtualServer / Pool / GTMRecord / WAFSite。
   - 能力字典新增 3 个只读能力：`network.nat.read`、`lb.virtual_server.read`、`lb.gslb.read`。
   - 已有的 `network.policy.read`、`waf.site.read` 按加法式补充输出字段，不破坏现有绑定。
3. **存量迁移**：已有的策略、地址组、WAF 站点数据集，按新子类型和标准字段重新映射。**只映射有字段事实的字段（D26）**，其余仍留在 `attributes`。
4. **F5 LTM / GTM 新包**按 iControl REST 官方 APIRef 实现，这是本期唯一能直接补的 NAT / 负载均衡来源。
   - 山石的策略 / NAT，以及深信服、迪普、安恒的 NAT，需要厂商手册，暂缓。
   - NetBox 的 IP NAT 映射（`itsm-cmdb.md` 第一部分）也会进入 `config/nat`。
5. **不在本期**：暴露面路径拼接、影响面预检（暴露面路径（暂缓），依赖采集入库）。本期只把各设备的配置读成统一模型，为路径拼接准备好输入。

## 1. 数据模型

### 1.1 config 新增子类型

| 子类型 | 对应原文档模型 | 典型来源 |
|---|---|---|
| `policy` | SecurityPolicy | 防火墙安全策略、WAF 访问策略 |
| `nat` | NATRule | 防火墙 DNAT / SNAT、F5 SNAT / NAT、NetBox IP NAT |
| `address_group` | NetworkObject（AddressObject / 组） | 防火墙地址组 / 地址簿、WAF IP 组 |
| `load_balancer` | VirtualServer + Pool + PoolMember | F5 LTM 虚拟服务 |
| `gslb` | GTMRecord | F5 GTM Wide IP |
| `waf_site` | WAFSite | WAF 站点 / 域名 |

已有子类型（route / dns / interface / vpn / object / log_forward / ntp / ha）不变；`object` 继续承载没有归入以上类别的配置。

### 1.2 新增标准字段

| 字段 | 类型 | 适用子类型 | 说明 |
|---|---|---|---|
| `rule_seq` | INT | policy、nat | 规则顺序 / 优先级 |
| `rule_action` | STRING | policy | allow / deny / drop / reject / other（原值进入 attributes） |
| `src_zones` / `dst_zones` | ARRAY | policy、nat | 源 / 目的区域或接口 |
| `src_addrs` / `dst_addrs` | ARRAY | policy、nat | 地址、网段、地址对象名 |
| `services` | ARRAY | policy、nat | 服务 / 协议端口（如 `tcp/443`） |
| `hit_count` | INT | policy | 命中计数（设备支持时） |
| `nat_type` | STRING | nat | dnat / snat / static / pat |
| `xlate_src` / `xlate_dst` | STRING | nat | 转换后的源 / 目的地址 |
| `xlate_port` | STRING | nat | 转换后的端口 |
| `members` | ARRAY | address_group、load_balancer | 组成员；负载均衡池成员为 `地址:端口` |
| `vs_address` / `vs_port` | STRING | load_balancer | 虚拟服务监听地址与端口 |
| `pool_name` | STRING | load_balancer、gslb | 池名称 |
| `domains` | ARRAY | gslb、waf_site | 域名 |
| `backend_addrs` | ARRAY | waf_site、gslb | 回源 / 解析到的后端 `地址:端口` |

- 已有字段继续使用：`object_name`、`object_id`、`enabled`、`summary`、`attributes`、`last_modified`。
- 时间语义：状态类（D32），`event_time` 为采集时刻。

### 1.3 能力字典

| 能力 | 状态 | 输出要点 |
|---|---|---|
| `network.policy.read` | 已有，加法式补充 | 新增可选字段 seq、src_zones、dst_zones、hit_count、description；action 增加标准取值说明 |
| `network.nat.read` | **新增** | items[]：id、name、nat_type、enabled、orig_src[]、orig_dst[]、orig_service、xlate_src、xlate_dst、xlate_port、zones、raw |
| `network.address_group.read` | 已有 | 不变 |
| `lb.virtual_server.read` | **新增** | items[]：id、name、vs_address、vs_port、protocol、enabled、pool、members[{address, port, state}]、snat、raw |
| `lb.gslb.read` | **新增** | items[]：domain、record_type、pools[{name, members[{server, vs_address, vs_port}]}]、raw |
| `waf.site.read` | 已有，加法式补充 | 新增可选字段 listen[]、upstreams[]（回源 `地址:端口`）、protocols[] |

均为 L0 只读。新增字段全部可选，已有包的绑定不受影响。

## 2. F5 BIG-IP LTM / GTM 新包

| 项 | 要点 |
|---|---|
| 包 | `f5-bigip-ltm-gtm`（与已有的 `f5-awaf` 并列；一台 BIG-IP 可以同时建两个设备） |
| 版本 | iControl REST，按 BIG-IP 14.1–17.x 声明。官方 APIRef 页面未标注版本，README 写明已核对的端点和字段 |
| 认证 | Basic，或令牌（`POST /mgmt/shared/authn/login` → `X-F5-Auth-Token`），与 `f5-awaf` 一致 |
| LTM | 虚拟服务 `GET /mgmt/tm/ltm/virtual`（destination 为 `地址:端口`，pool、ipProtocol、enabled / disabled、source、translateAddress / translatePort、源地址转换）；池 `GET /mgmt/tm/ltm/pool?expandSubcollections=true`，或逐池取 members（成员名为 `地址:端口`、address、state）；SNAT / NAT `GET /mgmt/tm/ltm/snat`、`/mgmt/tm/ltm/nat`、`/mgmt/tm/ltm/snatpool` |
| GTM | Wide IP `GET /mgmt/tm/gtm/wideip/a`（及 aaaa / cname）：域名与引用的池；GTM 池 `GET /mgmt/tm/gtm/pool/a`，成员指向「服务器:虚拟服务」；GTM 服务器 `GET /mgmt/tm/gtm/server`，其虚拟服务给出 destination |
| 分区 | 对象带 partition / fullPath，标准字段保留 fullPath，避免跨分区重名 |
| 数据集 | `config/load_balancer`（虚拟服务 + 池成员展开）、`config/gslb`、`config/nat`（SNAT / NAT） |
| 能力 | `lb.virtual_server.read`、`lb.gslb.read`、`network.nat.read`、`device.health` |
| 未启用模块 | 未授权 GTM 的设备访问 GTM 端点返回错误，数据源状态显示为「设备不支持」，不判失败 |

## 3. 存量迁移

| 存量 | 处理 |
|---|---|
| 14 个策略类数据集（深信服 AF 3 版、迪普、H3C、奇安信 SecGate、F5 AWAF、华为云 WAF、山石 WAF、绿盟 WAF、API7 等） | 子类型改为 `policy`；按字段事实映射 rule_action、src_addrs、dst_addrs、services、src_zones / dst_zones、rule_seq |
| H3C `config-nat` | 子类型改为 `nat`，映射 NAT 字段 |
| 地址组 / 地址簿数据集 | 子类型改为 `address_group`，映射 members |
| WAF 站点数据集（安恒明御等） | 子类型改为 `waf_site`，映射 domains、backend_addrs |

迁移要求：

- 每个变化的包提升补丁版本，`versions.lock` 只追加。
- 历史测试只保护历史事实（R16c0）。
- 数据检索按新子类型筛选时，旧的 `object` 筛选不再命中这些数据集，在报告和发布说明中写明。

## 4. 实施（R20）

| 内容 | 验收 |
|---|---|
| 字典：config 子类型与字段；3 个新能力；2 个能力的加法式补充 | 字典测试；数据种类、能力文档生成无漂移 |
| F5 LTM / GTM 新包 + mock（按 APIRef 自写，含分区、多池、未授权 GTM） | `pkg test` 全过；mock 审计、数据源验收纳入新包 |
| 存量数据集迁移 | 每个迁移的数据集有离线用例断言标准字段；mock 审计、数据源验收 0 个未解释失败 |
| 界面 | 数据检索按新子类型展示默认列（如 NAT：原目的 → 转换后目的；负载均衡：虚拟服务 → 成员） |

## 5. 来源

- F5 iControl REST APIRef：[`/tm/ltm/virtual`](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_ltm_virtual.html) 及同目录下的 ltm pool / snat / nat、gtm wideip / pool / server 页面
- 原文档「WAF / F5 / 防火墙配置与 NAT 归一化数据模型」「配置 / 数据查询」两节；codex 文档 §7 CIM
