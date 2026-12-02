# Local reference parity

All fixtures and SFP declarations are independently authored. Reference source files are not distributed.

| Operation | Result | Interpretation |
|---|---|---|
| address.create | passed | Complete semantic equivalence under the explicitly listed rules. |
| address.delete | passed | Complete semantic equivalence under the explicitly listed rules. |
| address.list | passed | Complete semantic equivalence under the explicitly listed rules. |
| address.update | passed | Complete semantic equivalence under the explicitly listed rules. |
| filter.enable | passed | Complete semantic equivalence under the explicitly listed rules. |
| filter.status | different | The reference flattens pfInEfList.enable and drops ipVersion; SFP retains the native configuration object. Requests are equivalent. |
| policy.create | passed | Complete semantic equivalence under the explicitly listed rules. |
| policy.delete | passed | Complete semantic equivalence under the explicitly listed rules. |
| policy.get | different | The reference renames the list to items and drops sourceIpObjects from each policy; SFP retains the native policy object. Requests are equivalent. |
| policy.update | passed | Complete semantic equivalence under the explicitly listed rules. |

All mapped operations equal: `false`.

No signature rule applies to these Basic/session protocols. Existing signature-recompute regression tests still run for signed protocols. Authentication bytes and all business fields remain compared. A passing local fixture is not appliance certification.
