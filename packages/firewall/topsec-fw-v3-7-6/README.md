# topsec-fw-v3-7-6

## 会话边界

本包暴露单次原生 HTTP 原语，不复刻参考 RPC 的自动登录、令牌队列或业务响应轮换。Login 是 L2 会话变更，仅返回脱敏的成功状态；不会把返回的 session 自动交给后续调用。实际业务的 session_token、session_secret、cookie 和 user_mark 必须由授权操作者另行取得并更新为 secret 凭据。一次性 token 每次调用后必须另行补充；并发共享同一 token 不受支持，设备拒绝重用时本包返回失败，不自动重试。

只接受原生 direct JSON 分支；base64 JSON、带轮换令牌前缀的响应均失败关闭。CEL 当前没有 JSON parse，执行器不吸收业务响应 token。返回值采用白名单，仅成功布尔值及只读 rows/total，避免泄露新会话字段。无自动 session 生命周期，故不提供 Demo。

所有写方法均 raw L2，无默认响应能力绑定，也不宣称所有权检查或回滚完成。

无真实只读方法。tests/probe.yaml 引用 mutation blacklist.add 且空输入不满足 ip，不能用作设备健康探针。2U/3.7.6 的批量 IP 仅实现单个 IPv4，显式字段 ip，数组或额外参数被拒绝，不截断。AES 零填充，2U base64、5U 带单引号 base64、3.7.6 hex；key/IV 都由 secret 提供，无固化厂家常量。长度字段按 UTF-16 code unit 计算。

## 原生方法映射

| RPC | 原语 | 分类 |
| --- | --- | --- |
| Login | `login`: POST `/home/restLogin/` | mutation / L2 |
| AddBlacklistIP | `blacklist.add`: POST `/home/default/blackWhite/whiteIpAdd/` | mutation / L2 |
| DeleteBlacklistIP | `blacklist.delete`: POST `/home/default/blackListSpread/deleteLots/` | mutation / L2 |
| Logout | `logout`: GET `/home/restLogout/` | mutation / L2 |

所有方法均有离线与 parity 用例；parity 包含实际 wrapper 登录差异，不代表完整 RPC 等价。未做真实设备验证。

Facts: `octobus@fe5f59b:services/topsec__fw_v3-7-6#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/firewall/topsec-fw-v3-7-6` and the local `tools/octobus-parity` command. Outputs intentionally expose only sanitized success or rows/total; parity reports preserve RPC output differences and wrapper limitations.

## 凭据配置

`base_url` 是设备源站，TLS 校验默认开启；`username` 默认 demo，仅供演示，应设置为授权账号。密码、AES key/IV、会话 token/secret/cookie/user_mark 都是 secret，不出现在业务输入。手工包登录需 password/aes_key/aes_iv，业务需预置当前会话字段；WAF 3.2294 仅需 username/password，其他认证材料由原生 preflight 获取。单次令牌操作均禁用 idempotent transport retry。

## 逐 IP 结果判断（审读修订）

当 data 提供 success、successList、success_ip、success_ips、successIPs、successIpList、succeed 或 succeeded 时，每个出现的字段必须是包含本次请求 IP 的列表，否则失败关闭。支持字符串 IP 与含 ip/ipaddr/address 的对象；对象依次优先读取非空 ip、ipaddr，再读取 address，不能用后备字段掩盖不同的明确 IP。空列表、未知结构或多个候选列表相互冲突均保守拒绝。没有这些字段时仍按 result 与失败列表判断；存在失败条目仍拒绝。该限定比参考“首个候选列表”更严格，不宣称复刻 wrapper 的重复条目容错。
