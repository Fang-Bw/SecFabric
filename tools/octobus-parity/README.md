# Local OctoBus parity checks

This tool is independently implemented secfabric code. It records the requests sent to a local upstream by a reference service and by the real SFP executor, then compares every recorded request and the complete JSON result. No OctoBus code, protobuf definitions, SDK, or dependency is included in this directory.

## Run

Use the toolchain and `TMPDIR` prescribed by `AGENTS.md` and `AGENTS.local.md`. Point `OCTOBUS_REFERENCE` at a read-only checkout; case `sourceRef` commits must match that checkout.

```sh
export GOTOOLCHAIN=local GOFLAGS=-p=2
export TMPDIR="$(mktemp -d /tmp/secfabric-parity-env-XXXXXX)"
export OCTOBUS_REFERENCE='<read-only-reference-checkout>'
# Optional reference-only compiler override, when the pinned checkout requires it:
export OCTOBUS_GO='<approved-reference-go-binary>'
export OCTOBUS_GOROOT='<matching-reference-goroot>'
GOTOOLCHAIN=local go run ./tools/octobus-parity -prepare-deps -npm-cache "$TMPDIR/npm-cache" \
  packages/waf/chaitin-safeline-v1-0-0 \
  packages/firewall/sangfor-af-v8-0-85
GOTOOLCHAIN=local go run ./tools/octobus-parity -npm-cache "$TMPDIR/npm-cache" -logs .cache/parity \
  packages/waf/chaitin-safeline-v1-0-0 \
  packages/firewall/sangfor-af-v8-0-85
```

The current pinned reference also needs Node/npm and `protoc` on `PATH`. Install missing reference tools in an approved temporary directory or cache; do not install them globally or add them to secfabric dependencies. `-prepare-deps` reads the selected fixtures' exact `reference.runtimeDependencies` pins and downloads them using npm with lifecycle scripts, audit and funding requests disabled. It does not build or start reference code and does not need `OCTOBUS_REFERENCE`. Pass the same dedicated `-npm-cache` directory to preparation and execution; its default is `$TMPDIR/secfabric-parity-npm-cache`. Transitive dependencies follow npm resolution. Include missing runtime/build dependencies as explicit pins instead of fetching SDKs to inspect their implementation. Runtime installs are offline (`npm_config_offline=true`, `GOPROXY=off`); an incomplete cache fails the run instead of enabling network access. Dependency downloads must be a separate preparation step, never a reason to disable isolation.

On macOS every reference gateway and CLI runs through the system `sandbox-exec`. Its mandatory policy denies outbound IP networking except destinations matched by macOS `localhost`, excludes ports 8080–8083, and is inherited by service subprocesses. This OS matcher includes the machine's own interface addresses, not only loopback addresses; the port exclusions apply to those addresses too. Proxy environment variables are removed. Cases and environment variables cannot disable this policy, and a sandbox launch failure has no unconfined fallback. Linux and other platforms currently return an explicit isolation-unavailable error without starting the reference process. The sandbox is a network boundary, not a general-purpose untrusted-code filesystem sandbox.

R13g review found that the original unfiltered `(deny network-outbound)` and nested localhost exceptions did **not** enforce port exclusions. The corrected profile uses `(deny network-outbound (remote ip "*:*"))`, then allows `localhost:*`, then explicitly denies each fixed protected port. The policy builder can only append numeric denied ports; it cannot remove the fixed set. `TestReferenceIsolationRejectsAdditionalLocalPort` creates two random listeners P and Q, appends P to the deny set, and checks that the sandboxed process and its descendant get `EPERM`/`EACCES` for P via loopback, `localhost`, and a local interface address while Q remains reachable. The existing gateway/CLI test also checks denial of the RFC 5737 address `192.0.2.1`. Tests never connect to protected ports or vendor hosts; fixed port membership is checked without a connection.

