# M1-mock 报告：八家安全设备厂商 mock 缺口补齐

执行日期：2026-10-09。按 [M1-mock 任务](M1-mock-task.md)和[并行约定](../parallel-contract.md)完成实现与验收；本报告在全部完成定义命令实际通过后编写。恢复验收基线为 `7e4ced5`，包含合并方的 WIP 提交 `1934969` 与 R16c0 `9ac1f92`；本代理没有新增 commit / push。

**本批次 46 个包、239 项检查：192 项通过提升到 221 项通过，关闭 29 项缺口；剩余 18 项逐项判定为预期不适用。** 全目录仍如实输出 `142 packages; 801 checks; 712 ok; 89 gaps across 47 packages`，其中范围外 71 项缺口不由本批次处理。没有改审计工具来隐藏 gap / blocked 状态。

交付：[审计 JSON](../../catalog/mock-coverage.json)、[审计清单](../../catalog/mock-coverage.md)、[批次注册](../../../internal/mock/registry_zz_m1-mock.go)、[覆盖测试](../../../internal/mock/m1_mock_test.go)、[库存与生命周期测试](../../../internal/mock/m1_inventory_test.go)。

## 完成项

- [x] **范围完整**：按目录厂商 ID 覆盖 sangfor、venus（含启明天清）、nsfocus、dbappsecurity（含 DAS）、qianxin、topsec、huawei 安全设备、ruijie，排除云类别。`TestM1MockCoverage` 对 46 包全部检查实际执行，只接受下文列明的限制。
- [x] **补齐空库存与样例对象**：新增独立库存构造器及批次注册，保持接口事实与数据集映射不变。原始 M1 范围内 `no_mock` / `not_found` 均为 0；本轮不声称新增了未知 raw 接口。`TestM1InventoryDatasets`、`TestM1ReadonlyInventory` 验证真实 executor 查询、逐行 Normalize、数据条数及分页。
- [x] **实际写入与回滚**：9 项原 `write_not_exercised` 变为实际执行与回滚成功。`TestM1RemovalRestoresState` 验证 7 个包的计划、执行、verify、回滚、重复删除幂等、目标恢复及确认开关拒绝；地址组移除链路另由离线黄金用例和覆盖审计执行。
- [x] **健康输出契约**：TAR 补 `version: ""`；IPS、天清、锐捷补原操作投影 `raw`。不编造固件版本；天清只引用含 authenticated 标志的安全登录投影，不返回会话凭证。`TestM1HealthGoldenCases` 验证四处修正。
- [x] **黄金用例**：13 个文件新增 26 条用例，6 个数据集用例均带 `expect.rows`；其余用例覆盖能力输出及写链路。`TestM1OfflineCases` 和 13 包 `pkg test` 全部通过，共 794 条。
- [x] **历史事实保护**：不应用原先拟议的共享测试版本、摘要或数量修改。使用 R16c0 的历史记录及成员保护；537 条历史锁记录逐项完全一致，追加 17 条记录后总计 554 条。
- [x] **完整验收**：`make check`、三项生成无漂移、审计生成及漂移检查、全部改动包测试、r11b / r12a / r12e Chromium 均通过，详见验证表。

## 缺口处理前后

| 原因 | 修复前 | 修复后 | 处理 |
| --- | ---: | ---: | --- |
| empty_data | 15 | 1 | 14 项补齐数据；明御默认白名单空状态另列限制 |
| capability_failed | 6 | 0 | 4 项健康输出补齐；2 项 AF 策略详情改用真实存在的合成样例 |
| write_not_exercised | 9 | 0 | 改用中性托管对象，执行实际移除及恢复 |
| probe_unavailable | 7 | 7 | 无安全只读探针，预期不适用 |
| rollback_unavailable | 10 | 10 | 既有 irreversible / L2 契约，回滚预期不适用 |

下表逐项列出关闭的 29 项。行数为审计实际输出；AF 48 / 85 的 blocklist.read 样例按单个中性目标过滤，因此返回 1 行，全量库存由数据集的 51 行及两页测试验证。

