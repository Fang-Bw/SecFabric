# elastic-kibana-v7-10-0

Native SFP adapter; optional installation; Apache-2.0. Interface facts: `octobus@fe5f59b:services/elastic__kibana_7-10-0`. Verification: `octobus-impl`. See `tests/parity/report.json` for the local reference result; output differences are retained. Offline tests are not device verification.

Saved-object operations support the default space. Named-space paths require an independently configured package profile and are rejected by this profile. ExportSavedObjects is hidden because its NDJSON result is incompatible with the current JSON decoder. Metadata reads use Basic authentication and the required XSRF header.

Configure `base_url` and the credentials described in `connector.yaml`. Use `tests/smoke.json` for the loopback simulator; `$credential` is the temporary credential printed by the mock CLI. Production TLS verification defaults to enabled. Fake fixture credentials must be replaced for an actual device.

| Operation | Classification | Binding / dataset |
|---|---|---|
| `status.read` | device-status | device.status.read |
| `spaces.list` | raw | Unbound raw operation |
| `space.get` | raw | Unbound raw operation |
| `objects.find` | config | config-saved-objects |
| `object.get` | raw | Unbound raw operation |
| `objects.bulk_get` | raw | Unbound raw operation |
| `objects.export` | hidden | Unbound raw operation |

All operations retain upstream response JSON. State datasets use collection time under D32. This package does not claim live-device verification or guarded write capability support. Run `secfabric pkg validate <package-dir>` and `secfabric pkg test <package-dir>` before installation.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.
