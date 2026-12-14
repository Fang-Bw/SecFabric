# Mock 覆盖审计

由 `make mock-audit` 实跑生成；`make mock-audit-check` 重跑并检查漂移。分组和包排序沿用 R16a 目录。

仅连接本次创建的随机环回端口；每项使用全新注册 mock、seed 42、假凭证和真实执行器。离线用例仅提供输入与配置，不使用其响应或成功断言替代 mock 调用。无能力用例时可反向提取单步绑定直接转发的操作用例输入，或使用已注明来源的审计样例。数据集移除黄金用例过滤条件，仅为必填查询目标保留输入；厂商查询采用已有样例时间窗（无时间窗则使用固定窗口），按当前时间生成并过滤的天眼 v4 / 深信服 XDR v2.2 mock 使用当前 UTC 整点前后一小时；演示包窗口固定为 2026-10-08T03:00:00Z 至 05:00:00Z（避免日夜密度漂移）；映射时间固定为 2026-10-08T04:00:00Z，认证使用真实时钟；每项最多 5000 行、10 秒。

数据集行数为成功映射行数，另列原始行数和映射失败数；只读能力集合按 items 计数，非空标量/对象计 1。空列表等原始限制须结合登记证据判断：已登记且匹配的项目列为预期不适用，其余列为缺口，不等同接口缺失。所有查询均为指定样例的一次抽样，不能代表所有过滤条件和真实设备兼容性。

写能力仅在私有 mock 上沿用成功离线用例的布尔前置确认，不改变真实设备验证等级。没有 Demo 规格的注册 mock 使用已知合成认证/初始会话。写能力复用离线 runner 的 plan / apply（含 verify）/ rollback；不走数据库审批服务。不可逆或无 verify/rollback 的声明如实记 unavailable，不宣称完整链路通过；rollback ok 表示回滚无错且至少执行了一项 mutation 操作，全部跳过记 not_exercised，不额外推断恢复后的状态。没有保存原始数据、凭证、响应错误正文、随机地址或耗时。

登记文件：[mock-coverage-exemptions.yaml](mock-coverage-exemptions.yaml)，SHA-256：`02d789f35ab715741dce0901c551df06f7643fb6466fa9be468ef7ea86fd5f9d`。登记仅解释当前场景，不改变原始原因、请求与写链路阶段；失配或已通过的登记会阻止生成。

共 159 包，939 检查，869 通过，60 预期不适用，10 缺口，涉及 3 包。缺口计数包含启动与 probe，不能直接相加当作修复工作量。

## 分组汇总

| 分组 / 厂商 | 包数 | 检查 | 通过 | 预期不适用 | 缺口 |
| --- | ---: | ---: | ---: | ---: | ---: |
| 安全厂商 | 95 | 567 | 515 | 43 | 9 |
| 云厂商 | 17 | 78 | 75 | 3 | 0 |
| 开源与通用数据源 | 22 | 120 | 116 | 3 | 1 |
| 运维与流程（CMDB / ITSM） | 13 | 97 | 88 | 9 | 0 |
| 公共情报服务 | 6 | 27 | 27 | 0 | 0 |
| 内置演示 | 6 | 50 | 48 | 2 | 0 |

## 厂商汇总

| 分组 / 厂商 | 包数 | 检查 | 通过 | 预期不适用 | 缺口 |
| --- | ---: | ---: | ---: | ---: | ---: |
| 安全厂商 / 奇安信（QiAnXin） (`qianxin`) | 11 | 45 | 44 | 1 | 0 |
| 安全厂商 / 深信服（Sangfor） (`sangfor`) | 12 | 118 | 112 | 6 | 0 |
| 安全厂商 / 安恒信息（DBAPPSecurity） (`dbappsecurity`) | 5 | 20 | 18 | 2 | 0 |
| 安全厂商 / 绿盟科技（NSFOCUS） (`nsfocus`) | 6 | 26 | 16 | 2 | 8 |
| 安全厂商 / 启明星辰（Venus） (`venus`) | 5 | 20 | 17 | 3 | 0 |
| 安全厂商 / 网御星云（Leadsec） (`leadsec`) | 2 | 8 | 7 | 1 | 0 |
| 安全厂商 / 天融信（TopSec） (`topsec`) | 6 | 13 | 10 | 3 | 0 |
| 安全厂商 / 长亭科技（Chaitin） (`chaitin`) | 10 | 46 | 43 | 3 | 0 |
| 安全厂商 / 微步在线（ThreatBook） (`threatbook`) | 11 | 68 | 65 | 3 | 0 |
| 安全厂商 / 360（Qihoo360） (`qihoo360`) | 4 | 19 | 18 | 0 | 1 |
| 安全厂商 / 华为（Huawei） (`huawei`) | 1 | 2 | 1 | 1 | 0 |
| 安全厂商 / 新华三（H3C） (`h3c`) | 1 | 11 | 11 | 0 | 0 |
| 安全厂商 / 山石网科（Hillstone） (`hillstone`) | 4 | 30 | 26 | 4 | 0 |
| 安全厂商 / 青藤（Qingteng） (`qingteng`) | 2 | 57 | 56 | 1 | 0 |
| 安全厂商 / 迪普科技（DPtech） (`dptech`) | 3 | 17 | 14 | 3 | 0 |
| 安全厂商 / 火绒（Huorong） (`huorong`) | 1 | 11 | 8 | 3 | 0 |
| 安全厂商 / 斗象科技（Tophant） (`tophant`) | 1 | 4 | 4 | 0 | 0 |
| 安全厂商 / 锐捷（Ruijie） (`ruijie`) | 1 | 3 | 3 | 0 | 0 |
| 安全厂商 / 瑞数（Riversec） (`riversec`) | 1 | 3 | 3 | 0 | 0 |
| 安全厂商 / 指掌易（Zhizhangyi） (`zhizhangyi`) | 1 | 3 | 3 | 0 | 0 |
| 安全厂商 / Fortinet (`fortinet`) | 2 | 10 | 5 | 5 | 0 |
| 安全厂商 / Cloudflare (`cloudflare`) | 1 | 7 | 6 | 1 | 0 |
| 安全厂商 / F5 (`f5`) | 2 | 18 | 17 | 1 | 0 |
| 安全厂商 / Imperva (`imperva`) | 1 | 5 | 5 | 0 | 0 |
| 安全厂商 / 安易科技（AneSec） (`anyi`) | 1 | 3 | 3 | 0 | 0 |
| 云厂商 / 阿里云（Alibaba Cloud） (`aliyun`) | 4 | 17 | 17 | 0 | 0 |
| 云厂商 / 腾讯云（Tencent Cloud） (`tencent`) | 6 | 23 | 23 | 0 | 0 |
| 云厂商 / 华为云（Huawei Cloud） (`huaweicloud`) | 3 | 20 | 18 | 2 | 0 |
| 云厂商 / 火山引擎（Volcengine） (`volcengine`) | 2 | 6 | 6 | 0 | 0 |
| 云厂商 / 百度智能云（Baidu AI Cloud） (`baiduwaf`) | 1 | 6 | 6 | 0 | 0 |
| 云厂商 / 天翼云（Ctyun） (`ctyun`) | 1 | 6 | 5 | 1 | 0 |
| 开源与通用数据源 / Elastic (`elastic`) | 3 | 14 | 14 | 0 | 0 |
| 开源与通用数据源 / JumpServer (`jumpserver`) | 1 | 5 | 5 | 0 | 0 |
| 开源与通用数据源 / Wazuh (`wazuh`) | 1 | 5 | 5 | 0 | 0 |
| 开源与通用数据源 / Kubernetes (`kubernetes`) | 1 | 8 | 8 | 0 | 0 |
| 开源与通用数据源 / OpenInfra (`openinfra`) | 1 | 8 | 8 | 0 | 0 |
| 开源与通用数据源 / Apache (`apache`) | 2 | 13 | 12 | 0 | 1 |
| 开源与通用数据源 / MISP (`misp`) | 1 | 5 | 4 | 1 | 0 |
| 开源与通用数据源 / Filigran (`filigran`) | 1 | 6 | 5 | 1 | 0 |
| 开源与通用数据源 / TheHive (`thehive`) | 1 | 5 | 4 | 1 | 0 |
| 开源与通用数据源 / DefectDojo (`defectdojo`) | 1 | 3 | 3 | 0 | 0 |
| 开源与通用数据源 / Prometheus (`prometheus`) | 2 | 15 | 15 | 0 | 0 |
| 开源与通用数据源 / OpenObserve (`openobserve`) | 1 | 7 | 7 | 0 | 0 |
| 开源与通用数据源 / OWASP (`owasp`) | 1 | 4 | 4 | 0 | 0 |
| 开源与通用数据源 / CrowdSec (`crowdsec`) | 1 | 5 | 5 | 0 | 0 |
| 开源与通用数据源 / Infobyte (`infobyte`) | 1 | 4 | 4 | 0 | 0 |
| 开源与通用数据源 / 火线（Huoxian） (`huoxian`) | 1 | 4 | 4 | 0 | 0 |
| 开源与通用数据源 / API7 (`api7`) | 1 | 6 | 6 | 0 | 0 |
| 开源与通用数据源 / Hermes (`hermes`) | 1 | 3 | 3 | 0 | 0 |
| 运维与流程（CMDB / ITSM） / ServiceNow (`servicenow`) | 2 | 15 | 13 | 2 | 0 |
| 运维与流程（CMDB / ITSM） / Atlassian (`atlassian`) | 2 | 18 | 16 | 2 | 0 |
| 运维与流程（CMDB / ITSM） / 腾讯蓝鲸（BlueKing） (`blueking`) | 2 | 11 | 11 | 0 | 0 |
| 运维与流程（CMDB / ITSM） / 禅道（ZenTao） (`zentao`) | 1 | 7 | 7 | 0 | 0 |
| 运维与流程（CMDB / ITSM） / NetBox Labs (`netbox`) | 1 | 7 | 7 | 0 | 0 |
| 运维与流程（CMDB / ITSM） / GLPI 项目 (`glpi-project`) | 1 | 8 | 6 | 2 | 0 |
| 运维与流程（CMDB / ITSM） / 维易（Veops） (`veops`) | 1 | 7 | 7 | 0 | 0 |
| 运维与流程（CMDB / ITSM） / Combodo (iTop) (`combodo`) | 2 | 15 | 12 | 3 | 0 |
| 运维与流程（CMDB / ITSM） / Allegro (`allegro`) | 1 | 9 | 9 | 0 | 0 |
| 公共情报服务 / NIST (`nist`) | 1 | 5 | 5 | 0 | 0 |
| 公共情报服务 / CISA (`cisa`) | 1 | 4 | 4 | 0 | 0 |
| 公共情报服务 / FIRST (`first`) | 1 | 4 | 4 | 0 | 0 |
| 公共情报服务 / Shodan (`shodan`) | 1 | 4 | 4 | 0 | 0 |
| 公共情报服务 / AlienVault (`alienvault`) | 1 | 6 | 6 | 0 | 0 |
| 公共情报服务 / FOFA (`fofa`) | 1 | 4 | 4 | 0 | 0 |
| 内置演示 / SecFabric (`secfabric`) | 6 | 50 | 48 | 2 | 0 |

## 原因分类

| 原因 | 缺口 | 预期不适用 | 含义与建议补法 | 估计（每包/同类根因） |
| --- | ---: | ---: | --- | --- |
| no_mock | 8 | 0 | 无注册 mock；按既有包事实自写认证、接口及状态机，补 Demo 规格和调用回归 | 1–3 人日 |
| mock_start_failed | 0 | 0 | mock 或凭证规格初始化失败；修复注册构造与配置默认值 | 0.25–0.5 人日 |
| interface_missing | 0 | 0 | 实跑遇到 HTTP 405/501；核对并补齐声明的 HTTP 方法和处理流程 | 0.5–1 人日 |
| not_found | 0 | 3 | HTTP 404，不能单凭状态判定未实现；核对既有路由与样例对象/父资源，补合成初始对象或输入配方 | 0.25–1 人日 |
| empty_data | 0 | 4 | 调用成功但无数据；核对样例过滤/时间/初始状态，补匹配的合成数据或前置状态 | 0.25–0.5 人日 |
| mapping_error | 0 | 0 | 逐行标准化失败；对照已有映射与事实补 mock 字段、类型和枚举，不修改包映射凑数据 | 0.5–1 人日 |
| capability_failed | 0 | 0 | 能力调用或写链路失败；按错误码及失败阶段核对认证、样例 ID、返回结构和可逆状态 | 0.5–2 人日 |
| query_failed | 0 | 0 | 数据集执行失败；核对样例配置、认证、分页及响应结构 | 0.5–1 人日 |
| probe_failed | 2 | 0 | probe 调用或断言失败；核对 mock 认证及版本/健康响应 | 0.25–0.5 人日 |
| input_missing | 0 | 0 | 现有样例/默认值不能满足输入 schema；补与注册 mock 对象一致的审计输入，不算已验证接口 | 0.25–0.5 人日 |
| probe_unavailable | 0 | 8 | 包未声明可执行的只读 probe；不得用写操作代替，后续依据接口事实单独评估 | 0.25 人日评估 |
| verify_unavailable | 0 | 0 | 绑定未声明 verify，现有契约无法表达完整校验链；后续依据事实评估，不能仅靠补 mock 解决 | 0.25 人日评估 |
| rollback_unavailable | 0 | 32 | 绑定不可逆或未声明 rollback，现有契约无法表达完整回滚链；保持限制，不伪造回滚 | 0.25 人日评估 |
| write_not_exercised | 0 | 12 | 条件分支跳过所有写入；补与样例目标匹配的前置状态并实跑，不能据此声称写接口已覆盖 | 0.25–0.5 人日 |
| rollback_not_exercised | 0 | 1 | 条件分支跳过所有回滚写入；补可还原的初始对象并验证回滚实际请求 | 0.25–0.5 人日 |
| canceled | 0 | 0 | 审计被取消，重新完整运行 | 重跑 |

## 安全厂商 / Security vendors

