# M3-mock 报告：云厂商、开源数据源与内置演示 mock 补齐

执行日期：2026-10-09。基线 `864f088`，分支 `batch/m3-mock`。按 [批次任务](M3-mock-task.md) 和 [并行约定](../parallel-contract.md) 完成；本报告在完成定义命令全部通过后编写。没有 commit / push。

**本批次 21 个包、126 项检查：118 项通过，8 项判定为预期不适用。** 基线为 108 项通过、18 项缺口；10 项转为通过，MISP / Cortex 的两项 404 已修复为实际写入成功，随后如实暴露原有不可逆限制。没有未解释的本批次检查项。

全目录结果为 **142 个包、801 项检查，693 项通过、108 项缺口，涉及 52 个包**。其中 100 项属于本批次之外，未修改它们。共享工具没有“不适用”登记功能，生成清单仍将上述 8 项显示为 gap；不能将全目录结果称为全部通过。

交付：[审计 JSON](../../catalog/mock-coverage.json)、[审计 Markdown](../../catalog/mock-coverage.md)、[批次审计回归](../../../internal/mock/m3_mock_test.go)、[库存与分页测试](../../../internal/mock/m3_mock_inventory_test.go)、[状态链路测试](../../../internal/mock/m3_mock_lifecycle_test.go)。

## 完成项

- [x] 覆盖范围：腾讯云 6 包、华为云 3 包、百度智能云 1 包、天翼云 1 包；MISP、OpenCTI、Cortex、CrowdSec 各 1 包；6 个内置演示包。`TestM3MockCoverage` 枚举全部 21 包的启动、probe、数据集和绑定能力；所有非例外检查必须为 `ok`，例外检查也核对具体原因。
- [x] 补齐空数据：百度 3 个数据集及 MISP / OpenCTI / Cortex / CrowdSec 各 1 个数据集均返回至少 2 行，映射错误为 0。没有改数据集映射或设备接口事实来增加行数。
- [x] 分页：`TestM3InventoryPagination` 验证百度页码、MISP page/limit、OpenCTI first/cursor、Cortex range 的不同页、耗尽页及重复读取。沿用包原有有界分页契约，不声称 MISP / OpenCTI 已支持自动遍历所有页。`TestM3BaiduInventoryFiltersBeforePagination` 验证名称 / 开关过滤先于切页；`TestM3BaiduSameNameTemplatesHaveStablePages` 验证同名模板按唯一键稳定分页。
- [x] 能力输出：腾讯 CSIP `device.health` 增加标准必填 `version: ""`；统计接口不提供固件版本，不用配置中的 API 版本冒充。原始统计保留，新健康黄金用例校验完整输出契约。
- [x] 对象一致性：MISP 提供样例使用的父事件 `7`；Cortex 样例统一到实际注册的 `synthetic-analyzer`；华为云 mock 提供包样例 `fake-site`，同时保留故事站点 `fake-site-00` 与 60 个站点总数。
- [x] 写链路：审计实际执行 plan / apply；华为云库存场景和演示防火墙的补充测试验证计划、实际变更、校验、实际补偿及读回。华为云还验证确认开关关闭时 precheck 拒绝。不存在目标、初始空状态及已有对象保护仍由现有测试覆盖。
- [x] 无故事目标预置：新增网络对象使用独立的 `192.0.2.240`–`192.0.2.242`，域名使用 `inventory-*.example`。华为测试明确断言故事攻击 IP 既未封禁也未放行，演示防火墙保持空初态。
- [x] 完成定义：`make check`、生成无漂移、`make mock-audit`、审计复现、全部变更包 `pkg test`、共享 R11b / R12a / R12e Chromium 均通过，详见验证表。

## 18 项原始缺口逐项处理

