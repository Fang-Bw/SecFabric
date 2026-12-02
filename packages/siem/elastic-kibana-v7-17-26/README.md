# elastic-kibana-v7-17-26

Native SFP adapter; optional installation; Apache-2.0. Interface facts: `octobus@fe5f59b:services/elastic__kibana_7-17-26`. Verification: `octobus-request`. See `tests/parity/report.json` for the local reference result; output differences are retained. Offline tests are not device verification.

Saved-object and rule reads support the default space. Named spaces are rejected by this profile. CallKibanaAPI is hidden because it can send arbitrary mutations; no generic API access capability is bound. The reference intentionally discards HTTP bodies; the native adapter preserves upstream JSON, so output differences remain explicit.

Configure `base_url` and the credentials described in `connector.yaml`. Use `tests/smoke.json` for the loopback simulator; `$credential` is the temporary credential printed by the mock CLI. Production TLS verification defaults to enabled. Fake fixture credentials must be replaced for an actual device.

| Operation | Classification | Binding / dataset |
|---|---|---|
| `status.read` | device-status | device.status.read |
| `objects.find` | config | config-saved-objects |
| `dashboards.list` | raw | Unbound raw operation |
| `rules.find` | raw | Unbound raw operation |
| `api.call` | hidden | Unbound raw operation |

All operations retain upstream response JSON. State datasets use collection time under D32. This package does not claim live-device verification or guarded write capability support. Run `secfabric pkg validate <package-dir>` and `secfabric pkg test <package-dir>` before installation.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.
