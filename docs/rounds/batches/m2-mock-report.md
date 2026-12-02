# M2-mock 报告：厂商 mock 缺口补齐（R16c）

执行日期：2026-10-09。范围依据 [M2-mock 任务](M2-mock-task.md)与[并行契约](../parallel-contract.md)。实现基线为 `864f088`；合并方将实现保存为 WIP `49a7d5d`，并把 R16c0 `9ac1f92` 合入本分支。本次完整验收基于合并结果 `3ae1749` 加本批次包内历史名称修复，全部完成定义命令通过后写入本报告。

**本批次 41 个包、276 项检查：251 项通过，25 项明确判定为预期不适用；原 53 项缺口消除 28 项，原通过项无退化。** 新增四个独立 mock，18 个包提升补丁版本；未改变本批次外的审计结果。厂商范围按 catalog 的 `vendor.id` 统计，包含名称使用 `qihoo-epp` 的 360 EPP（其四项检查原本已通过且保持不变）。

全目录生成结果仍如实为 `142 packages; 801 checks; 711 ok; 90 gaps across 47 packages`。其中 25 项属于本批次且在下文逐项登记，其余 65 项不在本批次范围。共享审计工具尚无不适用登记功能，JSON/Markdown 仍保留这些原始 gap，不将命令退出 0 等同于全目录零缺口。交付清单为 [mock-coverage.json](../../catalog/mock-coverage.json) 和 [mock-coverage.md](../../catalog/mock-coverage.md)。

## 完成项

- [x] 四个无 mock 包各新增独立处理器，使用 `registry_m2-mock-new.go` 注册；认证、只读 probe、代表性读接口、错误拒绝与独立 Demo 凭证均有真实执行器测试。`TestM2NewMocksAuthenticateAndExecuteProbeAndRepresentativeReads`、`TestM2NewMocksRejectUnimplementedAndMalformedRequests`。
- [x] 为长亭天枢、山石、迪普、Fortinet WAF、Cloudflare、F5、Imperva、Leadsec、青藤补充中立合成库存；OneSIG 的新库存用例去除事件目标过滤。故事目标不预置。`TestM2CoreReadCoverage`、`TestM2FirewallNeutralBlocklists`、`TestM2WAFAuditCoverage`。
- [x] Cloudflare、Imperva、Leadsec 的 `device.health` 补全标准 schema 要求的 `raw`；Leadsec 仅返回安全的认证状态投影，不回传会话内容；未知版本仍为空字符串。`TestM2WAFHealthProjection` 与三个健康离线用例验证输出和凭证边界。
- [x] 写链路经真实前置创建、Plan、Apply、verify 和 rollback 验证，检查实际 mutation 步骤/请求，不以条件跳过当作写入成功。雷池、OneSIG、青藤、山石/迪普对应 `TestM2CoreRemovalNeedsManagedState`、`TestM2SafelineGroupRemovalRestoresMember`、`TestM2IsolationInventoryAndReleaseRestoration`、`TestM2FirewallRemovalUsesActualWriteAndRollback`；Cloudflare/F5 与 Fortinet WAF 另以 `TestM2WAFWriteLifecycleUsesRealMutations`、`TestM2FortinetWAFL2LifecycleAndRollbackBoundary` 验证已声明的不可逆边界。
- [x] 分页覆盖洞鉴、迪普 UMC、Cloudflare 与青藤隔离列表；后一项修复 map 遍历导致的跨页重复/漏行，先排序再切页。测试分别为 `TestM2NewMockDongjianPaginationAndDeterminism`、`TestM2UMCNeutralPoliciesCrossPages`、`TestM2WAFSeededCloudflarePaginationAndEmptyScope`、`TestM2IsolationPagesKeepStableOrder`。
- [x] 列表型数据集增强双行黄金用例；单个配置组保持单对象语义。山石 WAF 五个数据集、Leadsec 黑白名单、F5 policy 用例含双行 `expect.rows`；Imperva 的一行组对象精确断言两个成员。
- [x] 18 个内容变化包提升补丁版本，保留全部旧版本锁记录；目录及审计文档经生成工具更新、重跑无漂移。全部变更包执行真实 CLI `pkg test`。
- [x] 本批次审计的每项均通过或在本报告逐项登记预期不适用；不修改共享审计工具，也不将其原始 `gap` 状态改写为通过。

