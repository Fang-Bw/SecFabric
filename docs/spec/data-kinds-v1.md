# 数据种类字典 v1

由 `GOTOOLCHAIN=local go run ./tools/datakind` 从内置 YAML 生成，请勿手改。

`INT` 只接受有限整数，范围为 `-9007199254740991` 至 `9007199254740991`（JavaScript 安全整数范围），确保 JSON 与界面之间无整数精度损失。JSON 数值的小数或指数写法（如 `1.0`、`1e3`）仅在精确等于范围内整数时接受。

## alert · 告警 / Alert

子类：`malware`（恶意文件）、`brute_force`（暴力破解）、`webshell`（网站后门）、`c2`（外联）、`exploit`（漏洞利用）、`lateral_movement`（横向移动）、`privilege_escalation`（提权）、`suspicious_process`（可疑进程）、`recon`（扫描探测）、`data_exfiltration`（数据外泄）、`other`（其他）

默认列（有序）：`event_time`、`severity`、`alert_name`、`host_ip`、`src_ip`、`dst_ip`、`domain`、`source_device`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。

| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |
|---|---|---|---|---|---|---|---|
| event_time | 时间 | Event time | TIME | common | true |  | gt, gte, lt, lte, between |
| kind | 种类 | Kind | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| data_type | 子类 | Data type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| severity | 等级 | Severity | NUMBER | common | true |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device_id | 来源设备ID | Source device ID | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device | 来源设备 | Source device | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_vendor | 来源厂商 | Source vendor | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_product | 来源产品 | Source product | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| host_ip | 主机IP | Host IP | IP | common | true |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| host_name | 主机名 | Host name | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_type | 操作系统 | Operating system | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vendor_type | 厂商原始类型 | Vendor type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| raw | 原始记录 | Raw record | JSON | common | false |  |  |
| alert_name | 告警名称 | Alert name | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| rule_name | 规则名称 | Rule name | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| description | 告警描述 | Description | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| confidence | 置信度 | Confidence | NUMBER | core | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| tags | 标签 | Tags | ARRAY | core | false |  | array_has, array_has_any, array_has_all |
| pname | 进程名 | Process name | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| ppname | 父进程名 | Parent process name | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| cmdline | 命令行 | Command line | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| euser | 执行用户 | Effective user | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| src_ip | 源IP | Source IP | IP | core | true |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| src_port | 源端口 | Source port | NUMBER | core | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| dst_ip | 目的IP | Destination IP | IP | core | true |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| dst_port | 目的端口 | Destination port | NUMBER | core | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| proto | 协议 | Protocol | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| domain | 域名 | Domain | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |

## asset · 资产 / Asset

子类：`host`（主机）、`process`（进程）、`port`（端口）、`account`（账号）、`software`（软件包）、`business`（业务系统 / 应用服务）、`ip_address`（IP 台账）

默认列（有序）：`event_time`、`data_type`、`host_ip`、`host_name`、`os_type`、`source_device`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。

子类 `business` 默认列（有序）：`business_name`、`ci_id`、`owner`、`owner_group`、`criticality`、`source_device`。

子类 `ip_address` 默认列（有序）：`host_ip`、`host_name`、`nat_ip`、`owner`、`location`、`source_device`。

| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |
|---|---|---|---|---|---|---|---|
| event_time | 时间 | Event time | TIME | common | true |  | gt, gte, lt, lte, between |
| kind | 种类 | Kind | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| data_type | 子类 | Data type | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| severity | 等级 | Severity | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device_id | 来源设备ID | Source device ID | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device | 来源设备 | Source device | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_vendor | 来源厂商 | Source vendor | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_product | 来源产品 | Source product | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| host_ip | 主机IP | Host IP | IP | common | true |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| host_name | 主机名 | Host name | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_type | 操作系统 | Operating system | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vendor_type | 厂商原始类型 | Vendor type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| raw | 原始记录 | Raw record | JSON | common | false |  |  |
| pname | 进程名 | Process name | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| ppname | 父进程名 | Parent process name | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| cmdline | 命令行 | Command line | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| euser | 执行用户 | Effective user | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| pid | 进程ID | Process ID | NUMBER | core | false | host, process, port, account, software | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| ppid | 父进程ID | Parent process ID | NUMBER | core | false | host, process, port, account, software | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| file_path | 文件路径 | File path | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| file_md5 | 文件MD5 | File MD5 | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| src_ip | 源IP | Source IP | IP | core | false | host, process, port, account, software | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| src_port | 源端口 | Source port | NUMBER | core | false | host, process, port, account, software | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| dst_ip | 目的IP | Destination IP | IP | core | false | host, process, port, account, software | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| dst_port | 目的端口 | Destination port | NUMBER | core | false | host, process, port, account, software | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| proto | 协议 | Protocol | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| domain | 域名 | Domain | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| account_id | 账号 ID | Account ID | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| account_name | 账号名 | Account name | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| software_name | 软件名称 | Software name | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| software_version | 软件版本 | Software version | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_version | 系统版本 | OS version | STRING | core | false | host, process, port, account, software | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| online | 在线状态 | Online | BOOL | core | false | host, process, port, account, software | eq, ne, exists, not_exists |
| first_seen | 首次发现 | First seen | TIME | core | false |  | gt, gte, lt, lte, between |
| last_seen | 最近发现 | Last seen | TIME | core | false |  | gt, gte, lt, lte, between |
| updated_time | 更新时间 | Updated time | TIME | core | false |  | gt, gte, lt, lte, between |
| ci_id | CI ID | CI ID | STRING | core | false | host, business, ip_address | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| ci_class | CI 类型 | CI class | STRING | core | false | host, business, ip_address | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| owner | 责任人 | Owner | STRING | core | false | host, business, ip_address | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| owner_group | 负责团队 | Owner group | STRING | core | false | host, business, ip_address | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| department | 部门 | Department | STRING | core | false | host, business, ip_address | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| business_name | 业务名称 | Business name | STRING | core | false | host, business, ip_address | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| business_id | 业务 ID | Business ID | STRING | core | false | host, business, ip_address | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| environment | 环境 | Environment | STRING | core | false | host, business, ip_address | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| criticality | 重要性 | Criticality | STRING | core | false | host, business, ip_address | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| location | 位置 | Location | STRING | core | false | host, business, ip_address | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| contacts | 联系人 | Contacts | ARRAY | core | false | host, business, ip_address | array_has, array_has_any, array_has_all |
| nat_ip | NAT 地址 | NAT IP | IP | core | false | host, business, ip_address | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |

## baseline · 基线 / Baseline

子类：

默认列（有序）：`event_time`、`host_ip`、`check_item`、`standard`、`result`、`actual`、`expected`、`source_device`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。

| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |
|---|---|---|---|---|---|---|---|
| event_time | 时间 | Event time | TIME | common | true |  | gt, gte, lt, lte, between |
| kind | 种类 | Kind | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| data_type | 子类 | Data type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| severity | 等级 | Severity | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device_id | 来源设备ID | Source device ID | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device | 来源设备 | Source device | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_vendor | 来源厂商 | Source vendor | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_product | 来源产品 | Source product | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| host_ip | 主机IP | Host IP | IP | common | true |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| host_name | 主机名 | Host name | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_type | 操作系统 | Operating system | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vendor_type | 厂商原始类型 | Vendor type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| raw | 原始记录 | Raw record | JSON | common | false |  |  |
| check_item | 检查项 | Check item | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| standard | 基线标准 | Standard | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| result | 检查结果 | Result | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| expected | 预期配置 | Expected configuration | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| actual | 实际配置 | Actual configuration | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| fix_status | 修复状态 | Fix status | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| description | 检查说明 | Description | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| tags | 标签 | Tags | ARRAY | core | false |  | array_has, array_has_any, array_has_all |
| first_seen | 首次发现 | First seen | TIME | core | false |  | gt, gte, lt, lte, between |
| last_seen | 最近发现 | Last seen | TIME | core | false |  | gt, gte, lt, lte, between |
| updated_time | 更新时间 | Updated time | TIME | core | false |  | gt, gte, lt, lte, between |

## config · 配置 / Configuration

