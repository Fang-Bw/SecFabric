# dptech-umc-ads-v5-3-29

Independently authored SFP adapter. Protocol facts: `octobus@fe5f59b:services/dptech__umc-ads_v5-3-29`. No reference implementation, proto or documentation is included.

Token session login and all four RPCs have native operations. QueryBlacklist returns details with strategyName/ipSegments/action/survivalTime; blocklist.read filters deny action 2. Reads scan native body pages of 50 policies, stopping on a short page or after 100 pages. Caller result limits and the page ceiling report truncation; a truncated result does not establish that a target is absent. Manual page/size inputs are not exposed. Native strategy-name and IP filters remain available.

AddBlacklist/DeleteBlacklist remain unbound. The reference derives ip_name_ names deterministically from target IP, without platform ownership metadata or complete restoration of existing configuration. Binding it as safely reversible would risk another operator’s rule. IPv4 mutation inputs are deliberately constrained until IPv6 strategy-name normalization is fully verified.

Offline fixtures use synthetic documentation addresses and fake credentials. Where a state dataset is declared, event_time is collection time; only evidenced fields are mapped. Raw mutations cannot be directly invoked through readonly APIs. No real appliance verification is claimed.

## Recorded batch verification

The final catalog grade is `octobus-request`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.

## M2 mock 验证

独立 mock 默认提供两个中立合成策略（198.51.100.241 / 198.51.100.242），供只读列表和跨页调用验证；这些地址不承担封禁故事目标。写入目标只通过原生新增请求建立，删除后仍保留中立策略。