## 新增 mock 与离线用例

四个处理器位于 `internal/mock/vendors/`，独立注册文件为 `internal/mock/registry_m2-mock-new.go`。Demo 使用 `m2-mock-demo` 场景，凭证由运行时生成，probe 均实际可执行。

| 包 / 处理器子目录 | 已实现的代表性读接口 | 覆盖边界 |
| --- | --- | --- |
| `chaitin-muyun-v3` / `hids/chaitin/muyun-v3` | API-Token cookie；JSON-RPC `cloudwalker_setting.get_product_info`、`host_asset.get_host_asset_list` | 778 个 raw 操作中覆盖 2 个，其余 776 个未实现 |
| `chaitin-dongjian-v2-8` / `vuln/chaitin/dongjian-v2-8` | token header；`GET /api/v2/project/`、`GET /api/v2/template/`；project offset/limit 分页 | 121 个 raw 操作中覆盖 2 个，其余 119 个未实现 |
| `qihoo360-firewall-v5-5` / `firewall/qihoo360/firewall-v5-5` | `/login` 会话认证；`GET /addressgroup`、`GET /addressobj` | 482 个 raw 操作中覆盖 2 个，另支持连接器登录；其余 480 个 raw 操作未实现 |
| `qihoo360-waf-v5-5` / `waf/qihoo360/waf-v5-5` | `/rest/api/login` 编码登录与 cookie 会话；`GET /rest/api/ad`、`GET /rest/api/website` | 75 个 raw 操作中覆盖 2 个，另支持连接器登录；其余 73 个 raw 操作未实现 |

上述四包没有发布数据集或绑定能力，因此没有遗漏数据集/能力所依赖的接口。认证、路径、方法和分页依已有接口事实实现；返回对象为我方合成数据，不将模拟器自行组织的 raw 字段视为真实设备字段证据。未支持的路径/方法明确拒绝，不宣称全 raw 覆盖。四包各新增 `tests/cases/m2-mock-reads.yaml` 两个用例，共八个；raw 用例使用精确 `result.data` 断言，`expect.rows` 在现有 runner 中只对数据集有语义，不在 raw 用例中伪加无效断言。

此外，两版 OneSIG 与青藤 v3.4 各新增 `tests/cases/000-m2-inventory.yaml`；Cloudflare、Imperva、Leadsec 各新增一个健康能力离线用例。新增批次 Go 测试集中在 `internal/mock/m2_mock_{new,core,firewalls,wafs}_test.go` 和 `internal/mock/vendors/hids/qingteng/m2_isolation_test.go`。所有既有历史用例仍保留。

## 预期不适用的判定规则

以下编码用于后面的逐项清单，**共 25 项**。这是本次全新实例审计场景的适用性判定，不是把缺少前置状态的接口判定为永远不可用。共享工具仍输出原原因；请合并方统一登记。

