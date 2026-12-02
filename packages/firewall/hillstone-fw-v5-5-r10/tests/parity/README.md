# Local reference parity

All fixtures and SFP declarations are independently authored. Reference source files are not distributed.

| Operation | Result | Interpretation |
|---|---|---|
| address.create | different | The reference wraps native JSON in protobuf Value fields; SFP retains the native JSON result. |
| address.query | different | The reference wraps native JSON in protobuf Value fields; SFP retains the native JSON result. The query parameter contains equivalent JSON with a different key order; this string difference remains visible. |
| address.update | different | The reference wraps native JSON in protobuf Value fields; SFP retains the native JSON result. |
| session.login | different | The reference exposes a nested login response. SFP exposes HTTP status only, keeping session credentials private. |

All mapped operations equal: `false`.

No signature rule applies to these Basic/session protocols. Existing signature-recompute regression tests still run for signed protocols. Authentication bytes and all business fields remain compared. A passing local fixture is not appliance certification.
