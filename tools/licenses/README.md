# Dependency license policy

`make license-check` reads every direct and indirect requirement in `go.mod`
and every package entry (including development and optional packages) in
`web/package-lock.json`. It runs offline. GPL, AGPL, LGPL, SSPL and BUSL are
rejected even when listed as one option in a dual-license expression. Missing
or unfamiliar licenses fail; no package is silently exempted. Go replacements
also fail until the replacement can be reviewed as a normal versioned dependency.

Go modules do not carry an SPDX field in their manifests. `go-inventory.json`
therefore records **exact module versions**, SPDX identifiers and SHA-256 hashes
of the upstream license/notice files copied from the local Go module cache into
`texts/`. These are review evidence, not inferred from the module's name. Mixed
license files retain every applicable license (for example yaml is MIT and
Apache-2.0; compress is BSD-3-Clause, Apache-2.0 and MIT). MPL's reference to GPL
as a possible secondary license does not change the selected MPL-2.0 license.

When upgrading or adding a Go module, download the dependency normally, inspect
its own license and bundled notices, copy those texts without modification,
record their hashes and the exact version in the inventory, and include the
license review in the round report. Do not add a catch-all version range or an
unknown-license exemption. No source from OctoBus is used by this process.

For npm, the lockfile's SPDX license metadata is checked directly. New SPDX
identifiers require a policy review before extending the explicit allowed set.

`make license-test` proves that real manifests pass and that fictional forbidden,
unknown, and replaced dependencies fail using temporary copies under
`/tmp/secfabric-license-*`. It never changes the real manifests.
