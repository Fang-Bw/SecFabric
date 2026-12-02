# Local reference parity

Four native operations cover all three pinned service methods, including the explicit policy-ID query variant. Final result: **4 different, 0 passed, 0 errors**, `referenceUnchanged=true`. The package remains `octobus-impl`.

Every case sends the same two request semantics: token exchange followed by the ACL operation. The `nsfocus-waf-v3` rule independently validates both signatures using each request's actual URI/body bytes and the fixed synthetic login response. All four cases contain successful reference and SFP signature proofs. Only validated nonce, timestamp and signature representations are normalized; authentication identity and business request fields stay compared.

| Operation | Output differences retained |
| --- | --- |
| `policy.create` | Reference returns projected policyId/name/result plus a protobuf Value wrapper; SFP keeps native result entries. |
| `policy.delete` | Reference builds results/raw wrappers; SFP keeps the native deletion response. |
| `policy.list` | Reference maps selector fields and its Struct conversion of an array loses native structure; SFP preserves all native policies for snapshots and config queries. |
| `policy.get` | Reference wraps/project a single policy; SFP keeps the complete single native object. |

Raw create takes an explicit complete policy and index. Raw delete takes an explicit policy ID; it does not delete every rule mentioning an IP or treat permission denied as successful deletion. Governed bindings resolve their one canonical owned rule, preserve other rules, and reject occupied restoration indexes. These limits are intentional, not hidden by comparison rules.

The subsequent rollback safety review added binding checks against persisted creation IDs, without changing native HTTP requests or result projections. The existing parity observations remain applicable.
