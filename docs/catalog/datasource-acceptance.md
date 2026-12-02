# 数据源端到端验收

`make datasource-acceptance` 使用全新 serve、随机环回端口、seed 42 注册 mock 和假凭据，经过目录安装 → 建设备 → probe → REST 数据检索 / 能力查询。仅保存计数与错误码；不保存原始数据或凭据。

单数据集按种类、子类型和设备检索；必填查询目标来自已有输入用例，并核对实际结果行、设备范围、种类/子类型与汇总计数。联邦采用最近 24 小时至当前后 1 小时的有界窗口，按种类选择全部设备，按设备汇总，保留每个数据集并拒绝缺失、重复或意外来源。历史夹具在该窗口中可以零命中，逐数据集检查使用各自时间窗并要求非空。截断如实记录，不等于完整取尽。
共 131 个有数据集或只读能力的包，12 个种类联邦检索，0 个未解释失败。豁免登记 SHA-256：`12de504ec3acad8342cb2c1e338e5bdea9b6276c60d4e905ffa335686d5d42b0`。

## 安全厂商

### 奇安信（QiAnXin） / 下一代防火墙 SecGate3600 v3.6.6.0

`qianxin-secgate3600-v3-6-6-0@1.0.12`，mock `firewall/qianxin-secgate3600-v3-6-6-0`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qianxin-secgate3600-v3-6-6-0` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `session.login` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-blacklist` | ok | ok | 2 / 2 | 0 | false |   |
| dataset | `config-policy` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `network.policy.read` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 奇安信（QiAnXin） / 防火墙 Web 接口 SecGate3600

`qianxin-secgate3600-web@1.0.3`，mock `firewall/qianxin-secgate3600-web`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qianxin-secgate3600-web` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `session.login` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 奇安信（QiAnXin） / 云锁 CloudLock v8.0.8

`qianxin-cloudlock-v8-0-8@0.1.2`，mock `hids/qianxin-cloudlock-v8-0-8`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qianxin-cloudlock-v8-0-8` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `machines.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 1 / 1 | 0 | false |   |

### 奇安信（QiAnXin） / Hunter 公有云 Hunter Public

`qianxin-hunter-public@0.1.4`，mock `intel/qianxin-hunter-public`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qianxin-hunter-public` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `get.user.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-ip` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 奇安信（QiAnXin） / Hunter v23.1

`qianxin-hunter-v23-1@0.1.2`，mock `intel/qianxin-hunter-v23-1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qianxin-hunter-v23-1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `search` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-ip` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 奇安信（QiAnXin） / 天眼 SkyEye v3.0.14.0

`qianxin-skyeye-v3-0-14-0@0.1.3`，mock `ndr/qianxin-skyeye-v3-0-14-0`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qianxin-skyeye-v3-0-14-0` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `alarm.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `alert-detections` | ok | ok | 205 / 205 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 奇安信（QiAnXin） / 天眼 SkyEye v4.0.14.0 SP2

`qianxin-skyeye-v4-0-14-0-sp2@1.0.7`，mock `ndr/qianxin-skyeye-v4-0-14-0-sp2`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qianxin-skyeye-v4-0-14-0-sp2` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `alert.filters` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `alert-detections` | ok | ok | 21 / 21 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 奇安信（QiAnXin） / 天眼 Tianyan

`qianxin-tianyan-platform@0.1.2`，mock `ndr/qianxin-tianyan-platform`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qianxin-tianyan-platform` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `asset.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-inventory` | ok | ok | 205 / 205 | 0 | false |   |
| dataset | `vulnerability-findings` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 奇安信（QiAnXin） / 安全运营中心 NGSOC v4.15.1

`qianxin-ngsoc-v4-15-1@1.0.9`，mock `siem/qianxin-ngsoc-v4-15-1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qianxin-ngsoc-v4-15-1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `asset_group.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 奇安信（QiAnXin） / 漏洞扫描 SecVSS3600

`qianxin-vs-secvss3600@0.1.2`，mock `vuln/qianxin-vs-secvss3600`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qianxin-vs-secvss3600` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `getdevicestatus` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.status.read` | ok | ok | 1 / 1 | 0 | false |   |

### 深信服（Sangfor） / 终端检测与响应 EDR

`sangfor-edr@1.0.5`，mock `edr/sangfor-edr`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `sangfor-edr` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `asset_classification.get` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `advanced-incidents` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `advanced-warnings` | ok | ok | 51 / 51 | 0 | false |   |

### 深信服（Sangfor） / 下一代防火墙 AF v8.0.35R1

`sangfor-af-v8-0-35r1@1.0.5`，mock `firewall/sangfor-af-v8-0-35r1-inventory`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `sangfor-af-v8-0-35r1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `deny_list.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-blacklist` | ok | ok | 51 / 51 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 51 / 51 | 0 | false |   |
| readonly | `allowlist.read` | ok | ok | 1 / 1 | 0 | false |   |

### 深信服（Sangfor） / 下一代防火墙 AF v8.0.48

`sangfor-af-v8-0-48@1.0.11`，mock `firewall/sangfor-af-v8-0-48-inventory`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `sangfor-af-v8-0-48` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.get` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-address-group` | ok | ok | 61 / 61 | 0 | false |   |
| dataset | `config-blacklist` | ok | ok | 51 / 51 | 0 | false |   |
| dataset | `config-policy` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `event-network-session` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `allowlist.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `network.address_group.read` | ok | ok | 61 / 61 | 0 | false |   |
| readonly | `network.policy.read` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `x-sangfor.block_time.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.policy_details.read` | ok | ok | 1 / 1 | 0 | false |   |

### 深信服（Sangfor） / 下一代防火墙 AF v8.0.85