子类：`route`（路由）、`dns`（DNS）、`interface`（接口）、`vpn`（VPN）、`object`（对象）、`log_forward`（日志外发）、`ntp`（NTP）、`ha`（高可用）、`policy`（安全策略）、`nat`（NAT）、`address_group`（地址组）、`load_balancer`（负载均衡虚拟服务）、`gslb`（全局负载均衡）、`waf_site`（WAF 站点）

默认列（有序）：`event_time`、`config_type`、`object_name`、`enabled`、`summary`、`source_device`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。

子类 `policy` 默认列（有序）：`object_name`、`rule_seq`、`rule_action`、`src_addrs`、`dst_addrs`、`services`、`enabled`、`source_device`。

子类 `nat` 默认列（有序）：`object_name`、`nat_type`、`dst_addrs`、`xlate_dst`、`xlate_port`、`enabled`、`source_device`。

子类 `address_group` 默认列（有序）：`object_name`、`members`、`summary`、`source_device`。

子类 `load_balancer` 默认列（有序）：`object_name`、`vs_address`、`vs_port`、`pool_name`、`members`、`enabled`、`source_device`。

子类 `gslb` 默认列（有序）：`object_name`、`domains`、`pool_name`、`backend_addrs`、`source_device`。

子类 `waf_site` 默认列（有序）：`object_name`、`domains`、`backend_addrs`、`enabled`、`source_device`。

| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |
|---|---|---|---|---|---|---|---|
| event_time | 时间 | Event time | TIME | common | true |  | gt, gte, lt, lte, between |
| kind | 种类 | Kind | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| data_type | 子类 | Data type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| severity | 等级 | Severity | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device_id | 来源设备ID | Source device ID | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device | 来源设备 | Source device | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_vendor | 来源厂商 | Source vendor | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_product | 来源产品 | Source product | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| host_ip | 主机IP | Host IP | IP | common | false |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| host_name | 主机名 | Host name | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_type | 操作系统 | Operating system | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vendor_type | 厂商原始类型 | Vendor type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| raw | 原始记录 | Raw record | JSON | common | false |  |  |
| config_type | 配置类型 | Configuration type | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| object_name | 对象名称 | Object name | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| object_id | 对象 ID | Object ID | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| enabled | 已启用 | Enabled | BOOL | core | true |  | eq, ne, exists, not_exists |
| summary | 摘要 | Summary | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| attributes | 配置属性 | Attributes | JSON | core | false |  |  |
| last_modified | 最后修改 | Last modified | TIME | core | false |  | gt, gte, lt, lte, between |
| first_seen | 首次发现 | First seen | TIME | core | false |  | gt, gte, lt, lte, between |
| last_seen | 最近发现 | Last seen | TIME | core | false |  | gt, gte, lt, lte, between |
| updated_time | 更新时间 | Updated time | TIME | core | false |  | gt, gte, lt, lte, between |
| rule_seq | 规则顺序 | Rule sequence | INT | core | false | policy, nat | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| rule_action | 规则动作 | Rule action | STRING | core | false | policy | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| src_zones | 源区域 | Source zones | ARRAY | core | false | policy, nat | array_has, array_has_any, array_has_all |
| dst_zones | 目的区域 | Destination zones | ARRAY | core | false | policy, nat | array_has, array_has_any, array_has_all |
| src_addrs | 源地址 | Source addresses | ARRAY | core | false | policy, nat | array_has, array_has_any, array_has_all |
| dst_addrs | 目的地址 | Destination addresses | ARRAY | core | false | policy, nat | array_has, array_has_any, array_has_all |
| services | 服务 | Services | ARRAY | core | false | policy, nat | array_has, array_has_any, array_has_all |
| hit_count | 命中次数 | Hit count | INT | core | false | policy | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| nat_type | NAT 类型 | NAT type | STRING | core | false | nat | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| xlate_src | 转换后源地址 | Translated source | STRING | core | false | nat | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| xlate_dst | 转换后目的地址 | Translated destination | STRING | core | false | nat | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| xlate_port | 转换后端口 | Translated port | STRING | core | false | nat | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| members | 成员 | Members | ARRAY | core | false | address_group, load_balancer | array_has, array_has_any, array_has_all |
| vs_address | 虚拟服务地址 | Virtual server address | STRING | core | false | load_balancer | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vs_port | 虚拟服务端口 | Virtual server port | STRING | core | false | load_balancer | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| pool_name | 池名称 | Pool name | STRING | core | false | load_balancer, gslb | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| domains | 域名 | Domains | ARRAY | core | false | gslb, waf_site | array_has, array_has_any, array_has_all |
| backend_addrs | 后端地址 | Backend addresses | ARRAY | core | false | waf_site, gslb | array_has, array_has_any, array_has_all |

