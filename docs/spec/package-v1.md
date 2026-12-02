# SecFabric Package v1

Status: implemented by the R2 execution kernel. This specification is for package
authors. SFP is a declarative HTTP integration format; packages cannot run Go,
JavaScript, shell commands, or arbitrary plugins. Capability bindings are parsed
and checked in R2; the R2 CLI skips capability execution.

The R4/D15 authentication extensions retain `apiVersion: secfabric.io/v1` and
the existing authentication strategies. They add optional pre-login requests,
signature context fields, and CEL functions without requiring new fields in
existing packages. Omitting `session.before` keeps the single-login flow.
Packages using these additions require an engine that implements D15.

## 1. Distribution and identity

A package is a directory or a `.sfpkg` gzip-compressed tar archive. Archive paths
are relative to the package root, with no enclosing directory required.

| Path | Requirement | Purpose |
| --- | --- | --- |
| `package.yaml` | Required | Identity, origin and engine compatibility |
| `connector.yaml` | Required | HTTP settings, credentials, authentication and templates |
| `operations/*.yaml` | At least one operation | Vendor-specific operations |
| `capabilities.yaml` | Optional | Normalized capability bindings and vendor capability definitions |
| `tests/probe.yaml` | Required | Connection and version probe |
| `tests/cases/*.yaml` | Required for every mutation | Offline operation/capability cases |
| `tests/**/*.yaml` | Accepted | Additional fixtures; `tests/live/` is stored but not executed in R2 |
| `README.md` | Required | Author and operator instructions |
| `LICENSE`, `NOTICE` | Required for converted packages | Upstream licensing and attribution |
| `CONVERSION_REPORT.md`, `conversion-report.json` | Optional | Conversion provenance |

Other regular files generate warnings and are ignored. Rejected entries include
absolute paths, any `.` or `..` path component, backslashes, drive/scheme prefixes,
symlinks, hard links, device files, and duplicate archive paths. The loader reads
into memory and never extracts archive entries to disk. The root itself cannot
be a symlink. Limits are 2 MiB per file, 20 MiB total uncompressed file content,
and 500 files; ignored regular files also count toward those limits.

The digest is SHA-256 over accepted files in lexicographic path order. For each
file, hash its UTF-8 slash-separated relative path, a single NUL byte, then its
original content bytes. There is no extra newline or separator after content.
Tar metadata, gzip timestamps and ignored files do not participate. Equivalent
directory and archive inputs have the same digest. Changes to comments, README
or fixture bytes change the digest. Immutable name/version storage is provided
by the package-management layer in a later round.

Seven [draft-2020-12 schemas](schemas/) are embedded in the binary and validate the
same files published here. Unknown protocol fields and duplicate YAML keys are
rejected. JSON Schema fragments cannot fetch external references; use local
`$defs` and `#` references. JSON-compatible YAML is accepted, including anchors
in fixtures. Use an explicit mapping for ordered signature variables.

## 2. `package.yaml`

| Field | Type | Rules |
| --- | --- | --- |
| `apiVersion` | string | Exactly `secfabric.io/v1` |
| `kind` | string | Exactly `Package` |
| `metadata.name` | string | `^[a-z0-9]+(-[a-z0-9]+)+$`, e.g. `demo-firewall` |
| `metadata.version` | string | SemVer, including valid prerelease/build suffixes |
| `metadata.displayName`, `description` | `{en?, zh?}` | Localized author text |
| `metadata.vendor`, `product` | string | Vendor and product identifiers |
| `metadata.productVersions` | string | Supported firmware range, descriptive in R2 |
| `metadata.deviceTypes` | string array | Device categories |
| `metadata.license` | string | SPDX license identifier |
| `metadata.redistributable` | boolean | Whether the package may be redistributed |
| `metadata.source.kind` | enum | `native` or `converted` |
| `metadata.source.from` | enum | `flocks`, `octobus`, `openapi`, `manual` |
| `metadata.source.ref`, `upstreamLicense` | string | Source reference and license |
| `metadata.maintainers` | array | Objects with `name`, optional `email` and `url` |
| `spec.engine` | string | Engine compatibility range, descriptive in R2 |

`apiVersion`, `kind`, metadata name/version and `spec.engine` are structurally
required. Authors should include the other metadata for distribution. R2 does
not import third-party code or enforce firmware/engine compatibility ranges.

## 3. Expressions and values

CEL is the only expression language. All dynamic fields are compiled during
validation. Unknown functions, syntax errors and variables outside their stage
are errors. Map members are dynamic: a missing member can still be a runtime
error; guard it with `has()` or `default()`.

| Shape | Example | Behavior |
| --- | --- | --- |
| Expr | `success: resp.status == 200` | The entire string is CEL |
| Template string | `path: /groups/${input.id}` | Evaluate each interpolation and concatenate |
| Value | `body: {ips: '${input.ips}'}` | A whole-string interpolation preserves the result's type |
| Whole-value expression | `body: {$expr: "{'name': input.name}"}` | `$expr` must be the only key |

Values recurse through maps and arrays. `$${` emits a literal `${`. Interpolation
recognizes nested CEL map literals, quoted/raw/triple-quoted strings and line
comments. Path interpolations use `url.PathEscape` independently for each result;
`a/b` becomes `a%2Fb`. Do not pre-escape interpolated path segments. A path is
always a string, including when it consists of one interpolation.

### Stage variables

`now` is a timestamp and `config` is available in every stage. Other namespaces
are dynamic maps/values. `now` is captured once per invocation.

| Stage | Additional variables |
| --- | --- |
| Authentication settings, `session.before` requests and login request | `secret`, `auth` |
| Request/template construction | `input`, `secret`, `auth`, `op` |
| Signature variables and headers | `input`, `secret`, `vars`, `request` |
| Before/login success and extraction, and relogin condition | `resp`, `auth` |
| Operation/template response mapping and pagination cursor extraction | `input`, `resp` |
| Capability input/precheck/steps/output/rollback | `cap`, `steps` |
| Capability verification assertion | `cap`, `steps`, `result` |
| Probe assertions/version expression and offline assertions | `input`, `result`, `output` |

`op.params` contains evaluated request-template parameters. During a login
sequence, `auth` contains values extracted by completed earlier requests; it
starts as an empty map. Business requests see the combined before/login
extraction map. Each request's success and extraction expressions see the
pre-extraction `auth` snapshot, as described under Session authentication.
`auth` is not available in operation response mappings, signature expressions,
capability bindings, or result assertions. `secret` remains unavailable in
before/login response expressions and relogin conditions.

`request` contains the pre-signing `method`, escaped `path`, serialized `query`,
`bodyText`, `host`, lowercase-keyed `headers`, and sorted `headerNames`; the
snapshot boundary is defined under Signing. `resp` always means the raw
HTTP response: numeric `status`, header strings (canonical and lowercase keys),
and parsed `body`. It is available only while mapping HTTP responses (including
pagination cursor extraction) and checking/extracting login responses or deciding
whether to relogin.

`result` means the mapped operation result: `data`, `items`, `total`, `status`,
`latencyMs`, `truncated`, `pages`, and the `redacted` flag described in Security.
Use it in `verify.assert`, probe `assert`/`versionExpr`, and case `expect.assert`.
`output` remains an alias for `result.data` in offline assertions. Verification
will receive this result when capability execution is implemented.

Referencing the HTTP variable `resp` in a result stage fails package validation
with a file/field location and the migration hint:
"`resp` is only available in response mapping; use `result` here".
For example, migrate `has(resp.data.version)` to `has(result.data.version)`;
keep HTTP mappings such as `data: resp.body.data` unchanged.

The `secret` identifier is forbidden in response mappings, binding outputs,
verification assertions and probe version expressions. This uses compiled CEL
identifiers, so quoted text containing the word `secret` is harmless. Credentials
are not available in output-stage environments. Never embed real credentials in
package files or fixtures.