| 包 | 检查 | 处理前 | 处理后与证据 |
| --- | --- | --- | --- |
| tencent-csip | `device.health` | `capability_failed` / `SF_OUTPUT_SCHEMA` | `ok`；标准允许的空版本字符串，新健康黄金用例 |
| huaweicloud-waf | `allowlist.read` | `empty_data` | 默认场景仍为空，N/A-5；库存场景真实返回 2 条，`TestM3HuaweiInventoryReadCoverage` |
| huaweicloud-waf | `network.unblock_ip` | `write_not_exercised` | 默认场景仍无样例目标，N/A-6；库存场景真实解封、校验、补偿，`TestM3HuaweiInventoryUnblockRestoresOwnedRule` |
| huaweicloud-waf | `waf.rule.read` | `capability_failed` / `SF_OUTPUT_SCHEMA` | `ok`，60 条；合成站点与包样例匹配 |
| baiduwaf-waf-web-template | `config-region` | `empty_data` | `ok`，2 行，映射错误 0 |
| baiduwaf-waf-web-template | `config-template` | `empty_data` | `ok`，2 行，映射错误 0 |
| baiduwaf-waf-web-template | `config-white` | `empty_data` | `ok`，2 行，映射错误 0 |
| ctyun-accessone-v2 | `x-ctyun.access_control.block_ip` | `rollback_unavailable` | plan / execute 成功；既有 L2 不可逆，N/A-1 |
| misp-misp | `attributes` | `empty_data` | `ok`，2 行，映射错误 0 |
| misp-misp | `x-misp.attribute.add` | `not_found` | 父事件存在，plan / execute 成功；后续为既有不可逆限制，N/A-2 |
| filigran-opencti | `observables` | `empty_data` | `ok`，2 行，映射错误 0 |
| filigran-opencti | `x-filigran.observable.create` | `rollback_unavailable` | plan / execute 成功；既有 L2 不可逆，N/A-3 |
| thehive-cortex | `analysis-jobs` | `empty_data` | `ok`，2 行，映射错误 0 |
| thehive-cortex | `x-thehive.observable.analyze` | `not_found` | 分析器 ID 匹配，plan / execute 成功；后续为既有不可逆限制，N/A-4 |
| crowdsec-security-engine | `alerts` | `empty_data` | `ok`，2 行，映射错误 0 |
| crowdsec-security-engine | `blocklist.read` | `empty_data` | `ok`，2 条；故事目标仍为空，原回滚测试通过 |
| demo-firewall | `blocklist.read` | `empty_data` | 保留默认空初态，N/A-7；补充测试经封禁建立可读状态 |
| demo-firewall | `network.unblock_ip` | `rollback_not_exercised` | 默认不存在前态，N/A-8；补充测试验证实际恢复原记录与最终清理 |

## 预期不适用登记清单

以下供合并方统一登记；本批次未修改共享审计工具、共享测试或注册框架。

| 编号 | 包 / 能力 | 理由与适用边界 |
| --- | --- | --- |
| N/A-1 | ctyun-accessone-v2 / `x-ctyun.access_control.block_ip` | 绑定原已声明 L2 不可逆；参考契约没有删除或规则查询方法，只确认插入回执，不支持 TTL / 自动恢复。 |
| N/A-2 | misp-misp / `x-misp.attribute.add` | 绑定原已声明 L2 不可逆；已实际创建属性，既有契约没有补偿删除，不编造删除接口。 |
| N/A-3 | filigran-opencti / `x-filigran.observable.create` | 绑定原已声明 L2 不可逆；实际创建持久记录，既有契约没有补偿删除。 |
| N/A-4 | thehive-cortex / `x-thehive.observable.analyze` | 绑定原已声明 L2 不可逆；实际提交分析并生成任务，既有契约没有补偿删除。 |
| N/A-5 | huaweicloud-waf / `allowlist.read` | catalog 关联的原故事场景有意保持空白名单；共享 `TestR12bHuaweiReferenceMappingsAndPagination` 固定此初态。非空覆盖由独立库存场景提供；这是默认初态的非空断言不适用，不是能力不可调用。 |
| N/A-6 | huaweicloud-waf / `network.unblock_ip` | 每个审计项启动全新默认 mock，样例目标尚未创建，所以删除与补偿均被幂等条件跳过。库存场景以有归属的 `192.0.2.240` 验证真实删除和恢复；共享审计暂不能指定替代场景及对应输入。 |
| N/A-7 | demo-firewall / `blocklist.read` | 默认空名单由共享 `TestRealRegisteredMockQueriesAndMutationLifecycle` 明确要求；成功返回空集合是有效初态，不预置故事目标来改变它。 |
| N/A-8 | demo-firewall / `network.unblock_ip` | 全新 mock 没有待恢复前态，共享 `TestSkippedRollbackCannotClaimCompleteWriteChain` 明确核验此限制。`TestM3DemoStatefulUnblockRestoresOriginalEntry` 先封禁再解封，证明恢复写入真实执行，并原样恢复期限、备注，最后清理。 |

N/A-1 至 N/A-4 的审计阶段均为 `plan=ok`、`execute=ok`、`verify=unavailable`、`rollback=unavailable`。这些绑定也没有声明 verify 契约；不将插入回执称为事后状态校验，不将它们称为完整可回滚链路。当前任务按已有 irreversible 声明保留限制，没有降低风险等级。

