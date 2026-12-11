# Apache Doris 安全数据仓库（SQL 原生连接器）

本能力包通过 SFP v1 原生 `transport: sql`（`dialect: doris`，MySQL Wire Protocol 默认端口 `9030`）以**只读参数化 SQL** 接入 Apache Doris 安全分析数仓，将管理对象、软件资产、安全检测告警与漏洞风险宽表纳入 SecFabric 统一联邦查询目录与 OAPI 数据面。

## 安全与治理特性

- **零字符串拼接防注入**：所有过滤条件均通过 `where[].args` 绑定驱动层安全转义占位符（`?`），编译期强制拒绝 `${...}` SQL 模板插值、多语句分号、SQL 注释及 DDL/DML 写操作。
- **单次流式 `LIMIT N+1` 截断**：执行器自动注入有界 `LIMIT ?` 并流式扫描结果集，对超过 256 KiB 的单列超长文本安全截断并标记 `truncated=true`。
- **受控表名映射（`sql.identifiers`）**：支持在设备连接器配置 `table_manage_object`、`table_asset`、`table_detect`、`table_vul`、`table_events` 覆盖默认表名，直接适配现场多库多表而无需库内新建视图。
- **设备级连接池与出站守卫**：按设备指纹隔离 `*sql.DB` 连接池、服务端 `query_timeout` 超时护栏、1 分钟空闲连接回收与令牌桶速率限制，全部 TCP 连接受 `egress.Policy` 白名单约束。

## 支持能力与数据集

| 类型 | 标识 | 默认物理表 | 说明 |
|---|---|---|---|
| 能力 | `device.health` | `SELECT version()` | 执行探针并返回引擎版本与连通状态 |
| 数据集 | `doris-hosts` (`manage_object`) | `qt_object` | 管理对象宽表检索，支持 `source_id` / `agent_id` / `agent_ip` / `host_name` / `os_type` / `data_type` 下推 |
| 数据集 | `doris-software` (`asset`) | `qt_asset_software` | 软件与组件资产宽表检索，支持 `source_id` / `agent_id` / `agent_ip` / `host_name` / `pkg_name` / `data_type` 下推 |
| 数据集 | `doris-alerts` (`detect`) | `qt_detect` | 安全检测告警宽表检索，强制时间窗下推（上限 `168h`）及 `agent_id` / `agent_ip` / `severity` / `status` / `data_type` 下推 |
| 数据集 | `doris-vulns` (`vul`) | `qt_vul` | 漏洞与弱口令风险宽表检索，支持 `agent_id` / `agent_ip` / `vul_id` / `severity` / `data_type` 下推 |
| 数据集 | `doris-events` (`event`) | `qt_event` | 统一事件日志宽表检索，强制时间窗下推（上限 `168h`）及 `host_ip` / `host_name` / `pname` / `src_ip` / `dst_ip` / `data_type` 下推 |
