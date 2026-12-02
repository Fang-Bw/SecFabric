# nsfocus-ids-v5-6-r10-f02

Independently authored SFP adapter. Protocol facts: `octobus@fe5f59b:services/nsfocus__ids_v5-6-r10-f02`. No reference implementation, proto or documentation is included.

Confirmed single HTML endpoint, browser Cookie authentication and required AJAX/Referer headers. Raw HTML is supported by the existing executor and is preserved; no typed dataset is claimed because SFP has no HTML parser. Login pages lacking mytable are rejected.

The reference parses rows into event records. This package intentionally exposes the observed native HTML, not invented JSON rows. Proposed standard extension: bounded HTML-table extraction, separately reviewed.

Offline fixtures use synthetic documentation addresses and fake credentials. Where a state dataset is declared, event_time is collection time; only evidenced fields are mapped. Raw mutations cannot be directly invoked through readonly APIs. No real appliance verification is claimed.

## Recorded batch verification

The final catalog grade is `octobus-impl`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.
