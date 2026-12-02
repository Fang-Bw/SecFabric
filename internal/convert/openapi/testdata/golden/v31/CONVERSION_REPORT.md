# Conversion report

Converter: openapi

Source operations: 2; converted: 2; coverage: 100.00%; generated cases: 2.

生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.

- 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.
- Operation kinds are inferred from HTTP methods; review all mutation/L2 classifications.
- Source licensing is not inferred; redistribution requires a separate license review.

| Source | Operation | Status | Category | Gap type | Reason |
| --- | --- | --- | --- | --- | --- |
| POST /items | post.items | generated-case |  |  | 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics. |
| POST /items | post.items | converted |  |  | kind inferred: mutation / L2; review required |
| GET /z-health | get.z.health | generated-case |  |  | 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics. |
| GET /z-health | get.z.health | converted |  |  | kind inferred: readonly / L0; review required |

## Readonly dataset candidates — mapping required

- `get.z.health`: add datasets.yaml mapping and offline row assertions.
