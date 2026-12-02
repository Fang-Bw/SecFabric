# Local parity evidence (R13i)

The pinned reference ran under the mandatory macOS network sandbox, offline after
package-manager dependency preparation. Go 1.24.4 built secfabric; only the
reference used Go 1.26.2. Reference digests match before and after execution.

Actual results: 1 different, 2 passed, 1 unavailable.
3/4 complete request sequences are equal. Reassessed grade:
`octobus-request` (mapped operations only).

Form bodies are compared as decoded keys and ordered repeated values; raw byte differences remain in the report. Multipart batch.upload remains unavailable.

Remaining differences are retained output projections, wrappers, field names or
proto3 scalar representations; this is not full-output parity or live validation.
No masks were widened and no reference implementation was rewritten. See
`report.json` for original observations, byte differences and semantic verdicts.
