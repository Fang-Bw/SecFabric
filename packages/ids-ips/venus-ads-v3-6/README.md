# venus-ads-v3-6

Independently authored SFP adapter. Protocol facts: `octobus@fe5f59b:services/venus__ads_v3-6`. No reference implementation, proto or documentation is included.

Both RPCs represented with session login and bearer authentication. BlockIP acknowledgment is explicitly irreversible L2; no read-back or TTL guarantee. RemoveBlockedIP remains unbound because existing entry ownership cannot be established. No target addresses are preloaded in the mock.

Reference opens and closes a session for each RPC; SFP connector caches the session and logs out on executor close. Parity records any lifecycle differences; it does not treat those sequences as automatically equal.

There is no readonly health endpoint in this source. Probe deliberately has no required mutation input, so health checks fail validation before any request. A successful mutation must never be used as a health probe.

Offline fixtures use synthetic documentation addresses and fake credentials. Where a state dataset is declared, event_time is collection time; only evidenced fields are mapped. Raw mutations cannot be directly invoked through readonly APIs. No real appliance verification is claimed.

## Recorded batch verification

The final catalog grade is `octobus-impl`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.
