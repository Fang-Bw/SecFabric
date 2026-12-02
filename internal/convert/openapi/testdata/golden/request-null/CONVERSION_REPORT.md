# Conversion report

Converter: openapi

Source operations: 2; converted: 1; coverage: 50.00%; generated cases: 1.

生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.

- 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.
- Operation kinds are inferred from HTTP methods; review all mutation/L2 classifications.
- Source licensing is not inferred; redistribution requires a separate license review.

| Source | Operation | Status | Category | Gap type | Reason |
| --- | --- | --- | --- | --- | --- |
| GET /health | get.health | generated-case |  |  | 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics. |
| GET /health | get.health | converted |  |  | kind inferred: readonly / L0; review required |
| POST /null |  | unsupported | body |  | JSON null body cannot be distinguished from an absent HTTP body by the SFP v1 executor |

## Readonly dataset candidates — mapping required

- `get.health`: add datasets.yaml mapping and offline row assertions.