- **N1（1 项，雷池空名单）**：`blocklist.read` 查询的 Demo 托管组 17 初始为空，这是既有故事的起点。保持空状态；`TestM2SafelineGroupRemovalRestoresMember` 真实添加后可读到成员，并验证移除与恢复。不能为了读审计预置事件目标。
- **N2（11 项，解除/移除的前置状态）**：审计每项新建实例，没有 setup 阶段，目标尚未封禁、加入组或隔离，幂等跳过合理。对应新测试先真实 block/add/isolate，再执行删除/解除、验证与实际回滚，断言对象状态和 mutation 成功记录；不是仅调用 Apply。适用于雷池两项、两版 OneSIG 各一项、山石 R6/R10 各两项、迪普 FW 两项、青藤 release 一项。OneSIG 的恢复会生成新条目 ID，清理使用新的受治理解封，保留旧快照不能删除替换对象的保护。
- **N3（3 项，Fortinet FW 组尚未建立）**：probe、单组数据集和地址组读取均按名称查询默认 `secfabric-managed`。真实初态没有该组；既有创建契约要求首次创建成功，因此不预置同名对象制造 409。`TestM2FortinetGroupReadsRequireRealSetup` 先验证未命中，再真实创建两个组、逐个读取/Normalize，并验证默认 probe 和能力查询成功。审计需要前置创建支持；当前单次 404 不是缺少路由。
- **N4（1 项，无只读 probe）**：迪普 EDS 的现有事实只有 IPv4/IPv6 封禁写接口，没有可用只读接口；保持隐藏的 unavailable probe，不用 mutation 伪造健康检查。
- **N5（9 项，已有 L2 不可逆声明）**：逐项理由见下表；不虚构回滚，不降低治理等级、不支持 TTL。Cloudflare 与 Fortinet WAF 的解封还因全新实例而未执行 delete；各自生命周期测试通过真实前置封禁后实际执行删除，回滚仍明确拒绝。

| 包 | 能力 | 保留不可逆的事实理由 |
| --- | --- | --- |
| `threatbook-tdp` | `x-threatbook.domain.block` | 无法读取此前封禁状态或验证恢复结果 |
| `huorong-edr-v1-0` | `endpoint.scan` | 只能确认任务提交，缺少任务结果读取和可验证恢复流程 |
| `huorong-edr-v1-0` | `host.isolate` | 同上，不能把任务接受当作已完成隔离或已验证恢复 |
| `huorong-edr-v1-0` | `host.release` | 同上，未建立可验证的补偿契约 |
| `fortinet-waf` | `network.block_ip` | 创建不返回稳定 ID，不能证明后来的同 IP 条目仍属本次变更 |
| `fortinet-waf` | `network.unblock_ip` | 恢复会分配新的成员 ID |
| `cloudflare-waf` | `network.unblock_ip` | 删除后不能恢复同一规则 ID 及全部服务器管理字段 |
| `f5-awaf` | `network.unblock_ip` | 读取只包含 ID、IP 和封禁模式，无法恢复未返回的描述等字段 |
| `leadsec-tam` | `x-leadsec.blacklist.add` | 未建立删除接口，永久条目需在设备上人工移除 |

Fortinet WAF、Cloudflare、F5 的专用测试验证实际写入和明确的 `SF_ROLLBACK_UNAVAILABLE`；TDP、火绒、Leadsec TAM 的审计保留各自真实执行阶段，未把无校验契约的任务提交写成验证通过。

单对象行数边界：Imperva `config-ip-group` 按事实读取一个组，`maxRows: 1`，组内提供两个合成成员；Hillstone FW 组、DPTech 命名策略/全局 packet-filter、Fortinet 按名查组同样保持对象语义。不能为凑两行改包映射。列表型缺口已补至少两条；山石 WAF 原生无分页参数，维持双行单页，UMC 强制每页一条跨页核验。

青藤 `host.isolation.read` 的审计用例按合成主机 `192.0.2.42` 过滤，因此观测值为一行；未过滤的 `isolation.list` 实际返回两条中立库存，由 `TestM2IsolationInventoryAndReleaseRestoration` 断言，并由分页测试验证两页无重复、无遗漏。

## 逐项缺口处理前后

以下覆盖基线全部 53 项；N1–N5 的理由、验证和适用范围见上节。`rows` 是本次审计观测值，mock 启动及 probe 不用行数表示覆盖。

