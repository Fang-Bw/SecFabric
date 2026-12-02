# kubernetes-kubernetes-api-v1

Native, read-only SFP package for kubernetes__kubernetes_api. All 7 reference methods are declared and classified. Authentication: Bearer token.

The connector bounds requests to 4 MiB, 10 seconds, 2 concurrent calls and 20 requests per second. Datasets are bounded to 5,000 rows and 20 seconds. Configuration records use collection time and retain observed creation/update times separately. Metrics and alerts retain source occurrence times.

Verification is recorded in `tests/parity/report.json`; the published manifest reflects the achieved evidence level. Offline and mock checks do not certify an appliance. Independently authored parity fixtures preserve native outputs; reference protobuf projections may differ.

Kubernetes collections follow continuation tokens, with 1,000 records per page and a 50-page ceiling. Pod logs remain a raw text operation; arbitrary log text is not invented as structured events.

No write methods exist in the pinned service, so no mutation capabilities or simulated rollback are introduced.

The 7 reference methods are represented by 10 operations. `pods.list`, `services.list` and `deployments.list` collect all namespaces; `.namespace.list` counterparts require `namespace` and use explicit namespaced paths. Automatic collection uses a 1,000-record page size and does not offer manual resume or arbitrary caller page size; unsupported nonempty `continue_token` and nondefault `limit` fail input validation.

SFP pagination exposes generated cursor/limit values through its existing `in: body` input mode, and each request explicitly assembles those values into the query. There is no `request.body`. The real executor test checks exact first/second-page query strings and proves both GET bodies are empty. This avoids sending an empty initial `continue` parameter while retaining automatic collection.

The native log request omits `sinceSeconds` when `since_seconds` is absent, while the reference RPC emits zero. Both omitted and explicit-zero parity cases remain visible.

Offline checks: `secfabric pkg validate packages/cloud/kubernetes-kubernetes-api-v1` and `secfabric pkg test packages/cloud/kubernetes-kubernetes-api-v1`. Browser/mock inputs are in `tests/smoke.json`; `$credential` is replaced by the local mock credential.

Final real-reference evidence: `octobus-request` for all mapped operations. Native outputs differ from the reference projection. The raw `pod.logs` omitted-input difference remains recorded and is not included in the mapped-data grade.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.
