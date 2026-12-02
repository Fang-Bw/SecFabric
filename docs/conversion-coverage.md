# R4 转换覆盖率与协议演进输入

输入固定为 `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8`。下表保留各轮转换时的统计，过程记录位于 `docs/conversion/{hub,builtin}/`，无人工补数。未连接真实设备；开发期只按用户授权离线执行原样抽取的上游纯签名/编码函数，不导入 flocks 运行时。

**converted 表示声明式请求形态与指定默认认证路径已映射，不表示整个 handler 的控制流、全部可选参数或真机业务语义已复刻。** 所有生成包用例带 `generated` 标签，只验证请求构造。源码签名向量与会话 wire 回归另行验证认证；仍不等于真实设备兼容认证。

## 计数与归因

- `pathSource` 为 `catalog | static | manual`；`authStatus` 为 `mapped | converter-gap | protocol-gap`。这两个维度替代原 T1/T2/T3；`auth` 保留具体策略。`mapped` 指下述边界内的认证映射，包级边界另列 note。
- catalog 每条条目一个源条目，具名别名不重复计数。static 按工具 action enum 去重并排除 test；360 两包额外计入 `DOCUMENTED_API_METHODS` 静态原始接口。具名 action 与 raw 接口可能指向相同 HTTP 路径，因此分母不是设备唯一接口数。
- coverage = converted / sourceEntries。generated-case 不增加分母或 converted；needs-manual/unsupported 不计成功。
- `category` 是技术位置（auth/path/schema/body/response/other）；`gapType` 是归因：`converter-gap` 表示协议已有表达方式但转换/清单或生命周期实现未完成，`protocol-gap` 必须有当前协议缺失行为的证据。`plugin-required` 仍保留兼容枚举，本批数据没有支持“必须 go-plugin”的证据，计数为零。
- `summary.gaps` 同时汇总技术位置和 gapType，**不能横向相加**。它还包含 `note:true` 的包级说明；note 不进入源操作分母。本表最后两列只统计非 note 的源条目缺口，完整 note 在机器报告及包 README。

## 逐插件结果

| 插件 | 路径来源 | 认证状态 / 策略 | 源条目 | converted | 覆盖率 | generated | converter-gap | protocol-gap |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| [360-fw-v5-5](conversion/hub/360_fw_v5_5.json) | static | mapped / session | 493 | 482 | 97.77% | 482 | 11 | 0 |
| [360-waf-v5-5](conversion/hub/360_waf_v5_5.json) | static | mapped / session | 121 | 75 | 61.98% | 75 | 44 | 2 |
| [chaitin-dongjian-v2-8](conversion/hub/chaitin_dongjian_v2_8.json) | catalog | mapped / apikey | 121 | 121 | 100.00% | 121 | 0 | 0 |
| [chaitin-muyun-api-v3](conversion/hub/chaitin_muyun_api_v3.json) | catalog | mapped / apikey | 778 | 778 | 100.00% | 778 | 0 | 0 |
| [chaitin-safeline-waf-v1-0-0](conversion/hub/chaitin_safeline_waf_v1_0_0.json) | catalog | mapped / apikey | 82 | 82 | 100.00% | 82 | 0 | 0 |
| [huaweicloud-waf-v39](conversion/hub/huaweicloud_waf_v39.json) | static | mapped / sign | 44 | 44 | 100.00% | 44 | 0 | 0 |
| [huorong-edr-v1-0](conversion/hub/huorong_edr_v1_0.json) | static | mapped / sign | 12 | 12 | 100.00% | 12 | 0 | 0 |
| [onesig-v2-5-3-d20250710](conversion/hub/onesig_v2_5_3_D20250710.json) | static | mapped / session | 338 | 296 | 87.57% | 296 | 3 | 39 |
| [onesig-v2-5-3-d20260321](conversion/hub/onesig_v2_5_3_D20260321.json) | static | mapped / session | 338 | 296 | 87.57% | 296 | 3 | 39 |
| [sangfor-af-v8-0-48](conversion/hub/sangfor_af_v8_0_48.json) | static | mapped / session | 32 | 30 | 93.75% | 30 | 2 | 0 |
| [sangfor-af-v8-0-85](conversion/hub/sangfor_af_v8_0_85.json) | static | mapped / session | 47 | 45 | 95.74% | 45 | 2 | 0 |
| [sangfor-atrust-v3](conversion/hub/sangfor_atrust_v3.json) | catalog | mapped / sign | 96 | 96 | 100.00% | 96 | 0 | 0 |
| [secgate3600-v3-6-6-0](conversion/hub/secgate3600_v3_6_6_0.json) | catalog | mapped / session | 400 | 400 | 100.00% | 400 | 0 | 0 |

