# F5 BIG-IP LTM / GTM

读取本地与全局负载均衡配置、NAT/SNAT。包和严格 mock 均由 secfabric 独立编写；字段来源为 `vendor-docs`，未连接真机、未复制厂商文档文字或实现。

Read-only LTM/GTM configuration and NAT/SNAT integration. Both the package and its strict simulator are independently authored from interface facts. Verification is `vendor-docs`, not appliance certification.

## 版本与认证 / Versions and authentication

声明范围为 **BIG-IP 14.1–17.x 的 iControl REST**。2026-10-19 核对的官方 APIRef 页面未标注具体 BIG-IP 固件版本，因此该范围是适配目标，不代表每个小版本都已验收。

The target range is BIG-IP 14.1–17.x. The APIRef pages checked on 2026-10-19 do not identify a BIG-IP firmware release; per-release compatibility remains unverified.

凭证为 `base_url`、`username`、保密字段 `password`，以及默认开启的 `tls_verify`。认证沿用 `f5-awaf`：`POST /mgmt/shared/authn/login`，JSON 包含 username/password/loginProviderName=tmos；从 `token.token` 提取令牌并使用 `X-F5-Auth-Token`。本包采用令牌会话，不配置 Basic 模式。只读账号必须能查看所需分区。

Credentials are `base_url`, `username`, secret `password`, and `tls_verify` (default true). The connector follows the existing `f5-awaf` token-session convention. Its single permitted session refresh follows HTTP 401. The account must have read access to the relevant partitions.

## 已核对端点 / Checked endpoints

以下路径均为 GET，表中省略共同前缀 `/mgmt/tm/`。字段说明为本项目整理的接口事实。操作的 `sourceRef` 指向对应 APIRef 页面。

All paths below use GET and share the `/mgmt/tm/` prefix. Each operation links its APIRef source in `sourceRef`.

