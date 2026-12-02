# fofa-network-space-mapper

Independently authored native SFP adapter. Source: `octobus@fe5f59b:services/fofa__network-space-mapper`. Reference files and implementation text are not redistributed.

## Coverage and operation inputs

All 3 reference methods are inventoried. Read interfaces preserve native payloads; normalized state datasets use collection time and do not imply maliciousness. Lookup configuration must be supplied explicitly. `base_url` is the API root used by the listed routes.

- base_url must be the FOFA API root (including /api/v1 when required). Indexed exposure is not a threat verdict.

## Unbound operations

| Operation | Reason |
| --- | --- |
| None | This reference exposes read operations only. |

## Evidence

Offline cases check native HTTP contracts and exact normalized rows where supported. `tests/parity/report.json` records local reference comparison and its honest grade; this is not live-device verification. Fixtures use invented identifiers and fake credentials. No story IOC is preloaded in the mock.

Latest local comparison: `octobus-request`; 3/3 complete request sequences equal. Full-output differences and reference runtime failures remain in the report; the grade applies to the operations used by datasets/capabilities under D31. It does not certify all raw mutation methods.
