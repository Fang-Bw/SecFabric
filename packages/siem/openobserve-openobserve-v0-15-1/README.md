# openobserve-openobserve-v0-15-1

Native, read-only SFP package for openobserve__openobserve_v0-15-1. All 5 reference methods are declared and classified. Authentication: Basic.

The connector bounds requests to 4 MiB, 10 seconds, 2 concurrent calls and 20 requests per second. Datasets are bounded to 5,000 rows and 20 seconds. Configuration records use collection time and retain observed creation/update times separately. Metrics and alerts retain source occurrence times.

Verification is recorded in `tests/parity/report.json`; the published manifest reflects the achieved evidence level. Offline and mock checks do not certify an appliance. Independently authored parity fixtures preserve native outputs; reference protobuf projections may differ.

Configure `org_id` and `stream` to enable scoped datasets. Log timestamps use the supplied timestamp field or microsecond `_timestamp`; the complete record remains in `detail`.

No write methods exist in the pinned service, so no mutation capabilities or simulated rollback are introduced.

Generic application logs use `x-openobserve.log`, since standard `event` subtypes do not cover arbitrary application records. Microsecond `_timestamp` values preserve subsecond precision. Configure `org_id` for stream/function collections and both `org_id` and `stream` for log collection. Missing source timestamps produce normalization errors rather than invented timestamps. The reference manifest omits its imported `undici` dependency; parity fixtures declare version 7.16.0 only in the disposable reference runtime. The package adds no dependency.

Offline checks: `secfabric pkg validate packages/siem/openobserve-openobserve-v0-15-1` and `secfabric pkg test packages/siem/openobserve-openobserve-v0-15-1`. Browser/mock inputs are in `tests/smoke.json`; `$credential` is replaced by the local mock credential.

Final real-reference evidence: `octobus-request` for all mapped operations. Native outputs differ from the reference projection. The recorded disposable runtime includes the missing undici 7.16.0 dependency.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.

Log searches advance the body `from` offset in 100-record pages and report truncation when the collection budget ends before the reported total.