| 包 | 检查 | 修复前 | 修复后证据 |
| --- | --- | --- | --- |
| qianxin-secgate3600-v3-6-6-0 | mutation / `network.unblock_ip` | write_not_exercised | plan / execute / verify / rollback 均 ok，实际写入与回滚已执行 |
| sangfor-af-v8-0-35r1 | dataset / `config-blacklist` | empty_data | 51 行，映射错误 0 |
| sangfor-af-v8-0-35r1 | readonly / `blocklist.read` | empty_data | 51 行，映射错误 0 |
| sangfor-af-v8-0-35r1 | mutation / `network.unblock_ip` | write_not_exercised | plan / execute / verify / rollback 均 ok，实际写入与回滚已执行 |
| sangfor-af-v8-0-48 | dataset / `config-blacklist` | empty_data | 51 行，映射错误 0 |
| sangfor-af-v8-0-48 | readonly / `blocklist.read` | empty_data | 1 行，映射错误 0 |
| sangfor-af-v8-0-48 | mutation / `network.address_group.remove_member` | write_not_exercised | plan / execute / verify / rollback 均 ok，实际写入与回滚已执行 |
| sangfor-af-v8-0-48 | mutation / `network.unblock_ip` | write_not_exercised | plan / execute / verify / rollback 均 ok，实际写入与回滚已执行 |
| sangfor-af-v8-0-48 | readonly / `x-sangfor.policy_details.read` | capability_failed | 1 行，映射错误 0 |
| sangfor-af-v8-0-85 | dataset / `config-blacklist` | empty_data | 51 行，映射错误 0 |
| sangfor-af-v8-0-85 | readonly / `blocklist.read` | empty_data | 1 行，映射错误 0 |
| sangfor-af-v8-0-85 | mutation / `network.address_group.remove_member` | write_not_exercised | plan / execute / verify / rollback 均 ok，实际写入与回滚已执行 |
| sangfor-af-v8-0-85 | mutation / `network.unblock_ip` | write_not_exercised | plan / execute / verify / rollback 均 ok，实际写入与回滚已执行 |
| sangfor-af-v8-0-85 | readonly / `x-sangfor.policy_details.read` | capability_failed | 1 行，映射错误 0 |
| sangfor-af-v8-0-95 | dataset / `config-blacklist` | empty_data | 51 行，映射错误 0 |
| sangfor-af-v8-0-95 | readonly / `blocklist.read` | empty_data | 51 行，映射错误 0 |
| sangfor-af-v8-0-95 | mutation / `network.unblock_ip` | write_not_exercised | plan / execute / verify / rollback 均 ok，实际写入与回滚已执行 |
| dbappsecurity-mingyu-waf | readonly / `blocklist.read` | empty_data | 2 行，映射错误 0 |
| dbappsecurity-mingyu-waf | mutation / `network.unblock_ip` | write_not_exercised | plan / execute / verify / rollback 均 ok，实际写入与回滚已执行 |
| nsfocus-nips-v5-6-r11 | readonly / `blocklist.read` | empty_data | 2 行，映射错误 0 |
| nsfocus-waf-v6-0-7 | dataset / `config-policy` | empty_data | 2 行，映射错误 0 |
| nsfocus-waf-v6-0-7 | readonly / `blocklist.read` | empty_data | 2 行，映射错误 0 |
| nsfocus-waf-v6-0-7 | mutation / `network.unblock_ip` | write_not_exercised | plan / execute / verify / rollback 均 ok，实际写入与回滚已执行 |
| venus-tar | readonly / `device.health` | capability_failed | 1 行，映射错误 0 |
| venus-ips-v6079 | readonly / `blocklist.read` | empty_data | 2 行，映射错误 0 |
| venus-ips-v6079 | readonly / `device.health` | capability_failed | 1 行，映射错误 0 |
| qiming-tianqing-waf | readonly / `device.health` | capability_failed | 1 行，映射错误 0 |
| venus-maf | readonly / `x-venus.sites.read` | empty_data | 2 行，映射错误 0 |
| ruijie-behavior-firewall-v2-3-2-t0 | readonly / `device.health` | capability_failed | 1 行，映射错误 0 |

## 预期不适用登记（18 项）

这些是请求合并方统一登记的完整清单，现有审计 JSON 保持原始状态。没有将任何原本可回滚的绑定改成不可逆。

### 只读 probe 不适用（7 项）

下列每项均保留 `probe_unavailable`；`TestM1MockCoverage` 要求 HTTP 请求数为 0，不能通过登录或写接口伪造健康成功。

