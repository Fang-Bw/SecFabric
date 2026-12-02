# tophant-xsiem

Independently authored SFP adapter. Protocol facts: `octobus@fe5f59b:services/tophant__xsiem`. No reference implementation, proto or documentation is included.

All six RPCs have native operations. Device and collector records are log-forward configuration, not endpoint assets. Alert records have no typed field/time contract in the pinned implementation: query/aggregations remain raw, without invented alert event_time.

BatchUpdateAlertStatus changes triage state; it is an unbound mutation because the pinned response does not establish a reversible per-record snapshot. It must not masquerade as a blocking action.

Parity fixtures explicitly bind `xsiemHost` to the recording URL through `reference.endpointBindings`. Synthetic routes cover JWT exchange and each read operation. Reference runtime dependencies are pinned and prepared separately; execution remains offline and network-isolated. No external host is used.

Offline fixtures use synthetic documentation addresses and fake credentials. Where a state dataset is declared, event_time is collection time; only evidenced fields are mapped. Raw mutations cannot be directly invoked through readonly APIs. No real appliance verification is claimed.

Local timestamps without a source timezone are retained in native results but omitted from optional standard TIME fields. No timezone is inferred.

## Recorded batch verification

The final catalog grade is `octobus-request`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.