| 包 | 项目 | ID | 状态 | 行数 / 原始 / 映射错误 | 请求数 / HTTP | 原始原因 | 样例 | 阶段 | 不适用理由与证据 / 缺口建议 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| qianxin-caasm-v1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-caasm-v1 | probe | getdevices | ok | 0 / 0 / 0 | 1 / [200] |   | GetDevices request contract |  |   |
| qianxin-secgate3600-v3-6-6-0 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-secgate3600-v3-6-6-0 | probe | session.login | ok | 0 / 0 / 0 | 1 / [200] |   | address: session.login redacted |  |   |
| qianxin-secgate3600-v3-6-6-0 | dataset | config-blacklist | ok | 2 / 2 / 0 | 2 / [200] |   | M1 two neutral blacklist rows |  |   |
| qianxin-secgate3600-v3-6-6-0 | dataset | config-policy | ok | 60 / 60 / 0 | 5 / [200] |   | R20 config-policy standard configuration fields |  |   |
| qianxin-secgate3600-v3-6-6-0 | readonly | blocklist.read | ok | 2 / 2 / 0 | 2 / [200] |   | merged-001-004: blocklist.read |  |   |
| qianxin-secgate3600-v3-6-6-0 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | health-standard-output |  |   |
| qianxin-secgate3600-v3-6-6-0 | mutation | network.block_ip | ok | 0 / 0 / 0 | 8 / [200] |   | audit reserved target | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| qianxin-secgate3600-v3-6-6-0 | readonly | network.policy.read | ok | 60 / 60 / 0 | 5 / [200] |   | merged-001-011: network.policy.read |  |   |
| qianxin-secgate3600-v3-6-6-0 | mutation | network.unblock_ip | ok | 0 / 0 / 0 | 8 / [200] |   | M1 managed unblock and restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| qianxin-secgate3600-web | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-secgate3600-web | probe | session.login | ok | 0 / 0 / 0 | 1 / [200] |   | native-001: session.login |  |   |
| qianxin-secgate3600-web | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | health-standard-output |  |   |
| qianxin-cloudlock-v8-0-8 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-cloudlock-v8-0-8 | probe | machines.list | ok | 0 / 0 / 0 | 1 / [200] |   | machines.list protocol |  |   |
| qianxin-cloudlock-v8-0-8 | dataset | asset-host | ok | 1 / 1 / 0 | 1 / [200] |   | asset-host normalized current state |  |   |
| qianxin-hunter-public | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-hunter-public | probe | get.user.info | ok | 0 / 0 / 0 | 1 / [200] |   | GetUserInfo protocol |  |   |
| qianxin-hunter-public | dataset | intel-ip | ok | 1 / 1 / 0 | 1 / [200] |   | intel-ip current-state IOC translation |  |   |
| qianxin-hunter-public | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health binding |  |   |
| qianxin-hunter-v23-1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-hunter-v23-1 | probe | search | ok | 0 / 0 / 0 | 1 / [200] |   | Search protocol |  |   |
| qianxin-hunter-v23-1 | dataset | intel-ip | ok | 1 / 1 / 0 | 1 / [200] |   | intel-ip current-state IOC translation |  |   |
| qianxin-hunter-v23-1 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health binding |  |   |
| qianxin-skyeye-v3-0-14-0 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-skyeye-v3-0-14-0 | probe | alarm.list | ok | 0 / 0 / 0 | 1 / [200] |   | alarm.list native request |  |   |
| qianxin-skyeye-v3-0-14-0 | dataset | alert-detections | ok | 205 / 205 / 0 | 2 / [200] |   | alert-detections golden rows |  |   |
| qianxin-skyeye-v3-0-14-0 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | health capability schema |  |   |
| qianxin-skyeye-v4-0-14-0-sp2 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-skyeye-v4-0-14-0-sp2 | probe | alert.filters | ok | 0 / 0 / 0 | 1 / [200] |   | merged-001-009: alert.filters |  |   |
| qianxin-skyeye-v4-0-14-0-sp2 | dataset | alert-detections | ok | 21 / 21 / 0 | 2 / [200] |   | merged-001-001: alert-detections |  |   |
| qianxin-skyeye-v4-0-14-0-sp2 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: merged-001-009: alert.filters |  |   |
| qianxin-tianyan-platform | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-tianyan-platform | probe | asset.list | ok | 0 / 0 / 0 | 2 / [200] |   | asset.list native request |  |   |
| qianxin-tianyan-platform | dataset | asset-inventory | ok | 205 / 205 / 0 | 2 / [200] |   | asset-inventory golden rows |  |   |
| qianxin-tianyan-platform | dataset | vulnerability-findings | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability-findings golden rows |  |   |
| qianxin-tianyan-platform | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | health capability schema |  |   |
| qianxin-tianyan-platform | mutation | x-qianxin.alarm.mark_handled | 预期不适用（原 blocked） | 0 / 0 / 0 | 1 / [200] | rollback_unavailable 无法可靠读取此前处置状态，不提供自动恢复。  | mark handled irreversible L2 chain | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：无法可靠读取此前处置状态，不提供自动恢复。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| qianxin-ngsoc-v4-15-1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-ngsoc-v4-15-1 | probe | asset_group.list | ok | 0 / 0 / 0 | 1 / [200] |   | merged-001-021: asset_group.list |  |   |
| qianxin-ngsoc-v4-15-1 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: merged-001-021: asset_group.list |  |   |
| qianxin-vs-secvss3600 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qianxin-vs-secvss3600 | probe | getdevicestatus | ok | 0 / 0 / 0 | 1 / [200] |   | GetDeviceStatus request contract |  |   |
| qianxin-vs-secvss3600 | readonly | device.status.read | ok | 1 / 1 / 0 | 1 / [200] |   | device status capability maps version |  |   |
| sangfor-edr | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-edr | probe | asset_classification.get | ok | 0 / 0 / 0 | 1 / [200] |   | asset_classification.get scenario 005 |  |   |
| sangfor-edr | dataset | advanced-incidents | ok | 1 / 1 / 0 | 1 / [200] |   | advanced-incidents scenario 001 |  |   |
| sangfor-edr | dataset | advanced-warnings | ok | 51 / 51 / 0 | 2 / [200] |   | advanced-warnings scenario 003 |  |   |
| sangfor-af-v8-0-106 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-af-v8-0-106 | probe | firmware.get | ok | 0 / 0 / 0 | 2 / [200] |   | firmware.get scenario 055 |  |   |
| sangfor-af-v8-0-35r1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-af-v8-0-35r1 | probe | deny_list.list | ok | 0 / 0 / 0 | 3 / [200] |   | deny_list.list scenario 001 |  |   |
| sangfor-af-v8-0-35r1 | dataset | config-blacklist | ok | 51 / 51 / 0 | 3 / [200] |   | M1 two neutral blacklist rows |  |   |
| sangfor-af-v8-0-35r1 | readonly | allowlist.read | ok | 1 / 1 / 0 | 2 / [200] |   | allowlist.read scenario 015 |  |   |
| sangfor-af-v8-0-35r1 | readonly | blocklist.read | ok | 51 / 51 / 0 | 3 / [200] |   | blocklist.read scenario 014 |  |   |
| sangfor-af-v8-0-35r1 | mutation | network.block_ip | ok | 0 / 0 / 0 | 10 / [200] |   | network.block_ip scenario 010 | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-35r1 | mutation | network.unblock_ip | ok | 0 / 0 / 0 | 10 / [200] |   | M1 managed unblock and restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-45 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-af-v8-0-45 | probe | session.login | ok | 0 / 0 / 0 | 1 / [200] |   | session.login scenario 001 |  |   |
| sangfor-af-v8-0-48 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-af-v8-0-48 | probe | system.get | ok | 0 / 0 / 0 | 2 / [200] |   | system.get scenario 005 |  |   |
| sangfor-af-v8-0-48 | dataset | config-address-group | ok | 61 / 61 / 0 | 3 / [200] |   | config-address-group scenario 007 |  |   |
| sangfor-af-v8-0-48 | dataset | config-blacklist | ok | 51 / 51 / 0 | 3 / [200] |   | M1 two neutral blacklist rows |  |   |
| sangfor-af-v8-0-48 | dataset | config-policy | ok | 60 / 60 / 0 | 3 / [200] |   | config-policy scenario 009 |  |   |
| sangfor-af-v8-0-48 | dataset | event-network-session | ok | 60 / 60 / 0 | 3 / [200] |   | event-network-session scenario 010 |  |   |
| sangfor-af-v8-0-48 | readonly | allowlist.read | ok | 1 / 1 / 0 | 2 / [200] |   | allowlist.read scenario 004 |  |   |
| sangfor-af-v8-0-48 | readonly | blocklist.read | ok | 1 / 1 / 0 | 2 / [200] |   | M1 read managed group member |  |   |
| sangfor-af-v8-0-48 | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | device.health scenario 019 |  |   |
| sangfor-af-v8-0-48 | mutation | network.address_group.add_member | ok | 0 / 0 / 0 | 8 / [200] |   | audit scenario: internal/mock/r12c_test.go | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-48 | readonly | network.address_group.read | ok | 61 / 61 / 0 | 3 / [200] |   | network.address_group.read scenario 012 |  |   |
| sangfor-af-v8-0-48 | mutation | network.address_group.remove_member | ok | 0 / 0 / 0 | 8 / [200] |   | M1 remove managed member and restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-48 | mutation | network.block_ip | ok | 0 / 0 / 0 | 8 / [200] |   | network.block_ip scenario 013 | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-48 | readonly | network.policy.read | ok | 60 / 60 / 0 | 3 / [200] |   | network.policy.read scenario 015 |  |   |
| sangfor-af-v8-0-48 | mutation | network.session.block | 预期不适用（原 blocked） | 0 / 0 / 0 | 10 / [200] | rollback_unavailable 已终止的网络会话无法恢复；接口来自 8.0.95，须确认目标固件兼容  | audit scenario: internal/mock/r12c_test.go | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：包已明确声明不可逆：已终止的网络会话无法恢复；接口来自 8.0.95，须确认目标固件兼容 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| sangfor-af-v8-0-48 | mutation | network.unblock_ip | ok | 0 / 0 / 0 | 8 / [200] |   | M1 managed unblock and restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-48 | readonly | x-sangfor.block_time.read | ok | 1 / 1 / 0 | 2 / [200] |   | x-sangfor.block_time.read scenario 054 |  |   |
| sangfor-af-v8-0-48 | readonly | x-sangfor.policy_details.read | ok | 1 / 1 / 0 | 2 / [200] |   | M1 read an existing neutral policy |  |   |
| sangfor-af-v8-0-85 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-af-v8-0-85 | probe | system.get | ok | 0 / 0 / 0 | 2 / [200] |   | system.get scenario 005 |  |   |
| sangfor-af-v8-0-85 | dataset | config-address-group | ok | 61 / 61 / 0 | 3 / [200] |   | config-address-group scenario 007 |  |   |
| sangfor-af-v8-0-85 | dataset | config-blacklist | ok | 51 / 51 / 0 | 3 / [200] |   | M1 two neutral blacklist rows |  |   |
| sangfor-af-v8-0-85 | dataset | config-policy | ok | 60 / 60 / 0 | 3 / [200] |   | config-policy scenario 009 |  |   |
| sangfor-af-v8-0-85 | dataset | event-network-session | ok | 60 / 60 / 0 | 3 / [200] |   | event-network-session scenario 010 |  |   |
| sangfor-af-v8-0-85 | readonly | allowlist.read | ok | 1 / 1 / 0 | 2 / [200] |   | allowlist.read scenario 004 |  |   |
| sangfor-af-v8-0-85 | readonly | blocklist.read | ok | 1 / 1 / 0 | 2 / [200] |   | M1 read managed group member |  |   |
| sangfor-af-v8-0-85 | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | device.health scenario 019 |  |   |
| sangfor-af-v8-0-85 | mutation | network.address_group.add_member | ok | 0 / 0 / 0 | 8 / [200] |   | audit scenario: internal/mock/r12c_test.go | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-85 | readonly | network.address_group.read | ok | 61 / 61 / 0 | 3 / [200] |   | network.address_group.read scenario 012 |  |   |
| sangfor-af-v8-0-85 | mutation | network.address_group.remove_member | ok | 0 / 0 / 0 | 8 / [200] |   | M1 remove managed member and restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-85 | mutation | network.block_ip | ok | 0 / 0 / 0 | 8 / [200] |   | network.block_ip scenario 013 | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-85 | readonly | network.policy.read | ok | 60 / 60 / 0 | 3 / [200] |   | network.policy.read scenario 015 |  |   |
| sangfor-af-v8-0-85 | mutation | network.session.block | 预期不适用（原 blocked） | 0 / 0 / 0 | 10 / [200] | rollback_unavailable 已终止的网络会话无法恢复；接口来自 8.0.95，须确认目标固件兼容  | audit scenario: internal/mock/r12c_test.go | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：包已明确声明不可逆：已终止的网络会话无法恢复；接口来自 8.0.95，须确认目标固件兼容 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| sangfor-af-v8-0-85 | mutation | network.unblock_ip | ok | 0 / 0 / 0 | 8 / [200] |   | M1 managed unblock and restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-85 | readonly | x-sangfor.block_time.read | ok | 1 / 1 / 0 | 2 / [200] |   | x-sangfor.block_time.read scenario 069 |  |   |
| sangfor-af-v8-0-85 | readonly | x-sangfor.policy_details.read | ok | 1 / 1 / 0 | 2 / [200] |   | M1 read an existing neutral policy |  |   |
| sangfor-af-v8-0-95 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-af-v8-0-95 | probe | session.keepalive | ok | 0 / 0 / 0 | 2 / [200] |   | session.keepalive scenario 003 |  |   |
| sangfor-af-v8-0-95 | dataset | config-address-group | ok | 61 / 61 / 0 | 3 / [200] |   | config-address-group scenario 044 |  |   |
| sangfor-af-v8-0-95 | dataset | config-blacklist | ok | 51 / 51 / 0 | 3 / [200] |   | M1 two neutral blacklist rows |  |   |
| sangfor-af-v8-0-95 | dataset | config-policy | ok | 60 / 60 / 0 | 3 / [200] |   | config-policy scenario 045 |  |   |
| sangfor-af-v8-0-95 | dataset | event-network-session | ok | 60 / 60 / 0 | 3 / [200] |   | event-network-session scenario 046 |  |   |
| sangfor-af-v8-0-95 | readonly | allowlist.read | ok | 1 / 1 / 0 | 2 / [200] |   | allowlist.read scenario 058 |  |   |
| sangfor-af-v8-0-95 | readonly | blocklist.read | ok | 51 / 51 / 0 | 3 / [200] |   | blocklist.read scenario 057 |  |   |
| sangfor-af-v8-0-95 | readonly | network.address_group.read | ok | 61 / 61 / 0 | 3 / [200] |   | network.address_group.read scenario 059 |  |   |
| sangfor-af-v8-0-95 | mutation | network.block_ip | ok | 0 / 0 / 0 | 10 / [200] |   | network.block_ip scenario 047 | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-af-v8-0-95 | readonly | network.policy.read | ok | 60 / 60 / 0 | 3 / [200] |   | network.policy.read scenario 060 |  |   |
| sangfor-af-v8-0-95 | mutation | network.session.block | 预期不适用（原 blocked） | 0 / 0 / 0 | 10 / [200] | rollback_unavailable 网络会话终止后不能恢复  | network.session.block scenario 061 | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：包已明确声明不可逆：网络会话终止后不能恢复 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| sangfor-af-v8-0-95 | mutation | network.unblock_ip | ok | 0 / 0 / 0 | 10 / [200] |   | M1 managed unblock and restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| sangfor-atrust-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-atrust-v3 | probe | auth_server.list | ok | 0 / 0 / 0 | 1 / [200] |   | auth_server.list scenario 018 |  |   |
| sangfor-atrust-v3 | dataset | asset-account | ok | 60 / 60 / 0 | 1 / [200] |   | asset-account scenario 001 |  |   |
| sangfor-atrust-v3 | dataset | asset-host | ok | 60 / 60 / 0 | 1 / [200] |   | asset-host scenario 003 |  |   |
| sangfor-atrust-v3 | dataset | asset-online-account | ok | 60 / 60 / 0 | 1 / [200] |   | asset-online-account scenario 005 |  |   |
| sangfor-atrust-v3 | dataset | config-group | ok | 1 / 1 / 0 | 1 / [200] |   | config-group scenario 007 |  |   |
| sangfor-atrust-v3 | dataset | config-resource | ok | 1 / 1 / 0 | 1 / [200] |   | config-resource scenario 009 |  |   |
| sangfor-atrust-v3 | dataset | config-resource-group | ok | 1 / 1 / 0 | 1 / [200] |   | config-resource-group scenario 011 |  |   |
| sangfor-atrust-v3 | dataset | config-role | ok | 1 / 1 / 0 | 1 / [200] |   | config-role scenario 013 |  |   |
| sangfor-atrust-v3 | dataset | config-user-directory | ok | 2 / 2 / 0 | 1 / [200] |   | config-user-directory scenario 015 |  |   |
| sangfor-atrust-v3 | mutation | identity.session.kickout | 预期不适用（原 blocked） | 0 / 0 / 0 | 5 / [200] | rollback_unavailable 已结束的登录会话无法恢复  | R19b CN-005 kickout specific session only | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：包已明确声明不可逆：已结束的登录会话无法恢复 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| sangfor-atrust-v3 | readonly | x-sangfor.device_details.read | ok | 1 / 1 / 0 | 1 / [200] |   | x-sangfor.device_details.read scenario 014 |  |   |
| sangfor-atrust-v3 | readonly | x-sangfor.directory_details.read | ok | 1 / 1 / 0 | 1 / [200] |   | x-sangfor.directory_details.read scenario 016 |  |   |
| sangfor-atrust-v3 | readonly | x-sangfor.group_details.read | ok | 1 / 1 / 0 | 1 / [200] |   | x-sangfor.group_details.read scenario 018 |  |   |
| sangfor-atrust-v3 | readonly | x-sangfor.resource_details.read | ok | 1 / 1 / 0 | 1 / [200] |   | x-sangfor.resource_details.read scenario 020 |  |   |
| sangfor-atrust-v3 | readonly | x-sangfor.role_details.read | ok | 1 / 1 / 0 | 1 / [200] |   | x-sangfor.role_details.read scenario 022 |  |   |
| sangfor-atrust-v3 | readonly | x-sangfor.user_details.read | ok | 1 / 1 / 0 | 1 / [200] |   | x-sangfor.user_details.read scenario 024 |  |   |
| sangfor-sip | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-sip | probe | security_event.list | ok | 0 / 0 / 0 | 2 / [200] |   | security_event.list scenario 019 |  |   |
| sangfor-sip | dataset | sip-get-plaintext-transmissions | ok | 1 / 1 / 0 | 2 / [200] |   | sip-get-plaintext-transmissions scenario 013 |  |   |
| sangfor-sip | dataset | sip-get-risk-business | ok | 1 / 1 / 0 | 2 / [200] |   | sip-get-risk-business scenario 015 |  |   |
| sangfor-sip | dataset | sip-get-risk-terminals | ok | 1 / 1 / 0 | 2 / [200] |   | sip-get-risk-terminals scenario 017 |  |   |
| sangfor-sip | dataset | sip-get-servers | ok | 1 / 1 / 0 | 2 / [200] |   | sip-get-servers scenario 020 |  |   |
| sangfor-sip | dataset | sip-get-terminals | ok | 1 / 1 / 0 | 2 / [200] |   | sip-get-terminals scenario 022 |  |   |
| sangfor-sip | dataset | sip-get-vulnerabilities | ok | 1 / 1 / 0 | 2 / [200] |   | sip-get-vulnerabilities scenario 024 |  |   |
| sangfor-sip | dataset | sip-get-weak-passwords | ok | 1 / 1 / 0 | 2 / [200] |   | sip-get-weak-passwords scenario 026 |  |   |
| sangfor-sip | readonly | x-sangfor.sip.get_ipgroups.read | ok | 1 / 1 / 0 | 2 / [200] |   | operation input: ipgroup.list scenario 012 |  |   |
| sangfor-sip | readonly | x-sangfor.sip.get_security_events.read | ok | 1 / 1 / 0 | 2 / [200] |   | x-sangfor.sip.get_security_events.read scenario 002 |  |   |
| sangfor-xdr-apps-api | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-xdr-apps-api | probe | product_info.get | ok | 0 / 0 / 0 | 1 / [200] |   | product_info.get scenario 082 |  |   |
| sangfor-xdr-apps-api | dataset | asset-get-active-assets | ok | 1 / 1 / 0 | 1 / [200] |   | asset-get-active-assets scenario 091 |  |   |
| sangfor-xdr-apps-api | dataset | asset-list-assets | ok | 1 / 1 / 0 | 1 / [200] |   | asset-list-assets scenario 088 |  |   |
| sangfor-xdr-apps-api | dataset | asset-list-assets-saas | ok | 1 / 1 / 0 | 1 / [200] |   | asset-list-assets-saas scenario 090 |  |   |
| sangfor-xdr-apps-api | dataset | asset-list-assets-v1 | ok | 1 / 1 / 0 | 1 / [200] |   | asset-list-assets-v1 scenario 089 |  |   |
| sangfor-xdr-apps-api | dataset | incident-list-alerts | ok | 1 / 1 / 0 | 1 / [200] |   | incident-list-alerts scenario 093 |  |   |
| sangfor-xdr-apps-api | dataset | incident-list-incidents | ok | 1 / 1 / 0 | 1 / [200] |   | incident-list-incidents scenario 092 |  |   |
| sangfor-xdr-apps-api | dataset | vulnerability-list-vulnerabilities | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability-list-vulnerabilities scenario 094 |  |   |
| sangfor-xdr-apps-api | mutation | host.isolate | 预期不适用（原 blocked） | 0 / 0 / 0 | 1 / [200] | rollback_unavailable Submission has no authoritative pre-state and no safe ownership-aware reversal. Treat as L2; no TTL or automatic rollback.  | host.isolate scenario 086 | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：Submission has no authoritative pre-state and no safe ownership-aware reversal. Treat as L2; no TTL or automatic rollback. 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| sangfor-xdr-apps-api | mutation | network.block_ip | 预期不适用（原 blocked） | 0 / 0 / 0 | 1 / [200] | rollback_unavailable Submission has no authoritative pre-state and no safe ownership-aware reversal. Treat as L2; no TTL or automatic rollback.  | network.block_ip scenario 084 | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：Submission has no authoritative pre-state and no safe ownership-aware reversal. Treat as L2; no TTL or automatic rollback. 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| sangfor-xdr-apps-api | readonly | x-sangfor.response.get_task_result.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: task_result.get scenario 038 |  |   |
| sangfor-xdr-apps-api | readonly | x-sangfor.response.get_task_status.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: task_status.get scenario 037 |  |   |
| sangfor-xdr-apps-api | readonly | x-sangfor.threatexpert.get_product_info.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: product_info.get scenario 082 |  |   |
| sangfor-xdr-v2-0-45 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-xdr-v2-0-45 | probe | asset.list | ok | 0 / 0 / 0 | 1 / [200] |   | asset.list scenario 003 |  |   |
| sangfor-xdr-v2-0-45 | readonly | x-sangfor.v2.get_alert_context.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: alert_context.get scenario 006 |  |   |
| sangfor-xdr-v2-0-45 | readonly | x-sangfor.v2.get_incident_context.read | ok | 1 / 1 / 0 | 7 / [200] |   | x-sangfor.v2.get_incident_context.read scenario 014 |  |   |
| sangfor-xdr-v2-0-45 | readonly | x-sangfor.v2.search_alerts.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: alert.list scenario 002 |  |   |
| sangfor-xdr-v2-0-45 | readonly | x-sangfor.v2.search_assets.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: asset.list scenario 003 |  |   |
| sangfor-xdr-v2-0-45 | readonly | x-sangfor.v2.search_incidents.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: incident.list scenario 001 |  |   |
| sangfor-xdr-v2-0-45 | readonly | x-sangfor.v2.search_risk_hosts.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: risk_host.list scenario 004 |  |   |
| sangfor-xdr-v2-0-45 | readonly | x-sangfor.v2.search_vulnerabilities.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: vulnerability.list scenario 005 |  |   |
| sangfor-xdr-v2-2 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| sangfor-xdr-v2-2 | probe | allow_list.list | ok | 0 / 0 / 0 | 1 / [200] |   | allow_list.list scenario 051 |  |   |
| sangfor-xdr-v2-2 | dataset | alerts | ok | 21 / 21 / 0 | 2 / [200] |   | alerts scenario 001 |  |   |
| das-apt | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| das-apt | probe | assets.list | ok | 0 / 0 / 0 | 1 / [200] |   | assets.list protocol |  |   |
| das-apt | dataset | asset-host | ok | 1 / 1 / 0 | 1 / [200] |   | asset-host normalized current state |  |   |
| das-gateway-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| das-gateway-v3 | probe | probe.unavailable | 预期不适用（原 blocked） | 0 / 0 / 0 | 0 / [] | probe_unavailable  | schema defaults |  | no_readonly_probe：仅确认封禁和解封写接口；probe.unavailable 是隐藏占位操作，不能作为只读探针执行。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| ailpha-platform | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| ailpha-platform | probe | alarms.list | ok | 0 / 0 / 0 | 1 / [200] |   | alarms.list request and response contract |  |   |
| ailpha-platform | dataset | config-linkage-strategies | ok | 1 / 1 / 0 | 1 / [200] |   | config-linkage-strategies normalized current state |  |   |
| ailpha-platform | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: alarms.list request and response contract |  |   |
| das-dbaudit | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| das-dbaudit | probe | listipfilters | ok | 0 / 0 / 0 | 1 / [200] |   | ListIPFilters request contract |  |   |
| dbappsecurity-mingyu-waf | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| dbappsecurity-mingyu-waf | probe | site.list | ok | 0 / 0 / 0 | 3 / [200] |   | site.list request contract |  |   |
| dbappsecurity-mingyu-waf | dataset | config-site | ok | 1 / 1 / 0 | 3 / [200] |   | config-site normalized row |  |   |
| dbappsecurity-mingyu-waf | readonly | allowlist.read | 预期不适用（原 gap） | 0 / 0 / 0 | 3 / [200] | empty_data  | operation input: allow.list request contract |  | initial_state：默认写入夹具必须保持空白名单，否则包的写前保护拒绝封禁和解封。独立白名单夹具真实读取两条记录，并验证有白名单时写入被拒绝；本项仅是默认夹具的非空断言不适用。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_inventory_test.go#TestM1MingyuAllowlistRefusesWrites  |
| dbappsecurity-mingyu-waf | readonly | blocklist.read | ok | 2 / 2 / 0 | 3 / [200] |   | operation input: block.list request contract |  |   |
| dbappsecurity-mingyu-waf | readonly | device.health | ok | 1 / 1 / 0 | 3 / [200] |   | operation input: site.list request contract |  |   |
| dbappsecurity-mingyu-waf | mutation | network.block_ip | ok | 0 / 0 / 0 | 13 / [200] |   | audit reserved target | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| dbappsecurity-mingyu-waf | mutation | network.unblock_ip | ok | 0 / 0 / 0 | 13 / [200] |   | M1 managed unblock and restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| dbappsecurity-mingyu-waf | readonly | waf.site.read | ok | 1 / 1 / 0 | 3 / [200] |   | operation input: site.list request contract |  |   |
| nsfocus-ads-v4-5-r90-f06 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| nsfocus-ads-v4-5-r90-f06 | probe | blacklist.add | 预期不适用（原 blocked） | 0 / 0 / 0 | 0 / [] | probe_unavailable  | blacklist.add accepts HTTP 200 |  | no_readonly_probe：已发布黑名单新增和删除写接口，没有可安全读取的探针。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| nsfocus-ads-v4-5-r90-f06 | mutation | network.block_ip | 预期不适用（原 blocked） | 0 / 0 / 0 | 1 / [200] | rollback_unavailable 只确认设备接收封禁；来源没有黑名单读取和可验证恢复接口，必须 L2 审批且不支持 TTL。  | governed block accepts duplicate acknowledgment | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：只确认设备接收封禁；来源没有黑名单读取和可验证恢复接口，必须 L2 审批且不支持 TTL。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| nsfocus-ids-v5-6-r10-f02 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| nsfocus-ids-v5-6-r10-f02 | probe | events.html | ok | 0 / 0 / 0 | 1 / [200] |   | events.html protocol |  |   |
| nsfocus-nips-v5-6-r11 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| nsfocus-nips-v5-6-r11 | probe | blacklist.list | ok | 0 / 0 / 0 | 2 / [200] |   | blacklist.list protocol |  |   |
| nsfocus-nips-v5-6-r11 | readonly | blocklist.read | ok | 2 / 2 / 0 | 2 / [200] |   | M1 populated readonly inventory |  |   |
| nsfocus-rsas-v6-0r04f04 | mock | start | blocked | 0 / 0 / 0 | 0 / [] | no_mock  |  |  | 无注册 mock；按既有包事实自写认证、接口及状态机，补 Demo 规格和调用回归 1–3 人日 |
| nsfocus-rsas-v6-0r04f04 | probe | system.status | blocked | 0 / 0 / 0 | 0 / [] | no_mock  |  |  | 无注册 mock；按既有包事实自写认证、接口及状态机，补 Demo 规格和调用回归 1–3 人日 |
| nsfocus-rsas-v6-0r04f04 | dataset | audit-logs | blocked | 0 / 0 / 0 | 0 / [] | no_mock  |  |  | 无注册 mock；按既有包事实自写认证、接口及状态机，补 Demo 规格和调用回归 1–3 人日 |
| nsfocus-rsas-v6-0r04f04 | dataset | scan-baselines | blocked | 0 / 0 / 0 | 0 / [] | no_mock  |  |  | 无注册 mock；按既有包事实自写认证、接口及状态机，补 Demo 规格和调用回归 1–3 人日 |
| nsfocus-rsas-v6-0r04f04 | dataset | scan-vulnerabilities | blocked | 0 / 0 / 0 | 0 / [] | no_mock  |  |  | 无注册 mock；按既有包事实自写认证、接口及状态机，补 Demo 规格和调用回归 1–3 人日 |
| nsfocus-rsas-v6-0r04f04 | dataset | scan-weak-passwords | blocked | 0 / 0 / 0 | 0 / [] | no_mock  |  |  | 无注册 mock；按既有包事实自写认证、接口及状态机，补 Demo 规格和调用回归 1–3 人日 |
| nsfocus-rsas-v6-0r04f04 | readonly | device.health | blocked | 0 / 0 / 0 | 0 / [] | no_mock  |  |  | 无注册 mock；按既有包事实自写认证、接口及状态机，补 Demo 规格和调用回归 1–3 人日 |
| nsfocus-rsas-v6-0r04f04 | readonly | device.status.read | blocked | 0 / 0 / 0 | 0 / [] | no_mock  |  |  | 无注册 mock；按既有包事实自写认证、接口及状态机，补 Demo 规格和调用回归 1–3 人日 |
| nsfocus-rsas-v6-0r04f04sp09 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| nsfocus-rsas-v6-0r04f04sp09 | probe | listactivetasks | ok | 0 / 0 / 0 | 1 / [200] |   | ListActiveTasks request contract |  |   |
| nsfocus-rsas-v6-0r04f04sp09 | readonly | device.status.read | ok | 1 / 1 / 0 | 1 / [200] |   | device status capability maps version |  |   |
| nsfocus-waf-v6-0-7 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| nsfocus-waf-v6-0-7 | probe | policy.list | ok | 0 / 0 / 0 | 2 / [200] |   | policy.list request contract |  |   |
| nsfocus-waf-v6-0-7 | dataset | config-policy | ok | 2 / 2 / 0 | 2 / [200] |   | M1 two neutral policy rows |  |   |
| nsfocus-waf-v6-0-7 | readonly | blocklist.read | ok | 2 / 2 / 0 | 2 / [200] |   | operation input: policy.list request contract |  |   |
| nsfocus-waf-v6-0-7 | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | operation input: policy.list request contract |  |   |
| nsfocus-waf-v6-0-7 | mutation | network.block_ip | ok | 0 / 0 / 0 | 10 / [200] |   | audit reserved target | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| nsfocus-waf-v6-0-7 | mutation | network.unblock_ip | ok | 0 / 0 / 0 | 10 / [200] |   | M1 managed unblock and restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| venus-tar | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| venus-tar | probe | getcurrentuser | ok | 0 / 0 / 0 | 3 / [200] |   | RPC GetCurrentUser |  |   |
| venus-tar | dataset | assets | ok | 1 / 1 / 0 | 3 / [200] |   | D32 asset row |  |   |
| venus-tar | readonly | device.health | ok | 1 / 1 / 0 | 3 / [200] |   | M1 health schema |  |   |
| venus-tar | readonly | x-venus.alarms.total.read | ok | 1 / 1 / 0 | 3 / [200] |   | alarm count capability |  |   |
| venus-ads-v3-6 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| venus-ads-v3-6 | probe | blacklist.add | 预期不适用（原 blocked） | 0 / 0 / 0 | 0 / [] | probe_unavailable  | blacklist.add protocol |  | no_readonly_probe：已发布黑名单新增和删除写接口，没有只读查询。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| venus-ads-v3-6 | mutation | network.block_ip | 预期不适用（原 blocked） | 0 / 0 / 0 | 2 / [200] | rollback_unavailable 仅确认提交封禁；没有读取接口以恢复先前状态。L2 审批，不支持 TTL。  | irreversible block acknowledgment | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：仅确认提交封禁；没有读取接口以恢复先前状态。L2 审批，不支持 TTL。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| venus-ips-v6079 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| venus-ips-v6079 | probe | getsoftwarestatus | ok | 0 / 0 / 0 | 2 / [200] |   | RPC GetSoftwareStatus |  |   |
| venus-ips-v6079 | readonly | blocklist.read | ok | 2 / 2 / 0 | 2 / [200] |   | M1 populated readonly inventory |  |   |
| venus-ips-v6079 | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | M1 health schema |  |   |
| venus-ips-v6079 | readonly | device.status.read | ok | 1 / 1 / 0 | 3 / [200] |   | runtime status golden contract |  |   |
| venus-ips-v6079 | mutation | x-venus.domain.block | 预期不适用（原 blocked） | 0 / 0 / 0 | 6 / [200] | rollback_unavailable 来源未确认托管标记与原生期限单位；自动删除可能移除他人策略。本 L2 操作不提供回滚或平台 TTL。  | domain block full L2 chain | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：包已明确声明不可逆：来源未确认托管标记与原生期限单位；自动删除可能移除他人策略。本 L2 操作不提供回滚或平台 TTL。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| qiming-tianqing-waf | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qiming-tianqing-waf | probe | session.login | ok | 0 / 0 / 0 | 1 / [200] |   | session.login safe projection |  |   |
| qiming-tianqing-waf | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | M1 health schema |  |   |
| venus-maf | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| venus-maf | probe | sites.list | ok | 0 / 0 / 0 | 1 / [200] |   | sites.list |  |   |
| venus-maf | readonly | x-venus.sites.read | ok | 2 / 2 / 0 | 1 / [200] |   | M1 populated readonly inventory |  |   |
| leadsec-tam | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| leadsec-tam | probe | read100 | ok | 0 / 0 / 0 | 2 / [200] |   | read100 request contract |  |   |
| leadsec-tam | mutation | x-leadsec.blacklist.add | 预期不适用（原 blocked） | 0 / 0 / 0 | 6 / [200] | rollback_unavailable 固定来源没有删除接口；永久条目须在设备上人工移除  | irreversible L2 chain snapshots applies verifies | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：包已明确声明不可逆：固定来源没有删除接口；永久条目须在设备上人工移除 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m2-mock-report.md  |
| leadsec-waf | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| leadsec-waf | probe | session.login | ok | 0 / 0 / 0 | 1 / [200] |   | session.login safe projection |  |   |
| leadsec-waf | dataset | config-blacklist | ok | 2 / 2 / 0 | 2 / [200] |   | config-blacklist collected state |  |   |
| leadsec-waf | dataset | config-whitelist | ok | 2 / 2 / 0 | 2 / [200] |   | config-whitelist collected state |  |   |
| leadsec-waf | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health preserves safe raw evidence |  |   |
| topsec-edr | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| topsec-edr | probe | system.info | ok | 0 / 0 / 0 | 2 / [200] |   | system.info encrypted session protocol |  |   |
| topsec-edr | dataset | asset-host | ok | 1 / 1 / 0 | 2 / [200] |   | asset-host uses collection time |  |   |
| topsec-fw-2u | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| topsec-fw-2u | probe | blacklist.add | 预期不适用（原 blocked） | 0 / 0 / 0 | 0 / [] | probe_unavailable  | blacklist.add |  | no_readonly_probe：登录、会话激活、封禁、解封和退出均声明为写操作，没有已确认只读探针。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| topsec-fw-5u | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| topsec-fw-5u | probe | blacklist.add | 预期不适用（原 blocked） | 0 / 0 / 0 | 0 / [] | probe_unavailable  | blacklist.add |  | no_readonly_probe：登录、会话刷新、封禁、解封和退出均声明为写操作，没有已确认只读探针。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| topsec-fw-v3-7-6 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| topsec-fw-v3-7-6 | probe | blacklist.add | 预期不适用（原 blocked） | 0 / 0 / 0 | 0 / [] | probe_unavailable  | blacklist.add |  | no_readonly_probe：登录、封禁、解封和退出均声明为写操作，没有已确认只读探针。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| topsec-waf-v3-2294-20238 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| topsec-waf-v3-2294-20238 | probe | blacklist.list | ok | 0 / 0 / 0 | 3 / [200] |   | blacklist.list |  |   |
| topsec-waf-v3-262406-30229 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| topsec-waf-v3-262406-30229 | probe | ip_groups.show | ok | 0 / 0 / 0 | 1 / [200] |   | ip_groups.show |  |   |
| chaitin-muyun-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| chaitin-muyun-v3 | probe | cloudwalker_setting.get_product_info | ok | 0 / 0 / 0 | 1 / [200] |   | m2-mock cloudwalker_setting.get_product_info |  |   |
| chaitin-dsensor-vds-s-h-40-25-07-001 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| chaitin-dsensor-vds-s-h-40-25-07-001 | probe | query_dsensor_cpumem_stat | ok | 0 / 0 / 0 | 1 / [200] |   | query_dsensor_cpumem_stat protocol |  |   |
| chaitin-dsensor-vds-s-h-40-25-07-001 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health binding |  |   |
| chaitin-cloudatlas | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| chaitin-cloudatlas | probe | list.enterprise.subjects | ok | 0 / 0 / 0 | 1 / [200] |   | ListEnterpriseSubjects protocol |  |   |
| chaitin-cloudatlas | dataset | intel-domain | ok | 1 / 1 / 0 | 1 / [200] |   | intel-domain current-state IOC translation |  |   |
| chaitin-cloudatlas | dataset | intel-ip | ok | 1 / 1 / 0 | 1 / [200] |   | intel-ip current-state IOC translation |  |   |
| chaitin-cloudatlas | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health binding |  |   |
| chaitin-answer-platform-v25-05-001 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| chaitin-answer-platform-v25-05-001 | probe | search_assets | ok | 0 / 0 / 0 | 3 / [200] |   | search_assets native request |  |   |
| chaitin-answer-platform-v25-05-001 | dataset | asset-inventory | ok | 205 / 205 / 0 | 3 / [200] |   | asset-inventory golden rows |  |   |
| chaitin-answer-platform-v25-05-001 | readonly | blocklist.read | ok | 2 / 2 / 0 | 2 / [200] |   | operation input: search_block_rules native request |  |   |
| chaitin-answer-platform-v25-05-001 | readonly | device.health | ok | 1 / 1 / 0 | 3 / [200] |   | device health capability |  |   |
| chaitin-answer-platform-v25-05-001 | mutation | network.block_ip | ok | 0 / 0 / 0 | 9 / [200] |   | managed block apply verify rollback | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| chaitin-t-answer-ndr | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| chaitin-t-answer-ndr | probe | list_assets | ok | 0 / 0 / 0 | 2 / [200] |   | list_assets native request |  |   |
| chaitin-t-answer-ndr | dataset | alert-detections | ok | 1 / 1 / 0 | 1 / [200] |   | alert-detections golden rows |  |   |
| chaitin-t-answer-ndr | dataset | asset-inventory | ok | 205 / 205 / 0 | 2 / [200] |   | asset-inventory golden rows |  |   |
| chaitin-t-answer-ndr | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | device health capability |  |   |
| chaitin-cosmos | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| chaitin-cosmos | probe | logs.list | ok | 0 / 0 / 0 | 1 / [200] |   | logs.list request and response contract |  |   |
| chaitin-cosmos | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: logs.list request and response contract |  |   |
| chaitin-cloudwalker | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| chaitin-cloudwalker | probe | listclusters | ok | 0 / 0 / 0 | 1 / [200] |   | ListClusters request contract |  |   |
| chaitin-cloudwalker | dataset | vulnerability-cluster | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability-cluster normalization |  |   |
| chaitin-cloudwalker | dataset | vulnerability-microservice | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability-microservice normalization |  |   |
| chaitin-dongjian-v2-8 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| chaitin-dongjian-v2-8 | probe | project.get | ok | 0 / 0 / 0 | 1 / [200] |   | m2-mock project.get |  |   |
| chaitin-jianwei-vuln | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| chaitin-jianwei-vuln | probe | listassets | ok | 0 / 0 / 0 | 1 / [200] |   | ListAssets request contract |  |   |
| chaitin-safeline-v1-0-0 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| chaitin-safeline-v1-0-0 | probe | system.profile | ok | 0 / 0 / 0 | 1 / [200] |   | merged-001-006: system.profile |  |   |
| chaitin-safeline-v1-0-0 | dataset | alert-attack-aggregate | ok | 60 / 60 / 0 | 1 / [200] |   | merged-001-004: alert-attack-aggregate |  |   |
| chaitin-safeline-v1-0-0 | dataset | config-address-group | ok | 61 / 61 / 0 | 2 / [200] |   | merged-001-007: config-address-group |  |   |
| chaitin-safeline-v1-0-0 | dataset | config-detector | ok | 1 / 1 / 0 | 1 / [200] |   | merged-001-008: config-detector |  |   |
| chaitin-safeline-v1-0-0 | dataset | metric-attack | ok | 60 / 60 / 0 | 1 / [200] |   | merged-001-013: metric-attack |  |   |
| chaitin-safeline-v1-0-0 | readonly | blocklist.read | 预期不适用（原 gap） | 0 / 0 / 0 | 1 / [200] | empty_data  | merged-001-020: blocklist.read |  | initial_state：演示托管组 17 初始为空；逐项全新实例没有封禁或加入组的前置状态。独立生命周期测试先实际添加，再读取、移除并真实回滚恢复，不预置故事目标或将幂等跳过视作写入。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_core_test.go#TestM2SafelineGroupRemovalRestoresMember  |
| chaitin-safeline-v1-0-0 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | merged-001-021: device.health |  |   |
| chaitin-safeline-v1-0-0 | mutation | network.address_group.add_member | ok | 0 / 0 / 0 | 6 / [200] |   | audit scenario: internal/mock/r12c_test.go | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| chaitin-safeline-v1-0-0 | readonly | network.address_group.read | ok | 61 / 61 / 0 | 2 / [200] |   | merged-001-003: network.address_group.read |  |   |
| chaitin-safeline-v1-0-0 | mutation | network.address_group.remove_member | 预期不适用（原 gap） | 0 / 0 / 0 | 4 / [200] | write_not_exercised  | audit scenario: internal/mock/r12c_test.go | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：演示托管组 17 初始为空；逐项全新实例没有封禁或加入组的前置状态。独立生命周期测试先实际添加，再读取、移除并真实回滚恢复，不预置故事目标或将幂等跳过视作写入。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_core_test.go#TestM2SafelineGroupRemovalRestoresMember  |
| chaitin-safeline-v1-0-0 | mutation | network.block_ip | ok | 0 / 0 / 0 | 6 / [200] |   | merged-001-014: network.block_ip | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| chaitin-safeline-v1-0-0 | mutation | network.unblock_ip | 预期不适用（原 gap） | 0 / 0 / 0 | 4 / [200] | write_not_exercised  | merged-001-016: network.unblock_ip | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：演示托管组 17 初始为空；逐项全新实例没有封禁或加入组的前置状态。独立生命周期测试先实际添加，再读取、移除并真实回滚恢复，不预置故事目标或将幂等跳过视作写入。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_core_test.go#TestM2CoreRemovalNeedsManagedState  |
| chaitin-safeline-v1-0-0 | readonly | x-chaitin.waf.attack_log.read | ok | 1 / 1 / 0 | 1 / [200] |   | merged-001-009: x-chaitin.waf.attack_log.read |  |   |
| threatbook-claudsandbox-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-claudsandbox-v3 | probe | file.report | ok | 0 / 0 / 0 | 1 / [200] |   | GetFileReport request contract |  |   |
| threatbook-claudsandbox-v3 | dataset | intel-file-report | ok | 1 / 1 / 0 | 1 / [200] |   | intel-file-report normalized rows and pushdown |  |   |
| threatbook-claudsandbox-v3 | readonly | x-threatbook.claudsandbox_v3.file.engines | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: GetMultiEnginesReport request contract |  |   |
| threatbook-claudsandbox-v3 | readonly | x-threatbook.claudsandbox_v3.file.report | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: GetFileReport request contract |  |   |
| threatbook-onesandbox-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-onesandbox-v3 | probe | file_queue.read | ok | 0 / 0 / 0 | 1 / [200] |   | 协议验收 file_queue.read / c1-wire / 2 |  |   |
| threatbook-onesec-v2-8-2 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-onesec-v2-8-2 | probe | dns_public_ip.list | ok | 0 / 0 / 0 | 1 / [200] |   | 协议验收 dns_public_ip.list / merged-001 / 9 |  |   |
| threatbook-onesig-v2-5-3-20250710 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-onesig-v2-5-3-20250710 | probe | basic_version.read | ok | 0 / 0 / 0 | 3 / [200] |   | 协议验收 basic_version.read / merged-001 / 62 |  |   |
| threatbook-onesig-v2-5-3-20250710 | dataset | config-inbound-blocklist | ok | 60 / 60 / 0 | 1 / [200] |   | 协议验收 probe / merged-001 / 3 |  |   |
| threatbook-onesig-v2-5-3-20250710 | readonly | blocklist.read | ok | 60 / 60 / 0 | 1 / [200] |   | M2 inventory without incident target filter |  |   |
| threatbook-onesig-v2-5-3-20250710 | mutation | network.block_ip | ok | 0 / 0 / 0 | 7 / [200] |   | audit reserved target | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| threatbook-onesig-v2-5-3-20250710 | mutation | network.unblock_ip | 预期不适用（原 gap） | 0 / 0 / 0 | 5 / [200] | write_not_exercised  | audit reserved target | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：每项全新实例中的样例目标尚未封禁，解封及补偿按幂等条件跳过。真实生命周期测试先封禁再解封、恢复并读回；恢复分配新条目 ID，清理通过新的受治理解封完成，保持旧快照不能删除替换对象的保护。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_core_test.go#TestM2CoreRemovalNeedsManagedState  |
| threatbook-onesig-v2-5-3-20250710 | readonly | x-threatbook.asset_groups.read | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / merged-004 / 9 |  |   |
| threatbook-onesig-v2-5-3-20250710 | readonly | x-threatbook.assets.read | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / merged-004 / 11 |  |   |
| threatbook-onesig-v2-5-3-20250710 | readonly | x-threatbook.global_blacklist.read | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / merged-004 / 13 |  |   |
| threatbook-onesig-v2-5-3-20250710 | readonly | x-threatbook.global_whitelist.read | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / merged-004 / 15 |  |   |
| threatbook-onesig-v2-5-3-20250710 | readonly | x-threatbook.http_blacklist.read | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / merged-004 / 17 |  |   |
| threatbook-onesig-v2-5-3-20260321 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-onesig-v2-5-3-20260321 | probe | basic_version.read | ok | 0 / 0 / 0 | 4 / [200] |   | 协议验收 basic_version.read / merged-001 / 62 |  |   |
| threatbook-onesig-v2-5-3-20260321 | dataset | config-inbound-blocklist | ok | 60 / 60 / 0 | 1 / [200] |   | 协议验收 probe / merged-001 / 3 |  |   |
| threatbook-onesig-v2-5-3-20260321 | readonly | blocklist.read | ok | 60 / 60 / 0 | 1 / [200] |   | M2 inventory without incident target filter |  |   |
| threatbook-onesig-v2-5-3-20260321 | mutation | network.block_ip | ok | 0 / 0 / 0 | 7 / [200] |   | audit reserved target | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| threatbook-onesig-v2-5-3-20260321 | mutation | network.unblock_ip | 预期不适用（原 gap） | 0 / 0 / 0 | 5 / [200] | write_not_exercised  | audit reserved target | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：每项全新实例中的样例目标尚未封禁，解封及补偿按幂等条件跳过。真实生命周期测试先封禁再解封、恢复并读回；恢复分配新条目 ID，清理通过新的受治理解封完成，保持旧快照不能删除替换对象的保护。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_core_test.go#TestM2CoreRemovalNeedsManagedState  |
| threatbook-onesig-v2-5-3-20260321 | readonly | x-threatbook.asset_groups.read | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / merged-004 / 9 |  |   |
| threatbook-onesig-v2-5-3-20260321 | readonly | x-threatbook.assets.read | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / merged-004 / 11 |  |   |
| threatbook-onesig-v2-5-3-20260321 | readonly | x-threatbook.global_blacklist.read | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / merged-004 / 13 |  |   |
| threatbook-onesig-v2-5-3-20260321 | readonly | x-threatbook.global_whitelist.read | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / merged-004 / 15 |  |   |
| threatbook-onesig-v2-5-3-20260321 | readonly | x-threatbook.http_blacklist.read | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / merged-004 / 17 |  |   |
| threatbook-hfish | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-hfish | probe | attacks.ips | ok | 0 / 0 / 0 | 1 / [200] |   | ListAttackIPs request contract |  |   |
| threatbook-hfish | dataset | event-honeypot | ok | 1 / 1 / 0 | 1 / [200] |   | event-honeypot normalized rows and pushdown |  |   |
| threatbook-hfish | dataset | intel-attack-ip | ok | 1 / 1 / 0 | 1 / [200] |   | intel-attack-ip normalized rows and pushdown |  |   |
| threatbook-hfish | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: GetSystemInfo request contract |  |   |
| threatbook-hfish | readonly | x-threatbook.hfish.attacks.details | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: ListAttackDetails request contract |  |   |
| threatbook-hfish | readonly | x-threatbook.hfish.attacks.ips | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: ListAttackIPs request contract |  |   |
| threatbook-hfish | readonly | x-threatbook.hfish.system.info | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: GetSystemInfo request contract |  |   |
| threatbook-cloudapi-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-cloudapi-v3 | probe | ip.reputation | ok | 0 / 0 / 0 | 1 / [200] |   | IpReputation request contract |  |   |
| threatbook-cloudapi-v3 | dataset | intel-domain | ok | 1 / 1 / 0 | 1 / [200] |   | intel-domain normalized rows and pushdown |  |   |
| threatbook-cloudapi-v3 | dataset | intel-ip | ok | 1 / 1 / 0 | 1 / [200] |   | intel-ip normalized rows and pushdown |  |   |
| threatbook-cloudapi-v3 | readonly | x-threatbook.cloudapi_v3.domain.query | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: DomainQuery request contract |  |   |
| threatbook-cloudapi-v3 | readonly | x-threatbook.cloudapi_v3.ip.reputation | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: IpReputation request contract |  |   |
| threatbook-ngtip-v5 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-ngtip-v5 | probe | ip_reputation.read | ok | 0 / 0 / 0 | 1 / [200] |   | 协议验收 ip_reputation.read / template / 1 |  |   |
| threatbook-ngtip-v5 | dataset | intel-domain | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / template / 6 |  |   |
| threatbook-ngtip-v5 | dataset | intel-hash | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / template / 9 |  |   |
| threatbook-ngtip-v5 | dataset | intel-ip | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / template / 3 |  |   |
| threatbook-ngtip-v5 | dataset | intel-ip-location | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / template / 12 |  |   |
| threatbook-ngtip-v5 | dataset | vulnerability-catalog | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / c1-datasets / 1 |  |   |
| threatbook-ngtip-v5 | readonly | x-threatbook.ngtip_v5.dns.compromised | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: 协议验收 domain_compromise.read / template / 4 |  |   |
| threatbook-ngtip-v5 | readonly | x-threatbook.ngtip_v5.file.reputation | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: 协议验收 file_reputation.read / template / 7 |  |   |
| threatbook-ngtip-v5 | readonly | x-threatbook.ngtip_v5.ip.location | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: 协议验收 ip_location.read / template / 10 |  |   |
| threatbook-ngtip-v5 | readonly | x-threatbook.ngtip_v5.ip.reputation | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: 协议验收 ip_reputation.read / template / 1 |  |   |
| threatbook-ngtip-v5 | readonly | x-threatbook.ngtip_v5.vulnerability.query | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: 协议验收 vulnerability.search / template / 13 |  |   |
| threatbook-tip-v4 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-tip-v4 | probe | ip.reputation | ok | 0 / 0 / 0 | 1 / [200] |   | QueryIPReputation request contract |  |   |
| threatbook-tip-v4 | dataset | intel-ip | ok | 1 / 1 / 0 | 1 / [200] |   | intel-ip normalized rows and pushdown |  |   |
| threatbook-tip-v4 | readonly | x-threatbook.tip_v4.ip.reputation | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: QueryIPReputation request contract |  |   |
| threatbook-tdp | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-tdp | probe | compromised_host.list | ok | 0 / 0 / 0 | 1 / [200] |   | 协议验收 compromised_host.list / host / 1 |  |   |
| threatbook-tdp | dataset | intel-compromised-host | ok | 1 / 1 / 0 | 1 / [200] |   | 协议验收 probe / host / 3 |  |   |
| threatbook-tdp | mutation | x-threatbook.domain.block | 预期不适用（原 blocked） | 0 / 0 / 0 | 1 / [200] | rollback_unavailable 接口无法读取原有封禁状态或验证恢复结果；不提供自动回滚或 TTL。  | 协议验收 probe / template / 3 | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：接口无法读取原有封禁状态或验证恢复结果；不提供自动回滚或 TTL。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m2-mock-report.md  |
| threatbook-tdp | readonly | x-threatbook.tdp_host.host.compromised | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: 协议验收 compromised_host.list / host / 1 |  |   |
| threatbook-tdp-v3-3-10 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| threatbook-tdp-v3-3-10 | probe | system_core.read | ok | 0 / 0 / 0 | 1 / [200] |   | 协议验收 system_core.read / merged-001 / 2 |  |   |
| qihoo-epp-openapi | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qihoo-epp-openapi | probe | system.version.read | gap | 0 / 0 / 0 | 2 / [200] | probe_failed  | system-version-token-sign-and-decrypt |  | probe 调用或断言失败；核对 mock 认证及版本/健康响应 0.25–0.5 人日 |
| qihoo-epp-openapi | dataset | epp-groups | ok | 5 / 5 / 0 | 2 / [200] |   | dataset-epp-groups |  |   |
| qihoo-epp-openapi | dataset | epp-hardware | ok | 1 / 1 / 0 | 3 / [200] |   | dataset-epp-hardware |  |   |
| qihoo-epp-openapi | dataset | epp-hosts | ok | 5 / 5 / 0 | 3 / [200] |   | dataset-epp-hosts |  |   |
| qihoo-epp-openapi | dataset | epp-patches | ok | 2 / 2 / 0 | 3 / [200] |   | dataset-epp-patches |  |   |
| qihoo-epp-openapi | dataset | epp-security-checks | ok | 2 / 2 / 0 | 3 / [200] |   | dataset-epp-security-checks |  |   |
| qihoo-epp-openapi | dataset | epp-software | ok | 2 / 2 / 0 | 3 / [200] |   | dataset-epp-software |  |   |
| qihoo-epp-openapi | dataset | epp-violations | ok | 2 / 2 / 0 | 2 / [200] |   | dataset-epp-violations |  |   |
| qihoo-epp-openapi | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | capability-device-health |  |   |
| qihoo-epp-openapi | readonly | device.status.read | ok | 1 / 1 / 0 | 3 / [200] |   | capability-device-status-read |  |   |
| qihoo-epp-v10-0-0-08331 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qihoo-epp-v10-0-0-08331 | probe | dashboard.get | ok | 0 / 0 / 0 | 1 / [200] |   | dashboard.get protocol |  |   |
| qihoo-epp-v10-0-0-08331 | dataset | alert-endpoint | ok | 1 / 1 / 0 | 1 / [200] |   | alert-endpoint normalized current state |  |   |
| qihoo-epp-v10-0-0-08331 | dataset | asset-host | ok | 1 / 1 / 0 | 1 / [200] |   | asset-host normalized current state |  |   |
| qihoo360-firewall-v5-5 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qihoo360-firewall-v5-5 | probe | addressgroup.get | ok | 0 / 0 / 0 | 2 / [200] |   | m2-mock addressgroup.get |  |   |
| qihoo360-waf-v5-5 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qihoo360-waf-v5-5 | probe | ad.get | ok | 0 / 0 / 0 | 2 / [200] |   | m2-mock ad.get |  |   |
| huawei-usg6000e | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| huawei-usg6000e | probe | address_group.replace.empty | 预期不适用（原 blocked） | 0 / 0 / 0 | 0 / [] | probe_unavailable  | address_group.replace.empty |  | no_readonly_probe：已发布操作只有地址组替换；不能用清空地址组的写操作充当健康探针。 证据：docs/rounds/batches/m1-mock-report.md; internal/mock/m1_mock_test.go#TestM1MockCoverage  |
| h3c-secpath | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| h3c-secpath | probe | device.base | ok | 0 / 0 / 0 | 1 / [200] |   | device.base |  |   |
| h3c-secpath | dataset | config-acl | ok | 1 / 1 / 0 | 1 / [200] |   | config-acl collected state |  |   |
| h3c-secpath | dataset | config-interfaces | ok | 1 / 1 / 0 | 1 / [200] |   | config-interfaces collected state |  |   |
| h3c-secpath | dataset | config-nat | ok | 1 / 1 / 0 | 1 / [200] |   | config-nat collected state |  |   |
| h3c-secpath | dataset | config-objects | ok | 1 / 1 / 0 | 1 / [200] |   | config-objects collected state |  |   |
| h3c-secpath | dataset | config-policy | ok | 1 / 1 / 0 | 1 / [200] |   | config-policy collected state |  |   |
| h3c-secpath | dataset | config-services | ok | 1 / 1 / 0 | 1 / [200] |   | config-services collected state |  |   |
| h3c-secpath | dataset | config-zonepairs | ok | 1 / 1 / 0 | 1 / [200] |   | config-zonepairs collected state |  |   |
| h3c-secpath | dataset | config-zones | ok | 1 / 1 / 0 | 1 / [200] |   | config-zones collected state |  |   |
| h3c-secpath | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: device.base |  |   |
| hillstone-fw-v5-5-r10 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| hillstone-fw-v5-5-r10 | probe | address.query | ok | 0 / 0 / 0 | 2 / [200] |   | address.query request contract |  |   |
| hillstone-fw-v5-5-r10 | dataset | config-address-group | ok | 1 / 1 / 0 | 2 / [200] |   | config-address-group golden row |  |   |
| hillstone-fw-v5-5-r10 | readonly | blocklist.read | ok | 2 / 2 / 0 | 2 / [200] |   | blocklist.read mapped read |  |   |
| hillstone-fw-v5-5-r10 | mutation | network.address_group.add_member | ok | 0 / 0 / 0 | 8 / [200] |   | network.address_group.add_member apply verify rollback | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| hillstone-fw-v5-5-r10 | readonly | network.address_group.read | ok | 1 / 1 / 0 | 2 / [200] |   | network.address_group.read mapped read |  |   |
| hillstone-fw-v5-5-r10 | mutation | network.address_group.remove_member | 预期不适用（原 gap） | 0 / 0 / 0 | 6 / [200] | write_not_exercised  | network.address_group.remove_member apply verify rollback | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：全新实例已有中性库存，但当前移除样例目标未封禁或加入组。独立测试先创建目标，再实际移除和回滚，断言写请求计数、目标恢复及无关库存保留；默认审计的跳过不算写入通过。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FirewallRemovalUsesActualWriteAndRollback  |
| hillstone-fw-v5-5-r10 | mutation | network.block_ip | ok | 0 / 0 / 0 | 8 / [200] |   | network.block_ip apply verify rollback | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| hillstone-fw-v5-5-r10 | mutation | network.unblock_ip | 预期不适用（原 gap） | 0 / 0 / 0 | 6 / [200] | write_not_exercised  | network.unblock_ip apply verify rollback | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：全新实例已有中性库存，但当前移除样例目标未封禁或加入组。独立测试先创建目标，再实际移除和回滚，断言写请求计数、目标恢复及无关库存保留；默认审计的跳过不算写入通过。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FirewallRemovalUsesActualWriteAndRollback  |
| hillstone-fw-v5-5-r4 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| hillstone-fw-v5-5-r4 | probe | address.query | ok | 0 / 0 / 0 | 2 / [200] |   | address.query request contract |  |   |
| hillstone-fw-v5-5-r6 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| hillstone-fw-v5-5-r6 | probe | address.query | ok | 0 / 0 / 0 | 2 / [200] |   | address.query request contract |  |   |
| hillstone-fw-v5-5-r6 | dataset | config-address-group | ok | 1 / 1 / 0 | 2 / [200] |   | config-address-group golden row |  |   |
| hillstone-fw-v5-5-r6 | readonly | blocklist.read | ok | 2 / 2 / 0 | 2 / [200] |   | blocklist.read mapped read |  |   |
| hillstone-fw-v5-5-r6 | mutation | network.address_group.add_member | ok | 0 / 0 / 0 | 8 / [200] |   | network.address_group.add_member apply verify rollback | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| hillstone-fw-v5-5-r6 | readonly | network.address_group.read | ok | 1 / 1 / 0 | 2 / [200] |   | network.address_group.read mapped read |  |   |
| hillstone-fw-v5-5-r6 | mutation | network.address_group.remove_member | 预期不适用（原 gap） | 0 / 0 / 0 | 6 / [200] | write_not_exercised  | network.address_group.remove_member apply verify rollback | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：全新实例已有中性库存，但当前移除样例目标未封禁或加入组。独立测试先创建目标，再实际移除和回滚，断言写请求计数、目标恢复及无关库存保留；默认审计的跳过不算写入通过。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FirewallRemovalUsesActualWriteAndRollback  |
| hillstone-fw-v5-5-r6 | mutation | network.block_ip | ok | 0 / 0 / 0 | 8 / [200] |   | network.block_ip apply verify rollback | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| hillstone-fw-v5-5-r6 | mutation | network.unblock_ip | 预期不适用（原 gap） | 0 / 0 / 0 | 6 / [200] | write_not_exercised  | network.unblock_ip apply verify rollback | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：全新实例已有中性库存，但当前移除样例目标未封禁或加入组。独立测试先创建目标，再实际移除和回滚，断言写请求计数、目标恢复及无关库存保留；默认审计的跳过不算写入通过。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FirewallRemovalUsesActualWriteAndRollback  |
| hillstone-waf-v5-5-r12 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| hillstone-waf-v5-5-r12 | probe | session.status | ok | 0 / 0 / 0 | 2 / [200] |   | session.status exact request |  |   |
| hillstone-waf-v5-5-r12 | dataset | alert-web-security | ok | 2 / 2 / 0 | 2 / [200] |   | alert-web-security normalized collection |  |   |
| hillstone-waf-v5-5-r12 | dataset | config-access-policy | ok | 2 / 2 / 0 | 2 / [200] |   | config-access-policy normalized collection |  |   |
| hillstone-waf-v5-5-r12 | dataset | config-policy | ok | 2 / 2 / 0 | 2 / [200] |   | config-policy normalized collection |  |   |
| hillstone-waf-v5-5-r12 | dataset | config-site | ok | 2 / 2 / 0 | 2 / [200] |   | config-site normalized collection |  |   |
| hillstone-waf-v5-5-r12 | dataset | config-vsys | ok | 2 / 2 / 0 | 2 / [200] |   | config-vsys normalized collection |  |   |
| hillstone-waf-v5-5-r12 | readonly | blocklist.read | ok | 1 / 1 / 0 | 2 / [200] |   | blocklist.read factual mapping |  |   |
| hillstone-waf-v5-5-r12 | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | health has no invented firmware |  |   |
| hillstone-waf-v5-5-r12 | readonly | waf.site.read | ok | 1 / 1 / 0 | 2 / [200] |   | waf.site.read factual mapping |  |   |
| qingteng-hids-v3-4 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qingteng-hids-v3-4 | probe | hosts.query | ok | 0 / 0 / 0 | 2 / [200] |   | schema defaults |  |   |
| qingteng-hids-v3-4 | dataset | alert-abnormallogin | ok | 1 / 1 / 0 | 2 / [200] |   | alert-abnormallogin-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | alert-backdoor | ok | 1 / 1 / 0 | 2 / [200] |   | alert-backdoor-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | alert-bounceshell | ok | 1 / 1 / 0 | 2 / [200] |   | alert-bounceshell-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | alert-brutecrack | ok | 1 / 1 / 0 | 2 / [200] |   | alert-brutecrack-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | alert-honeypot | ok | 1 / 1 / 0 | 2 / [200] |   | alert-honeypot-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | alert-localrights | ok | 1 / 1 / 0 | 2 / [200] |   | alert-localrights-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | alert-webshell | ok | 1 / 1 / 0 | 2 / [200] |   | alert-webshell-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-account | ok | 1 / 1 / 0 | 2 / [200] |   | asset-account-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-accountgroup | ok | 1 / 1 / 0 | 2 / [200] |   | asset-accountgroup-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-app | ok | 1 / 1 / 0 | 2 / [200] |   | asset-app-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-dbinfo | ok | 1 / 1 / 0 | 2 / [200] |   | asset-dbinfo-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-env | ok | 1 / 1 / 0 | 2 / [200] |   | asset-env-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-host | ok | 1 / 1 / 0 | 2 / [200] |   | asset-host-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-jar | ok | 1 / 1 / 0 | 2 / [200] |   | asset-jar-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-kernel | ok | 1 / 1 / 0 | 2 / [200] |   | asset-kernel-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-pkg | ok | 1 / 1 / 0 | 2 / [200] |   | asset-pkg-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-port | ok | 1 / 1 / 0 | 2 / [200] |   | asset-port-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-process | ok | 1 / 1 / 0 | 2 / [200] |   | asset-process-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-service | ok | 1 / 1 / 0 | 2 / [200] |   | asset-service-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-task | ok | 1 / 1 / 0 | 2 / [200] |   | asset-task-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-webapp | ok | 1 / 1 / 0 | 2 / [200] |   | asset-webapp-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-webframe | ok | 1 / 1 / 0 | 2 / [200] |   | asset-webframe-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | asset-website | ok | 1 / 1 / 0 | 2 / [200] |   | asset-website-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | baseline-jobs | ok | 1 / 1 / 0 | 2 / [200] |   | baseline-jobs-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | baseline-results | ok | 1 / 1 / 0 | 2 / [200] |   | baseline-results-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | event-shelllog | ok | 1 / 1 / 0 | 2 / [200] |   | event-shelllog-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | risk-access | ok | 1 / 1 / 0 | 2 / [200] |   | risk-access-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | risk-account | ok | 1 / 1 / 0 | 2 / [200] |   | risk-account-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | risk-app | ok | 1 / 1 / 0 | 2 / [200] |   | risk-app-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | risk-system | ok | 1 / 1 / 0 | 2 / [200] |   | risk-system-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | risk-weakfile | ok | 1 / 1 / 0 | 2 / [200] |   | risk-weakfile-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | risk-weakpwd | ok | 1 / 1 / 0 | 2 / [200] |   | risk-weakpwd-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | vulnerability-patch | ok | 1 / 1 / 0 | 2 / [200] |   | vulnerability-patch-documented-row |  |   |
| qingteng-hids-v3-4 | dataset | vulnerability-poc | ok | 1 / 1 / 0 | 2 / [200] |   | vulnerability-poc-documented-row |  |   |
| qingteng-hids-v3-4 | mutation | host.isolate | ok | 0 / 0 / 0 | 11 / [200] |   | audit scenario: internal/mock/vendors/hids/qingteng/qingteng_test.go | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| qingteng-hids-v3-4 | readonly | host.isolation.read | ok | 1 / 1 / 0 | 2 / [200] |   | M2 isolation inventory preserves unisolated response host |  |   |
| qingteng-hids-v3-4 | mutation | host.release | 预期不适用（原 gap） | 0 / 0 / 0 | 8 / [200] | write_not_exercised  | audit scenario: internal/mock/vendors/hids/qingteng/qingteng_test.go | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：新实例中解隔离样例主机尚未隔离；独立测试先建立真实隔离状态，再解隔离及回滚恢复配置，保留归属保护。默认审计跳过的解除与补偿不能算作实际写入。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/vendors/hids/qingteng/m2_isolation_test.go#TestM2IsolationInventoryAndReleaseRestoration  |
| qingteng-hids-v5 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| qingteng-hids-v5 | probe | hosts.count | ok | 0 / 0 / 0 | 1 / [200] |   | hosts.count request and response |  |   |
| qingteng-hids-v5 | dataset | alert-detection | ok | 1 / 1 / 0 | 1 / [200] |   | alert-detection normalization |  |   |
| qingteng-hids-v5 | dataset | asset-account | ok | 1 / 1 / 0 | 1 / [200] |   | asset-account-documented-row |  |   |
| qingteng-hids-v5 | dataset | asset-agent | ok | 1 / 1 / 0 | 1 / [200] |   | asset-agent normalization |  |   |
| qingteng-hids-v5 | dataset | asset-host | ok | 1 / 1 / 0 | 1 / [200] |   | asset-host normalization |  |   |
| qingteng-hids-v5 | dataset | asset-port | ok | 1 / 1 / 0 | 1 / [200] |   | asset-port-documented-row |  |   |
| qingteng-hids-v5 | dataset | asset-process | ok | 1 / 1 / 0 | 1 / [200] |   | asset-process-documented-row |  |   |
| qingteng-hids-v5 | dataset | asset-software | ok | 1 / 1 / 0 | 1 / [200] |   | asset-software-documented-row |  |   |
| qingteng-hids-v5 | dataset | baseline-results | ok | 1 / 1 / 0 | 1 / [200] |   | baseline-results normalization |  |   |
| qingteng-hids-v5 | dataset | config-asset-definitions | ok | 1 / 1 / 0 | 1 / [200] |   | config-asset-definitions-documented-row |  |   |
| qingteng-hids-v5 | dataset | config-baseline | ok | 1 / 1 / 0 | 1 / [200] |   | config-baseline normalization |  |   |
| qingteng-hids-v5 | dataset | config-baseline-task | ok | 1 / 1 / 0 | 1 / [200] |   | config-baseline-task normalization |  |   |
| qingteng-hids-v5 | dataset | event-definitions | ok | 1 / 1 / 0 | 1 / [200] |   | event-definitions-documented-row |  |   |
| qingteng-hids-v5 | dataset | event-history | ok | 1 / 1 / 0 | 1 / [200] |   | event-history normalization |  |   |
| qingteng-hids-v5 | dataset | event-host | ok | 1 / 1 / 0 | 1 / [200] |   | event-host-documented-row |  |   |
| qingteng-hids-v5 | dataset | event-results | ok | 1 / 1 / 0 | 1 / [200] |   | event-results normalization |  |   |
| qingteng-hids-v5 | dataset | vulnerability-poc | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability-poc-documented-row |  |   |
| dptech-eds | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| dptech-eds | probe | probe.unavailable | 预期不适用（原 blocked） | 0 / 0 / 0 | 0 / [] | probe_unavailable  | schema defaults |  | no_readonly_probe：既有事实仅包含 IPv4/IPv6 封禁写接口；保留隐藏的不可用探针，不执行写操作伪造健康成功。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FirewallAuditOutcomes  |
| dptech-fw-v4-6-10 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| dptech-fw-v4-6-10 | probe | filter.status | ok | 0 / 0 / 0 | 1 / [200] |   | filter.status request contract |  |   |
| dptech-fw-v4-6-10 | dataset | config-address-group | ok | 1 / 1 / 0 | 1 / [200] |   | config-address-group golden row |  |   |
| dptech-fw-v4-6-10 | dataset | config-packet-filter | ok | 1 / 1 / 0 | 1 / [200] |   | config-packet-filter golden row |  |   |
| dptech-fw-v4-6-10 | dataset | config-policy | ok | 1 / 1 / 0 | 1 / [200] |   | config-policy golden row |  |   |
| dptech-fw-v4-6-10 | readonly | blocklist.read | ok | 2 / 2 / 0 | 1 / [200] |   | blocklist.read mapped read |  |   |
| dptech-fw-v4-6-10 | mutation | network.address_group.add_member | ok | 0 / 0 / 0 | 7 / [200] |   | network.address_group.add_member apply verify rollback | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| dptech-fw-v4-6-10 | readonly | network.address_group.read | ok | 1 / 1 / 0 | 1 / [200] |   | network.address_group.read mapped read |  |   |
| dptech-fw-v4-6-10 | mutation | network.address_group.remove_member | 预期不适用（原 gap） | 0 / 0 / 0 | 5 / [200] | write_not_exercised  | network.address_group.remove_member apply verify rollback | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：全新实例已有中性库存，但当前移除样例目标未封禁或加入组。独立测试先创建目标，再实际移除和回滚，断言写请求计数、目标恢复及无关库存保留；默认审计的跳过不算写入通过。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FirewallRemovalUsesActualWriteAndRollback  |
| dptech-fw-v4-6-10 | mutation | network.block_ip | ok | 0 / 0 / 0 | 7 / [200] |   | network.block_ip apply verify rollback | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| dptech-fw-v4-6-10 | readonly | network.policy.read | ok | 1 / 1 / 0 | 1 / [200] |   | network.policy.read mapped read |  |   |
| dptech-fw-v4-6-10 | mutation | network.unblock_ip | 预期不适用（原 gap） | 0 / 0 / 0 | 5 / [200] | write_not_exercised  | network.unblock_ip apply verify rollback | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：全新实例已有中性库存，但当前移除样例目标未封禁或加入组。独立测试先创建目标，再实际移除和回滚，断言写请求计数、目标恢复及无关库存保留；默认审计的跳过不算写入通过。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FirewallRemovalUsesActualWriteAndRollback  |
| dptech-umc-ads-v5-3-29 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| dptech-umc-ads-v5-3-29 | probe | blacklist.list | ok | 0 / 0 / 0 | 2 / [200] |   | blacklist.list protocol |  |   |
| dptech-umc-ads-v5-3-29 | readonly | blocklist.read | ok | 2 / 2 / 0 | 2 / [200] |   | operation input: blacklist.list protocol |  |   |
| huorong-edr-v1-0 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| huorong-edr-v1-0 | probe | group.list | ok | 0 / 0 / 0 | 1 / [200] |   | merged-001-016: group.list |  |   |
| huorong-edr-v1-0 | dataset | asset-high-risk-host | ok | 60 / 60 / 0 | 1 / [200] |   | merged-001-002: asset-high-risk-host |  |   |
| huorong-edr-v1-0 | dataset | asset-host | ok | 60 / 60 / 0 | 1 / [200] |   | merged-001-003: asset-host |  |   |
| huorong-edr-v1-0 | dataset | config-group | ok | 1 / 1 / 0 | 1 / [200] |   | merged-001-004: config-group |  |   |
| huorong-edr-v1-0 | dataset | metric-virus-events | ok | 60 / 60 / 0 | 1 / [200] |   | merged-001-005: metric-virus-events |  |   |
| huorong-edr-v1-0 | mutation | endpoint.scan | 预期不适用（原 blocked） | 0 / 0 / 0 | 4 / [200] | rollback_unavailable 仅确认任务提交；来源未提供任务结果读取和可验证的恢复流程  | audit scenario: internal/mock/r12c_test.go | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：仅确认任务提交；来源未提供任务结果读取和可验证的恢复流程 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m2-mock-report.md  |
| huorong-edr-v1-0 | mutation | host.isolate | 预期不适用（原 blocked） | 0 / 0 / 0 | 4 / [200] | rollback_unavailable 仅确认任务提交；来源未提供任务结果读取和可验证的恢复流程  | audit scenario: internal/mock/r12c_test.go | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：仅确认任务提交；来源未提供任务结果读取和可验证的恢复流程 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m2-mock-report.md  |
| huorong-edr-v1-0 | mutation | host.release | 预期不适用（原 blocked） | 0 / 0 / 0 | 4 / [200] | rollback_unavailable 仅确认任务提交；来源未提供任务结果读取和可验证的恢复流程  | audit scenario: internal/mock/r12c_test.go | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：仅确认任务提交；来源未提供任务结果读取和可验证的恢复流程 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m2-mock-report.md  |
| huorong-edr-v1-0 | readonly | x-huorong.client_details.read | ok | 1 / 1 / 0 | 1 / [200] |   | merged-001-022: x-huorong.client_details.read |  |   |
| huorong-edr-v1-0 | readonly | x-huorong.online_macs.read | ok | 1 / 1 / 0 | 1 / [200] |   | merged-001-024: x-huorong.online_macs.read |  |   |
| tophant-xsiem | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| tophant-xsiem | probe | alerts.query | ok | 0 / 0 / 0 | 2 / [200] |   | alerts.query protocol |  |   |
| tophant-xsiem | dataset | config-collectors | ok | 1 / 1 / 0 | 2 / [200] |   | config-collectors normalized current state |  |   |
| tophant-xsiem | dataset | config-devices | ok | 1 / 1 / 0 | 2 / [200] |   | config-devices normalized current state |  |   |
| ruijie-behavior-firewall-v2-3-2-t0 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| ruijie-behavior-firewall-v2-3-2-t0 | probe | list.safe_policies | ok | 0 / 0 / 0 | 1 / [200] |   | list.safe_policies |  |   |
| ruijie-behavior-firewall-v2-3-2-t0 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | M1 health schema |  |   |
| riversec-waf-v26-03 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| riversec-waf-v26-03 | probe | sites.list | ok | 0 / 0 / 0 | 1 / [200] |   | sites.list |  |   |
| riversec-waf-v26-03 | readonly | x-riversec.sites.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: sites.list |  |   |
| zhizhangyi-mbs | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| zhizhangyi-mbs | probe | getusers | ok | 0 / 0 / 0 | 1 / [200] |   | GetUsers request contract |  |   |
| zhizhangyi-mbs | dataset | asset-account | ok | 1 / 1 / 0 | 1 / [200] |   | asset-account normalization |  |   |
| fortinet-fw | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| fortinet-fw | probe | group.get | 预期不适用（原 gap） | 0 / 0 / 0 | 1 / [404] | not_found SF_UPSTREAM_NOT_FOUND | group.get |  | initial_state：默认按名称查询的 secfabric-managed 组初始不存在，现有首次创建契约要求创建成功，不能预置同名组制造冲突。独立测试先观察未命中，再真实创建两个组，逐个读取并标准化，并验证默认探针和能力读取成功；本项 404 是缺少前置创建。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FortinetGroupReadsRequireRealSetup  |
| fortinet-fw | dataset | config-address-group | 预期不适用（原 gap） | 0 / 0 / 0 | 1 / [404] | not_found SF_UPSTREAM_NOT_FOUND | group state collection |  | initial_state：默认按名称查询的 secfabric-managed 组初始不存在，现有首次创建契约要求创建成功，不能预置同名组制造冲突。独立测试先观察未命中，再真实创建两个组，逐个读取并标准化，并验证默认探针和能力读取成功；本项 404 是缺少前置创建。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FortinetGroupReadsRequireRealSetup  |
| fortinet-fw | readonly | network.address_group.read | 预期不适用（原 gap） | 0 / 0 / 0 | 1 / [404] | not_found SF_UPSTREAM_NOT_FOUND | operation input: group.get |  | initial_state：默认按名称查询的 secfabric-managed 组初始不存在，现有首次创建契约要求创建成功，不能预置同名组制造冲突。独立测试先观察未命中，再真实创建两个组，逐个读取并标准化，并验证默认探针和能力读取成功；本项 404 是缺少前置创建。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FortinetGroupReadsRequireRealSetup  |
| fortinet-waf | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| fortinet-waf | probe | device.online | ok | 0 / 0 / 0 | 1 / [200] |   | device.online |  |   |
| fortinet-waf | readonly | blocklist.read | ok | 2 / 2 / 0 | 1 / [200] |   | operation input: members.list |  |   |
| fortinet-waf | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: device.online |  |   |
| fortinet-waf | mutation | network.block_ip | 预期不适用（原 blocked） | 0 / 0 / 0 | 5 / [200] | rollback_unavailable 创建不返回稳定 ID，后续同 IP 条目无法证明属于本次变更；仅 L2，无自动回滚或 TTL。  | network.block_ip governed chain | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：包已明确声明不可逆：创建不返回稳定 ID，后续同 IP 条目无法证明属于本次变更；仅 L2，无自动回滚或 TTL。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FortinetWAFL2LifecycleAndRollbackBoundary  |
| fortinet-waf | mutation | network.unblock_ip | 预期不适用（原 blocked） | 0 / 0 / 0 | 4 / [200] | rollback_unavailable 恢复条目会生成新的成员 ID；需 L2 审批，不支持 TTL 或自动回滚。  | network.unblock_ip governed chain | plan:ok; execute:not_exercised; verify:ok; rollback:unavailable | irreversible：包已明确声明不可逆：恢复条目会生成新的成员 ID；需 L2 审批，不支持 TTL 或自动回滚。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 默认新实例中样例目标尚未封禁，execute 为 not_exercised；所列生命周期测试先真实封禁再删除并验证回滚拒绝，不将该审计项当作实际删除通过。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_firewalls_test.go#TestM2FortinetWAFL2LifecycleAndRollbackBoundary  |
| cloudflare-waf | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| cloudflare-waf | probe | security.get | ok | 0 / 0 / 0 | 1 / [200] |   | security.get |  |   |
| cloudflare-waf | readonly | allowlist.read | ok | 2 / 2 / 0 | 1 / [200] |   | operation input: rules.list |  |   |
| cloudflare-waf | readonly | blocklist.read | ok | 2 / 2 / 0 | 1 / [200] |   | operation input: rules.list |  |   |
| cloudflare-waf | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health preserves safe raw evidence |  |   |
| cloudflare-waf | mutation | network.block_ip | ok | 0 / 0 / 0 | 9 / [200] |   | network.block_ip full lifecycle | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| cloudflare-waf | mutation | network.unblock_ip | 预期不适用（原 blocked） | 0 / 0 / 0 | 5 / [200] | rollback_unavailable 删除后无法恢复相同规则 ID 及全部服务器字段；单独 L2 审批，无 TTL 或自动回滚。  | network.unblock_ip full lifecycle | plan:ok; execute:not_exercised; verify:ok; rollback:unavailable | irreversible：包已明确声明不可逆：删除后无法恢复相同规则 ID 及全部服务器字段；单独 L2 审批，无 TTL 或自动回滚。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 默认新实例中样例目标尚未封禁，execute 为 not_exercised；所列生命周期测试先真实封禁再删除并验证回滚拒绝，不将该审计项当作实际删除通过。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_wafs_test.go#TestM2WAFWriteLifecycleUsesRealMutations  |
| f5-bigip-ltm-gtm | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| f5-bigip-ltm-gtm | probe | ltm.virtual.list | ok | 0 / 0 / 0 | 2 / [200] |   | ltm/virtual native facts |  |   |
| f5-bigip-ltm-gtm | dataset | config-gslb | ok | 4 / 4 / 0 | 8 / [200] |   | config GSLB golden rows |  |   |
| f5-bigip-ltm-gtm | dataset | config-load-balancer | ok | 3 / 3 / 0 | 3 / [200] |   | config load balancer golden row |  |   |
| f5-bigip-ltm-gtm | dataset | config-nat | ok | 4 / 4 / 0 | 5 / [200] |   | config NAT golden rows |  |   |
| f5-bigip-ltm-gtm | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | device.health normalized output |  |   |
| f5-bigip-ltm-gtm | readonly | lb.gslb.read | ok | 4 / 4 / 0 | 8 / [200] |   | lb.gslb.read normalized output |  |   |
| f5-bigip-ltm-gtm | readonly | lb.virtual_server.read | ok | 3 / 3 / 0 | 3 / [200] |   | lb.virtual_server.read normalized output |  |   |
| f5-bigip-ltm-gtm | readonly | network.nat.read | ok | 4 / 4 / 0 | 5 / [200] |   | network.nat.read normalized output |  |   |
| f5-awaf | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| f5-awaf | probe | policy.list | ok | 0 / 0 / 0 | 2 / [200] |   | policy.list request contract |  |   |
| f5-awaf | dataset | config-policy | ok | 2 / 2 / 0 | 2 / [200] |   | config-policy normalized row |  |   |
| f5-awaf | readonly | allowlist.read | ok | 2 / 2 / 0 | 2 / [200] |   | operation input: exception.list request contract |  |   |
| f5-awaf | readonly | blocklist.read | ok | 2 / 2 / 0 | 2 / [200] |   | operation input: exception.list request contract |  |   |
| f5-awaf | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | operation input: policy.list request contract |  |   |
| f5-awaf | mutation | network.block_ip | ok | 0 / 0 / 0 | 13 / [200 201 204] |   | audit reserved target | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| f5-awaf | mutation | network.unblock_ip | 预期不适用（原 blocked） | 0 / 0 / 0 | 7 / [200] | rollback_unavailable 例外读取仅含 ID、IP 和封禁模式，无法快照并恢复描述等未返回字段；解封需独立 L2 审批，禁止 TTL 和回滚  | audit reserved target | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：包已明确声明不可逆：例外读取仅含 ID、IP 和封禁模式，无法快照并恢复描述等未返回字段；解封需独立 L2 审批，禁止 TTL 和回滚 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m2-mock-report.md; internal/mock/m2_mock_wafs_test.go#TestM2WAFWriteLifecycleUsesRealMutations  |
| f5-awaf | readonly | waf.rule.read | ok | 2 / 2 / 0 | 2 / [200] |   | operation input: policy.list request contract |  |   |
| imperva-waf-gateway-v13-6-90 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| imperva-waf-gateway-v13-6-90 | probe | version.read | ok | 0 / 0 / 0 | 2 / [200] |   | version.read |  |   |
| imperva-waf-gateway-v13-6-90 | dataset | config-ip-group | ok | 1 / 1 / 0 | 2 / [200] |   | IP group is collected configuration |  |   |
| imperva-waf-gateway-v13-6-90 | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | device.health preserves safe raw evidence |  |   |
| imperva-waf-gateway-v13-6-90 | readonly | network.address_group.read | ok | 1 / 1 / 0 | 2 / [200] |   | operation input: group.read |  |   |
| anyi-cloud-native-security | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| anyi-cloud-native-security | probe | listwarnings | ok | 0 / 0 / 0 | 1 / [200] |   | ListWarnings request contract |  |   |
| anyi-cloud-native-security | dataset | asset-host | ok | 1 / 1 / 0 | 1 / [200] |   | asset-host normalization |  |   |