`sangfor-af-v8-0-85@1.0.11`，mock `firewall/sangfor-af-v8-0-85-inventory`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `sangfor-af-v8-0-85` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.get` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-address-group` | ok | ok | 61 / 61 | 0 | false |   |
| dataset | `config-blacklist` | ok | ok | 51 / 51 | 0 | false |   |
| dataset | `config-policy` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `event-network-session` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `allowlist.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `network.address_group.read` | ok | ok | 61 / 61 | 0 | false |   |
| readonly | `network.policy.read` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `x-sangfor.block_time.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.policy_details.read` | ok | ok | 1 / 1 | 0 | false |   |

### 深信服（Sangfor） / 下一代防火墙 AF v8.0.95

`sangfor-af-v8-0-95@1.0.6`，mock `firewall/sangfor-af-v8-0-95-inventory`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `sangfor-af-v8-0-95` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `session.keepalive` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-blacklist` | ok | ok | 51 / 51 | 0 | false |   |
| dataset | `config-address-group` | ok | ok | 61 / 61 | 0 | false |   |
| dataset | `config-policy` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `event-network-session` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 51 / 51 | 0 | false |   |
| readonly | `allowlist.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `network.address_group.read` | ok | ok | 61 / 61 | 0 | false |   |
| readonly | `network.policy.read` | ok | ok | 60 / 60 | 0 | false |   |

### 深信服（Sangfor） / 零信任访问 aTrust v3

`sangfor-atrust-v3@1.0.9`，mock `identity/sangfor-atrust`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `sangfor-atrust-v3` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `auth_server.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-account` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `asset-online-account` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `config-group` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-resource` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-resource-group` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-role` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-user-directory` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `x-sangfor.device_details.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.directory_details.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.group_details.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.resource_details.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.role_details.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.user_details.read` | ok | ok | 1 / 1 | 0 | false |   |

### 深信服（Sangfor） / 安全感知 SIP

`sangfor-sip@1.0.2`，mock `ndr/sangfor-sip`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `sangfor-sip` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `security_event.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `sip-get-plaintext-transmissions` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `sip-get-risk-business` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `sip-get-risk-terminals` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `sip-get-servers` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `sip-get-terminals` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `sip-get-vulnerabilities` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `sip-get-weak-passwords` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.sip.get_ipgroups.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.sip.get_security_events.read` | ok | ok | 1 / 1 | 0 | false |   |

### 深信服（Sangfor） / 扩展检测与响应 XDR

`sangfor-xdr-apps-api@1.0.2`，mock `ndr/sangfor-xdr-apps-api`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `sangfor-xdr-apps-api` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `product_info.get` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-list-assets` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-list-assets-v1` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-list-assets-saas` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-get-active-assets` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `incident-list-incidents` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `incident-list-alerts` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vulnerability-list-vulnerabilities` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.threatexpert.get_product_info.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.response.get_task_status.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.response.get_task_result.read` | ok | ok | 1 / 1 | 0 | false |   |

### 深信服（Sangfor） / 扩展检测与响应 XDR v2.0.45

`sangfor-xdr-v2-0-45@0.1.5`，mock `ndr/sangfor-xdr-v2-0-45`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `sangfor-xdr-v2-0-45` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `asset.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `x-sangfor.v2.search_incidents.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.v2.search_alerts.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.v2.search_assets.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.v2.search_risk_hosts.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.v2.search_vulnerabilities.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.v2.get_alert_context.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-sangfor.v2.get_incident_context.read` | ok | ok | 1 / 1 | 0 | false |   |

### 深信服（Sangfor） / 扩展检测与响应 XDR v2.2

`sangfor-xdr-v2-2@1.0.5`，mock `ndr/sangfor-xdr-v2-2`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `sangfor-xdr-v2-2` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `allow_list.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `alerts` | ok | ok | 21 / 21 | 0 | false |   |

### 安恒信息（DBAPPSecurity） / 高级威胁检测 APT

`das-apt@0.1.2`，mock `apt-sandbox/das-apt`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `das-apt` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `assets.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 1 / 1 | 0 | false |   |

### 安恒信息（DBAPPSecurity） / 安全分析与管理 AiLPHA

`ailpha-platform@0.1.2`，mock `siem/ailpha-platform`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `ailpha-platform` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `alarms.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-linkage-strategies` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 安恒信息（DBAPPSecurity） / 明御 WAF Mingyu WAF

`dbappsecurity-mingyu-waf@1.0.3`，mock `waf/dbappsecurity-mingyu-waf-inventory`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `dbappsecurity-mingyu-waf` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `site.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-site` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `waf.site.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `allowlist.read` | not_applicable | ok | 0 / 0 | 0 | false | empty_data  |

- `allowlist.read` 预期不适用：默认写入夹具必须保持空白名单，否则包的写前保护拒绝封禁和解封。独立白名单夹具真实读取两条记录，并验证有白名单时写入被拒绝；本项仅是默认夹具的非空断言不适用。

### 绿盟科技（NSFOCUS） / NIPS v5.6-r11

`nsfocus-nips-v5-6-r11@0.1.4`，mock `ids-ips/nsfocus-nips-v5-6-r11`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `nsfocus-nips-v5-6-r11` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `blacklist.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |

### 绿盟科技（NSFOCUS） / 远程安全评估 RSAS v6.0r04f04sp09

`nsfocus-rsas-v6-0r04f04sp09@0.1.2`，mock `vuln/nsfocus-rsas-v6-0r04f04sp09`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `nsfocus-rsas-v6-0r04f04sp09` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `listactivetasks` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.status.read` | ok | ok | 1 / 1 | 0 | false |   |

### 绿盟科技（NSFOCUS） / WAF v6.0.7

`nsfocus-waf-v6-0-7@1.0.4`，mock `waf/nsfocus-waf-v6-0-7-inventory`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `nsfocus-waf-v6-0-7` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `policy.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-policy` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |

### 启明星辰（Venus） / 威胁分析 TAR

`venus-tar@0.1.3`，mock `apt-sandbox/venus-tar`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `venus-tar` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `getcurrentuser` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `assets` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-venus.alarms.total.read` | ok | ok | 1 / 1 | 0 | false |   |

### 启明星辰（Venus） / 入侵防御 IPS v6079

`venus-ips-v6079@0.1.4`，mock `ids-ips/venus-ips-v6079`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `venus-ips-v6079` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `getsoftwarestatus` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.status.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |

### 启明星辰（Venus） / Web 应用防火墙 WAF

`qiming-tianqing-waf@0.1.3`，mock `waf/qiming-tianqing-waf`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qiming-tianqing-waf` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `session.login` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 启明星辰（Venus） / 应用防火墙 MAF

`venus-maf@1.0.3`，mock `waf/venus-maf-inventory`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `venus-maf` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `sites.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `x-venus.sites.read` | ok | ok | 2 / 2 | 0 | false |   |

### 网御星云（Leadsec） / Web 应用防火墙 WAF

`leadsec-waf@0.1.4`，mock `waf/leadsec-waf`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `leadsec-waf` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `session.login` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-blacklist` | ok | ok | 2 / 2 | 0 | false |   |
| dataset | `config-whitelist` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 天融信（TopSec） / 终端检测与响应 EDR

`topsec-edr@0.1.2`，mock `edr/topsec-edr`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `topsec-edr` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 1 / 1 | 0 | false |   |

### 长亭科技（Chaitin） / 谛听 D-Sensor DS-S H 40-25.07.001

`chaitin-dsensor-vds-s-h-40-25-07-001@0.1.2`，mock `honeypot/chaitin-dsensor-vds-s-h-40-25-07-001`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `chaitin-dsensor-vds-s-h-40-25-07-001` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `query_dsensor_cpumem_stat` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 长亭科技（Chaitin） / 云图 CloudAtlas OpenAPI v1

`chaitin-cloudatlas@0.1.2`，mock `intel/chaitin-cloudatlas`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `chaitin-cloudatlas` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `list.enterprise.subjects` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-ip` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `intel-domain` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 长亭科技（Chaitin） / 威胁分析 Answer v25-05-001

