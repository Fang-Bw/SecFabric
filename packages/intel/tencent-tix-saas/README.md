# tencent-tix-saas

Independently authored native SFP adapter. Source: `octobus@fe5f59b:services/tencent__tix-saas`. Reference files and implementation text are not redistributed.

## Coverage and operation inputs

All 3 reference methods are inventoried. Read interfaces preserve native payloads; normalized state datasets use collection time and do not imply maliciousness. Lookup configuration must be supplied explicitly. `base_url` is the API root used by the listed routes.

- QueryIOC accepts a required explicit type; file hash type must be chosen explicitly. Tencent response is opaque except result; no dataset is claimed from a mock-only echo field.

## Unbound operations

| Operation | Reason |
| --- | --- |
| None | This reference exposes read operations only. |

## Evidence

Offline cases check native HTTP contracts and exact normalized rows where supported. `tests/parity/report.json` records local reference comparison and its honest grade; this is not live-device verification. Fixtures use invented identifiers and fake credentials. No story IOC is preloaded in the mock.

The native route is `/api/v3/ti` relative to the configured origin. Full-endpoint rewriting in the current parity recorder loses that suffix, so the report retains a request-path difference and this package remains `octobus-impl`. File hash types are restricted to md5/sha1/sha256; ingress lookup is restricted to IP.

Latest local comparison: `octobus-impl`; 0/3 complete request sequences equal. Full-output differences and reference runtime failures remain in the report; the grade applies to the operations used by datasets/capabilities under D31. It does not certify all raw mutation methods.
