# REST data source acceptance

Build the current binary, then run the acceptance against a new private instance:

```sh
export GOTOOLCHAIN=local GOFLAGS=-p=2
export TMPDIR=$(mktemp -d /tmp/secfabric-r17-XXXXXX)
make build
make datasource-acceptance
```

The target runs `go run ./tools/datasourceacceptance --binary bin/secfabric --browser`.
Chromium must already be installed for the project's Playwright version. Omit
`--browser` for the REST-only run; `--output <directory>` redirects reports.
No existing server URL or database is accepted. The tool owns every listener,
starts `serve` with auto-install disabled and fresh metadata, installs every
eligible catalog package through REST, and creates one device per package.
The outbound proxy allows only the exact mock addresses owned by this run.
All listeners bind to `127.0.0.1:0`; reserved ports 8080–8083 are rejected.
The tool terminates serve and closes mocks on completion, error or signal.

Input recipes reuse Demo credential builders and authored fixture inputs. They
never use fixture responses as results. Legacy mocks without a Demo spec use the
same synthetic bootstrap values as the mock audit, restricted to schema fields.
Lookups retain required filters; inventory reads drop optional fixture filters.
Each dataset checks its own source, even when the requested kind/subtype also
selects another dataset on that device. Federation verifies the complete set of
expected device/dataset pairs and reports one group per device. A repeated pair,
missing source, mapping error or unexplained upstream failure fails the run.
Serialized result rows, device selectors, kind/subtype and aggregate counts are
checked as well. Federation uses a bounded recent 25-hour window; older static
fixtures can have zero matches there and are proved nonempty individually using
their authored time windows.

CMDB packages also execute `asset.lookup` with a synthetic IP and check the
normalized ownership fields against independently authored mock expectations.
Raw upstream records alone do not satisfy this check.

Results go to `docs/catalog/datasource-acceptance.{json,md}`. The exemption
registry is validated with the mock audit's strict parser and evidence checks;
only an exact package/check/status/reason match is accepted. Truncation is
recorded, never claimed as full retrieval. No credentials, raw rows, error
messages, random addresses or session IDs are written into the reports.

`--browser` launches Chromium on the same instance after all REST checks. It
performs real UI searches for all six catalog groups, checks source grouping and
dataset details, inspects grouped catalog contents, and rejects page errors and
horizontal overflow. Screenshots and assertions go to `docs/rounds/assets/r17/`.

Unit tests: `go test ./tools/datasourceacceptance ./internal/mockaudit` with the
same environment. Mock results do not certify production device compatibility.
