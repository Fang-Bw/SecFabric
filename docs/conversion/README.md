# Offline conversion records

`hub/` and `builtin/` retain historical coverage counts and source coordinates.
They contain no reference plugin files or prose. The R15 migration preserves
existing effective package files, with reference-derived wording scheduled for
the subsequent vendor batches; these statistics do not certify device behavior.

Use an archive of the locally pinned reference commit as developer input. Set
`SF_FLOCKS_REFERENCE` to its root, with both `.flocks/flockshub/plugins/tools/device`
and `.flocks/plugins/tools/device` beneath it. Do not alter the reference checkout.
Without that variable, reference tests explicitly skip and self-authored fixtures
still run. A configured incomplete archive fails instead of silently skipping.

```
GOTOOLCHAIN=local GOFLAGS=-p=2 go test -race -count=1 ./internal/convert/...
python3 -m unittest discover -s tools/vectors
```

The CLI writes a new single-layer package, with its own generated titles,
credential hints, README and license declaration. Use `--report` to request a
separate JSON file containing statistics and source coordinates. Reports may be
written here or outside the repository, always outside the package directory.
Reconversion with `--force` replaces the output; use a separate output directory
when comparing new extraction results against reviewed product packages.