## email · 邮件 / Email

预留种类。

## event · 日志事件 / Event

子类：`process_start`（进程启动）、`login`（登录）、`network_connection`（网络连接）、`dns`（DNS查询）、`file`（文件操作）、`audit`（设备操作审计）

默认列（有序）：`event_time`、`host_ip`、`host_name`、`pname`、`ppname`、`cmdline`、`euser`、`source_device`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。

子类 `audit` 默认列（有序）：`event_time`、`operator`、`operator_ip`、`action`、`object`、`result`、`source_device`。

| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |
|---|---|---|---|---|---|---|---|
| event_time | 时间 | Event time | TIME | common | true |  | gt, gte, lt, lte, between |
| kind | 种类 | Kind | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| data_type | 子类 | Data type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| severity | 等级 | Severity | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device_id | 来源设备ID | Source device ID | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device | 来源设备 | Source device | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_vendor | 来源厂商 | Source vendor | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_product | 来源产品 | Source product | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| host_ip | 主机IP | Host IP | IP | common | true |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| host_name | 主机名 | Host name | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_type | 操作系统 | Operating system | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vendor_type | 厂商原始类型 | Vendor type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| raw | 原始记录 | Raw record | JSON | common | false |  |  |
| pname | 进程名 | Process name | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| ppname | 父进程名 | Parent process name | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| cmdline | 命令行 | Command line | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| euser | 执行用户 | Effective user | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| pid | 进程ID | Process ID | NUMBER | core | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| ppid | 父进程ID | Parent process ID | NUMBER | core | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| file_path | 文件路径 | File path | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| file_md5 | 文件MD5 | File MD5 | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| src_ip | 源IP | Source IP | IP | core | false |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| src_port | 源端口 | Source port | NUMBER | core | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| dst_ip | 目的IP | Destination IP | IP | core | false |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| dst_port | 目的端口 | Destination port | NUMBER | core | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| proto | 协议 | Protocol | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| domain | 域名 | Domain | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| login_user | 登录用户 | Login user | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| login_result | 登录结果 | Login result | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| login_type | 登录类型 | Login type | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| file_action | 文件操作 | File action | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| operator | 操作人 | Operator | STRING | core | false | audit | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| operator_ip | 操作人 IP | Operator IP | IP | core | false | audit | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| action | 操作 | Action | STRING | core | false | audit | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| object | 操作对象 | Object | STRING | core | false | audit | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| result | 结果 | Result | STRING | core | false | audit | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| detail | 详情 | Detail | STRING | core | false | audit | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |

## flow · 流量 / Flow

预留种类。

## incident · 事件工单 / Incident

子类：`incident`（事件单）、`service_request`（服务请求）、`change`（变更单）、`problem`（问题单）、`task`（任务）

默认列（有序）：`ticket_number`、`title`、`status`、`priority`、`assignee`、`updated_time`、`source_device`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。

| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |
|---|---|---|---|---|---|---|---|
| event_time | 时间 | Event time | TIME | common | false |  | gt, gte, lt, lte, between |
| kind | 种类 | Kind | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| data_type | 子类 | Data type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| severity | 等级 | Severity | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device_id | 来源设备ID | Source device ID | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device | 来源设备 | Source device | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_vendor | 来源厂商 | Source vendor | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_product | 来源产品 | Source product | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| host_ip | 主机IP | Host IP | IP | common | false |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| host_name | 主机名 | Host name | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_type | 操作系统 | Operating system | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vendor_type | 厂商原始类型 | Vendor type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| raw | 原始记录 | Raw record | JSON | common | false |  |  |
| ticket_id | 工单 ID | Ticket ID | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| ticket_number | 工单号 | Ticket number | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| title | 标题 | Title | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| status | 状态 | Status | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| status_raw | 原始状态 | Original status | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| priority | 优先级 | Priority | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| priority_raw | 原始优先级 | Original priority | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| assignee | 处理人 | Assignee | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| assignment_group | 处理组 | Assignment group | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| requester | 请求人 | Requester | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| category | 分类 | Category | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| related_assets | 关联资产 | Related assets | ARRAY | core | false |  | array_has, array_has_any, array_has_all |
| created_time | 创建时间 | Created time | TIME | core | false |  | gt, gte, lt, lte, between |
| updated_time | 更新时间 | Updated time | TIME | core | true |  | gt, gte, lt, lte, between |
| resolved_time | 解决时间 | Resolved time | TIME | core | false |  | gt, gte, lt, lte, between |
| url | 工单链接 | Ticket URL | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| external_ref | 外部引用 | External reference | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |

## intel · 威胁情报 / Threat intelligence

子类：`ip`（IP）、`domain`（域名）、`hash`（哈希）、`url`（网址）

默认列（有序）：`ioc_value`、`data_type`、`reputation`、`confidence`、`tags`、`intel_source`、`last_seen`、`source_device`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。

| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |
|---|---|---|---|---|---|---|---|
| event_time | 时间 | Event time | TIME | common | false |  | gt, gte, lt, lte, between |
| kind | 种类 | Kind | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| data_type | 子类 | Data type | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| severity | 等级 | Severity | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device_id | 来源设备ID | Source device ID | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device | 来源设备 | Source device | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_vendor | 来源厂商 | Source vendor | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_product | 来源产品 | Source product | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| host_ip | 主机IP | Host IP | IP | common | false |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| host_name | 主机名 | Host name | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_type | 操作系统 | Operating system | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vendor_type | 厂商原始类型 | Vendor type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| raw | 原始记录 | Raw record | JSON | common | false |  |  |
| ioc_value | IOC值 | IOC value | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| reputation | 信誉 | Reputation | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| confidence | 置信度 | Confidence | NUMBER | core | true |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| tags | 标签 | Tags | ARRAY | core | true |  | array_has, array_has_any, array_has_all |
| intel_source | 情报来源 | Intelligence source | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| first_seen | 首次发现 | First seen | TIME | core | false |  | gt, gte, lt, lte, between |
| last_seen | 最近发现 | Last seen | TIME | core | true |  | gt, gte, lt, lte, between |
| description | 情报描述 | Description | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| updated_time | 更新时间 | Updated time | TIME | core | false |  | gt, gte, lt, lte, between |

## metric · 指标 / Metric

子类：`traffic`（流量）、`session`（会话）、`attack`（攻击）、`qps`（请求速率）

默认列（有序）：`event_time`、`metric_name`、`dimension`、`dimension_value`、`value`、`unit`、`source_device`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。

| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |
|---|---|---|---|---|---|---|---|
| event_time | 时间 | Event time | TIME | common | true |  | gt, gte, lt, lte, between |
| kind | 种类 | Kind | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| data_type | 子类 | Data type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| severity | 等级 | Severity | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device_id | 来源设备ID | Source device ID | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device | 来源设备 | Source device | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_vendor | 来源厂商 | Source vendor | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_product | 来源产品 | Source product | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| host_ip | 主机IP | Host IP | IP | common | false |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| host_name | 主机名 | Host name | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_type | 操作系统 | Operating system | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vendor_type | 厂商原始类型 | Vendor type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| raw | 原始记录 | Raw record | JSON | common | false |  |  |
| metric_name | 指标名称 | Metric name | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| dimension | 维度 | Dimension | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| dimension_value | 维度值 | Dimension value | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| value | 数值 | Value | NUMBER | core | true |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| unit | 单位 | Unit | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| window_start | 窗口起始 | Window start | TIME | core | false |  | gt, gte, lt, lte, between |
| window_end | 窗口结束 | Window end | TIME | core | false |  | gt, gte, lt, lte, between |

## risk · 风险 / Risk

子类：`weak_password`（弱口令）、`exposure`（暴露面）、`misconfiguration`（配置风险）、`risky_account`（风险账号）

