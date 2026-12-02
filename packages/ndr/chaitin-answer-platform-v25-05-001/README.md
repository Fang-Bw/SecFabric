# Chaitin answer-platform-v25-05-001

Independently authored SFP adapter using protocol facts from OctoBus `fe5f59b`. Verification remains `octobus-impl`; offline fixtures and the local mock are not device certification or reference-gateway parity. No reference implementation, protobuf or prose is distributed.

The operation input is the native vendor parameter object. This intentionally exposes vendor keys directly; it does not reproduce protobuf convenience aliases, automatic agent discovery, or client-side investigation summaries. All HTTP requests use `POST /rpc`. Errors return a fixed message, never a vendor error body.

Cookie authentication logs in with `username`/secret `password`. Configure an explicit `agent_id` from `get_agent_groups`; selecting the first probe implicitly is intentionally avoided. Session cookies are normalized to name/value pairs. Login is an internal mutation operation and is not exposed as a readonly query.

Datasets: `asset-inventory`. Asset rows retain raw vendor fields and use collection time (`now`) per D32. No hostname/IP field is fabricated from an ID. Alarm lists remain confirmed raw: the pinned fixture establishes an ID but no occurrence timestamp, so they cannot honestly become an event-time dataset. CPU/memory/disk/uptime remain available in `get_system_status`; their untyped string/unit variations stay raw.

Read capabilities: `device.health`, `blocklist.read`.

`network.block_ip` accepts a single IPv4 and uses a named `secfabric-<ip>` rule on the configured probe. It reads all active rules before writing, preserves an existing target rule, verifies the newly returned ID/name/target, and rolls back only that created rule. A changed name or target blocks rollback. The native disable operation is available only to the rollback chain; there is no public unblock/disable-protection capability. TTL is sent as the vendor block duration. `DeleteBlockRule` is represented by its native expiry-update primitive; callers must supply the original name/address and expiry fields. Its reference helper also scans pages first, so it is not a one-call RPC equivalent.

Coverage: 15 native operation declarations for 15 reference RPCs.

| Reference RPC | Native operation |
|---|---|
| Login | `login` |
| Logout | `logout` |
| SearchAlarms | `search_alarms` |
| GetAlarm | `get_alarm` |
| SearchBlockRules | `search_block_rules` |
| CreateBlockRule | `create_block_rule` |
| UpdateBlockRuleStatus | `update_block_rule_status` |
| DeleteBlockRule | `delete_block_rule` |
| ListFirewalls | `list_firewalls` |
| CreateBlackList | `create_black_list` |
| DeleteBlackList | `delete_black_list` |
| SearchBlackList | `search_black_list` |
| GetSystemStatus | `get_system_status` |
| SearchAssets | `search_assets` |
| GetAgentGroups | `get_agent_groups` |

Unbound mutations:

| Operation | Reason |
|---|---|
| `login` | Authentication primitive; no user-facing write capability. |
| `logout` | May remove or disable protection/session/task state; no direct weakening capability. |
| `create_block_rule` | Bound only through managed network.block_ip safeguards. |
| `update_block_rule_status` | Used only for identity-checked rollback of the current managed creation; not exposed as an independent capability. |
| `delete_block_rule` | May remove or disable protection/session/task state; no direct weakening capability. |
| `create_black_list` | No confirmed target/readback identity contract for safe governance; retained as native mutation only. |
| `delete_black_list` | May remove or disable protection/session/task state; no direct weakening capability. |

The mock covers token/cookie rejection, 205 deterministic asset rows, pagination, alert normalization and managed block lifecycle. It starts without any blocked story IP/domain. Unbound raw writes deliberately return 501 rather than claim device semantics without a tested state model. All operation request/error shapes additionally have isolated offline fixtures.

Parity fixtures exist for every declared operation, including every dataset and binding dependency. JSON-RPC correlation IDs are intentionally not masked: current parity rules do not admit that mask. Authenticated RPC fixtures use `reference.setup` and `{"$setup":"/0/sessionToken"}` to pass the actual Login result to the following call. Reference inputs follow each RPC schema while SFP inputs retain the native protocol fields. All recorded setup and business requests and complete outputs participate in comparison; no invented token or new mask stands in for session coverage.

Run `secfabric pkg validate packages/ndr/chaitin-answer-platform-v25-05-001` and `secfabric pkg test packages/ndr/chaitin-answer-platform-v25-05-001`; integration tests are under the corresponding mock directory.

## Recorded batch verification

The final catalog grade is `octobus-impl`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.
