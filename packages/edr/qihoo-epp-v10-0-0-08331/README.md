# qihoo-epp-v10-0-0-08331

Independently authored SFP adapter. Protocol facts: `octobus@fe5f59b:services/360__360-epp_v10-0-0-08331`. No reference implementation, proto or documentation is included.

All seven readonly RPC business requests are represented. Provision an existing browser Cookie in the secret field api_key; automatic browser login also requires an RSA credential exchange that this package does not implement. R13g supports the form request encoding, but does not supply that RSA login flow. Expired sessions fail; no insecure fallback.

Terminal assets use current collection time with last_online_time mapped to last_seen; alerts retain created_time occurrence semantics. Native records and unspecified statistics remain available as raw output. Package metadata uses vendor qihoo for valid identifiers; catalog shows 360.

Offline fixtures use synthetic documentation addresses and fake credentials. Where a state dataset is declared, event_time is collection time; only evidenced fields are mapped. Raw mutations cannot be directly invoked through readonly APIs. No real appliance verification is claimed.

Local timestamps without a source timezone are retained in native results but omitted from optional standard TIME fields. No timezone is inferred.

For alerts, set `timestamp_offset` to the appliance local offset, for example `+08:00` only when confirmed. RFC3339 timestamps already carry their offset. Missing offset for a local timestamp produces a mapping error rather than inventing event time.

## Recorded batch verification

The final catalog grade is `octobus-impl`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.

## Alert severity evidence

`alert-endpoint` keeps `severity` empty. The existing `alarms.list` operation
proves a string-valued `severity` query parameter, but does not establish a
response field or its enumerated meanings. The existing offline fixtures and
`tests/parity/alarms.list.json` provide no response-level evidence; authentication
parity for this operation is unavailable. A query parameter alone is not a
severity mapping contract.

| Available evidence | Standard severity |
| --- | --- |
| No evidenced response field / enum | Empty |

The [official EPP product page](https://b.360.net/product-center/Endpoint-Security/end-safe-system)
is product context, not an API field specification. No public specification for
this version's `/alarmcenter/getloglist` severity response was found in this
review. This is an evidence gap, not a claim that the vendor has no severity.
Severity-based dispatch rules do not match these rows; use rule names or alert
types until the response field and values are confirmed. Mock records therefore
do not invent a grade. Existing alert dataset cases in `tests/cases/main.yaml`
verify normalized rows without an invented severity.
