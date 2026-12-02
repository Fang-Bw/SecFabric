# Shodan InternetDB

Native Apache-2.0 SFP package, independently authored from protocol facts in OctoBus `fe5f59b`. No OctoBus source, protobuf text, documentation or dependency is distributed.

## Configuration and contract

Set `base_url` to `https://internetdb.shodan.io` or a compatible same-origin local mock. ip.lookup addresses the IP as one escaped path segment; IPv4 and IPv6 are accepted. No credentials are transmitted.

The intel/ip dataset maps returned ip and tags. Ports, hostnames, CPE and vulnerability identifiers remain raw; open ports alone never create a malicious reputation.

All datasets are current state: `event_time = now`. Vendor publication and observation dates retain their separate first/last-seen or updated-time meaning. Saved event windows are not pushed upstream.

## Methods and readonly bindings

| Native operation | Reference method | Readonly capability |
|---|---|---|
| ip.lookup | LookupIP | x-shodan.ip.lookup |

## Unbound matrix

| Operation class | Write binding | Reason |
|---|---|---|
| All listed operations | None | The evidenced API methods are readonly. No state-changing vendor method, protection change, or rollback contract is asserted. |

## Limits and verification

Exact ioc_value filters are required for dataset calls. Set probe_target to a known IP with a record. An upstream 404 remains SF_UPSTREAM_NOT_FOUND; the adapter does not claim a missing record is safe.

Verification: `octobus-request`. All mapped request sequences match the pinned runtime. Output differences remain visible in report.json: OTX projects/renames and combines two responses; InternetDB adds a protobuf success message. See `tests/parity/report.json` and `tests/parity/README.md` for the actual run and differences. No live vendor calls were made.

The local mock is `intel/shodan-internetdb-v1`. It follows the native HTTP contract with deterministic synthetic data and no preseeded story IOC. IOC methods answer only caller-supplied targets; synthetic content is not threat intelligence evidence.

## Reproduce

```sh
./bin/secfabric pkg validate packages/intel/shodan-internetdb-v1
./bin/secfabric pkg test packages/intel/shodan-internetdb-v1
GOTOOLCHAIN=local GOFLAGS=-p=2 go test ./internal/mock/vendors/intel/shodan/internetdb-v1
```

Offline cases assert native outputs, errors, complete readonly chains, exact IOC/CVE translation and fixed-clock normalized rows. The package needs no additional Go or npm dependency.

The readonly `connectivity.probe` operation reads `config.probe_target` in its HTTP request. Its probe input is an empty object because SFP v1 probe inputs are static. It uses the same native lookup endpoint without changing the required input of the public lookup operation. This additional raw alias has offline request coverage; it does not claim a new runtime parity observation.
