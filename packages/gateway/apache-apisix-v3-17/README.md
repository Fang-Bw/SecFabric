# Apache APISIX 3.17

Native SFP authored independently from interface facts at `octobus@fe5f59b:services/apache__apisix_3-17`. No upstream source, protobuf or fixtures are included.

8 HTTP operations; 2 current-state configuration datasets. All readonly interfaces are confirmed. Collection time is `event_time`; source dates remain in attributes.

Use `tests/smoke.json` for the matching local simulator. Fake credentials are test-only. Run `secfabric pkg validate` and `secfabric pkg test` on this directory.

The isolated reference run established `octobus-request`: all mapped request sequences match; response projection differences remain in `tests/parity/report.json`. A passing offline fixture does not establish vendor compatibility. Generic writes remain unbound when they can change routing, credentials, DNS, or protection. See the B5 gateway report for method and parameter limitations.

The pinned service provides route/upstream CRUD only. There is no evidenced IP-restriction plugin schema, so no block-IP capability is fabricated. Unbound writes only accept secfabric-prefixed identifiers.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.
