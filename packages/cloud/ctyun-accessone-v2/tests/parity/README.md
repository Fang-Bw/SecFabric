# Local parity evidence (R13i)

The pinned reference ran under the mandatory macOS network sandbox, offline after
package-manager dependency preparation. Go 1.24.4 built secfabric; only the
reference used Go 1.26.2. Reference digests match before and after execution.

Actual results: 10 different.
10/10 complete request sequences are equal. Reassessed grade:
`octobus-request` (mapped operations only).

All ten EOP signatures on both sides were independently verified over transmitted bytes before normalizing authorization, date and request-id. The profile declares this rule explicitly.

Remaining differences are retained output projections, wrappers, field names or
proto3 scalar representations; this is not full-output parity or live validation.
No masks were widened and no reference implementation was rewritten. See
`report.json` for original observations, byte differences and semantic verdicts.
