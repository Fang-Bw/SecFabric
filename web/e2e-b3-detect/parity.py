"""Run B3 fixtures with the shared, mandatorily isolated parity tool.

Set OCTOBUS_REFERENCE to the pinned read-only checkout and TMPDIR to an owned
secfabric-b3-detect-* directory. Only temporary fixture copies receive Topsec's
fixed protocol material. Reference source is never copied by this wrapper.
"""

import collections
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import tempfile
import time


def process_table():
    rows = {}
    for line in subprocess.check_output(
            ["ps", "-axo", "pid=,ppid=,pgid=,lstart="], text=True).splitlines():
        child, parent, group, birth = line.split(maxsplit=3)
        rows[int(child)] = (int(parent), int(group), birth)
    return rows


def descendant_groups(pid):
    """Find only this invocation's groups, including the detached gateway."""
    rows = process_table()
    owned = {pid}
    while True:
        added = {child for child, (parent, _, _) in rows.items() if parent in owned} - owned
        if not added:
            break
        owned.update(added)
    groups = {rows[child][1] for child in owned if child in rows}
    return {group: {child: birth for child, (_, candidate, birth) in rows.items()
                    if candidate == group}
            for group in groups if group != os.getpgrp()
            and all(child in owned for child, (_, candidate, _) in rows.items() if candidate == group)}


def signal_owned(groups, sig):
    current = process_table()
    for group, members in groups.items():
        # A group can outlive its leader. Match surviving member birth times to
        # avoid signaling a recycled group ID belonging to another batch.
        if not any(child in current and current[child][1:] == (group, birth)
                   for child, birth in members.items()):
            continue
        try:
            os.killpg(group, sig)
        except ProcessLookupError:
            pass


def stop_tool(process, groups):
    groups.update(descendant_groups(process.pid))
    signal_owned(groups, signal.SIGTERM)
    try:
        process.wait(timeout=10)
    except subprocess.TimeoutExpired:
        pass
    signal_owned(groups, signal.SIGKILL)
    process.wait()


def interrupted(_signum, _frame):
    raise KeyboardInterrupt("B3 parity interrupted")


def run_tool(command, root, env, log, timeout=1200):
    previous = signal.signal(signal.SIGTERM, interrupted)
    process = None
    groups = {}
    deadline = time.monotonic() + timeout
    try:
        process = subprocess.Popen(command, cwd=root, env=env, stdout=log,
                                   stderr=subprocess.STDOUT, start_new_session=True)
        while True:
            groups.update(descendant_groups(process.pid))
            try:
                return process.wait(timeout=min(1, max(0, deadline - time.monotonic())))
            except subprocess.TimeoutExpired:
                if time.monotonic() >= deadline:
                    raise
    finally:
        # The official tool normally cleans up itself. On timeout/interruption,
        # also terminate the gateway's independent group before deleting fixtures.
        signal.signal(signal.SIGTERM, signal.SIG_IGN)
        try:
            if process is not None:
                stop_tool(process, groups)
        finally:
            signal.signal(signal.SIGTERM, previous)


def main():
    root = Path(__file__).resolve().parents[2]
    temporary = Path(os.environ["TMPDIR"]).resolve()
    if not temporary.name.startswith("secfabric-b3-detect-"):
        raise SystemExit("TMPDIR must be an owned secfabric-b3-detect-* directory")
    reference = Path(os.environ["OCTOBUS_REFERENCE"]).resolve()
    commit = subprocess.check_output(
        ["git", "--no-optional-locks", "-C", str(reference), "rev-parse", "HEAD"],
        text=True,
    ).strip()
    if not commit.startswith("fe5f59b"):
        raise SystemExit("The B3 fixtures require the pinned reference commit")
    facts = (reference / "services/topsec__edr/src/topsec-edr.js").read_text()
    material = {}
    for name, field, length in (
        ("AES_KEY", "aes_key", 32),
        ("AES_IV", "aes_iv", 16),
        ("SIGN_SALT", "sign_salt", None),
    ):
        match = re.search(
            r"const\s+" + name + r"\s*=\s*(?:Buffer\.from\()?(['\"])([^'\"\n]+)\1",
            facts,
        )
        if not match or (length and len(match[2].encode()) != length):
            raise SystemExit("Pinned Topsec protocol material shape changed")
        material[field] = match[2]
    ids = re.findall(
        r'Register\(Definition\{ID: "([^"]+)"',
        (root / "internal/mock/registry_b3-detect.go").read_text(),
    )
    if len(ids) != 20 or len(set(ids)) != 20:
        raise SystemExit("Unexpected B3 package inventory")
    evidence = root / ".cache/b3-detect/finalize-2"
    evidence.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="parity-b3-", dir=temporary) as staging:
        copies = []
        for ident in ids:
            target = Path(staging) / ident
            shutil.copytree(root / "packages" / ident, target)
            (target / "tests/parity/report.json").unlink(missing_ok=True)
            copies.append(target)
            if ident != "edr/topsec-edr":
                continue
            for fixture in (target / "tests/parity").glob("*.json"):
                if fixture.name == "report.json":
                    continue
                case = json.loads(fixture.read_text())
                case["sfp"]["secret"].update(material)
                fixture.chmod(0o600)
                fixture.write_text(json.dumps(case, ensure_ascii=False, indent=2) + "\n")
        command = [os.environ.get("GO", "go"), "run", "./tools/octobus-parity",
                   "-logs", str(evidence / "parity-logs"), *map(str, copies)]
        env = dict(os.environ, GOTOOLCHAIN="local", GOFLAGS="-p=2")
        with (evidence / "parity.log").open("w") as log:
            code = run_tool(command, root, env, log)
        reports = []
        local_paths = []
        diagnostics = evidence / "parity-reports"
        diagnostics.mkdir(exist_ok=True)
        for ident, target in zip(ids, copies):
            report_path = target / "tests/parity/report.json"
            if not report_path.is_file():
                raise SystemExit("Shared tool did not produce every fresh report")
            data = report_path.read_bytes()
            if any(value.encode() in data for value in material.values()):
                raise SystemExit("Refusing to copy a report containing protocol material")
            report = json.loads(data)
            if report.get("referenceUnchanged") is not True:
                raise SystemExit("Reference immutability was not verified")
            # Ignored local diagnostics preserve failures even when they cannot
            # be included in the distributable package. They contain no material.
            diagnostic = diagnostics / (ident.replace("/", "--") + ".json")
            diagnostic.write_bytes(data)
            diagnostic.chmod(0o600)
            if b"/Users/" in data or str(temporary).encode() in data:
                local_paths.append(ident)
            reports.append((ident, data, report))
        # Validate every report before updating any package evidence.
        summary = []
        for ident, data, report in reports:
            summary.append({
                "package": ident, "status": report["status"],
                "verification": report["verification"],
                "referenceUnchanged": report["referenceUnchanged"],
                "cases": dict(collections.Counter(c["status"] for c in report["cases"])),
            })
        (evidence / "parity-summary.json").write_text(json.dumps(
            {"exit": code, "packages": summary, "localPathReports": local_paths}, indent=2) + "\n")
        if local_paths:
            raise SystemExit("Refusing to copy reports containing local paths; see local parity-reports diagnostics")
        for ident, data, _ in reports:
            (root / "packages" / ident / "tests/parity/report.json").write_bytes(data)
        print(json.dumps({"exit": code, "packages": len(summary)}))
        return code


if __name__ == "__main__":
    raise SystemExit(main())