| Path | APIRef | Used facts |
| --- | --- | --- |
| `ltm/virtual` | [virtual](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_ltm_virtual.html) | destination, pool, ipProtocol, enabled/disabled, sourceAddressTranslation; source/translation flags retained raw |
| `ltm/pool?expandSubcollections=true` | [pool](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_ltm_pool.html), [members](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_ltm_pool_members.html) | expanded membersReference.items; member name, address, state, session |
| `ltm/snat` | [snat](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_ltm_snat.html) | origins, translation, snatpool, automap, vlans |
| `ltm/nat` | [nat](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_ltm_nat.html) | originatingAddress, translationAddress, enabled/disabled, vlans |
| `ltm/snat-translation` | [snat-translation](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_ltm_snat-translation.html) | resolve fullPath references using address, including named translation objects |
| `ltm/snatpool` | [snatpool](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_ltm_snatpool.html) | translation member references |
| `gtm/wideip/a` | [A wide IP](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_gtm_wideip_a.html) | name, pools, poolsCname, enabled/disabled |
| `gtm/wideip/aaaa` | [AAAA wide IP](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_gtm_wideip_aaaa.html) | name, pools, poolsCname, enabled/disabled |
| `gtm/wideip/cname` | [CNAME wide IP](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_gtm_wideip_cname.html) | name, pools, enabled/disabled |
| `gtm/pool/a?expandSubcollections=true` | [A pool](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_gtm_pool_a.html) | members subcollection, type and partitioned pool identity |
| `gtm/pool/aaaa?expandSubcollections=true` | [AAAA pool](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_gtm_pool_aaaa.html) | members subcollection, type and partitioned pool identity |
| `gtm/pool/cname?expandSubcollections=true` | [CNAME pool](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_gtm_pool_cname.html) | member references retained without inventing backend IPs |
| `gtm/server?expandSubcollections=true` | [server](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_gtm_server.html), [virtual servers](https://clouddocs.f5.com/api/icontrol-rest/APIRef_tm_gtm_server_virtual-servers.html) | virtualServersReference.items, destination; server:virtual-server joins |

所有对象保留原始 `partition` / `fullPath`。标准对象 ID、名称及池名使用完整路径，跨分区同名对象不会混合。IPv4 的 `地址:端口` 与 IPv6 的 `地址.端口` 分别拆分；IPv6 后端列表使用 `[地址]:端口`，route-domain 后缀保留。

Object IDs/names use `fullPath`; partitioned references prevent cross-partition joins. Ports remain strings, including service names or wildcards. Unknown optional values remain absent/null rather than being inferred. Members without address/destination stay in raw resolved pool/server objects and are omitted from address-only standard fields.

## 归一化 / Normalization

| Dataset | Meaning |
| --- | --- |
| `config-load-balancer` (`config/load_balancer`) | One row per virtual server; default pool members expand to addresses and ports. Member state is retained in attributes and the read capability. |
| `config-nat` (`config/nat`) | Static NAT records use originatingAddress → translationAddress in the source direction. SNAT and SNAT-pool references join the snat-translation collection by fullPath and use its address field, producing one row per resolved translation; the original fullPath remains object_id on every row. Automap and unresolved pools remain visible with unknown xlate_src. |
| `config-gslb` (`config/gslb`) | One row per wide IP and record type, with all resolved backends. pool_name is populated only for exactly one resolved pool; multiple pools remain in attributes.resolvedPools and capability pools[]. |

状态类 `event_time` 为采集时刻；厂商对象创建时间或更新时间不会替代采集时间。NAT 的 VLAN 作用域保留在 src_zones 和 raw，vlansEnabled/vlansDisabled 保持原值，不据此推断全局启用状态。SNAT automap 不推断接口地址；CNAME 不通过 DNS 外部查询推断 IP。

Capabilities: `lb.virtual_server.read`, `lb.gslb.read`, `network.nat.read`, and `device.health`. Health and the connectivity probe read only `ltm/virtual`, so GTM absence does not break LTM connectivity checks. No firmware version is invented by the probe.

组合读取使用 [R20 readonly composition](../../../docs/spec/readonly-composition.md)。先获取完整集合再关联，最终才应用输出行数限制。每个子集合最多 5,000 条；根集合或展开子集合出现 `nextLink`、或展开引用只有 link 而缺少 items 时明确失败，不返回看似完整的部分关联结果。

Composition reads complete bounded collections before joining them. Every child retains the executor's authentication, egress, response limits and redaction rules. The final joined output can be truncated explicitly by the caller's row limit.

## GTM 缺失与访问错误 / GTM absence and access errors

GTM 端点返回 HTTP 404 时，平台使用 `SF_UPSTREAM_NOT_FOUND`，数据源显示「设备不支持」，LTM/NAT 不受影响。HTTP 401/403 保持访问失败，不伪装成空数据或设备不支持。

The simulator can model GTM endpoint absence, including an unprovisioned/unlicensed deployment scenario, with HTTP 404. The checked APIRef pages do **not** establish a stable license-specific HTTP status or error code. The synthetic 404 is not a claim that every unlicensed BIG-IP returns 404. A real appliance returning another license error remains an error until its exact response is verified; authentication failures are never suppressed.

## 未覆盖范围 / Limits

不包含写操作、iRule 动态选池、策略选池、监听统计、GTM 拓扑与动态 DNS 选择、CNAME 递归解析、非 A/AAAA/CNAME 记录、SNAT automap 的运行时自地址、SNAT translation 缺少 address 时的运行时解析，以及逐版本真机验收。无法关联的引用保留在原始属性；不凭对象名称推断地址。配置集合分开读取，不提供设备侧事务快照。

The APIRef does not document every JSON envelope or license-error variant. Expanded collections and server:virtual-server reference shapes are covered by independent fixtures, not promoted to live-device evidence. Large inventories with pagination require further verified pagination support.

## 验证 / Verification

```sh
GOTOOLCHAIN=local go test ./internal/mock/vendors/loadbalancer/f5 ./internal/executor
GOTOOLCHAIN=local go test ./internal/pkgspec -run '^TestR20Composition'
./bin/secfabric pkg test packages/loadbalancer/f5-bigip-ltm-gtm
```

离线夹具使用 Lab 分区；注册 mock 使用 Common/TenantA、多个同名池、up/user-down 成员、多个 SNAT 地址、IPv6 与多池 GTM。严格检查路径、方法、查询参数、登录 JSON 与认证头，拒绝未知请求；测试不连接任何真实设备。
