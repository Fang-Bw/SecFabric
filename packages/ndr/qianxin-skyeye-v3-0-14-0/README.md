# Qi-Anxin skyeye-v3-0-14-0

SFP package version: `0.1.3`.

This package is independently authored from protocol facts at OctoBus `fe5f59b`. No reference code, protobuf, comments or prose is distributed. Its verification is `octobus-impl`, not a device certification or a claim of successful reference parity.

Configure `base_url`, `staff_name` and secret `csrf_token`. The pinned service explicitly supports this preissued-token path. Login-key SSO is not implemented: R13g supplies form request encoding, while HTML CSRF extraction and the complete session flow remain unsupported by this package.

The native operation inputs use vendor field names and values, not protobuf wrapper objects. HTTP and vendor-envelope errors use a fixed diagnostic without upstream message content.

| RPC | Native operation | HTTP |
|---|---|---|
| QueryAlarmList | `alarm.list` | `GET /skyeye/v1/alarm/alarm/list` |
| QueryAlarmPacket | `alarm.packet` | `GET /skyeye/v1/alarm/alarm/info/packet` |
| DownloadAlarmPcap | `alarm.pcap` | `GET /skyeye/v1/alarm/alarm/info/pcap/download` |
| QueryNetworkLog | `network_log.search` | `GET /skyeye/v1/analysis/log-search/list` |

`alert-detections` maps the observed millisecond `latest_time` into occurrence `event_time`, `threat_name` into the alert name, `attack_sip` into source and `alarm_sip` into destination/host. The evidenced Chinese high-severity label maps to severity 3; unknown labels remain null and raw. Time windows are pushed as milliseconds. Pagination advances by offset/limit until a short page, including when the vendor omits a total count.

Packet and network-log methods retain raw fields because their reference records contain no occurrence timestamp. No collection-time event is invented. `alarm.pcap` covers the reference's JSON-wrapped base64 response only; a real binary PCAP response is outside current SFP JSON output handling and will fail explicitly. There are no write operations or write bindings.

The request's `r` cache-buster uses the current millisecond clock; the reference uses a random fraction. This non-authentication difference remains visible because the current parity allowlist does not permit an `r` mask.

The local mock verifies preissued credentials, unknown routes, deterministic seeded data, offset pagination and sanitized errors. It contains no preset story block targets. SkyEye uses 205 synthetic alerts to test pagination without totals and half-open time boundaries. Tianyan uses 205 current assets and implements the constrained mark-handled action; allowlist changes are deliberately unsupported by the mock.

Run `secfabric pkg test packages/ndr/qianxin-skyeye-v3-0-14-0` and the corresponding Go tests under `internal/mock/vendors/ndr/qianxin/`. The integration owner runs the real gateway and retains actual parity reports.

## Recorded batch verification

The final catalog grade is `octobus-impl`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.

## Alert severity mapping (R28b)

`alert-detections` uses the existing `hazard_level` response field. Its evidence
is the independently authored [`alert-detections golden rows`](tests/cases/native.yaml)
and [stored `alarm.list` protocol fixture](tests/parity/alarm.list.json).
No additional enum is inferred from severity names or numbers.

| `hazard_level` | Normalized `severity` |
|---|---|
| `高危` | 3 (high) |
| Any other value, including numbers or unknown labels | `null` |
| Missing or `null` | `null`; the alert row is retained |

`tests/cases/r28b-severity.yaml` covers high, unknown, missing and null values.
The existing demo mock already supplies the evidenced `高危` value. Verification
remains `octobus-impl`; no live or reference report was changed.
