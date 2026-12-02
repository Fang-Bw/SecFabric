# B3-detect Chromium smoke

This test uses the embedded catalog to install all twenty B3 packages through the UI, creates a DAS device through the REST API, and checks that asset `192.0.2.61` appears in data search with no mapping errors.

Prerequisites: Go 1.24 and Node 22 on `PATH`, Python 3, frontend dependencies installed with `npm ci` in `web/`, and the Playwright Chromium browser installed with `npx playwright install chromium` there. Generate the current catalog before building the binary. No frontend rebuild is needed for this batch.

From the repository root:

```sh
export TMPDIR=/tmp/secfabric-b3-detect-work
export GOTOOLCHAIN=local
export GOFLAGS=-p=2
mkdir -p "$TMPDIR"
make catalog
GOTOOLCHAIN=local go build -o "$TMPDIR/secfabric-current" .
export SF_E2E_BINARY="$TMPDIR/secfabric-current"
python3 web/e2e-b3-detect/run.py
```

To reuse an already built binary, set `SF_E2E_BINARY` and run the last command. A relative binary path is resolved from the repository root. The runner accepts any existing `TMPDIR` so it can run after merging into main, and checks the tool environment before starting services. B3 batch work must still use its owned `/tmp/secfabric-b3-detect-*` directory.

The runner selects loopback ports dynamically, rejects ports 8080–8083, and starts a new SQLite backend through the existing Playwright server fixture. It reads the DAS mock credential privately, passes it through child-process environment variables, and redacts it from captured output. It stops only its own child processes. The Playwright fixture removes its temporary metadata directory when the backend exits.

Evidence is written under `.cache/b3-detect/`: `chromium.log`, `browser-evidence.json`, and `screenshots/01-installed-catalog.png` plus `screenshots/02-das-assets.png`. Browser traces are disabled; the evidence contains package names and synthetic asset results, not credentials.

## Second-stage parity

With the same owned `TMPDIR` and Go environment, set `OCTOBUS_REFERENCE` to the pinned read-only checkout and configure the reference-only toolchain as documented in `AGENTS.local.md`. Follow the cached dependency requirements in [the shared tool guide](../../tools/octobus-parity/README.md). Run:

```sh
python3 web/e2e-b3-detect/test_parity_runner.py
python3 web/e2e-b3-detect/parity.py
```

The wrapper runs all twenty packages through the unmodified shared tool, including its mandatory network sandbox. For Topsec it reads fixed AES authentication facts into disposable fixture secrets; committed fixtures retain synthetic values. It does not copy reference source, modify the reference checkout, download SDKs, or change comparison rules. Tencent's scoped TC3 rule lives in its package profile.

Fresh reports and logs are retained under `.cache/b3-detect/finalize-2/`. Old reports cannot satisfy a new run. Reports containing protocol material are rejected; reports containing local paths stay in ignored diagnostics and are not copied into packages. Any difference, unavailable case or runtime error remains a nonzero result. Timeout and interruption cleanup includes the reference gateway's independent process group.