`chaitin-answer-platform-v25-05-001@0.1.2`，mock `ndr/chaitin-answer-platform-v25-05-001`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `chaitin-answer-platform-v25-05-001` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `search_assets` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-inventory` | ok | ok | 205 / 205 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |

### 长亭科技（Chaitin） / 全悉 T-Answer NDR

`chaitin-t-answer-ndr@0.1.3`，mock `ndr/chaitin-t-answer-ndr`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `chaitin-t-answer-ndr` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `list_assets` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-inventory` | ok | ok | 205 / 205 | 0 | false |   |
| dataset | `alert-detections` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 长亭科技（Chaitin） / 万象 Cosmos

`chaitin-cosmos@0.1.2`，mock `siem/chaitin-cosmos`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `chaitin-cosmos` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `logs.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 长亭科技（Chaitin） / CloudWalker

`chaitin-cloudwalker@0.1.2`，mock `vuln/chaitin-cloudwalker`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `chaitin-cloudwalker` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `listclusters` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `vulnerability-cluster` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vulnerability-microservice` | ok | ok | 1 / 1 | 0 | false |   |

### 长亭科技（Chaitin） / 雷池 SafeLine v1.0

`chaitin-safeline-v1-0-0@1.0.11`，mock `waf/chaitin-safeline-v1-0-0`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `chaitin-safeline-v1-0-0` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.profile` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `alert-attack-aggregate` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `config-address-group` | ok | ok | 61 / 61 | 0 | false |   |
| dataset | `config-detector` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `metric-attack` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `blocklist.read` | not_applicable | ok | 0 / 0 | 0 | false | empty_data  |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `network.address_group.read` | ok | ok | 61 / 61 | 0 | false |   |
| readonly | `x-chaitin.waf.attack_log.read` | ok | ok | 1 / 1 | 0 | false |   |

- `blocklist.read` 预期不适用：演示托管组 17 初始为空；逐项全新实例没有封禁或加入组的前置状态。独立生命周期测试先实际添加，再读取、移除并真实回滚恢复，不预置故事目标或将幂等跳过视作写入。

### 微步在线（ThreatBook） / 云沙箱 Cloud Sandbox v3

`threatbook-claudsandbox-v3@0.1.3`，mock `apt-sandbox/threatbook-claudsandbox-v3`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `threatbook-claudsandbox-v3` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `file.report` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-file-report` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.claudsandbox_v3.file.report` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.claudsandbox_v3.file.engines` | ok | ok | 1 / 1 | 0 | false |   |

### 微步在线（ThreatBook） / 安全网关 OneSIG v2.5.3 (2025-07-10)

`threatbook-onesig-v2-5-3-20250710@1.0.11`，mock `firewall/threatbook-onesig`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `threatbook-onesig-v2-5-3-20250710` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `basic_version.read` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-inbound-blocklist` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `x-threatbook.asset_groups.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.assets.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.global_blacklist.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.global_whitelist.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.http_blacklist.read` | ok | ok | 1 / 1 | 0 | false |   |

### 微步在线（ThreatBook） / 安全网关 OneSIG v2.5.3 (2026-03-21)

`threatbook-onesig-v2-5-3-20260321@1.0.11`，mock `firewall/threatbook-onesig`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `threatbook-onesig-v2-5-3-20260321` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `basic_version.read` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-inbound-blocklist` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `x-threatbook.asset_groups.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.assets.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.global_blacklist.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.global_whitelist.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.http_blacklist.read` | ok | ok | 1 / 1 | 0 | false |   |

### 微步在线（ThreatBook） / 蜜罐 HFish

`threatbook-hfish@0.1.2`，mock `honeypot/threatbook-hfish`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `threatbook-hfish` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `attacks.ips` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-attack-ip` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `event-honeypot` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.hfish.attacks.ips` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.hfish.attacks.details` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.hfish.system.info` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 微步在线（ThreatBook） / 云端情报 CloudAPI v3

`threatbook-cloudapi-v3@0.1.3`，mock `intel/threatbook-cloudapi-v3`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `threatbook-cloudapi-v3` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `ip.reputation` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-ip` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `intel-domain` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.cloudapi_v3.ip.reputation` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.cloudapi_v3.domain.query` | ok | ok | 1 / 1 | 0 | false |   |

### 微步在线（ThreatBook） / 威胁情报平台 NGTIP v5

`threatbook-ngtip-v5@0.1.6`，mock `intel/threatbook-ngtip-v5`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `threatbook-ngtip-v5` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `ip_reputation.read` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-ip` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `intel-domain` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `intel-hash` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `intel-ip-location` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vulnerability-catalog` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.ngtip_v5.ip.reputation` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.ngtip_v5.dns.compromised` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.ngtip_v5.file.reputation` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.ngtip_v5.ip.location` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.ngtip_v5.vulnerability.query` | ok | ok | 1 / 1 | 0 | false |   |

### 微步在线（ThreatBook） / 威胁情报平台 TIP v4

`threatbook-tip-v4@0.1.2`，mock `intel/threatbook-tip-v4`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `threatbook-tip-v4` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `ip.reputation` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-ip` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.tip_v4.ip.reputation` | ok | ok | 1 / 1 | 0 | false |   |

### 微步在线（ThreatBook） / 威胁检测 TDP

`threatbook-tdp@0.1.4`，mock `ndr/threatbook-tdp`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `threatbook-tdp` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `compromised_host.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-compromised-host` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-threatbook.tdp_host.host.compromised` | ok | ok | 1 / 1 | 0 | false |   |

### 360（Qihoo360） / 终端安全管理 EPP v10.0.0.08331

`qihoo-epp-v10-0-0-08331@0.1.3`，mock `edr/qihoo-epp-v10-0-0-08331`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qihoo-epp-v10-0-0-08331` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `dashboard.get` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `alert-endpoint` | ok | ok | 1 / 1 | 0 | false |   |

### 新华三（H3C） / 防火墙 SecPath

