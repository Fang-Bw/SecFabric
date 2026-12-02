# volcengine-cloud-firewall

Twenty-two native read operations use HMAC-SHA256 signing over transmitted request bytes. The generic API method restricts action to the same read allowlist and supports GET/POST. Payloads remain JSON objects and results remain native data; no row schema is invented. Call input cannot override the configured device origin. Session-token credentials are not implemented. There are no reference write methods. R13g signature-recompute rules independently verify the transmitted bytes. All recorded requests now match; native output projection differences remain and no full-parity grade is claimed.

Facts: `octobus@fe5f59b:services/volcengine__cloud-firewall#<Method>`. Apache-2.0 independent adapter; no upstream source or prose is included. The reference commit does not certify appliance firmware compatibility. All credentials in tests are deliberately fake.

Run `secfabric pkg test packages/firewall/volcengine-cloud-firewall` and the local `tools/octobus-parity` command. Native response fields are preserved; parity reports record any reference RPC projection differences.
