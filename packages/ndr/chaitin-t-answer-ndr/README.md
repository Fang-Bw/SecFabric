# Chaitin t-answer-ndr

SFP package version: `0.1.3`.

Independently authored SFP adapter using protocol facts from OctoBus `fe5f59b`. Verification remains `octobus-impl`; offline fixtures and the local mock are not device certification or reference-gateway parity. No reference implementation, protobuf or prose is distributed.

The operation input is the native vendor parameter object. This intentionally exposes vendor keys directly; it does not reproduce protobuf convenience aliases, automatic agent discovery, or client-side investigation summaries. All HTTP requests use `POST /rpc`. Errors return a fixed message, never a vendor error body.

API operations use `API-Token` from `api_token`. Web-only operations use `username`/secret `password` and the cookie returned by `HeraAccountNoAuthService.Login`; they never send the API token. API-only devices need not provide web credentials.

Datasets: `asset-inventory`, `alert-detections`. Asset rows retain raw vendor fields and use collection time (`now`) per D32. No hostname/IP field is fabricated from an ID. Alert rows use the evidenced `timestamp`, `name`, `src_ip` and `dest_ip` fields. Only RFC3339 timestamp strings are normalized: the pinned response extractor does not establish numeric timestamp units. Missing/nonconforming timestamps fail mapping rather than becoming collection time. Severity remains unmapped because its target response field and enum have not been verified; any original fields stay in `raw`.

Read capabilities: `device.health`.

Coverage: 68 native operation declarations for 76 reference RPCs.

| Reference RPC | Native operation |
|---|---|
| ListAlerts | `list_alerts` |
| GetAlert | `get_alert` |
| GetAlertRawDocument | `get_alert_raw_document` |
| CountAlerts | `count_alerts` |
| ListAlertAggregations | `list_alert_aggregations` |
| ListAlertAggregationsT2 | `list_alert_aggregations_t2` |
| ListAlertAggTop | `list_alert_agg_top` |
| ListAlertChart | `list_alert_chart` |
| LoadAlertPcapFile | `load_alert_pcap_file` |
| ListAlertPcapFrames | `list_alert_pcap_frames` |
| FilterAlertPcapFrames | `filter_alert_pcap_frames` |
| GetAlertPcapFrame | `get_alert_pcap_frame` |
| CheckAlertPcapDownload | `check_alert_pcap_download` |
| ListCustomIntelligences | `list_custom_intelligences` |
| CreateCustomIntelligence | `create_custom_intelligence` |
| UpdateCustomIntelligence | `update_custom_intelligence` |
| UpdateCustomIntelligenceStatus | `update_custom_intelligence_status` |
| DeleteCustomIntelligence | `delete_custom_intelligence` |
| ListCustomRules | `list_custom_rules` |
| CreateCustomRule | `create_custom_rule` |
| UpdateCustomRule | `update_custom_rule` |
| UpdateCustomRuleStatus | `update_custom_rule_status` |
| DeleteCustomRule | `delete_custom_rule` |
| CreateAlarmWhiteList | `create_alarm_white_list` |
| UpdateAlarmWhiteList | `update_alarm_white_list` |
| DeleteAlarmWhiteList | `delete_alarm_white_list` |
| ListAssets | `list_assets` |
| GetAsset | `get_asset` |
| SearchAssetTree | `search_asset_tree` |
| ListAssetGroups | `list_asset_groups` |
| ListAssetTags | `list_asset_tags` |
| ListDiscoveredAssets | `list_discovered_assets` |
| BatchCreateFirewallWhiteList | `batch_create_firewall_white_list` |
| CreateFirewallWhiteList | `create_firewall_white_list` |
| UpdateFirewallWhiteList | `update_firewall_white_list` |
| UpdateFirewallWhiteListStatus | `update_firewall_white_list_status` |
| DeleteFirewallWhiteList | `delete_firewall_white_list` |
| DeleteAllFirewallWhiteList | `delete_all_firewall_white_list` |
| CreateBlockRules | `create_block_rules` |
| UpdateBlockRules | `update_block_rules` |
| UpdateBlockRulesStatus | `update_block_rules_status` |
| DeleteAllBlockRules | `delete_all_block_rules` |
| ListBlockRules | `list_block_rules` |
| ListBlockRulesTrend | `list_block_rules_trend` |
| ListTapBlockRecords | `list_tap_block_records` |
| CountTapBlocks | `count_tap_blocks` |
| ListTopTapBlocks | `list_top_tap_blocks` |
| ListPcapDetectTasks | `list_pcap_detect_tasks` |
| CreatePcapDetectTask | `create_pcap_detect_task` |
| DeletePcapDetectTask | `delete_pcap_detect_task` |
| ListPcapDetectAlerts | `list_pcap_detect_alerts` |
| GetPcapDetectAlert | `get_pcap_detect_alert` |
| GetPcapDetectAlertRawDocument | `get_pcap_detect_alert_raw_document` |
| DownloadPcap | `download_pcap` |
| MultiDownloadPcap | `multi_download_pcap` |
| SearchHttpLogs | `search_http_logs` |
| SearchDnsLogs | `search_dns_logs` |
| SearchTcpUdpLogs | `search_tcp_udp_logs` |
| SearchOtherLogs | `search_other_logs` |
| GetOriginalLogDetail | `get_original_log_detail` |
| MultiDownloadLogJson | `multi_download_log_json` |
| ListTcpdumpProcesses | `list_tcpdump_processes` |
| CreateTcpdumpProcess | `create_tcpdump_process` |
| UpdateTcpdumpProcess | `update_tcpdump_process` |
| StartTcpdumpProcess | `start_tcpdump_process` |
| CancelTcpdumpProcess | `cancel_tcpdump_process` |
| DeleteTcpdumpProcess | `delete_tcpdump_process` |
| SearchAttackRecords | `search_attack_records` |

