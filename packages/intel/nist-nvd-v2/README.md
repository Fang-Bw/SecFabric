# NIST NVD API 2.0

Native Apache-2.0 SFP package, independently authored from protocol facts in OctoBus `fe5f59b`. No OctoBus source, protobuf text, documentation or dependency is distributed.

## Configuration and contract

Set `base_url` to `https://services.nvd.nist.gov` or a compatible same-origin local mock. cve.lookup sends cveId. cve.search supports keyword, severity, skip/limit (1–50) and explicit publication-date bounds. api_key is optional and secret; the native client sends an empty apiKey header when absent.

CVE lookup maps CVE ID, English description, preferred CVSS v3.1/v3.0/v2 score, published and lastModified. Missing metrics remain null.

All datasets are current state: `event_time = now`. Vendor publication and observation dates retain their separate first/last-seen or updated-time meaning. Saved event windows are not pushed upstream.

## Methods and readonly bindings

| Native operation | Reference method | Readonly capability |
|---|---|---|
| cve.lookup | LookupCve | x-nist.cve.lookup |
| cve.search | SearchCves | x-nist.cve.search |

## Unbound matrix

| Operation class | Write binding | Reason |
|---|---|---|
| All listed operations | None | The evidenced API methods are readonly. No state-changing vendor method, protection change, or rollback contract is asserted. |

## Limits and verification

Search is a single explicit offset page, exposed as a readonly capability and raw operation, not as a complete inventory dataset. CVE lookup datasets require an exact cve_id filter. Unmatched CVEs yield zero rows; native output retains the upstream envelope.

Verification: `octobus-impl`. The stock R13h parity runner now binds the custom URL fields and executes the pinned reference offline. Its full-URL binding replaces the native path with `/`; the report retains this request-path difference. An absent optional API key also differs from SFP’s empty `apiKey` header; conditional header omission needs a shared executor extension. See `tests/parity/report.json`; no live vendor calls or request-equivalence claims are made.

The local mock is `intel/nist-nvd-v2`. It follows the native HTTP contract with deterministic synthetic data and no preseeded story IOC. IOC methods answer only caller-supplied targets; synthetic content is not threat intelligence evidence.

## Reproduce

```sh
./bin/secfabric pkg validate packages/intel/nist-nvd-v2
./bin/secfabric pkg test packages/intel/nist-nvd-v2
GOTOOLCHAIN=local GOFLAGS=-p=2 go test ./internal/mock/vendors/intel/nist/nvd-v2
```

Offline cases assert native outputs, errors, complete readonly chains, exact IOC/CVE translation and fixed-clock normalized rows. The package needs no additional Go or npm dependency.
