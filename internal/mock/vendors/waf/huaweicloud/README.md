# Huawei Cloud WAF mock scenes / 华为云 WAF 模拟场景

`waf/huaweicloud-waf` remains the catalog and vendor-demo scene. It has 60 synthetic sites, including the package sample `fake-site` and the existing story site `fake-site-00`. Its allowlist is initially empty, and story attack targets are not pre-blocked.

`waf/huaweicloud-waf-inventory` is a separate CLI scene registered in `internal/mock/registry_m3_mock.go`. It adds two allow rules (`192.0.2.241`, `192.0.2.242`) and one managed deny rule (`192.0.2.240`). It does not create another vendor-demo device.

```sh
secfabric mock waf/huaweicloud-waf-inventory --listen 127.0.0.1:0 --seed 42
```

Use the printed URL as `base_url`, the printed credential as `sk`, and the synthetic values `ak: fake-mock-ak`, `project_id: fake-project`, `policy_id: fake-policy`. Set the interface/enforcement confirmations only for this local simulator when exercising mutations.

The inventory scene supports the package probe, all three datasets, both list capabilities, site/rule reads, blocking, unblocking, verification and compensation. Restoring a rule preserves its address, name, description and type; creation assigns a new ID and timestamp. The default catalog audit cannot select an alternate scene or prepare state, so `TestM3HuaweiInventoryReadCoverage` and `TestM3HuaweiInventoryUnblockRestoresOwnedRule` exercise this scene directly through the executor and capability runner.

原目录场景保留空白名单与故事目标语义，并提供包内样例对应的合成站点。独立库存场景增加两条白名单和一条带 `secfabric:` 归属标记的黑名单，覆盖查询、解封和恢复；不预置故事攻击 IP。共享审计目前不能选择此场景，批次测试单独核验。这里只覆盖既有模拟处理器的站点、策略、IP 规则接口，不宣称其余原始操作或真机兼容性已验证。
