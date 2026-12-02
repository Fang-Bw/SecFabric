# chaitin-dsensor-vds-s-h-40-25-07-001

Independently authored native SFP adapter. Source: `octobus@fe5f59b:services/chaitin__dsensor_ds-s_h_40-25.07.001`. Reference files and implementation text are not redistributed.

## Coverage and operation inputs

All 25 reference methods are inventoried. Read interfaces preserve native payloads; normalized state datasets use collection time and do not imply maliciousness. Lookup configuration must be supplied explicitly. `base_url` is the API root used by the listed routes.

- The pinned response exposes arbitrary JSON data without documented event/alarm record fields. These interfaces remain raw; no timestamps, severity or alert rows are invented. All 11 configuration/maintenance mutations are unbound because no managed security-response lifecycle is proven.

## Unbound operations

| Operation | Reason |
| --- | --- |
| `query_dsensor_agent_delete` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `query_dsensor_agent_upgrade` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `query_dsensor_agent_change_type` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `query_dsensor_agent_clear_service` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `query_dsensor_agent_portmap_update` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `query_dsensor_agent_scan_update` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `query_dsensor_honeynet_create` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `query_dsensor_honeypot_create` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `query_dsensor_honeypot_delete` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `query_dsensor_honeypot_reset` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |
| `query_dsensor_honeypot_upgrade` | Configuration, inventory or maintenance mutation; no proven managed security-response lifecycle. Direct governed write binding is intentionally absent. |

## Evidence

Offline cases check native HTTP contracts and exact normalized rows where supported. `tests/parity/report.json` records local reference comparison and its honest grade; this is not live-device verification. Fixtures use invented identifiers and fake credentials. No story IOC is preloaded in the mock.

R13h executes all 25 reference RPCs with a safe imported service ID. Most POST/DELETE requests still contain reference protobuf runtime metadata (`$type_name` and Value wrappers) absent from native device requests; those differences remain visible. The honeynet GET now omits its body. No runtime metadata is copied into the native adapter to manufacture parity.

Latest local comparison: `octobus-impl`; 2/25 complete request sequences equal. Full-output differences and reference runtime failures remain in the report; the grade applies to the operations used by datasets/capabilities under D31. It does not certify all raw mutation methods.
