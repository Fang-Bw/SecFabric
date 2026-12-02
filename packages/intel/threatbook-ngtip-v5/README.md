# 微步在线 TIP v5

ThreatBook TIP v5，SFP 包版本 `0.1.6`。产品版本：`v5`。

## 接口与能力

包含 5 个操作（含明确隐藏的接口占位）。操作采用资源与动作命名；离线用例检查认证、请求结构和错误行为。

能力：x-threatbook.ngtip_v5.ip.reputation、x-threatbook.ngtip_v5.dns.compromised、x-threatbook.ngtip_v5.file.reputation、x-threatbook.ngtip_v5.ip.location、x-threatbook.ngtip_v5.vulnerability.query。

数据集：`intel-ip`、`intel-domain`、`intel-hash`、`intel-ip-location`、`vulnerability-catalog`。既有数据集 ID 与能力 ID 保持稳定。

## 使用限制

TIP v5 采用 /tip_api/v5 查询接口。情报与漏洞映射只使用已确认的响应字段，不从请求过滤字段推断资产、严重度等额外信息。

凭证通过设备配置传入，不包含真实账户信息。`tests/live` 为待设备侧确认的人工验收输入，本批次未连接真实设备。离线 mock 只用于协议验证，不能替代固件兼容性验收。

## 来源坐标

下列 sourceRef 定位接口事实；完整工具动作或方法坐标见 operations 中各操作。代码、用例和说明均由本项目维护。

- sourceRef: `octobus@fe5f59bf46f12ee24e945864a37cf91c757b4aa6:services/threatbook__ngtip_v5`
