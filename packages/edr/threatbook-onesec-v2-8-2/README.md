# 微步在线 OneSEC 2.8.2

ThreatBook OneSEC 2.8.2，SFP 包版本 `1.0.7`。产品版本：`2.8.2`。

## 接口与能力

包含 49 个操作（含明确隐藏的接口占位）。操作采用资源与动作命名；离线用例检查认证、请求结构和错误行为。

能力：无标准能力绑定；通过设备操作访问原始接口。

数据集：无；未取得字段证据的响应不作归一化。既有数据集 ID 与能力 ID 保持稳定。

**待补充（需求方 2026-10-11 确认暂不做）**：EDR 告警、威胁等数据集。插件与 OctoBus 均无记录字段事实，需取得厂商 OneSEC 2.8.2 API 手册或真机响应样本后再补；在此之前可通过原始操作查询。

## 使用限制

请求使用 HMAC-SHA1 查询签名。查询结果目前保留原始响应；尚无足够响应字段与时间语义依据，不声明标准数据集。

凭证通过设备配置传入，不包含真实账户信息。`tests/live` 为待设备侧确认的人工验收输入，本批次未连接真实设备。离线 mock 只用于协议验证，不能替代固件兼容性验收。

## 来源坐标

下列 sourceRef 定位接口事实；完整工具动作或方法坐标见 operations 中各操作。代码、用例和说明均由本项目维护。

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/onesec_v2_8_2/onesec_dns.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/onesec_v2_8_2/onesec_edr.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/onesec_v2_8_2/onesec_ops.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/onesec_v2_8_2/onesec_software.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/onesec_v2_8_2/onesec_threat.yaml`
