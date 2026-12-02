# nsfocus-ads-v4-5-r90-f06

Independently authored SFP adapter. Protocol facts: `octobus@fe5f59b:services/nsfocus__ads_v4-5-r90-f06`. No reference implementation, proto or documentation is included.

Native GET mutation endpoints use query authentication; both operations are marked mutation despite HTTP GET. BlockIP is explicitly irreversible L2 because no read-back contract exists. No TTL or rollback claim is made. UnblockIP is unbound because there is no way to establish ownership of an existing target.

Success requires HTTP 200, 201, 204, 209 or 210 and an acknowledgment without the case-insensitive `error` marker. This rejects JSON `error`, `error_code`, nested errors and ordinary `actionErrors`; an empty `actionErrors` field also retains the error marker. Only an add response whose first action error contains the confirmed already-blacklisted marker is accepted as duplicate success. Delete never receives this exception. Duplicate acknowledgments are still restricted to the listed successful HTTP statuses, and platform HTTP failures remain authoritative.

JSON objects/arrays, empty 204 acknowledgments and plain text with a non-JSON content type are covered by offline tests. Error details use a fixed safe message rather than reflecting device response text. The irreversible binding returns `applied: true` only after its operation satisfies this response contract. The mock emits ordinary success without an empty error field, the confirmed duplicate envelope for repeated adds, and structured business-error envelopes without changing state.

Offline fixtures use synthetic documentation addresses and fake credentials. Where a state dataset is declared, event_time is collection time; only evidenced fields are mapped. Raw mutations cannot be directly invoked through readonly APIs. No real appliance verification is claimed.

Automatic connection probing is unavailable because this source exposes no readonly API. The required probe placeholder keeps an empty input and points to a mutation; the device service refuses it with `SF_MUTATION_REQUIRES_CHANGE` before network activity. Direct execution of the same empty probe input also fails `SF_INPUT_INVALID` before sending. Tests assert zero HTTP requests with valid credentials; no IP is inserted to make probing appear available.

## Recorded batch verification

The final catalog grade is `octobus-request`. See `tests/parity/report.json` for complete requests, outputs, remaining differences, and reference runtime failures. Request parity does not certify full output equivalence or a real appliance.