`h3c-secpath@0.1.3`，mock `firewall/h3c-secpath`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `h3c-secpath` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `device.base` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-zones` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-zonepairs` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-policy` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-objects` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-services` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-interfaces` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-acl` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-nat` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 山石网科（Hillstone） / 防火墙 FW v5.5-R10

`hillstone-fw-v5-5-r10@1.0.4`，mock `firewall/hillstone-fw-v5-5-r10`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `hillstone-fw-v5-5-r10` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `address.query` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-address-group` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `network.address_group.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |

### 山石网科（Hillstone） / 防火墙 FW v5.5-R6

`hillstone-fw-v5-5-r6@1.0.4`，mock `firewall/hillstone-fw-v5-5-r6`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `hillstone-fw-v5-5-r6` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `address.query` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-address-group` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `network.address_group.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |

### 山石网科（Hillstone） / Web 应用防火墙 Web Application Firewall v5.5-R12

`hillstone-waf-v5-5-r12@1.0.6`，mock `waf/hillstone-waf-v5-5-r12`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `hillstone-waf-v5-5-r12` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `session.status` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-site` | ok | ok | 2 / 2 | 0 | false |   |
| dataset | `config-policy` | ok | ok | 2 / 2 | 0 | false |   |
| dataset | `config-access-policy` | ok | ok | 2 / 2 | 0 | false |   |
| dataset | `config-vsys` | ok | ok | 2 / 2 | 0 | false |   |
| dataset | `alert-web-security` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `waf.site.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 1 / 1 | 0 | false |   |

### 青藤（Qingteng） / 万相 Wanxiang v3.4.x

`qingteng-hids-v3-4@1.0.5`，mock `hids/qingteng-hids-v3-4`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qingteng-hids-v3-4` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `hosts.query` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-process` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-port` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-account` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-accountgroup` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-pkg` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-app` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-service` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-task` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-webapp` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-website` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-webframe` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-dbinfo` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-jar` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-kernel` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-env` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `alert-brutecrack` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `alert-abnormallogin` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `alert-webshell` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `alert-bounceshell` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `alert-localrights` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `alert-backdoor` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `alert-honeypot` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vulnerability-patch` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vulnerability-poc` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `risk-app` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `risk-system` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `risk-access` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `risk-account` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `risk-weakpwd` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `risk-weakfile` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `event-shelllog` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `baseline-jobs` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `baseline-results` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `host.isolation.read` | ok | ok | 1 / 1 | 0 | false |   |

### 青藤（Qingteng） / 深睿 Shenrui v5.1.5 / 5.1.9

`qingteng-hids-v5@1.0.5`，mock `hids/qingteng-hids-v5`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `qingteng-hids-v5` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `hosts.count` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-agent` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `alert-detection` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-baseline` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-baseline-task` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `baseline-results` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `event-results` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `event-history` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-asset-definitions` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-process` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-port` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-account` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-software` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vulnerability-poc` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `event-definitions` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `event-host` | ok | ok | 1 / 1 | 0 | false |   |

### 迪普科技（DPtech） / 防火墙 FW v4.6.10

`dptech-fw-v4-6-10@1.0.5`，mock `firewall/dptech-fw-v4-6-10`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `dptech-fw-v4-6-10` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `filter.status` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-address-group` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-policy` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-packet-filter` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `network.address_group.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `network.policy.read` | ok | ok | 1 / 1 | 0 | false |   |

### 迪普科技（DPtech） / UMC ADS v5.3.29

`dptech-umc-ads-v5-3-29@0.1.3`，mock `ids-ips/dptech-umc-ads-v5-3-29`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `dptech-umc-ads-v5-3-29` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `blacklist.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |

### 火绒（Huorong） / 终端防护 EDR v1.0

`huorong-edr-v1-0@1.0.9`，mock `edr/huorong-edr-v1-0`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `huorong-edr-v1-0` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `group.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-high-risk-host` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `config-group` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `metric-virus-events` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `x-huorong.client_details.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-huorong.online_macs.read` | ok | ok | 1 / 1 | 0 | false |   |

### 斗象科技（Tophant） / XSIEM

`tophant-xsiem@0.1.2`，mock `siem/tophant-xsiem`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `tophant-xsiem` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `alerts.query` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-devices` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-collectors` | ok | ok | 1 / 1 | 0 | false |   |

### 锐捷（Ruijie） / 行为防火墙 Firewall v2.3.2-t0

`ruijie-behavior-firewall-v2-3-2-t0@1.0.4`，mock `firewall/ruijie-behavior-firewall-v2-3-2-t0`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `ruijie-behavior-firewall-v2-3-2-t0` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `list.safe_policies` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 瑞数（Riversec） / 动态应用防护 Botgate v26.03

`riversec-waf-v26-03@1.0.2`，mock `waf/riversec-waf-v26-03`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `riversec-waf-v26-03` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `sites.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `x-riversec.sites.read` | ok | ok | 1 / 1 | 0 | false |   |

### 指掌易（Zhizhangyi） / 移动安全管理 MBS

`zhizhangyi-mbs@0.1.2`，mock `identity/zhizhangyi-mbs`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `zhizhangyi-mbs` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `getusers` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-account` | ok | ok | 1 / 1 | 0 | false |   |

### Fortinet / 防火墙 Firewall

`fortinet-fw@0.1.4`，mock `firewall/fortinet-fw`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `fortinet-fw` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `group.get` | not_applicable |  | 0 / 0 | 0 | false | not_found SF_UPSTREAM_NOT_FOUND |
| dataset | `config-address-group` | not_applicable | unsupported | 0 / 0 | 0 | false | not_found SF_UPSTREAM_NOT_FOUND |
| readonly | `network.address_group.read` | not_applicable | error | 0 / 0 | 0 | false | not_found SF_UPSTREAM_NOT_FOUND |

- `group.get` 预期不适用：默认按名称查询的 secfabric-managed 组初始不存在，现有首次创建契约要求创建成功，不能预置同名组制造冲突。独立测试先观察未命中，再真实创建两个组，逐个读取并标准化，并验证默认探针和能力读取成功；本项 404 是缺少前置创建。

- `config-address-group` 预期不适用：默认按名称查询的 secfabric-managed 组初始不存在，现有首次创建契约要求创建成功，不能预置同名组制造冲突。独立测试先观察未命中，再真实创建两个组，逐个读取并标准化，并验证默认探针和能力读取成功；本项 404 是缺少前置创建。

- `network.address_group.read` 预期不适用：默认按名称查询的 secfabric-managed 组初始不存在，现有首次创建契约要求创建成功，不能预置同名组制造冲突。独立测试先观察未命中，再真实创建两个组，逐个读取并标准化，并验证默认探针和能力读取成功；本项 404 是缺少前置创建。

