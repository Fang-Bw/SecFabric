# CISA KEV

Native Apache-2.0 SFP package, independently authored from protocol facts in OctoBus `fe5f59b`. No OctoBus source, protobuf text, documentation or dependency is distributed.

## Configuration and contract

Set `base_url` to `https://www.cisa.gov` or a compatible same-origin local mock. CVE catalog downloaded once per call; optional cve_id performs case-insensitive local filtering. The upstream feed has no CVE query parameter.

CVE identifiers, name, description, product and dateAdded map to vulnerability fields. Membership establishes exploitable=true; it does not establish a CVSS score.

All datasets are current state: `event_time = now`. Vendor publication and observation dates retain their separate first/last-seen or updated-time meaning. Saved event windows are not pushed upstream.

## Methods and readonly bindings

| Native operation | Reference method | Readonly capability |
|---|---|---|
| kev.check | Check | x-cisa.kev.check |

## Unbound matrix

| Operation class | Write binding | Reason |
|---|---|---|
| All listed operations | None | The evidenced API methods are readonly. No state-changing vendor method, protection change, or rollback contract is asserted. |

## Limits and verification

The reference also has process caching and cross-origin fallback. This native adapter makes one same-origin request per invocation; it never silently moves to another origin.

Verification: `octobus-impl`. The stock R13h parity runner now binds the custom URL fields and executes the pinned reference offline. Its full-URL binding replaces the native path with `/`; the report retains this request-path difference. See `tests/parity/report.json`; no live vendor calls or request-equivalence claims are made.

The local mock is `intel/cisa-kev-v1`. It follows the native HTTP contract with deterministic synthetic data and no preseeded story IOC. IOC methods answer only caller-supplied targets; synthetic content is not threat intelligence evidence.

## Reproduce

```sh
./bin/secfabric pkg validate packages/intel/cisa-kev-v1
./bin/secfabric pkg test packages/intel/cisa-kev-v1
GOTOOLCHAIN=local GOFLAGS=-p=2 go test ./internal/mock/vendors/intel/cisa/kev-v1
```

Offline cases assert native outputs, errors, complete readonly chains, exact IOC/CVE translation and fixed-clock normalized rows. The package needs no additional Go or npm dependency.