默认列（有序）：`event_time`、`severity`、`risk_name`、`host_ip`、`account_name`、`fix_status`、`source_device`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。

| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |
|---|---|---|---|---|---|---|---|
| event_time | 时间 | Event time | TIME | common | true |  | gt, gte, lt, lte, between |
| kind | 种类 | Kind | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| data_type | 子类 | Data type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| severity | 等级 | Severity | NUMBER | common | true |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device_id | 来源设备ID | Source device ID | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device | 来源设备 | Source device | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_vendor | 来源厂商 | Source vendor | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_product | 来源产品 | Source product | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| host_ip | 主机IP | Host IP | IP | common | true |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| host_name | 主机名 | Host name | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_type | 操作系统 | Operating system | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vendor_type | 厂商原始类型 | Vendor type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| raw | 原始记录 | Raw record | JSON | common | false |  |  |
| risk_name | 风险名称 | Risk name | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| account_name | 账号名 | Account name | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| service | 服务 | Service | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| port | 端口 | Port | NUMBER | core | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| fix_status | 修复状态 | Fix status | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| description | 风险描述 | Description | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| tags | 标签 | Tags | ARRAY | core | false |  | array_has, array_has_any, array_has_all |
| first_seen | 首次发现 | First seen | TIME | core | false |  | gt, gte, lt, lte, between |
| last_seen | 最近发现 | Last seen | TIME | core | false |  | gt, gte, lt, lte, between |
| updated_time | 更新时间 | Updated time | TIME | core | false |  | gt, gte, lt, lte, between |

## vulnerability · 漏洞 / Vulnerability

子类：

默认列（有序）：`event_time`、`severity`、`cve_id`、`vuln_name`、`host_ip`、`cvss`、`fix_status`、`source_device`。单一子类优先使用子类默认列，再回退种类默认列与字段标志；全部或多个子类使用种类默认列与字段标志。

| 字段 | 中文 | English | 类型 | 分层 | 默认列 | 子类 | 运算符 |
|---|---|---|---|---|---|---|---|
| event_time | 时间 | Event time | TIME | common | true |  | gt, gte, lt, lte, between |
| kind | 种类 | Kind | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| data_type | 子类 | Data type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| severity | 等级 | Severity | NUMBER | common | true |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device_id | 来源设备ID | Source device ID | NUMBER | common | false |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| source_device | 来源设备 | Source device | STRING | common | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_vendor | 来源厂商 | Source vendor | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| source_product | 来源产品 | Source product | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| host_ip | 主机IP | Host IP | IP | common | true |  | eq, ne, in, not_in, cidr, ip_range, is_local, is_public, exists, not_exists |
| host_name | 主机名 | Host name | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| os_type | 操作系统 | Operating system | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| vendor_type | 厂商原始类型 | Vendor type | STRING | common | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| raw | 原始记录 | Raw record | JSON | common | false |  |  |
| cve_id | CVE编号 | CVE ID | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| cvss | CVSS评分 | CVSS score | NUMBER | core | true |  | eq, ne, gt, gte, lt, lte, in, not_in, between, not_between, exists, not_exists |
| vuln_name | 漏洞名称 | Vulnerability name | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| fix_status | 修复状态 | Fix status | STRING | core | true |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| exploitable | 可利用 | Exploitable | BOOL | core | false |  | eq, ne, exists, not_exists |
| software_name | 软件名称 | Software name | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| software_version | 软件版本 | Software version | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| fixed_version | 修复版本 | Fixed version | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| description | 漏洞描述 | Description | STRING | core | false |  | eq, ne, in, not_in, contains, not_contains, startswith, endswith, regexp, not_regexp, exists, not_exists, is_empty, is_not_empty |
| tags | 标签 | Tags | ARRAY | core | false |  | array_has, array_has_any, array_has_all |
| first_seen | 首次发现 | First seen | TIME | core | false |  | gt, gte, lt, lte, between |
| last_seen | 最近发现 | Last seen | TIME | core | false |  | gt, gte, lt, lte, between |
| updated_time | 更新时间 | Updated time | TIME | core | false |  | gt, gte, lt, lte, between |