### Fortinet / Web 应用防火墙 WAF

`fortinet-waf@0.1.3`，mock `waf/fortinet-waf`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `fortinet-waf` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `device.online` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |

### Cloudflare / Web 应用防火墙 WAF

`cloudflare-waf@0.1.3`，mock `waf/cloudflare-waf`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `cloudflare-waf` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `security.get` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `allowlist.read` | ok | ok | 2 / 2 | 0 | false |   |

### F5 / BIG-IP 本地与全局负载均衡

`f5-bigip-ltm-gtm@1.0.0`，mock `loadbalancer/f5-bigip-ltm-gtm`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `f5-bigip-ltm-gtm` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `ltm.virtual.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-load-balancer` | ok | ok | 3 / 3 | 0 | false |   |
| dataset | `config-nat` | ok | ok | 4 / 4 | 0 | false |   |
| dataset | `config-gslb` | ok | ok | 4 / 4 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `lb.virtual_server.read` | ok | ok | 3 / 3 | 0 | false |   |
| readonly | `network.nat.read` | ok | ok | 4 / 4 | 0 | false |   |
| readonly | `lb.gslb.read` | ok | ok | 4 / 4 | 0 | false |   |

### F5 / Advanced WAF

`f5-awaf@1.0.3`，mock `waf/f5-awaf`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `f5-awaf` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `policy.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-policy` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `waf.rule.read` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `allowlist.read` | ok | ok | 2 / 2 | 0 | false |   |

### Imperva / WAF 网关 WAF Gateway v13.6.90

`imperva-waf-gateway-v13-6-90@0.1.4`，mock `waf/imperva-waf-gateway-v13-6-90`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `imperva-waf-gateway-v13-6-90` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `version.read` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-ip-group` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `network.address_group.read` | ok | ok | 1 / 1 | 0 | false |   |

### 安易科技（AneSec） / 云原生安全 DISS

`anyi-cloud-native-security@0.1.3`，mock `cloud/anyi-cloud-native-security`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `anyi-cloud-native-security` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `listwarnings` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 1 / 1 | 0 | false |   |

## 云厂商

### 阿里云（Alibaba Cloud） / 云防火墙 Cloud Firewall

`aliyun-cloud-firewall@1.0.2`，mock `firewall/aliyun-cloud-firewall`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `aliyun-cloud-firewall` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `native.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `x-aliyun.cloudfw.assets.read` | ok | ok | 1 / 1 | 0 | false |   |

### 阿里云（Alibaba Cloud） / 轻量应用服务器防火墙 Simple Application Server Firewall

`aliyun-simple-application-server-firewall@1.0.2`，mock `firewall/aliyun-simple-application-server-firewall`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `aliyun-simple-application-server-firewall` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `native.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `x-aliyun.swas.rules.read` | ok | ok | 1 / 1 | 0 | false |   |

### 阿里云（Alibaba Cloud） / SAS 漏洞管理 SAS vulnerability management API v2018-12-03

`aliyun-sas-vulnerability-management@1.0.3`，mock `vuln/aliyun-sas-vulnerability-management`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `aliyun-sas-vulnerability-management` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `describevulfixstatistics` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `vulnerability` | ok | ok | 5 / 5 | 0 | false |   |
| dataset | `vulnerability-sys` | ok | ok | 5 / 5 | 0 | false |   |
| dataset | `vulnerability-cms` | ok | ok | 5 / 5 | 0 | false |   |
| dataset | `vulnerability-app` | ok | ok | 5 / 5 | 0 | false |   |
| dataset | `vulnerability-emg` | ok | ok | 5 / 5 | 0 | false |   |
| dataset | `vulnerability-sca` | ok | ok | 5 / 5 | 0 | false |   |

### 阿里云（Alibaba Cloud） / Web 应用防火墙 3.0 Web Application Firewall 3.0

`aliyun-waf3@1.0.2`，mock `waf/aliyun-waf3`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `aliyun-waf3` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `native.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `x-aliyun.waf.resources.read` | ok | ok | 1 / 1 | 0 | false |   |

### 腾讯云（Tencent Cloud） / 云安全中心 Cloud Security Center API v2022-11-21

`tencent-csip@0.1.3`，mock `cloud/tencent-csip`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `tencent-csip` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `describecsipriskstatistics` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `cvm-assets` | ok | ok | 205 / 205 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-tencent.risk.statistics.read` | ok | ok | 1 / 1 | 0 | false |   |

### 腾讯云（Tencent Cloud） / ssl v2019-12-05

`tencent-ssl-v2019-12-05@0.1.2`，mock `cloud/tencent-ssl-v2019-12-05`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `tencent-ssl-v2019-12-05` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `certificate.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-certificates` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 腾讯云（Tencent Cloud） / 云防火墙 Cloud Firewall

`tencent-cfw@0.1.2`，mock `firewall/tencent-cfw`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `tencent-cfw` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `rules.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `x-tencent.cfw.rules.read` | ok | ok | 1 / 1 | 0 | false |   |

### 腾讯云（Tencent Cloud） / 轻量应用服务器防火墙 Lighthouse Firewall

`tencent-lighthouse-firewall@0.1.2`，mock `firewall/tencent-lighthouse-firewall`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `tencent-lighthouse-firewall` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `rules.list` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `x-tencent.lighthouse.rules.read` | ok | ok | 1 / 1 | 0 | false |   |

### 腾讯云（Tencent Cloud） / 堡垒机 BH API v2023-04-18

`tencent-bh@0.1.3`，mock `identity/tencent-bh`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `tencent-bh` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `listusers` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-account` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `event-login` | ok | ok | 1 / 1 | 0 | false |   |

### 腾讯云（Tencent Cloud） / TIX 情报云 TIX SaaS API v3

`tencent-tix-saas@0.1.3`，mock `intel/tencent-tix-saas`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `tencent-tix-saas` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `query.ioc` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 华为云（Huawei Cloud） / 云证书管理 CCM v3

`huawei-ccm-v3@0.1.3`，mock `cloud/huawei-ccm-v3`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `huawei-ccm-v3` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `certificate.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-certificates` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 华为云（Huawei Cloud） / 云解析 DNS v2

`huawei-dns-v2@0.1.3`，mock `cloud/huawei-dns-v2`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `huawei-dns-v2` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `zone.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-zones` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-recordsets` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### 华为云（Huawei Cloud） / Web 应用防火墙 Web Application Firewall

