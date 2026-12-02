# flocks authentication reference vectors

These development-only scripts run pure functions copied **verbatim at runtime**
from a separately extracted local reference archive. Sources:
`flocks@dde8faafd00fa7ea580701751c697b9094a4bcb8`. They do not import a plugin, start its
runtime, or access the network. `sources.json` pins every complete source SHA-256,
function SHA-256, and inclusive source line range. Generation stops before
execution if a pin or AST line range differs. The one indented static method is
placed inside a wrapper class without changing any of its original source bytes.

Set `SF_FLOCKS_REFERENCE` to the root of the pinned local archive (containing
`.flocks/flockshub/plugins/tools/device/` and `.flocks/plugins/tools/device/`).
Read it using `git archive` from the local reference checkout, never changing that
checkout. Reference files are not stored in this repository. Without this
variable, source regression tests explicitly skip; generators fail with a clear
configuration error. A configured but invalid archive fails the tests.

Run from the repository root:

```sh
PYTHONDONTWRITEBYTECODE=1 python3 tools/vectors/generate.py
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s tools/vectors -p 'test_*.py'
```

The script uses Python's standard library plus an already installed
`cryptography` (locally verified with 46.0.7; Apache-2.0 OR BSD-3-Clause). It does
not install any package. This Python dependency is not part of the Go binary.

`testdata/flocks-auth-vectors.json` is reproducible: the clock is Unix
1700000000, aTrust nonce is fixed, and every credential is an obvious fake value.
RSA-OAEP itself remains randomized. Both upstream RSA functions are called for
SHA-1 and SHA-256 and their ciphertext is decrypted during generation. Python
generates a fresh 2048-bit RSA key pair in memory for each upstream check. The
RSA section records only the verified OAEP hash, MGF1 hash and label, plus IDs
referencing the pinned upstream source records. No key or ciphertext is written.
Go independently generates its own temporary key pairs in memory, serves their
public keys to the converted SFP connector, and decrypts the actual login wire
ciphertext to check the original fake password. Neither side serializes or
persists a private key. Fixed public-key-only mocks in generated request-shape
cases remain public fixtures; they are not the keys used for round-trip checks.

The Python self-tests verify source integrity, reproducible output, OAEP
metadata, and fresh public keys across repeated reference runs. The normal Go
suite includes `TestRepositoryContainsNoPrivateKeys`: it scans tracked and
untracked nonignored repository files (excluding `node_modules` and `.cache`),
rejecting PEM private-key markers and reporting only filenames. This catches
new fixtures before they are staged or committed; it does not scan Git history.

The signed inputs are exact HTTP path, encoded query, and body bytes, allowing
the upstream signer to produce the expected headers without a second signature
implementation. The Huawei vectors include Unicode, list/null query values
normalized into the SFP wire query, a list body containing null, empty body,
root/trailing-slash paths, and a host with port. The Go test also sends an extra
unsigned header. The trailing-slash/root requests are explicitly synthetic
boundary tests reusing converted authentication, not claims about vendor routes.
Huorong includes signatures with a literal `/`: Python `quote` keeps `/` safe.
aTrust expectations come from its own `_query_pairs` and `_signature_headers`.
360 WAF's `_b64` and `_cookie_header` are also extracted verbatim. Cookie vectors
cover numeric fields, Python's `True`/`False` rendering, and truthy/empty/false
platform values; the only `self` stub supplies the username and session map.

## Source differences found during review

Huawei `hw_waf.handler.py:148–216` differs from the generic signing algorithm
described in the external review. Its signed headers are exactly content-type,
host, and x-sdk-date (169–177). It leaves URI unchanged, with only an empty URI
becoming `/` (179–187); it does **not** append a slash. The signing key is four
nested HMAC-SHA256 derivations (194–206): `SDK + secret`, UTC date, `waf`,
`sdk_request`, `sdk_signing`. The string to sign includes the credential scope
(188–193). SFP follows this implementation and uses existing
`base64Decode(hmacSHA256Base64(...))` to retain intermediate digest bytes solely
inside the process. The byte-for-byte signature vectors verify that CEL does
not normalize these binary Go strings.

The surrounding Huawei transport (229–262) uses Python `urlencode` in insertion
order, and `json.dumps(ensure_ascii=False)` with spaces, while SFP has its own
declared sorted query and compact JSON wire encoding. A signature must cover the
bytes actually sent; the reference function receives those same SFP bytes.
The vectors prove authentication compatibility for those bytes, not identical
serialization by both transports. Huawei's optional token-only branch at
255–259 is separate from this AK/SK authentication mapping.

OneSIG D20260321 uses captcha → public key → RSA-encrypted login
(`onesig.handler.py:577–646`). The public key is `data.pubkey`; login succeeds
only for `responseCode == 0` (648–675), and the HTTP client's cookie jar carries
response Set-Cookie values. No fixed cookie name or body token is specified.
The default OAEP hash is SHA-256 (28), and the function uses that hash for both
MGF1 and OAEP (272–290). Authentication and ordinary requests default to
`lang=zh` (713–715, 789–791). HTTP 401/403 or responseCode 1019–1022 trigger one
full re-login (43–44, 817–835).

OneSIG D20250710 is intentionally different: captcha → **plaintext password**
login (580–654), skipping the pubkey request. SHA-1 is the default only for
sensitive business field encryption (30, 630–641). Its standalone RSA helper
(294–312) is also pinned and exercised. Cookie/session expiry rules match the
newer version (48–49, 829–847).

The current declarative mapping supports non-interactive login. Captcha and
inline TOTP flags are independent (new 581–596, old 610–627); enabling either
is rejected before submitting credentials. Post-login TOTP responseCode 1012
(new 649–664, old 661–676), mandatory password changes 1010/1011, persistent
cookie storage, and per-business-request fresh pubkey encryption
(new 1956–1979, old 1968–1991) require separate handling and must remain explicit
conversion limitations. The SFP session uses a bounded 20 minute TTL plus the
same reactive expiry codes; upstream has no matching fixed TTL. Upstream's
post-login `/v3/account` lookup is an informational lookup; the SFP probe uses
that operation separately.

## R14b built-in signatures

`generate_builtin.py` uses the same checked extraction function with its own
[`builtin_sources.json`](builtin_sources.json) pins. It executes only the six
providers' pure functions, with fake credentials and a fixed clock. It does not
load their modules, decrypt an XDR auth code, start a browser, or contact a device.

```sh
PYTHONDONTWRITEBYTECODE=1 python3 tools/vectors/generate_builtin.py
PYTHONDONTWRITEBYTECODE=1 python3 -m unittest discover -s tools/vectors -p 'test_*.py'
```

[`flocks-builtin-auth-vectors.json`](../../testdata/flocks-builtin-auth-vectors.json)
covers TDP SHA-256 URL-safe query signatures, OneSEC SHA-1 URL-safe query
signatures, OneSIG strategy SHA-1 standard Base64 query signatures, SIP auth3
(including the source's `desc=0`), Qingteng GET/body signatures and XDR canonical
headers/query/body. The XDR vectors include Unicode body bytes, empty bodies and
arrays; AK/SK decoding remains a reported protocol gap. Go evaluates the finalized
XDR signing declaration against the pinned function and uses random-port HTTP
servers for the other converted authentication flows. These are request-shape
and signing tests, not evidence of a real device response schema.
