# das-apt

Independently authored SFP adapter. Protocol facts: `octobus@fe5f59b:services/das__apt`. No reference implementation, proto or documentation is included.

POST asset inventory uses apikey header and offset/limit body pagination. GetAsset performs a bounded exact-IP lookup. No mutation API is present in the pinned service.

Reference output renames and projects fields; SFP retains vendor objects. Request and output evidence are reported separately by parity.

Offline fixtures use synthetic documentation addresses and fake credentials. Where a state dataset is declared, event_time is collection time; only evidenced fields are mapped. Raw mutations cannot be directly invoked through readonly APIs. No real appliance verification is claimed.

Local timestamps without a source timezone are retained in native results but omitted from optional standard TIME fields. No timezone is inferred.

## Recorded batch verification

The final catalog grade is `octobus-request`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.
