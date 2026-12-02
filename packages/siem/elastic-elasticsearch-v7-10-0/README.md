# elastic-elasticsearch-v7-10-0

Native SFP adapter; optional installation; Apache-2.0. Interface facts: `octobus@fe5f59b:services/elastic__elasticsearch_7-10-0`. Verification: `octobus-request`. See `tests/parity/report.json` for the local reference result; output differences are retained. Offline tests are not device verification.

SearchDocuments preserves arbitrary source JSON as a raw operation because arbitrary indices provide no stable event schema. GetIndex/SearchDocuments accept one literal index; wildcard/comma expressions and the optional ListIndices path filter are not exposed, avoiding incorrect escaped path segments. Nodes remain a raw list; they are not misrepresented as a single machine.

Configure `base_url` and the credentials described in `connector.yaml`. Use `tests/smoke.json` for the loopback simulator; `$credential` is the temporary credential printed by the mock CLI. Production TLS verification defaults to enabled. Fake fixture credentials must be replaced for an actual device.

| Operation | Classification | Binding / dataset |
|---|---|---|
| `cluster.health` | raw | Unbound raw operation |
| `indices.list` | config | config-indices |
| `index.get` | raw | Unbound raw operation |
| `documents.search` | raw | Unbound raw operation |
| `nodes.list` | raw | Unbound raw operation |

All operations retain upstream response JSON. State datasets use collection time under D32. This package does not claim live-device verification or guarded write capability support. Run `secfabric pkg validate <package-dir>` and `secfabric pkg test <package-dir>` before installation.