`huaweicloud-waf@1.0.8`，mock `waf/huaweicloud-waf`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `huaweicloud-waf` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `host.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-ip-rule` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `config-policy` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-site` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `allowlist.read` | not_applicable | ok | 0 / 0 | 0 | false | empty_data  |
| readonly | `blocklist.read` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `waf.rule.read` | ok | ok | 60 / 60 | 0 | false |   |
| readonly | `waf.site.read` | ok | ok | 60 / 60 | 0 | false |   |

- `allowlist.read` 预期不适用：目录仍使用白名单为空的原始演示场景。独立库存场景真实读取两条白名单；本项仅是默认初态的非空断言不适用，不代表读取能力不可用。

### 火山引擎（Volcengine） / 云防火墙 Cloud Firewall

`volcengine-cloud-firewall@0.1.2`，mock `firewall/volcengine-cloud-firewall`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `volcengine-cloud-firewall` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `api.describeaddressbook` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `x-volcengine.cloud_firewall.read` | ok | ok | 1 / 1 | 0 | false |   |

### 火山引擎（Volcengine） / Web 应用防火墙 WAF

`volcengine-waf@0.1.2`，mock `waf/volcengine-waf`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `volcengine-waf` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `api.listdomain` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `x-volcengine.waf.read` | ok | ok | 1 / 1 | 0 | false |   |

### 百度智能云（Baidu AI Cloud） / WAF Web 模板 WAF Web Templates

`baiduwaf-waf-web-template@0.1.3`，mock `waf/baiduwaf-waf-web-template`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `baiduwaf-waf-web-template` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `template.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-template` | ok | ok | 2 / 2 | 0 | false |   |
| dataset | `config-white` | ok | ok | 2 / 2 | 0 | false |   |
| dataset | `config-region` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `x-baiduwaf.templates.read` | ok | ok | 1 / 1 | 0 | false |   |

### 天翼云（Ctyun） / 边缘安全加速 AccessOne v2

`ctyun-accessone-v2@0.1.3`，mock `cloud/ctyun-accessone-v2`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `ctyun-accessone-v2` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `domain.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-domains` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-waf` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

## 开源与通用数据源

### Elastic / Elasticsearch v7.10.0

`elastic-elasticsearch-v7-10-0@0.1.2`，mock `siem/elastic-elasticsearch-v7-10-0`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `elastic-elasticsearch-v7-10-0` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `cluster.health` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-indices` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### Elastic / Kibana v7.10.0

`elastic-kibana-v7-10-0@0.1.2`，mock `siem/elastic-kibana-v7-10-0`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `elastic-kibana-v7-10-0` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `status.read` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-saved-objects` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.status.read` | ok | ok | 1 / 1 | 0 | false |   |

### Elastic / Kibana v7.17.26

`elastic-kibana-v7-17-26@0.1.2`，mock `siem/elastic-kibana-v7-17-26`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `elastic-kibana-v7-17-26` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `status.read` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-saved-objects` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.status.read` | ok | ok | 1 / 1 | 0 | false |   |

### JumpServer / 堡垒机 JumpServer v4.10.16

`jumpserver-bastionhost-v4-10-16@0.1.2`，mock `identity/jumpserver-bastionhost-v4-10-16`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `jumpserver-bastionhost-v4-10-16` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `listassets` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-account` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `event-login` | ok | ok | 1 / 1 | 0 | false |   |

### Wazuh / Wazuh SIEM

`wazuh-siem@0.1.3`，mock `siem/wazuh-siem`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `wazuh-siem` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `alerts.summary` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `alert-events` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vulnerability-agent` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### Kubernetes / Kubernetes API v1

`kubernetes-kubernetes-api-v1@0.1.2`，mock `cloud/kubernetes-kubernetes-api-v1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `kubernetes-kubernetes-api-v1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `namespaces.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `namespaces` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `pods` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `services` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `deployments` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `nodes` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### OpenInfra / OpenStack Yoga v2022.1

`openinfra-openstack-yoga-v2022-1@0.1.2`，mock `cloud/openinfra-openstack-yoga-v2022-1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `openinfra-openstack-yoga-v2022-1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `projects.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `projects` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `servers` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `networks` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `volumes` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `flavors` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### Apache / APISIX v3.17

`apache-apisix-v3-17@0.1.2`，mock `gateway/apache-apisix-v3-17`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `apache-apisix-v3-17` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `route.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-route` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-upstream` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### MISP / MISP

`misp-misp@0.1.3`，mock `intel/misp-misp`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `misp-misp` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `events.search` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `attributes` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `x-misp.events.read` | ok | ok | 1 / 1 | 0 | false |   |

### Filigran / OpenCTI

`filigran-opencti@0.1.3`，mock `intel/filigran-opencti`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `filigran-opencti` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `indicators.search` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `observables` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `x-filigran.indicators.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-filigran.reports.read` | ok | ok | 1 / 1 | 0 | false |   |

### TheHive / Cortex

`thehive-cortex@0.1.3`，mock `intel/thehive-cortex`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `thehive-cortex` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `analyzers.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `analysis-jobs` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `x-thehive.analyzers.read` | ok | ok | 1 / 1 | 0 | false |   |

### DefectDojo / DefectDojo

`defectdojo-defectdojo@0.1.2`，mock `vuln/defectdojo-defectdojo`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `defectdojo-defectdojo` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `listproducts` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `vulnerability` | ok | ok | 1 / 1 | 0 | false |   |

### Prometheus / Alertmanager v0.27.0

`prometheus-alertmanager-v0-27-0@0.1.3`，mock `siem/prometheus-alertmanager-v0-27-0`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `prometheus-alertmanager-v0-27-0` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `status.get` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `alerts` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `silences` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `receivers` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.status.read` | ok | ok | 1 / 1 | 0 | false |   |

### Prometheus / Prometheus v3.0.1

`prometheus-prometheus-v3-0-1@0.1.4`，mock `siem/prometheus-prometheus-v3-0-1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `prometheus-prometheus-v3-0-1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `buildinfo.get` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `samples` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `alerts` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `targets` | ok | ok | 2 / 2 | 0 | false |   |
| dataset | `rules` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.status.read` | ok | ok | 1 / 1 | 0 | false |   |

### OpenObserve / OpenObserve v0.15.1

`openobserve-openobserve-v0-15-1@0.1.2`，mock `siem/openobserve-openobserve-v0-15-1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `openobserve-openobserve-v0-15-1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `organizations.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `organizations` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `streams` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `functions` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `logs` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### OWASP / Dependency-Track v5.0

`owasp-dependency-track-sca-v5-0@0.1.2`，mock `vuln/owasp-dependency-track-sca-v5-0`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `owasp-dependency-track-sca-v5-0` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `listprojects` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-software` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vulnerability` | ok | ok | 1 / 1 | 0 | false |   |

