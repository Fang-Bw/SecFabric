# Readonly device verification

Run offline checks first, then run a package's reviewed live suite:

```sh
secfabric pkg test packages/hids/qingteng-hids-v3-4
secfabric pkg test packages/hids/qingteng-hids-v3-4 --live --env-file .cache/live/device.env --product-version 3.4.1.58
```

The env file is local data, never a shell script. It must be a regular file with mode `0600`. Use `SF_CONFIG_<UPPERCASE_CREDENTIAL_NAME>` for configuration and `SF_SECRET_<UPPERCASE_CREDENTIAL_NAME>` for secret credentials. Names are converted to lowercase; connector defaults and credential schema validation apply. Boolean configuration accepts `true` and `false`. Do not commit this file. Example values below are synthetic:

```dotenv
SF_CONFIG_BASE_URL=https://device.example
SF_CONFIG_USERNAME=fake-reader
SF_SECRET_PASSWORD=fake-password
SF_CONFIG_TLS_VERIFY=true
SF_CONFIG_SYSTEM_TYPE=linux
```

For a token connector use `SF_SECRET_TOKEN`. Use a version that identifies the product actually tested, not the SFP package version. The version defaults to `metadata.productVersions` only when that value is a single dotted version.

## Live cases

`tests/live/*.yaml` contains a `live` array. Each case selects one `operation`, `dataset`, or readonly `capability`. Inputs are literals or references to fields of the first record from an earlier case. References remain in memory; no record IDs enter the report.

```yaml
live:
  - dataset: asset-host
    expect:
      allowEmpty: false
      fields: {host_name: string, host_ip: string}
      optionalFields: {os_version: string, online: boolean}
  - operation: detail.read
    inputFrom:
      id: {case: 0, field: id}
    expect:
      allowEmpty: true
      fields: {status: string}
```

Required fields must be present and have the declared type on every observed record. Optional fields may be absent/null but, when present, must have the declared type. Allowed types are `string`, `number`, `boolean`, `object`, and `array`. Exact top-level field names take priority over dotted nested paths. A successful empty dataset verifies the request/envelope, not field coverage. An empty dependency is recorded as unexecuted and never promotes the dependent target. Datasets also run the same normalization used by data search; any normalization error fails the case.

All cases are preflighted before network access. Mutation operations and capabilities, hidden operations, and mutation steps are rejected. A separate executor guard enforces readonly calls; there is no override flag. Authentication requests may acquire a session; suites must only use authentication and queries documented as having no application side effects. GET alone is not proof of readonly behavior: never label refresh, scan, or task-start endpoints readonly.

Live execution is sequential, limited to 2 requests/second, 5 records and 1 page per operation, a 30-second case deadline, a 20-second HTTP timeout, and a 2 MiB response cap. Unpaginated endpoints remain subject to the response cap and deadline. Local ports 8080–8083 are reserved and rejected by the env reader. Local mock tests use random ports.

## Evidence and privacy

The command writes a value-free `tests/live/report-<version>.json` containing operation/dataset/capability identifiers, success and execution flags, declared field coverage, normalization error counts, and observed record magnitude. Errors are fixed categories; upstream error messages, exact totals, addresses, account names, IDs, and response values are not report fields. The command exits nonzero if any case fails.

Execution results are stored privately under `.cache/live/<package>/case-<index>.json`. These are redacted executor results, not wire captures; failed response mapping may omit the body. Never commit, screenshot, or publish this cache. The cache is overwritten by the next run for the same package.

Reports carry a SHA-256 digest over connector, operation, dataset, binding, and live case definitions. Changing executable definitions invalidates prior evidence. Loading a matching report marks each successful, executed target as `device` with its product version. Failed or unexecuted targets retain their prior level, even when other targets pass. Package verification takes the highest achieved level; inspect the individual targets and full report before inferring coverage. Offline tests cannot produce device evidence.

Numeric configuration is decoded according to the connector credential schema:
integer/number properties accept numeric text. String identifiers (including
leading zeroes) and secrets remain strings. References to a dataset select its
normalized first row, so a later `ticket.read` can use its string `ticket_id`.
Legacy vendor-field references fall back to the original source row retained
in memory when the field is absent; explicit normalized fields take precedence.
Scalar readonly capability outputs are checked as one record. Empty dependencies
remain unexecuted; a successful empty response proves only the request/envelope.

Laboratory write checks are a separate development tool, documented in
[`tools/labverify/README.md`](../tools/labverify/README.md). They use the real
binary and governed changes without altering readonly live preflight or the
executor's readonly boundary. Only this tool emits `tests/lab/report-<version>.json`
write evidence (D40), bound to connector, operation and binding definitions.
Passing plan/apply/verify/rollback promotes the corresponding binding to `device`;
declared irreversible bindings require successful plan/apply/verify and retain
an irreversible label. Failed or unexecuted bindings remain at their prior level.
Any executable definition change invalidates that evidence. Reports are reviewed
package evidence, not cryptographic attestations. Offline and readonly test
commands cannot produce write evidence.

The laboratory tool's BlueKing CMDB gateway-header adapter records partial API-layer
results only in `docs/catalog/lab-verification.*`. Gateway authentication remains
unverified; proxy runs never emit a promotable `tests/live/report-*.json`.