| 包 | 审计 probe ID | 理由 |
| --- | --- | --- |
| das-gateway-v3 | `probe.unavailable` | 已确认接口只有封禁/解封写操作；probe.unavailable 是 hidden 占位接口，不作为真实只读探针。 |
| nsfocus-ads-v4-5-r90-f06 | `blacklist.add` | 仅发布黑名单新增/删除 mutation，无可安全读取的探针。 |
| venus-ads-v3-6 | `blacklist.add` | 仅发布黑名单新增/删除 mutation，无只读查询。 |
| topsec-fw-2u | `blacklist.add` | 登录、会话激活、封禁、解封、退出均声明为 mutation，无已确认只读操作。 |
| topsec-fw-5u | `blacklist.add` | 登录、会话刷新、封禁、解封、退出均声明为 mutation，无已确认只读操作。 |
| topsec-fw-v3-7-6 | `blacklist.add` | 登录、封禁、解封、退出均声明为 mutation，无已确认只读操作。 |
| huawei-usg6000e | `address_group.replace.empty` | 已发布操作只有地址组替换 mutation；不能用空组替换充当探针。 |

### 回滚不适用（10 项）

以下绑定原已声明 irreversible / L2；每项 plan 与 execute 实际通过。表中 verify 为 unavailable 的项目只验证提交确认，不伪造状态读取或恢复。

| 包 | 能力 | verify | 不提供回滚的理由 |
| --- | --- | --- | --- |
| qianxin-tianyan-platform | `x-qianxin.alarm.mark_handled` | unavailable | 无法可靠读取此前处置状态，不能恢复原状态。 |
| sangfor-af-v8-0-48 | `network.session.block` | ok | 会话终止不可恢复；该接口沿用 8.0.95 事实，仍需目标固件确认。 |
| sangfor-af-v8-0-85 | `network.session.block` | ok | 会话终止不可恢复；该接口沿用 8.0.95 事实，仍需目标固件确认。 |
| sangfor-af-v8-0-95 | `network.session.block` | ok | 已终止的网络会话无法恢复。 |
| sangfor-atrust-v3 | `identity.session.kickout` | ok | 已结束的登录会话无法恢复。 |
| sangfor-xdr-apps-api | `host.isolate` | unavailable | 缺少权威前态及可识别所有权的安全反向操作。 |
| sangfor-xdr-apps-api | `network.block_ip` | unavailable | 缺少权威前态及可识别所有权的安全反向操作。 |
| nsfocus-ads-v4-5-r90-f06 | `network.block_ip` | unavailable | 只确认接收封禁；没有黑名单读取和可验证恢复契约。 |
| venus-ads-v3-6 | `network.block_ip` | unavailable | 只确认提交封禁；没有读取此前状态的接口。 |
| venus-ips-v6079 | `x-venus.domain.block` | ok | 托管标记与期限单位未确认，删除可能影响他人的策略。 |

### 明御默认白名单空状态（1 项）

`dbappsecurity-mingyu-waf / readonly / allowlist.read` 在目录选中的写入夹具中保持 `empty_data`。其既有写前保护要求白名单集合完全为空；直接预置非空白名单，会使封禁和解封都被安全拒绝。同一个初始状态无法同时证明非空白名单读取和可执行写链路。

新增 `waf/dbappsecurity-mingyu-waf-allowlist` 独立夹具，真实读取返回 2 条白名单；`TestM1MingyuAllowlistRefusesWrites` 同时验证封禁、解封都被拒绝且没有 mutation 请求。另一个库存夹具保留空白名单，验证两条黑名单与完整移除/恢复链路。本项只表示默认写入夹具中的“非空白名单”预期不适用，不表示白名单读取能力不可用；没有削弱包的保护条件。

## 新增 mock 与演示兼容

新增 7 个厂商 `inventory.go` 文件，均在 `internal/mock/vendors/` 下：`firewall/sangfor`、`firewall/secgate`、`ids-ips/nsfocus/nips-v5-6-r11`、`ids-ips/venus/ips-v6079`、`waf/nsfocus`、`waf/dbappsecurity`、`waf/venus/maf`。复用本仓库自行实现的请求处理器，只增加每实例独立的合成初始状态。