## 新增 mock 与用例

- 新增 CLI 场景 `waf/huaweicloud-waf-inventory`，在本批次 `internal/mock/registry_m3_mock.go` 注册；复用我方华为处理器，增加两条白名单及一条带 `secfabric:` 归属标记的黑名单。它不另行加入 `demo --vendors`，不按凭证、种子特殊值或是否审计来切换数据。用法与范围见 [场景说明](../../../internal/mock/vendors/waf/huaweicloud/README.md)。原 handler 的站点、策略、IP 规则接口及绑定链路被覆盖，不宣称全部 44 个 raw 操作均已模拟。
- 现有 MISP、OpenCTI、Cortex、CrowdSec、百度 mock 增加独立库存；华为原场景只补齐合成站点身份。没有新增第三方依赖或第三方文件。
- 新增 3 个批次 Go 测试文件、7 个顶层测试：`TestM3MockCoverage`、`TestM3InventoryPagination`、`TestM3BaiduInventoryFiltersBeforePagination`、`TestM3BaiduSameNameTemplatesHaveStablePages`、`TestM3DemoStatefulUnblockRestoresOriginalEntry`、`TestM3HuaweiInventoryUnblockRestoresOwnedRule`、`TestM3HuaweiInventoryReadCoverage`。
- 新增 6 个包内 `tests/cases/m3.yaml`，共 8 个黄金用例：腾讯健康 1 个，百度数据集 3 个，MISP / OpenCTI / Cortex / CrowdSec 数据集各 1 个。7 个数据集用例均带两行完整 `expect.rows`。Cortex 原有样例同步分析器 ID，原有失败 / 空结果用例保留。

## 版本与锁记录

| 包 | 原版本 | 最终目录版本 |
| --- | --- | --- |
| tencent-csip | 0.1.2 | 0.1.3 |
| baiduwaf-waf-web-template | 0.1.2 | 0.1.3 |
| misp-misp | 0.1.2 | 0.1.3 |
| filigran-opencti | 0.1.2 | 0.1.3 |
| thehive-cortex | 0.1.2 | 0.1.3 |
| crowdsec-security-engine | 0.1.2 | 0.1.3 |
| huaweicloud-waf | 1.0.7 | 1.0.7，包目录内容逐字节恢复至基线，修正仅在 mock |

`versions.lock` 保留全部 537 条基线记录，追加 6 条最终补丁版本。本轮曾生成华为云 `1.0.8`、`1.0.9` 两条草稿锁记录，包内容随后恢复为 `1.0.7`；这两条记录从未进入主线，合并方在合并前已删除（合并方备注）。

## 验证命令与真实输出

首次构建前已设置批次专用 TMPDIR；全部 Go 命令使用 `GOTOOLCHAIN=local GOFLAGS=-p=2`，使用本机 Go 1.24.4、Node 22.17.1，未修改 `go.mod` / toolchain。依赖可离线满足，使用 `GOPROXY=off`。日志留在忽略目录 `.cache/m3-mock/`。

| 命令 | 最终真实结果 | 日志 |
| --- | --- | --- |
| `GOFLAGS=-p=2 make check GO="$GO" GOCTL="$GOCTL" NPM="$NPM"` | exit 0；gofmt 无输出、vet 通过；123 个 Go 测试包通过（包含缓存命中）；前端 lint、31 文件 / 290 测试、build 通过；许可证 100 Go / 421 npm 包通过；Python 5 + 5 + 24 项通过 | `make-check-final.log` |
| 依次 `make api`、`make model`、`make catalog` | 三项 exit 0；每项生成前后核对 4907 个已跟踪及本批次新增文件的 SHA-256，变化列表均为 `[]` | `generation-final.json`、`make-*-drift.log` |
| `make mock-audit GO="$GO"` | exit 0；`142 packages; 801 checks; 693 ok; 108 gaps across 52 packages` | `audit-final-generation.log` |
| `make mock-audit-check GO="$GO"` | exit 0；全目录重新执行，JSON / Markdown 无漂移 | `audit-drift-final.log` |
| `"$GO" test ./internal/mock -run '^TestM3' -count=1 -v` | exit 0；7 个顶层测试及全部子测试通过，包含 21 包逐项调用 | `m3-tests-final.log` |
| `secfabric pkg test packages/<包路径>`，逐包执行 | 6 个变更包全部通过：腾讯 158、百度 16、MISP 13、OpenCTI 14、Cortex 10、CrowdSec 15 个用例；另对未改包内容的华为云运行 66 个用例，通过 | `pkg-*-final.log` |
| `playwright test --config=playwright.r11b.config.ts --project=chromium` | exit 0；1 passed，10.9 秒 | `playwright-r11b.log` |
| `playwright test --config=playwright.r12a.config.ts --project=chromium` | exit 0；1 passed，28.0 秒 | `playwright-r12a.log` |
| `playwright test --config=playwright.r12e.config.ts --project=chromium` | exit 0；1 passed，37.1 秒 | `playwright-r12e.log` |
| `CGO_ENABLED=0 "$GO" build -trimpath -o .cache/m3-mock/secfabric .` | exit 0；上述 CLI / 浏览器验收使用本轮二进制 | `build-final.log` |

