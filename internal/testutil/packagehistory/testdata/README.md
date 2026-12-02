# Frozen R16c0 release evidence

`catalog-r16c0.zip` contains the repository's 142 independently authored standard
packages as they stood before R16c0, including their development evidence files.
It is a test fixture, not a generated distribution bundle. It contains no
upstream checkout or layered `upstream/` directory. `versions-r16c0.json` preserves
all 537 published name/version/digest records, including retired identities.

The Go and Python history helpers pin both fixture checksums. Do not refresh
these files when publishing another package release. Existing R15/S1 hash and
mapping fixtures remain unchanged and are checked against these historical bytes.
Loading each snapshot through `pkgspec.FromFiles` reproduces its original import
digest; the current lock must retain that exact record.

Current packages must match their newest locked digest and retain every historical
operation, case, dataset, capability and classified interface. Additional members
are allowed. `tools/acceptance/test_package_history.py` publishes real patches in
a temporary repository copy, runs the historical suites, and verifies that lock
corruption, rollback and same-size coverage replacement still fail.
