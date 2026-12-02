# 蓝鲸 CMDB 3.x / BlueKing CMDB 3.x

This original Apache-2.0 SFP package reads BlueKing CMDB through its API gateway.
It targets the 3.10+ API family and was checked against the official public APIGW
`open` documentation on 2026-10-19. Verification is `vendor-docs`: offline cases
and an independently written simulator are included; partial laboratory API-layer results are listed below.
No vendor code, SDK, or copied documentation is distributed.

## Connection and read permissions

Set `base_url` to the gateway deployment endpoint including its stage prefix, for
example `https://cmdb.example.invalid/api/bk-cmdb/prod`. Requests append the native
`/api/v3/...` resource path. Do not use an ESB `/api/c/compapi/v2/cc/` endpoint.
Configure `bk_app_code`, `bk_username`, the encrypted `bk_app_secret`, and the
required `bk_biz_id`; `bk_supplier_account` defaults to `0`. The gateway must permit
the application to use the configured user identity. Grant only the three read
resources below, business query permission, and access to the selected business.
No CMDB administrator or asset modification permission is needed.

Authentication uses a JSON `X-Bkapi-Authorization` header containing the application
code, application secret, and username. These are not added to the JSON body.
TLS verification is enabled by default.

One device represents one business scope. Register separate devices for multiple
businesses. Optional `bk_cloud_id` limits hosts to a control area. If absent,
`asset.lookup` returns **all** matching hosts, including identical IPs in distinct
control areas. Select with the pair `raw.host.bk_cloud_id` + IP or the unique
`ci_id`; the package never picks the first host candidate.

## Data and capability behavior

- `hosts` is an `asset/host` dataset; `businesses` is `asset/business`.
- `asset.lookup` accepts IP, hostname, or a decimal host CI ID, at least one. Multiple
  inputs are combined with AND. IP matching uses `bk_host_innerip`.
- Lookup reads matching hosts, then the selected business and host topology. It
  joins topology by `bk_host_id`, retains every candidate, and attaches the host,
  business, and topology records in `raw`. Business ownership is used only when
  the scoped business query returns exactly one record.
- `owner` is the host main maintainer, falling back to the business maintainer.
  `contacts` includes nonempty main/backup and business maintenance, development,
  product, and test account strings. Accounts are not resolved into email or
  telephone contacts; values are preserved as returned by CMDB.
- There is no documented built-in department, team, environment, or four-level
  criticality field in these resources, so those standard fields are omitted.
  Custom CMDB fields are not requested or mapped. Any additional fields actually
  returned by the server remain in `raw`.
- Host inner IP strings are split on commas for lookup `ips`; the host dataset
  uses the first address as `host_ip`, retaining the source string in `raw`.
- `event_time` is the retrieval time (D32). No timezone is inferred for CMDB's
  local-time strings. No unverified update timestamp is mapped.
- `device.health` and the probe check that the business query succeeds. They do
  not report a fabricated product version or require a nonempty business result.

Host pages use 500 rows, business pages 200, topology pages 200. All use body
`page.start` / `page.limit`; host and business queries use stable ID sorting.
The executor bounds each operation to 25 pages; datasets cap retrieval at 5,000
rows, and truncation is surfaced by the platform. Topology reads the configured
business and joins matching hosts locally, so large businesses can hit that
independent bound. A caller-supplied capability limit also bounds enrichment;
check `truncated` before treating returned topology as complete.

Not covered: ESB transport, hosts outside a business/resource-pool traversal,
custom models or custom ownership fields, outer-IP lookup, cross-business
search, user-directory expansion, write operations, collection/storage, and
real-device certification. `bk_cloud_id` is a connector scope rather than a new
vendor-specific standard capability input.

## Official interface and field sources

All operations, interfaces, datasets, and bindings use `vendor-docs` evidence.
Each operation carries a `sourceRef` to the corresponding official API page.

| Operation | Native POST resource | Mapped facts |
| --- | --- | --- |
| `hosts.list` | `/api/v3/hosts/app/{bk_biz_id}/list_hosts` | `bk_host_id`, `bk_host_name`, `bk_host_innerip`, `bk_cloud_id`, `bk_os_name`, `operator`, `bk_bak_operator`; outer IP and OS type retained in raw |
| `businesses.list` | `/api/v3/biz/search/{bk_supplier_account}` | `bk_biz_id`, `bk_biz_name`, `bk_biz_maintainer`, `bk_biz_developer`, `bk_biz_productor`, `bk_biz_tester` |
| `hosts.topology` | `/api/v3/host/topo/relation/read` | `bk_host_id`, `bk_biz_id`, `bk_set_id`, `bk_module_id`, `bk_supplier_account` retained in joined raw topology |

- [APIGW resource mapping](https://github.com/TencentBlueKing/bk-cmdb/blob/master/docs/apidoc/apigw/open/bk_apigw_resources_bk-cmdb.yaml)
- [Business hosts, filters, and 500-row page limit](https://github.com/TencentBlueKing/bk-cmdb/blob/master/docs/apidoc/apigw/open/en/list_biz_hosts.md)
- [Business ownership and 200-row page limit](https://github.com/TencentBlueKing/bk-cmdb/blob/master/docs/apidoc/apigw/open/en/search_business.md)
- [Host topology relation](https://github.com/TencentBlueKing/bk-cmdb/blob/master/docs/apidoc/apigw/open/en/find_host_topo_relation.md)
- [Gateway authentication header and identity options](https://github.com/TencentBlueKing/blueking-apigateway/issues/74)

## Reproducible checks

```sh
./bin/secfabric pkg validate packages/cmdb/blueking-cmdb-v3
./bin/secfabric pkg test packages/cmdb/blueking-cmdb-v3
GOTOOLCHAIN=local go test ./internal/mock/vendors/cmdb/blueking ./internal/mock -run 'TestMockRejectsWrongAPIGatewayContract|TestR21BlueKing'
```

The registered mock is `cmdb/blueking-cmdb-v3`. It contains 503 synthetic hosts to
exercise pagination. IP `192.0.2.10` has two candidates (IDs 101 and 102 in control
areas 0 and 1); business 2 is `Commerce`, and the first host owner is `host-owner`.
The default demo credentials are synthetic and supplied by the mock registry.

## 实验室验证 / Laboratory verification

CMDB API 层已在 3.13.7 验证，网关认证层未验证；主机为空，资产查询依赖未执行，不提升 device。

CMDB API layer verified on 3.13.7; gateway authentication unverified. Empty hosts left lookup unexecuted. No device promotion.

工具通过本地随机端口模拟网关转发头，包继续使用 APIGW 认证。6 个用例执行通过，asset.lookup 因无主机未执行。主机与拓扑仅验证空集合请求/响应，非空主机字段及多页遍历未覆盖。实例返回 `bk_error_code` / `bk_error_msg`；兼容原 `code` / `message`。空 `host_property_filter.rules` 会被拒绝，无条件查询现在省略过滤器。

Proxy evidence is limited to `docs/catalog/lab-verification.*`; no live report is committed and verification stays `vendor-docs`. Host/topology results were empty; populated mappings and multi-page traversal remain unverified.