## 云厂商 / Cloud providers

| 包 | 项目 | ID | 状态 | 行数 / 原始 / 映射错误 | 请求数 / HTTP | 原始原因 | 样例 | 阶段 | 不适用理由与证据 / 缺口建议 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| aliyun-cloud-firewall | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| aliyun-cloud-firewall | probe | native.list | ok | 0 / 0 / 0 | 1 / [200] |   | native.list |  |   |
| aliyun-cloud-firewall | readonly | x-aliyun.cloudfw.assets.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: native.list |  |   |
| aliyun-simple-application-server-firewall | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| aliyun-simple-application-server-firewall | probe | native.list | ok | 0 / 0 / 0 | 1 / [200] |   | native.list |  |   |
| aliyun-simple-application-server-firewall | readonly | x-aliyun.swas.rules.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: native.list |  |   |
| aliyun-sas-vulnerability-management | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| aliyun-sas-vulnerability-management | probe | describevulfixstatistics | ok | 0 / 0 / 0 | 1 / [200] |   | DescribeVulFixStatistics form contract |  |   |
| aliyun-sas-vulnerability-management | dataset | vulnerability | ok | 5 / 5 / 0 | 1 / [200] |   | Current vulnerability state |  |   |
| aliyun-sas-vulnerability-management | dataset | vulnerability-app | ok | 5 / 5 / 0 | 1 / [200] |   | Current app vulnerability state |  |   |
| aliyun-sas-vulnerability-management | dataset | vulnerability-cms | ok | 5 / 5 / 0 | 1 / [200] |   | Current cms vulnerability state |  |   |
| aliyun-sas-vulnerability-management | dataset | vulnerability-emg | ok | 5 / 5 / 0 | 1 / [200] |   | Current emg vulnerability state |  |   |
| aliyun-sas-vulnerability-management | dataset | vulnerability-sca | ok | 5 / 5 / 0 | 1 / [200] |   | Current sca vulnerability state |  |   |
| aliyun-sas-vulnerability-management | dataset | vulnerability-sys | ok | 5 / 5 / 0 | 1 / [200] |   | Current sys vulnerability state |  |   |
| aliyun-waf3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| aliyun-waf3 | probe | native.list | ok | 0 / 0 / 0 | 1 / [200] |   | native.list |  |   |
| aliyun-waf3 | readonly | x-aliyun.waf.resources.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: native.list |  |   |
| tencent-csip | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| tencent-csip | probe | describecsipriskstatistics | ok | 0 / 0 / 0 | 1 / [200] |   | RPC DescribeCSIPRiskStatistics |  |   |
| tencent-csip | dataset | cvm-assets | ok | 205 / 205 / 0 | 3 / [200] |   | D32 current CVM asset golden row |  |   |
| tencent-csip | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | M3 health keeps unknown firmware empty |  |   |
| tencent-csip | readonly | x-tencent.risk.statistics.read | ok | 1 / 1 / 0 | 1 / [200] |   | risk statistics field contract |  |   |
| tencent-ssl-v2019-12-05 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| tencent-ssl-v2019-12-05 | probe | certificate.list | ok | 0 / 0 / 0 | 1 / [200] |   | certificate.list protocol |  |   |
| tencent-ssl-v2019-12-05 | dataset | config-certificates | ok | 1 / 1 / 0 | 1 / [200] |   | config-certificates current state keeps old source dates |  |   |
| tencent-ssl-v2019-12-05 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device health read capability |  |   |
| tencent-cfw | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| tencent-cfw | probe | rules.list | ok | 0 / 0 / 0 | 1 / [200] |   | rules.list |  |   |
| tencent-cfw | readonly | x-tencent.cfw.rules.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: rules.list |  |   |
| tencent-lighthouse-firewall | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| tencent-lighthouse-firewall | probe | rules.list | ok | 0 / 0 / 0 | 1 / [200] |   | rules.list |  |   |
| tencent-lighthouse-firewall | readonly | x-tencent.lighthouse.rules.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: rules.list |  |   |
| tencent-bh | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| tencent-bh | probe | listusers | ok | 0 / 0 / 0 | 1 / [200] |   | ListUsers request contract |  |   |
| tencent-bh | dataset | asset-account | ok | 1 / 1 / 0 | 1 / [200] |   | asset-account normalization |  |   |
| tencent-bh | dataset | asset-host | ok | 1 / 1 / 0 | 1 / [200] |   | asset-host normalization |  |   |
| tencent-bh | dataset | event-login | ok | 1 / 1 / 0 | 1 / [200] |   | event-login normalization |  |   |
| tencent-tix-saas | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| tencent-tix-saas | probe | query.ioc | ok | 0 / 0 / 0 | 1 / [200] |   | QueryIOC protocol |  |   |
| tencent-tix-saas | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health binding |  |   |
| huawei-ccm-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| huawei-ccm-v3 | probe | certificate.list | ok | 0 / 0 / 0 | 1 / [200] |   | certificate.list protocol |  |   |
| huawei-ccm-v3 | dataset | config-certificates | ok | 1 / 1 / 0 | 1 / [200] |   | config-certificates current state keeps old source dates |  |   |
| huawei-ccm-v3 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device health read capability |  |   |
| huawei-dns-v2 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| huawei-dns-v2 | probe | zone.list | ok | 0 / 0 / 0 | 1 / [200] |   | zone.list protocol |  |   |
| huawei-dns-v2 | dataset | config-recordsets | ok | 1 / 1 / 0 | 1 / [200] |   | config-recordsets current state keeps old source dates |  |   |
| huawei-dns-v2 | dataset | config-zones | ok | 1 / 1 / 0 | 1 / [200] |   | config-zones current state keeps old source dates |  |   |
| huawei-dns-v2 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device health read capability |  |   |
| huaweicloud-waf | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| huaweicloud-waf | probe | host.list | ok | 0 / 0 / 0 | 1 / [200] |   | merged-001-006: host.list |  |   |
| huaweicloud-waf | dataset | config-ip-rule | ok | 60 / 60 / 0 | 1 / [200] |   | merged-001-003: config-ip-rule |  |   |
| huaweicloud-waf | dataset | config-policy | ok | 1 / 1 / 0 | 1 / [200] |   | merged-001-004: config-policy |  |   |
| huaweicloud-waf | dataset | config-site | ok | 60 / 60 / 0 | 1 / [200] |   | merged-001-005: config-site |  |   |
| huaweicloud-waf | readonly | allowlist.read | 预期不适用（原 gap） | 0 / 0 / 0 | 1 / [200] | empty_data  | merged-001-061: allowlist.read |  | initial_state：目录仍使用白名单为空的原始演示场景。独立库存场景真实读取两条白名单；本项仅是默认初态的非空断言不适用，不代表读取能力不可用。 证据：docs/rounds/batches/m3-mock-report.md; internal/mock/m3_mock_lifecycle_test.go#TestM3HuaweiInventoryReadCoverage  |
| huaweicloud-waf | readonly | blocklist.read | ok | 60 / 60 / 0 | 1 / [200] |   | merged-001-062: blocklist.read |  |   |
| huaweicloud-waf | mutation | network.block_ip | ok | 0 / 0 / 0 | 7 / [200] |   | merged-001-001: network.block_ip | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| huaweicloud-waf | mutation | network.unblock_ip | 预期不适用（原 gap） | 0 / 0 / 0 | 5 / [200] | write_not_exercised  | merged-001-002: network.unblock_ip | plan:ok; execute:not_exercised; verify:ok; rollback:not_exercised | initial_state：默认全新实例尚未创建解封样例目标，删除和补偿均被幂等条件跳过。独立库存场景以带归属的中性目标验证真实删除、校验和恢复，并保留确认开关保护；默认审计不宣称写入通过。 证据：docs/rounds/batches/m3-mock-report.md; internal/mock/m3_mock_lifecycle_test.go#TestM3HuaweiInventoryUnblockRestoresOwnedRule  |
| huaweicloud-waf | readonly | waf.rule.read | ok | 60 / 60 / 0 | 2 / [200] |   | merged-001-059: waf.rule.read |  |   |
| huaweicloud-waf | readonly | waf.site.read | ok | 60 / 60 / 0 | 1 / [200] |   | merged-001-064: waf.site.read |  |   |
| volcengine-cloud-firewall | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| volcengine-cloud-firewall | probe | api.describeaddressbook | ok | 0 / 0 / 0 | 1 / [200] |   | api.describeaddressbook |  |   |
| volcengine-cloud-firewall | readonly | x-volcengine.cloud_firewall.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: api.describeaddressbook |  |   |
| volcengine-waf | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| volcengine-waf | probe | api.listdomain | ok | 0 / 0 / 0 | 1 / [200] |   | api.listdomain |  |   |
| volcengine-waf | readonly | x-volcengine.waf.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: api.listdomain |  |   |
| baiduwaf-waf-web-template | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| baiduwaf-waf-web-template | probe | template.list | ok | 0 / 0 / 0 | 1 / [200] |   | template.list |  |   |
| baiduwaf-waf-web-template | dataset | config-region | ok | 2 / 2 / 0 | 1 / [200] |   | M3 config-region two inventory rows |  |   |
| baiduwaf-waf-web-template | dataset | config-template | ok | 2 / 2 / 0 | 1 / [200] |   | M3 config-template two inventory rows |  |   |
| baiduwaf-waf-web-template | dataset | config-white | ok | 2 / 2 / 0 | 1 / [200] |   | M3 config-white two inventory rows |  |   |
| baiduwaf-waf-web-template | readonly | x-baiduwaf.templates.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: template.list |  |   |
| ctyun-accessone-v2 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| ctyun-accessone-v2 | probe | domain.list | ok | 0 / 0 / 0 | 1 / [200] |   | pagination reads complete ordered list |  |   |
| ctyun-accessone-v2 | dataset | config-domains | ok | 1 / 1 / 0 | 1 / [200] |   | config-domains current state keeps old source dates |  |   |
| ctyun-accessone-v2 | dataset | config-waf | ok | 1 / 1 / 0 | 1 / [200] |   | config-waf current state keeps old source dates |  |   |
| ctyun-accessone-v2 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device health read capability |  |   |
| ctyun-accessone-v2 | mutation | x-ctyun.access_control.block_ip | 预期不适用（原 blocked） | 0 / 0 / 0 | 4 / [200] | rollback_unavailable 参考 API 没有删除或规则查询方法。此操作创建永久规则，需要通过厂商管理端移除；不支持 TTL。仅确认插入回执，不冒充事后状态核验。  | irreversible managed IP block acknowledgment | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：参考 API 没有删除或规则查询方法。此操作创建永久规则，需要通过厂商管理端移除；不支持 TTL。仅确认插入回执，不冒充事后状态核验。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m3-mock-report.md; internal/mock/m3_mock_test.go#TestM3MockCoverage  |

