#!/usr/bin/env python3
"""Run PostgreSQL tests and the built binary against a disposable local cluster.

Uses only a disposable secfabric-pg-* directory below TMPDIR and never accepts an existing database DSN.
Requires PostgreSQL binaries, Go 1.24 and a previously built bin/secfabric.
"""
import argparse
import http.cookiejar
import http.server
import threading
import json
import os
from pathlib import Path
import shutil
import socket
import subprocess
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
    if process.poll() is None:
        process.terminate()
        try:
            process.wait(timeout=15)
        except subprocess.TimeoutExpired:
            process.kill()
            process.wait(timeout=5)


def binary_flow(base, dsn, env, binary):
    port = free_port()
    config = base / "secfabric.yaml"
    config.write_text(
        f"Name: pg-acceptance\nHost: 127.0.0.1\nPort: {port}\n"
        f"DataDir: {base}/app\nMetadata:\n  Dialect: postgres\n"
        "Catalog:\n  AutoInstallBuiltin: false\nSecurity:\n  CookieSecure: false\nDevServer:\n  Enabled: false\n"
    )
    app_env = dict(env, SF_META_DSN=dsn, SF_BOOTSTRAP_ADMIN_PASSWORD="fake-pg-bootstrap-password")
    # Exercise the actual CLI up/down/up against a fresh database before serving.
    for direction in ("up", "down", "up"):
        subprocess.run([binary, "migrate", direction, "--config", config], env=app_env, check=True)
    origin = f"http://127.0.0.1:{port}"
    jar = http.cookiejar.CookieJar()
    client = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar))

    def request(method, path, body=None):
        data = None if body is None else json.dumps(body).encode()
        req = urllib.request.Request(origin + path, data=data, method=method,
                                     headers={"Content-Type": "application/json"})
        try:
            response = client.open(req, timeout=10)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            return response.status, json.load(response), response.headers

    def ready(process):
        for _ in range(200):
            if process.poll() is not None:
                raise AssertionError("secfabric exited before readiness; inspect binary.log")
            try:
                with urllib.request.urlopen(origin + "/readyz", timeout=1) as response:
                    if response.status == 200:
                        return
            except (urllib.error.URLError, TimeoutError):
                time.sleep(0.05)
        raise AssertionError("secfabric did not become ready")

    log_path = base / "binary.log"
    with log_path.open("w") as log:
        process = subprocess.Popen([binary, "demo", "--data-sources=false", "--config", config], env=app_env,
                                   stdout=log, stderr=subprocess.STDOUT)
        try:
            ready(process)
            status, body, headers = request("POST", "/api/v1/auth/login", {
                "username": "admin", "password": app_env["SF_BOOTSTRAP_ADMIN_PASSWORD"]})
            assert status == 200 and body["user"]["mustChangePassword"], body
            assert "HttpOnly" in headers["Set-Cookie"]
            status, body, _ = request("GET", "/api/v1/users")
            assert status == 403 and body["code"] == "SF_PASSWORD_CHANGE_REQUIRED", body
            status, body, _ = request("POST", "/api/v1/auth/change-password", {
                "currentPassword": app_env["SF_BOOTSTRAP_ADMIN_PASSWORD"],
                "newPassword": "fake-pg-changed-password"})
            assert status == 200, body
            status, body, _ = request("POST", "/api/v1/users", {
                "username": "pg.operator", "displayName": "PG operator", "password": "fake-pg-user-password"})
            assert status == 200 and body["user"]["username"] == "pg.operator", body
            status, body, _ = request("GET", "/api/v1/users")
            assert status == 200 and body["total"] == 2, body
            status, packages, _ = request("GET", "/api/v1/packages")
            assert status == 200 and packages["total"] == 1, packages
            package_id = packages["items"][0]["id"]
            status, devices, _ = request("GET", "/api/v1/devices")
            assert status == 200 and devices["total"] == 3, devices
            assert all(d["secrets"] == {"password": "set"} for d in devices["items"])
            status, result, _ = request("POST", "/api/v1/query/capability", {"capability": "blocklist.read"})
            assert status == 200 and result["summary"]["ok"] == 2 and result["summary"]["failed"] == 1, result
            assert result["partial"] and not result["truncated"], result
            first = devices["items"][0]
            status, probe, _ = request("POST", f"/api/v1/devices/{first['id']}/probe", {})
            assert status == 200 and probe["success"], probe
            status, direct, _ = request("POST", f"/api/v1/devices/{first['id']}/operations/system.info/invoke", {"input": {}})
            assert status == 200 and direct["data"]["version"] == "1.0.0-demo", direct
            status, blocked, _ = request("DELETE", f"/api/v1/packages/{package_id}")
            assert status == 409 and blocked["code"] == "SF_PACKAGE_IN_USE", blocked
            status, disabled, _ = request("PATCH", f"/api/v1/packages/{package_id}", {"status": "disabled"})
            assert status == 200, disabled
            status, blocked, _ = request("POST", f"/api/v1/devices/{first['id']}/operations/system.info/invoke", {"input": {}})
            assert status == 409 and blocked["code"] == "SF_PACKAGE_DISABLED", blocked
            status, active, _ = request("PATCH", f"/api/v1/packages/{package_id}", {"status": "active"})
            assert status == 200, active
            print("PASS: PG package/device/probe/readonly/query partial failure/reference protection/disable-enable", flush=True)
            status, changed, _ = request("POST", "/api/v1/changes", {
                "capability": "network.block_ip", "selector": {"deviceIds": [first["id"]]},
                "input": {"ip": "192.0.2.180"}, "reason": "PG governance acceptance", "ttl": "1h"})
            assert status == 200 and changed["status"] == "succeeded", changed
            status, rolled, _ = request("POST", f"/api/v1/changes/{changed['id']}/rollback", {"reason": "Restore acceptance baseline"})
            assert status == 200 and rolled["status"] == "rolled_back" and not rolled["drift"], rolled
            status, result, _ = request("POST", f"/api/v1/devices/{first['id']}/operations/blocklist.get/invoke", {"input": {"ip": "192.0.2.180"}})
            assert status == 200 and not result["data"]["exists"], result
            print("PASS: PG binary governed L1 mutation and persisted manual rollback", flush=True)
            status, body, _ = request("GET", "/api/v1/audit/verify")
            assert status == 200 and body["ok"] and body["checked"] >= 4, body
            print(f"PASS: PG binary bootstrap/login/forced change/create user/audit verify ({body['checked']} events)", flush=True)
            status, body, _ = request("POST", "/api/v1/auth/logout", {})
            assert status == 200, body
        finally:
            stop(process)
    raw = log_path.read_text()
    assert "fake-pg-" not in raw and "Initial admin password" not in raw


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binary", type=Path, default=ROOT / "bin/secfabric")
    parser.add_argument("--go", default=shutil.which("go"))
    parser.add_argument("--pg-bin", type=Path, default=Path("/opt/homebrew/bin"))
    parser.add_argument("--evidence", type=Path, default=ROOT / ".cache/r5/postgres")
    args = parser.parse_args()
    evidence = args.evidence.resolve()
    evidence.relative_to(ROOT)
    evidence.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="secfabric-pg-") as directory:
        base = Path(directory)
        cluster = base / "cluster"
        work = base / "work"
        work.mkdir()
        port = free_port()
        dsn = f"postgres://secfabric_test@127.0.0.1:{port}/postgres?sslmode=disable"
        env = dict(os.environ, GOTOOLCHAIN="local", SF_TEST_POSTGRES_DSN=dsn, TMPDIR=str(work))
        started = False
        try:
            with (base / "initdb.log").open("w") as log:
                subprocess.run([args.pg_bin / "initdb", "-D", cluster, "-U", "secfabric_test",
                                "--auth=trust", "--encoding=UTF8", "--no-locale"],
                               env=env, stdout=log, stderr=subprocess.STDOUT, check=True)
            subprocess.run([args.pg_bin / "pg_ctl", "-D", cluster, "-l", base / "postgres.log",
                            "-o", f"-h 127.0.0.1 -p {port} -k {base}", "-w", "start"], env=env, check=True)
            started = True
            print(f"Isolated PostgreSQL: {base}, listening only on 127.0.0.1:{port}", flush=True)
            # The optional protocol fetch test uses only our authored local fixture.
            # This is not an upstream/live OctoBus acceptance claim.
            fixture = (ROOT / "internal/convert/octobus/testdata/demo.yaml").read_bytes()
            class ProtocolFixture(http.server.BaseHTTPRequestHandler):
                def do_GET(self):
                    if self.path != "/capsets/demo/openapi.json":
                        self.send_error(404)
                        return
                    self.send_response(200)
                    self.send_header("Content-Type", "application/yaml")
                    self.end_headers()
                    self.wfile.write(fixture)
                def log_message(self, *args):
                    pass
            protocol = http.server.ThreadingHTTPServer(("127.0.0.1", 0), ProtocolFixture)
            worker = threading.Thread(target=protocol.serve_forever, daemon=True)
            worker.start()
            test_env = dict(env, SF_TEST_OCTOBUS_URL=f"http://127.0.0.1:{protocol.server_port}",
                            SF_TEST_OCTOBUS_CAPSET="demo", SF_TEST_OCTOBUS_TOKEN="fake-local-protocol-key")
            try:
                subprocess.run([args.go, "test", "-count=1", "-v", "./..."], cwd=ROOT, env=test_env, check=True)
            finally:
                protocol.shutdown()
                protocol.server_close()
                worker.join(timeout=5)
            binary_flow(base, dsn, env, args.binary.resolve())
        finally:
            if started:
                subprocess.run([args.pg_bin / "pg_ctl", "-D", cluster, "-m", "fast", "-w", "stop"], check=True)
            for name in ("initdb.log", "postgres.log", "binary.log"):
                if (base / name).exists():
                    shutil.copyfile(base / name, evidence / ("acceptance-" + name))
        print("PASS: all PG tests and CLI migration up/down/up; backend and PostgreSQL stopped", flush=True)
    print("PASS: isolated PostgreSQL temporary directory removed", flush=True)


if __name__ == "__main__":
    main()
