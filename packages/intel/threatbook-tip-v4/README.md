# ThreatBook tip-v4

Independent Apache-2.0 implementation based on `octobus@fe5f59b:services/threatbook__tip_v4`. No reference source or fixture text is vendored.



Configure `base_url`, TLS verification, and secret `api_key`. The independent mock requires the credential supplied by its host. IOC lookups use `ioc_value eq` pushdown; inventory datasets only declare supported filters. State datasets use collection time (`event_time: now`).

Run `bin/secfabric pkg validate packages/intel/threatbook-tip-v4` and `bin/secfabric pkg test packages/intel/threatbook-tip-v4`. Parity fixtures cover every mapped operation; `tests/parity/report.json` records real runtime comparison, including any output projection differences. No real vendor device was contacted.

## Unbound and unavailable methods

| Method | Disposition |
|---|---|
| None | All read methods have confirmed mappings. |

## Verification

`octobus-request`: All mapped HTTP requests matched the pinned runtime. Output projections remain explicitly different. See the recorded case differences for the retained upstream envelopes, protobuf wrappers, camelCase/int64 projections and JSON-string packaging. This does not establish real-device verification.

Unlike the reference HTTP-success projection, nonzero business response codes fail explicitly with `SF_UPSTREAM_ERROR`; malformed data is not treated as a successful intelligence lookup.