| 包 | 检查 | 处理前 | 处理后 |
| --- | --- | --- | --- |
| `chaitin-muyun-v3` | mock / `start` | `no_mock` | 通过 |
| `chaitin-muyun-v3` | probe / `cloudwalker_setting.get_product_info` | `no_mock` | 通过 |
| `chaitin-answer-platform-v25-05-001` | readonly / `blocklist.read` | `empty_data` | 通过，2 行 |
| `chaitin-dongjian-v2-8` | mock / `start` | `no_mock` | 通过 |
| `chaitin-dongjian-v2-8` | probe / `project.get` | `no_mock` | 通过 |
| `chaitin-safeline-v1-0-0` | readonly / `blocklist.read` | `empty_data` | 预期不适用 N1；仍记录 `empty_data` |
| `chaitin-safeline-v1-0-0` | mutation / `network.address_group.remove_member` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `chaitin-safeline-v1-0-0` | mutation / `network.unblock_ip` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `threatbook-onesig-v2-5-3-20250710` | readonly / `blocklist.read` | `empty_data` | 通过，60 行 |
| `threatbook-onesig-v2-5-3-20250710` | mutation / `network.unblock_ip` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `threatbook-onesig-v2-5-3-20260321` | readonly / `blocklist.read` | `empty_data` | 通过，60 行 |
| `threatbook-onesig-v2-5-3-20260321` | mutation / `network.unblock_ip` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `threatbook-tdp` | mutation / `x-threatbook.domain.block` | `rollback_unavailable` | 预期不适用 N5；仍记录 `rollback_unavailable` |
| `qihoo360-firewall-v5-5` | mock / `start` | `no_mock` | 通过 |
| `qihoo360-firewall-v5-5` | probe / `addressgroup.get` | `no_mock` | 通过 |
| `qihoo360-waf-v5-5` | mock / `start` | `no_mock` | 通过 |
| `qihoo360-waf-v5-5` | probe / `ad.get` | `no_mock` | 通过 |
| `hillstone-fw-v5-5-r10` | readonly / `blocklist.read` | `empty_data` | 通过，2 行 |
| `hillstone-fw-v5-5-r10` | mutation / `network.address_group.remove_member` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `hillstone-fw-v5-5-r10` | mutation / `network.unblock_ip` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `hillstone-fw-v5-5-r6` | readonly / `blocklist.read` | `empty_data` | 通过，2 行 |
| `hillstone-fw-v5-5-r6` | mutation / `network.address_group.remove_member` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `hillstone-fw-v5-5-r6` | mutation / `network.unblock_ip` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `qingteng-hids-v3-4` | readonly / `host.isolation.read` | `empty_data` | 通过，1 行 |
| `qingteng-hids-v3-4` | mutation / `host.release` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `dptech-eds` | probe / `probe.unavailable` | `probe_unavailable` | 预期不适用 N4；仍记录 `probe_unavailable` |
| `dptech-fw-v4-6-10` | readonly / `blocklist.read` | `empty_data` | 通过，2 行 |
| `dptech-fw-v4-6-10` | mutation / `network.address_group.remove_member` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `dptech-fw-v4-6-10` | mutation / `network.unblock_ip` | `write_not_exercised` | 预期不适用 N2；仍记录 `write_not_exercised` |
| `dptech-umc-ads-v5-3-29` | readonly / `blocklist.read` | `empty_data` | 通过，2 行 |
| `huorong-edr-v1-0` | mutation / `endpoint.scan` | `rollback_unavailable` | 预期不适用 N5；仍记录 `rollback_unavailable` |
| `huorong-edr-v1-0` | mutation / `host.isolate` | `rollback_unavailable` | 预期不适用 N5；仍记录 `rollback_unavailable` |
| `huorong-edr-v1-0` | mutation / `host.release` | `rollback_unavailable` | 预期不适用 N5；仍记录 `rollback_unavailable` |
| `fortinet-fw` | probe / `group.get` | `not_found` | 预期不适用 N3；仍记录 `not_found` |
| `fortinet-fw` | dataset / `config-address-group` | `not_found` | 预期不适用 N3；仍记录 `not_found` |
| `fortinet-fw` | readonly / `network.address_group.read` | `not_found` | 预期不适用 N3；仍记录 `not_found` |
| `fortinet-waf` | readonly / `blocklist.read` | `empty_data` | 通过，2 行 |
| `fortinet-waf` | mutation / `network.block_ip` | `rollback_unavailable` | 预期不适用 N5；仍记录 `rollback_unavailable` |
| `fortinet-waf` | mutation / `network.unblock_ip` | `rollback_unavailable` | 预期不适用 N5；仍记录 `rollback_unavailable` |
| `cloudflare-waf` | readonly / `allowlist.read` | `empty_data` | 通过，2 行 |
| `cloudflare-waf` | readonly / `blocklist.read` | `empty_data` | 通过，2 行 |
| `cloudflare-waf` | readonly / `device.health` | `capability_failed` | 通过，1 行 |
| `cloudflare-waf` | mutation / `network.unblock_ip` | `rollback_unavailable` | 预期不适用 N5；仍记录 `rollback_unavailable` |
| `f5-awaf` | readonly / `allowlist.read` | `empty_data` | 通过，2 行 |
| `f5-awaf` | readonly / `blocklist.read` | `empty_data` | 通过，2 行 |
| `f5-awaf` | mutation / `network.unblock_ip` | `rollback_unavailable` | 预期不适用 N5；仍记录 `rollback_unavailable` |
| `imperva-waf-gateway-v13-6-90` | dataset / `config-ip-group` | `not_found` | 通过，1 行 |
| `imperva-waf-gateway-v13-6-90` | readonly / `device.health` | `capability_failed` | 通过，1 行 |
| `imperva-waf-gateway-v13-6-90` | readonly / `network.address_group.read` | `not_found` | 通过，1 行 |
| `leadsec-tam` | mutation / `x-leadsec.blacklist.add` | `rollback_unavailable` | 预期不适用 N5；仍记录 `rollback_unavailable` |
| `leadsec-waf` | dataset / `config-blacklist` | `empty_data` | 通过，2 行 |
| `leadsec-waf` | dataset / `config-whitelist` | `empty_data` | 通过，2 行 |
| `leadsec-waf` | readonly / `device.health` | `capability_failed` | 通过，1 行 |