合计 **2757/2902，95.00%**；**2757** 条 generated。未转换 **145** 条，其中 converter-gap **65**、protocol-gap **80**。本次未通过扩大分母、生成额外通过样例或弱化校验提高覆盖率。

## 本次归因修正

原报告为六个插件生成 auth:none 骨架，把“转换器尚未映射”记为 plugin-required，并据此建议设计签名插件边界；原数字是 1552/2902（53.48%）。这混淆了实现进度与协议表达力，结论撤回。

360 FW/WAF 的主要认证在原 session 模型内已可表达。D15 增加有限的摘要/RSA/UTC 函数、签名请求上下文和 session.before 后，火绒、Huawei AK/SK、OneSIG 两版默认认证也可声明；没有引入任意 Python 执行或 go-plugin。改正后新增 converted 仅来自原有请求操作的真实认证映射，generated 总数维持 2757。

同时纠正原 body 归因：OneSIG 每版 39 条中只有 8 条是 multipart 请求，31 条是保存二进制响应为本地文件。HTTP 请求本身可表达，但未保留完整文件交付行为，所以仍不计 converted。AF `get_interface_status` 是条件二选一单请求，不能因为静态提取器拒绝就称为协议无法分支。

## R14：flocks 内置插件（`.flocks/plugins/tools/device/`）

来源：`flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/`。下表保留 R14 与 R14b 的转换统计；R15 将统计与来源坐标集中到过程文档，参考文件由本机固定检出单独解出，仓库不再分发这些输入。

| 内置插件 / 实际报告 | R14 修复前 | R14b converted / 源条目 | generated | 认证状态 / 策略 | converter-gap | protocol-gap | 剩余边界 |
| --- | --- | --- | ---: | --- | ---: | ---: | --- |
| [`sangfor_af_v8_0_106`](conversion/builtin/sangfor_af_v8_0_106.json) | 58/60 (96.67%) | 58/60 (96.67%) | 58 | mapped / session | 2 | 0 | 登录工具与条件路径 |
| [`tdp_v3_3_10`](conversion/builtin/tdp_v3_3_10.json) | 0/93 (0%) | 103/106 (97.17%) | 103 | mapped / apikey | 3 | 0 | 2 条二进制结果投影、1 条动态/聚合路径 |
| [`onesec_v2_8_2`](conversion/builtin/onesec_v2_8_2.json) | 0/49 (0%) | 49/49 (100.00%) | 49 | mapped / apikey | 0 | 0 | 无源条目缺口 |
| [`ngsoc_v4_15_1`](conversion/builtin/ngsoc_v4_15_1.json) | 0/35 (0%) | 33/35 (94.29%) | 33 | mapped / apikey | 0 | 2 | SSE 与本地下载交付 |
| [`skyeye_v4_0_14_0_SP2`](conversion/hub/skyeye_v4_0_14_0_SP2.json) | 失败 (0/0) | 3/6 (50.00%) | 3 | mapped / apikey | 3 | 0 | 3 条二进制结果投影；交互会话另列 note |
| [`sangfor_edr_webcli`](conversion/builtin/sangfor_edr_webcli.json) | 失败 | 13/20 (65.00%) | 13 | mapped / apikey | 0 | 7 | 7 条认证生命周期操作 |
| [`sangfor_xdr_v2_2`](conversion/builtin/sangfor_xdr_v2_2.json) | 失败 | 25/26 (96.15%) | 25 | mapped / sign | 1 | 0 | 1 条动态路径；auth_code 解密另列 note |
| [`sangfor_sip_v92`](conversion/builtin/sangfor_sip_v92.json) | 失败 | 9/9 (100.00%) | 9 | mapped / session | 0 | 0 | 无源条目缺口 |
| [`ngtip_v5_1_5`](conversion/builtin/ngtip_v5_1_5.json) | 失败 | 18/18 (100.00%) | 18 | mapped / apikey | 0 | 0 | 独立 query_base_url 另列 note |
| [`onesandbox_v3`](conversion/builtin/onesandbox_v3.json) | 失败 | 14/19 (73.68%) | 14 | mapped / apikey | 3 | 2 | 3 条动态路径、文件上传/下载 |
| [`onesig_v2_5_3`](conversion/builtin/onesig_v2_5_3.json) | 离线用例失败 | 34/34 (100.00%) | 34 | mapped / apikey | 0 | 0 | 已修复内置策略签名与表达式 |
| [`qingteng_v3_4_1_66`](conversion/builtin/qingteng_v3_4_1_66.json) | 失败 | 122/128 (95.31%) | 122 | mapped / session | 6 | 0 | 6 条动态分发路径 |

