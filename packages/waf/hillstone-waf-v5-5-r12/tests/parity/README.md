# Runtime comparison

The fixtures here are independently authored protocol cases, using fake credentials and neutral identifiers. They cover every native method and all seven operations used by capability bindings or datasets. The reference is fixed at `fe5f59bf46f12ee24e945864a37cf91c757b4aa6`.

`report.json` records an actual local reference run: **0 passed, 18 different, 0 runtime errors**. All 18 requests are semantically equivalent under the tool's existing transport-header rules. No package-specific rules or masks were added. Complete output comparison remains different, so this package stays `octobus-impl`; `allMappedOperationsEqual` is false.

| Operations | Observed output difference | Assessment |
| --- | --- | --- |
| accesspolicy.list/update, allowlist.list, blocklist.list, exception.list, policy.list/update, securitylog.list, session.logout, site.create/delete/get/list/update, system.info, vsys.list | Reference adds `__meta.phpSessionId` to the upstream body; the synthetic business responses carry no Set-Cookie, so its value is empty. SFP preserves the actual device body. | Reference wrapper metadata, retained as an explicit difference. It is not a vendor response field and is not fabricated in SFP. |
| session.status | Reference returns its injected metadata and the upstream result/exception containers. SFP returns only a safe success status. | Deliberate credential-protection boundary: a session-status response must not expose session credentials. |
| session.login | Reference returns session token, PHP session ID, identity metadata and total. SFP returns only safe success. | Deliberate credential protection; login remains an unbound raw operation. |

The runner uses Go 1.24.4 for secfabric and the approved Go 1.26.2 only for the temporary reference gateway. The report records `referenceUnchanged=true`; the reference process and temporary copy were cleaned up. The explicit `reference.endpointFormat=hostport` expresses the reference service's bare host/port binding contract. It does not alter requests or comparison rules.

An initial run could not import the service because protoc was absent from PATH. Its error report and gateway log remain under the ignored round cache. The final run used the existing local protoc cache and did reach all upstream routes. This comparison is not real-appliance verification.
