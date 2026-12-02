# topsec-waf-v3-262406-30229

## 会话边界

本包暴露单次原生 HTTP 原语，不复刻参考 RPC 的自动登录、令牌队列或业务响应轮换。Login 是 L2 会话变更，仅返回脱敏的成功状态；不会把返回的 session 自动交给后续调用。实际业务的 session_token、session_secret、cookie 和 user_mark 必须由授权操作者另行取得并更新为 secret 凭据。一次性 token 每次调用后必须另行补充；并发共享同一 token 不受支持，设备拒绝重用时本包返回失败，不自动重试。

只接受原生 direct JSON 分支；base64 JSON、带轮换令牌前缀的响应均失败关闭。CEL 当前没有 JSON parse，执行器不吸收业务响应 token。返回值采用白名单，仅成功布尔值及只读 rows/total，避免泄露新会话字段。无自动 session 生命周期，故不提供 Demo。

所有写方法均 raw L2，无默认响应能力绑定，也不宣称所有权检查或回滚完成。

## 有界原语范围

ShowIpGroups/ShowServerPolicies 仅无过滤列表；其他 show 方法显式 securityPolicy。AddBlackIp/AddWhiteIp 仅 global 原语，scope=none 的创建、绑定和失败回滚 wrapper 不支持。ServerPolicy add/modify 要求全部七个字段，不会把空省略字段误认为不变。CustomPolicy add/modify 仅一个显式条件；不存在条件数组截断，多条件不支持。

codeRun 使用 secret.session_secret + secret.session_token + 原生 path + 按原生字段插入顺序构造的命令 JSON 的 MD5；平铺参数由相同已声明输入组成，但签名 JSON 不经 map 排序。条件 JSON 也是 native 顺序。独立 mock 重建签名消息并拒绝错误签名和 token 重用。登录 AES 为 PKCS#7，长度字段按 UTF-16 code unit，key/IV 仅 secret。只读探针需要预先供应手工有效会话，无法空状态自动登录，故无 Demo。

## 原生方法映射

| RPC | 原语 | 分类 |
| --- | --- | --- |
| Login | `login`: GET `/home/restLogin/` | mutation / L2 |
| ShowIpGroups | `ip_groups.show`: GET `/home/default/show/` | readonly / L0 |
| ShowServerPolicies | `server_policies.show`: GET `/home/default/show/` | readonly / L0 |
| AddBlackIp | `ip_groups.add_black`: POST `/home/default/add/` | mutation / L2 |
| AddWhiteIp | `ip_groups.add_white`: POST `/home/default/add/` | mutation / L2 |
| DeleteIpGroup | `ip_groups.delete`: POST `/home/default/delete/` | mutation / L2 |
| AddServerPolicy | `server_policies.add`: POST `/home/default/add/` | mutation / L2 |
| ModifyServerPolicy | `server_policies.modify`: POST `/home/default/modify/` | mutation / L2 |
| DeleteServerPolicy | `server_policies.delete`: POST `/home/default/delete/` | mutation / L2 |
| ShowCustomPolicies | `custom_policies.show`: GET `/home/default/show/` | readonly / L0 |
| ShowDefencePolicy | `defence.show`: GET `/home/default/show/` | readonly / L0 |
| ShowRuleActions | `rule_actions.show`: GET `/home/default/show/` | readonly / L0 |
| DeleteCustomPolicy | `custom_policies.delete`: POST `/home/default/delete/` | mutation / L2 |
| AddCustomPolicy | `custom_policies.add`: POST `/SE/Security/userDefinedAdd/` | mutation / L2 |
| ModifyCustomPolicy | `custom_policies.modify`: POST `/SE/Security/userDefinedEdit/` | mutation / L2 |
| ShowBuiltRules | `built_rules.show`: GET `/SE/builtRule/showList/` | readonly / L0 |
| SearchBuiltRules | `built_rules.search`: GET `/SE/builtRule/searchList/` | readonly / L0 |

所有方法均有离线与 parity 用例；parity 包含实际 wrapper 登录差异，不代表完整 RPC 等价。未做真实设备验证。

Facts: `octobus@fe5f59b:services/topsec__waf_v3-262406-30229#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/topsec-waf-v3-262406-30229` and the local `tools/octobus-parity` command. Outputs intentionally expose only sanitized success or rows/total; parity reports preserve RPC output differences and wrapper limitations.

## 凭据配置

`base_url` 是设备源站，TLS 校验默认开启；`username` 默认 demo，仅供演示，应设置为授权账号。密码、AES key/IV、会话 token/secret/cookie/user_mark 都是 secret，不出现在业务输入。手工包登录需 password/aes_key/aes_iv，业务需预置当前会话字段；WAF 3.2294 仅需 username/password，其他认证材料由原生 preflight 获取。单次令牌操作均禁用 idempotent transport retry。

## CustomPolicy 输入边界（审读修订）

`custom_policies.add` 未提供 enable/level/processPhase/actionType 时，按原生缺省值发送 `on` / `medium` / `request_header` / `deny`。securityPolicy、name、variableName、operator、expression 必须显式提供非空且非全空白字符串；显式空的状态/级别/阶段/动作也拒绝。

`custom_policies.modify` 是**完整字段修改原语**，不支持省略字段的 partial patch：全部 12 个字段均 required，无默认值。securityPolicy、name、enable、level、processPhase、actionType、variableName、operator、expression 必须非空；actionData、logInfo、variableInput 必须显式提供，但允许显式空字符串用于清空。输入缺任何字段在请求前拒绝，不把省略默认为清空。仅支持一个显式条件；native 多条件/无条件修改形状仍不支持。

签名 JSON 与 form 始终使用同一组已校验/填默认后的值，保留 native 字段顺序。独立 mock 按资源类型、security policy 作用域与名称存储，add/modify/delete 操作同一对象；不存在对象的 modify 失败，列表与删除不会跨资源类型或作用域。