### Functions and limits

Standard CEL operators, comprehensions, `has`, type conversions, `timestamp` and
`duration` are available. The extension whitelist is:

| Function | Semantics |
| --- | --- |
| `uuid()` | UUID string; injectable in Go tests |
| `unixSeconds(ts)`, `unixMillis(ts)` | Integer Unix time |
| `rfc3339(ts)` | UTC RFC3339 timestamp |
| `hmacSHA256Hex(key,msg)` | Lowercase hexadecimal HMAC-SHA256 |
| `hmacSHA256Base64(key,msg)` | Standard padded base64 HMAC-SHA256 |
| `sha256Hex(s)`, `md5Hex(s)` | Lowercase digest of string bytes; MD5 is only an upstream compatibility helper |
| `hmacSHA1Hex(key: string, msg: string) -> string` | Lowercase hexadecimal HMAC-SHA1; key is the first argument |
| `hmacSHA1Base64(key: string, msg: string) -> string` | Standard padded base64 of the raw HMAC-SHA1 digest |
| `hmacMD5Hex(key: string, msg: string) -> string` | Lowercase hexadecimal HMAC-MD5, for existing device protocols |
| `hmacMD5Base64(key: string, msg: string) -> string` | Standard padded base64 of the raw 16-byte HMAC-MD5 digest |
| `aesCBCEncryptHex(key: string, iv: string, plaintext: string[, padding: string]) -> string` | Lowercase hexadecimal AES-CBC ciphertext; credential-source and size rules below |
| `aesCBCEncryptBase64(key: string, iv: string, plaintext: string[, padding: string]) -> string` | Standard padded base64 AES-CBC ciphertext with the same rules |
| `md5Base64(s: string) -> string` | Standard padded base64 of the raw 16-byte MD5 digest |
| `sha256Base64(s: string) -> string` | Standard padded base64 of the raw 32-byte SHA-256 digest |
| `utcFormat(ts: timestamp, pattern: string) -> string` | UTC formatting using the literal pattern subset below |
| `rsaOAEPEncryptBase64(pemPublicKey: string, plaintext: string, hash: string) -> string` | Randomized RSA-OAEP encryption; standard padded base64 ciphertext, subject to the bounds below |
| `base64Encode(s)`, `base64Decode(s)` | Standard padded base64; invalid input is an evaluation error |
| `urlQueryEscape(s)` | Go query escaping, including `+` for spaces |
| `urlCanonicalPath(s)` | Normalize an escaped absolute path with RFC 3986 component encoding; preserve encoded slashes inside segments and a trailing slash. Empty input becomes `/`. Does not alter the transmitted URL. |
| `urlCanonicalQuery(s)` | Parse a wire query, RFC 3986 encode names/values, and sort encoded names; preserve repeated-value order and empty values. |
| `jsonCompact(v)` | Sorted map keys, compact JSON, HTML escaping disabled, no trailing newline |
| `mergeObjects(a, b)` | Return a new object containing both objects' members; keys from `b` override `a`. Useful for adding trusted signature parameters to a dynamic query without modifying either input. |
| `default(v,d)` | Fallback for null or an absent selected map field; preserves false, zero and empty strings |
| `ext.Strings()` | CEL string extensions, including split/join/lowerAscii |
| `ext.Lists()` | CEL list extensions, including sort |
| `ext.Encoders()` | CEL encoders such as `base64.encode(bytes)` |

Digest and HMAC functions operate on the string's bytes; ordinary text uses
UTF-8 without normalization. The `*Base64` digest functions encode raw digest
bytes, not the ASCII hexadecimal representation. SHA-1 and MD5 are provided for
existing device protocols, not credential storage. `base64Decode` can preserve
binary digest bytes inside a process-local string, for example
`base64Decode(hmacSHA256Base64(key, message))` as a derived HMAC key; do not
serialize such a binary string as JSON text.

`utcFormat` always converts its timestamp to UTC. Its pattern must be a string
literal at compilation time, including inside branches or comprehensions.
Variables and concatenations such as `config.pattern` or `'%Y' + '%m'` are
rejected. Only `%Y`, `%m`, `%d`, `%H`, `%M`, and `%S` are directives: four-digit
year, two-digit month/day, and two-digit hour/minute/second. All characters
other than `%` are copied literally. Unknown directives, a trailing `%`, and
`%%` are compilation errors. These are strftime-style tokens, not Go time
layouts. For example:

```cel
utcFormat(timestamp('2024-03-01T00:00:05+08:00'), '%Y-%m-%dT%H:%M:%SZ')
// "2024-02-29T16:00:05Z"
utcFormat(now, '%Y%m%dT%H%M%SZ')
```

`rsaOAEPEncryptBase64` accepts exactly `sha1` or `sha256` (case-sensitive) and
uses the selected hash for both OAEP and MGF1, with an empty label. The hash
argument may be an expression; it need not be a literal. The public key must
be a single RSA PKIX `PUBLIC KEY` or PKCS#1 `RSA PUBLIC KEY` PEM block, with no
PEM headers or trailing non-whitespace content. Surrounding whitespace is
allowed. Private keys, certificates, non-RSA keys, and multiple PEM blocks are
rejected. The encoded PEM input is limited to 16 KiB; the modulus must contain
2048–8192 bits, with an odd public exponent from 3 through 65537.

Plaintext is limited to 1024 bytes and must also fit OAEP's smaller capacity:
`ceil(modulusBits / 8) - 2 * hashBytes - 2`. A 2048-bit key therefore permits
214 bytes with SHA-1 or 190 bytes with SHA-256. Limits count bytes, not Unicode
characters. Every evaluation uses fresh cryptographic randomness, so tests
must decrypt the ciphertext or check its properties rather than compare fixed
ciphertexts. Invalid keys, unsupported hashes, oversized inputs and encryption
failures return `SF_EXPR_EVAL` without echoing the key or plaintext.

`aesCBCEncryptHex` and `aesCBCEncryptBase64` take key, IV, then plaintext.
All arguments are byte strings: ordinary text uses UTF-8; there is no implicit
hex/base64 decoding. Keys must contain exactly 16, 24 or 32 bytes, the IV exactly
16 bytes, and plaintext at most 65,536 bytes. The optional padding argument is
case-sensitive: `pkcs7` (default) always appends 1–16 bytes whose value is the
padding length; `zero` appends zero bytes only up to the next 16-byte boundary.
Aligned plaintext receives no extra zero block; empty plaintext with zero
padding yields empty ciphertext. Zero padding cannot distinguish trailing NUL
plaintext from padding. These functions implement existing upstream encryption
contracts; CBC alone does not authenticate a message.

The key and IV arguments must be direct selected fields under `secret` or
session state `auth`, for example `secret.aes_key`, `auth.iv`, or
`secret['aes_key']`. Nested fields and literal string indices are accepted.
Constants, `config`, `input`, `vars`, dynamic indices, concatenation, and other
computed key/IV arguments are rejected at compilation. Comprehensions in an AES
expression may not shadow the `secret` or `auth` namespace. When a session
endpoint returns base64-encoded material, decode it in its `extract` expression
and then reference that `auth` field. Do not place fixed key material in a
package. Invalid key/IV lengths, unsupported padding and oversized plaintext
return `SF_EXPR_EVAL` without including their values.

Each AES call costs 10,000 in both static and runtime accounting, in addition
to surrounding expression work. Its output is bounded at 131,104 hexadecimal
characters or 87,404 base64 characters. Golden tests cover NIST CBC vectors for
all key sizes, PKCS#7 and zero boundary cases, and the RFC 2202 HMAC-MD5 vector.

