# Conversion report

Converter: octobus

Source operations: 3; converted: 3; coverage: 100.00%; generated cases: 3.

生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.

- 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.
- 仅限本地使用，不得随 secfabric 分发。 Local use only; do not distribute with secfabric.
- RPC kind is inferred from documented method prefixes; review mutation/L2 classifications.

| Source | Operation | Status | Category | Gap type | Reason |
| --- | --- | --- | --- | --- | --- |
| POST /capsets/demo/connect/example/demo.v1.BlocklistService/Add | blocklist.add | generated-case |  |  | 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics. |
| POST /capsets/demo/connect/example/demo.v1.BlocklistService/Add | blocklist.add | converted |  |  | kind inferred: mutation / L2; review required |
| POST /capsets/demo/connect/example/demo.v1.BlocklistService/List | blocklist.list | generated-case |  |  | 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics. |
| POST /capsets/demo/connect/example/demo.v1.BlocklistService/List | blocklist.list | converted |  |  | kind inferred: readonly / L0; review required |
| POST /capsets/demo/connect/example/demo.v1.BlocklistService/Remove | blocklist.remove | generated-case |  |  | 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics. |
| POST /capsets/demo/connect/example/demo.v1.BlocklistService/Remove | blocklist.remove | converted |  |  | kind inferred: mutation / L2; review required |

## Readonly dataset candidates — mapping required

- `blocklist.list`: add datasets.yaml mapping and offline row assertions.
