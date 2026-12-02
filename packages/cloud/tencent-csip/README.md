# Tencent Cloud CSIP

This native package covers the 150 RPCs of `tencent__csip` at `fe5f59b`.
It uses Tencent Cloud TC3 authentication and calls the configured API origin
with `POST /`. It contains no OctoBus implementation or protobuf files.
The recorded evidence grade is `octobus-request`: both mapped operations have matching recorded requests; complete outputs retain protobuf/native representation differences.

Configure `base_url`, encrypted `secret_id` and `secret_key`. `region` and an
encrypted temporary `token` are optional; API `version` defaults to
`2022-11-21`. The independent simulator expects `secret_id: fake-mock-ak` and
the credential printed by the mock host as `secret_key`. All examples and
fixtures use artificial credentials and generated asset identifiers.

## Mapped behavior

| Entry | Behavior | Fact source |
| --- | --- | --- |
| `cvm-assets` | Current `asset/host` rows, with `x-tencent.asset_id` from `Data[].AssetId` and the complete raw record | `DescribeCVMAssets` request/signature test |
| `cvm.assets.list` | Collection alias using nested `Filter.Limit` / `Filter.Offset`; 100 rows per page, at most 50 pages | `DescribeCVMAssets` request/signature test; recorded `Total` and `TotalCount` envelopes |
| `x-tencent.risk.statistics.read` | Original aggregate risk counters, including vulnerability, configuration, port and weak-password totals | `DescribeCSIPRiskStatistics` locally recorded response evidence |
| `device.health` | Authenticated successful risk-statistics query | The same CSIP action and its `RequestId` envelope |

The 150 original RPC operations retain payload forwarding. Operation IDs are
lowercase RPC names. The collection alias is an additional operation, so the
package contains 151 operations. Raw `describecvmassets` allows explicit
`payload.Filter` paging and returns only the requested page; the collection
alias traverses pages. The independent simulator verifies three-page traversal
and request signatures over actual transmitted body bytes.

Asset `event_time` is the current collection time (D32), not a fabricated
upstream occurrence time. There is no evidenced asset name, IP, discovery date
or update date in the pinned field fixture, so none is invented. Risk counters
are exposed through a vendor capability instead of pretending aggregate
numbers are individual risk records or timestamped event metrics.

## Unbound and hidden interfaces

All 151 interfaces are `confirmed`: one dataset, one capability, 145 raw and
four hidden. `interfaces.yaml` is the complete per-operation matrix.

| Interface family | Decision and reason |
| --- | --- |
| `DescribeAlertList`, COS/access-key alarms and other security event reads | Raw. The pinned service forwards arbitrary JSON and supplies no record-level event-time, severity or alert-name contract. |
| Vulnerability, weak-password, configuration, exposure and access-key risk reads | Raw. Empty lists and top-level counters do not establish the fields of individual records. |
| Remaining assets, DSPM, audit, account, scan and overview reads | Raw. Request/action evidence exists, but field semantics are insufficient for standard datasets or capability bindings. |
| `DescribeCVMAssets` | Raw original RPC, with the separately mapped pagination alias described above. |
| `DescribeAssumeRole`, `DescribeDspmAssetLoginCredential`, `DescribeKeySandboxCredential`, `DescribeKeySandboxCredentialList` | Hidden because the actions concern assumed roles or credentials. No request is sent when called through the package. |
| `InvokeReadOnlyAction` | Raw, constrained to the enumerated 145 non-sensitive named actions. Arbitrary `Describe*` values, credential actions and mutations are rejected before authentication or transport. |
| Block, isolate, remediate or protection-reducing writes | No write RPC exists in this reference service. No write binding, managed item or rollback claim is introduced. |

This intentionally narrows the reference generic handler, which accepts any
`Describe*` name. Without the enum, hidden credential calls could be reached
through that handler.

## Evidence and limits

Every original RPC has an offline request/envelope case. The suite also checks
full normalized rows, empty assets, business errors, health, statistics, hidden
reads and the generic-action boundary. Error messages from the upstream are
not echoed; failure details retain the upstream error code.

`tests/parity/` contains fixtures for every mapped operation. Reference responses
use protobuf `Value` representation while this package retains vendor JSON.
The scoped `tencent-tc3-hmac-sha256` profile independently recomputes both
signatures before normalizing volatile timestamps and signature bytes. Signed
hosts, scopes, body hashes and business fields remain checked. The report
retains the signature proofs and all remaining request/output differences.

Optional region/token headers are emitted as empty values when omitted; the
reference omits them. The supplied parity fixtures exercise explicit region
and temporary-token values. Conditional header omission is a possible SFP
extension; it is not implemented in this batch. No vendor or live-device
network calls were made, and no new dependency was introduced.

```sh
secfabric pkg validate packages/cloud/tencent-csip
secfabric pkg test packages/cloud/tencent-csip
GOTOOLCHAIN=local GOFLAGS=-p=2 go test ./internal/mock/vendors/cloud/tencent/csip
```

## Recorded batch verification

The final catalog grade is `octobus-request`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.

## Mock coverage

The health binding keeps `version` empty because the statistics API does not report firmware. The configured API version is not a firmware fact. Raw statistics remain available. / 健康输出的 `version` 为空，统计接口没有提供固件版本；不将配置中的 API 版本冒充设备版本，原始统计保留。
