# Conversion report

Converter: openapi

Source operations: 3; converted: 2; coverage: 66.67%; generated cases: 2.

生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.

- 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics.
- Operation kinds are inferred from HTTP methods; review all mutation/L2 classifications.
- Source licensing is not inferred; redistribution requires a separate license review.

| Source | Operation | Status | Category | Gap type | Reason |
| --- | --- | --- | --- | --- | --- |
| GET /addresses/{id} | address.get | generated-case |  |  | 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics. |
| GET /addresses/{id} | address.get | converted |  |  | kind inferred: readonly / L0; review required |
| POST /addresses/{id} | address.get.2 | generated-case |  |  | 生成用例只验证请求构造，未验证业务语义。 Generated cases verify request construction only, not business semantics. |
| POST /addresses/{id} | address.get.2 | converted |  |  | kind inferred: mutation / L2; review required |
| POST /unsupported |  | unsupported | auth |  | authentication type "oauth2" is unsupported |

## Readonly dataset candidates — mapping required

- `address.get`: add datasets.yaml mapping and offline row assertions.
