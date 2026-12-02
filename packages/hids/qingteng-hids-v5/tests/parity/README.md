# 本地参考比对

固定参考 `fe5f59b`，全部 15 方法及 2 个过滤用例实际运行。参考使用登记的 Go 1.26.2，执行器使用 Go 1.24.4，`referenceUnchanged=true`。17 个用例都是 different，命令返回非零；所有语义差异只在输出，没有请求差异。`allMappedOperationsEqual=false`，保持 `octobus-impl`。

参考 RPC 除重命名、扁平化字段外，还添加类型化对象、完整 raw envelope、protobuf Value 对象和 rawBody。本包的数据操作保留完整原生 JSON，并独立从原生记录归一数据集。这是输出表示不同，不是认定参考丢失了 v5 原始业务数据；没有为晋级添加大范围输出删除规则。

| 操作 | 输出表示差异 |
| --- | --- |
| hosts.list / host.get | 参考 hosts/host 类型化对象、camelCase 字段及 raw 包装；本包保留 data 列表或主机对象与原始 os/group 结构 |
| agents.list | 参考 agents 与 raw 包装；本包保留 data 列表与原始字段 |
| hosts.count / agents.count | 参考 int64 total 在 RPC JSON 中为字符串，另有 raw；本包保持原生整数 total |
| detections.list / detection.get | 参考扁平化 base_info/detail_info 并转换字段名；本包逐条保留 detections 内完整嵌套对象 |
| response.results / response.history / response.infos | 参考以 results/history/infos 命名、转换字段并增加 raw；本包保留 data 列表、整数 total 与原始字段 |
| baselines.list / baseline.get | 参考 baselines/baseline 包装及字段转换；本包保留 data 列表或原生模板对象 |
| baseline.tasks / baseline.status | 参考 tasks/statuses 包装；本包保留 baseline_task/task_status 的原始结构 |
| baseline.results | 参考逐字段转换并添加每条 rawJson 与整体 raw；本包保留 results 内全部原生字段，包括 code/flag 原值 |

过滤附加用例覆盖检测 host_ip/hostname，以及基线结果 agent_ids/flag（含数值 0）。没有业务字段掩码或输出归一规则。测试请求与响应均为独立编写的虚构数据。不宣称真机兼容。

## R13h rerun

Reference runtime dependencies are explicitly pinned and prepared in a dedicated npm cache. RPC inputs use the imported proto3 descriptor; custom recorder bindings are explicit. The recorded result includes all request and output differences and does not claim appliance verification.