The following 8 RPCs are explicitly unsupported; no invented endpoint stands in for them.

| RPC | Reason / extension proposal |
|---|---|
| AnalyzeIpActivity | Conditional multi-request query fan-out and aggregate output; needs workflow-level query composition. Its native primitives are present. |
| HuntThreats | Conditional multi-request query fan-out and aggregate output; needs workflow-level query composition. Its native primitives are present. |
| InvestigateAttackCampaign | Conditional multi-request query fan-out and aggregate output; needs workflow-level query composition. Its native primitives are present. |
| AssessIpThreatProfile | Conditional multi-request query fan-out and aggregate output; needs workflow-level query composition. Its native primitives are present. |
| SearchTrafficLogs | Conditional multi-request query fan-out and aggregate output; needs workflow-level query composition. Its native primitives are present. |
| UploadPcapDetectFiles | Multipart binary upload needs a bounded file-body transport. |
| AnalyzePcapFiles | Multipart upload plus task creation, polling and per-task queries needs bounded workflow loops. |
| DownloadFile | Binary download requires explicit bounded response bytes and file metadata support. |

Unbound mutations:

| Operation | Reason |
|---|---|
| `load_alert_pcap_file` | No confirmed target/readback identity contract for safe governance; retained as native mutation only. |
| `create_custom_intelligence` | No confirmed target/readback identity contract for safe governance; retained as native mutation only. |
| `update_custom_intelligence` | May remove or disable protection/session/task state; no direct weakening capability. |
| `update_custom_intelligence_status` | May remove or disable protection/session/task state; no direct weakening capability. |
| `delete_custom_intelligence` | May remove or disable protection/session/task state; no direct weakening capability. |
| `create_custom_rule` | No confirmed target/readback identity contract for safe governance; retained as native mutation only. |
| `update_custom_rule` | May remove or disable protection/session/task state; no direct weakening capability. |
| `update_custom_rule_status` | May remove or disable protection/session/task state; no direct weakening capability. |
| `delete_custom_rule` | May remove or disable protection/session/task state; no direct weakening capability. |
| `create_alarm_white_list` | May suppress detection or widen allowlisting; no capability binding. |
| `update_alarm_white_list` | May remove or disable protection/session/task state; no direct weakening capability. |
| `delete_alarm_white_list` | May remove or disable protection/session/task state; no direct weakening capability. |
| `batch_create_firewall_white_list` | May suppress detection or widen allowlisting; no capability binding. |
| `create_firewall_white_list` | May suppress detection or widen allowlisting; no capability binding. |
| `update_firewall_white_list` | May remove or disable protection/session/task state; no direct weakening capability. |
| `update_firewall_white_list_status` | May remove or disable protection/session/task state; no direct weakening capability. |
| `delete_firewall_white_list` | May remove or disable protection/session/task state; no direct weakening capability. |
| `delete_all_firewall_white_list` | May remove or disable protection/session/task state; no direct weakening capability. |
| `create_block_rules` | No confirmed target/readback identity contract for safe governance; retained as native mutation only. |
| `update_block_rules` | May remove or disable protection/session/task state; no direct weakening capability. |
| `update_block_rules_status` | May remove or disable protection/session/task state; no direct weakening capability. |
| `delete_all_block_rules` | May remove or disable protection/session/task state; no direct weakening capability. |
| `create_pcap_detect_task` | No confirmed target/readback identity contract for safe governance; retained as native mutation only. |
| `delete_pcap_detect_task` | May remove or disable protection/session/task state; no direct weakening capability. |
| `create_tcpdump_process` | No confirmed target/readback identity contract for safe governance; retained as native mutation only. |
| `update_tcpdump_process` | May remove or disable protection/session/task state; no direct weakening capability. |
| `start_tcpdump_process` | No confirmed target/readback identity contract for safe governance; retained as native mutation only. |
| `cancel_tcpdump_process` | May remove or disable protection/session/task state; no direct weakening capability. |
| `delete_tcpdump_process` | May remove or disable protection/session/task state; no direct weakening capability. |

