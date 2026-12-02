# Local reference parity

Ten HTTP primitives represent the seven pinned methods. All ten cases ran the real reference service over a recording HTTPS upstream with its host/port configuration shape. Final result: **10 different, 0 passed, 0 errors**, `referenceUnchanged=true`. All mapped operations have evidence; their differences prevent promotion from `octobus-impl`.

| Operations | Observed differences and classification |
| --- | --- |
| `policy.list` | Requests match; RPC projects/renames policy fields and adds a message, while SFP preserves the native items object. |
| `session.login` | Requests match; SFP deliberately returns only authenticated status instead of returning session credentials. |
| `session.logout` | Requests match; SFP returns a status object instead of the reference message. |
| `exception.block`, `exception.allow`, `exception.delete`, `exception.update`, `exception.list`, `policy.apply` | Reference performs login, name lookup, exception read, mutation and apply (five requests); each SFP case executes login plus one constituent (two). Full request-count, route, body and output differences remain visible. Governed SFP bindings compose the necessary constituents with ownership guards. |
| `policy.mode` | Reference performs login, name lookup, mode update and apply; SFP exposes the explicit mode-update primitive. It has no standard binding, and raw apply remains a separate operation. |

The reference policy-name lookup is replaced in governed bindings by a configured policy ID and a separately verified ID/name/active/blocking tuple. AllowIP has no standard binding: the observed exception projection omits description and cannot establish arbitrary entry ownership or restore unselected fields. Exclusive-policy confirmation limits mutation scope but cannot prove complete exception contents. Block rollback is restricted to its own persisted creation ID; unblock is explicitly irreversible L2 because the selected read fields cannot reconstruct description or other hidden state. SetEnforcementMode remains unbound because transparent mode weakens protection. Apply task HTTP failures are not suppressed.

The initial UnblockIP fixture incorrectly supplied an unsupported description field; this input error was corrected and the actual reference rerun. No reference implementation/protobuf edits were made. These results do not certify real appliances or assert equality for decomposed workflows.

The safety review changed only binding guard/verify/rollback policy and added an internal boolean validation input to the existing exception-list operation. Native HTTP requests, output projections and existing parity observations are unchanged; no new read fields were assumed.
