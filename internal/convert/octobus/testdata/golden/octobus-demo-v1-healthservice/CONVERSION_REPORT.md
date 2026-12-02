# Conversion report

Converter: octobus

Source operations: 1; converted: 1; coverage: 100.00%; generated cases: 1.

生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.

- 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.
- 仅限本地使用，不得随 secfabric 分发。 Local use only; do not distribute with secfabric.
- RPC kind is inferred from documented method prefixes; review mutation/L2 classifications.

| Source | Operation | Status | Category | Gap type | Reason |
| --- | --- | --- | --- | --- | --- |
| POST /capsets/demo/connect/example/demo.v1.HealthService/GetStatus | health.status | generated-case |  |  | 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics. |
| POST /capsets/demo/connect/example/demo.v1.HealthService/GetStatus | health.status | converted |  |  | kind inferred: readonly / L0; review required |

## Readonly dataset candidates — mapping required

- `health.status`: add datasets.yaml mapping and offline row assertions.
