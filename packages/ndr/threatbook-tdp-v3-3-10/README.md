# 微步在线 TDP 3.3.10

ThreatBook TDP 3.3.10，SFP 包版本 `1.0.7`。产品版本：`3.3.10`。

## 接口与能力

包含 102 个操作（含明确隐藏的接口占位）。操作采用资源与动作命名；离线用例检查认证、请求结构和错误行为。

能力：无标准能力绑定；通过设备操作访问原始接口。

数据集：无；未取得字段证据的响应不作归一化。既有数据集 ID 与能力 ID 保持稳定。

**待补充（需求方 2026-10-11 确认暂不做）**：MDR 告警、主机威胁告警、外部攻击等告警数据集，以及日志、风险、资产数据集。插件与 OctoBus 均无记录字段事实，需取得厂商 TDP 3.3.10 API 手册或真机响应样本后再补；在此之前可通过原始操作查询。

共享请求入口 `machine_asset.list` 接受不同资产筛选，`custom_intel.apply` 的具体动作由请求体指定。重复入口已经合并，原有离线用例全部保留。

## 使用限制

旧版包使用 /api/web 的主机汇总接口与 /api/v1/linkage_block 的域名控制接口，前者使用认证头，后者使用查询签名。3.3.10 使用另一套 /api/v1 数据接口；接口参数与响应字段未经跨代等价确认，不互相替换。

凭证通过设备配置传入，不包含真实账户信息。`tests/live` 为待设备侧确认的人工验收输入，本批次未连接真实设备。离线 mock 只用于协议验证，不能替代固件兼容性验收。

## 来源坐标

下列 sourceRef 定位接口事实；完整工具动作或方法坐标见 operations 中各操作。代码、用例和说明均由本项目维护。

- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_asset_upload_api.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_assets_domain_list.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_cloud_facilities.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_dashboard_status.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_file_download.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_interface_list.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_interface_risk_list.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_log_search.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_login_api_list.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_login_weakpwd_list.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_machine_asset_list.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_mdr_alert_list.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_pcap_download.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_platform_config.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_policy_settings.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_privacy_diagram.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_system_status.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_threat_alert_host.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_threat_external_attack.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_threat_intelligent_aggregation.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_threat_monitor_list.yaml`
- sourceRef: `flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8:.flocks/plugins/tools/device/tdp_v3_3_10/tdp_vulnerability_list.yaml`