The command copies reference files to `$TMPDIR/secfabric-octobus-*`, builds the reference gateway there with `GOTOOLCHAIN=local`, starts it on an allocated IPv4 loopback port, imports the case's service, and invokes its Connect RPC. Service dependency installation occurs only in the temporary reference environment. It does not alter the reference Go directive or download a Go toolchain automatically. `OCTOBUS_GO` and `OCTOBUS_GOROOT`, when set, apply only to the reference build subprocess; the parity tool and SFP executor continue using secfabric's Go 1.24. Without overrides, the reference build uses `go` from `PATH` and the inherited `GOROOT`. `GOWORK=off` isolates the reference build from parent workspaces. Existing `node_modules`, `.git`, and `.env` are excluded; symlinks and special files are rejected. It records before/after SHA-256 fingerprints of the traversed reference paths, modes and contents. Reports record the runner Go version separately from the actual reference binary's embedded Go version, plus every case's firmware notes.

Each case gets a fresh recording upstream and SFP executor, so session login requests are part of the comparison. Reference configuration keys `endpoint`, `restBaseUrl`, `baseUrl`, `host`, and `base_url`, when present, are replaced with the recording URL. The SFP `base_url` is replaced with the same URL. A reference RPC input or setup input can explicitly place `$upstream` in one of those top-level endpoint keys; only that exact placeholder is expanded, leaving business fields and nested values unchanged. Long-running reference instances and the gateway process group are stopped; on-demand services do not receive unsupported `instance stop` commands; the temporary copy is removed. The client refuses non-loopback endpoints, redirects, and reserved ports 8080–8083, including noncanonical numeric spellings.

Results are written to each package's `tests/parity/report.json`. Exit zero means all cases passed; differences, runtime failures, and blocked builds return nonzero. Build/gateway logs go to `-logs`. A blocked case has no recorded reference request or equivalence claim. The tool never changes catalog verification grades.

Report writing redacts both sides' declared secret trees, including nested values and common JSON, URL, base64, and Basic authentication encodings. Comparison happens before this output projection: differing credentials still produce a difference even though their displayed values are masked. Gateway output is held in memory until process shutdown, then redacted before any log bytes are written; a log above 8 MiB is discarded with an explicit notice. Copied diagnostic logs are also redacted. Continue using obviously fake fixture credentials; redaction is not permission to commit real credentials in case files.

## Cases

Place independently authored JSON files beside `report.json`; that report is excluded when loading cases. The current package examples are executable case specifications. Each case contains:

| Field | Meaning |
| --- | --- |
| `name`, `note` | Stable case identifier and optional limitations |
| `sourceRef` | `octobus@<commit>:services/<service>#<Method>` |
| `upstreamTLS` | Start an HTTPS recording upstream when the reference protocol requires TLS; both implementations still use the same loopback recorder |
| `reference.endpointBindings` | Explicit flat config field → `url`, `url-keep-path`, `host`, or `hostport`; only these fields are rewritten, including custom names. `url-keep-path` requires an absolute HTTP(S) URL in the original config and replaces only its origin, preserving escaped path and query; user info and fragments are rejected. An empty object disables legacy inference. Exact `$upstream` placeholders in the same top-level input fields also expand. Cannot be combined with `endpointFormat` |
| `reference.endpointFormat` | Explicit `hostport` or `host-port` for host-only bindings; omitted bindings keep full URL replacement |
| `reference.service` | Reference service directory name; path traversal is rejected |
| `reference.method` | Connect service and method, separated by `/` |
| `reference.input/config/secret` | Reference request and service bindings; use obviously fake credentials |
| `sfp.operation/input/config/secret` | Equivalent SFP operation and inputs; do not rewrite actual operation semantics in the tool |
| `upstream` | Routes with `method`, `path`, HTTP `status`, and synthetic JSON `body` |
| `masks` | Explicit scalar JSON pointers and reasons for volatile values |

Use documentation IP ranges, invented identifiers, and fixed dates. Responses must be authored here, based only on protocol facts; do not copy reference fixtures. Each route is matched by method and path. Unknown routes fail the case. Avoid fixtures that need varying responses for repeated requests to the same route; this initial recorder returns one deterministic response per route.

## Semantic comparison

The comparison root is `{"requests":[...],"output":...}`. Requests retain method, escaped path, query keys and repeated values, every recorded header, and JSON body. Header names are lowercase. `byteEqual` compares the canonical recorded JSON before rules and masks; it is not a comparison of HTTP framing or JSON whitespace. `semanticEqual` compares after explicit rules and volatile masks. Array order, absent parents, null, scalar types and exact large integers remain significant.