Compilation is cached by source text and stage within an engine. Default cost
limit: 1,000,000 per expression. The caller's context bounds each invocation,
including authentication, pages and retries. There is no separate per-expression
wall-clock budget. Exceeding the deterministic cost limit returns
`SF_EXPR_LIMIT`. The host can inject time, UUID and limits; packages cannot raise
them. Runtime expression failures use `SF_EXPR_EVAL`.

Each RSA call has a cost of 100,000 in both static estimation and runtime
accounting, in addition to surrounding expression work. An expression whose
estimated minimum cost already exceeds the configured limit is rejected at
compilation with `SF_EXPR_LIMIT`; dynamic workloads remain subject to the
runtime cost and caller context.

## 4. `connector.yaml`

| Field | Type / default | Meaning |
| --- | --- | --- |
| `transport` | `http` | Only HTTP is implemented |
| `http.baseURL` | Required template string | Absolute `http`/`https` device URL; optional base path |
| `http.tlsVerify` | Boolean/value, default true | False explicitly disables certificate verification |
| `http.timeout` | Go duration, default `30s` | Timeout per HTTP attempt |
| `http.headers` | Value map | Common request headers |
| `http.rateLimit` | `{rps,burst}`, default `{5,10}` | Positive per-device token bucket |
| `http.maxConcurrency` | Positive integer, default 4 | Maximum in-flight HTTP attempts per device |
| `http.maxResponseBytes` | Bytes or `KiB`/`MiB`, default `20MiB` | Positive limit up to the kernel safety ceiling of `100MiB` |
| `credentials` | JSON Schema object | Device credential/configuration description |
| `auth` | Authentication object | One of the six strategies below |
| `templates` | Name → template | Reusable request/response definitions |

Every credential field marked `x-sf-secret: true` must have `type: string`,
including nested schema branches. Secret values belong in `Device.Secret`; other
fields belong in `Device.Config`. Encryption, persistence and environment-secret
resolution are provided by the device-management layer, not by this R2 kernel.
Credentials schema annotations such as `title`, `x-sf-input` and `default` support
later configuration forms. Operation inputs receive defaults before validation.

R3 stores secrets through named object fields. Secret fields may be nested and
composed with local JSON-pointer `$ref`, `allOf`, `anyOf` or `oneOf`; overlapping
annotations remain secret. Secret annotations beneath array, conditional or
dynamic-property schemas are rejected (`secret-location`), as are recursive
credential references, anchors and nested schema resource IDs. This prevents an
unsupported annotation from being silently stored or returned as public config.
Explicit secret `null` removes an optional field even if it has a schema default.
Required fields still have to pass validation after removal.

The host can override rate limits and concurrency per device. Waiting past the
context deadline returns `SF_RATE_LIMITED`. TLS verification is on by default;
results from a device using disabled verification carry `insecureTLS: true`.
Clients are reused per device/settings; the host must call `Close` at shutdown or
`Forget(id)` when removing a device.

Every invocation evaluates the base URL and TLS setting. Requests and redirects
must retain its exact scheme and authority (host plus explicit port). Base URLs
cannot contain userinfo, query or fragment. Request paths cannot be absolute,
start with `//`, contain a URI scheme, backslash, query or fragment. Query fields
must be expressed in `request.query`. A base path is prepended to operation paths.
Environment proxy settings are not used by the device transport.

### Authentication

`auth.type` is required. Its named configuration is required except for `none`.

```yaml
# No authentication
auth: {type: none}

# HTTP Basic
auth:
  type: basic
  basic: {username: '${config.username}', password: '${secret.password}'}

# Bearer token
auth: {type: bearer, bearer: {token: '${secret.token}'}}

# API key; in may also be query
auth:
  type: apikey
  apikey: {in: header, name: API-TOKEN, value: '${secret.api_token}'}
```

For session authentication:

| Field | Meaning |
| --- | --- |
| `session.before` | Optional ordered array of at most 8 pre-login requests; same fields as `login`; omitted/empty means no preflight |
| `session.login` | Required login request: `method`, `path`, and `extract` are required; optional `query`, `headers`, `body` and `success` Expr |
| `session.apply.headers` | Header values evaluated using the extracted `auth` map |
| `session.apply.cookies` | Cookie name → value templates |
| `session.ttl` | Positive Go duration, default `20m`; lazy expiry |
| `session.reloginWhen` | Required Expr evaluated on each business response |
| `session.logout` | Optional request, parsed/validated; the current executor has no automatic logout lifecycle |

Session state is keyed by device ID and invalidated when settings change.
Concurrent requests share one flight for the entire before/login sequence.
Before each new login, initialize `auth` to an empty map, execute `before` in
array order, then execute `login`. Each step's request is evaluated with
`config`, `secret`, `auth`, and the invocation's `now`; `input` and `resp` are
not available while constructing an authentication request. Common connector
headers also apply to these requests. Each step uses the same device origin,
TLS, timeout, rate/concurrency limits, and response-size limits as other device
requests; it cannot request an external URL. Login steps do not use the
business operation's automatic transport retry policy.

For every step, an omitted `success` means HTTP 2xx. An explicit `success`
replaces that default, so include an HTTP status check when required by the
device protocol. A false condition returns `SF_UPSTREAM_AUTH`. Success and
extraction expressions can read only `config`, `resp`, `auth`, and `now`.
All entries in that step's `extract` map evaluate against the same `auth` state
from earlier steps; one entry cannot read a sibling's new value. After every
entry succeeds, merge the whole map into `auth`, replacing matching keys.
Use a later step to depend on a newly extracted value. An empty `extract: {}`
is allowed. Failures while evaluating login/before `success` or `extract` use
the safe message `authentication response expression failed`, preserving
`SF_EXPR_EVAL` or `SF_EXPR_LIMIT`. Raw evaluator diagnostics can contain response
values not yet registered for redaction and therefore are not returned.

A transport, timeout, success-condition, or expression failure stops the chain;
later steps and the business request are not sent. Partial values are not
cached. A later login attempt starts at the first before step with empty
`auth`. Only a fully successful sequence is cached, with TTL measured from
its completion. Cookies are explicit: extract the needed response values and
apply them through request headers or `session.apply.cookies`; before requests
do not imply an automatic cookie jar.

On a relogin condition, invalidate the session used for that request, rerun the
complete before/login sequence, and retry the business request exactly once.
The refreshed `auth` is available when rebuilding that business request.
An already refreshed session is not discarded by a concurrent stale response.
If the retry is still unauthenticated, return `SF_UPSTREAM_AUTH`; that retry does
not start another transport-retry cycle.

```yaml
auth:
  type: session
  session:
    login:
      method: POST
      path: /api/v1/login
      body: {username: '${config.username}', password: '${secret.password}'}
      success: resp.status == 200 && resp.body.code == 0
      extract: {token: resp.body.data.token}
    apply:
      cookies: {SESSIONID: '${auth.token}'}
    ttl: 20m
    reloginWhen: resp.status == 401 || (has(resp.body.code) && resp.body.code == 401)
```

The following complete `connector.yaml` illustrates a device-specific public-key
and nonce preflight. Its example endpoint/response contract is synthetic; it is
not a universal OneSIG login definition. The first response provides
`publicKey` and `nonce`; a successful login returns `token`.

```yaml
transport: http
http:
  baseURL: '${config.base_url}'
  tlsVerify: true
credentials:
  type: object
  properties:
    base_url: {type: string}
    username: {type: string}
    password: {type: string, x-sf-secret: true}
  required: [base_url, username, password]
auth:
  type: session
  session:
    before:
      - method: GET
        path: /auth/public-key
        query: {username: '${config.username}'}
        success: >-
          resp.status == 200 && has(resp.body.publicKey) &&
          type(resp.body.publicKey) == string && has(resp.body.nonce)
        extract:
          publicKey: resp.body.publicKey
          nonce: resp.body.nonce
    login:
      method: POST
      path: /auth/login
      body:
        username: '${config.username}'
        password: "${rsaOAEPEncryptBase64(auth.publicKey, secret.password, 'sha256')}"
        nonce: '${auth.nonce}'
      success: >-
        resp.status == 200 && has(resp.body.token) &&
        type(resp.body.token) == string && resp.body.token != ''
      extract: {token: resp.body.token}
    apply:
      headers: {Authorization: 'Bearer ${auth.token}'}
    ttl: 20m
    reloginWhen: resp.status == 401
```

