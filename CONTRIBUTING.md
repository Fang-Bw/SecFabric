# Contributing to SecFabric

Start with [AGENTS.md](AGENTS.md), the [development standards](docs/guides/development-standards.md),
the [architecture and status overview](docs/architecture/overview-and-roadmap.md), and the
relevant sections of the [design](docs/design/secfabric-design.md).
Keep changes within the agreed scope and include reproducible validation. The
project accepts code, documentation, device packages and sanitized fixtures.

## Development environment

Use Go 1.24.x with `GOTOOLCHAIN=local`, Node.js 22.17.1, npm, Make and Python 3.12+
(for distribution smoke tooling). REST generation uses goctl **1.9.2** with the
repository's `deploy/goctl/1.9.2` templates. Keep `go.mod` at `go 1.24.0` without
a `toolchain` directive. Do not upgrade the toolchain to satisfy a new dependency.

```sh
export GOTOOLCHAIN=local
npm --prefix web ci
make build
make check
```

Override `GO`, `GOCTL` and `NPM` with absolute paths as needed. This repository's
local paths and full-permission operating rules are in [AGENTS.md](AGENTS.md).
Do not change global tool configuration or install global packages for a task.

| Target | Purpose |
| --- | --- |
| `make api` | Generate handlers, routes and types from go-zero `.api` DSL |
| `make model` | Apply migrations to temporary SQLite and run gorm/gen |
| `make oapi` / `oapi-check` | Generate / verify the embedded OpenAPI 3.1 contract |
| `make catalog` | Regenerate data-kind/capability docs, `packages/catalog.zip`, `catalog.json` and `docs/catalog/*` |
| `make mock-audit-check` | Verify all catalog packages against registered mocks |
| `make datasource-acceptance` | Run live REST + browser acceptance across catalog data sources |
| `make web` | Build and copy frontend assets into `internal/webui/dist` |
| `make build` | Build the UI and CGO-free `bin/secfabric` |
| `make check` | Formatting, vet, Go/frontend tests/build, licenses and release-tooling tests |
| `make license-check` | Reject forbidden or unknown Go/npm dependency licenses |
| `make release VERSION=0.1.0` | Four platform archives with version metadata and checksums |
| `make release-smoke VERSION=0.1.0` | Run an unpacked current-platform demo outside the checkout |

## Change workflow

1. Write a failing test for the intended behavior and observe the failure.
2. Implement the smallest clear change, then refactor with passing tests.
3. For JSON REST endpoints, edit `internal/app/restful/api/*.api` first and run
   `make api`; do not handwrite generated handlers, types or routes. Regenerate
   OpenAPI when the integration contract changes.
4. Change platform tables only through matching, reversible SQLite/PostgreSQL
   migrations in `deploy/migrations`. Run `make model`; never edit `*.gen.go`.
5. Run relevant tests, then the required full checks. Record actual commands and
   results, including failures and tests that could not run. UI changes need
   loading/error/empty states, English/Chinese copy and visual inspection.
6. Request review, fix valid findings and re-review. Explain the concrete problem,
   resulting behavior, tests and any necessary deviation from the design. Keep
   generated output and golden fixtures with their source changes.

Agents must not commit, tag or push without explicit maintainer instruction.
Never declare a test passed because the code looks correct or because an earlier
revision passed.

## Versioning, Releases & Documentation Site

SecFabric follows [Semantic Versioning](https://semver.org/) starting at `v0.1.0`:

1. Update `CHANGELOG.md` with a `## vX.Y.Z` section summarizing user-visible changes,
   security fixes, and known limits.
2. Verify zero sensitive/local-path leaks and pass all checks (`make oapi-check mock-audit-check check`).
3. Push `main` and create an annotated tag `vX.Y.Z` (`git tag -a vX.Y.Z -m "Release vX.Y.Z"`).
   Pushing a `v*` tag triggers `.github/workflows/release.yml` to build all four platform
   archives (`darwin`/`linux` × `amd64`/`arm64`) + `checksums.txt`, run release smoke tests,
   and publish the GitHub Release automatically.
4. Changes to `docs/**`, `mkdocs.yml`, `README*`, or `CHANGELOG.md` on `main` trigger
   `.github/workflows/pages.yml` to build and deploy the documentation site to GitHub Pages.

Run browser suites with the configured fixture servers, for example:

```sh
npm --prefix web run test:e2e
npm --prefix web run test:e2e -- --config playwright.r3.config.ts
npm --prefix web run test:e2e -- --config playwright.r5.config.ts
npm --prefix web run test:e2e -- --config playwright.r6.config.ts
```

The PostgreSQL acceptance helper creates its own loopback-only temporary cluster;
never point tests at an existing database. See `tools/acceptance/postgres.py` and
the applicable round report for invocation and evidence paths. Stop all test
servers and remove their permitted temporary directories when done.

## Code, packages and licenses

Keep functions focused, nesting shallow and error handling explicit. GORM handles
platform metadata; only the executor calls devices. Secrets must never appear
in API responses, logs, audit details or errors. Fixtures use obvious fake values.
UI text belongs in translation files and accessible controls must remain labeled.

A package contribution should include metadata/source attribution, connector
schema, mapped operations, capability bindings, health probe and offline cases.
Run `pkg validate`, `pkg test` and `pkg pack`; distinguish generated request-shape
coverage from manually authored semantic tests. Add verification and idempotent
compensation for writes, and annotate custom write targets. Document firmware
assumptions and which behavior was verified on real hardware. See the
[authoring guide](docs/guides/package-authoring.md).

GPL, AGPL, LGPL, SSPL and BUSL dependencies are not accepted. New dependencies
must support Go 1.24 and include license evidence. The
[license inventory workflow](tools/licenses/README.md) fails closed for unknown
versions/licenses; do not add broad exemptions. Per D27 and D34 (see [AGENTS.md](AGENTS.md) §3),
maintainers with lawful local access to OctoBus or flocks checkouts may read them
solely for factual protocol details and record provenance coordinates in `sourceRef`;
never copy their source code, proto text, comments, or files into this repository.

Contributions are licensed under [Apache-2.0](LICENSE). Preserve applicable
third-party notices and clearly identify modified derived package files.
