# wazuh-siem

Native SFP adapter; optional installation; Apache-2.0. Interface facts: `octobus@fe5f59b:services/wazuh__siem`. Verification: `octobus-request`. See `tests/parity/report.json` for the local reference result; output differences are retained. Offline tests are not device verification.

This package connects directly to the Indexer. ListAgents is hidden: Manager authentication and origin selection require a separate connector profile. The optional agent_id selects the vulnerability inventory. Alert records use their timestamp; vulnerability records use collection time. Explicit endpoint bindings now route all four Indexer RPCs to the isolated recorder. Their requests match; complete output projections remain different. No Manager endpoint is called by this profile.

Configure `base_url` and the credentials described in `connector.yaml`. Use `tests/smoke.json` for the loopback simulator; `$credential` is the temporary credential printed by the mock CLI. Production TLS verification defaults to enabled. Fake fixture credentials must be replaced for an actual device.

| Operation | Classification | Binding / dataset |
|---|---|---|
| `alerts.list` | dataset | alert-events |
| `alerts.summary` | raw | Unbound raw operation |
| `vulnerabilities.list` | dataset | vulnerability-agent |
| `vulnerabilities.summary` | raw | Unbound raw operation |
| `agents.list` | hidden | Unbound raw operation |

All operations retain upstream response JSON. State datasets use collection time under D32. This package does not claim live-device verification or guarded write capability support. Run `secfabric pkg validate <package-dir>` and `secfabric pkg test <package-dir>` before installation.

## Automatic collection inputs

Paged operations collect from the initial page with a fixed page size. Omit paging inputs; explicit initial values are accepted, while manual page sizes, offsets and resume pages are rejected before HTTP instead of being silently overwritten. Collection limits and truncation still apply.

Alert searches push the requested time interval upstream before bounded collection. Both alerts and vulnerabilities advance the actual request body offset and preserve distinct records across pages.

## Product version evidence

The pinned reference does not identify a product or firmware version. The catalog value `unspecified (reference)` records that evidence gap; it does not assert compatibility with every release.

## Alert severity normalization (R28b)

The `alert-events` dataset reads the numeric integer `rule.level`. Its 0–4 output is a package normalization policy, not a native Wazuh 0–4 scale:

| Native `rule.level` | Platform `severity` |
|---|---|
| `0`, `1`, `2`, `3` | `0` (informational) |
| `4`, `5`, `6`, `7` | `1` (low) |
| `8`, `9`, `10`, `11` | `2` (medium) |
| `12`, `13`, `14` | `3` (high) |
| `15`, `16` | `4` (critical) |
| Out of range, fractional, string, null or missing | `null` |

The official [Wazuh rule classification](https://documentation.wazuh.com/current/user-manual/ruleset/rules/rules-classification.html) documents levels 0–16, including level 16 for custom rules. This package retains its existing `alerts.summary` grouping boundaries at 4, 8 and 12, and splits the final group at 15 to distinguish the most severe levels. The public document supplies level meanings; this table supplies the platform normalization decision.

Field evidence also exists in `operations/main.yaml` (`rule.level` filtering and summary aggregation), `tests/cases/native.yaml` and the demo mock (`rule.level: 8`). `tests/cases/severity.yaml` exercises every level 0–16 plus unknown, missing and invalid values. Missing or unknown severity stays null, so numeric severity rules do not match it; rules may use alert names/types instead. Raw records retain the native level.

The existing demo mock already includes the native field; its executor test checks the normalized value. Historical parity evidence is unchanged and does not verify this patch. The dataset keeps its existing provenance, with the public-document severity evidence recorded here. `vulnerability-agent` also receives `vulnerability.severity` but remains unchanged because R28b covers alert datasets only.