The mock covers token/cookie rejection, 205 deterministic asset rows, pagination, alert normalization and managed block lifecycle. It starts without any blocked story IP/domain. Unbound raw writes deliberately return 501 rather than claim device semantics without a tested state model. All operation request/error shapes additionally have isolated offline fixtures.

Parity fixtures exist for every declared operation, including every dataset and binding dependency. JSON-RPC correlation IDs are intentionally not masked: current parity rules do not admit that mask. The volatile reference ID and wrapper output therefore remain visible differences in the real gateway report.

Run `secfabric pkg validate packages/ndr/chaitin-t-answer-ndr` and `secfabric pkg test packages/ndr/chaitin-t-answer-ndr`; integration tests are under the corresponding mock directory.

## Recorded batch verification

The final catalog grade is `octobus-impl`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.

## Alert severity evidence (R28b)

`alert-detections` does not currently normalize `severity`. The existing
[`list_alerts` operation](operations/main.yaml) and
[`alert-detections golden rows`](tests/cases/native.yaml) establish the alert
record and its time/name/IP fields, but do not establish a severity field and
its value-to-level contract. The prior note about an undefined numeric scale
must not be treated as a numeric mapping specification.

The vendor's [T-Answer CLI reference](https://github.com/chaitin/chaitin-cli/blob/main/products/tanswer/COMMAND_REFERENCE.md)
describes alert commands, but supplies no field/enum contract for this package's
`AlarmService.SearchAlarmList` response. This is an evidence gap, not a claim
that T-Answer has no severity feature.

| Response condition | Normalized severity |
|---|---|
| Existing documented fixture without a verified severity field | Unmapped (empty) |
| Missing field or an unverified extension/value | Unmapped (empty); original fields remain in `raw` |

Severity-based dispatch rules do not match these rows. Use alert-name or
source/type rules until the target API's field and enum are verified; the
current normalized subtype is only `other`. The demo mock stays within the
existing evidence and does not invent severity. `tests/cases/r28b-severity.yaml`
checks missing fields and a deliberately unverified test extension; the latter
is a negative test, not vendor field evidence.
