# Historical package and device databases

These SQLite databases contain **synthetic demo data only**. Each was generated
by building and running the actual historical commit below, not by constructing
old-looking rows with the current serializer. No diagnostic or real-device
database was read or copied to create these fixtures.

| Fixture | Historical commit | Packages | Devices |
| --- | --- | ---: | ---: |
| `r3/metadata.db` | `1fd0fe71de5f306c2571919ecd040053eb4308ac` | 1 | 3 |
| `r11b/metadata.db` | `af686aca6239a3c6caf047f184b5ed5c34827aec` | 6 | 9 |
| `r13c/metadata.db` | `46aaa74251a38d340d4f4d884aae7d19b334f461` | 6 | 9 |

R11b and R13c retain all five demo data-source packages, including state datasets
whose original `event_time` mapping predates D32. This is essential: a firewall
package alone would not reproduce the R13d state-time validation regression.

## Generation and provenance

`tools/acceptance/upgrade.py` extracts `git archive <commit>` into an owned
temporary directory, builds it with local Go 1.24.x, and starts that binary's
`demo` command on a random loopback port. It detects historical CLI flags via
`demo --help`; R3 does not support `--fault-device`.

The old HTTP API changes the fake administrator password and rebinds every
device to a separate synthetic loopback upstream. It overwrites every device
secret with the fake credential below and successfully probes every device.
This removes the demo's deliberate fault and lets the upstream survive the
old process stopping. Only after orderly process termination does SQLite's
backup API export `metadata.db`.

Each adjacent `provenance.json` records the source commit, actual Go version,
database SHA-256, original package digests, SHA-256 of the exact `spec` text,
device count, and deliberately fake credentials. Timestamps, encryption nonces,
sessions and random loopback ports vary when fixtures are regenerated; this is
expected. The old package bytes and stored digests are never rewritten.

For a new candidate export, run from the repository with the approved Go 1.24.x
toolchain and a freshly built current binary:

```sh
GOTOOLCHAIN=local python3 tools/acceptance/upgrade.py \
  --baseline 46aaa74 --go "$GO" --binary bin/secfabric \
  --evidence .cache/acceptance/upgrade-r13c \
  --export-fixture internal/registry/testdata/upgrade/r13c-candidate
```

The command refuses to overwrite an existing fixture. Review the candidate
before replacing a checked-in fixture. Use `1fd0fe7` or `af686ac` for the other
baselines. The export happens before current-binary validation, so a failing
upgrade still leaves the genuine historical fixture available for regression
tests.

## Test conventions

- Copy `metadata.db` into a fresh test directory before opening it with current
  migrations. Never migrate a checked-in fixture in place.
- The fake 32-byte master key is ASCII `fake-upgrade-master-key-32-bytes`;
  `SF_MASTER_KEY` uses its base64 encoding from `provenance.json`.
- Administrator: `admin`, password `fake-upgrade-changed-password`.
- Device credential: `fake-upgrade-device-password`. Firewall packages use the
  `password` field; all other demo packages use `credential`. All secrets are
  encrypted by the historical binary, not inserted as plaintext SQL.
- Device configuration uses `username: demo` and a historical random loopback
  `base_url`. Rebind it to an owned test mock before probing; the recorded port
  has no meaning after fixture generation.
- R3 has three `demo-firewall` devices. Later fixtures additionally contain
  `demo-hids`, `demo-edr`, two `demo-ndr` devices, `demo-scanner`, and `demo-intel`.
  The device named `demo-ndr-fault` was rebound and is healthy in this fixture.

The acceptance harness restarts the current binary with **`serve`**, with
builtin catalog auto-install disabled. It probes every old device before any
package installation, installs the current demo catalog versions, switches all
devices, probes again, reads back persisted versions, and compares every old
package's exact `spec` and `digest`. It never uses current `demo` to conceal a
load failure by reseeding. All owned listeners and temporary build/data
directories are cleaned up on success and failure.
