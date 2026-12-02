# Ctyun ACCESSONE v2

Native SFP authored independently from interface facts at `octobus@fe5f59b:services/ctyun__accessone`. No upstream source, protobuf or fixtures are included.

10 HTTP operations; 2 current-state configuration datasets. All readonly interfaces are confirmed. Collection time is `event_time`; source dates remain in attributes.

Use `tests/smoke.json` for the matching local simulator. Fake credentials are test-only. Run `secfabric pkg validate` and `secfabric pkg test` on this directory.

The isolated reference run reaches all ten RPCs. Verification remains `octobus-impl`: dynamic EOP signing fields and complete output differences remain visible, without signature masks or an unverified normalization rule. A passing offline fixture does not establish vendor compatibility. Generic writes remain unbound when they can change routing, credentials, DNS, or protection. See the B5 gateway report for method and parameter limitations.

The x-ctyun.access_control.block_ip capability is permanent and irreversible (L2, no TTL). It requires a configured domain/product and explicit interface confirmation, then checks the access-control switch is ON before adding a managed ON/BLOCK rule for one IPv4 address. The API supplies an insertion acknowledgment but no rule lookup/delete method. Other access-control variants and protection-switch changes are unbound. Parity fixtures explicitly bind `ctyun_gateway` to the local recorder and use fixed reference dependencies. This establishes callable coverage, not request equivalence.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.
