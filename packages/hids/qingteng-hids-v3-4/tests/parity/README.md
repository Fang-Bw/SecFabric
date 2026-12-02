# 本地参考比对

固定参考 `fe5f59b`，全部 4 个方法实际运行。`report.json` 记录参考 Go 1.26.2、执行器 Go 1.24.4、`referenceUnchanged=true`。结果为 1 passed、3 different，命令返回非零；所有语义差异只在输出，没有请求差异。保持 `octobus-impl`。

| 操作 | 输出差异与处理 |
| --- | --- |
| session.login | 双方只提供 HTTP 状态；精确补足 proto3 空 rawBody 默认值后通过，不输出会话凭据 |
| hosts.query | 参考丢弃整个上游正文，仅返回 httpStatus；本包保留 total/rows，以事实资产字段形成数据集。参考输出信息丢失，保留差异 |
| isolation.create | 参考丢弃 code/direction/remark/agentIds；本包保留原生任务接受响应。没有把响应冒充隔离状态 |
| isolation.delete | 参考丢弃 code/removed/agentIds；本包保留原生接受响应。没有反向推断既有隔离状态 |

`qingteng-sha1` 规则对双方各自的实际请求字节独立验签，验证 comId、Bearer 身份、timestamp 和 SHA1。只在验证成功后归一签名与时间戳；正文和业务参数继续比较。证据包含签名证明。除精确的登录空字符串默认值外，没有输出移除或结构掩码。

原生请求使用固定字段事实，未复制参考源文件、proto 或文字。不宣称真机兼容。

## R13h rerun

Reference runtime dependencies are explicitly pinned and prepared in a dedicated npm cache. RPC inputs use the imported proto3 descriptor; custom recorder bindings are explicit. The recorded result includes all request and output differences and does not claim appliance verification.
isolation.create still differs in transmitted ipList / portList presence (empty arrays versus absent fields); signature recomputation correctly refuses to hide that body difference.
