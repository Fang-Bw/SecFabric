# Qi-Anxin tianyan-platform

This package is independently authored from protocol facts at OctoBus `fe5f59b`. No reference code, protobuf, comments or prose is distributed. Its verification is `octobus-impl`, not a device certification or a claim of successful reference parity.

Configure `base_url` and externally provisioned secret `csrf_token` plus complete `cookie` name/value header. These are the evidenced native request credentials. The pinned reference always obtains them through a form-urlencoded SSO request followed by an HTML response; R13g supports the form request encoding, but this package cannot perform the complete session flow with HTML CSRF extraction. This package does not obtain or renew the session. Refresh both credentials when the upstream session expires.

The native operation inputs use vendor field names and values, not protobuf wrapper objects. HTTP and vendor-envelope errors use a fixed diagnostic without upstream message content.

| RPC | Native operation | HTTP |
|---|---|---|
| ListAlarms | `alarm.list` | `GET /skyeye/v1/alarm/alarm/list` |
| UpdateAlarmStatus | `alarm.update_status` | `PUT /alarm/alarm/list` |
| SearchLogs | `log.search` | `GET /analysis/log-search/list` |
| SPLSearch | `log.spl` | `GET /analysis/log-search/spl-search` |
| ListAssets | `asset.list` | `GET /asset/asset/manage/info` |
| ListVulnerabilities | `vulnerability.list` | `GET /asset/vul/leaks/list` |
| ThreatHuntSearch | `threat.hunt` | `GET /analysis/hunt/search` |
| AddFlowWhitelist | `allowlist.add` | `POST /system/rule_cfg/white_list_flow` |
| GetCompromisedHostStatus | `host.compromised_status` | `GET /analysis/hunting/stuck_host/status` |

`asset-inventory` maps the evidenced `asset_sip` to host IP; `vulnerability-findings` maps `cve` to `cve_id`. Both use collection time (`now`), with no event-time window pushed to current-state APIs (D32). Other fields remain raw. Alarm and log samples do not establish occurrence timestamps, so those operations remain confirmed raw instead of fabricating event times.

Alarm `attack_sip`/`alarm_sip` filters require a native gzip-compressed then base64-encoded value. The schema rejects plain IP text; SFP v1 has no gzip encoder. Other native filters are sent directly.

`x-qianxin.alarm.mark_handled` targets one opaque alarm ID and sends only disposition 1. It is explicitly irreversible L2 because the previous disposition cannot be reliably read back/restored. It has no TTL or rollback. Standardizing a governed alarm disposition capability is proposed separately.

| Mutation | Binding decision |
|---|---|
| `alarm.update_status` | Only handled status 1 is bound as irreversible L2. Status 0 reset, 6 ignore and 7 false-positive remain unbound. |
| `allowlist.add` | Unbound because flow allowlisting may suppress detection and no reliable inverse contract is established. |

All parity cases truthfully report `referenceUnavailable` because the full HTML CSRF session flow is not implemented; form encoding itself is supported by R13g. The supplied business-endpoint fixtures and independent stateful tests do not establish full authentication equivalence.

The local mock verifies preissued credentials, unknown routes, deterministic seeded data, offset pagination and sanitized errors. It contains no preset story block targets. SkyEye uses 205 synthetic alerts to test pagination without totals and half-open time boundaries. Tianyan uses 205 current assets and implements the constrained mark-handled action; allowlist changes are deliberately unsupported by the mock.

Run `secfabric pkg test packages/ndr/qianxin-tianyan-platform` and the corresponding Go tests under `internal/mock/vendors/ndr/qianxin/`. The integration owner runs the real gateway and retains actual parity reports.

## Recorded batch verification

The final catalog grade is `octobus-impl`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.
