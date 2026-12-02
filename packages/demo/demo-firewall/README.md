# Demo firewall package

SFP package version: `1.0.4`.

A self-contained SFP v1 example for the embeddable `internal/demo/firewall`
simulator. No physical device or external account is required. All credentials
and session values in offline fixtures are explicitly fake.

```sh
secfabric pkg validate packages/demo/demo-firewall
secfabric pkg test packages/demo/demo-firewall
secfabric pkg pack packages/demo/demo-firewall -o demo-firewall.sfpkg
```

The package demonstrates session cookies, HTTP-200 authentication expiry,
offset pagination, safely escaped CIDR path parameters, JSON defaults and
capability normalization. Mutations require governance in the platform; the
CLI executes operation and capability fixtures, including mutation verification
and an optional rollback sequence against its isolated local mock. The response
wizard uses the same mutation runner below the governed change service.

Configure `base_url`, `username`, `password` and optionally `tls_verify`.
The simulator host supplies the username/password when constructing it.
`system.info` is the probe. `blocklist.list` reads pages of two entries;
`blocklist.get` returns an `exists` flag so verification can check both presence
and absence. The simulator accepts IPv4, IPv6 and CIDR and retains entries in
memory. `expireAt` is descriptive in the simulator; TTL scheduling is performed by the platform. The block rollback leaves a pre-existing entry intact; unblock rollback
restores the saved fields.

Licensed Apache-2.0; see the repository LICENSE and NOTICE.

Mutation bindings inherit `ip: x-sf-target=ip-or-cidr` from the builtin dictionary (D16). The governed service checks every annotated target, the protection list and configured network width limits. Custom mutation definitions must explicitly annotate their target properties; missing annotations fail import.
