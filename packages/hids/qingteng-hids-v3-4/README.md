# 青藤万相 v3.4.x

SFP package version: `1.0.5`.

独立实现的 SFP 包，包身份保持不变。接口事实来自万相 3.4.1.58 手册；既有 OctoBus 方法的事实引用和 parity 用例保留。没有复制厂商手册文字、实现或示例数据。

认证先获取会话，随后按实际请求签名：GET 使用按参数名升序排列的解码后键值，其他方法使用实际发送的紧凑 JSON。SHA-1 输入依次为公司标识、参数、秒级时间戳、会话签名密钥。分页参数也参与签名。

主机字段使用 `hostname`；CPU 数量来自 `cpu.cpuNum`。库存按采集时刻标记时间，事件/风险优先使用厂商事件时间。无时区的 `YYYY-MM-DD HH:mm:ss` 按此包支持的北京时间部署解释为 UTC+08:00；其他时区部署需调整包映射后重新验证。`rows: null` 只有在 `total: 0` 时才视为空集合。

基线任务列表是配置库存，基线结果独立归入 `baseline`。读取结果需配置已有 `baseline_job_id` 或传入 `job_id`；live 用例从任务列表取得首个已有 ID，无任务时记录未执行，不创建任务。

隔离/解除绑定支持快照、回读验证和回滚，只允许唯一匹配的主机；隔离中、失败及未知状态不会被解释为完成。自动恢复只针对本平台管理、字段完整且未漂移的记录，保留方向和放行 IP/端口。已有外部隔离记录必须人工处理。写操作仅在独立 mock 验证，真机套件不执行写入。

## 数据集

| ID | 种类 / 子类 | 操作 |
| --- | --- | --- |
| asset-host | asset / host | hosts.query |
| asset-process | asset / process | assets.process |
| asset-port | asset / port | assets.port |
| asset-account | asset / account | assets.account |
| asset-accountgroup | asset / account | assets.accountgroup |
| asset-pkg | asset / software | assets.pkg |
| asset-app | asset / software | assets.app |
| asset-service | asset / software | assets.service |
| asset-task | asset / software | assets.task |
| asset-webapp | asset / software | assets.webapp |
| asset-website | asset / software | assets.website |
| asset-webframe | asset / software | assets.webframe |
| asset-dbinfo | asset / software | assets.dbinfo |
| asset-jar | asset / software | assets.jar |
| asset-kernel | asset / software | assets.kernel |
| asset-env | asset / software | assets.env |
| alert-brutecrack | alert / brute_force | alerts.brutecrack |
| alert-abnormallogin | alert / other | alerts.abnormallogin |
| alert-webshell | alert / webshell | alerts.webshell |
| alert-bounceshell | alert / c2 | alerts.bounceshell |
| alert-localrights | alert / privilege_escalation | alerts.localrights |
| alert-backdoor | alert / malware | alerts.backdoor |
| alert-honeypot | alert / recon | alerts.honeypot |
| vulnerability-patch | vulnerability / — | risks.patch |
| vulnerability-poc | vulnerability / — | risks.poc |
| risk-app | risk / misconfiguration | risks.app |
| risk-system | risk / misconfiguration | risks.system |
| risk-access | risk / misconfiguration | risks.access |
| risk-account | risk / risky_account | risks.account |
| risk-weakpwd | risk / weak_password | risks.weakpwd |
| risk-weakfile | risk / exposure | risks.weakfile |
| event-shelllog | event / process_start | events.shelllog |
| baseline-jobs | config / object | baseline.jobs |
| baseline-results | baseline / — | baseline.results |

## 验证

```sh
secfabric pkg test packages/hids/qingteng-hids-v3-4
secfabric pkg classify packages/hids/qingteng-hids-v3-4
```

真机格式与边界见 [live 测试说明](../../../docs/live-testing.md)。只读真机报告保留字段覆盖与数量级；空样本不构成字段类型已观测的证明。认证信息和原始记录只留本地 `.cache/`，不进入包。

## M2 mock coverage

Isolation reads include neutral synthetic entries while the response host starts unisolated. The mock lifecycle test isolates that host, releases it, and verifies snapshot restoration without changing unrelated entries. A fresh-instance release audit intentionally has no prior isolation to remove. Synthetic inventory is not device evidence.

## 告警等级限制

本包的 `alert-brutecrack`、`alert-abnormallogin`、`alert-webshell`、
`alert-bounceshell`、`alert-localrights`、`alert-backdoor`、`alert-honeypot`
均保留空 `severity`。现有 `operations/native.yaml` 的这七个操作、
`tests/cases/contracts.yaml` 和自有 mock 夹具未提供可核实的等级字段与枚举；
已留存的 3.4.1.58 真机样本也没有观察到等级。空样本不能证明厂商不存在该字段，
因此结论是当前接口证据不足，而非整个产品不提供等级。

| 当前依据 | 平台 severity |
| --- | --- |
| 七个告警接口均无已确认的等级字段 / 枚举 | 空 |

按等级写的派单规则不会命中这些告警，建议按类型或名称写规则。
`tests/cases/contracts.yaml` 的七个 `*-documented-row` 用例验证归一化结果
不包含编造的等级；mock 保留有依据的原始字段，不按告警类型编造等级。
`tests/live/report-3.4.1.58.json` 保持原样，未重新执行真机验证；如补充字段证据，
由合并方处理后续映射与真机报告。公开产品材料不提供本版本的响应枚举，
本轮未据此新增等级映射。