### CrowdSec / CrowdSec Security Engine

`crowdsec-security-engine@0.1.4`，mock `intel/crowdsec-security-engine`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `crowdsec-security-engine` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `alerts.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `alerts` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `blocklist.read` | ok | ok | 2 / 2 | 0 | false |   |

### Infobyte / Faraday v5.22

`infobyte-faraday-v5-22@0.1.2`，mock `vuln/infobyte-faraday-v5-22`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `infobyte-faraday-v5-22` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `listworkspaces` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vulnerability` | ok | ok | 1 / 1 | 0 | false |   |

### 火线（Huoxian） / 洞态 DongTai IAST

`huoxian-dongtai-iast@0.1.2`，mock `vuln/huoxian-dongtai-iast`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `huoxian-dongtai-iast` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `listvulnerabilities` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `vulnerability` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-software` | ok | ok | 1 / 1 | 0 | false |   |

### API7 / API7 Enterprise v3.10.2

`api7-enterprise-v3-10-2@0.1.3`，mock `gateway/api7-enterprise-v3-10-2`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `api7-enterprise-v3-10-2` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `audit_logs.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-routes` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-services` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `config-global_rules` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

### Hermes / Hermes Gateway v1

`hermes-gateway-v1@0.1.2`，mock `gateway/hermes-gateway-v1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `hermes-gateway-v1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `health.check` | ok |  | 0 / 0 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

## 运维与流程（CMDB / ITSM）

### ServiceNow / CMDB Table API v2

`servicenow-cmdb@1.0.0`，mock `cmdb/servicenow-cmdb`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `servicenow-cmdb` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `servers.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-server` | ok | ok | 3 / 3 | 0 | false |   |
| dataset | `asset-service` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-application` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `asset.lookup` | ok | ok | 1 / 1 | 0 | false |   |

- `asset.lookup`：按 IP 查询并核对标准归属字段 / 联系人通过。

### ServiceNow / ServiceNow 工单 Table API v1

`servicenow-itsm@1.0.1`，mock `itsm/servicenow-itsm`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `servicenow-itsm` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `table.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `incident-tickets` | ok | ok | 3 / 3 | 0 | false |   |
| readonly | `ticket.read` | ok | ok | 1 / 1 | 0 | false |   |

### Atlassian / Jira Cloud 工单

`jira-cloud-v3@1.0.0`，mock `itsm/jira-cloud-v3`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `jira-cloud-v3` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `incident-task` | ok | ok | 3 / 3 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `ticket.read` | ok | ok | 1 / 1 | 0 | false |   |

### Atlassian / Jira Data Center 工单

`jira-dc-v2@1.0.0`，mock `itsm/jira-dc-v2`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `jira-dc-v2` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `incident-task` | ok | ok | 3 / 3 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `ticket.read` | ok | ok | 1 / 1 | 0 | false |   |

### 腾讯蓝鲸（BlueKing） / 蓝鲸 CMDB 3.x

`blueking-cmdb-v3@1.0.1`，mock `cmdb/blueking-cmdb-v3`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `blueking-cmdb-v3` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `businesses.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `hosts` | ok | ok | 503 / 503 | 0 | false |   |
| dataset | `businesses` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `asset.lookup` | ok | ok | 2 / 2 | 0 | false |   |

- `asset.lookup`：按 IP 查询并核对标准归属字段 / 联系人通过。

### 腾讯蓝鲸（BlueKing） / 流程服务 ITSM 经典 API

`blueking-itsm@1.0.2`，mock `itsm/blueking-itsm`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `blueking-itsm` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `service.get` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `incident-tickets` | ok | ok | 203 / 203 | 0 | false |   |
| readonly | `ticket.read` | ok | ok | 1 / 1 | 0 | false |   |

### 禅道（ZenTao） / 禅道 REST v1 工单

`zentao-v1@1.0.4`，mock `itsm/zentao-v1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `zentao-v1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `module.probe` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `incident-tickets` | ok | ok | 3 / 3 | 0 | false |   |
| readonly | `ticket.read` | ok | ok | 1 / 1 | 0 | false |   |

### NetBox Labs / NetBox 4.x

`netbox-v4@1.0.1`，mock `cmdb/netbox-v4`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `netbox-v4` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.status` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `devices` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vms` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `ips` | ok | ok | 3 / 3 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `asset.lookup` | ok | ok | 2 / 2 | 0 | false |   |

- `asset.lookup`：按 IP 查询并核对标准归属字段 / 联系人通过。

### GLPI 项目 / GLPI 11 工单

`glpi-v11@1.0.3`，mock `itsm/glpi-v11`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `glpi-v11` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `tickets.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `incident-tickets` | ok | ok | 3 / 3 | 0 | false |   |
| readonly | `ticket.read` | ok | ok | 1 / 1 | 0 | false |   |

### 维易（Veops） / 维易 CMDB 2.x

`veops-cmdb-v2@1.0.1`，mock `cmdb/veops-cmdb-v2`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `veops-cmdb-v2` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `models.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `servers` | ok | ok | 3 / 3 | 0 | false |   |
| dataset | `vms` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `businesses` | ok | ok | 3 / 3 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `asset.lookup` | ok | ok | 1 / 1 | 0 | false |   |

- `asset.lookup`：按 IP 查询并核对标准归属字段 / 联系人通过。

### Combodo (iTop) / iTop CMDB 3.1+ / REST 1.3

`itop-cmdb-v3@1.0.1`，mock `cmdb/itop-cmdb-v3`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `itop-cmdb-v3` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `servers.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-server` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-virtual-machine` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `asset-application` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `asset.lookup` | ok | ok | 1 / 1 | 0 | false |   |

- `asset.lookup`：按 IP 查询并核对标准归属字段 / 联系人通过。

### Combodo (iTop) / iTop 工单 3.2 / REST 1.3

