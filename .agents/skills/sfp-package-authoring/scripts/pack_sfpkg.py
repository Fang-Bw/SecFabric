#!/usr/bin/env python3
"""Cross-platform SFP v1 preflight checker and .sfpkg archiver.

Mirrors the archive path, size, required-file, and SHA-256 digest rules of
internal/pkgspec/files.go so packages can be pre-checked and packed on Windows
as well as Linux/macOS before importing into a running SecFabric instance.
"""

import argparse
import hashlib
import io
import json
import pathlib
import re
import sys
import tarfile

MAX_FILE_BYTES = 2 * 1024 * 1024
MAX_PACKAGE_BYTES = 20 * 1024 * 1024
MAX_FILES = 500
REQUIRED_FILES = ("package.yaml", "connector.yaml", "tests/probe.yaml", "README.md")
PKG_NAME_RE = re.compile(r"^[a-z0-9]+(-[a-z0-9]+)+$")


def is_accepted(rel: str) -> bool:
    if (rel.startswith("tests/live/report-") or rel.startswith("tests/lab/report-")) and rel.count("/") == 2 and rel.endswith(".json"):
        return True
    if rel in {
        "interfaces.yaml",
        "package.yaml",
        "connector.yaml",
        "capabilities.yaml",
        "datasets.yaml",
        "README.md",
        "LICENSE",
        "NOTICE",
        "CONVERSION_REPORT.md",
        "conversion-report.json",
    }:
        return True
    if rel.startswith("operations/") and rel.count("/") == 1 and rel.endswith(".yaml"):
        return True
    return rel.startswith("tests/") and rel.endswith(".yaml")


def load_yaml_or_json(path: pathlib.Path, raw: bytes) -> dict:
    text = raw.decode("utf-8")
    try:
        return json.loads(text)
    except json.JSONDecodeError:
        try:
            import yaml  # type: ignore

            data = yaml.safe_load(text)
            if not isinstance(data, dict):
                raise ValueError("top-level YAML document must be a mapping")
            return data
        except ImportError as exc:
            raise ValueError(f"{path.name}: not valid JSON and PyYAML is not installed") from exc