合计 **481/510，94.31%**；**481** 条 generated。未转换 **29** 条，其中 converter-gap **18**、protocol-gap **11**。表中的 gap 只数源条目，包级 note 不计分母；认证 mapped 表示指定默认路径可表达，不包含登录生命周期的全部分支。

分母变动有明确来源：TDP 由 93 增至 106，按工具作用域保留同名 action；SkyEye 由 0 增至 6，纳入无 action enum 的工具；EDR 的 20 条来自 collection section、目录外同 provider 资产 YAML 与认证工具。未将生成测试增加到分母。OneSIG 修复前虽然内部报告曾记 34/34，但生成包离线失败，不能算成功；现已用内置版策略签名通过独立向量及 wire 回归。

21 个现有包已按有效文件集合机械展平为单层。这里保留历史统计，当前转换器输出不覆盖产品包。配置 `SF_FLOCKS_REFERENCE` 后运行 `GOTOOLCHAIN=local GOFLAGS=-p=2 go test -count=1 ./internal/convert/flocks` 可执行真实来源回归；未配置时明确跳过这些回归，自写合成夹具仍执行。

认证证据见 [内置签名向量](../testdata/flocks-builtin-auth-vectors.json) 和 [固定源码清单](../tools/vectors/builtin_sources.json)。SkyEye/EDR 接受外部提供的 Cookie、CSRF 或 login_token，验证码、浏览器登录与会话轮换不计为已自动转换。XDR 要求预解码 AK/SK，auth_code 的 AES-CBC 解码保留 protocol-gap note。NGSOC SSE 与本地文件交付、OneSandbox multipart 与本地下载属协议边界；SkyEye/TDP 的二进制 Base64 结果投影可由现有协议表达，仍记 converter-gap。

静态转换只保证确定的请求形态；调用方提供 wire query/body。源端分页循环、时间窗口默认值、复杂 response 投影和动态分发不声称已复刻，具体保守边界见各报告的 warnings/note。人工层继续提供 R14 已交付的完整业务操作。

## 认证证据与明确边界

- **360 FW**：handler 337–350 的 user/pwd 登录、顶层 authorization 和原样 Authorization 已映射；429–437 的数组包装、401 与 message/msg/error 的 Python falsy 回退已验证。只接受非空标量授权值，对结构化 token 明确拒绝，避免把 Python 容器表示作为凭证。上游网络/解析错误后重登（382–399）无法由仅检查响应的 reloginWhen 完整表达，单列 protocol-gap note。
- **360 WAF**：228–243 登录字段与 510–523 Cookie 字段，包括 bool 的 `True/False` 编码和可选 platform，逐字对比上游向量；query 采用 525–536 的单个 JSON query 参数。543–550 的业务过期码/消息已映射。250–263 logout 已声明且保留 token/role 原 JSON 类型；执行器尚无自动 logout/缓存失效命令。连接异常后登录重试（268–282）仍为协议边界。
- **火绒**：`huorong.handler.py:96–125` 原函数生成固定向量；HMAC-SHA1/Base64、MD5/Base64、到期时间与 Python quote 保留 `/` 的行为逐字一致。对实际发送的 compact JSON 字节签名；不声称与上游 `json.dumps` 的空格布局一致。所有已转换固定路径均为单前导 `/`。
- **Huawei**：`hw_waf.handler.py:148–216` 的实际算法含四级 HMAC 派生密钥、固定三项 signed headers、原样 URI，不是复核表所述补尾斜杠算法。向量覆盖空体、Unicode、数组/null、查询编码、端口和尾斜杠边界。请求 query 使用 SFP 的排序编码，签名与实际 wire 字节一致。**当前包明确要求 AK/SK**；235–259 的 X-Auth-Token 备选方案可用 apikey 表达，但尚未实现转换选择，记 converter-gap note，表单不再接受后静默忽略 token。
- **OneSIG**：20260321 的 577–675 是 captcha→pubkey→RSA-OAEP 登录；20250710 的 580–676 是 captcha→明文密码登录。新版 SHA-256 默认值与可选 SHA-1 均解密回原密码；旧版不虚构 RSA 登录。401/403、1019–1022 会完整重做登录链；普通 query 默认 lang=zh，并保留显式值。支持无人交互登录，验证码/TOTP 和 post-login challenge 分支明确拒绝。
- **OneSIG 剩余边界**：当前按名称合并 before/login 的同源静态 Cookie，没有完整 CookieJar 的 Domain/Path/Secure/Expires/Max-Age 语义，也不处理业务响应 cookie 轮换（源 `_request_json` / `aiohttp.CookieJar`）；记 protocol-gap note。新 1956–1979、旧 1968–1991 的可选 encrypt_fields、强制改密未被默认 body 透传覆盖，属于有限操作/能力映射待补。session 使用 20 分钟 TTL，非源端完全一致的缓存生命周期。
- aTrust 的期望值也已改由上游 `_query_pairs/_signature_headers` 生成并用于独立 wire 回归；其可选 route-specific lang 仍由用户提供。AF 的 9 分钟惰性过期不等同于源 keepalive。