`itop-itsm-v3@1.0.2`，mock `itsm/itop-itsm-v3`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `itop-itsm-v3` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `tickets.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `incident-tickets` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `ticket.read` | ok | ok | 1 / 1 | 0 | false |   |

### Allegro / Ralph NG 3.x

`ralph-v3@1.0.1`，mock `cmdb/ralph-v3`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `ralph-v3` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `services.list` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `dc` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `vm` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `cloud` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `services` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `ips` | ok | ok | 2 / 2 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `asset.lookup` | ok | ok | 3 / 3 | 0 | false |   |

- `asset.lookup`：按 IP 查询并核对标准归属字段 / 联系人通过。

## 公共情报服务

### NIST / NVD v2

`nist-nvd-v2@0.1.3`，mock `intel/nist-nvd-v2`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `nist-nvd-v2` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `cve.search` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `vulnerability-cve` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-nist.cve.lookup` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-nist.cve.search` | ok | ok | 1 / 1 | 0 | false |   |

### CISA / KEV

`cisa-kev-v1@0.1.3`，mock `intel/cisa-kev-v1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `cisa-kev-v1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `kev.check` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `vulnerability-kev` | ok | ok | 3 / 3 | 0 | false |   |
| readonly | `x-cisa.kev.check` | ok | ok | 1 / 1 | 0 | false |   |

### FIRST / EPSS v1

`first-epss-v1@0.1.3`，mock `intel/first-epss-v1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `first-epss-v1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `connectivity.probe` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `vulnerability-score` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-first.scores.get` | ok | ok | 1 / 1 | 0 | false |   |

### Shodan / InternetDB

`shodan-internetdb-v1@0.1.2`，mock `intel/shodan-internetdb-v1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `shodan-internetdb-v1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `connectivity.probe` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-ip` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-shodan.ip.lookup` | ok | ok | 1 / 1 | 0 | false |   |

### AlienVault / OTX API v1

`alienvault-otx-v1@0.1.2`，mock `intel/alienvault-otx-v1`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `alienvault-otx-v1` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `connectivity.probe` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-ip` | ok | ok | 1 / 1 | 0 | false |   |
| dataset | `intel-domain` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-alienvault.ip.check` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `x-alienvault.domain.check` | ok | ok | 1 / 1 | 0 | false |   |

### FOFA / 网络空间测绘 Network Space Mapper API v1

`fofa-network-space-mapper@0.1.2`，mock `intel/fofa-network-space-mapper`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `fofa-network-space-mapper` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `get.account.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-ip` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |

## 内置演示

### SecFabric / EDR 演示数据源 Demo API v1

`demo-edr@1.0.3`，mock `demo/demo-edr`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `demo-edr` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `event-process_start` | ok | ok | 480 / 480 | 0 | false |   |
| dataset | `event-network_connection` | ok | ok | 480 / 480 | 0 | false |   |
| dataset | `alert` | ok | ok | 72 / 72 | 0 | false |   |

### SecFabric / FIREWALL 演示数据源 >=1.0.0

`demo-firewall@1.0.5`，mock `demo/demo-firewall`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `demo-firewall` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `config-route` | ok | ok | 6 / 6 | 0 | false |   |
| dataset | `config-object` | ok | ok | 6 / 6 | 0 | false |   |
| dataset | `config-log-forward` | ok | ok | 6 / 6 | 0 | false |   |
| dataset | `metric-top-source` | ok | ok | 12 / 12 | 0 | false |   |
| dataset | `metric-traffic` | ok | ok | 12 / 12 | 0 | false |   |
| dataset | `event-audit` | ok | ok | 12 / 12 | 0 | false |   |
| readonly | `device.health` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `blocklist.read` | not_applicable | ok | 0 / 0 | 0 | false | empty_data  |
| readonly | `device.status.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `allowlist.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `network.address_group.read` | ok | ok | 1 / 1 | 0 | false |   |
| readonly | `network.policy.read` | ok | ok | 1 / 1 | 0 | false |   |

- `blocklist.read` 预期不适用：默认演示防火墙有意保持空黑名单，独立状态测试先真实封禁再读回，非空断言仅在有状态场景成立。

### SecFabric / HIDS 演示数据源 Demo API v1

`demo-hids@1.0.4`，mock `demo/demo-hids`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `demo-hids` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `asset-host` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `asset-process` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `asset-port` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `asset-account` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `asset-software` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `event-process_start` | ok | ok | 480 / 480 | 0 | false |   |
| dataset | `event-login` | ok | ok | 480 / 480 | 0 | false |   |
| dataset | `event-file` | ok | ok | 480 / 480 | 0 | false |   |
| dataset | `alert` | ok | ok | 72 / 72 | 0 | false |   |
| dataset | `baseline` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `risk-weak_password` | ok | ok | 60 / 60 | 0 | false |   |

### SecFabric / INTEL 演示数据源 Demo API v1

`demo-intel@1.0.4`，mock `demo/demo-intel`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `demo-intel` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `intel-ip` | ok | ok | 40 / 40 | 0 | false |   |
| dataset | `intel-domain` | ok | ok | 40 / 40 | 0 | false |   |
| dataset | `intel-hash` | ok | ok | 40 / 40 | 0 | false |   |
| dataset | `intel-url` | ok | ok | 40 / 40 | 0 | false |   |

### SecFabric / NDR 演示数据源 Demo API v1

`demo-ndr@1.0.3`，mock `demo/demo-ndr`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `demo-ndr` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `event-network_connection` | ok | ok | 480 / 480 | 0 | false |   |
| dataset | `event-dns` | ok | ok | 480 / 480 | 0 | false |   |
| dataset | `alert` | ok | ok | 72 / 72 | 0 | false |   |

### SecFabric / SCANNER 演示数据源 Demo API v1

`demo-scanner@1.0.4`，mock `demo/demo-scanner`。

| 检查 | ID | 结果 | 源状态 | 命中 / 拉取 | 映射错误 | 截断 | 原因 / 错误码 |
| --- | --- | --- | --- | ---: | ---: | --- | --- |
| install | `demo-scanner` | ok |  | 0 / 0 | 0 | false |   |
| device | `create` | ok |  | 0 / 0 | 0 | false |   |
| probe | `system.info` | ok |  | 0 / 0 | 0 | false |   |
| dataset | `vulnerability` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `risk-exposure` | ok | ok | 60 / 60 | 0 | false |   |
| dataset | `risk-misconfiguration` | ok | ok | 60 / 60 | 0 | false |   |

## 跨设备联邦

| 种类 | 设备数 | 命中 | 截断 | 结果 |
| --- | ---: | ---: | --- | --- |
| alert | 18 | 2864 | false | ok  |
| asset | 29 | 1994 | false | ok  |
| baseline | 3 | 62 | false | ok  |
| config | 43 | 1046 | false | ok  |
| event | 12 | 15333 | true | ok  |
| incident | 7 | 220 | false | ok  |
| intel | 16 | 12 | false | ok  |
| metric | 3 | 420 | false | ok  |
| risk | 4 | 188 | false | ok  |
| vulnerability | 17 | 2 | false | ok  |
| x-openobserve.log | 1 | 0 | false | ok  |
| x-prometheus.metric | 1 | 0 | false | ok  |

Mock 只证明合成协议与产品链路可用，不等于真实固件验证。写能力与真实设备不在本轮验收范围。
