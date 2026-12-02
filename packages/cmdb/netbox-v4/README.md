# NetBox 4.x

Read-only devices, virtual machines and IP addresses, with `asset.lookup` tenancy
and contact enrichment. API facts were checked against official NetBox v4.5.0
serializers and current REST API documentation. Laboratory results on NetBox 4.4.10 are listed below; evidence is per target.

Configure `base_url` to the NetBox origin and store the token in the secret
`token` credential. Tokens starting with `nbt_` use `Authorization: Bearer`;
legacy tokens use `Authorization: Token`. TLS verification defaults to enabled.
Use an account with view permissions for devices, virtual machines, IP addresses,
tenants, contact assignments and contacts, including related interfaces, sites,
platforms, roles and contact groups visible in responses. Disable write access
on the token; no add/change/delete or token provisioning permission is required.

`asset.lookup` accepts IP, exact hostname or a class-qualified CI identifier such
as `dcim.device:101` or `virtualization.virtualmachine:201`. Multiple supplied
selectors intersect. IP lookup first retrieves full IP records, then batch-loads
the assigned devices/VMs, tenants, direct and tenant-level contact assignments,
and contact details. Repeated addresses across VRFs retain all matching assets;
`raw.ip_addresses` retains each VRF and original IP record. Unassigned addresses
remain available in the IP dataset but do not produce a fabricated host lookup.
The `owner` is the primary-priority assigned contact name; `owner_group` is the
assigned tenant name, which may represent an organization or administrative team.
Contacts retain name, email, phone and documented group references. The complete
assignment records remain in `raw.contact_assignments` for role/priority review.

Datasets `devices` and `vms` are `asset/host`; `ips` is `asset/ip_address`.
The IP endpoint does not request `brief`, `fields` or `omit`, preserving both
`nat_inside` and the full `nat_outside` array. `nat_ip` is populated from
`nat_inside`, or from a single outside mapping; multiple outside mappings remain
in `raw` without selecting an arbitrary address. `event_time` is collection time;
`created` and `last_updated` map to `first_seen` and `updated_time`.

There is no built-in business-system inventory in this scope: tenants are not
relabelled as business applications. Department, environment, criticality and
business fields are omitted without built-in evidence. Custom fields are retained
only in raw records. Plugins, prefixes, circuits, NAT rule semantics, and writes
are outside scope. Paging uses `limit=100`, nonnegative `offset` and `ordering=id`,
at most 50 pages / 5,000 rows per operation; normal engine truncation is reported.
Large lookup joins may be truncated by these per-operation bounds. The configured
account must be permitted to read all related rows needed for its ownership view.

Current official documentation says v1 tokens are deprecated in 4.6 and scheduled
for removal in 5.0; the design's earlier 4.7 removal date differs. Both wire formats
are supported without changing the design. v2 tokens require NetBox 4.5 or later.

## Field evidence

All mapped fields use `vendor-docs`; field names and wire shapes were checked in:

- [REST API](https://netboxlabs.com/docs/netbox/integrations/rest-api/): auth,
  offset pagination, generic assigned objects, full serialization and list paths.
- [Device serializer](https://github.com/netbox-community/netbox/blob/v4.5.0/netbox/dcim/api/serializers_/devices.py):
  id, name, tenant, site, platform, primary_ip4/6, created, last_updated.
- [VM serializer](https://github.com/netbox-community/netbox/blob/v4.5.0/netbox/virtualization/api/serializers_/virtualmachines.py):
  the corresponding VM fields and VM interface parent relation.
- [IP serializer](https://github.com/netbox-community/netbox/blob/v4.5.0/netbox/ipam/api/serializers_/ip.py):
  address, dns_name, vrf, tenant, assigned_object, nat_inside and nat_outside.
- [Tenant serializer](https://github.com/netbox-community/netbox/blob/v4.5.0/netbox/tenancy/api/serializers_/tenants.py):
  id, name and group; tenant name supplies the ownership group.
- [Contacts serializer](https://github.com/netbox-community/netbox/blob/v4.5.0/netbox/tenancy/api/serializers_/contacts.py):
  object_type/id, contact, role, priority; contact name, email, phone and groups.
- [Tenancy filters](https://github.com/netbox-community/netbox/blob/v4.5.0/netbox/tenancy/filtersets.py):
  object_type/object_id, repeated ID filters and contact lookup.

`device.health` and the probe use `/api/status/` and `netbox-version`, documented
in the [status response definition](https://github.com/netbox-community/netbox/blob/v4.5.0/netbox/netbox/api/views.py#StatusView).
Run `GOTOOLCHAIN=local go test ./internal/mock/vendors/cmdb/netbox` for offline,
strict protocol and real executor/binding tests against the original mock.
No dependencies are introduced by this package.

## 实验室验证 / Laboratory verification

NetBox 4.4.10：只读套件 12 项通过，覆盖 probe、devices/vms/ips、asset.lookup、device.health 与可见只读操作。

NetBox 4.4.10: all 12 readonly cases passed, covering probe, three datasets, lookup, health and visible readonly operations.

验证使用现有合成种子数据，未做写操作。通过目标和产品版本见 `tests/live/report-4.4.10.json`。非测试版本、最小权限 token 以及高数据量分页未在实例上覆盖；大分页仍由严格 mock 回归覆盖。

No writes were needed. Other versions, least-privilege tokens and large live inventories remain untested.