Chromium 三次服务端口均由回环地址绑定端口 0 后取得，排除 8080–8083，未复用现有实例。测试服务和 mock 已关闭；未启动 PostgreSQL。未运行 `make perf`、真实参考进程 parity 或真机测试，不将可选环境测试的跳过写成通过。Playwright 有环境变量 `NO_COLOR` / `FORCE_COLOR` 提示，不影响测试结果。

## TDD 与途中失败

先写批次审计和跨页回归，再观察现有实现的空集合、字段缺失、对象未命中失败；证据为 `tdd-audit-red.log`、`tdd-pagination-red.log`。实现后定向测试转绿。百度名称 / 开关过滤的失败见 `tdd-baidu-filter-red.log`。独立只读审查发现同名模板分页无稳定次级排序；`tdd-review-red.log` 复现页首键错误，加入唯一键排序后转绿。

初次完整 `make check` 并非通过，`make-check.log` 保留两个失败：

1. `TestVendorDemoFleet`：切换华为 catalog mock 后，原 Demo 注册失去包引用。恢复原目录关联，库存场景改为不加入 Demo 的独立 CLI 场景；未改共享注册或测试。定向场景 / 演示回归和最终完整检查均通过。
2. `TestR15StandardCatalogPreservesEffectiveBytes/packages/waf/huaweicloud-waf-v39`：共享历史测试固定当前版本为 `1.0.7`。恢复整个华为包至基线，仅在 mock 中使 `fake-site` 样例成为真实合成对象；`tdd-huawei-site-red.log` 先复现未命中，再修正。历史回归见 `history-final.log`，最终完整检查通过。

测试编写中曾误给解封能力传入不允许的 `ttl`，以及漏填百度模板创建的必填输入；均按原 schema 修正测试输入，没有放宽实现校验。它们不作为功能 RED 的证据。

## 偏离设计及原因

没有修改设计文档、协议、能力 / 数据种类字典或共享框架。没有新增依赖，因此无新增许可证条目；完整许可证检查通过。没有读取或复制 OctoBus / flocks 检出原文，也没有把个人信息或开发机路径写入交付文件。

为同时满足“不改共享测试”及保留默认演示语义，华为的非空名单覆盖放到显式 CLI 库存场景，演示防火墙通过前置写入覆盖恢复链路。共享审计只能启动默认场景，因此这四个初态检查按上表登记预期不适用；未修改共享工具把 gap 伪装成 ok。这是覆盖场景的选择，不是降低执行器校验、审批等级或回滚保护。

## 已知问题、遗留与合并方注意

- 合并方应在共享审计工具中统一登记上述 8 项不适用说明。若希望默认报告直接证明非空读和解封恢复，需要支持显式场景、对应输入及前置状态准备；不能只切换 mock ID，也不能只接受 runner 返回无错。
- 华为现有共享历史测试固定当前发布版本，未来真实包内容升级前需由共享维护方调整其版本约束，继续保留历史摘要核验；本批次没有修改它。（草稿锁记录已由合并方在合并前删除。）
- 四项不可逆写能力保留原 verify / rollback 缺失边界；若后续取得充分接口事实，应另行补充契约和治理验收，不能由本轮合成数据推断真机可回滚。
- Mock 只证明声明范围内的合成协议、映射和状态流转。未宣称真机固件、所有过滤组合、未绑定 raw 写操作或全部厂商原始接口已验收。本批次没有新增待实现的小众厂商，暂缓厂商清单为空。
- 合并时统一重新生成 catalog 与 mock-coverage，保留锁历史并集；本分支没有人工改写生成清单或 ZIP。
