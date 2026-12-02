# 青藤深睿 v5.1.x

SFP package version: `1.0.5`.

独立实现的令牌认证 SFP 包。字段和请求事实来自 5.1.5 / 5.1.9 手册与 API 清单；没有复制手册文字、proto 或实现。

两个版本使用公共服务前缀和分页协议，列表以零起始 `page` 与 `size` 传入 JSON body。主机、探针和基线列表不能假定带有 `total`；按短页终止。5.1.9 主机筛选新增联系人等可选字段，本包使用公共子集。探针手册使用 `hostname/ip`，清单另出现 `node_name/node_ip`，映射显式兼容这两组事实。

资产定义通过 `assets.definitions` 读取，数据通过 `asset-data/{asset_name}/list` 读取。进程字段有完整文档事实；真机进一步确认端口的进程名、PID、协议，以及软件的名称、版本与执行路径；这些字段已补充映射。账号仅映射已证明的公共资产字段，其余留在原始结果。账号定义名未出现在提供的示例清单中，需从目标设备定义中配置 `asset_account_name`，不可猜测固定名称。`qtasset_netstat` 与 `qtasset_host_app` 名称来自提供的定义清单。

基线 `code=0` 表示脚本成功，`flag=0` 为通过、`flag=1` 为未通过；其他执行状态映射为 error。这是 v5 协议，与万相的 flag 取值不同。查询需已有 `baseline_task_id` 和 `baseline_id`，本包不创建或执行任务。

`events/list` 是采集项定义，`host-events/list` 是主机采集配置和状态，归类为 `config/object`；它们不是主机活动流水。响应操作历史仍按 `event/audit` 提供；结果查询需要操作方法或对象 ID，历史查询需要对象类型或对象 ID，不能用空查询。live 用例分别查询已知的 `kill` 方法和 `Process` 类型，仅查询已有历史，不执行响应动作。探针属于主机资产，不将探针状态伪装为平台 CPU/HA 状态。手册不足以支持完整隔离恢复，维持无写能力绑定。

已对 5.1.6.22 和 5.1.9.0 执行只读 live 套件。部分接口已通过，其他接口的对象参数、账号定义、基线任务或路由可用性仍需满足；以各版本 `tests/live/report-*.json` 为准，不将包级 device 等同于所有接口通过。

## 数据集

| ID | 种类 / 子类 | 操作 |
| --- | --- | --- |
| asset-host | asset / host | hosts.list |
| asset-agent | asset / host | agents.list |
| alert-detection | alert / malware, brute_force, webshell, c2, exploit, lateral_movement, privilege_escalation, suspicious_process, recon, data_exfiltration, other | detections.list |
| config-baseline | config / object | baselines.list |
| config-baseline-task | config / object | baseline.tasks |
| baseline-results | baseline / — | baseline.results |
| event-results | event / audit | response.results |
| event-history | event / audit | response.history |
| config-asset-definitions | config / object | assets.definitions |
| asset-process | asset / process | assets.process |
| asset-port | asset / port | assets.port |
| asset-account | asset / account | assets.account |
| asset-software | asset / software | assets.software |
| vulnerability-poc | vulnerability / — | vulnerabilities.list |
| event-definitions | config / object | events.list |
| event-host | config / object | events.hosts |

## 验证

```sh
secfabric pkg test packages/hids/qingteng-hids-v5
secfabric pkg classify packages/hids/qingteng-hids-v5
```

真机格式与边界见 [live 测试说明](../../../docs/live-testing.md)。只读真机报告保留字段覆盖与数量级；空样本不构成字段类型已观测的证明。认证信息和原始记录只留本地 `.cache/`，不进入包。

**处置记录查询（真机验证修正，2026-10-11）**：处置结果接口要求必传 `operation_methods`，处置历史接口要求必传 `element_type`（深睿 5.1.9 手册标为必传；5.1.6.22 与 5.1.9.0 真机缺参时返回 HTTP 400）。`event-results` 数据集默认传入手册列出的全部响应方式；`event-history` 数据集默认查询「主机（Host）」类处置历史，进程、文件、容器、网络类历史可通过原始操作 `response.history` 指定 `element_type` 查询。

## 告警等级映射

`alert-detection` 读取 `base_info.severity`，沿用本包已有四个字符串等级的
平台刻度。依据为既有 `datasets.yaml` 映射、`detections.list` 操作以及
`tests/cases/contracts.yaml`、`tests/parity/detections.list.json` 中的 `high`
样本；本轮没有新增厂商枚举，也未读取内部手册或进行真机访问。

| 厂商 base_info.severity | 平台 severity |
| --- | --- |
| `critical` | 4 |
| `high` | 3 |
| `medium` | 2 |
| `low` | 1 |
| 未知、缺失、null 或非字符串 | null |

既有包未明确证明哪一个厂商值代表平台等级 0，因此不再把其余所有值降为 0。
`tests/cases/severity.yaml` 覆盖四个已知值以及未知、缺失、null 和错误类型，
自有 mock 继续使用已存在的 `high` 字段。该表不等同于新增公开文档或真机认证；
`tests/live/report-5.1.6.22.json` 与 `tests/live/report-5.1.9.0.json` 均保持原样，
变更后报告的重新确认由合并方处理。其他种类的等级映射不在本轮修改范围内。
