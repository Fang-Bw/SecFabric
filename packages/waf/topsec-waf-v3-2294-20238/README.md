# topsec-waf-v3-2294-20238

原生 get_miks 返回 base64 AES 密钥与 PHPSESSID；session.before 保存二者。登录零填充 AES-CBC，key=IV，登录 form 返回 text token；后续业务为 JSON POST，保持可重复 token。401/403 完整重登一次。AES 密钥只由 auth 引用，密码仅 secret；为忠实于参考按字符计数的零填充实现，凭据 schema 限定 ASCII 密码，不声称非 ASCII 参考兼容。真实只读 blacklist.list 可从空状态执行，Demo 使用该探针。写方法 raw L2。URL 添加当前支持非 redirect action，显式拒绝 redirect 而非忽略 action-data；表达式 DSL 内容须由授权操作者提供。只读保留 rows/total，写返回脱敏成功状态。

## 原生方法映射

| RPC | 原语 | 分类 |
| --- | --- | --- |
| AddBlacklistIP | `blacklist.add`: POST `/api/v1/ip_group_add` | mutation / L2 |
| DeleteBlacklistIP | `blacklist.delete`: POST `/api/v1/ip_group_delete` | mutation / L2 |
| ListBlacklistIPs | `blacklist.list`: POST `/api/v1/ip_group_show` | readonly / L0 |
| DeleteUrlBlock | `url.delete`: POST `/api/v1/user_policy_delete` | mutation / L2 |
| SetUrlBlockStatus | `url.status`: POST `/api/v1/user_policy_modify` | mutation / L2 |
| ListUrlBlocks | `url.list`: POST `/api/v1/user_policy_show` | readonly / L0 |
| AddUrlBlock | `url.add`: POST `/api/v1/user_policy_add` | mutation / L2 |

所有方法均有离线与 parity 用例；parity 包含实际 wrapper 登录差异，不代表完整 RPC 等价。未做真实设备验证。

Facts: `octobus@fe5f59b:services/topsec__waf_v3-2294-20238#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/topsec-waf-v3-2294-20238` and the local `tools/octobus-parity` command. Outputs intentionally expose only sanitized success or rows/total; parity reports preserve RPC output differences and wrapper limitations.

## 凭据配置

`base_url` 是设备源站，TLS 校验默认开启；`username` 默认 demo，仅供演示，应设置为授权账号。密码、AES key/IV、会话 token/secret/cookie/user_mark 都是 secret，不出现在业务输入。手工包登录需 password/aes_key/aes_iv，业务需预置当前会话字段；WAF 3.2294 仅需 username/password，其他认证材料由原生 preflight 获取。单次令牌操作均禁用 idempotent transport retry。

业务 POST 的 body 为 JSON，但原生 Content-Type 是 `text/plain;charset=UTF-8`，已按事实保留。现有 parity recorder 仅写 JSON 响应；将 text token 作为字符串夹具会添加引号/换行，因此该对照不能证明 text 登录等价。独立 mock 和执行器测试发送真实 text，不依赖此夹具假象。

独立 mock 按 IP 组 / URL 策略类型和 security-policy 作用域隔离同名资源。URL status 仅合并显式状态字段，保留已有 condition/action/log-message；修改不存在的规则失败。未知路径、HTTP 方法或 command 组合拒绝，不产生合成成功。
