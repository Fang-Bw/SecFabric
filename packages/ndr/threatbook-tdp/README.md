# 微步在线 TDP 旧版 API

ThreatBook TDP legacy API，SFP 包版本 `0.1.4`。产品版本：`unspecified`。

## 接口与能力

包含 3 个操作（含明确隐藏的接口占位）。操作采用资源与动作命名；离线用例检查认证、请求结构和错误行为。

能力：x-threatbook.domain.block、x-threatbook.tdp_host.host.compromised。

数据集：`intel-compromised-host`。既有数据集 ID 与能力 ID 保持稳定。

## 使用限制

旧版包使用 /api/web 的主机汇总接口与 /api/v1/linkage_block 的域名控制接口，前者使用认证头，后者使用查询签名。3.3.10 使用另一套 /api/v1 数据接口；接口参数与响应字段未经跨代等价确认，不互相替换。

凭证通过设备配置传入，不包含真实账户信息。`tests/live` 为待设备侧确认的人工验收输入，本批次未连接真实设备。离线 mock 只用于协议验证，不能替代固件兼容性验收。

## 来源坐标

下列 sourceRef 定位接口事实；完整工具动作或方法坐标见 operations 中各操作。代码、用例和说明均由本项目维护。

- sourceRef: `octobus@fe5f59bf46f12ee24e945864a37cf91c757b4aa6:services/threatbook__tdp`
- sourceRef: `octobus@fe5f59bf46f12ee24e945864a37cf91c757b4aa6:services/threatbook__tdp-host`