def preflight(pkg_dir: pathlib.Path) -> tuple[dict[str, bytes], list[str], list[str]]:
    errors: list[str] = []
    warnings: list[str] = []
    files: dict[str, bytes] = {}
    total_size = 0

    for p in sorted(pkg_dir.rglob("*")):
        if p.is_symlink():
            errors.append(f"symlink rejected: {p}")
            continue
        if not p.is_file():
            continue
        rel = p.relative_to(pkg_dir).as_posix()
        raw = p.read_bytes()
        total_size += len(raw)
        if len(raw) > MAX_FILE_BYTES:
            errors.append(f"file exceeds 2 MiB limit: {rel}")
        if not is_accepted(rel):
            warnings.append(f"unrecognized file will be ignored by loader: {rel}")
            continue
        files[rel] = raw

    if len(files) > MAX_FILES or total_size > MAX_PACKAGE_BYTES:
        errors.append(f"package exceeds file/size limits ({len(files)} files, {total_size} bytes)")

    for req in REQUIRED_FILES:
        if req not in files:
            errors.append(f"missing required file: {req}")

    op_files = [k for k in files if k.startswith("operations/") and k.endswith(".yaml")]
    if not op_files:
        errors.append("at least one operations/*.yaml file is required")

    # Parse YAML/JSON files and check basic invariants
    parsed: dict[str, dict] = {}
    for rel, raw in sorted(files.items()):
        if rel.endswith(".yaml"):
            try:
                parsed[rel] = load_yaml_or_json(pkg_dir / rel, raw)
            except Exception as exc:
                errors.append(f"{rel}: parse error: {exc}")

    manifest = parsed.get("package.yaml", {})
    if manifest:
        if manifest.get("apiVersion") != "secfabric.io/v1" or manifest.get("kind") != "Package":
            errors.append("package.yaml: apiVersion must be secfabric.io/v1 and kind must be Package")
        name = (manifest.get("metadata") or {}).get("name", "")
        if not PKG_NAME_RE.match(str(name)):
            errors.append(f"package.yaml: invalid metadata.name {name!r}")

    # Verify every mutation and dataset has offline case coverage
    ops = []
    for rel in op_files:
        ops.extend((parsed.get(rel) or {}).get("operations") or [])
    case_entries = []
    for rel, doc in parsed.items():
        if rel.startswith("tests/cases/"):
            case_entries.extend(doc.get("cases") or [])

    covered_ops = {c.get("operation") for c in case_entries if c.get("operation")}
    for op in ops:
        if op.get("kind") == "mutation" and op.get("id") not in covered_ops:
            warnings.append(f"mutation operation {op.get('id')!r} has no direct operation test case (verify capability case coverage)")

    datasets = (parsed.get("datasets.yaml") or {}).get("datasets") or []
    covered_ds = {c.get("dataset") for c in case_entries if c.get("dataset") and (c.get("expect") or {}).get("rows") is not None}
    for ds in datasets:
        if ds.get("id") not in covered_ds:
            errors.append(f"datasets.yaml: dataset {ds.get('id')!r} requires an offline case with expect.rows")

    # Check interfaces.yaml readonly coverage when present
    if "interfaces.yaml" in parsed:
        classified = {e.get("operation") for e in (parsed["interfaces.yaml"].get("interfaces") or [])}
        unclassified = [op.get("id") for op in ops if op.get("kind") == "readonly" and op.get("id") not in classified]
        if unclassified:
            warnings.append(f"interfaces.yaml: {len(unclassified)} readonly operation(s) unclassified: {', '.join(unclassified)}")

    return files, errors, warnings


def compute_digest(files: dict[str, bytes]) -> str:
    h = hashlib.sha256()
    for name in sorted(files):
        h.update(name.encode("utf-8"))
        h.update(b"\x00")
        h.update(files[name])
    return h.hexdigest()


def main() -> int:
    parser = argparse.ArgumentParser(description="Preflight-check and pack an SFP v1 directory into a .sfpkg archive.")
    parser.add_argument("package_dir", help="Path to the SFP package directory")
    parser.add_argument("-o", "--output", help="Destination .sfpkg path (omit for preflight check only)")
    parser.add_argument("--overwrite", action="store_true", help="Allow overwriting an existing .sfpkg file")
    args = parser.parse_args()

    pkg_dir = pathlib.Path(args.package_dir)
    if not pkg_dir.is_dir():
        print(f"[error] Package directory not found: {pkg_dir}", file=sys.stderr)
        return 1

    files, errors, warnings = preflight(pkg_dir)
    for w in warnings:
        print(f"WARNING: {w}")
    for e in errors:
        print(f"ERROR: {e}", file=sys.stderr)
    if errors:
        print(f"[fail] Preflight failed with {len(errors)} error(s), {len(warnings)} warning(s)", file=sys.stderr)
        return 1

    digest = compute_digest(files)
    print(f"[ok] Preflight passed: {len(files)} file(s), 0 errors, {len(warnings)} warning(s), sha256={digest}")

    if args.output:
        out_path = pathlib.Path(args.output)
        if out_path.exists() and not args.overwrite:
            print(f"[error] Output file already exists (use --overwrite): {out_path}", file=sys.stderr)
            return 1
        out_path.parent.mkdir(parents=True, exist_ok=True)
        with tarfile.open(out_path, "w:gz") as tf:
            for rel in sorted(files):
                raw = files[rel]
                info = tarfile.TarInfo(name=rel)
                info.size = len(raw)
                info.mode = 0o644
                info.mtime = 0
                tf.addfile(info, io.BytesIO(raw))
        print(f"[ok] Packed {out_path} ({out_path.stat().st_size} bytes)")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
