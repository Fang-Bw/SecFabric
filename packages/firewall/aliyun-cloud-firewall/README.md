# aliyun-cloud-firewall

Native request parameters use their documented API casing. Operation responses retain the upstream envelope. Page fields are explicit; one invocation fetches one page. / 输入采用原生字段名；操作返回完整原生响应；每次只读取一页。

Readonly capability `x-aliyun.cloudfw.assets.read` also fetches a single page. Inputs `CurrentPage` and `PageSize` default to 1 and 20 (`PageSize`: 1–100). Its output is `{page, pageSize, total, items}`: requested page bounds, native total, and this page only. Increment `CurrentPage` explicitly to retrieve later pages. `data.total` is the upstream total; the outer result total counts the current page, and `truncated` reflects execution limits rather than whether more native pages exist. / 只读能力每次读取一页；显式增加 `CurrentPage` 获取下一页，不自动遍历。

All mutations are L2 raw operations without common response bindings, ownership attestations, automatic verification or rollback. / 所有写操作为 L2 原始操作，不提供治理流程或回滚保证。

Authentication: ACS3-HMAC-SHA256 signs the sorted RFC3986 query, actual empty body SHA256 and canonical host/x-acs headers. The signing key is the access-key secret; the authorization signature is lowercase hexadecimal. Timestamp and nonce are evaluated once. Authentication parameters cannot be provided as operation input. Native HTTP-200 Code errors fail.

## Native method coverage / 原生方法覆盖

| Reference RPC | SFP operation | Native action | HTTP |
|---|---|---|---|
| ListAssets | `native.list` | DescribeAssetList | POST (query) |
| ListAddressBooks | `address_books.list` | DescribeAddressBook | POST (query) |
| CreateAddressBook | `address_book.create` | AddAddressBook | POST (query) |
| DeleteAddressBook | `address_book.delete` | DeleteAddressBook | POST (query) |
| ListInternetControlPolicies | `internet.list` | DescribeControlPolicy | POST (query) |
| CreateInternetControlPolicy | `internet.create` | AddControlPolicy | POST (query) |
| UpdateInternetControlPolicy | `internet.update` | ModifyControlPolicy | POST (query) |
| DeleteInternetControlPolicy | `internet.delete` | DeleteControlPolicy | POST (query) |
| ListVpcFirewalls | `vpcs.list` | DescribeVpcFirewallList | POST (query) |
| ListVpcControlPolicies | `vpc.list` | DescribeVpcFirewallControlPolicy | POST (query) |
| CreateVpcControlPolicy | `vpc.create` | CreateVpcFirewallControlPolicy | POST (query) |
| UpdateVpcControlPolicy | `vpc.update` | ModifyVpcFirewallControlPolicy | POST (query) |
| DeleteVpcControlPolicy | `vpc.delete` | DeleteVpcFirewallControlPolicy | POST (query) |
| ListNatControlPolicies | `nat.list` | DescribeNatFirewallControlPolicy | POST (query) |
| CreateNatControlPolicy | `nat.create` | CreateNatFirewallControlPolicy | POST (query) |
| UpdateNatControlPolicy | `nat.update` | ModifyNatFirewallControlPolicy | POST (query) |
| DeleteNatControlPolicy | `nat.delete` | DeleteNatFirewallControlPolicy | POST (query) |

Every row sourceRef: `octobus@fe5f59b:services/aliyun__cloudfw#<Reference RPC>`.

## Limitations / 限制

Cached protocol facts: @alicloud/cloudfw20171207 8.1.0 (within pinned ^8.1.0), @alicloud/openapi-core 1.0.8 (within ^1.0.0), read-only existing npm cache; no dependency added/downloaded. All 17 actions use POST /, business parameters in query, no body, and ACS3-HMAC-SHA256 headers. Unlike WAF this package does not send POP Signature fields. Native indexed arrays are explicit keys e.g. ApplicationNameList.1, RepeatDays.1, AckLabels.1.Key and TagList.1.TagKey; this version permits indices 1–10 and callers use consecutive indices. AddressList is comma-separated. The wrapper shared mutation shape contains fields ignored by particular SDK methods; those ineffective fields are deliberately rejected by the corresponding native operation.

R13h fixtures pin the reference runtime dependencies (CloudFW SDK 8.1.0 and OctoBus SDK 0.6.1) and explicitly bind endpoint as hostport. Prepare the dedicated npm cache with the parity tool before its offline sandbox run. All 17 reference calls now reach the recorder; recorded signing, optional-field and full-output differences remain. This is not a complete request/parity equivalence claim.

No STS security token support in this version. Configure static access keys. No real cloud account was contacted; this is implementation evidence, not device verification. Signatures are not masked in parity and no unsupported signature normalizer is declared.

Demo uses a fresh random credential, explicit synthetic instance ID and site b2-netsec-demo. No appliance/region/ownership attestation is inferred. The probe performs the native readonly list operation.


Facts: `octobus@fe5f59b:services/aliyun__cloudfw#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/firewall/aliyun-cloud-firewall` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

Mock is a deterministic native protocol fixture: it verifies the actual signature and required parameters and returns synthetic responses. It does not emulate persistent mutation state or prove a governed lifecycle.

Integer query/form fields are explicitly converted to decimal integer text before signing and serialization, including inputs decoded from JSON. / 整数参数在签名及传输前显式转换为十进制整数字符串，避免 JSON 数字被编码为科学计数法。

RepeatDays.N accepts the union 0–31 when recurrence type is unspecified. With RepeatType=Weekly the schema enforces 0–6; Monthly enforces 1–31. The provider still validates duplicate days and the remaining scheduling rules. / 未指定周期时日期允许 0–31；指定 Weekly 时限制为 0–6，Monthly 时为 1–31；日期去重及其它调度约束由上游校验。