## 包版本与离线测试

基线 537 条历史 name/version/digest 记录全部原样保留；本批次 `make catalog` 共追加 19 条记录，当前共 556 条。合并后的 555 条记录也全部保留：Hillstone WAF 的 `1.0.3` 已进入 WIP 锁记录，恢复五个历史用例名称时继续升到 `1.0.4`，未覆盖其摘要。包版本变化如下，固件版本不变。未变化的本批次包维持原版本。

| 包 | 原版本 | 新版本 | CLI 用例数 |
| --- | --- | --- | ---: |
| `chaitin-muyun-v3` | 1.0.6 | 1.0.7 | 780 |
| `chaitin-dongjian-v2-8` | 1.0.7 | 1.0.8 | 123 |
| `threatbook-onesig-v2-5-3-20250710` | 1.0.10 | 1.0.11 | 319 |
| `threatbook-onesig-v2-5-3-20260321` | 1.0.10 | 1.0.11 | 319 |
| `qihoo360-firewall-v5-5` | 1.0.6 | 1.0.7 | 484 |
| `qihoo360-waf-v5-5` | 1.0.6 | 1.0.7 | 77 |
| `hillstone-fw-v5-5-r10` | 1.0.1 | 1.0.2 | 22 |
| `hillstone-fw-v5-5-r6` | 1.0.1 | 1.0.2 | 22 |
| `hillstone-waf-v5-5-r12` | 1.0.2 | 1.0.4 | 57 |
| `qingteng-hids-v3-4` | 1.0.3 | 1.0.4 | 73 |
| `dptech-fw-v4-6-10` | 1.0.2 | 1.0.3 | 37 |
| `dptech-umc-ads-v5-3-29` | 0.1.2 | 0.1.3 | 4 |
| `fortinet-fw` | 0.1.2 | 0.1.3 | 11 |
| `fortinet-waf` | 0.1.2 | 0.1.3 | 8 |
| `cloudflare-waf` | 0.1.2 | 0.1.3 | 13 |
| `f5-awaf` | 1.0.1 | 1.0.2 | 11 |
| `imperva-waf-gateway-v13-6-90` | 0.1.2 | 0.1.3 | 14 |
| `leadsec-waf` | 0.1.2 | 0.1.3 | 22 |

