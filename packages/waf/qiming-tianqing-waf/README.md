# qiming-tianqing-waf

Two compound reference RPCs are decomposed into five HTTP primitives (login, address creation, blacklist create/delete, logout). SHA-256 login plus Authorization and SID cookie; fixtures use one SID cookie. Defaults are explicit fields, not caller-overridable URL/template expressions. Both RPCs are unbound: no read method can prove managed-entry ownership or verify the result. No fabricated dataset. Parity exposes compound-RPC sequencing differences; no request parity claim. This is a separately named interface family, not a shared mutation framework.

Facts: `octobus@fe5f59b:services/qiming-tianqing__waf#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/qiming-tianqing-waf` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

## M1 mock coverage / M1 模拟覆盖


`device.health` now supplies every required standard output field. Unknown firmware remains an empty string; `raw` uses the existing operation projection (the Tianqing login projection contains only the authenticated flag). No firmware value or additional device field is inferred.

健康输出补齐标准必填字段；未知版本使用空字符串，不编造固件。天清登录只暴露原有脱敏认证标记。
