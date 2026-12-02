# aliyun-simple-application-server-firewall

Native request parameters use their documented API casing. Operation responses retain the upstream envelope. Page fields are explicit; one invocation fetches one page. / 输入采用原生字段名；操作返回完整原生响应；每次只读取一页。

Readonly capability `x-aliyun.swas.rules.read` also fetches a single page. Inputs `PageNumber` and `PageSize` default to 1 and 20 (`PageSize`: 1–100). Its output is `{page, pageSize, total, items}`: requested page bounds, native total, and this page only. Increment `PageNumber` explicitly to retrieve later pages. `data.total` is the upstream total; the outer result total counts the current page, and `truncated` reflects execution limits rather than whether more native pages exist. / 只读能力每次读取一页；显式增加 `PageNumber` 获取下一页，不自动遍历。

All mutations are L2 raw operations without common response bindings, ownership attestations, automatic verification or rollback. / 所有写操作为 L2 原始操作，不提供治理流程或回滚保证。

Authentication: ACS3-HMAC-SHA256 signs the sorted RFC3986 query, actual empty body SHA256 and canonical host/x-acs headers. The signing key is the access-key secret; the authorization signature is lowercase hexadecimal. Timestamp and nonce are evaluated once. Authentication parameters cannot be provided as operation input. Native HTTP-200 Code errors fail.

## Native method coverage / 原生方法覆盖

| Reference RPC | SFP operation | Native action | HTTP |
|---|---|---|---|
| ListFirewallRules | `native.list` | ListFirewallRules | POST (query) |
| CreateFirewallRule | `rule.create` | CreateFirewallRules | POST (query) |
| CreateFirewallRules | `rules.create` | CreateFirewallRules | POST (query) |
| ModifyFirewallRule | `rule.modify` | ModifyFirewallRule | POST (query) |
| DeleteFirewallRule | `rule.delete` | DeleteFirewallRule | POST (query) |
| DeleteFirewallRules | `rules.delete` | DeleteFirewallRules | POST (query) |
| EnableFirewallRule | `rule.enable` | EnableFirewallRule | POST (query) |
| DisableFirewallRule | `rule.disable` | DisableFirewallRule | POST (query) |

Every row sourceRef: `octobus@fe5f59b:services/alibaba-cloud__simple-application-server-firewall#<Reference RPC>`.

## Limitations / 限制

Cached protocol facts: @alicloud/swas-open20200601 4.0.0 (within pinned ^4.0.0), openapi-core 1.0.8; read-only existing npm cache. Every method is POST / with query business parameters, empty body and ACS3-HMAC-SHA256 headers. FirewallRules is a JSON string whose object fields use native PascalCase. CreateFirewallRule maps to CreateFirewallRules with a caller-supplied singleton array; batch rules.create accepts the native JSON batch. RuleIds is comma-separated (not JSON). Tag.N.Key/Value indices 1–10 are explicit. RegionId/InstanceId come from device configuration. Native syntax and device constraints are validated by the provider; no wrapper automatic normalization is claimed.

R13h fixtures pin SWAS SDK 4.0.0 and OctoBus SDK 0.6.1, and explicitly bind endpoint as hostport. Prepare the dedicated npm cache before the offline sandbox run. All eight reference calls now reach the recorder; recorded signatures, headers and full-output differences remain explicit and do not establish full equivalence.

No STS security token support in this version. Configure static access keys. No real cloud account was contacted; this is implementation evidence, not device verification. Signatures are not masked in parity and no unsupported signature normalizer is declared.

Demo uses a fresh random credential, explicit synthetic instance ID and site b2-netsec-demo. No appliance/region/ownership attestation is inferred. The probe performs the native readonly list operation.


Facts: `octobus@fe5f59b:services/alibaba-cloud__simple-application-server-firewall#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/firewall/aliyun-simple-application-server-firewall` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

Mock is a deterministic native protocol fixture: it verifies the actual signature and required parameters and returns synthetic responses. It does not emulate persistent mutation state or prove a governed lifecycle.

Integer query/form fields are explicitly converted to decimal integer text before signing and serialization, including inputs decoded from JSON. / 整数参数在签名及传输前显式转换为十进制整数字符串，避免 JSON 数字被编码为科学计数法。
