# cloudflare-waf

Token-authenticated Cloudflare access rules in an explicit account/zone scope. Use the API origin including /client/v4 in base_url. Five RPCs map to five HTTP primitives; parity setup includes reference scan/get requests. network.block_ip creates a single IPv4 block tagged secfabric:managed; rollback compares the exact returned rule including its ID before deletion. Existing or replaced unmanaged rules are refused. network.unblock_ip is explicit irreversible L2, since the original ID and server fields cannot be restored. Read pagination is bounded and truncation blocks writes. SetSecurityLevel is unbound because it can weaken protection. Email/global-key authentication is not included.

Facts: `octobus@fe5f59b:services/cloudflare__waf#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/cloudflare-waf` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

Write guards compare the most recent two complete rule reads before issuing a request. The native API facts contain no conditional-delete or compare-and-swap token: a change after the final read remains an upstream race window. A changed/recreated rule observed before deletion is refused; rollback never intentionally deletes a different returned ID.

The mock's declared demo zone `fake-b2-zone` contains two synthetic block rules and two allow rules on documentation-only addresses. Other zones and accounts start empty. Story targets are created by governed writes; the unblock lifecycle first blocks its target and then verifies deletion. Unblock rollback remains unavailable because rule identity and server-managed fields cannot be restored. `device.health.raw` preserves the security-level read response; an unavailable firmware version stays empty.

模拟器仅在演示区域预置各两条合成黑白名单，其他区域保持空状态。故事目标须先实际封禁再解封；解封仍不承诺回滚。健康能力保留安全级别读取证据，不编造固件版本。