For signing, `sign.vars` is a YAML mapping evaluated in declaration order; later
variables can refer to earlier entries. Each value is an Expr, not a template.
`sign.headers` is evaluated afterwards as values. Do not use YAML merge keys for
ordered variable declarations.

The signing `request` object is captured once after request construction and
before evaluating `sign.vars` or applying `sign.headers`:

| Field | Exact meaning |
| --- | --- |
| `request.method` | Constructed HTTP method |
| `request.path` | Escaped URL path, including the configured base path |
| `request.query` | Encoded query string, without a leading `?` |
| `request.bodyText` | Exact serialized body bytes represented as a string |
| `request.host` | URL authority in HTTP Host form, without scheme or path |
| `request.headers` | Constructed header map with lowercase names and string values; multiple values join with `, ` |
| `request.headerNames` | Sorted list of the lowercase keys in `request.headers` |

`request.host` converts internationalized names to ASCII IDNA form, retains an
explicit port and IPv6 brackets, and removes an IPv6 zone identifier. Examples
are `xn--bcher-kva.example:8443` and `[fe80::1]:8080`; no default port is added.
The host comes from the request URL and is exposed separately from the ordinary
header map.

The header snapshot includes the selected encoding's default Content-Type when a body exists,
then common connector headers and merged request headers with their overrides.
It does not enumerate headers added later by the HTTP transport, such as
User-Agent, Accept-Encoding, or calculated Content-Length. The protocol Host
value does not automatically become a `host` entry in `request.headers`.
Headers produced by the current `sign.headers` mapping are also absent from
the snapshot; a header set by request construction retains its pre-signing
value there even if signing later replaces it. `headerNames` stays unchanged
throughout signing. Address this map using lowercase keys, such as
`request.headers['content-type']`; the canonical-case aliases documented for
`resp.headers` do not apply to `request.headers`.

All package and authentication header writes reject invalid HTTP names/values
and transport-controlled `Host`, `Content-Length`, `Transfer-Encoding`, `Trailer`,
`Connection`, `Proxy-Connection`, `Keep-Alive`, and `Upgrade` with a safe
`SF_UPSTREAM_PROTOCOL` error. These fields cannot be represented as ordinary
header overrides while preserving the actual HTTP/1 and HTTP/2 wire values.
Permitted values trim surrounding ASCII space/tab before signing; Cookie
separators normalize to `; `. Unicode whitespace inside values is preserved.
An explicitly empty User-Agent suppresses the default and is absent from the
snapshot. Empty Cookie and Accept-Encoding are omitted; a transport-generated
Accept-Encoding remains outside the snapshot. Session cookie names/values must
pass HTTP cookie validation before serialization; invalid values are rejected
without logging or silently altering credentials.

When a generated timestamp or host participates in a signature, include its
value explicitly in the canonical text and then emit the matching header.
Do not try to read a newly generated signing header from `request.headers`.

```yaml
auth:
  type: sign
  sign:
    vars:
      ts: string(unixSeconds(now))
      nonce: uuid()
      msgParts: "[request.query, request.bodyText].filter(s, s != '')"
    headers:
      X-Ca-Key: '${config.app_id}'
      X-Ca-Nonce: '${vars.nonce}'
      X-Ca-TimeStamp: '${vars.ts}'
      X-Ca-Sign: >-
        ${hmacSHA256Hex(
          'appId=' + config.app_id + '&appSecret=' + secret.app_secret +
          '&timestamp=' + vars.ts + '&nonce=' + vars.nonce,
          request.path + (vars.msgParts.size() > 0 ? '?' + vars.msgParts.join('&') : ''))}
```

Query keys are sorted and encoded using `url.Values.Encode`; array values become
repeated query keys. Null query values are omitted. The exact query string is
used for sending and `request.query`. All bodies are encoded exactly once, after
expression evaluation and pagination. The same immutable bytes back
`request.bodyText` and the sent body for `json`, `form`, `xml` and `text`, including
session signing. With the default JSON encoding, sorted map keys, disabled HTML
escaping and no trailing newline preserve the existing wire contract. Null means
no body and an empty bodyText; an empty JSON map sends `{}`. In particular,
`{"name":"alice"}` remains exactly those 16 bytes when signing and sending.

This complete connector demonstrates a synthetic HMAC convention using the
snapshot plus a generated UTC timestamp. It sorts the constructed headers
together with `host` and `x-sdk-date`, explicitly overriding those two values
in its canonical text. A real device may require a smaller signed-header set,
different whitespace, URI handling, or a derived key; follow its exact contract.

```yaml
transport: http
http:
  baseURL: '${config.base_url}'
  tlsVerify: true
  headers:
    Content-Type: application/json
    X-Client: secfabric
credentials:
  type: object
  properties:
    base_url: {type: string}
    key: {type: string, x-sf-secret: true}
  required: [base_url, key]
auth:
  type: sign
  sign:
    vars:
      sdkDate: "utcFormat(now, '%Y%m%dT%H%M%SZ')"
      names: >-
        (request.headerNames.filter(n, !(n in ['host', 'x-sdk-date'])) +
          ['host', 'x-sdk-date']).sort()
      canonicalHeaders: >-
        vars.names.map(n, n + ':' +
          (n == 'host' ? request.host :
            (n == 'x-sdk-date' ? vars.sdkDate : request.headers[n].trim()))
        ).join('\n') + '\n'
      canonicalRequest: >-
        [request.method, request.path, request.query, vars.canonicalHeaders,
          vars.names.join(';'), sha256Hex(request.bodyText)].join('\n')
    headers:
      X-Sdk-Date: '${vars.sdkDate}'
      Authorization: "${'Fixture-HMAC ' + hmacSHA256Hex(secret.key, vars.canonicalRequest)}"
```

## 5. Operations and request templates

R20 also supports [bounded readonly composition](readonly-composition.md) for
joining multiple vendor collections behind one dataset operation.

An operation file contains `operations: [...]`.

| Operation field | Meaning |
| --- | --- |
| `id` | Unique package-wide ID matching `^[a-z0-9_]+(\.[a-z0-9_]+)*$` |
| `title` | Optional localized `{en,zh}` text |
| `kind` | Required `readonly` or `mutation` |
| `risk` | `L0`, `L1` or `L2`; readonly must be L0, mutation defaults to L2 |
| `idempotent` | Whether transient HTTP failures may be retried; default false |
| `tags`, `sourceRef` | Optional categorization and upstream source location |
| `input` | Required object JSON Schema |
| `output` | Optional output-documentation JSON Schema |
| `request` | Required request definition |
| `response` | Optional response mapping |
| `pagination` | Optional automatic pagination |

Input defaults are applied to a copy before validation, including nested
properties/items, local references and `allOf`. Conditional/alternative branch
defaults are not guessed; put required defaults in common properties. Format
validation is enabled. In addition to standard formats, `sf-ip-or-cidr` accepts
IPv4, IPv6 and CIDR, and `sf-duration` requires a positive Go duration.

| Request field | Shape / behavior |
| --- | --- |
| `template` | Optional name in `connector.templates` |
| `params` | Value map exposed to the template as `op.params` |
| `method` | Template string; required after merging |
| `path` | Path template; required after merging |
| `query`, `headers` | Value maps |
| `optionalHeaders` | Optional list of literal HTTP header names; case-insensitive. Omit a declared common/request header when its rendered value is empty string or null |
| `body` | Recursive value, default null |

