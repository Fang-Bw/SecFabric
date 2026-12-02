# Local reference parity

All fixtures and SFP declarations are independently authored. Reference source files are not distributed.

| Operation | Result | Interpretation |
|---|---|---|
| address.create | different | The reference exposes HTTP status but loses the native response body; SFP retains it. |
| address.query | different | The reference exposes HTTP status but loses the native response body; SFP retains it. The query parameter contains equivalent JSON with a different key order; this string difference remains visible. |
| address.update | different | The reference exposes HTTP status but loses the native response body; SFP retains it. |
| session.login | passed | Complete semantic equivalence under the explicitly listed rules. |

All mapped operations equal: `false`.

No signature rule applies to these Basic/session protocols. Existing signature-recompute regression tests still run for signed protocols. Authentication bytes and all business fields remain compared. A passing local fixture is not appliance certification.
