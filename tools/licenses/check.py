#!/usr/bin/env python3
"""Offline, fail-closed license policy for go.mod and npm's complete lockfile."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import sys

HERE = Path(__file__).resolve().parent
ALLOWED = {"0BSD", "Apache-2.0", "BSD-2-Clause", "BSD-3-Clause", "BlueOak-1.0.0",
           "CC-BY-4.0", "CC0-1.0", "ISC", "MIT", "MIT-0", "MPL-2.0", "Python-2.0"}
FORBIDDEN = re.compile(r"(?:^|[^A-Z])(?:A?GPL|LGPL|SSPL|BUSL)(?:[^A-Z]|$)", re.I)


def check_expression(name, expression):
    if not isinstance(expression, str) or not expression.strip():
        raise ValueError(f"{name}: unknown license; review required")
    if FORBIDDEN.search(expression):
        raise ValueError(f"{name}: forbidden license {expression}")
    tokens = re.findall(r"[A-Za-z0-9.+-]+|[()]", expression)
    if not tokens or any(token not in ALLOWED | {"AND", "OR", "(", ")"} for token in tokens):
        raise ValueError(f"{name}: unknown license {expression}; review required")
    if re.sub(r"[A-Za-z0-9.+\-()\s]", "", expression):
        raise ValueError(f"{name}: unknown license expression {expression}")
    expect_license, depth = True, 0
    for token in tokens:
        if token == "(" and expect_license:
            depth += 1
        elif token in ALLOWED and expect_license:
            expect_license = False
        elif token in {"AND", "OR"} and not expect_license:
            expect_license = True
        elif token == ")" and not expect_license and depth:
            depth -= 1
        else:
            raise ValueError(f"{name}: malformed license expression {expression}")
    if expect_license or depth:
        raise ValueError(f"{name}: malformed license expression {expression}")


def check_go(root, go):
    env = dict(os.environ, GOTOOLCHAIN="local", GOPROXY="off", GOSUMDB="off")
    manifest = json.loads(subprocess.check_output([go, "mod", "edit", "-json"], cwd=root, env=env))
    if manifest.get("Replace"):
        raise ValueError("Go module replacements require a reviewed license inventory; remove the replacement before release")
    inventory = json.loads((HERE / "go-inventory.json").read_text())["modules"]
    for module in manifest.get("Require") or []:
        name = f"{module['Path']}@{module['Version']}"
        entry = inventory.get(name)
        if not entry:
            raise ValueError(f"{name}: unreviewed Go dependency; add exact-version license evidence")
        check_expression(name, entry["license"])
        if not entry.get("files"):
            raise ValueError(f"{name}: missing license evidence")
        for source in entry["files"]:
            digest = source["sha256"]
            if not re.fullmatch(r"[0-9a-f]{64}", digest):
                raise ValueError(f"{name}: invalid license evidence hash")
            contents = (HERE / "texts" / f"{digest}.txt").read_bytes()
            if hashlib.sha256(contents).hexdigest() != digest:
                raise ValueError(f"{name}: license evidence hash mismatch")
    return len(manifest.get("Require") or [])


def check_npm(root):
    lock = json.loads((root / "web/package-lock.json").read_text())
    if lock.get("lockfileVersion") not in (2, 3) or not isinstance(lock.get("packages"), dict):
        raise ValueError("unsupported npm lock format; license review required")
    packages = {name: entry for name, entry in lock["packages"].items() if name}
    for name, entry in packages.items():
        check_expression(f"{name}@{entry.get('version', '?')}", entry.get("license"))
    return len(packages)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=HERE.parents[1])
    parser.add_argument("--go", default=os.environ.get("GO", "go"))
    args = parser.parse_args()
    try:
        go_count = check_go(args.root.resolve(), args.go)
        npm_count = check_npm(args.root.resolve())
    except (ValueError, OSError, subprocess.CalledProcessError) as error:
        print(f"license-check: {error}", file=sys.stderr)
        return 1
    print(f"license-check: PASS ({go_count} Go modules, {npm_count} npm packages; no unknown or forbidden licenses)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