`query` can be supplied as a whole value expression, for example
`query: {$expr: input.query}`. It is evaluated before query serialization, must
produce an object, and is combined with executor pagination parameters. This
uses the same value-expression semantics as individual map entries.

A connector template has the same request fields plus `response`. An operation
replaces a template's same-name top-level request field; it does not deep-merge
body/query/header maps. Explicit null body and empty maps replace template
values. Response members are overridden individually. HTTP-wide headers are
applied before the merged request's headers, then authentication is applied.

| Response field | Shape / default |
| --- | --- |
| `success` | Expr returning boolean; default HTTP 2xx |
| `error.code`, `error.message` | Expr values included in failure details |
| `data` | Expr; default `resp.body` |
| `items` | Expr returning a list |
| `total` | Expr returning a nonnegative integer |

Bodies with a Content-Type containing `json`, or trimmed content starting with
`{`/`[`, are parsed as JSON. Others are strings. Malformed complete JSON returns
`SF_UPSTREAM_PROTOCOL`. Oversized responses retain only the byte limit and set
`truncated`; truncated content is a string, so object-field mappings can fail.
The structured result still reports truncation. HTTP status failures default to
`SF_UPSTREAM_HTTP`; a false success predicate on a 2xx response returns
`SF_UPSTREAM_ERROR`. Result fields are `data`, `items`, `total`, `status`,
`latencyMs`, `pages`, `truncated`, `insecureTLS`, and `redacted`.

Transient timeout/connection errors and 5xx responses are retried only when
`idempotent: true`: at most two retries, with exponential backoff starting at
100 ms. Validation, expression, authentication and egress errors are not generic
retry triggers. Every actual HTTP attempt passes through device limits.

### Optional request headers

An operation's `request.optionalHeaders` list replaces the template's list;
omitting it inherits the template, while `[]` clears the inherited list. Header
names must be valid HTTP field names and duplicate entries are rejected.
The list applies to common connector headers and merged request headers, before
authentication. An empty override removes a previously set common header.
Headers created by authentication are unchanged. Omitted headers are absent from
both `request.headers` and `request.headerNames` during signing and from the wire.
Undeclared headers keep their existing behavior. Only an evaluated empty string
or null triggers omission; false, zero, and whitespace are not empty values.
Normal HTTP header validation and whitespace normalization still apply.
Declared empty User-Agent and Accept-Encoding headers also suppress the Go
transport's automatic defaults for that request. Concurrent requests without
this declaration retain their normal defaults.

```yaml
request:
  method: GET
  path: /records
  optionalHeaders: [apiKey]
  headers:
    apiKey: "${default(secret.api_key, '')}"
```

### Request body encoding

`request.encoding` is an optional literal enum: `json`, `form`, `xml`, or `text`.
Omitting it preserves the existing JSON behavior. Request templates declare
`encoding` beside `method`, `path`, and `body`; operations inherit it and can
explicitly override it, including `encoding: json`. Session `before`, `login`,
and `logout` request definitions use the same field and encoding rules.

| Encoding | Body after evaluation | Default Content-Type |
| --- | --- | --- |
| `json` | Any JSON value, serialized once as compact JSON | `application/json` |
| `form` | Object of scalar values or flat scalar arrays | `application/x-www-form-urlencoded` |
| `xml` | Literal string template with escaped scalar interpolations | `application/xml` |
| `text` | String, including a string-valued `${...}` or `$expr` | `text/plain; charset=utf-8` |

An explicit connector/request/signing Content-Type can override the default,
for example `application/yang-data+xml`. It does not change the selected body
encoding. A null body sends no bytes and adds no default Content-Type. Empty
form objects, empty XML templates and empty text strings send zero bytes but
retain their encoding's default Content-Type.

Form keys are sorted lexicographically before Go `url.Values.Encode` escaping:
UTF-8 is percent-encoded, spaces become `+`, and a literal `+` becomes `%2B`.
String scalars remain strings; booleans and numbers use their JSON spelling.
Arrays produce repeated keys in array order; null values and null array elements
are omitted, as are empty arrays. Nested objects and arrays are rejected before
sending. Use an explicit `jsonCompact(...)` expression when the upstream expects
a JSON string inside a form field. The entire body may be an object expression.
Keep large identifiers as strings in schemas to avoid the existing JSON numeric
conversion's floating-point precision limit.

```yaml
request:
  method: POST
  path: /rpc
  encoding: form
  body:
    Action: ListRules
    Tag: [edge, 'a b']
    Page: '${input.page}'
# With input.page = 1: Action=ListRules&Page=1&Tag=edge&Tag=a+b
```

XML markup must be literal template text. Every `${...}` interpolation is
escaped with XML character entities, including `<`, `>`, `&`, single/double
quotes and attribute whitespace. Scalars are converted to text, null to empty
text; containers and binary values are rejected. Escaping also applies when
one expression is the entire template, so `${input.xml}` never inserts raw XML.
A whole-body `$expr` object is not accepted for XML. Write element/attribute
names as literals and interpolate their values; the author remains responsible
for the XML document structure. `$${` emits literal `${` using the usual template
escape. XML/text and form strings must be valid UTF-8.

```yaml
request:
  method: POST
  path: /query
  encoding: xml
  body: '<query name="${input.name}"><limit>${input.limit}</limit></query>'
```

`pagination.in: body` keeps page parameters in `input`; map them explicitly in
the form/XML/text body just as with JSON. Each page is encoded before its
signature is calculated. Multipart and raw binary uploads are unsupported.
Never declare a callable operation for such methods and never relabel binary
data as text. Either omit them, or keep a placeholder operation classified
`class: hidden` (never callable) when the inventory should stay complete; in
both cases list each native method in the package README's
unsupported-methods table with its source reference and the reason (request
encoding unavailable). `interfaces.yaml` only classifies declared operations.

### Pagination

| Field | Meaning / default |
| --- | --- |
| `type` | `offset`, `page` or `cursor` |
| `offsetParam` | Offset key, default `offset`, starts at 0 |
| `pageParam` | Page key, default `page` |
| `startPage` | First page, default 1; 0 is treated as the default |
| `cursorParam` | Cursor key, default `cursor`; starts empty |
| `limitParam` | Page-size key, default `limit` |
| `nextCursor` | Response-stage Expr; required for cursor pagination |
| `hasMore` | Optional response-stage boolean Expr for offset/page continuation |
| `pageSize` | Positive integer, default 100 |
| `maxPages` | Positive integer, default 50 |

Pagination keys override query values and are also exposed in `input` for RPC
body templates. A caller can pass `executor.WithLimit(n)` to cap returned items.
The final page size is reduced when necessary and results are trimmed even if
the device ignores the requested size. Items are concatenated; data/status refer
to the latest page. Stop on empty items, reached total/limit, a short offset/page
page, or empty next cursor. Repeated cursors are a protocol error. Hitting
`maxPages` while more data may remain sets `truncated`.

For APIs whose ACL filtering can return a short or empty page before later
visible rows, declare `hasMore` from the documented continuation indicator. It
overrides empty/short-page and total-based termination; it does not follow a
returned URL. These requests keep a fixed page size so offsets do not skip rows
when the remaining output limit shrinks. Results still obey the caller limit
and `maxPages`; a true continuation indicator at either bound marks truncation.
Invalid predicates fail the operation. Cursor pagination uses `nextCursor`
instead.

## 6. Capability bindings

`capabilities.yaml` contains `bindings: [...]` and optional `definitions: [...]`.

