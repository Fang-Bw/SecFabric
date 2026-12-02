# fortinet-waf

Four reference methods, including native base64 Authorization (without a Basic prefix). Block/unblock apply only to an exclusively managed, enforced deny list named secfabric-*. The operator must attest that ownership and interface validation are complete. Both writes are explicitly irreversible L2: create does not return the allocated ID, and restoring a deleted member changes its ID. No TTL or automatic rollback is claimed. Read lists retain native fields. Unknown firmware requires separate device verification.

Facts: `octobus@fe5f59b:services/fortinet__waf#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/waf/fortinet-waf` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.

## M2 mock 验证

独立 mock 的 `secfabric-blocks` 含两个中立合成条目（198.51.100.241 / 198.51.100.242）；故事目标通过封禁请求建立。M2 用例覆盖 precheck、实际封禁、查询校验和实际解除；两个绑定仍保持 L2 不可逆声明：创建回执无稳定 ID，恢复条目会改变 ID，不能声明自动回滚。
