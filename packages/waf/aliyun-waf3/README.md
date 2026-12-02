# aliyun-waf3

Native request parameters use their documented API casing. Operation responses retain the upstream envelope. Page fields are explicit; one invocation fetches one page. / 输入采用原生字段名；操作返回完整原生响应；每次只读取一页。

Readonly capability `x-aliyun.waf.resources.read` also fetches a single page. Inputs `PageNumber` and `PageSize` default to 1 and 20 (`PageSize`: 1–100). Its output is `{page, pageSize, total, items}`: requested page bounds, native total, and this page only. Increment `PageNumber` explicitly to retrieve later pages. `data.total` is the upstream total; the outer result total counts the current page, and `truncated` reflects execution limits rather than whether more native pages exist. / 只读能力每次读取一页；显式增加 `PageNumber` 获取下一页，不自动遍历。

All mutations are L2 raw operations without common response bindings, ownership attestations, automatic verification or rollback. / 所有写操作为 L2 原始操作，不提供治理流程或回滚保证。

Authentication: RFC3986 canonical parameters, HMAC-SHA1 with access-key-secret plus ampersand, base64 signature. Timestamp and nonce are evaluated once. Authentication parameters cannot be provided as operation input. Native HTTP-200 Code errors fail.

## Native method coverage / 原生方法覆盖

| Reference RPC | SFP operation | Native action | HTTP |
|---|---|---|---|
| DescribeResources | `native.list` | DescribeDefenseResources | GET |
| DescribeRules | `rules.list` | DescribeDefenseRules | GET |
| DescribeIPBlacklist | `blacklist.list` | DescribeDefenseRules | GET |
| DescribeRule | `rule.get` | DescribeDefenseRule | GET |
| UnblockIP | `unblock.read` | DescribeDefenseRule | GET |
| BlockIP | `block_ip.create` | CreateDefenseRule | POST |
| AddIPWhitelist | `whitelist.create` | CreateDefenseRule | POST |
| CreateACLRule | `acl.create` | CreateDefenseRule | POST |
| UnblockIP | `unblock.modify` | ModifyDefenseRule | POST |
| DeleteRule | `rule.delete` | DeleteDefenseRule | POST |
| UnblockIP | `unblock.delete` | DeleteDefenseRule | POST |
| DescribeSecurityTopNMetric | `metrics.top` | DescribeSecurityEventTopNMetric | GET |
| BlockIP | `templates.list` | DescribeDefenseTemplates | GET |

Every row sourceRef: `octobus@fe5f59b:services/aliyun__waf3#<Reference RPC>`.

## Limitations / 限制

WAF wrappers are exposed as native primitives. Supply TemplateId explicitly; templates.list discovers it. Query, Filter and Rules are native JSON strings, not wrapper inputs; callers construct valid native JSON. The package does not select/caches templates automatically. UnblockIP maps to unblock.read followed by caller-computed unblock.modify (remaining addresses) or unblock.delete (empty rule); it does not automatically remove IPs, preserve concurrent changes or perform the wrapper workflow. DescribeRules and DescribeIPBlacklist return the same native Rules envelope without parsing Config JSON. Native RuleIds may be comma-separated. Query/Filter validation is limited to bounded strings; provider performs semantic validation.

No STS security token support in this version. Configure static access keys. No real cloud account was contacted; this is implementation evidence, not device verification. Signatures are not masked in parity and no unsupported signature normalizer is declared.

Demo uses a fresh random credential, explicit synthetic instance ID and site b2-netsec-demo. No appliance/region/ownership attestation is inferred. The probe performs the native readonly list operation.


Facts: `octobus@fe5f59b:services/aliyun__waf3#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/aliyun-waf3` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

Mock is a deterministic native protocol fixture: it verifies the actual signature and required parameters and returns synthetic responses. It does not emulate persistent mutation state or prove a governed lifecycle.

POP POST forms use standard + escaping for spaces; reference SDK emits %20. Both decode to identical parameter values and signatures use RFC3986 canonical parameters. Raw form differences remain visible in parity.

Integer query/form fields are explicitly converted to decimal integer text before signing and serialization, including inputs decoded from JSON. / 整数参数在签名及传输前显式转换为十进制整数字符串，避免 JSON 数字被编码为科学计数法。
