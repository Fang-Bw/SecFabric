# baiduwaf-waf-web-template

Ten native BCE API methods with HMAC-SHA256 chained signing and explicit page inputs. Lists retain vendor result/totalCount; datasets collect one configured/default page and use collection time, never updateTime as event time. Configure input pages for complete inventory; no implicit complete inventory is claimed. Template save/delete/switch and whitelist delete/switch are unbound because arbitrary rules or protection switches can weaken protection. No inferred network.block_ip mapping. Strict non-2xx handling differs from reference DELETE 404 soft success. Native JSON data is retained; camelCase fields only. Empty optional fields may be omitted in the reference, so use the documented forms in fixtures.

Facts: `octobus@fe5f59b:services/baiduwaf__waf-web-template#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/baiduwaf-waf-web-template` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

R13g correction: the second HMAC key is the hexadecimal ASCII text of the first digest. The pinned reference uses raw digest bytes and is intentionally rejected by the standard baidu-bce-v1 proof rule. Older parity reports from that variant are superseded. The independent golden signature test accepts the standard form and rejects the raw-key form.

## Mock inventory / 模拟库存

The independent mock supplies two synthetic rows for each template, allow-rule and region-rule list. Explicit `pageNo`/`pageSize` requests return stable, disjoint pages; the package retains its existing bounded list contract. No story IP is preloaded. Offline dataset cases assert two complete normalized rows. / 三类列表均提供两行合成数据，显式翻页结果稳定且不重复；包的既有单页边界不变，离线用例断言完整归一化行。
