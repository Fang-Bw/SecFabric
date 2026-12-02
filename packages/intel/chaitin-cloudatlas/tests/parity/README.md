# Local parity evidence (R13h)

The unmodified shared runner executed the pinned reference offline under its
mandatory macOS network sandbox, with explicitly prepared SDK 0.6.1 and undici
7.16.0 in a disposable reference environment. secfabric used Go 1.24.4; the
reference alone used Go 1.26.2. Reference before/after digests match.

Actual results: 47 different, 11 error, 2 unavailable; 38/60
complete request sequences equal. Reassessed grade: `octobus-request` (mapped
operations only). Full-output differences remain visible. No profile rules,
masks, signatures, or reference source were changed to increase this grade.
Synthetic fixtures are independently authored; no live vendor call occurred.

See `report.json` and the batch report's “R13h 后 parity 收尾” section for
case-level error/unavailable causes and remaining request differences.