| 新注册 ID | 库存与用途 |
| --- | --- |
| firewall/sangfor-af-v8-0-35r1-inventory | 51 条中性托管黑名单，两页读取；故事组含中性成员 |
| firewall/sangfor-af-v8-0-48-inventory | 同上；覆盖组成员移除/回滚、既有策略详情 |
| firewall/sangfor-af-v8-0-85-inventory | 同上；覆盖组成员移除/回滚、既有策略详情 |
| firewall/sangfor-af-v8-0-95-inventory | 同上；覆盖黑名单移除/恢复 |
| firewall/qianxin-secgate3600-v3-6-6-0-inventory | 2 条黑名单；保留为 CLI 别名 |
| ids-ips/nsfocus-nips-v5-6-r11-inventory | 2 条黑名单；保留为 CLI 别名 |
| ids-ips/venus-ips-v6079-inventory | 2 条中性域名策略；保留为 CLI 别名 |
| waf/nsfocus-waf-v6-0-7-inventory | 2 条托管策略，支持移除/恢复 |
| waf/dbappsecurity-mingyu-waf-inventory | 2 条托管黑名单，白名单为空以保持写前保护 |
| waf/dbappsecurity-mingyu-waf-allowlist | 2 条白名单，验证读取及写入拒绝 |
| waf/venus-maf-inventory | 2 个使用文档地址及 .test 域名的站点 |

共新增 11 个注册 ID。SecGate、NIPS、IPS 目录保留旧稳定 ID，由批次注册器为这些 ID 选择 populated builder；三个新 inventory ID 是 CLI-only 别名，不产生重复 Demo。其他七个包选择 inventory ID，六个旧 Demo opt-in 在批次注册文件中退役，旧 CLI 构造仍可调用。MAF 原本无 Demo，继续不加入演示设备。

三个稳定旧 ID 的 `mock.New(oldID)` 也会返回有库存状态；空状态仍由原厂商 `New` 构造器提供。`TestM1HistoricalDemoIdentitiesStayPopulated`、`TestM1HistoricalFixturesRemainCLIOnly`、原 B2/B3 Demo 测试及通用 `TestVendorDemoFleet` 全部通过。AF 黑名单使用 198.51.100.201–251，故事目标 203.0.113.66 未预置；Go 查询测试与获准调整的 r12a 均验证按故事 IP 查询为空。

## 包版本与离线用例清单

下表每个包新增的文件均为该包目录下的 `tests/cases/00-m1-mock.yaml`。新增用例共 26 条；表中“全包通过”包含所有历史用例。

| 包路径（packages/ 下） | 原版本 → 当前版本 | 新增用例 | 全包通过 |
| --- | --- | --- | ---: |
| apt-sandbox/venus-tar | 0.1.2 → 0.1.3 | `M1 health schema` | 16 |
| firewall/qianxin-secgate3600-v3-6-6-0 | 1.0.8 → 1.0.11 | `M1 managed unblock and restore`；`M1 two neutral blacklist rows` | 424 |
| firewall/ruijie-behavior-firewall-v2-3-2-t0 | 1.0.3 → 1.0.4 | `M1 health schema` | 39 |
| firewall/sangfor-af-v8-0-35r1 | 1.0.3 → 1.0.4 | `M1 two neutral blacklist rows`；`M1 managed unblock and restore` | 20 |
| firewall/sangfor-af-v8-0-48 | 1.0.9 → 1.0.10 | `M1 two neutral blacklist rows`；`M1 managed unblock and restore`；`M1 remove managed member and restore`；`M1 read an existing neutral policy`；`M1 read managed group member` | 58 |
| firewall/sangfor-af-v8-0-85 | 1.0.9 → 1.0.10 | `M1 two neutral blacklist rows`；`M1 managed unblock and restore`；`M1 remove managed member and restore`；`M1 read an existing neutral policy`；`M1 read managed group member` | 73 |
| firewall/sangfor-af-v8-0-95 | 1.0.3 → 1.0.4 | `M1 two neutral blacklist rows`；`M1 managed unblock and restore` | 66 |
| ids-ips/nsfocus-nips-v5-6-r11 | 0.1.2 → 0.1.4 | `M1 populated readonly inventory` | 6 |
| ids-ips/venus-ips-v6079 | 0.1.2 → 0.1.4 | `M1 health schema`；`M1 populated readonly inventory` | 51 |
| waf/dbappsecurity-mingyu-waf | 1.0.1 → 1.0.2 | `M1 managed unblock and restore` | 11 |
| waf/nsfocus-waf-v6-0-7 | 1.0.2 → 1.0.3 | `M1 managed unblock and restore`；`M1 two neutral policy rows` | 7 |
| waf/qiming-tianqing-waf | 0.1.2 → 0.1.3 | `M1 health schema` | 6 |
| waf/venus-maf | 1.0.2 → 1.0.3 | `M1 populated readonly inventory` | 17 |

