#!/usr/bin/env python3
"""Exercise the current-platform archive from a temporary directory outside the checkout."""
import argparse
import hashlib
import http.cookiejar
import json
import os
from pathlib import Path
import platform
import re
import shutil
import socket
import subprocess
import tarfile
import tempfile
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[2]


def free_port():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        return listener.getsockname()[1]


def stop(process):
    if process.poll() is not None:
        return
    process.terminate()
    try:
        process.wait(timeout=10)
    except subprocess.TimeoutExpired:
        process.kill()
        process.wait(timeout=5)


def request_client(origin):
    jar = http.cookiejar.CookieJar()
    client = urllib.request.build_opener(urllib.request.ProxyHandler({}), urllib.request.HTTPCookieProcessor(jar))

    def request(method, path, body=None):
        data = None if body is None else json.dumps(body).encode()
        req = urllib.request.Request(origin + path, data=data, method=method,
                                     headers={"Content-Type": "application/json", "Origin": origin})
        try:
            response = client.open(req, timeout=30)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            value = json.load(response)
            assert response.status == 200, (path, response.status, value)
            return value
    return request


def ready(binary, origin, process, cwd, env):
    for _ in range(200):
        if process.poll() is not None:
            raise AssertionError("demo exited before readiness; inspect release-smoke.log")
        probe = subprocess.run([binary, "healthcheck", "--url", origin + "/readyz"],
                               cwd=cwd, env=env, capture_output=True)
        if probe.returncode == 0:
            return
        time.sleep(0.1)
    raise AssertionError("demo readiness timed out")


def exercise(binary, origin, cwd, env):
    request = request_client(origin)
    login = request("POST", "/api/v1/auth/login", {"username": "admin", "password": env["SF_BOOTSTRAP_ADMIN_PASSWORD"]})
    assert login["user"]["mustChangePassword"], login
    request("POST", "/api/v1/auth/change-password", {"currentPassword": env["SF_BOOTSTRAP_ADMIN_PASSWORD"], "newPassword": "fake-release-changed-password"})
    devices = request("GET", "/api/v1/devices")
    assert devices["total"] == 9, devices
    first = next(device for device in devices["items"] if device["name"] == "secfabric 防火墙 1（模拟）")
    search = request("POST", "/api/v1/data/searches", {"kind": "event", "dataTypes": ["process_start"], "time": {"earliest": "-1h", "latest": "now"}, "q": "host_ip=10.20.0.10 pname=curl"})
    assert len(search["rows"]) > 0, search
    query = request("POST", "/api/v1/query/capability", {"capability": "blocklist.read"})
    assert query["summary"]["ok"] == 2 and query["summary"]["failed"] == 1 and query["partial"], query
    changed = request("POST", "/api/v1/changes", {"capability": "network.block_ip", "selector": {"deviceIds": [first["id"]]},
                      "input": {"ip": "192.0.2.180"}, "reason": "Release archive acceptance", "ttl": "1h"})
    assert changed["status"] == "succeeded" and changed["risk"] == "L1", changed
    probe = request("POST", f"/api/v1/devices/{first['id']}/operations/blocklist.get/invoke", {"input": {"ip": "192.0.2.180"}})
    assert probe["data"]["exists"], probe
    rolled = request("POST", f"/api/v1/changes/{changed['id']}/rollback", {"reason": "Restore release acceptance baseline"})
    assert rolled["status"] == "rolled_back" and not rolled["drift"], rolled
    probe = request("POST", f"/api/v1/devices/{first['id']}/operations/blocklist.get/invoke", {"input": {"ip": "192.0.2.180"}})
    assert not probe["data"]["exists"], probe
    anchor = subprocess.check_output([binary, "audit", "checkpoint"], cwd=cwd, env=env, text=True)
    checkpoint = cwd / "checkpoint.json"
    checkpoint.write_text(anchor)
    verified = json.loads(subprocess.check_output([binary, "audit", "verify", "--checkpoint", checkpoint], cwd=cwd, env=env, text=True))
    assert verified["ok"], verified
    print(f"PASS: archive login → query (2 OK / 1 failed) → L1 block → rollback; checkpoint verified ({verified['checked']} events)", flush=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--version", default="dev")
    parser.add_argument("--archive", type=Path)
    parser.add_argument("--evidence", type=Path, default=ROOT / ".cache/r6/distribution")
    args = parser.parse_args()
    machine = {"x86_64": "amd64", "arm64": "arm64", "aarch64": "arm64"}[platform.machine()]
    archive = (args.archive or ROOT / "dist" / f"secfabric_{args.version}_{platform.system().lower()}_{machine}.tar.gz").resolve()
    checksums = dict(line.split("  ", 1)[::-1] for line in (archive.parent / "checksums.txt").read_text().splitlines())
    assert hashlib.sha256(archive.read_bytes()).hexdigest() == checksums[archive.name], "archive checksum mismatch"
    evidence = args.evidence.resolve()
    evidence.relative_to(ROOT)
    evidence.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="secfabric-release-smoke-", dir="/tmp") as temp:
        base = Path(temp)
        bundle, cwd = base / "bundle", base / "work"
        bundle.mkdir()
        cwd.mkdir()
        with tarfile.open(archive) as tar:
            for item in tar.getmembers():
                assert not (item.issym() or item.islnk() or Path(item.name).is_absolute() or ".." in Path(item.name).parts), "unsafe archive path"
            tar.extractall(bundle, filter="data")
        config = bundle / "secfabric.yaml"
        port = free_port()
        contents = re.sub(r"(?m)^Port:.*$", f"Port: {port}", config.read_text())
        config.write_text(re.sub(r"(?m)^Host:.*$", "Host: 127.0.0.1", contents))
        binary = bundle / "secfabric"
        env = dict(os.environ, SF_BOOTSTRAP_ADMIN_PASSWORD="fake-release-bootstrap-password", SF_META_DSN="")
        env.pop("SF_MASTER_KEY", None)
        env.pop("SF_MASTER_KEY_FILE", None)
        env.pop("SF_DEVICE_SECRET_DEMO_PASSWORD", None)
        env.pop("SF_EGRESS_PROXY", None)
        origin = f"http://127.0.0.1:{port}"
        version = subprocess.check_output([binary, "version"], cwd=cwd, env=env, text=True)
        assert f"secfabric {args.version} " in version, version
        print(version.strip(), flush=True)
        log_path = base / "release-smoke.log"
        with log_path.open("w") as log:
            process = subprocess.Popen([binary, "demo"], cwd=cwd, env=env, stdout=log, stderr=subprocess.STDOUT)
            try:
                ready(binary, origin, process, cwd, env)
                exercise(binary, origin, cwd, env)
            finally:
                stop(process)
                shutil.copyfile(log_path, evidence / "release-smoke.log")
        assert "fake-release-" not in log_path.read_text(), "fixture password leaked in logs"
    print("PASS: packaged demo ran outside checkout; backend stopped and temporary directory removed", flush=True)


if __name__ == "__main__":
    main()