| Binding field | Meaning |
| --- | --- |
| `capability` | Dictionary ID or `x-<vendor>.<name>` extension |
| `precheck` | Optional array of `{expr, message}` |
| `snapshot` | Optional `{operation, input}` for before-state capture |
| `steps` | Nonempty ordered array of steps |
| `output` | Recursive value for normalized output |
| `verify` | `{operation, input, assert}`; `assert` reads `result`, e.g. `result.data.exists` |
| `rollback` | Compensation steps; executed in reverse declaration order |
| `onVerifyFail` | `rollback` or `alert` |

Each step has a unique `id`, an existing `operation`, optional `input` value map,
and optional `skipIf` Expr. IDs are unique within each sequence, and a rollback ID must not reuse any apply step ID.
All operation references, inputs, conditions and output interpolations are
validated on load. Readonly bindings execute ordered steps, `skipIf`, output
mapping and output schema validation. Mutation execution uses the governed change service: precheck → readonly snapshot →
steps → readonly verify → output validation. Verification assertions read `result`.
On a failed verification, `onVerifyFail` defaults to `rollback`; `alert` retains the
failed outcome with drift for investigation. A failed readonly step before any
possible mutation does not trigger compensation.

Rollback runs the declared array from last to first. If a compensation step needs
a fresh read, declare that read **after** the step which consumes it. The persisted
rollback namespace is `cap` (normalized original capability input) and `steps`
(apply results merged with results of completed rollback steps). `sf_change_target`
stores these as `cap_input`, `apply_steps` and `rollback_results`, so a service
restart does not lose TTL rollback context. Results are redacted using the same
rules as ordinary operations **before persistence**. If a compensation expression
needs a field redacted to `***`, it receives `***`; the platform does not retain a
plaintext copy. Package authors must avoid rollback dependencies on secret fields.
An explicit retry restarts the inverse sequence with both saved namespaces.
Re-executed steps replace their own results; `skipIf` may inspect previously
completed compensation. Rollback steps must safely handle already undone work.

The embedded dictionary is additive, with bilingual titles and input/output JSON
Schemas embedded from `internal/capability/dict/*.yaml`:

| Capability | Kind | Risk | Input | Output |
| --- | --- | --- | --- | --- |
| `asset.lookup` | readonly | L0 | at least one of ip, hostname, ci_id | items with CI identity, IPs, documented ownership/contact fields and raw |
| `device.health` | readonly | L0 | empty object | status, version, raw |
| `blocklist.read` | readonly | L0 | optional target | items of BlockEntry |
| `network.block_ip` | mutation | L1 | ip, ttl, reason | applied boolean |
| `network.unblock_ip` | mutation | L1 | ip, reason | applied boolean |
| `network.block_domain` | mutation | L1 | domain, ttl, reason | applied boolean |
| `network.unblock_domain` | mutation | L1 | domain, reason | applied boolean |
| `host.isolate` | mutation | L1 | host, mode, ttl, reason | applied boolean |
| `host.release` | mutation | L1 | host, reason | applied boolean |

`BlockEntry` has required `target`, `kind` (`ip`, `cidr`, `domain`) and `raw`, with
optional `expiresAt` and `source`. TTL defaults to `24h`; system policy limits
belong to the governance layer. Device-effect dictionary L1 bindings missing either `verify`
or nonempty `rollback` are elevated to L2 and emit a warning, not an error.

### Collaboration effects (D37)

Only the embedded platform dictionary may declare `effect: collaboration`.
Package custom definitions cannot set `effect`, and cannot override a built-in
capability. `ticket.create`, `ticket.comment`, `ticket.update` and `ticket.close`
are collaboration mutations; `ticket.read` is readonly (L0).

Collaboration mutations default to L1, including bindings marked `irreversible`.
They require a reason and retain rate, batch-size, authorization, idempotency,
audit and notification checks. Device target annotations, protected targets,
network-width policy and TTL do not apply. No TTL is injected or scheduled;
explicit TTL input is rejected with `SF_GUARD_TTL`.

Package authors should verify writes by reading the ticket. Create can cancel
its newly created ticket, update restores the execution-time snapshot, and close
can reopen only where the upstream workflow supports it. Comments are
irreversible and must declare a bilingual explanation. `irreversible` remains
mutually exclusive with rollback steps. The console shows that limitation and
omits the rollback action. Existing device mutations retain their target and
L2 escalation rules.

### Target annotations and network width (D16)

Every device-effect mutation capability input schema, including custom `x-<vendor>.*`
definitions, **must** contain at least one target property annotated with
`x-sf-target`. Missing annotations reject import with
`SF_CAPABILITY_TARGET_REQUIRED` and `file` / `path` diagnostics, for example
`capabilities.yaml:definitions[0].input`. Invalid annotations reject validation.
The JSON Schema constrains annotation kinds and string/string-array shapes;
the semantic validator enforces the required target and resolvable input paths.

| Annotation | Target value |
| --- | --- |
| `ip` | Single IPv4 or IPv6 address |
| `cidr` | IPv4 or IPv6 CIDR prefix |
| `ip-or-cidr` | Either of the above |
| `domain` | Domain name, excluding IP literals; normalized with IDNA, lowercase and without a trailing dot |
| `host` | IP address or domain name |
| `opaque` | Nonempty non-network identifier, such as an agent ID; always L2 (`opaque_target`) |

Place the annotation on a `type: string` property or a `type: array` property
whose `items` has `type: string`. Explicit nested `properties` and object-array
`items` paths are supported. Annotations hidden behind `$ref`, schema composition
(`allOf` / `anyOf` / `oneOf`) or dynamic property schemas are rejected in v1;
inline those target properties. Ordinary non-target JSON Schema constraints and
local references remain supported. Mutation requests must provide at least one
nonempty annotated value after defaults; every present target value is checked,
including each element of an array. There is no special treatment of field names.

```yaml
input:
  type: object
  required: [destination]
  properties:
    destination:
      type: object
      required: [addresses]
      properties:
        addresses:
          type: array
          minItems: 1
          items: {type: string}
          x-sf-target: ip-or-cidr
```

Builtin bindings inherit the dictionary contract: `network.*_ip.ip` is
`ip-or-cidr`, `network.*_domain.domain` is `domain`, and `host.*.host` is `host`.
Demo and official packages bind these definitions; they must not duplicate or
override them. Converters validate any emitted definitions through this same
gate. Raw converted operations are not capability bindings: authors must annotate
the actual capability target and supply its mapping before enabling a response.
Converters do not infer trustworthy target semantics from parameter names.

The governed service normalizes annotated values, applies private/reserved/control
address rules, and checks IP/CIDR overlap and domain suffix boundaries against the
protection list. `opaque` values cannot be evaluated against network protections,
so complete verify + rollback bindings still require L2 approval. Protection is
rechecked before dispatch, including annotated custom targets.

Guardrail settings are stored under `governance` with a nested `guards` object:

| Setting | Default | Effect |
| --- | --- | --- |
| `guards.escalatePrefixV4` | 24 | IPv4 prefix below this length requires L2 (`broad_prefix`) |
| `guards.rejectPrefixV4` | 16 | IPv4 prefix below this length is rejected (`SF_GUARD_TARGET_BROAD`) |
| `guards.escalatePrefixV6` | 64 | IPv6 escalation threshold |
| `guards.rejectPrefixV6` | 48 | IPv6 rejection threshold |

Limits are inclusive: `/24` remains eligible for L1, `/20` requires L2, `/16`
requires L2, and `/12` is rejected with the defaults. IPv4 lengths must be 0–32,
IPv6 0–128, and each escalation length must be at least its rejection length.
Single IP addresses are unaffected by width thresholds. IPv4-mapped IPv6 is
unmapped before applying IPv4 thresholds. Settings changes also take effect at
dispatch: a previously L1 change that now needs approval is rejected with
`SF_GUARD_RISK_CHANGED` and must be previewed and submitted again. These thresholds
never disable private, reserved, control-address or protection-list rules.

### Vendor capability definitions (D13)

