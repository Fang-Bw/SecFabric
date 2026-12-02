# nsfocus-nips-v5-6-r11

Independently authored SFP adapter. Protocol facts: `octobus@fe5f59b:services/nsfocus__nips_v5-6-r11`. No reference implementation, proto or documentation is included.

Five RPC contracts are represented. Login is hidden and sessions retain only an internal cookie/signing state. ListBlacklist scans native query pages of 6000 entries, stopping on a short page or after 10 pages. Every page retains its cookie and path signature. Caller result limits and the page ceiling report truncation; a truncated result does not establish that a target is absent. Manual page inputs are not exposed.

BlockIP, UnblockByIds and ApplyConfig remain unbound: applying device-wide pending configuration can activate unrelated operator changes, and the pinned source does not establish transactional commit ownership. Do not imply a safe isolated rollback across ApplyConfig. Standardization proposal: transaction-scoped configuration apply when a vendor fact establishes it.

Signature uses SHA256 over security key, API key, millisecond time and REST path. Existing parity tool cannot independently recompute this NIPS algorithm; differences remain explicit.

Offline fixtures use synthetic documentation addresses and fake credentials. Where a state dataset is declared, event_time is collection time; only evidenced fields are mapped. Raw mutations cannot be directly invoked through readonly APIs. No real appliance verification is claimed.

## Recorded batch verification

The final catalog grade is `octobus-impl`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.

## M1 mock coverage / M1 模拟覆盖

The catalog retains the stable `ids-ips/nsfocus-nips-v5-6-r11` demo identity with populated inventory. The batch registry selects its populated builder; the original vendor constructor still provides an empty or minimal fixture for direct protocol tests. Inventory targets use reserved documentation addresses or `.test` domains; response-story targets are not preloaded. These fixtures demonstrate package behavior, not real-device verification.

目录保留原有演示身份，由本批次注册带合成库存的构造器；原厂商构造器仍为直接协议测试提供空状态或最小初始状态。离线黄金用例与真实执行器测试覆盖读取、分页（适用时）及受控写入；合成对象不代表设备实测证据，也不预置响应故事目标。
