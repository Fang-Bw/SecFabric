# Local parity evidence (R13i)

The pinned reference ran under the mandatory macOS network sandbox, offline after
package-manager dependency preparation. Go 1.24.4 built secfabric; only the
reference used Go 1.26.2. Reference digests match before and after execution.

Actual results: 2 different.
2/2 complete request sequences are equal. Reassessed grade:
`octobus-request` (mapped operations only).

Address bindings preserve the declared path and query; only the recorder origin is replaced. Unconfigured API keys are omitted via optionalHeaders; six offline cases cover omitted, empty and configured keys for both operations.

Remaining differences are retained output projections, wrappers, field names or
proto3 scalar representations; this is not full-output parity or live validation.
No masks were widened and no reference implementation was rewritten. See
`report.json` for original observations, byte differences and semantic verdicts.
