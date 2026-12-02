# Hillstone WAF 5.5-R12

SFP package version: `1.0.6`.

Independently authored Apache-2.0 SFP package. Protocol facts were inspected at `octobus@fe5f59b:services/hillstone__waf_v5-5-r12`; no reference source, protobuf or fixture text is distributed.

Configure `base_url`, `username`, secret `password`, `tls_verify` (true by default), and optional `lang` (zh_CN). A nonempty secret `api_token` selects API-token login; the required password may be empty in this mode. Session identity config (`role=admin`, `vsys_id=0`, `fromrootvsys=true`) must match the login result; mismatches fail authentication. Only token and complete Cookie are session secrets, so a virtual-system ID like `0` is not spuriously redacted. Authentication uses a session token, the five X-Auth headers and encoded session cookies, including PHPSESSID when supplied. Login and status results exclude credentials.

All 18 native methods are represented. List/get website use the same unfiltered GET: the reference sends no site ID, query or pagination. No read operation claims pagination or server-side filters. Standard site and blacklist queries apply local filters. Datasets cover site, WAF policy, access policy, virtual-system configuration and sparse Web security logs. The log subtype is alert/other; its timestamp is collection time and its raw record only has an evidenced ID. No IP, severity or attack name is invented.

## Unbound operations and fields

- Site create/update/delete and WAF/access-policy updates alter the protection surface. They remain raw L2 mutations; no standard write capability is attached.
- Logout is a raw session mutation. No block/unblock write endpoint exists in these facts.
- Allowlist and exception-list replies only have empty-array evidence. They remain confirmed raw reads; no target or rule ID is invented.
- System info only has model evidence. There is no meaningful `device.status.read` binding because the standard schema has no model field, and no CPU, uptime or firmware version evidence exists.
- Policy payloads remain config objects; `policy` is evidenced, but no exception-rule identifiers, enable flags or rule semantics support `waf.rule.read`.

## Verification

Run `secfabric pkg test packages/waf/hillstone-waf-v5-5-r12` and the package's Go integration tests. The offline fixtures use fake credentials and documentation addresses. Parity evidence and observed limitations are in `tests/parity/`. This package is not verified against an appliance.

## M2 mock 验证

独立 mock 的站点、策略、访问策略、虚拟系统和安全日志各有两个中立合成对象；五个数据集离线用例逐行声明 `expect.rows`。来源接口没有分页参数，因此不虚构分页。故事目标仍需由请求建立，不预置。

## R20 配置模型迁移 / Configuration model migration

包版本 1.0.4 → 1.0.5。以下数据集由 `object` 迁移，新子类型筛选可命中，`object` 筛选不再命中。原始 `attributes` 与采集时间语义保持不变。

- `config-policy` → `policy`；新增标准字段：无，来源仅证明对象身份 / 类别。
- `config-access-policy` → `policy`；新增标准字段：无，来源仅证明对象身份 / 类别。
- `config-site` → `waf_site`；新增标准字段：无，来源仅证明对象身份 / 类别。

Only source-proven fields are normalized. Unproven rule, translation, member, domain and backend details remain in `attributes`; absent vendor fields are not inferred. Offline cases in `tests/cases/r20-config.yaml` verify the migrated records.

## Alert severity evidence (R28b)

`alert-web-security` leaves `severity` unmapped. The
[`securitylog.list` operation](operations/native.yaml),
[`alert-web-security normalized collection` case](tests/cases/contracts.yaml)
and [stored protocol fixture](tests/parity/securitylog.list.json) establish
`GET /rest/api/websecuritylog` with sparse ID-only rows; they do not establish
a severity field or enum. The vendor's [W-series product overview](https://www.hillstonenet.com.cn/?p=60713)
describes threat-level displays, but does not specify the v5.5-R12 API response.
No claim is made that the product lacks severity.

| Response condition | Normalized severity |
|---|---|
| Existing sparse security-log record | Unmapped (empty) |
| Missing field or an unverified extension/value | Unmapped (empty); original fields remain in `raw` |

Severity-based dispatch rules do not match. Prefer name/type rules once those
fields are verified for the target firmware; this package currently exposes
only `other` and `raw`, so use source-specific handling meanwhile. Do not infer
severity from the record ID or alert type. The demo mock stays sparse rather
than inventing a vendor field. `tests/cases/r28b-severity.yaml` covers missing
fields and a deliberately unverified extension; that negative fixture is not
vendor evidence.
