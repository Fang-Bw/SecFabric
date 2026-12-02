# 维易 CMDB 2.x / Veops CMDB 2.x

Original, read-only SFP adapter for the default `server`, `vserver`, `bu`,
`product` and `project` models. API/source facts checked against **2.6.2**.
No vendor code or dependency is distributed. Package license: Apache-2.0.

## Connection and access

Set `base_url` to the instance origin, without `/api` or a reverse-proxy path.
Store both `api_key` and `api_secret` as secrets. Requests use `_key` and
`_secret = sha1(path + secret + sorted scalar parameter values)`, excluding both
authentication parameters. The fixed query parameter order is explicit in the
package; pagination values come from the executor before signing. No session or
administrator password is used. TLS verification defaults on.

Use a dedicated API user with read permission for these five models, their CI
attributes and relations; grant no create/update/delete/model-administration
permission. CI-filter ACLs affect results. Health proves model-read access, not
server version or permission to every collection.

## Data and ownership

| Dataset / capability | API and mapping |
| --- | --- |
| `servers`, `vms` (`asset/host`) | `GET /api/v0.1/ci/s`; `_type:server` / `_type:vserver`. `_id` → `ci_id`, `ci_type` → `ci_class`, `server_name` / `vserver_name` → `host_name`, `private_ip` → `host_ip`, `os_version`, `env` → environment, `idc` → location. |
| `businesses` (`asset/business`) | Same search, `_type:(bu;product;project)`. CI ID/name, `bu_owner` / `product_owner` / `op_duty` → owner. Operational/development contacts and documented owner email fields → contacts. |
| `asset.lookup` | Exact IP, hostname or CI ID; supplied selectors intersect. Search both physical and virtual hosts, then reverse `GET /api/v0.1/ci_relations/s` through levels 1–3 for a unique host. Unique project → business name; unique BU → department. Host `op_duty` provides owner, all `op_duty` / `rd_duty` values remain contacts. Ancestor owners and email contacts are included. |
| `device.health`, probe | `GET /api/v0.1/ci_types`; confirms authenticated access. Version stays empty because this endpoint does not report product version. |

Search uses `page` / `count` and `_id` ordering. `numfound` is the complete result
count; `total` is only the current page count. Host results additionally apply
exact selector equality, because the DB backend interprets `_` as a wildcard.
Continuation uses raw page counts, so empty filtered pages do not lose later
exact matches. Host operations leave their standardized total unknown; the
upstream candidate count stays in raw response data. Collection time is `event_time`.
Only documented default attributes are mapped. Custom fields remain in `raw`.
Owner arrays with several people do not acquire an invented primary owner;
scalar, null and absent owners are also accepted. Missing ownership remains empty.

Multiple matching hosts retain their own fields and contacts; relation enrichment
is skipped with `raw.relationship_status=ambiguous-host-match`. Query by CI ID to
resolve each host. Truncated host/ancestor collections never establish unique
ancestry; the raw status reports `incomplete-host-search` or
`incomplete-ancestor-search`, and singular inherited fields stay empty.
Multiple projects/BU ancestors leave their singular standard
fields empty and retain all ancestor rows. This avoids assigning one host's
parents to another. Only the default three-level hierarchy is covered.

No `asset/ip_address` dataset is fabricated from host IP strings. Separate IPAM,
DCIM, custom models, arbitrary relation depths and writes are outside this package.
There is no documented general owner-group or criticality attribute in these
models, so neither is invented. A synthetic responsible group can be represented
by the product owner's mailing-list field, retained in contacts and raw.

## Sources

- [API, signatures, pagination and CI relations](https://github.com/veops/cmdb/blob/v2.6.2/docs/cmdb_api.md)
- [Default model attribute facts](https://github.com/veops/cmdb/blob/v2.6.2/docs/cmdb.sql)
- [Model list API](https://github.com/veops/cmdb/blob/v2.6.2/cmdb-api/api/views/cmdb/ci_type.py)
- [Search implementation facts](https://github.com/veops/cmdb/blob/v2.6.2/cmdb-api/api/views/cmdb/ci.py)

## Verification

Run `secfabric pkg test packages/cmdb/veops-cmdb-v2` and the strict mock tests in
`internal/mock/vendors/cmdb/veops`. Offline fixtures contain only synthetic data.
The live suite and its value-free report cover model access, health, all datasets
and ownership lookup. Laboratory results and limitations are recorded in the
R25a round report. The 2.6.2 laboratory run passed all ten readonly targets
with zero normalization errors, including IP, hostname and CI ID lookup.
The default installation returns owner arrays, whereas the API document shows
scalar examples; both are covered. No instance address, account or credential
belongs here.
