# 微步在线 OneSandbox v3

ThreatBook OneSandbox v3，SFP 包版本 `1.0.3`。产品版本：`v3`。

## 接口与能力

包含 19 个操作（含明确隐藏的接口占位）。操作采用资源与动作命名；离线用例检查认证、请求结构和错误行为。

能力：无标准能力绑定；通过设备操作访问原始接口。

数据集：无；未取得字段证据的响应不作归一化。既有数据集 ID 与能力 ID 保持稳定。

## 使用限制

通过查询参数传递访问凭证。文件与 URL 检测可查询 JSON 结果；文件上传和二进制下载不作为可调用接口。无标准数据集。

凭证通过设备配置传入，不包含真实账户信息。`tests/live` 为待设备侧确认的人工验收输入，本批次未连接真实设备。离线 mock 只用于协议验证，不能替代固件兼容性验收。

## 来源坐标

下列 sourceRef 定位接口事实；完整工具动作或方法坐标见 operations 中各操作。代码、用例和说明均由本项目维护。

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/onesandbox_v3/onesandbox_ops.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/onesandbox_v3/onesandbox_query.yaml`
