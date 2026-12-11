# 360 终端安全管理系统 EPP OpenAPI (`qihoo-epp-openapi`)

本能力包基于 360 终端安全管理系统（EPP 5130–7400+）OpenAPI 协议编写，采用标准 `AppKey / AppSecret / IV` 应用凭证对接，并对齐 XDR 标准三级元数据体系。

## 认证与解密机制

1. **会话令牌换取**：调用 `GET /openapi/statistics/gettoken`，使用 `md5(app_key + nonce + app_secret + stime)` 签名获取 `accessToken`（默认缓存 25 分钟，遇到 token 过期错误自动重登）。
2. **业务请求编码**：所有业务接口均为 `POST` + `application/x-www-form-urlencoded`，在表单体中传递 `token` 及业务参数。
3. **响应自动解密**：通过 SFP `response.decrypt` 在执行器解码层完成 `Base64 解码 → 剥离前 4 字节 → AES-256-CBC(app_secret, iv)`（`keyMode: openssl`，`padding: pkcs7`）→ JSON 解析；整个过程不向输出 CEL 阶段暴露 `secret.*`。

## 配置项说明

| 字段 | 说明 |
|---|---|
| `base_url` | EPP 管控中心地址（例如 `http://epp.example.com:8081`） |
| `tls_verify` | 是否校验 TLS 证书（默认 `true`） |
| `app_name` | 在「应用管理」中创建的应用名称 |
| `app_key` | 应用生成的 AppKey（加密存储） |
| `app_secret` | 应用生成的 AppSecret，用于签名与响应解密（加密存储） |
| `iv` | 应用生成的初始化向量 IV（加密存储） |

## 支持范围

- **XDR 对齐标准数据集（7 项）**：
  - `epp-hosts`（`manage_object` / `manage_object_host, manage_object_pc`）：组合 `/openapi/statistics/grouplist` 与 `/openapi/statistics/pcinfolist`，自动拼接终端所属完整业务组路径并区分服务器与桌面终端。
  - `epp-software`（`asset` / `asset_install_pkg_win, asset_install_pkg_rpm, asset_install_pkg_other`）：基于 `requiredFilters`（要求传入 `agent_ip`、`host_name` 或 `source_id` 任一条件），自动将主机标识反查为 `m2s` 并补齐终端上下文后调用 `/openapi/statistics/software`。
  - `epp-hardware`（`asset` / `asset_hardware_cpu`）：支持按 `agent_ip / host_name / source_id` 下钻 `/openapi/statistics/getdeviceinfo`。
  - `epp-patches`（`vul` / `vul_patch`）：支持按 `agent_ip / host_name / source_id` 下钻 `/openapi/statistics/hostkb` 补丁风险。
  - `epp-violations`（`detect` / `QTAL-312`）：对应 `/openapi/statistics/violations` 终端违规外联告警。
  - `epp-security-checks`（`baseline` / `baseline_check_result`）：支持按单主机锚点下钻 `/openapi/securitycheck/getSecurityCheckInfo`（`detail=1`）并展开基线检查项明细。
  - `epp-groups`（`config` / `object`）：对应 `/openapi/statistics/grouplist` 分组树配置。
- **标准能力**：
  - `device.health`：探测管控中心连通性并返回版本号。
  - `device.status.read`：组合服务器资源统计与版本号，展示 CPU / 内存 / 磁盘使用率。
- **原始只读操作**：保留全套 24 个原始统计与资产查询操作，以及 5 个多步编排操作，均可通过 OAPI 直接调用。

## 已知限制

1. 响应 AES-256-CBC 解密默认采用 OpenSSL 长度对齐规则（`keyMode: openssl`，超长截断、不足右侧补 `\x00`）和 PKCS#7 去填充；如现场环境采用不同密钥派生方式，请对照厂商 Demo 调整 `connector.yaml` 中的 `response.decrypt` 配置。
2. 软件、硬件、补丁与安全基线检查接口在厂商协议中需按终端 `m2` / `m2s` 下钻，因此声明了 `requiredFilters` 护栏：未携带 `agent_ip`、`host_name` 或 `source_id` 过滤条件时将返回 `SF_FILTER_REQUIRED`，避免无依据的全量轮询。
3. 本手册未提供写处置接口，因此不包含写能力绑定。