A package defines each custom capability it binds. Definition IDs must match
`x-<vendor>.<name>`; `<vendor>` must equal `metadata.vendor` exactly. IDs are unique
within the package and cannot override a builtin ID. A definition requires `id`,
`kind`, `risk`, bilingual `title` (`zh` and `en`), and `input` / `output` JSON Schema
objects. Schemas use the same local-reference-only validation as operations.

```yaml
definitions:
  - id: x-chaitin.waf.attack_log.read
    kind: readonly
    risk: L0
    title: {zh: 查询攻击日志, en: Read attack logs}
    input:
      type: object
      properties: {count: {type: integer, minimum: 1, default: 100}}
    output:
      type: object
      required: [items]
      properties: {items: {type: array, items: {type: object}}}
bindings:
  - capability: x-chaitin.waf.attack_log.read
    steps:
      - id: logs
        operation: attack.logs
        input: {count: '${cap.count}'}
    output: {items: '${steps.logs.data.items}'}
```

`readonly` definitions must declare L0. `mutation` definitions require L1 or L2;
an L1 binding missing either `verify` or nonempty `rollback` becomes L2 and emits
`risk-elevated`. A mutation definition without a binding is displayed as L2.
Custom mutation capabilities cannot run through the readonly query entry point.

Runtime resolution checks builtins first, then definitions from imported active
packages. Disabling the last defining package removes that custom capability
from the capability API and query entry point. The API exposes `sourcePackages`
as `{id, name, version}` references linked to package details, including when
there are no devices using that definition.
For shared custom definitions the displayed risk is the greatest effective risk
among active declaring packages; each binding retains its own effective risk.

Import rejects a shared ID with different input/output schemas or kind/risk using
HTTP 409 `SF_CAPABILITY_CONFLICT`. This check and package storage share one metadata
transaction, including concurrent imports. All imported versions reserve their
contracts, including disabled versions, so re-enabling cannot introduce ambiguity.
Schemas are compared structurally after JSON normalization; property-map key
order does not matter. Bilingual definition titles may differ between packages.


### Localized schema fields and display order

Each dictionary input/output property carries standard string `title` (English
fallback) and `x-sf-title: {zh: "…", en: "…"}`. The UI uses `x-sf-title` in the
selected language, then `title`, then the original property name. Labels and
column headers expose the original field name on hover. Packages may use the
same extension in credentials and operation schemas; it does not affect validation.

The embedded dictionary preserves each object's `properties` declaration order
as `x-sf-order: [fieldName, ...]` when returning schemas through the API. This
annotation prevents JSON map serialization from changing table column order.
Consumers use this order, append any unlisted properties in received order, and
place the device column first. Collection results use `output.properties.items.items`;
noncollection results use the output object itself. `raw` (and `raw_*` / camel-case
`rawX` fields) are hidden by default and can be enabled through the column menu.

## 7. Probe, offline cases and mocks

`tests/probe.yaml` contains `probe` with an existing `operation`, optional `input`,
required boolean `assert` Expr, and optional `versionExpr` Expr. A matching
operation case also runs the probe assertion and version expression against its
result. Cases may explicitly set `probe: true` to request probe assertions.

```yaml
probe:
  operation: system.info
  input: {}
  assert: has(result.data.version)
  versionExpr: result.data.version
```

A case file contains `cases: [...]`:

| Field | Meaning |
| --- | --- |
| `name` | Unique, nonempty case name |
| `tags` | Optional unique nonempty strings; `generated` identifies an automatically generated request-shape check |
| `operation` or `capability` | Exactly one existing operation/binding reference |
| `config`, `secret` | Literal fixture maps; use obviously fake credentials |
| `input` | Operation/capability input |
| `mock` | Ordered array of mock rules |
| `expect.success` | Required boolean |
| `expect.assert` | Optional assertion with `output` and `result`, e.g. `result.items.size() == 3 && result.total == 3` |
| `expect.code` | Expected executor error code when success is false |
| `expect.verify` | Require a successful mutation verification |
| `expect.rollback` | After successful mutation execution, run the rollback path and consume its mock rules |

The CLI starts an independent local mock per operation case, forces the evaluated
transport base to that mock, executes the operation, verifies all rules and
checks expectations. A package with a hardcoded base URL cannot make an offline
case reach that address. No live-device testing flag is implemented.
Readonly capability cases execute ordered steps, `skipIf`, output mapping and builtin or package-defined capability schema validation. Mutation capability cases execute real prechecks, snapshot, steps and verification against the isolated mock; `expect.rollback: true` also exercises compensation. No mutation capability is skipped.

Generated cases **only validate request construction; business semantics are not
verified**. Their `tags: [generated]` survive in each test-report case, including
PASS, FAIL and SKIPPED outcomes. Reports expose `generated` and `manual` counts
for the selected cases (a `--case` filter counts only that case); untagged cases
are manual. These counts describe provenance, not how many cases passed. The
package detail UI displays both counts and this limitation.

| Mock field | Behavior |
| --- | --- |
| `match.method`, `path` | Required exact HTTP method and escaped path |
| `match.query` | Subset of query keys; scalars compare first value, lists compare a prefix |
| `match.headers` | Case-insensitive header-name subset, same value comparison |
| `match.cookies` | Cookie-name/value subset |
| `match.bodyJSON` | Deep containment: object subset, arrays contain distinct matching elements, scalar equality |
| `respond.status` | Required HTTP status |
| `respond.headers` | Literal header strings |
| `respond.body` | String bytes or compact JSON value |
| `respond.delayMs` | Nonnegative delay, interruptible by request cancellation |
| `times` | Default 1; positive exact consumption count; 0 unlimited |

A query or header value may instead use the exact matcher `{exists: true}`,
which requires a nonempty first value, for example
`headers: {X-Ca-Sign: {exists: true}}`. Missing or empty values fail; no other
object-shaped value matcher is accepted. Use this for generated signature-header
checks whose values change at execution time. It checks presence only, not
cryptographic correctness; signature golden vectors remain separate tests.

Rules match in declaration order, selecting the first unexhausted match. All
requests are recorded. Any unmatched request or unconsumed positive-count rule
fails the case, with method/path summaries. Wildcards and executable mock scripts
are not supported.

```sh
secfabric pkg validate packages/demo/demo-firewall --json
secfabric pkg test packages/demo/demo-firewall
secfabric pkg test packages/demo/demo-firewall --case 'system info' --json
secfabric pkg pack packages/demo/demo-firewall -o demo-firewall.sfpkg
```

Validation JSON is `{errors: [], warnings: []}`. Each issue has `file`, `path`,
`code` and `message`; text locations are `file:field-path`. Warnings alone do not
fail validation. Test JSON includes `success` and per-case name/status/message.
Failures exit 1; success exits 0. Pack validates before opening its destination,
refuses to overwrite an existing file, and emits only accepted package files.

## 8. Validation and error reference

Validation enforces all of the following:

- Required files and operations; strict file schemas and field types.
- API version/kind, package naming and SemVer; valid operation IDs and uniqueness.
- Readonly L0, mutation default L2, and at least one offline case per mutation.
- Complete template, binding/step/snapshot/verify/rollback, case and probe references.
- Compile every dynamic request, authentication, response, pagination, binding,
  probe and assertion field in its declared stage; reject unknown functions.
- Reject secret identifiers in output environments; secret schema fields must be strings.
- Builtin or locally defined vendor capabilities; vendor identity, unique definitions, valid schemas, and safe risks.
- Transactional cross-package contract conflicts; warn and elevate incomplete L1 bindings.
- Positive durations/resource settings; offline local JSON Schema references only.
- Converted-package LICENSE and NOTICE; duplicate case, binding and step IDs.

Executor errors expose a code, safe message and details. The enclosing REST layer
adds `requestId` when these are later made available through APIs. The executor
itself adds no REST routes in R2.

