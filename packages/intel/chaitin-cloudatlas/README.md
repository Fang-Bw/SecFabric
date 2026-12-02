# chaitin-cloudatlas

Independently authored native SFP adapter. Source: `octobus@fe5f59b:services/chaitin__cloudatlas`. Reference files and implementation text are not redistributed.

## Coverage and operation inputs

All 52 reference methods are inventoried. Read interfaces preserve native payloads; normalized state datasets use collection time and do not imply maliciousness. Lookup configuration must be supplied explicitly. `base_url` is the API root used by the listed routes.

- CreateTaskSchedule accepts flattened native task settings through the body schema. Immediate task execution is not bundled into schedule creation; no governed write binding is exposed.
- CreateTaskInstance accepts flattened native task settings through the body schema. Immediate task execution is not bundled into schedule creation; no governed write binding is exposed.

## Unbound operations

| Operation | Reason |
| --- | --- |
| `batch.create.enterprise.subjects` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `batch.delete.enterprise.subjects` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `batch.create.keywords` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `batch.create.seed.domains` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `batch.create.root.domains` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `batch.create.ips` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `batch.create.monitoring.rules` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `batch.update.seeds` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `batch.update.asset.status` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `batch.delete.assets` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `batch.update.vuln.status` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `create.task.schedule` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `create.task.instance` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |

## Evidence

Offline cases check native HTTP contracts and exact normalized rows where supported. `tests/parity/report.json` records local reference comparison and its honest grade; this is not live-device verification. Fixtures use invented identifiers and fake credentials. No story IOC is preloaded in the mock.

Detail lookups and tag/business-unit options use separate raw operations with the same factual source method, so list and detail URL shapes remain explicit.

Latest local comparison: `octobus-request`; 38/60 complete request sequences equal. Full-output differences and reference runtime failures remain in the report; the grade applies to the operations used by datasets/capabilities under D31. It does not certify all raw mutation methods.


## R13h reference limitations

The pinned reference has seven BigInt serialization failures and four RPC calls
whose camelCase-decoded fields are read only under snake_case names. Six list
calls receive a default `pk=0` inside the reference runtime and take detail or
product branches; fixtures record both paths without equating them. The two
`list.business.units.options` / `list.tags.options` branches exist in the HTTP
implementation but have no selecting field in the RPC descriptor, so their
reference cases are explicitly unavailable. Native HTTP offline coverage is
retained. These are not missing SFP inputs and are not repaired by editing the
reference or adding masks.
