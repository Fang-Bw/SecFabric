# Apache Doris 安全数据仓库（SQL 原生连接器）

本能力包通过 SFP v1 原生 `transport: sql`（`dialect: doris`，MySQL Wire Protocol 默认端口 `9030`）以**只读参数化 SQL** 接入 Apache Doris 安全分析数仓，将管理对象、软件资产、安全检测告警与漏洞风险宽表纳入 SecFabric 统一联邦查询目录与 OAPI 数据面。

## 安全与治理特性

- **零字符串拼接防注入**：所有过滤条件均通过 `where[].args` 绑定驱动层安全转义占位符（`?`），编译期强制拒绝 `${...}` SQL 模板插值、多语句分号、SQL 注释及 DDL/DML 写操作。
- **单次流式 `LIMIT N+1` 截断**：执行器自动注入有界 `LIMIT ?` 并流式扫描结果集，避免传统分页接口的多轮网络往返与单设备内存放大。
- **设备级连接池与出站守卫**：按设备指纹隔离 `*sql.DB` 连接池、最大并发信号量与令牌桶速率限制，全部 TCP 连接受 `egress.Policy` 白名单与 SOCKS5 代理约束。

## 支持能力与数据集

| 类型 | 标识 | 物理表 | 说明 |
|---|---|---|---|
| 能力 | `device.health` | `SELECT version()` | 执行探针并返回引擎版本与连通状态 |
| 数据集 | `doris-hosts` (`manage_object`) | `qt_object` | 管理对象宽表检索，支持 `source_id` / `agent_id` / `agent_ip` / `host_name` / `os_type` / `data_type` 下推 |
| 数据集 | `doris-software` (`asset`) | `qt_asset_software` | 软件与组件资产宽表检索，支持 `source_id` / `agent_id` / `agent_ip` / `host_name` / `pkg_name` / `data_type` 下推 |
| 数据集 | `doris-alerts` (`detect`) | `qt_detect` | 安全检测告警宽表检索，支持时间窗口 `last_time` 与 `agent_id` / `agent_ip` / `severity` / `status` / `data_type` 下推 |
| 数据集 | `doris-vulns` (`vul`) | `qt_vul` | 漏洞与弱口令风险宽表检索，支持 `agent_id` / `agent_ip` / `vul_id` / `severity` / `data_type` 下推 |