向量生成器、原函数完整文件/切片 SHA-256 与行号：[tools/vectors/README.md](../tools/vectors/README.md)、[sources.json](../tools/vectors/sources.json)、[flocks-auth-vectors.json](../testdata/flocks-auth-vectors.json)。RSA 仅记录 OAEP 参数与上游来源引用；Python 和 Go 各自在运行时生成内存密钥对，前者执行两版上游函数并解密检查，后者解密转换后 SFP 发出的实际登录密文。私钥不落盘、不入库。边界用例不是虚构的供应商操作，不计入转换覆盖率。

## 补充后仍存在的协议演进输入

1. **文件请求与产物交付**：17 条 multipart 上传（OneSIG 8×2、360 WAF 1）需要类型受限的非 JSON 编码/文件输入；63 条完整下载行为（OneSIG 31×2、WAF 1）需要受治理的 artifact 交付。OneSIG 新版 1983–2021、2089–2105、1912–1932，旧版对应 1995–2033、2101–2117、1924–1944；WAF 上传 422–463、下载 352–378。现有有界非 JSON 响应和 base64Encode 能返回内容，但不等于源 saved_path 或流式文件输出。
2. **认证生命周期的真实边界**：传输/解析失败后重登、交互 challenge、业务响应 cookie 轮换及完整 cookie 属性语义，需要明确可测试的协议行为。已有 logout 字段与 keepalive/缓存失效的运行时工作分别记录，不把“已有字段尚未执行”包装成新的签名插件需求。
3. **请求/响应数据语义**：OpenAPI 的顶层 JSON null 与“省略 body”仍不可区分；非 JSON 编码、可选 header 省略、复杂 serialization、递归/dynamic ref 等保守拒绝，须逐项确定协议还是转换器缺口后再扩展。不能从 flocks 静态提取失败直接推导新增控制流协议。

其余 65 条源缺口不构成新协议必要性的证据：AF 条件查询可拆固定操作与已有 steps/skipIf；WAF 的单请求包装、有限目录分发和六个复合写流程可映射为既有操作/能力（写治理执行属 R5）；FW 的目录和 raw wrapper 应归一化到已知接口。认证入口、logout 与本地清单也不能冒充设备路径不支持。**本批证据不支持预设 go-plugin 边界。**

## 验收与业务证据

13 包持续进行全量转换、validate/test、全目录逐字 golden；R5 将两个旗舰包的写能力用例改为真实执行，含 verify 和 rollback；当前没有写能力 SKIPPED，运行数字见 源码仓库 `docs/rounds/R5-report.md`。catalog 五包 1477/1477、AF 30/32 与45/47 的原验收指标保持满足。OpenAPI/OctoBus 自写夹具、D13 导入/API/UI/执行验证保持回归；OctoBus 实例环境未配置时测试明确 SKIP，未读取其源码。

所有完成定义命令、临时 PG 全仓 verbose 测试、五个 Chromium 配置的真实结果见 源码仓库 `docs/rounds/R4-report.md`「外部复核处理」。没有业务 JSON Schema 的透传操作仍需真机复核；tests/live 未执行，旗舰写能力双闸门保持默认 false。

### R5 D16 目标合约复核

当前 13 个 flocks 转换包产出设备操作，未声明 mutation 能力 definitions/bindings，不通过猜测字段名自动补目标。转换输出统一经过 SFP 校验：若后续加入写能力，必须显式声明 `x-sf-target`，否则 `Finalize` 拒绝输出。转换器生成说明已同步 D16；13 包重新生成并纳入完整离线回归。
