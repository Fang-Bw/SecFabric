# FIRST EPSS API v1

Native Apache-2.0 SFP package, independently authored from protocol facts in OctoBus `fe5f59b`. No OctoBus source, protobuf text, documentation or dependency is distributed.

## Configuration and contract

Set `base_url` to `https://api.first.org` or a compatible same-origin local mock. scores.get sends comma-separated cve identifiers and the requested count as limit. cve_ids must contain 1–100 nonempty strings; exact dataset cve_id filters become a one-item list.

The vulnerability dataset maps cve to cve_id and date to updated_time. EPSS probability and percentile remain in raw data and the readonly capability, because the shared dictionary has no matching fields.

All datasets are current state: `event_time = now`. Vendor publication and observation dates retain their separate first/last-seen or updated-time meaning. Saved event windows are not pushed upstream.

## Methods and readonly bindings

| Native operation | Reference method | Readonly capability |
|---|---|---|
| scores.get | GetScores | x-first.scores.get |

## Unbound matrix

| Operation class | Write binding | Reason |
|---|---|---|
| All listed operations | None | The evidenced API methods are readonly. No state-changing vendor method, protection change, or rollback contract is asserted. |

## Limits and verification

The reference accepts an empty CVE list and returns without HTTP. SFP operations require a concrete nonempty query. probe_target must be configured as a known CVE for connectivity checks; a returned score is not CVSS or proof of exploitation.

Verification: `octobus-impl`. The stock R13h parity runner now binds the custom URL fields and executes the pinned reference offline. Its full-URL binding replaces the native path with `/`; the report retains this request-path difference. See `tests/parity/report.json`; no live vendor calls or request-equivalence claims are made.

The local mock is `intel/first-epss-v1`. It follows the native HTTP contract with deterministic synthetic data and no preseeded story IOC. IOC methods answer only caller-supplied targets; synthetic content is not threat intelligence evidence.

## Reproduce

```sh
./bin/secfabric pkg validate packages/intel/first-epss-v1
./bin/secfabric pkg test packages/intel/first-epss-v1
GOTOOLCHAIN=local GOFLAGS=-p=2 go test ./internal/mock/vendors/intel/first/epss-v1
```

Offline cases assert native outputs, errors, complete readonly chains, exact IOC/CVE translation and fixed-clock normalized rows. The package needs no additional Go or npm dependency.

The readonly `connectivity.probe` operation reads `config.probe_target` in its HTTP request. Its probe input is an empty object because SFP v1 probe inputs are static. It uses the same native lookup endpoint without changing the required input of the public lookup operation. This additional raw alias has offline request coverage; it does not claim a new runtime parity observation.