## 开源与通用数据源 / Open source and general data sources

| 包 | 项目 | ID | 状态 | 行数 / 原始 / 映射错误 | 请求数 / HTTP | 原始原因 | 样例 | 阶段 | 不适用理由与证据 / 缺口建议 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| elastic-elasticsearch-v7-10-0 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| elastic-elasticsearch-v7-10-0 | probe | cluster.health | ok | 0 / 0 / 0 | 1 / [200] |   | cluster.health request and response contract |  |   |
| elastic-elasticsearch-v7-10-0 | dataset | config-indices | ok | 1 / 1 / 0 | 1 / [200] |   | config-indices normalized fields |  |   |
| elastic-elasticsearch-v7-10-0 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: cluster.health request and response contract |  |   |
| elastic-kibana-v7-10-0 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| elastic-kibana-v7-10-0 | probe | status.read | ok | 0 / 0 / 0 | 1 / [200] |   | status.read request and response contract |  |   |
| elastic-kibana-v7-10-0 | dataset | config-saved-objects | ok | 1 / 1 / 0 | 1 / [200] |   | config-saved-objects normalized fields |  |   |
| elastic-kibana-v7-10-0 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: status.read request and response contract |  |   |
| elastic-kibana-v7-10-0 | readonly | device.status.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: status.read request and response contract |  |   |
| elastic-kibana-v7-17-26 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| elastic-kibana-v7-17-26 | probe | status.read | ok | 0 / 0 / 0 | 1 / [200] |   | status.read request and response contract |  |   |
| elastic-kibana-v7-17-26 | dataset | config-saved-objects | ok | 1 / 1 / 0 | 1 / [200] |   | config-saved-objects normalized fields |  |   |
| elastic-kibana-v7-17-26 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: status.read request and response contract |  |   |
| elastic-kibana-v7-17-26 | readonly | device.status.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: status.read request and response contract |  |   |
| jumpserver-bastionhost-v4-10-16 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| jumpserver-bastionhost-v4-10-16 | probe | listassets | ok | 0 / 0 / 0 | 1 / [200] |   | ListAssets request contract |  |   |
| jumpserver-bastionhost-v4-10-16 | dataset | asset-account | ok | 1 / 1 / 0 | 1 / [200] |   | asset-account normalization |  |   |
| jumpserver-bastionhost-v4-10-16 | dataset | asset-host | ok | 1 / 1 / 0 | 1 / [200] |   | asset-host normalization |  |   |
| jumpserver-bastionhost-v4-10-16 | dataset | event-login | ok | 1 / 1 / 0 | 1 / [200] |   | event-login normalization |  |   |
| wazuh-siem | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| wazuh-siem | probe | alerts.summary | ok | 0 / 0 / 0 | 1 / [200] |   | alerts.summary request and response contract |  |   |
| wazuh-siem | dataset | alert-events | ok | 1 / 1 / 0 | 1 / [200] |   | alert-events normalized fields |  |   |
| wazuh-siem | dataset | vulnerability-agent | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability-agent normalized current state |  |   |
| wazuh-siem | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: alerts.summary request and response contract |  |   |
| kubernetes-kubernetes-api-v1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| kubernetes-kubernetes-api-v1 | probe | namespaces.list | ok | 0 / 0 / 0 | 1 / [200] |   | namespaces.list request and response |  |   |
| kubernetes-kubernetes-api-v1 | dataset | deployments | ok | 1 / 1 / 0 | 1 / [200] |   | deployments normalized factual rows |  |   |
| kubernetes-kubernetes-api-v1 | dataset | namespaces | ok | 1 / 1 / 0 | 1 / [200] |   | namespaces normalized factual rows |  |   |
| kubernetes-kubernetes-api-v1 | dataset | nodes | ok | 1 / 1 / 0 | 1 / [200] |   | nodes normalized factual rows |  |   |
| kubernetes-kubernetes-api-v1 | dataset | pods | ok | 1 / 1 / 0 | 1 / [200] |   | pods normalized factual rows |  |   |
| kubernetes-kubernetes-api-v1 | dataset | services | ok | 1 / 1 / 0 | 1 / [200] |   | services normalized factual rows |  |   |
| kubernetes-kubernetes-api-v1 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health normalized output |  |   |
| openinfra-openstack-yoga-v2022-1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| openinfra-openstack-yoga-v2022-1 | probe | projects.list | ok | 0 / 0 / 0 | 2 / [200 201] |   | projects.list request and response |  |   |
| openinfra-openstack-yoga-v2022-1 | dataset | flavors | ok | 1 / 1 / 0 | 2 / [200 201] |   | flavors normalized factual rows |  |   |
| openinfra-openstack-yoga-v2022-1 | dataset | networks | ok | 1 / 1 / 0 | 2 / [200 201] |   | networks normalized factual rows |  |   |
| openinfra-openstack-yoga-v2022-1 | dataset | projects | ok | 1 / 1 / 0 | 2 / [200 201] |   | projects normalized factual rows |  |   |
| openinfra-openstack-yoga-v2022-1 | dataset | servers | ok | 1 / 1 / 0 | 2 / [200 201] |   | servers normalized factual rows |  |   |
| openinfra-openstack-yoga-v2022-1 | dataset | volumes | ok | 1 / 1 / 0 | 2 / [200 201] |   | volumes normalized factual rows |  |   |
| openinfra-openstack-yoga-v2022-1 | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200 201] |   | device.health normalized output |  |   |
| apache-apisix-v3-17 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| apache-apisix-v3-17 | probe | route.list | ok | 0 / 0 / 0 | 1 / [200] |   | route.list protocol |  |   |
| apache-apisix-v3-17 | dataset | config-route | ok | 1 / 1 / 0 | 1 / [200] |   | config-route current state keeps old source dates |  |   |
| apache-apisix-v3-17 | dataset | config-upstream | ok | 1 / 1 / 0 | 1 / [200] |   | config-upstream current state keeps old source dates |  |   |
| apache-apisix-v3-17 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device health read capability |  |   |
| apache-doris | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| apache-doris | probe | system.version.read | gap | 0 / 0 / 0 | 1 / [200] | probe_failed  | probe_doris_version |  | probe 调用或断言失败；核对 mock 认证及版本/健康响应 0.25–0.5 人日 |
| apache-doris | dataset | doris-alerts | ok | 1 / 1 / 0 | 1 / [200] |   | dataset_doris_alerts_time_and_ip_pushdown |  |   |
| apache-doris | dataset | doris-events | ok | 1 / 1 / 0 | 1 / [200] |   | dataset_doris_events_pushdown |  |   |
| apache-doris | dataset | doris-hosts | ok | 2 / 2 / 0 | 1 / [200] |   | dataset_doris_hosts_pushdown |  |   |
| apache-doris | dataset | doris-software | ok | 2 / 2 / 0 | 1 / [200] |   | dataset_doris_software_scoped_pushdown |  |   |
| apache-doris | dataset | doris-vulns | ok | 1 / 1 / 0 | 1 / [200] |   | dataset_doris_vulns_pushdown |  |   |
| apache-doris | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | capability_device_health |  |   |
| misp-misp | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| misp-misp | probe | events.search | ok | 0 / 0 / 0 | 1 / [200] |   | events.search protocol |  |   |
| misp-misp | dataset | attributes | ok | 2 / 2 / 0 | 1 / [200] |   | M3 attributes two inventory rows |  |   |
| misp-misp | mutation | x-misp.attribute.add | 预期不适用（原 blocked） | 0 / 0 / 0 | 1 / [200] | rollback_unavailable 参考接口没有补偿删除方法；执行会创建持久记录。  | attribute addition irreversible capability | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：参考接口没有补偿删除方法；执行会创建持久记录。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m3-mock-report.md; internal/mock/m3_mock_test.go#TestM3MockCoverage  |
| misp-misp | readonly | x-misp.events.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: events.search protocol |  |   |
| filigran-opencti | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| filigran-opencti | probe | indicators.search | ok | 0 / 0 / 0 | 1 / [200] |   | indicators.search protocol |  |   |
| filigran-opencti | dataset | observables | ok | 2 / 2 / 0 | 1 / [200] |   | M3 observables two inventory rows |  |   |
| filigran-opencti | readonly | x-filigran.indicators.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: indicators.search protocol |  |   |
| filigran-opencti | mutation | x-filigran.observable.create | 预期不适用（原 blocked） | 0 / 0 / 0 | 1 / [200] | rollback_unavailable 参考接口没有补偿删除方法；执行会创建持久记录。  | observable irreversible capability | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：参考接口没有补偿删除方法；执行会创建持久记录。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m3-mock-report.md; internal/mock/m3_mock_test.go#TestM3MockCoverage  |
| filigran-opencti | readonly | x-filigran.reports.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: reports.search protocol |  |   |
| thehive-cortex | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| thehive-cortex | probe | analyzers.list | ok | 0 / 0 / 0 | 1 / [200] |   | analyzers.list protocol |  |   |
| thehive-cortex | dataset | analysis-jobs | ok | 2 / 2 / 0 | 1 / [200] |   | M3 analysis-jobs two inventory rows |  |   |
| thehive-cortex | readonly | x-thehive.analyzers.read | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: analyzers.list protocol |  |   |
| thehive-cortex | mutation | x-thehive.observable.analyze | 预期不适用（原 blocked） | 0 / 0 / 0 | 1 / [200] | rollback_unavailable 参考接口没有补偿删除方法；执行会创建持久记录。  | analysis irreversible capability | plan:ok; execute:ok; verify:unavailable; rollback:unavailable | irreversible：包已明确声明不可逆：参考接口没有补偿删除方法；执行会创建持久记录。 本登记仅解释回滚不适用，未声明的事后校验仍保持 unavailable。 证据：docs/rounds/batches/m3-mock-report.md; internal/mock/m3_mock_test.go#TestM3MockCoverage  |
| defectdojo-defectdojo | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| defectdojo-defectdojo | probe | listproducts | ok | 0 / 0 / 0 | 1 / [200] |   | ListProducts request contract |  |   |
| defectdojo-defectdojo | dataset | vulnerability | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability normalization |  |   |
| prometheus-alertmanager-v0-27-0 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| prometheus-alertmanager-v0-27-0 | probe | status.get | ok | 0 / 0 / 0 | 1 / [200] |   | status.get request and response |  |   |
| prometheus-alertmanager-v0-27-0 | dataset | alerts | ok | 1 / 1 / 0 | 1 / [200] |   | alerts normalized factual rows |  |   |
| prometheus-alertmanager-v0-27-0 | dataset | receivers | ok | 1 / 1 / 0 | 1 / [200] |   | receivers normalized factual rows |  |   |
| prometheus-alertmanager-v0-27-0 | dataset | silences | ok | 1 / 1 / 0 | 1 / [200] |   | silences normalized factual rows |  |   |
| prometheus-alertmanager-v0-27-0 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health normalized output |  |   |
| prometheus-alertmanager-v0-27-0 | readonly | device.status.read | ok | 1 / 1 / 0 | 1 / [200] |   | device.status.read normalized output |  |   |
| prometheus-prometheus-v3-0-1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| prometheus-prometheus-v3-0-1 | probe | buildinfo.get | ok | 0 / 0 / 0 | 1 / [200] |   | buildinfo.get request and response |  |   |
| prometheus-prometheus-v3-0-1 | dataset | alerts | ok | 1 / 1 / 0 | 1 / [200] |   | alerts normalized factual rows |  |   |
| prometheus-prometheus-v3-0-1 | dataset | rules | ok | 1 / 1 / 0 | 1 / [200] |   | rules normalized factual rows |  |   |
| prometheus-prometheus-v3-0-1 | dataset | samples | ok | 1 / 1 / 0 | 1 / [200] |   | samples normalized factual rows |  |   |
| prometheus-prometheus-v3-0-1 | dataset | targets | ok | 2 / 2 / 0 | 1 / [200] |   | targets normalized factual rows |  |   |
| prometheus-prometheus-v3-0-1 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health normalized output |  |   |
| prometheus-prometheus-v3-0-1 | readonly | device.status.read | ok | 1 / 1 / 0 | 1 / [200] |   | device.status.read normalized output |  |   |
| openobserve-openobserve-v0-15-1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| openobserve-openobserve-v0-15-1 | probe | organizations.list | ok | 0 / 0 / 0 | 1 / [200] |   | organizations.list request and response |  |   |
| openobserve-openobserve-v0-15-1 | dataset | functions | ok | 1 / 1 / 0 | 1 / [200] |   | functions normalized factual rows |  |   |
| openobserve-openobserve-v0-15-1 | dataset | logs | ok | 1 / 1 / 0 | 1 / [200] |   | logs normalized factual rows |  |   |
| openobserve-openobserve-v0-15-1 | dataset | organizations | ok | 1 / 1 / 0 | 1 / [200] |   | organizations normalized factual rows |  |   |
| openobserve-openobserve-v0-15-1 | dataset | streams | ok | 1 / 1 / 0 | 1 / [200] |   | streams normalized factual rows |  |   |
| openobserve-openobserve-v0-15-1 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health normalized output |  |   |
| owasp-dependency-track-sca-v5-0 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| owasp-dependency-track-sca-v5-0 | probe | listprojects | ok | 0 / 0 / 0 | 1 / [200] |   | ListProjects request contract |  |   |
| owasp-dependency-track-sca-v5-0 | dataset | asset-software | ok | 1 / 1 / 0 | 1 / [200] |   | asset-software normalization |  |   |
| owasp-dependency-track-sca-v5-0 | dataset | vulnerability | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability normalization |  |   |
| crowdsec-security-engine | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| crowdsec-security-engine | probe | alerts.list | ok | 0 / 0 / 0 | 2 / [200] |   | alerts.list protocol |  |   |
| crowdsec-security-engine | dataset | alerts | ok | 2 / 2 / 0 | 2 / [200] |   | M3 alerts two inventory rows |  |   |
| crowdsec-security-engine | readonly | blocklist.read | ok | 2 / 2 / 0 | 2 / [200] |   | operation input: decisions.list protocol |  |   |
| crowdsec-security-engine | mutation | network.block_ip | ok | 0 / 0 / 0 | 9 / [200 201] |   | block full snapshot verify rollback | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| infobyte-faraday-v5-22 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| infobyte-faraday-v5-22 | probe | listworkspaces | ok | 0 / 0 / 0 | 1 / [200] |   | ListWorkspaces request contract |  |   |
| infobyte-faraday-v5-22 | dataset | asset-host | ok | 1 / 1 / 0 | 1 / [200] |   | asset-host normalization |  |   |
| infobyte-faraday-v5-22 | dataset | vulnerability | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability normalization |  |   |
| huoxian-dongtai-iast | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| huoxian-dongtai-iast | probe | listvulnerabilities | ok | 0 / 0 / 0 | 1 / [200] |   | ListVulnerabilities request contract |  |   |
| huoxian-dongtai-iast | dataset | asset-software | ok | 1 / 1 / 0 | 1 / [200] |   | asset-software normalization |  |   |
| huoxian-dongtai-iast | dataset | vulnerability | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability normalization |  |   |
| api7-enterprise-v3-10-2 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| api7-enterprise-v3-10-2 | probe | audit_logs.list | ok | 0 / 0 / 0 | 1 / [200] |   | audit_logs.list protocol |  |   |
| api7-enterprise-v3-10-2 | dataset | config-global_rules | ok | 1 / 1 / 0 | 1 / [200] |   | config-global_rules current state keeps old source dates |  |   |
| api7-enterprise-v3-10-2 | dataset | config-routes | ok | 1 / 1 / 0 | 1 / [200] |   | config-routes current state keeps old source dates |  |   |
| api7-enterprise-v3-10-2 | dataset | config-services | ok | 1 / 1 / 0 | 1 / [200] |   | config-services current state keeps old source dates |  |   |
| api7-enterprise-v3-10-2 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device health read capability |  |   |
| hermes-gateway-v1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| hermes-gateway-v1 | probe | health.check | ok | 0 / 0 / 0 | 1 / [200] |   | health.check protocol |  |   |
| hermes-gateway-v1 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device health read capability |  |   |