Global rules ignore only the declared transport/tracing headers listed with reasons in every report: Accept, User-Agent, Accept-Encoding, Connection, Content-Length, Sec-Fetch-Mode, X-Request-ID, X-Engine-Instance and X-Correlation-ID. Accept-Language is ignored only when its value is the neutral wildcard emitted by Node fetch; concrete language preferences remain compared. Authentication headers, cookies, request methods and paths cannot be ignored. Signatures may only use the independently validated rule below.

Scalar representation rules apply only to output; request field types and presence remain exact. A package can add `tests/parity/profile.yaml` with a `rules` list. Every rule requires a unique `id`, `type`, factual `reason`, and optionally an exact `operations` list:

- `ignore-header`: `header` must be in the fixed nonsemantic allowlist.
- `proto3-default`: an explicit scalar `path` and zero/false/empty-string `default`. Missing parents, nulls, containers and nondefault values are never equated. Array-member patterns may name the same field on each item.
- `absent-null`: an explicit optional output leaf whose pinned RPC omits an upstream JSON null. Both parent objects must exist; only missing versus null is equated. Strings, booleans, containers and errors with content remain different. Apply only to individually evidenced fields, not entire envelopes.
- `int64-string`: explicit scalar `path`; equates a signed 64-bit JSON integer with its canonical decimal string. Exponents, fractions, leading zeroes and overflow are rejected.
- `output-map`: `from` reference output path to `to` SFP output path. Moves the complete value, preserves unknown siblings and rejects collisions. Wrappers can be removed only when they contain no other fields. Paired array-member patterns must retain the same array and index; array order and length cannot change.
- `json-string`: an explicit output `path` containing a complete JSON string on each side. Decodes both strings before comparison; unknown fields, scalar types, nulls and array order remain significant. Malformed JSON is an error. Wildcards are rejected.
- `checked-duplicate`: explicit `from` reference output and `to` SFP output paths. Removes the reference value only after verifying complete equality with the SFP value. Unknown or different nested fields fail the rule; the rest of the reference result still participates in comparison. Wildcards are rejected.
- `signature-recompute`: `algorithm` is one of `huawei-sdk-hmac-sha256`, `hress`, `atrust-hmac-sha256`, `onesig-hmac-sha1`, `qingteng-sha1`, `nsfocus-waf-v3`, `tencent-tc3-hmac-sha256`, `volcengine-hmac-sha256`, `baidu-bce-v1`, or `ctyun-eop-hmac-sha256`. Both observations must contain the same number of requests, with equal methods, paths and JSON body semantics. Using the same fake fixture credentials, the tool verifies each signature over its own transmitted bytes and required signing inputs. Only then are its cryptographic fields replaced for semantic comparison. Query and ordinary header differences remain compared. Each request records a `signatureProofs` entry with algorithm, rule ID, body SHA-256 values and both validation results. These proofs establish the specified algorithm's behavior, not additional cryptographic coverage: OneSIG signs its API key and timestamp, not its body. Raw body bytes and credentials are never added to the report.

Cloud signing rules accept the following recorded header profiles. Header names are lowercase; duplicate or missing signed header values fail verification. Credentials are fake fixture values only. Identity fields may come from `sfp.config` when absent from `sfp.secret`; signing keys must come from `sfp.secret`.

| Algorithm | Fixture identity / key | Signed headers and scope |
| --- | --- | --- |
| `tencent-tc3-hmac-sha256` | `secret_id` / `secret_key` | `content-type;host`, optionally followed by `;x-tc-action`; UTC date / service / `tc3_request` |
| `volcengine-hmac-sha256` | `access_key_id` / `secret_access_key` | `content-type;host;x-content-sha256;x-date`; UTC date / region / service / `request` |
| `baidu-bce-v1` | `access_key` / `secret_key` | `content-type;host;x-bce-date`; `bce-auth-v1` identity / UTC timestamp / positive expiration seconds |

TC3 and Volcengine verify the SHA-256 of each captured body. Volcengine also checks `x-content-sha256`. BCE's supported profile does **not** authenticate body bytes; body semantics still participate in comparison, and the proof's body hashes describe the observations only. All three rules require matching captured Host values and check timestamps and credential scope before replacing signature and volatile timestamp fields. Service, region, expiration, credential identity, signed-header selection and ordinary business fields remain compared. Paths use the captured escaped path; query names and values use RFC 3986 escaping and sorted encoded pairs, including repeated parameters. No current-time expiry check is applied to these offline historical fixtures.

