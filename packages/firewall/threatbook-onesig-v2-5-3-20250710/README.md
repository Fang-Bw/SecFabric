# 微步在线 OneSIG 2.5.3 D20250710

ThreatBook OneSIG 2.5.3 D20250710，SFP 包版本 `1.0.11`。产品版本：`2.5.3 D20250710`。

## 接口与能力

包含 301 个操作（含明确隐藏的接口占位）。操作采用资源与动作命名；离线用例检查认证、请求结构和错误行为。

能力：blocklist.read、network.block_ip、network.unblock_ip、x-threatbook.asset_groups.read、x-threatbook.assets.read、x-threatbook.global_blacklist.read、x-threatbook.global_whitelist.read、x-threatbook.http_blacklist.read。

数据集：`config-inbound-blocklist`。既有数据集 ID 与能力 ID 保持稳定。

## 使用限制

两个固件构建各自保留会话管理与签名接口。签名封禁接口已做协议比对，但目标固件支持情况仍须由设备维护者核验。敏感写入、二进制传输和缺少响应字段依据的接口保持隐藏或原始响应。

凭证通过设备配置传入，不包含真实账户信息。`tests/live` 为待设备侧确认的人工验收输入，本批次未连接真实设备。离线 mock 只用于协议验证，不能替代固件兼容性验收。

## 来源坐标

下列 sourceRef 定位接口事实；完整工具动作或方法坐标见 operations 中各操作。代码、用例和说明均由本项目维护。

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/onesig_v2_5_3_D20250710/onesig_v2_5_3_D20250710_assets.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/onesig_v2_5_3_D20250710/onesig_v2_5_3_D20250710_device.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/onesig_v2_5_3_D20250710/onesig_v2_5_3_D20250710_helper.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/onesig_v2_5_3_D20250710/onesig_v2_5_3_D20250710_login.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/onesig_v2_5_3_D20250710/onesig_v2_5_3_D20250710_monitoring.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/flockshub/plugins/tools/device/onesig_v2_5_3_D20250710/onesig_v2_5_3_D20250710_strategy.yaml`
- sourceRef: `octobus@fe5f59bf46f12ee24e945864a37cf91c757b4aa6:services/threatbook__onesig`
- sourceRef: `octobus@fe5f59bf46f12ee24e945864a37cf91c757b4aa6:services/threatbook__onesig-policy-api`

## M2 mock coverage

The inventory case reads all synthetic entries without filtering to the incident IP. The registered mock keeps that IP absent until a governed write creates it. Unblock coverage therefore uses a real block prerequisite, verifies removal, and checks the compensating write; a fresh-instance audit may report that no removal was exercised.
