# leadsec-waf

Leadsec native rule administration interface (the reference RPC namespace is Venus_WAF). Nineteen methods are represented. Black/white lists reference address objects, interfaces and service objects; they are configuration state, not fabricated IP rows. Session auth uses SHA-256 password and Authorization; an optional first session cookie is retained. Multi-cookie login variants need further evidence. Rule writes, global priority, whitelist creation and enable switches remain unbound because names do not prove ownership and can affect unrelated protection. BlockIP/AllowIP primitive requires a previously resolved source object; full reference compound sequencing is visible as a parity difference. All mutation methods retain L2 classification; no automatic rollback or TTL is claimed.

Facts: `octobus@fe5f59b:services/leadsec__waf#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/leadsec-waf` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

The mock contains two synthetic rules and their referenced address objects per list. It sorts list results by object name for repeatable queries. The two configuration datasets retain native objects, with two-row offline `expect.rows` evidence. `device.health.raw` contains only the authenticated-status projection; session credentials remain excluded and the unavailable firmware version stays empty.

模拟器为黑白名单各提供两条规则及对应地址对象，数据集保留原生配置语义并提供两行离线断言。健康能力只返回已认证状态，不暴露会话凭证或编造固件版本。