SecGate 的 1.0.9、1.0.10 以及 NIPS / IPS 的 0.1.3 已在实施过程中生成锁记录；后续 README 与稳定 Demo 身份修正继续追加版本，未删除或覆盖这些中间记录。最终 SecGate 为 1.0.11，NIPS / IPS 为 0.1.4。其余包各提升一次补丁版本。设备/API 固件版本均未改变。

## 验证命令与真实结果

本机使用 Go 1.24.4、Node 22.17.1、goctl 1.9.2。第一条构建命令前已设置 `TMPDIR=/tmp/secfabric-m1-mock-*`，所有 Go 命令及子进程使用 `GOTOOLCHAIN=local GOFLAGS=-p=2`；依赖缓存足够，`GOPROXY=off`。`GO`、`GOCTL`、`NPM` 由本机配置提供，报告不包含开发机绝对路径。

最终复跑日志位于忽略目录 `.cache/m1-mock/r16c0/`；此前 TDD 日志位于 `.cache/m1-mock/`。

| 命令 / 检查 | 真实结果 | 证据文件（最终复跑目录内） |
| --- | --- | --- |
| `make check GO="$GO" GOCTL="$GOCTL" NPM="$NPM"` | exit 0；gofmt 无输出、vet 通过；124 个顶层 Go 测试包通过；前端 lint、31 文件 / 290 测试、build 通过 | make-check.log、verification.json |
| 同一 make check 的许可证与 Python 检查 | 100 Go 模块 / 421 npm 包通过；Python 5 + 5 + 25 项通过；最后一组含真实临时副本的 R16c0 后续补丁与历史篡改反例，耗时 406.649 秒 | make-check.log |
| 依次 `make api`、`make model`、`make catalog`（传入本机工具变量） | 三项 exit 0；每项生成前后比较 4,929 个文件 SHA-256，变化均为 [] | generation.json、make-api.log、make-model.log、make-catalog.log |
| `make mock-audit GO="$GO"` | exit 0；142 包 / 801 检查 / 712 ok / 89 gaps；M1 为 46 包 / 239 检查 / 221 ok / 18 明确限制 | mock-audit.log、gap-transitions.json |
| `make mock-audit-check GO="$GO"` | exit 0；重新实跑后 JSON / Markdown 无漂移 | mock-audit-check.log |
| `"$GO" build -o .cache/m1-mock/secfabric .` 后对上表 13 包分别执行 `.cache/m1-mock/secfabric pkg test <包目录> --json` | exit 0；794 条全部 PASS，失败列表为空 | pkg-test-summary.json、各包 *-pkg-test.json |
| 浏览器资源核对 | 最终 npm build 的 8 个文件与浏览器测试二进制使用的嵌入资源逐字节相同 | frontend-assets.json |

三个浏览器套件均使用 `node node_modules/@playwright/test/cli.js test --config playwright.<轮次>.config.ts --project=chromium --workers=1`（在 web/ 下执行），设置 `SF_E2E_BINARY` 指向上述本批次二进制。端口由绑定 `127.0.0.1:0` 获取后明确排除 8080–8083；不复用已有服务。

| Chromium 配置 | 本次随机端口 | 结果 | 日志 |
| --- | ---: | --- | --- |
| playwright.r11b.config.ts | 64094 | exit 0；1 passed | playwright-r11b.log |
| playwright.r12a.config.ts | 65075 | exit 0；1 passed | playwright-r12a.log |
| playwright.r12e.config.ts | 56210 | exit 0；1 passed | playwright-r12e.log |

### TDD 与失败记录

