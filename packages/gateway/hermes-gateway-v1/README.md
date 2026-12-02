# Hermes GATEWAY v1

Native SFP authored independently from interface facts at `octobus@fe5f59b:services/hermes__gateway`. No upstream source, protobuf or fixtures are included.

2 HTTP operations; 0 current-state configuration datasets. All readonly interfaces are confirmed. Collection time is `event_time`; source dates remain in attributes.

Use `tests/smoke.json` for the matching local simulator. Fake credentials are test-only. Run `secfabric pkg validate` and `secfabric pkg test` on this directory.

The isolated reference run established `octobus-request`: all mapped request sequences match; response projection differences remain in `tests/parity/report.json`. A passing offline fixture does not establish vendor compatibility. Generic writes remain unbound when they can change routing, credentials, DNS, or protection. See the B5 gateway report for method and parameter limitations.

Only fixed /health and /webhook HTTP endpoints with X-API-KEY are expressed. The 30 CLI/SSH methods are blocked and listed individually in tests/unsupported-methods.json. Custom path/header/HMAC modes are not claimed. The generic webhook write remains unbound.