| Error code | Meaning |
| --- | --- |
| `SF_INPUT_INVALID` | Input schema/default/limit failure; details include field location |
| `SF_EXPR_EVAL` | Compile/evaluation failure, missing field or wrong expression result type |
| `SF_EXPR_LIMIT` | CEL cost or total evaluation time exceeded |
| `SF_EGRESS_DENIED` | Invalid base/path or redirect outside the device origin |
| `SF_RATE_LIMITED` | Rate/concurrency wait exceeded context deadline |
| `SF_UPSTREAM_AUTH` | Login failure or rejected session after one relogin |
| `SF_UPSTREAM_TIMEOUT` | HTTP timeout/cancellation |
| `SF_UPSTREAM_HTTP` | Connection or unsuccessful HTTP status |
| `SF_UPSTREAM_ERROR` | Upstream application-level failure |
| `SF_UPSTREAM_PROTOCOL` | Malformed JSON, invalid mapping type or stalled cursor |
| `SF_OPERATION_NOT_FOUND` | Missing package or operation |
| `SF_CAPABILITY_NOT_FOUND` | No builtin or active imported custom definition |
| `SF_CAPABILITY_CONFLICT` | Imported custom capability contract conflict (HTTP 409) |

## 9. Security

Secret environment references must use the administrator-configured device-only
namespace (`Security.SecretEnvPrefix`, default `SF_DEVICE_SECRET_`). Both writes
and execution enforce it; platform key/DSN/bootstrap references are permanently
forbidden. See [deployment guidance](../deployment.md).

The redaction set contains every nonempty string recursively in the device's
`secret` map and every session `auth` extraction value used by this invocation.
For each string, its nonempty ASCII space/tab-trimmed form is also protected,
because header normalization may send that form to a device. The normalized
Cookie form with `; ` delimiters is also protected, including changes to
internal delimiter whitespace.
This includes successful extractions from every before/login step, even when a
later extraction or step fails or overwrites that key. Cached sessions retain
the redaction values from the complete login chain, including overwritten
values; a relogin also protects both old and refreshed credentials. Concurrent
waiters on the shared login receive its redaction values as well. Each
invocation collects its own set without modifying device secrets or shared
session values. Discarding failed authentication state does not remove those
values from that invocation's redaction set.

Errors (messages and details) mask every occurrence of these strings with `***`,
including short substrings. Diagnostic confidentiality takes priority over exact
error text. Structured operation `data` and `items` mask exact string matches;
credentials of at least six Unicode characters also match substrings. Shorter
credentials do not match substrings: a password of `1` masks a standalone `"1"`
but leaves an IP such as `"10.1.1.1"` intact. These rules apply recursively to
strings in objects and arrays, including object keys.

This tradeoff preserves ordinary query values that happen to contain a short
credential. Embedded short credentials therefore cannot be reliably hidden in
structured data; use strong credentials and avoid returning authentication
material from business operations. Any replacement in `data` or `items` sets
`redacted: true` on the result; otherwise it is `false`. Consumers should preserve
the flag and tell users that some values have been redacted.

The executor does not log request headers, cookies, bodies or credentials. Upper
layers should log only method/path/status/duration and must not serialize Device
or session objects.

Outbound HTTP connects directly to the configured device. It does not use
system proxies or environment proxy variables (`HTTP_PROXY`, `HTTPS_PROXY`,
`ALL_PROXY` and their lowercase forms). This default prevents ambient settings
from sending device traffic and credentials to an unintended proxy. Enterprise
networks that require a proxy to reach devices are not supported in R2. Optional
explicit outbound proxy configuration per device or globally, disabled by
default, is tracked for R6; setting environment variables does not enable it.

## 10. Complete example

[`packages/demo/demo-firewall`](../../packages/demo/demo-firewall/) is
the complete runnable example: manifest, connector, five operations, four
capability bindings, probe, five operation cases, one readonly capability case, and one mutation
capability case (apply, verify and rollback). Its simulator implements login, system info, paginated
blacklist list/get/add/delete, HTTP-200 session expiry and controllable delay,
failure rate and device-down behavior. See its README for embedding and fixture
credentials. The package has no dependency on real devices or vendor source.

### Credential field presentation

Credential property declaration order is retained as the UI-only `x-sf-order`
array when packages are loaded. It survives JSON serialization and applies to
nested properties and array item schemas. An explicit `x-sf-order` takes precedence.
Use `x-sf-title: {zh: 用户名, en: Username}` on credential fields for bilingual labels.
These annotations do not change validation or secret storage behavior.

## Data datasets (v1 additive extension)

`datasets.yaml` is optional. Existing v1 packages keep their behavior. The
embedded [datasets schema](schemas/datasets.schema.json) and semantic validator
run on import. Each dataset names a readonly operation and a builtin data kind
and its subtypes. Reserved kinds cannot be used. The field dictionary and
operator table are documented in [data-kinds-v1.md](data-kinds-v1.md).

```yaml
datasets:
  - id: process-events
    kind: event
    data_types: [process_start]
    operation: events.list
    time:
      field: event_time
      pushdown: {from: '${q.time.from}', to: '${q.time.to}'}
    pushdown:
      pname: {ops: [eq], input: {process_name: '${q.value}'}}
    limits: {maxRows: 5000}
    map:
      event_time: timestamp(r.ts)
      data_type: "'process_start'"
      pname: r.process_name
      severity: "enumMap('level', r.level)"
    enums:
      level: {INFO: 0, WARN: 2, ERROR: 3, '*': 0}
    collect:
      cursor: {field: event_time, input: {from: '${cursor}'}}
      interval: 1m
```

`map` expressions see only `r` (one vendor record), `now`, and the usual CEL
functions. `enumMap(name, value)` looks up the string representation of a vendor
value and falls back to `*` when present. Missing enum entries are mapping errors.
`event_time` and `data_type` are required; kinds without subtypes use `''` for
`data_type`. Mapping outputs must match the dictionary type and enumerations.
A malformed row is skipped, and only a field-level diagnostic is returned.

Pushdown templates see `q.value`, `q.op`, and RFC3339 `q.time.from` / `q.time.to`.
They must produce operation input objects. Only top-level AND leaves with a
supported field/operator pair are eligible; nested branches and OR remain local.
When translations target an already assigned input key, that condition remains
local. The complete filter and half-open time range `[from, to)` are always
rechecked locally. `limits.maxRows` is further bounded by the configured device
and search caps. Reaching a cap marks results truncated. Time pushdown is kept
when condition pushdown is disabled for equivalence testing.

All map and pushdown expressions compile at package load and retain the CEL
cost and time limits. Neither environment exposes `secret`. `collect` only
validates its cursor and positive interval; no collector runs in this release.

Extensions use the same field model and the package's vendor namespace:

```yaml
extensions:
  - key: event
    fields:
      - key: x-example.score
        title: {zh: 厂商评分, en: Vendor score}
        type: NUMBER
        tier: other
        facet: true
        default_column: false
```

For a new kind, `key` must also start with `x-<vendor>.`, with bilingual `title`
and optional `data_types`; the platform adds common fields. Builtin kind
metadata and fields cannot be overridden. Imports reserve extension contracts
across package versions, including disabled packages, just like capability
extensions. A conflicting contract is rejected.

Every dataset requires an offline `dataset: <id>` case with `expect.rows`.
The case invokes the declared operation against the isolated mock, normalizes
its items, and compares the complete row list as JSON. Optional `filter`, `time`
and `expect.input` assert translated operation inputs before execution. Dataset
cases cannot also name an operation or capability. See the five `demo-*` data
packages for complete fixtures. Converter reports list readonly dataset
candidates requiring manual mapping; converters never invent datasets.

The canonical URL helpers reject malformed escaping and inputs above 64 KiB. Huawei gateway packages add their required trailing slash in the connector expression, after path normalization.