## 运维与流程（CMDB / ITSM） / Operations (CMDB / ITSM)

| 包 | 项目 | ID | 状态 | 行数 / 原始 / 映射错误 | 请求数 / HTTP | 原始原因 | 样例 | 阶段 | 不适用理由与证据 / 缺口建议 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| servicenow-cmdb | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| servicenow-cmdb | probe | servers.list | ok | 0 / 0 / 0 | 1 / [200] |   | OAuth password session |  |   |
| servicenow-cmdb | dataset | asset-application | ok | 1 / 1 / 0 | 1 / [200] |   | normalize asset-application |  |   |
| servicenow-cmdb | dataset | asset-server | ok | 3 / 3 / 0 | 1 / [200] |   | normalize asset-server |  |   |
| servicenow-cmdb | dataset | asset-service | ok | 1 / 1 / 0 | 1 / [200] |   | normalize asset-service |  |   |
| servicenow-cmdb | readonly | asset.lookup | ok | 1 / 1 / 0 | 3 / [200] |   | IP lookup ownership references |  |   |
| servicenow-cmdb | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | health read only |  |   |
| servicenow-itsm | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| servicenow-itsm | probe | table.list | ok | 0 / 0 / 0 | 1 / [200] |   | schema defaults |  |   |
| servicenow-itsm | dataset | incident-tickets | ok | 3 / 3 / 0 | 1 / [200] |   | updated time filter and collection time |  |   |
| servicenow-itsm | mutation | ticket.close | 预期不适用（原 blocked） | 0 / 0 / 0 | 4 / [200] | rollback_unavailable 所支持的基础流程关闭后不提供回滚；重开和问题再分析需独立授权流程。  | resolve incident before final close | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：所支持的基础流程关闭后不执行重开或再分析；已执行 plan/apply/verify，仅 rollback 不适用。 证据：internal/mock/r22a_servicenow_test.go#TestR22aServiceNowCloseResolvesBeforeClosing; packages/itsm/servicenow-itsm/README.md  |
| servicenow-itsm | mutation | ticket.comment | 预期不适用（原 blocked） | 0 / 0 / 0 | 3 / [200] | rollback_unavailable 日志字段追加后不可撤销，不提供删除回滚。  | append internal journal | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：ServiceNow 日志字段追加后不可撤销；已执行 plan/apply/verify，仅 rollback 不适用。 证据：internal/mock/r22a_servicenow_test.go#TestR22aServiceNowIncidentLifecycle; packages/itsm/servicenow-itsm/README.md  |
| servicenow-itsm | mutation | ticket.create | ok | 0 / 0 / 0 | 4 / [200 201] |   | create incident verify then cancel | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| servicenow-itsm | readonly | ticket.read | ok | 1 / 1 / 0 | 1 / [200] |   | read incident preserves raw values |  |   |
| servicenow-itsm | mutation | ticket.update | ok | 0 / 0 / 0 | 6 / [200] |   | update priority and assignee then restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| jira-cloud-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| jira-cloud-v3 | probe | system.info | ok | 0 / 0 / 0 | 1 / [200] |   | server info authenticated |  |   |
| jira-cloud-v3 | dataset | incident-task | ok | 3 / 3 / 0 | 1 / [200] |   | current task dataset and updated pushdown |  |   |
| jira-cloud-v3 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: server info authenticated |  |   |
| jira-cloud-v3 | mutation | ticket.close | ok | 0 / 0 / 0 | 11 / [200 204] |   | resolve close and reopen | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| jira-cloud-v3 | mutation | ticket.comment | 预期不适用（原 blocked） | 0 / 0 / 0 | 2 / [200 201] | rollback_unavailable 评论保留为协作历史，不提供自动删除。  | internal comment irreversible | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：评论保留为协作历史，绑定明确不可撤销；已执行 plan/apply/verify，仅 rollback 不适用。 证据：internal/mock/r22a_jira_test.go#TestR22aJiraMockAudit; packages/itsm/jira-cloud-v3/README.md  |
| jira-cloud-v3 | mutation | ticket.create | ok | 0 / 0 / 0 | 5 / [200 201 204] |   | create verify and cancel | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| jira-cloud-v3 | readonly | ticket.read | ok | 1 / 1 / 0 | 1 / [200] |   | read standard fields |  |   |
| jira-cloud-v3 | mutation | ticket.update | ok | 0 / 0 / 0 | 6 / [200 204] |   | update verify and restore snapshot | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| jira-dc-v2 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| jira-dc-v2 | probe | system.info | ok | 0 / 0 / 0 | 1 / [200] |   | server info authenticated |  |   |
| jira-dc-v2 | dataset | incident-task | ok | 3 / 3 / 0 | 1 / [200] |   | current task dataset and updated pushdown |  |   |
| jira-dc-v2 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: server info authenticated |  |   |
| jira-dc-v2 | mutation | ticket.close | ok | 0 / 0 / 0 | 11 / [200 204] |   | resolve close and reopen | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| jira-dc-v2 | mutation | ticket.comment | 预期不适用（原 blocked） | 0 / 0 / 0 | 2 / [200 201] | rollback_unavailable 评论保留为协作历史，不提供自动删除。  | internal comment irreversible | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：评论保留为协作历史，绑定明确不可撤销；已执行 plan/apply/verify，仅 rollback 不适用。 证据：internal/mock/r22a_jira_test.go#TestR22aJiraMockAudit; packages/itsm/jira-dc-v2/README.md  |
| jira-dc-v2 | mutation | ticket.create | ok | 0 / 0 / 0 | 5 / [200 201 204] |   | create verify and cancel | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| jira-dc-v2 | readonly | ticket.read | ok | 1 / 1 / 0 | 1 / [200] |   | read standard fields |  |   |
| jira-dc-v2 | mutation | ticket.update | ok | 0 / 0 / 0 | 6 / [200 204] |   | update verify and restore snapshot | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| blueking-cmdb-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| blueking-cmdb-v3 | probe | businesses.list | ok | 0 / 0 / 0 | 1 / [200] |   | business query probe |  |   |
| blueking-cmdb-v3 | dataset | businesses | ok | 1 / 1 / 0 | 1 / [200] |   | business normalization maps owner and business |  |   |
| blueking-cmdb-v3 | dataset | hosts | ok | 503 / 503 / 0 | 2 / [200] |   | host normalization preserves current-state time and custom raw |  |   |
| blueking-cmdb-v3 | readonly | asset.lookup | ok | 2 / 2 / 0 | 5 / [200] |   | IP lookup preserves ambiguous control areas |  |   |
| blueking-cmdb-v3 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | business query health |  |   |
| blueking-itsm | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| blueking-itsm | probe | service.get | ok | 0 / 0 / 0 | 1 / [200] |   | probe configured form |  |   |
| blueking-itsm | dataset | incident-tickets | ok | 203 / 203 / 0 | 3 / [200] |   | incident current state dataset |  |   |
| blueking-itsm | mutation | ticket.create | ok | 0 / 0 / 0 | 5 / [200] |   | create verify and withdraw | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| blueking-itsm | readonly | ticket.read | ok | 1 / 1 / 0 | 1 / [200] |   | read by stable ticket number |  |   |
| zentao-v1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| zentao-v1 | probe | module.probe | ok | 0 / 0 / 0 | 2 / [200 201] |   | probe configured Bug fallback |  |   |
| zentao-v1 | dataset | incident-tickets | ok | 3 / 3 / 0 | 2 / [200 201] |   | dataset normalized Bug fields |  |   |
| zentao-v1 | mutation | ticket.close | ok | 0 / 0 / 0 | 8 / [200 201] |   | resolve close verify then reactivate | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| zentao-v1 | mutation | ticket.create | ok | 0 / 0 / 0 | 4 / [200 201] |   | create verify then delete only returned id | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| zentao-v1 | readonly | ticket.read | ok | 1 / 1 / 0 | 2 / [200 201] |   | read never-edited Bug with null edit dates |  |   |
| zentao-v1 | mutation | ticket.update | ok | 0 / 0 / 0 | 7 / [200 201] |   | update verify and restore captured priority | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| netbox-v4 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| netbox-v4 | probe | system.status | ok | 0 / 0 / 0 | 1 / [200] |   | status Token |  |   |
| netbox-v4 | dataset | devices | ok | 1 / 1 / 0 | 1 / [200] |   | normalize devices |  |   |
| netbox-v4 | dataset | ips | ok | 3 / 3 / 0 | 1 / [200] |   | normalize ips |  |   |
| netbox-v4 | dataset | vms | ok | 1 / 1 / 0 | 1 / [200] |   | normalize vms |  |   |
| netbox-v4 | readonly | asset.lookup | ok | 2 / 2 / 0 | 8 / [200] |   | IP ownership enrichment |  |   |
| netbox-v4 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | operation input: status Token |  |   |
| glpi-v11 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| glpi-v11 | probe | tickets.list | ok | 0 / 0 / 0 | 2 / [200] |   | probe OAuth api scope and optional headers |  |   |
| glpi-v11 | dataset | incident-tickets | ok | 3 / 3 / 0 | 2 / [200] |   | dataset RSQL updated bound and incident normalization |  |   |
| glpi-v11 | mutation | ticket.close | 预期不适用（原 blocked） | 0 / 0 / 0 | 5 / [200 201] | rollback_unavailable 关闭会保留解决方案，补偿无法恢复原始时间线。  | solution then close verify | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：跟进和解决日志追加后不能恢复原始历史；关闭不可自动撤销。 plan、apply、verify 已由实际执行器测试，只登记 rollback 不适用。 证据：packages/itsm/glpi-v11/README.md; internal/mock/glpi_r22b_test.go#TestR22bGLPIMockAudit  |
| glpi-v11 | mutation | ticket.comment | 预期不适用（原 blocked） | 0 / 0 / 0 | 3 / [200 201] | rollback_unavailable 跟进作为审计证据保留，不提供删除补偿。  | private followup verify by ID | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：跟进和解决日志追加后不能恢复原始历史；关闭不可自动撤销。 plan、apply、verify 已由实际执行器测试，只登记 rollback 不适用。 证据：packages/itsm/glpi-v11/README.md; internal/mock/glpi_r22b_test.go#TestR22bGLPIMockAudit  |
| glpi-v11 | mutation | ticket.create | ok | 0 / 0 / 0 | 4 / [200 201 204] |   | create verify and soft delete rollback | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| glpi-v11 | readonly | ticket.read | ok | 1 / 1 / 0 | 2 / [200] |   | read native ticket |  |   |
| glpi-v11 | mutation | ticket.update | ok | 0 / 0 / 0 | 7 / [200] |   | update priority verify and exact snapshot restore | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| veops-cmdb-v2 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| veops-cmdb-v2 | probe | models.list | ok | 0 / 0 / 0 | 1 / [200] |   | schema defaults |  |   |
| veops-cmdb-v2 | dataset | businesses | ok | 3 / 3 / 0 | 1 / [200] |   | normalize businesses |  |   |
| veops-cmdb-v2 | dataset | servers | ok | 3 / 3 / 0 | 1 / [200] |   | normalize servers |  |   |
| veops-cmdb-v2 | dataset | vms | ok | 1 / 1 / 0 | 1 / [200] |   | normalize vms |  |   |
| veops-cmdb-v2 | readonly | asset.lookup | ok | 1 / 1 / 0 | 3 / [200] |   | lookup IP |  |   |
| veops-cmdb-v2 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | health model access |  |   |
| itop-cmdb-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| itop-cmdb-v3 | probe | servers.list | ok | 0 / 0 / 0 | 1 / [200] |   | token authentication |  |   |
| itop-cmdb-v3 | dataset | asset-application | ok | 1 / 1 / 0 | 1 / [200] |   | normalize asset-application |  |   |
| itop-cmdb-v3 | dataset | asset-server | ok | 1 / 1 / 0 | 1 / [200] |   | normalize asset-server |  |   |
| itop-cmdb-v3 | dataset | asset-virtual-machine | ok | 1 / 1 / 0 | 1 / [200] |   | normalize asset-virtual-machine |  |   |
| itop-cmdb-v3 | readonly | asset.lookup | ok | 1 / 1 / 0 | 4 / [200] |   | lookup attached people and teams |  |   |
| itop-cmdb-v3 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | health read only |  |   |
| itop-itsm-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| itop-itsm-v3 | probe | tickets.list | ok | 0 / 0 / 0 | 1 / [200] |   | probe password native form |  |   |
| itop-itsm-v3 | dataset | incident-tickets | ok | 2 / 2 / 0 | 1 / [200] |   | normalize UserRequest |  |   |
| itop-itsm-v3 | mutation | ticket.close | 预期不适用（原 blocked） | 0 / 0 / 0 | 4 / [200] | rollback_unavailable 基础流程最终关闭后不可重开；ev_reopen 仅适用于最终关闭前。  | resolve before final closure and verify | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：两个标准工单类没有统一撤单流转，案例日志不可删改，关闭为最终状态。 plan、apply、verify 已由实际执行器测试，只登记 rollback 不适用。 证据：packages/itsm/itop-itsm-v3/README.md; internal/mock/itop_r22b_test.go#TestR22bITopMockAudit  |
| itop-itsm-v3 | mutation | ticket.comment | 预期不适用（原 blocked） | 0 / 0 / 0 | 3 / [200] | rollback_unavailable 案例日志追加后不可撤销。  | append internal log and verify | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：两个标准工单类没有统一撤单流转，案例日志不可删改，关闭为最终状态。 plan、apply、verify 已由实际执行器测试，只登记 rollback 不适用。 证据：packages/itsm/itop-itsm-v3/README.md; internal/mock/itop_r22b_test.go#TestR22bITopMockAudit  |
| itop-itsm-v3 | mutation | ticket.create | 预期不适用（原 blocked） | 0 / 0 / 0 | 2 / [200] | rollback_unavailable 两种基础工单类别无统一取消流转，创建的工单保留用于审计。  | create service request and verify | plan:ok; execute:ok; verify:ok; rollback:unavailable | irreversible：两个标准工单类没有统一撤单流转，案例日志不可删改，关闭为最终状态。 plan、apply、verify 已由实际执行器测试，只登记 rollback 不适用。 证据：packages/itsm/itop-itsm-v3/README.md; internal/mock/itop_r22b_test.go#TestR22bITopMockAudit  |
| itop-itsm-v3 | readonly | ticket.read | ok | 1 / 1 / 0 | 1 / [200] |   | read standard ticket fields |  |   |
| itop-itsm-v3 | mutation | ticket.update | ok | 0 / 0 / 0 | 6 / [200] |   | update assigned ticket and restore snapshot | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| ralph-v3 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| ralph-v3 | probe | services.list | ok | 0 / 0 / 0 | 1 / [200] |   | read services |  |   |
| ralph-v3 | dataset | cloud | ok | 1 / 1 / 0 | 1 / [200] |   | normalize cloud |  |   |
| ralph-v3 | dataset | dc | ok | 1 / 1 / 0 | 1 / [200] |   | normalize dc |  |   |
| ralph-v3 | dataset | ips | ok | 2 / 2 / 0 | 1 / [200] |   | normalize ips |  |   |
| ralph-v3 | dataset | services | ok | 1 / 1 / 0 | 1 / [200] |   | normalize services |  |   |
| ralph-v3 | dataset | vm | ok | 1 / 1 / 0 | 1 / [200] |   | normalize vm |  |   |
| ralph-v3 | readonly | asset.lookup | ok | 1 / 1 / 0 | 5 / [200] |   | lookup dc by CI |  |   |
| ralph-v3 | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | health on empty service inventory |  |   |

