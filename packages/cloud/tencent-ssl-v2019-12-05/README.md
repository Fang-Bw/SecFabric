# Tencent SSL 2019-12-05

Native SFP authored independently from interface facts at `octobus@fe5f59b:services/tencent__ssl`. No upstream source, protobuf or fixtures are included.

2 HTTP operations; 1 current-state configuration datasets. All readonly interfaces are confirmed. Collection time is `event_time`; source dates remain in attributes.

Use `tests/smoke.json` for the matching local simulator. Fake credentials are test-only. Run `secfabric pkg validate` and `secfabric pkg test` on this directory.

The isolated reference run establishes `octobus-request`; native output and RPC projection differences remain explicit. A passing offline fixture does not establish vendor compatibility. Generic writes remain unbound when they can change routing, credentials, DNS, or protection. See the B5 gateway report for method and parameter limitations.

TC3 signing is independently verified against actual bytes by the Go mock, including tampering rejection. The parity profile uses the existing TC3 recomputation rule: both signatures are independently verified against their transmitted body bytes, host, signed headers and credential scope before volatile signing fields are compared. Both cases retain successful signature proofs; no authentication field is ignored. Certificate detail output excludes unexpected private-key fields.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.
