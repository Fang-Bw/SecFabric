# qianxin-hunter-public

Independently authored native SFP adapter. Source: `octobus@fe5f59b:services/qianxin__hunter_public`. Reference files and implementation text are not redistributed.

## Coverage and operation inputs

All 3 reference methods are inventoried in 4 operations (BatchSearch has separate form and upload branches). Read interfaces preserve native payloads; normalized state datasets use collection time and do not imply maliciousness. Lookup configuration must be supplied explicitly. `base_url` is the API root used by the listed routes.

- Hunter results describe observed Internet assets, not a maliciousness verdict. intel records therefore omit reputation and confidence. Querying consumes provider quota.

## Unbound operations

| Operation | Reason |
| --- | --- |
| `batch.search` | Callable form-urlencoded search task; quota-consuming L2 mutation, no response-control binding or rollback. |
| `batch.upload` / `BatchSearch(file_content)` | Multipart upload branch remains a hidden placeholder; `file_content` is rejected before network I/O. Source: `octobus@fe5f59b:services/qianxin__hunter_public#BatchSearch`. |

## Evidence

Offline cases check native HTTP contracts and exact normalized rows where supported. `tests/parity/report.json` records local reference comparison and its honest grade; this is not live-device verification. Fixtures use invented identifiers and fake credentials. No story IOC is preloaded in the mock.

The public service serializes requests with a two-second minimum interval (0.5 requests/second, burst one). BatchSearch accepts a required `search` expression and optional `end_time`, `is_web`, `status_code`, `fields`, `search_type`, and positive `assets_limit`. It trims outer whitespace in search and optional string fields, omits empty optional fields, and sends a base64url search in a form body, with the API key in the query. `start_time` belongs to the unsupported file-upload branch. The parity fixture explicitly binds `api_base` to its local recorder.

Latest local comparison: `octobus-request`; 2/4 complete request sequences equal. Full-output differences and reference runtime failures remain in the report; the grade applies to the operations used by datasets/capabilities under D31. It does not certify all raw mutation methods.

The form case retains a request-body difference because the recorder compares form text in transmitted key order. The decoded form fields agree, but no shared comparison rule is added here and the case is not claimed as passed. The package request grade covers mapped reads only.
