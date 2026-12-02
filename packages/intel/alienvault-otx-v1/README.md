# AlienVault OTX

Native Apache-2.0 SFP package, independently authored from protocol facts in OctoBus `fe5f59b`. No OctoBus source, protobuf text, documentation or dependency is distributed.

## Configuration and contract

Set `base_url` to `https://otx.alienvault.com/api/v1` or a compatible same-origin local mock. CheckIP is ip.general followed by ip.malware; CheckDomain is domain.general followed by domain.malware. The custom readonly capabilities execute both HTTP requests. Only IPv4 is accepted by the IP method. No credential is transmitted.

General responses populate intel/ip and intel/domain with indicator identity and source. Numeric reputation remains raw: no evidenced conversion to the standard categorical reputation values exists. Malware count is available in the full capability output.

All datasets are current state: `event_time = now`. Vendor publication and observation dates retain their separate first/last-seen or updated-time meaning. Saved event windows are not pushed upstream.

## Methods and readonly bindings

| Native operation | Reference method | Readonly capability |
|---|---|---|
| ip.general | CheckIP | x-alienvault.ip.check |
| ip.malware | CheckIP | x-alienvault.ip.check |
| domain.general | CheckDomain | x-alienvault.domain.check |
| domain.malware | CheckDomain | x-alienvault.domain.check |

## Unbound matrix

| Operation class | Write binding | Reason |
|---|---|---|
| All listed operations | None | The evidenced API methods are readonly. No state-changing vendor method, protection change, or rollback contract is asserted. |

## Limits and verification

Exact ioc_value filters are required for dataset calls. Set probe_target to a known IPv4 indicator. The native capability returns both general and malware objects, preserving fields rather than projecting a protobuf summary.

Verification: `octobus-request`. All mapped request sequences match the pinned runtime. Output differences remain visible in report.json: OTX projects/renames and combines two responses; InternetDB adds a protobuf success message. See `tests/parity/report.json` and `tests/parity/README.md` for the actual run and differences. No live vendor calls were made.

The local mock is `intel/alienvault-otx-v1`. It follows the native HTTP contract with deterministic synthetic data and no preseeded story IOC. IOC methods answer only caller-supplied targets; synthetic content is not threat intelligence evidence.

## Reproduce

```sh
./bin/secfabric pkg validate packages/intel/alienvault-otx-v1
./bin/secfabric pkg test packages/intel/alienvault-otx-v1
GOTOOLCHAIN=local GOFLAGS=-p=2 go test ./internal/mock/vendors/intel/alienvault/otx-v1
```

Offline cases assert native outputs, errors, complete readonly chains, exact IOC/CVE translation and fixed-clock normalized rows. The package needs no additional Go or npm dependency.

The readonly `connectivity.probe` operation reads `config.probe_target` in its HTTP request. Its probe input is an empty object because SFP v1 probe inputs are static. It uses the same native lookup endpoint without changing the required input of the public lookup operation. This additional raw alias has offline request coverage; it does not claim a new runtime parity observation.
