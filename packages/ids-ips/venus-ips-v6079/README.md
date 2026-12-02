# Venus IPS V6079

The native package retains all 45 RPC descriptors from
`octobus@fe5f59b:services/venus__ips_v6079`. All 45 interfaces are confirmed.
The pinned implementation, tests and mock were read only to extract protocol
facts; none of their code, protobuf or prose is distributed here. Current
verification is `octobus-request`; the recorded gateway run retains complete output differences.

Authentication uses `base_url`, `username` and encrypted `password`. The
connector sends the password's SHA-256 hex digest to `/api/v3/login` and applies
the resulting bearer token plus `Device-Type: SOC`. TLS verification defaults to
true. The local mock uses username `demo` and the credential supplied by the
mock host. It starts with empty block and allow policies.

| Mapping | Evidence and limits |
| --- | --- |
| `device.health` | Authenticated software-status query and its version field. |
| `device.status.read` | `GetSystemResourceInfo` supplies `cpu_usage`; `GetSoftwareStatus` supplies `version`. No memory/disk/session figures are invented. |
| `blocklist.read` | Domain policies only: `type == 2`, `block_content` is the domain, and the full raw record is retained. Other policy types are not assigned unproven IP/CIDR meanings. |
| `x-venus.domain.block` | Native domain-policy creation with an explicit integer `end_time`. Requires `interface_verified`, snapshots existing policies, skips an existing matching domain, creates otherwise, then verifies by reading the list again. |

The custom write is **L2 and irreversible**. It has no platform TTL or rollback:
the evidence does not define `end_time` units or an ownership-label field.
The native integer remains an explicit operator input. A rollback that deleted
an untagged policy could affect another administrator's work. Pre-existing
matching policies are left unchanged. The reason is retained in the platform's
change/audit record, rather than sent in an invented vendor description field.
No standard IP blocking or expiry semantics are inferred from numeric types.

## Interface decisions and gaps

The complete per-operation matrix is `interfaces.yaml`.

| Operations | Decision |
| --- | --- |
| `Login`, `HealthCheck` | Hidden session-lifecycle RPCs; connector authentication and `device.health` cover their platform purpose without exposing a token. |
| `Request` | Hidden generic REST dispatcher. It must not bypass hidden credentials/backups or permit arbitrary ungoverned writes. Whole-path and binary dispatch are not represented by a misleading JSON operation. |
| `ExportBackup`, `GetSnmpConfig`, `GetRadiusConfig`, `GetHttpProxy` | Hidden because backups or authentication-related configuration may contain secrets. |
| `ImportBackup` | Hidden inventory placeholder; native multipart file upload is unsupported. Invocation is rejected before authentication. |
| `AddBlockPolicy` | Used only by the custom governed domain binding above. |
| `DeleteBlockPolicy`, `AddWhitePolicy`, `DeleteWhitePolicy`, `BatchAddBlockPolicy` | Native raw mutations, no binding. No protection-weakening action or unevidenced policy type is promoted. |
| Configuration, license import, feature/software update and system operation writes | Native raw mutations, no capability binding or fabricated restoration workflow. |
| Remaining named reads | Raw with complete confirmed route facts; arbitrary response objects are not forced into standard schemas. |

There is no evidenced event or asset feed in this service, so it has no security
dataset. No artificial timestamps or placeholder datasets are created. The
package supports username/password sessions; the reference's pre-issued token
shortcut and custom auth prefix are not package configuration options.

## Unsupported methods

| Native method | Inventory operation | Reason | Source reference |
| --- | --- | --- | --- |
| `ImportBackup` | `importbackup` (`class: hidden`) | Requires multipart file bytes, unsupported by SFP. No callable upload operation is exposed. | `octobus@fe5f59b:services/venus__ips_v6079#ImportBackup` |

## Verification

The 49 offline cases cover every descriptor, exact HTTP shapes, status fields,
hidden upload rejection before authentication, the full snapshot/apply/verify chain, and preservation of an
existing domain policy. Generated empty-body request-shape cases are labeled
`generated`; they establish transport coverage, not vendor business behavior.
Go tests run the real executor/runner against independent mock handlers and
exercise TAR alongside IPS. Parity fixtures cover all four mapped operations.
They preserve signature/authentication fields; the reference JSON-string wrapper
is reported separately from the SFP vendor-JSON output. Real gateway execution
is a batch integration step, not replaced by offline test results.

```sh
secfabric pkg test packages/ids-ips/venus-ips-v6079
GOTOOLCHAIN=local GOFLAGS=-p=2 go test ./internal/mock/vendors/ids-ips/venus/ips-v6079
```

## Recorded batch verification

The final catalog grade is `octobus-request`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.

## M1 mock coverage / M1 模拟覆盖

The catalog retains the stable `ids-ips/venus-ips-v6079` demo identity with populated inventory. The batch registry selects its populated builder; the original vendor constructor still provides an empty or minimal fixture for direct protocol tests. Inventory targets use reserved documentation addresses or `.test` domains; response-story targets are not preloaded. These fixtures demonstrate package behavior, not real-device verification.

目录保留原有演示身份，由本批次注册带合成库存的构造器；原厂商构造器仍为直接协议测试提供空状态或最小初始状态。离线黄金用例与真实执行器测试覆盖读取、分页（适用时）及受控写入；合成对象不代表设备实测证据，也不预置响应故事目标。

`device.health` now supplies every required standard output field. Unknown firmware remains an empty string; `raw` uses the existing operation projection. No firmware value or additional device field is inferred.

健康输出补齐标准必填字段；未知版本使用空字符串，不编造固件。天清登录只暴露原有脱敏认证标记。