全部 18 个变更包实际执行 `bin/secfabric pkg test packages/<path> --json`，共 **2396 个用例通过**。Fortinet FW 的版本变化来自 README 中对前置状态和审计限制的说明，同样遵守内容变化须升版的规则。

## 验证命令与真实输出

本次日志在忽略目录 `.cache/m2-mock/revalidation/`；实现阶段 TDD 日志保留于 `.cache/m2-mock/`。首条构建前已新建 `TMPDIR=/tmp/secfabric-m2-mock-*`；使用 Go 1.24.4、Node 22.17.1，全部 Go 调用设置 `GOTOOLCHAIN=local GOFLAGS=-p=2 GOPROXY=off`。`GO`、`GOCTL`、`NPM` 与 `PATH` 按本机配置传入，未写入仓库中的开发机路径。

| 命令 / 检查 | 本次实际结果 | 证据文件（相对上述目录） |
| --- | --- | --- |
| `make check GO="$GO" GOCTL="$GOCTL" NPM="$NPM"` | exit 0；gofmt 空输出，vet 通过，124 个有测试的 Go 包通过（107 个缓存结果）；前端 lint、31 文件 / 290 测试及 build 通过；许可证 100 Go 模块 / 421 npm 包通过；Python 许可证 5、发布 5、验收 25 项测试通过 | `make-check.log`、`completion-commands.json` |
| `make catalog`（传入上述工具变量） | exit 0；生成前后 4922 个受跟踪文件 SHA-256 比较，变化 `[]` | `make-catalog.log`、`completion-commands.json` |
| `make api`（传入上述工具变量） | exit 0；生成前后 4922 个受跟踪文件 SHA-256 比较，变化 `[]` | `make-api.log`、`completion-commands.json` |
| `make model`（传入上述工具变量） | exit 0；生成前后 4922 个受跟踪文件 SHA-256 比较，变化 `[]` | `make-model.log`、`completion-commands.json` |
| `make mock-audit GO="$GO"` | exit 0；142 包 / 801 检查，711 ok、90 gaps；本批次 251 ok + 25 项不适用 | `make-mock-audit.log`、`audit-facts.json` |
| `make mock-audit-check GO="$GO"` | exit 0；再次实际调用 mock，生成文档无漂移 | `make-mock-audit-check.log` |
| `CGO_ENABLED=0 "$GO" build -trimpath -o bin/secfabric .` | exit 0；随后用该二进制运行 CLI 与 Chromium | `build.log` |
| 18 个变更包 `bin/secfabric pkg test <目录> --json` | 全部 exit 0，2,396 个用例通过 | `pkg-results.json`、`pkg-*.json` |
| `playwright test --config playwright.r11b.config.ts --project=chromium` | exit 0，1 passed；独立随机端口 50334 | `chromium-r11b.log`、`chromium-results.json` |
| `playwright test --config playwright.r12a.config.ts --project=chromium` | exit 0，1 passed；独立随机端口 53674 | `chromium-r12a.log`、`chromium-results.json` |
| `playwright test --config playwright.r12e.config.ts --project=chromium` | exit 0，1 passed；独立随机端口 58200 | `chromium-r12e.log`、`chromium-results.json` |

复现时先设置本批次 TMPDIR 和工具变量；Chromium 在 `web/` 中运行，每个配置通过回环 `bind(..., 0)` 分配新端口，明确排除 8080–8083，设置 `SF_E2E_PORT` 和 `SF_E2E_BINARY`，不复用用户服务。调度脚本记录每个子进程退出码，任何失败即停止后续依赖步骤。

本次没有运行 `make perf`、独立 PostgreSQL 实库验收、真机验收或外部参考服务 parity；普通 Go 套件中需要显式环境配置的可选项仍按原有规则跳过，不宣称零 SKIP。没有向外部服务发送项目数据。

