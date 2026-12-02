# Local reference parity

The nine cases run the pinned `fe5f59b` service against independently authored recording upstreams. The final report contains **9 different, 0 passed, 0 errors** and `referenceUnchanged=true`; the package remains `octobus-impl`.

The disposable manifest explicitly renames its sole `mingyu-waf` bin entry to the service name `dbappsecurity-mingyu-waf`, preserving `bin/waf.js` and all implementation/protobuf bytes. This fixes the pinned manifest/SDK launcher-name inconsistency; the report records this preparation. The reference checkout is never written.

Every method sends three requests on each side: public-key fetch, encrypted login, and business request. The only request difference is randomized RSA PKCS#1 v1.5 login ciphertext. It is retained without a mask or equality claim. Independently implemented mock tests decrypt SFP ciphertext and validate the fake password. Business methods, paths, query fields and JSON bodies match the observed reference requests.

| Operations | Output differences retained |
| --- | --- |
| `block.list`, `allow.list` | RPC renames count/per_page/result and projects rule fields; SFP retains the native envelope and complete rule objects, including action/operator fields needed for safe ownership checks. |
| `block.create`, `allow.create`, `block.update`, `allow.update` | RPC projects id/name/enabled; SFP retains the complete native rule returned by the fixture. |
| `block.delete`, `allow.delete` | RPC creates a boolean success object; SFP returns the native deletion data. |
| `site.list` | RPC projects and renames site fields and removes paging fields; SFP retains the native collection. |

This is local protocol evidence, not real-appliance certification. Unknown firmware coverage (`productVersions: '*'`) is constrained to these pinned interface facts.

The subsequent rollback safety review added binding checks against persisted creation IDs, without changing native HTTP requests or result projections. The existing parity observations remain applicable.