## 公共情报服务 / Public intelligence services

| 包 | 项目 | ID | 状态 | 行数 / 原始 / 映射错误 | 请求数 / HTTP | 原始原因 | 样例 | 阶段 | 不适用理由与证据 / 缺口建议 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| nist-nvd-v2 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| nist-nvd-v2 | probe | cve.search | ok | 0 / 0 / 0 | 1 / [200] |   | cve.search API key omitted |  |   |
| nist-nvd-v2 | dataset | vulnerability-cve | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability-cve normalized current state |  |   |
| nist-nvd-v2 | readonly | x-nist.cve.lookup | ok | 1 / 1 / 0 | 1 / [200] |   | x-nist.cve.lookup complete read chain |  |   |
| nist-nvd-v2 | readonly | x-nist.cve.search | ok | 1 / 1 / 0 | 1 / [200] |   | x-nist.cve.search complete read chain |  |   |
| cisa-kev-v1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| cisa-kev-v1 | probe | kev.check | ok | 0 / 0 / 0 | 1 / [200] |   | kev.check preserves native response |  |   |
| cisa-kev-v1 | dataset | vulnerability-kev | ok | 3 / 3 / 0 | 1 / [200] |   | vulnerability-kev normalized current state |  |   |
| cisa-kev-v1 | readonly | x-cisa.kev.check | ok | 1 / 1 / 0 | 1 / [200] |   | x-cisa.kev.check complete read chain |  |   |
| first-epss-v1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| first-epss-v1 | probe | connectivity.probe | ok | 0 / 0 / 0 | 1 / [200] |   | configured readonly connectivity probe |  |   |
| first-epss-v1 | dataset | vulnerability-score | ok | 1 / 1 / 0 | 1 / [200] |   | vulnerability-score normalized current state |  |   |
| first-epss-v1 | readonly | x-first.scores.get | ok | 1 / 1 / 0 | 1 / [200] |   | x-first.scores.get complete read chain |  |   |
| shodan-internetdb-v1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| shodan-internetdb-v1 | probe | connectivity.probe | ok | 0 / 0 / 0 | 1 / [200] |   | configured readonly connectivity probe |  |   |
| shodan-internetdb-v1 | dataset | intel-ip | ok | 1 / 1 / 0 | 1 / [200] |   | intel-ip normalized current state |  |   |
| shodan-internetdb-v1 | readonly | x-shodan.ip.lookup | ok | 1 / 1 / 0 | 1 / [200] |   | x-shodan.ip.lookup complete read chain |  |   |
| alienvault-otx-v1 | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| alienvault-otx-v1 | probe | connectivity.probe | ok | 0 / 0 / 0 | 1 / [200] |   | configured readonly connectivity probe |  |   |
| alienvault-otx-v1 | dataset | intel-domain | ok | 1 / 1 / 0 | 1 / [200] |   | intel-domain normalized current state |  |   |
| alienvault-otx-v1 | dataset | intel-ip | ok | 1 / 1 / 0 | 1 / [200] |   | intel-ip normalized current state |  |   |
| alienvault-otx-v1 | readonly | x-alienvault.domain.check | ok | 1 / 1 / 0 | 2 / [200] |   | x-alienvault.domain.check complete read chain |  |   |
| alienvault-otx-v1 | readonly | x-alienvault.ip.check | ok | 1 / 1 / 0 | 2 / [200] |   | x-alienvault.ip.check complete read chain |  |   |
| fofa-network-space-mapper | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| fofa-network-space-mapper | probe | get.account.info | ok | 0 / 0 / 0 | 1 / [200] |   | GetAccountInfo protocol |  |   |
| fofa-network-space-mapper | dataset | intel-ip | ok | 1 / 1 / 0 | 1 / [200] |   | intel-ip current-state IOC translation |  |   |
| fofa-network-space-mapper | readonly | device.health | ok | 1 / 1 / 0 | 1 / [200] |   | device.health binding |  |   |