BCE derives its second HMAC key from the hexadecimal **text** of the first HMAC, as implemented by the official `github.com/baidubce/bce-sdk-go` v0.9.253 (`auth/signer.go`). The pinned `octobus@fe5f59b:services/baiduwaf__waf-web-template` reference and B2 package use the raw intermediate bytes instead. That variant fails this rule; it is not silently accepted as standard BCE. The merged B2 package corrected its own BCE derivation; the pinned reference defect remains explicit and must not be normalized away. Synthetic golden vectors are literal values calculated independently with Python and cross-checked with OpenSSL; no production verifier generates its own expected signatures.

Example:

```yaml
rules:
  - id: record-count-int64
    type: int64-string
    operations: [events.list]
    path: /output/count
    reason: The reference protobuf declares this response field as int64.
```

JSON pointers use `~1` for `/` and `~0` for `~`. Scalar rule wildcards match array indexes only. Rules never mutate original report observations. Reports include `byteDifferences`, semantic `differences`, and each case's `appliedRules`.

Volatile masks are limited to explicitly declared timestamp/nonce request inputs (the allowlisted headers, query fields or direct body fields). They require a reason and matching scalar values on both sides. Signatures, credentials, output timestamps and business expiry fields cannot be masked. Signature recomputation requires captured bytes and cannot be invoked as an ordinary scalar normalization rule. Original `byteDifferences` remain visible even when semantic comparison passes.

## Reference setup and evidence

`reference.setup` optionally names RPCs invoked on the same fresh reference instance before the tested call, for protocols requiring explicit login. All setup requests remain part of the recorded comparison. Upstream routes may declare synthetic response `headers`, for example a session cookie.

`reference.runtimeDependencies` declares exact registry versions. In the disposable manifest the tool fills missing declarations or pins existing registry ranges (`^`, `~`, `*`); a different existing exact version, workspace or URL dependency cannot be overridden. Conflicting pins for one service fail. `referencePreparation` records every chosen pin. `workspace:` dependencies resolve to exactly one named package inside the copied checkout and become local `file:` paths. npm `install-links=true` materializes them as real package directories because the reference runtime importer drops symlinks. Their declared runtime and development dependency ranges use matching fixture pins. npm install ignores reference lockfiles whose registry URLs may differ from the prepared cache, and their declared build scripts run offline under the same mandatory sandbox. Missing caches fail closed. Literal relative JavaScript imports outside a service are carried unchanged in a temporary bundle preserving reference-root layout; escaping imports, symlinks and missing files fail. Neither the original checkout nor implementation/protobuf source is rewritten. This preparation is not evidence about a real appliance.

After import, the tool uses the compiled reference descriptor to validate and encode each RPC input as proto3 JSON. Unknown fields and wrong types fail before that RPC. Ordinary field nulls become absent, defaults are omitted, and int64 values retain exact decimal strings; a `google.protobuf.Value` null remains null. This cannot repair a reference **response** containing an invalid Value oneof. Keep that error and the recorded upstream requests; do not delete legitimate response nulls to manufacture parity.

Setup results can be used by later steps or the final RPC through an exact object `{"$setup":"/0/sessionToken"}`. The index selects an earlier setup result from this case only; the rest is an RFC 6901 JSON Pointer (`~1` for `/`, `~0` for `~`). Missing/future references, invalid escapes, wildcards and sibling keys fail before the dependent RPC. Values retain their JSON types. They live in memory for this case, are compared unchanged, and are redacted from observation/error projections and diagnostic logs; case identity and verdict metadata remain intact. For example:

```json
{
  "setup": [{"method":"Answer_Platform.Answer_Platform/Login","input":{}}],
  "method":"Answer_Platform.Answer_Platform/GetSystemStatus",
  "input":{"session_token":{"$setup":"/0/sessionToken"}}
}
```

The Answer acceptance uses a temporary copy of the batch fixture so that this shared-tool round does not publish changes to a batch package. A successful setup chain establishes callable reference coverage, not semantic equivalence of its full outputs.

