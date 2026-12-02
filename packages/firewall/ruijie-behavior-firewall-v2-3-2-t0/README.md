# ruijie-behavior-firewall-v2-3-2-t0

Thirty-eight methods use the native manage/report paths and HMAC-MD5 over transmitted JSON plus timestamp. Inputs are explicit native payload objects; wrapper convenience fields are not silently invented. List operations retain the selected page and native row shape, without a complete-inventory or event-time claim. All administration writes and both generic channels remain L2 raw operations; generic options are restricted to observed methods. No managed ownership or safe restoration evidence exists for arbitrary policy edits, bulk deletes or whitelist changes. Authentication defaults app_id only; signing_secret must be supplied. TLS verification stays enabled by default.

Facts: `octobus@fe5f59b:services/ruijie__behavior_firewall_r2-3-2-t0#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/firewall/ruijie-behavior-firewall-v2-3-2-t0` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

The registered mock deliberately returns HTTP 422 for move, counter-reset and status mutations: ordering, counters and status transitions have not been established. Their offline fixtures demonstrate request shape, not a successful state transition. No lifecycle guarantee is made for them. Unsupported option combinations are rejected.

Response handling accepts HTTP 2xx and selects the first non-null field in `code`, `errcode`, `errno`, `status` order. Missing or empty codes mean success; numeric codes must equal zero. A nonnumeric primary code fails closed instead of inheriting the reference wrapper's permissive numeric-coercion fallback.

## M1 mock coverage / M1 模拟覆盖


`device.health` now supplies every required standard output field. Unknown firmware remains an empty string; `raw` uses the existing operation projection (the Tianqing login projection contains only the authenticated flag). No firmware value or additional device field is inferred.

健康输出补齐标准必填字段；未知版本使用空字符串，不编造固件。天清登录只暴露原有脱敏认证标记。
