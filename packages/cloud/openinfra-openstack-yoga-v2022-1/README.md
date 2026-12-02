# openinfra-openstack-yoga-v2022-1

Native, read-only SFP package for openinfra__openstack-yoga_2022-1. All 6 reference methods are declared and classified. Authentication: Keystone password session.

The connector bounds requests to 4 MiB, 10 seconds, 2 concurrent calls and 20 requests per second. Datasets are bounded to 5,000 rows and 20 seconds. Configuration records use collection time and retain observed creation/update times separately. Metrics and alerts retain source occurrence times.

Verification is recorded in `tests/parity/report.json`; the published manifest reflects the achieved evidence level. Offline and mock checks do not certify an appliance. Independently authored parity fixtures preserve native outputs; reference protobuf projections may differ.

OpenStack support is restricted to a same-origin deployment with an empty service catalog. The connector refuses a nonempty service catalog. Collections refuse next links rather than silently return incomplete data. Catalog endpoint routing and link pagination require a future framework change.

No write methods exist in the pinned service, so no mutation capabilities or simulated rollback are introduced.

Configure `base_url` as the common service origin, `username`, secret `password`, `project_name`, and the nonsecret scoped `project_id`; optional domain names default to `Default`. The authenticated project ID must equal the configured ID. Only the token is retained in secret session state, so ordinary project identifiers remain visible in normalized records.

Nonempty service catalogs and collection next links are rejected explicitly. This profile supports the reference's same-origin fallback routing; it does not claim catalog discovery, cross-origin service routing or multi-page links. The parity fixture explicitly binds `auth_url` to the isolated recorder. All six methods record the password login and subsequent same-origin request on both sides, establishing `octobus-request`; complete output projections remain different.

Offline checks: `secfabric pkg validate packages/cloud/openinfra-openstack-yoga-v2022-1` and `secfabric pkg test packages/cloud/openinfra-openstack-yoga-v2022-1`. Browser/mock inputs are in `tests/smoke.json`; `$credential` is replaced by the local mock credential.
