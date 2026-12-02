# hillstone-fw-v5-5-r4

原生 Apache-2.0 包。使用 `octobus@fe5f59b:services/hillstone__fw_v5-5-r4` 与 R18 官方来源清单的接口事实，未包含参考代码或文字。

R4 登录使用 ifVsysId/vrId；R6 登录使用 encodeUserName/encodePassword；R10 路径为 /rest/api。Cookie 含 fromrootvsys、role、vsysId、token、username、lang。查询按名称；不声称全局地址组清单。

R4 查询响应事实只证明 result 数组，未证明成员字段；因此保留原始读取和创建/覆盖操作，不绑定成员增删或封禁，也不套用 R6/R10 的响应映射。

验证：`secfabric pkg test packages/firewall/hillstone-fw-v5-5-r4`。参考比对：设置本机登记的只读检出与专用编译器后，执行 `GOTOOLCHAIN=local go run ./tools/octobus-parity packages/firewall/hillstone-fw-v5-5-r4`。比对报告不代表实体设备认证。

1.0.2 按 R18 `SC-S01` 核对登录协议：凭据填写原始密码；自动会话登录和原始 `session.login` 均在发送前做 Base64 编码，`userName` 原样发送。Base64 只是接口编码，连接仍应使用 HTTPS。来源为 R18 来源清单中的山石官方地址簿示例登录章节；没有提升整个包的验证等级。历史 parity 报告未对本补丁重新运行。

In 1.0.2, enter the original password. Both automatic session authentication and `session.login` Base64-encode it on the wire and leave `userName` unchanged (R18 `SC-S01`). Use HTTPS; Base64 is only an encoding. Historical parity reports do not certify this patch.
