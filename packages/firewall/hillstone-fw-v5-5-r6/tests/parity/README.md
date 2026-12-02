# Local reference parity

All fixtures and SFP declarations are independently authored. Reference source files are not distributed.

| Operation | Result | Interpretation |
|---|---|---|
| address.create | different | The reference exposes HTTP status but loses the native response body; SFP retains it. The reference also sends an empty ip_addr after reading the nested IP field with the wrong naming convention; SFP sends the supplied address. |
| address.query | different | The reference exposes HTTP status but loses the native response body; SFP retains it. The query parameter contains equivalent JSON with a different key order; this string difference remains visible. |
| address.update | different | The reference exposes HTTP status but loses the native response body; SFP retains it. The reference also sends an empty ip_addr after reading the nested IP field with the wrong naming convention; SFP sends the supplied address. |
| session.login | passed | Complete semantic equivalence under the explicitly listed rules. |

All mapped operations equal: `false`.

No signature rule applies to these Basic/session protocols. Existing signature-recompute regression tests still run for signed protocols. Authentication bytes and all business fields remain compared. A passing local fixture is not appliance certification.
