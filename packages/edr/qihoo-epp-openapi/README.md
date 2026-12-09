# 360 终端安全管理系统 EPP OpenAPI (`qihoo-epp-openapi`)

本能力包基于 360 终端安全管理系统（EPP 5130–7400+）OpenAPI 协议编写，采用标准 `AppKey / AppSecret / IV` 应用凭证对接。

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

- **标准数据集**：
  - `epp-hosts`（`asset/host`）：对应 `/openapi/statistics/pcinfolist`，支持自动翻页（0-indexed `page_index`）。
  - `epp-groups`（`config/object`）：对应 `/openapi/statistics/grouplist`。
- **标准能力**：
  - `device.health`：探测管控中心连通性并返回版本号。
  - `device.status.read`：组合服务器资源统计与版本号，展示 CPU / 内存 / 磁盘使用率。
- **原始只读操作（20 项）**：覆盖软件列表、补丁漏洞、硬件信息、资产登记、安全检查、性能监控及全套分组/OS/版本/趋势/违规外联统计接口。

## 已知限制

1. 响应 AES-256-CBC 解密默认采用 OpenSSL 长度对齐规则（`keyMode: openssl`，超长截断、不足右侧补 `\x00`）和 PKCS#7 去填充；如现场环境采用不同密钥派生方式，请对照厂商 Demo 调整 `connector.yaml` 中的 `response.decrypt` 配置。
2. `/openapi/statistics/software`、`/openapi/statistics/hostkb`、`/openapi/statistics/getdeviceinfo`、`/openapi/statistics/getasset` 在文档中以 `m2s` 为入参且未明确空参返回全量，当前保留为原始只读操作，避免无依据的联邦全量拉取。
3. 本手册未提供写处置接口，因此不包含写能力绑定。
