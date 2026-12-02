# chaitin-cosmos

Native SFP adapter; optional installation; Apache-2.0. Interface facts: `octobus@fe5f59b:services/chaitin__cosmos`. Verification: `octobus-request`. See `tests/parity/report.json` for the local reference result; output differences are retained. Offline tests are not device verification.

LogInfo/LogList preserve version-variable raw records. The pinned evidence has no stable record occurrence timestamp, so no alert/event dataset is invented. Aggregation buckets identify start_time but not window_end, so no metric dataset is fabricated. The JSON-RPC envelope and lowercase bearer authorization are preserved.

Configure `base_url` and the credentials described in `connector.yaml`. Use `tests/smoke.json` for the loopback simulator; `$credential` is the temporary credential printed by the mock CLI. Production TLS verification defaults to enabled. Fake fixture credentials must be replaced for an actual device.

| Operation | Classification | Binding / dataset |
|---|---|---|
| `logs.info` | raw | Unbound raw operation |
| `logs.list` | raw | Unbound raw operation |
| `logs.aggregate` | raw | Unbound raw operation |

All operations retain upstream response JSON. State datasets use collection time under D32. This package does not claim live-device verification or guarded write capability support. Run `secfabric pkg validate <package-dir>` and `secfabric pkg test <package-dir>` before installation.

## Product version evidence

The pinned reference does not identify a product or firmware version. The catalog value `unspecified (reference)` records that evidence gap; it does not assert compatibility with every release.
