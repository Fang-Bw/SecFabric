# ServiceNow CMDB

只读 CMDB 接入；Read-only Table API v2 package, authored against public Yokohama/Zurich API and CMDB documentation. Verification is `vendor-docs`; no instance was contacted. Package version is independent of the ServiceNow release.

## Connection and minimum permissions

Set `base_url` to the HTTPS instance origin. Basic mode uses `username` and secret `password`. OAuth mode uses secret `client_secret`, `client_id` and `grant_type` (`password` also requires username/password; `client_credentials` requires the instance to enable that grant and associate its integration user). Tokens are fetched with a form POST to `/oauth_token.do`, cached for five minutes and renewed once after HTTP 401. Use an integration user with read ACLs for the listed tables and fields, including referenced names. No admin/write role is required by this package; ACL/role names depend on the instance configuration. Protect credentials with TLS.

## Scope and field evidence

All mappings are `vendor-docs`. Dataset event time is collection time; `sys_updated_on` maps to `updated_time` (UTC internal value). The package reads `/api/now/v2/table/{table}` with `sysparm_display_value=all`, explicit `sysparm_fields` and `ORDERBYsys_id`. It preserves reference IDs in `raw` and maps their display names into attribution fields.

| Table / facts | Mapping | Official source |
| --- | --- | --- |
| Table API `result`, `sys_id`, `sysparm_query`, fields, display values, limit/offset | stable page requests; CI identifiers | [REST API reference](https://www.servicenow.com/docs/r/api-reference/rest-apis/c_TableAPI.html) |
| `cmdb_ci_server`: `name`, `ip_address`, `fqdn`, `sys_class_name`, `owned_by`, `support_group`, `department`, `location`, `sys_updated_on` | host; owner, support team, department, location and update time | [CMDB architecture](https://www.servicenow.com/community/s/cgfwn76974/attachments/cgfwn76974/configuration-management-db-forum/20412/1/CIS-DF.pdf), [Server class](https://www.servicenow.com/docs/ja-JP/bundle/washingtondc-servicenow-platform/page/product/configuration-management/concept/class-server.html), [CMDB class attributes](https://www.servicenow.com/docs/r/yokohama/operational-technology/operational-technology-manager/sgc-claroty-ctd-classes.html) |
| `cmdb_ci_service`, `cmdb_ci_business_app`: inherited CI fields and `name` | business inventory | [CMDB service relationships](https://www.servicenow.com/docs/r/servicenow-platform/configuration-management-database-cmdb/c_RelationQualifier.html) |
| Service `busines_criticality` (vendor spelling) | four documented values map most/somewhat/less/not critical to critical/high/medium/low; unknown values stay raw and normalize null | [Service support assignment](https://www.servicenow.com/docs/r/pt-BR/security-management/vulnerability-response/create-vr-assign-rule-svc-support.html), [business service field values](https://www.servicenow.com/docs/r/governance-risk-compliance/create-new-business-service-form.html) |
| `cmdb_rel_ci`: `parent`, `child` | direct parent service names in lookup | [Relation qualifier](https://www.servicenow.com/docs/r/servicenow-platform/configuration-management-database-cmdb/c_RelationQualifier.html) |
| OAuth password grant and refresh lifecycle | session authentication | [OAuth parameters](https://www.servicenow.com/docs/r/platform-security/authentication/r_OAuthAPIRequestParameters.html), [client credentials](https://www.servicenow.com/docs/r/pt-BR/platform-security/authentication/client-credentials-grant-workflow.html) |

`asset.lookup` applies all supplied IP/name/CI-ID selectors with AND, lists matching server CIs, fetches their relationships, then resolves direct parent services. It preserves every matching server, uses only that CI's explicit `owned_by` and `support_group`, and includes the owner's display name in contacts. A CI relationship is not used to overwrite its owner. Empty lookups skip enrichment. No inferred environment, application criticality or primary contacts are returned.

## Limits

Pages contain at most 100 rows, up to 50 pages / 5,000 items. Pagination uses sys_id ordering; it is not a database snapshot, so concurrent modifications may affect results. The response Link header (`rel="next"`) controls continuation, so short or empty ACL-filtered pages do not end retrieval early. The package advances the native offset without following a response-provided URL; the 50-page and result limits still apply. Only records visible to the integration account can be returned. HTTP 429 honors Retry-After through the executor's bounded idempotent retry policy. Health/probe confirms server-table readability, not a product version or total instance health.

Custom fields are not requested or mapped. No IRE writes, network-adapter/IPAM inventory, multi-hop dependency traversal, or VM-instance-specific class is covered. Modern deployments that keep IPs only on network-adapter/IP-address CIs need a future mapping; lookup currently requires `cmdb_ci_server.ip_address`. A missing service relation yields an empty business name; applications are available as a separate dataset. The mock uses synthetic RFC 5737 IPs and enforces the native route, auth, field selection and paging contract. Offline fixtures validate output mappings; Go integration tests validate encoded form bodies.

## Design deviation: explicit Table API v2

The initial design named v1. The official [Table GET version contract](https://www.servicenow.com/docs/r/api-reference/rest-apis/c_TableAPI.html) distinguishes v1 HTTP 404 for zero matches from v2 HTTP 200 with an empty result array. This package pins v2 so an unknown asset or absent relationship is a normal empty result; actual HTTP 404 responses still fail as an unsupported/missing endpoint. No platform-wide 404 suppression is used.