## 内置演示 / Built-in demos

| 包 | 项目 | ID | 状态 | 行数 / 原始 / 映射错误 | 请求数 / HTTP | 原始原因 | 样例 | 阶段 | 不适用理由与证据 / 缺口建议 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- | --- |
| demo-edr | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| demo-edr | probe | system.info | ok | 0 / 0 / 0 | 2 / [200] |   | schema defaults |  |   |
| demo-edr | dataset | alert | ok | 72 / 72 / 0 | 2 / [200] |   | alert normalization and translation |  |   |
| demo-edr | dataset | event-network_connection | ok | 480 / 480 / 0 | 2 / [200] |   | event-network_connection normalization and translation |  |   |
| demo-edr | dataset | event-process_start | ok | 480 / 480 / 0 | 2 / [200] |   | event-process_start normalization and translation |  |   |
| demo-firewall | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| demo-firewall | probe | system.info | ok | 0 / 0 / 0 | 2 / [200] |   | system info |  |   |
| demo-firewall | dataset | config-log-forward | ok | 6 / 6 / 0 | 2 / [200] |   | config-log-forward normalization |  |   |
| demo-firewall | dataset | config-object | ok | 6 / 6 / 0 | 2 / [200] |   | config-object normalization |  |   |
| demo-firewall | dataset | config-route | ok | 6 / 6 / 0 | 2 / [200] |   | config-route normalization |  |   |
| demo-firewall | dataset | event-audit | ok | 12 / 12 / 0 | 2 / [200] |   | event-audit normalization |  |   |
| demo-firewall | dataset | metric-top-source | ok | 12 / 12 / 0 | 2 / [200] |   | metric-top-source normalization |  |   |
| demo-firewall | dataset | metric-traffic | ok | 12 / 12 / 0 | 2 / [200] |   | metric-traffic normalization |  |   |
| demo-firewall | readonly | allowlist.read | ok | 1 / 1 / 0 | 2 / [200] |   | schema defaults |  |   |
| demo-firewall | readonly | blocklist.read | 预期不适用（原 gap） | 0 / 0 / 0 | 2 / [200] | empty_data  | operation input: paginated blocklist |  | initial_state：默认演示防火墙有意保持空黑名单，独立状态测试先真实封禁再读回，非空断言仅在有状态场景成立。 证据：docs/rounds/batches/m3-mock-report.md; internal/mock/m3_mock_lifecycle_test.go#TestM3DemoStatefulUnblockRestoresOriginalEntry  |
| demo-firewall | readonly | device.health | ok | 1 / 1 / 0 | 2 / [200] |   | readonly health capability |  |   |
| demo-firewall | readonly | device.status.read | ok | 1 / 1 / 0 | 2 / [200] |   | schema defaults |  |   |
| demo-firewall | readonly | network.address_group.read | ok | 1 / 1 / 0 | 2 / [200] |   | schema defaults |  |   |
| demo-firewall | mutation | network.block_ip | ok | 0 / 0 / 0 | 7 / [200] |   | block capability | plan:ok; execute:ok; verify:ok; rollback:ok |   |
| demo-firewall | readonly | network.policy.read | ok | 1 / 1 / 0 | 2 / [200] |   | schema defaults |  |   |
| demo-firewall | mutation | network.unblock_ip | 预期不适用（原 gap） | 0 / 0 / 0 | 6 / [200] | rollback_not_exercised  | audit reserved target | plan:ok; execute:ok; verify:ok; rollback:not_exercised | initial_state：全新演示防火墙没有待恢复前态，默认解封不能触发实际回滚写入。独立状态测试先封禁再解封，验证真实补偿写入、期限和备注原样恢复，最后清理。 证据：docs/rounds/batches/m3-mock-report.md; internal/mock/m3_mock_lifecycle_test.go#TestM3DemoStatefulUnblockRestoresOriginalEntry  |
| demo-hids | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| demo-hids | probe | system.info | ok | 0 / 0 / 0 | 1 / [200] |   | schema defaults |  |   |
| demo-hids | dataset | alert | ok | 72 / 72 / 0 | 1 / [200] |   | alert normalization and translation |  |   |
| demo-hids | dataset | asset-account | ok | 60 / 60 / 0 | 1 / [200] |   | asset-account normalization and translation |  |   |
| demo-hids | dataset | asset-host | ok | 60 / 60 / 0 | 1 / [200] |   | asset-host normalization and translation |  |   |
| demo-hids | dataset | asset-port | ok | 60 / 60 / 0 | 1 / [200] |   | asset-port normalization and translation |  |   |
| demo-hids | dataset | asset-process | ok | 60 / 60 / 0 | 1 / [200] |   | asset-process normalization and translation |  |   |
| demo-hids | dataset | asset-software | ok | 60 / 60 / 0 | 1 / [200] |   | asset-software normalization and translation |  |   |
| demo-hids | dataset | baseline | ok | 60 / 60 / 0 | 1 / [200] |   | baseline normalization and translation |  |   |
| demo-hids | dataset | event-file | ok | 480 / 480 / 0 | 1 / [200] |   | event-file normalization and translation |  |   |
| demo-hids | dataset | event-login | ok | 480 / 480 / 0 | 1 / [200] |   | event-login normalization and translation |  |   |
| demo-hids | dataset | event-process_start | ok | 480 / 480 / 0 | 1 / [200] |   | event-process_start normalization and translation |  |   |
| demo-hids | dataset | risk-weak_password | ok | 60 / 60 / 0 | 1 / [200] |   | risk-weak_password normalization and translation |  |   |
| demo-intel | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| demo-intel | probe | system.info | ok | 0 / 0 / 0 | 1 / [200] |   | schema defaults |  |   |
| demo-intel | dataset | intel-domain | ok | 40 / 40 / 0 | 1 / [200] |   | intel-domain normalization and translation |  |   |
| demo-intel | dataset | intel-hash | ok | 40 / 40 / 0 | 1 / [200] |   | intel-hash normalization and translation |  |   |
| demo-intel | dataset | intel-ip | ok | 40 / 40 / 0 | 1 / [200] |   | intel-ip normalization and translation |  |   |
| demo-intel | dataset | intel-url | ok | 40 / 40 / 0 | 1 / [200] |   | intel-url normalization and translation |  |   |
| demo-ndr | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| demo-ndr | probe | system.info | ok | 0 / 0 / 0 | 1 / [200] |   | schema defaults |  |   |
| demo-ndr | dataset | alert | ok | 72 / 72 / 0 | 1 / [200] |   | alert normalization and translation |  |   |
| demo-ndr | dataset | event-dns | ok | 480 / 480 / 0 | 1 / [200] |   | event-dns normalization and translation |  |   |
| demo-ndr | dataset | event-network_connection | ok | 480 / 480 / 0 | 1 / [200] |   | event-network_connection normalization and translation |  |   |
| demo-scanner | mock | start | ok | 0 / 0 / 0 | 0 / [] |   | schema defaults |  |   |
| demo-scanner | probe | system.info | ok | 0 / 0 / 0 | 1 / [200] |   | schema defaults |  |   |
| demo-scanner | dataset | risk-exposure | ok | 60 / 60 / 0 | 1 / [200] |   | risk-exposure normalization and translation |  |   |
| demo-scanner | dataset | risk-misconfiguration | ok | 60 / 60 / 0 | 1 / [200] |   | risk-misconfiguration normalization and translation |  |   |
| demo-scanner | dataset | vulnerability | ok | 60 / 60 / 0 | 1 / [200] |   | vulnerability normalization and translation |  |   |
