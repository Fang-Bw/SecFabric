# 绿盟远程安全评估系统 RSAS V6.0R04F04（增强版）

基于绿盟 RSAS V6.0R04F04 官方 API 文档独立编写的 SFP v1 设备包。

## 支持能力与数据集

- **认证方式**：HTTP Basic Header 认证（不将密码暴露在 URL Query 中），内置 5 RPS 速率限制以符合官方建议。
- **标准能力**：
  - `device.health`：连通性与系统版本探针（`/api/system/status`）
  - `device.status.read`：CPU / 内存 / 磁盘使用率、证书到期时间与网卡端口状态
- **标准数据集（可在「数据检索」中实时查询）**：
  - `audit-logs`（`event/audit`）：设备审计日志（支持时间、账号、IP 条件下推）
  - `scan-vulnerabilities`（`vulnerability`）：漏洞扫描结果（支持 `host_ip` 下推；若设备配置未填 `vuln_task_id`，自动拉取最近 1 个已完成漏扫任务）
  - `scan-baselines`（`baseline`）：配置核查基线结果（未填 `baseline_task_id` 时自动拉取最近 1 个已完成基线任务）
  - `scan-weak-passwords`（`risk/weak_password`）：口令猜测风险（仅输出账号与服务，不输出明文弱口令）
- **原始表单操作**：开放 `/api/task/{vul,baseline,pwd,web}/create`、任务暂停/恢复/停止/删除及各类模板只读查询。

## 明确限制与未暴露接口

- 不支持 `multipart/form-data` 文件上传类接口：`/api/task/create`（上传 `config_xml`）、`/api/template/baseline/create`、`/api/userpwd/create`。
- 不支持二进制流下载类接口：`/api/download_report/...`、`/api/agent/download/...`。
- 安全隐藏凭据类接口：`/api/userpwd/list`、`/api/agent/get_agent_auth`。
- `operation.compose` 组合查询单次子集上限 5,000 条，且默认拉取配置指定任务或最新 1 个已完成任务的结果。