## TDD、审查及先前阻塞

- 四个新 mock：`new-red.log` 首先复现未注册/缺离线用例；`new-green.log`、`new-tests.log` 验证真实认证、probe、代表性读接口和负向分支通过。
- 防火墙组：`fw-red.log`、`fw-offline-red.log` 先复现空名单/单行及缺双行黄金用例；`fw-green-initial.log`、`fw-green-final.log`、`fw-regression.log` 验证新增库存、分页和写回滚，保留创建默认组的原语义。
- WAF 组：`waf-red.log`、`waf-address-red.log` 先复现健康 schema、缺组、空名单和地址引用缺失；`waf-green.log`、`waf-final.log`、`waf-vendors.log` 验证修正。
- Core：`core-red.log` → `core-green-2.log`、`core-final2.log`；青藤新增隔离行曾暴露遗漏 `direction` 字段，由既有协议用例检出并补齐，`core-isolation-green-2.log` 验证厂商完整套件通过。`core-pagination-red.log` → `core-pagination-green.log` 复现并修复 map 无序导致的分页问题。
- 独立只读审查同样复现青藤分页问题，并在修复后通过 100 轮双页唯一性测试；没有其它未解决代码问题。未把实施中并行测试命中他组 RED 阶段、初始失败或字段遗漏的失败运行记作通过。
- 首次完整验收在两组 Go 历史测试及一项 Python 历史验收中遇到旧版本/摘要/用例数固定断言，按禁止修改共享测试的约束停止；当时未生成正式完成报告。合并方随后完成 R16c0 `9ac1f92`，由历史夹具、完整 lock 和历史成员保留检查接续保护。合并后首次 `make check` 的 `TestR16c0CatalogHistory/waf/hillstone-waf-v5-5-r12` 正确检出本批次重命名了历史用例（`history-red-make-check.log`）。恢复包内五个原始名称，保留双行 mock 和 `expect.rows`，包升到 `1.0.4` 并追加 lock；针对性历史测试通过（`history-green.log`）。此修复完全位于本批次包范围，无需修改共享检查。随后再次运行全部完成定义，全部通过。**没有应用 `proposed-shared-test.patch`，本次没有修改共享测试。**

## 偏离设计及原因

无设计变更、无共享框架/工具/字典扩展，无新增依赖，因此没有新增许可证条目。三处健康能力输出按现有标准和已有响应补齐，没有虚构版本或放宽治理约束。单对象行数、无绑定 raw 包的 `expect.rows` 边界，以及逐项新实例缺少前置状态的审计限制均显式列出，不通过改变接口事实制造覆盖率。

OctoBus/flocks 参考检出保持只读；仅使用接口事实，未把参考项目文件、代码或文字复制进仓库。临时文件和日志仅写入本 worktree、指定前缀临时目录及允许缓存。已停止本次测试服务，未连接、探测或停止 127.0.0.1:8080–8083。未调整 Go 版本或全局配置，未执行 commit/push。

## 已知边界与合并注意

1. 合并方需要在共享审计工具具备适用性登记后录入上表 25 项；目前机器清单继续保留原始 gap。解除、移除、按名读取应支持显式 setup 后再审计，不能预置故事 IP 掩盖前置条件。
2. 四个新 mock 只覆盖表中代表性 raw 读操作与认证，未支持其余 raw 操作；没有真机字段证据的资源不新增数据集或绑定能力。此次通过不等同于真实设备兼容认证。
3. 已有 L2 不可逆能力继续保留限制；需要新增可验证补偿事实后另行设计升级，不能凭 mock 可变状态宣布真实设备可回滚。
4. 合并保留全部 `versions.lock` 历史记录，再统一运行 catalog 和 mock-audit；R16c0 冻结历史夹具不得跟随当前包刷新。报告中的统计以本批次最终分支为准，其他并行批次合入后需重新生成全局统计。
5. 本轮未新增厂商选型或 deferred 包；范围之外的缺口由对应批次处理。
