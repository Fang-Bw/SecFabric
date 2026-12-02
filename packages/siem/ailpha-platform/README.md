# ailpha-platform

Native SFP adapter; optional installation; Apache-2.0. Interface facts: `octobus@fe5f59b:services/ailpha__platform`. Verification: `octobus-impl`. See `tests/parity/report.json` for the local reference result; output differences are retained. Offline tests are not device verification.

Merged alarm records expose no occurrence timestamp in the pinned evidence and remain raw operations; no event time is invented. Linkage strategies form a current configuration dataset. UpdateMergeAlarmStatus, BlockIp and UnblockIp are unbound: ownership and reliable verify/rollback are unavailable; BlockIp uses POST accessIp and its actual enforcement semantics require additional evidence. Strategy mutation IDs are limited to one ID, avoiding a comma-path encoding mismatch.

Configure `base_url` and the credentials described in `connector.yaml`. Use `tests/smoke.json` for the loopback simulator; `$credential` is the temporary credential printed by the mock CLI. Production TLS verification defaults to enabled. Fake fixture credentials must be replaced for an actual device.

| Operation | Classification | Binding / dataset |
|---|---|---|
| `alarms.list` | raw | Unbound raw operation |
| `alarm.detail` | raw | Unbound raw operation |
| `alarm.status.update` | raw | Unbound raw operation |
| `strategies.list` | config | config-linkage-strategies |
| `ip.block` | raw | Unbound raw operation |
| `ip.unblock` | raw | Unbound raw operation |

All operations retain upstream response JSON. State datasets use collection time under D32. This package does not claim live-device verification or guarded write capability support. Run `secfabric pkg validate <package-dir>` and `secfabric pkg test <package-dir>` before installation.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.

## Product version evidence

The pinned reference does not identify a product or firmware version. The catalog value `unspecified (reference)` records that evidence gap; it does not assert compatibility with every release.