先观察失败，再实现修正：四个健康黄金用例均出现 `SF_OUTPUT_SCHEMA`；库存/移除测试出现空行或全部写步骤被跳过；再增加数据、绑定字段与中性样例使其通过。日志为 `tdd-health-red/green.log`、`tdd-inventory-red/green.log`、`tdd-coverage-red/green.log` 等。

集成阶段曾发现旧 Demo opt-in 与新目录 ID 不一致；先复现，再用批次注册器退役六个旧 opt-in、保留三个稳定身份，`tdd-retired-demo-*`、`tdd-stable-demo-*` 记录红绿过程。SecGate README 版本不同步也先被原 Python editorial 测试发现，再修正并追加锁记录。

早期完整门禁因共享测试固定当前版本/数量及 r12a 固定空库存而失败，未将当时结果记为通过。合并 R16c0 后，原拟议的版本/摘要/数量补丁及生成脚本已删除；只应用用户明确批准的 r12a 两项语义断言，最终全量复跑通过。

## 共享文件改动

以下以 R16c0 `9ac1f92` 为比较基线，区分批次修改与主线已合入的历史测试机制。

| 共享文件 | 修改方式与内容 |
| --- | --- |
| `web/e2e-r12a/acceptance.spec.ts` | 唯一手工修改的共享测试；用户明确批准：AF 8.0.85 / 8.0.48 黑名单数据集至少 2 条，另查故事 IP 203.0.113.66 并断言 items 为空 |
| `packages/catalog.json`、`packages/catalog.zip` | 仅通过 make catalog 生成版本、摘要、目录 mock 选择 |
| `packages/versions.lock` | make catalog 追加 17 条记录；冻结的 537 条历史记录及摘要原样保留 |
| `docs/catalog/packages.md`、`docs/catalog/datasets.md`、`docs/catalog/mocks.md` | 仅通过 make catalog 生成 |
| `docs/catalog/mock-coverage.json`、`docs/catalog/mock-coverage.md` | 仅通过 make mock-audit 生成，保留真实 gap / blocked 状态 |

未修改 R16c0 的冻结快照、历史测试 helper 或其他共享测试。未修改 executor、pkgspec、能力/数据字典、集中 registry、审计工具、REST DSL、迁移、生成模型源码、设计文档或 AGENTS。新增注册逻辑和测试均归本批次文件管理。

## 偏离设计及原因

无设计变更。使用既有 SFP 输出契约、executor、capability runner 和 mock 处理器；没有改变请求方法、路径、认证、分页事实或原始字段映射来凑数据。没有新增依赖或许可证条目，也没有读取、复制参考检出的源码、proto、YAML 或文档文字。

并行约定的唯一授权例外是上表 r12a 共享测试修改，直接来自用户本轮指令。七项 probe 限制、十项回滚限制及明御双夹具安排均按任务要求登记，不通过修改共享框架消除保护。

## 已知限制、遗留与合并注意事项

- 本次证据是我方合成 mock 与离线请求契约，不提升任何真机验证等级；未对全部未绑定 raw 操作逐项实跑。写生命周期新增测试证明目标恢复并可再次实际删除，不宣称所有无关字段都做了逐字节比较。
- 明御需要分别运行空白名单的写入夹具和非空白名单的拒绝夹具；合并方若增加审计“预期不适用”登记，应保留这项状态约束以及上文全部 18 项记录。
- 独立只读复核未发现未解决的 Critical / Important 问题。低优先级文案遗留：TAR、锐捷 README 的健康输出说明含额外的天清安全投影示例，可在后续文案版本精简；不影响本轮契约与门禁。
- 合并时保留所有分支的版本锁历史并集，再统一重新生成 catalog 与 mock-audit 产物；不得用覆盖旧摘要解决冲突。后续补齐只读探针或可靠回滚契约时，应同时更新本批次的限制测试。
- 没有运行 make perf、额外 PostgreSQL 实库、真机或真实参考检出回归；相关可选环境变量未设置，不宣称零 SKIP。R16c0 的临时副本写入全部位于本批次 TMPDIR。
- 全程未连接或探测用户 127.0.0.1:8080–8083 实例，未使用外部设备或服务，未修改其他 worktree、参考检出或全局配置。测试后台进程在完成后检查并清理；未新增 commit / push。
