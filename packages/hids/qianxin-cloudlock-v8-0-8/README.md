# qianxin-cloudlock-v8-0-8

Independently authored SFP adapter. Protocol facts: `octobus@fe5f59b:services/qianxin__cloudlock_v8-0-8`. No reference implementation, proto or documentation is included.

Uses the existing web token; token rotation remains an operator action. Native headers include menuCode 5101, Origin and Referer. Page numbers begin at 1. Fields id/machineName/ipv4/operationSystem/onlineStatus are evidenced by the pinned upstream fixture; no unstated host facts are mapped.

Offline fixtures use synthetic documentation addresses and fake credentials. Where a state dataset is declared, event_time is collection time; only evidenced fields are mapped. Raw mutations cannot be directly invoked through readonly APIs. No real appliance verification is claimed.

## Recorded batch verification

The final catalog grade is `octobus-impl`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.
