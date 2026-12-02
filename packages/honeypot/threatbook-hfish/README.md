# ThreatBook hfish

Independent Apache-2.0 implementation based on `octobus@fe5f59b:services/threatbook__hfish`. No reference source or fixture text is vendored.

ListAttackAccounts is hidden because upstream returns captured plaintext passwords. Attack IP inventory is current intel; details retain create_time as event occurrence time. No IOC filter is claimed for the attack-IP endpoint.

Configure `base_url`, TLS verification, and secret `api_key`. The independent mock requires the credential supplied by its host. IOC lookups use `ioc_value eq` pushdown; inventory datasets only declare supported filters. State datasets use collection time (`event_time: now`).

Run `bin/secfabric pkg validate packages/honeypot/threatbook-hfish` and `bin/secfabric pkg test packages/honeypot/threatbook-hfish`. Parity fixtures cover every mapped operation; `tests/parity/report.json` records real runtime comparison, including any output projection differences. No real vendor device was contacted.

## Unbound and unavailable methods

| Method | Disposition |
|---|---|
| ListAttackAccounts | Hidden: plaintext captured credentials. |

Timezone-less vendor dates require the device UTC offset in `time_offset` (default `+08:00`, configurable). RFC3339 dates preserve their explicit timezone. The dataset keeps occurrence time for details and collection time for current IP intelligence.

## Verification

`octobus-request`: All mapped HTTP requests matched the pinned runtime. Output projections remain explicitly different. See the recorded case differences for the retained upstream envelopes, protobuf wrappers, camelCase/int64 projections and JSON-string packaging. This does not establish real-device verification.
