#!/usr/bin/env python3
"""Preserve three installed Sangfor identities while installing their S1 names.

Build the unmodified R15 binary from a local git archive, import its packages,
create devices with its API, then restart the database with the current binary.
This supplements the shared R13c upgrade smoke; all upstreams are owned mocks.
"""
import argparse
import base64
from contextlib import contextmanager, ExitStack
import hashlib
import json
import os
from pathlib import Path
import re
import selectors
import subprocess
import tempfile
import time

import upgrade as u


PACKAGES = [
    ("firewall/sangfor-af-v8-0-85", "sangfor-af", "sangfor-af-v8-0-85"),
    ("edr/sangfor-edr-webcli", "sangfor-edr-webcli", "sangfor-edr"),
    ("ndr/sangfor-xdr", "sangfor-xdr", "sangfor-xdr-apps-api"),
]


@contextmanager
def mock(binary, mock_id, env):
    # Startup credentials stay in memory, never in an evidence log.
    process = subprocess.Popen([str(binary), "mock", mock_id, "--listen", "127.0.0.1:0"],
                               env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    try:
        data = b""
        deadline = time.monotonic() + 20
        with selectors.DefaultSelector() as selector:
            selector.register(process.stdout, selectors.EVENT_READ)
            while data.count(b"\n") < 3 and time.monotonic() < deadline:
                u.ensure(process.poll() is None, "Owned mock exited during startup")
                if selector.select(.2):
                    data += os.read(process.stdout.fileno(), 8192)
        address = re.search(rb"http://127\.0\.0\.1:(\d+)", data)
        credential = re.search(rb"Credential \(shown once\): ([^\r\n]+)", data)
        u.ensure(address is not None and credential is not None, "Invalid mock startup response")
        u.ensure(int(address.group(1)) not in range(8080, 8084), "Reserved mock port allocated")
        yield address.group(0).decode(), credential.group(1).decode()
    finally:
        u.stop(process)
        process.stdout.close()


def credentials(name, address, secret):
    config = {"base_url": address, "tls_verify": True}
    if name == "sangfor-af":
        config.update(username="demo", block_group_uuid="story-deny")
        return config, {"password": secret}
    if name == "sangfor-edr-webcli":
        config["username"] = "fixture-user"
        return config, {"cookie": "session=" + secret, "login_token": secret}
    config["access_key"] = "fake-s1-access"
    return config, {"secret_key": secret}


def verify_devices(client, expected):
    page = client.request("GET", "/api/v1/devices?page=1&pageSize=100")
    u.validate_devices(expected, page["items"], page["total"])
    original = {device["id"]: device for device in expected}
    for device in page["items"]:
        before = original[device["id"]]
        for key in ("name", "packageName", "packageVersion", "config", "labels", "enabled"):
            u.ensure(device[key] == before[key], f"Upgrade changed device {device['id']} {key}")
        u.validate_probe(client.request("POST", f"/api/v1/devices/{device['id']}/probe"), device["id"])


def exercise(old, binary, work, evidence, env):
    port = u.free_port()
    origin = f"http://127.0.0.1:{port}"
    config = work / "config.yaml"
    config.write_text(f"Name: s1-upgrade\nHost: 127.0.0.1\nPort: {port}\nDataDir: {work}/data\n"
                      "Security:\n  CookieSecure: false\nCatalog:\n  AutoInstallBuiltin: false\nLog:\n  Level: error\n")
    packages = []
    for path, name, _ in PACKAGES:
        result = subprocess.check_output([str(old), "pkg", "import",
                     str(work / "baseline-source/packages" / path), "--config", str(config)], env=env)
        package = json.loads(result)["package"]
        u.ensure(package["name"] == name, "Historical CLI imported an unexpected name")
        packages.append(package)
    with ExitStack() as stack:
        mocks = [stack.enter_context(mock(binary, path.split("/")[0] + "/" + new, env))
                 for path, _, new in PACKAGES]
        devices = []
        with u.running([str(old), "serve", "--config", str(config)], env,
                       evidence / "baseline.log", origin) as client:
            client.login(u.BOOTSTRAP_PASSWORD)
            client.request("POST", "/api/v1/auth/change-password",
                           {"currentPassword": u.BOOTSTRAP_PASSWORD, "newPassword": u.ADMIN_PASSWORD})
            for package, (address, secret) in zip(packages, mocks):
                values, secrets = credentials(package["name"], address, secret)
                devices.append(client.request("POST", "/api/v1/devices", {
                    "name": "S1 historical " + package["name"], "packageName": package["name"],
                    "packageVersion": package["version"], "enabled": True,
                    "labels": {"site": "s1-upgrade"}, "config": values, "secrets": secrets}))
            verify_devices(client, devices)
        database = work / "data/secfabric.db"
        original = u.package_snapshot(database)
        with u.running([str(binary), "serve", "--config", str(config)], env,
                       evidence / "current.log", origin) as client:
            client.login(u.ADMIN_PASSWORD)
            verify_devices(client, devices)
            installed = []
            for package, (_, _, new) in zip(packages, PACKAGES):
                detail = client.request("GET", f"/api/v1/packages/{package['id']}")
                for key in ("name", "version", "digest"):
                    u.ensure(detail[key] == package[key], "Stored historical package changed " + key)
                u.ensure(bool(detail["operations"]), "Stored package cannot be decoded")
                current = u.install_renamed_package(client, package, new)
                installed.append({"old_name": package["name"], "old_version": package["version"],
                                  "old_operations": len(detail["operations"]), "can_upgrade_before_install": True,
                                  "new_name": new, "new_version": current["version"]})
            verify_devices(client, devices)
        u.validate_preserved(original, u.package_snapshot(database))
    return {"devices": len(devices), "packages": installed, "original_packages_unchanged": True,
            "old_identity_probes_before_and_after": True, "new_installs_preserve_old_bindings": True}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--baseline", default="dbdaf49")
    parser.add_argument("--go", default=os.environ.get("GO", "go"))
    parser.add_argument("--binary", type=Path, default=u.ROOT / "bin/secfabric")
    parser.add_argument("--evidence", type=Path, default=u.ROOT / ".cache/s1-sangfor/upgrade-identities")
    args = parser.parse_args()
    binary, evidence = args.binary.resolve(), args.evidence.resolve()
    evidence.relative_to(u.ROOT)
    evidence.mkdir(parents=True, exist_ok=True)
    env = {key: value for key, value in os.environ.items() if not key.startswith("SF_")}
    env.update(GOTOOLCHAIN="local", GOFLAGS="-p=2", SF_MASTER_KEY=base64.b64encode(u.FAKE_MASTER_KEY).decode(),
               SF_BOOTSTRAP_ADMIN_PASSWORD=u.BOOTSTRAP_PASSWORD)
    report = {"status": "failed", "baseline": args.baseline,
              "current_binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest()}
    try:
        with tempfile.TemporaryDirectory(prefix="secfabric-s1-sangfor-upgrade-") as temporary:
            work = Path(temporary)
            old, commit, toolchain = u.build_baseline(args.baseline, args.go, work, env, evidence)
            report.update(baseline_commit=commit, go_version=toolchain)
            report.update(exercise(old, binary, work, evidence, env))
            report["status"] = "passed"
    finally:
        (evidence / "result.json").write_text(json.dumps(report, indent=2) + "\n")
    print(f"PASS S1 identities: {report['devices']} historical devices, original packages and probes preserved")


if __name__ == "__main__":
    main()