A case may instead declare `referenceUnavailable` with a concrete explanation when an existing mapped operation has no corresponding reference RPC. Such cases retain the SFP operation and source provenance but contain no callable reference method or setup. They report `unavailable`, never a successful comparison.

Every dataset operation and every capability step/snapshot/verify/rollback operation must have cases, and all its cases must pass semantic comparison. The report includes the complete operation coverage and `allMappedOperationsEqual`; a missing, unavailable, failed or differing mapped case prevents promotion to `octobus-parity`. The tool does not change the catalog grade automatically. Cross-firmware differences remain explicit.

The eight-package R12a reports under each package's `tests/parity/report.json` contain actual local reference runs against independently authored synthetic upstreams. They are not real-device verification. See `docs/rounds/R12a-report.md` for final counts, remaining differences, reference failures and the complete reviewed rule inventory.

```sh
GOTOOLCHAIN=local go test ./tools/octobus-parity -race -count=1
GOTOOLCHAIN=local go vet ./tools/octobus-parity
```

Unit tests exercise strict rules, credential/structure preservation, exact integers, coverage gates, error diagnostics, compiler isolation, temporary dependency preparation, cleanup, and SFP execution of fixtures from all eight packages. They do not substitute for running the real reference gateway. No dependency is added to secfabric.

A case may declare `reference.runtimeBinRename: {"from":"old-cli-name","to":"manifest-service-name"}` when the pinned manifest declares a sole launcher under the wrong CLI name. This changes only the entry's name in the disposable `package.json`; its existing regular `bin/<file>` path and all launcher/source/protobuf bytes are preserved. Multiple launchers, missing source names, conflicting declarations, unsafe names/paths and symlinks are rejected. The report records `bin-rename:<from>` in `referencePreparation`. The Mingyu fixture uses this explicit repair because its gateway requires the service name while the SDK requires exactly one bin entry.

The Qingteng and NSFOCUS rules obtain session signing inputs from the fixed synthetic login route returned to both clients. Login requests must match but are not reported as signed. Each business signature is independently checked against its transmitted body or decoded query before its signature and volatile timestamp/nonce fields are normalized. Credentials, identity headers, routes, query semantics and business fields remain compared.

To reproduce the Answer setup acceptance without editing a batch package, copy
`packages/ndr/chaitin-answer-platform-v25-05-001` into an approved temporary
directory, replace only its `tests/parity/get_system_status.json` with
`tools/octobus-parity/testdata/answer-session.json`, prepare its declared
runtime dependencies, and run parity on that copy. The other original cases
remain unchanged; inspect the `get_system_status` case for successful Login
and the subsequent authenticated RPC. The expected full comparison is
`different`, not a claim of output equivalence. R13h also exercised all 14
previously unavailable methods using corrected temporary inputs; those
observations do not update the batch package's published verification grade.

Cache preparation and offline reference npm installs do not auto-select peer
dependencies (`legacy-peer-deps=true`); pin any required peers explicitly in
`runtimeDependencies`. This also avoids npm 10 peer resolution failures with the
pinned workspace SDK development tools. Compilation and real service execution
still fail if a required dependency is missing or incompatible. Network isolation
and offline cache enforcement remain mandatory.

### Form and EOP comparisons

A recorded request with exactly one valid Content-Type of
`application/x-www-form-urlencoded` (parameters allowed) compares decoded keys
and values. Ordering between keys and equivalent percent encodings do not matter;
each key's repeated value order and empty-versus-missing distinction still do.
Malformed form bodies stay raw; no partial decoding is accepted. Other media
types are unchanged. Original observations and byte differences remain in reports.

`ctyun-eop-hmac-sha256` verifies AccessOne EOP against synthetic `ak` / `sk`.
It derives raw HMAC keys from date, access key, then calendar day, and verifies
the signed request-id/date, canonical query, and SHA-256 of transmitted body
bytes. Only verified EOP authorization, date and request-id are normalized.
Ordinary headers and query order remain compared; method/path/body equality
is required separately because EOP does not sign method or path. No new masks
are allowed. Protocol facts: `octobus@fe5f59b:services/ctyun__accessone#QueryDomainList`.
Independent Python hashlib/hmac vectors cover JSON serialization differences,
repeated and escaped query values, an empty GET body, and tampering.
