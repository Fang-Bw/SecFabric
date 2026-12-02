#!/usr/bin/env python3
"""Upgrade an actual historical demo database using the current serve command.

Only owned loopback listeners are used. The historical binary is built from a
git archive in a disposable secfabric-* directory; no checkout is modified.
Example: python3 tools/acceptance/upgrade.py --baseline 46aaa74 --binary bin/secfabric
"""
import argparse
import base64
from contextlib import closing, contextmanager
import hashlib
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import http.cookiejar
import json
import os
from pathlib import Path
import re
import socket
import sqlite3
import subprocess
import tempfile
import threading
import time
import urllib.error
import urllib.parse
import urllib.request

ROOT = Path(__file__).resolve().parents[2]
FAKE_MASTER_KEY = b"fake-upgrade-master-key-32-bytes"
FAKE_PASSWORD = "fake-upgrade-device-password"
BOOTSTRAP_PASSWORD = "fake-upgrade-bootstrap-password"
ADMIN_PASSWORD = "fake-upgrade-changed-password"


def ensure(condition, message):
    if not condition:
        raise AssertionError(message)


def free_port():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        port = listener.getsockname()[1]
    ensure(port not in range(8080, 8084), "Reserved port unexpectedly allocated")
    return port


class Client:
    def __init__(self, origin):
        self.origin = origin
        self.opener = urllib.request.build_opener(urllib.request.ProxyHandler({}),
                          urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))

    def request(self, method, path, body=None):
        data = None if body is None else json.dumps(body).encode()
        request = urllib.request.Request(self.origin + path, data=data, method=method,
                                         headers={"Content-Type": "application/json"})
        try:
            response = self.opener.open(request, timeout=60)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            payload = json.load(response)
            # Do not print response bodies: even synthetic-secret tests should
            # not establish a pattern of logging credentials on failures.
            code = payload.get("code", "unknown")
            route = urllib.parse.urlsplit(path).path
            ensure(response.status == 200, f"{method} {route}: HTTP {response.status}, code={code}")
            return payload

    def login(self, password):
        return self.request("POST", "/api/v1/auth/login", {"username": "admin", "password": password})


class ProbeUpstream(BaseHTTPRequestHandler):
    """Small independent probe upstream which survives the binary replacement.

    It supports only the historical demo authentication and health endpoints;
    an unknown route fails instead of silently accepting an incorrect probe.
    """
    def log_message(self, *_args):
        pass

    def reply(self, status, body):
        data = json.dumps(body).encode()
        self.send_response(status)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers.get("Content-Length", "0"))) or b"{}")
        if self.path not in ("/api/v1/login", "/login", "/session"):
            self.reply(404, {"error": "unknown route"})
            return
        if body.get("username") != "demo" or body.get("password") != FAKE_PASSWORD:
            self.reply(401, {"error": "invalid synthetic credentials"})
            return
        self.reply(200, {"code": 0, "message": "", "token": "fake-upgrade-session",
                         "data": {"token": "fake-upgrade-session"}})

    def do_GET(self):
        path = urllib.parse.urlsplit(self.path).path
        if path == "/health":
            self.reply(200, {"version": "1.0.0"})
            return
        if path == "/api/v1/system/info":
            if "SESSIONID=fake-upgrade-session" not in self.headers.get("Cookie", ""):
                self.reply(401, {"code": 401, "message": "session required"})
                return
            self.reply(200, {"code": 0, "message": "", "data": {"version": "1.0.0"}})
            return
        self.reply(404, {"error": "unknown route"})


@contextmanager
def upstream():
    server = ThreadingHTTPServer(("127.0.0.1", 0), ProbeUpstream)
    ensure(server.server_port not in range(8080, 8084), "Reserved upstream port allocated")
    worker = threading.Thread(target=server.serve_forever, daemon=True)
    worker.start()
    try:
        yield f"http://127.0.0.1:{server.server_port}"
    finally:
        server.shutdown()
        server.server_close()
        worker.join(timeout=5)


def demo_command(binary, config, help_text):
    command = [str(binary), "demo", "--config", str(config)]
    if "--fault-device" in help_text:
        command.append("--fault-device=0")
    # Keep default data sources, including their pre-D32 state-time mappings.
    return command


@contextmanager
def running(command, env, log_path, origin):
    with log_path.open("w") as log:
        process = subprocess.Popen(command, env=env, stdout=log, stderr=subprocess.STDOUT)
        try:
            client = Client(origin)
            ready(process, client)
            yield client
        finally:
            stop(process)


def stop(process):
    if process.poll() is not None:
        return
    process.terminate()
    try:
        process.wait(timeout=20)
    except subprocess.TimeoutExpired:
        process.kill()
        process.wait(timeout=5)
        raise AssertionError("Owned server required forced termination; no fixture exported")


def ready(process, client):
    deadline = time.monotonic() + 120
    while time.monotonic() < deadline:
        ensure(process.poll() is None, "Owned server exited before readiness; inspect the evidence log")
        try:
            client.request("GET", "/readyz")
            return
        except (urllib.error.URLError, TimeoutError, ConnectionError):
            time.sleep(.1)
    raise AssertionError("Owned server readiness timeout")


def validate_probe(result, device_id):
    error = result.get("error") or {}
    ensure(result.get("success") is True and not error,
           f"Device {device_id} probe failed: {error.get('code', 'unsuccessful')}")


def validate_devices(expected, devices, total):
    expected_ids = {item["id"] for item in expected}
    actual_ids = {item["id"] for item in devices}
    ensure(bool(expected_ids) and len(expected_ids) == len(expected), "Invalid original device inventory")
    ensure(total == len(devices) == len(actual_ids) and actual_ids == expected_ids,
           "Upgrade lost, duplicated, or added devices")


def prepare_baseline(client, address):
    client.login(BOOTSTRAP_PASSWORD)
    client.request("POST", "/api/v1/auth/change-password",
                   {"currentPassword": BOOTSTRAP_PASSWORD, "newPassword": ADMIN_PASSWORD})
    page = client.request("GET", "/api/v1/devices?page=1&pageSize=200")
    devices = page["items"]
    ensure(len(devices) >= 3 and len(devices) == page["total"], "Baseline demo inventory is incomplete")
    for device in devices:
        secret_name = "password" if device["packageName"] == "demo-firewall" else "credential"
        client.request("PATCH", f"/api/v1/devices/{device['id']}",
                       {"config": {"base_url": address, "username": "demo", "tls_verify": True},
                        "secrets": {secret_name: FAKE_PASSWORD}})
        validate_probe(client.request("POST", f"/api/v1/devices/{device['id']}/probe"), device["id"])
    return devices


def exercise_current(client, expected):
    page = client.request("GET", "/api/v1/devices?page=1&pageSize=200")
    devices = page["items"]
    validate_devices(expected, devices, page["total"])
    for device in devices:
        validate_probe(client.request("POST", f"/api/v1/devices/{device['id']}/probe"), device["id"])
    versions = {}
    for name in sorted({item["packageName"] for item in devices}):
        catalog_id = urllib.parse.quote(name, safe="")
        installed = client.request("POST", f"/api/v1/catalog/{catalog_id}/install")["package"]
        ensure(installed["name"] == name, "Catalog installed an unexpected package")
        versions[name] = installed["version"]
    changed = 0
    for device in devices:
        version = versions[device["packageName"]]
        changed += version != device["packageVersion"]
        switched = client.request("POST", f"/api/v1/devices/{device['id']}/package",
                                  {"packageName": device["packageName"], "packageVersion": version, "dryRun": False})
        ensure(switched["device"]["packageVersion"] == version, "Device did not switch package version")
        validate_probe(client.request("POST", f"/api/v1/devices/{device['id']}/probe"), device["id"])
    ensure(changed > 0, "Baseline does not exercise a version upgrade")
    persisted = client.request("GET", "/api/v1/devices?page=1&pageSize=200")
    validate_devices(expected, persisted["items"], persisted["total"])
    ensure(all(item["packageVersion"] == versions[item["packageName"]] for item in persisted["items"]),
           "Device package switches were not persisted")
    return {"probed_before_install": len(devices), "probed_after_switch": len(devices),
            "installed_packages": versions, "switched_devices": changed}


def install_renamed_package(client, previous, name):
    """Require an upgrade offer before explicit installation; retain both identities."""
    path = "/api/v1/catalog/" + urllib.parse.quote(name, safe="")
    before = client.request("GET", path)
    ensure(before["canUpgrade"] is True, "Historical package has no upgrade offer: " + name)
    ensure(before["installed"] is False, "Predecessor incorrectly marks successor installed")
    def identity(package):
        return package["id"], package["name"], package["version"]

    old = identity(previous)
    original = [identity(item) for item in before["installedVersions"]]
    ensure(original == [old], "Catalog must retain exactly the historical package identity")
    current = client.request("POST", path + "/install")["package"]
    ensure(current["name"] == name and current["version"] == before["version"],
           "Catalog installed an unexpected release")
    ensure(current["id"] != previous["id"], "New identity reused historical package ID")
    after = client.request("GET", path)
    ensure(after["installed"] is True and after["canUpgrade"] is False,
           "Explicit installation did not clear the upgrade offer")
    ensure(sorted(identity(item) for item in after["installedVersions"]) ==
           sorted(original + [identity(current)]), "Installation lost or changed package identities")
    return current


def package_snapshot(database):
    """Read a stopped, checkpointed database without writing WAL companions."""
    wal = Path(str(database) + "-wal")
    ensure(not wal.exists() or wal.stat().st_size == 0,
           "Package snapshot requires a stopped, checkpointed database")
    with closing(sqlite3.connect(f"file:{database}?mode=ro&immutable=1", uri=True)) as conn:
        return {(name, version): (digest, spec) for name, version, digest, spec in conn.execute(
            "SELECT name, version, digest, spec FROM sf_package ORDER BY name, version")}


def validate_preserved(before, after):
    ensure(bool(before), "Baseline has no stored packages")
    for identity, original in before.items():
        ensure(after.get(identity) == original, "Upgrade changed original package bytes or digest: " + "@".join(identity))


def build_baseline(revision, go, work, env, evidence):
    commit = subprocess.check_output(["git", "rev-parse", "--verify", revision + "^{commit}"], cwd=ROOT, text=True).strip()
    ensure(re.fullmatch(r"[0-9a-f]{40}", commit), "Baseline is not a commit")
    source = work / "baseline-source"
    source.mkdir()
    archive = work / "baseline.tar"
    with archive.open("wb") as out:
        subprocess.run(["git", "archive", commit], cwd=ROOT, stdout=out, check=True)
    subprocess.run(["tar", "-xf", str(archive), "-C", str(source)], check=True)
    binary = work / "baseline"
    toolchain = subprocess.check_output([go, "version"], env=env, text=True).strip()
    ensure(re.search(r"go1\.24\.\d+\b", toolchain), "Upgrade smoke requires a local Go 1.24.x executable")
    with (evidence / "baseline-build.log").open("w") as log:
        subprocess.run([go, "build", "-o", str(binary), "."], cwd=source, env=env,
                       stdout=log, stderr=subprocess.STDOUT, check=True)
    return binary, commit, toolchain


def export_fixture(database, output, commit, toolchain, devices):
    output.mkdir(parents=True, exist_ok=True)
    target = output / "metadata.db"
    ensure(not target.exists(), "Refusing to overwrite an existing historical fixture")
    with closing(sqlite3.connect(database)) as source, closing(sqlite3.connect(target)) as destination:
        source.backup(destination)
    snapshot = package_snapshot(target)
    provenance = {"baseline_commit": commit, "go_version": toolchain, "generation": "historical binary demo, then old API rebind and successful probes, orderly stop, SQLite backup",
                  "synthetic_only": True, "master_key_base64": base64.b64encode(FAKE_MASTER_KEY).decode(),
                  "admin_password": ADMIN_PASSWORD, "device_password": FAKE_PASSWORD,
                  "device_count": len(devices), "database_sha256": hashlib.sha256(target.read_bytes()).hexdigest(),
                  "packages": [{"name": name, "version": version, "digest": value[0],
                                "spec_sha256": hashlib.sha256(value[1].encode()).hexdigest()}
                               for (name, version), value in snapshot.items()]}
    (output / "provenance.json").write_text(json.dumps(provenance, indent=2) + "\n")


def parse_args(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--baseline", required=True, help="Historical git revision (for example 46aaa74)")
    parser.add_argument("--go", default=os.environ.get("GO") or "go")
    parser.add_argument("--binary", type=Path, default=ROOT / "bin/secfabric")
    parser.add_argument("--evidence", type=Path, default=ROOT / ".cache/acceptance/upgrade")
    parser.add_argument("--legacy-package", type=Path, help="Optional layered directory to import with the historical CLI before upgrading")
    parser.add_argument("--export-fixture", type=Path, help="Export the stopped historical DB before current starts")
    return parser.parse_args(argv)


def validate_dispatch_schema(database):
    """Require the durable dispatch schema after a historical database upgrade."""
    expected = ["sf_dispatch_rule", "sf_dispatch_record"]
    with closing(sqlite3.connect(database)) as db:
        tables = {row[0] for row in db.execute("SELECT name FROM sqlite_master WHERE type = 'table'")}
        ensure(set(expected).issubset(tables), "Dispatch tables are missing after upgrade")
        columns = {row[1] for row in db.execute("PRAGMA table_info(sf_change)")}
        ensure("dispatch_pending" in columns, "Change dispatch recovery marker was not migrated")
        ensure("dispatch_generated" in columns, "Dispatch quota source marker was not migrated")
        change_indexes = {row[1] for row in db.execute("PRAGMA index_list(sf_change)")}
        ensure("sf_change_dispatch_pending" in change_indexes, "Bounded recovery index is missing")
        ensure("sf_change_rate_source" in change_indexes, "Dispatch quota counting index is missing")
        record_columns = {row[1] for row in db.execute("PRAGMA table_info(sf_dispatch_record)")}
        ensure("failure_code" in record_columns, "Dispatch delivery failure code was not migrated")
        ensure("enrichment_method" in record_columns, "Dispatch enrichment method was not migrated")
        indexes = {row[1] for row in db.execute("PRAGMA index_list(sf_dispatch_record)")}
        ensure("sf_dispatch_record_dedup_time" in indexes, "Dispatch deduplication time index is missing")
        ensure("sf_dispatch_record_request_key" in indexes, "Dispatch execution lookup index is missing")
    return expected


def main(argv=None):
    args = parse_args(argv)
    binary, evidence = args.binary.resolve(), args.evidence.resolve()
    evidence.relative_to(ROOT)
    ensure(binary.is_file(), "Build the current binary before running the upgrade smoke")
    if args.export_fixture:
        args.export_fixture = args.export_fixture.resolve()
        args.export_fixture.relative_to(ROOT / "internal/registry/testdata/upgrade")
    evidence.mkdir(parents=True, exist_ok=True)
    env = {key: value for key, value in os.environ.items() if not key.startswith("SF_")}
    ensure(len(FAKE_MASTER_KEY) == 32, "Synthetic master key must contain 32 bytes")
    env.update(GOTOOLCHAIN="local", SF_MASTER_KEY=base64.b64encode(FAKE_MASTER_KEY).decode(),
               SF_BOOTSTRAP_ADMIN_PASSWORD=BOOTSTRAP_PASSWORD, SF_DEVICE_SECRET_DEMO_PASSWORD=FAKE_PASSWORD)
    report = {"status": "failed", "baseline": args.baseline,
              "current_binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest()}
    try:
        with tempfile.TemporaryDirectory(prefix="secfabric-upgrade-") as temporary:
            work = Path(temporary)
            old, commit, toolchain = build_baseline(args.baseline, args.go, work, env, evidence)
            report.update(baseline_commit=commit, go_version=toolchain)
            port = free_port()
            origin = f"http://127.0.0.1:{port}"
            config = work / "config.yaml"
            config.write_text(f"Name: upgrade\nHost: 127.0.0.1\nPort: {port}\nDataDir: {work}/data\n"
                              "Security:\n  CookieSecure: false\nCatalog:\n  AutoInstallBuiltin: false\nLog:\n  Level: error\n")
            help_text = subprocess.check_output([old, "demo", "--help"], env=env, text=True)
            with upstream() as address:
                with running(demo_command(old, config, help_text), env, evidence / "baseline.log", origin) as client:
                    devices = prepare_baseline(client, address)
                legacy = None
                if args.legacy_package:
                    source = args.legacy_package.resolve()
                    ensure((source / "upstream/package.yaml").is_file(), "Legacy input must contain an upstream manifest")
                    imported = subprocess.check_output([str(old), "pkg", "import", str(source), "--config", str(config)], env=env, text=True)
                    legacy = json.loads(imported)["package"]
                    report["legacy_layered_package"] = {key: legacy[key] for key in ["id", "name", "version", "digest"]}
                database = work / "data/secfabric.db"
                # Exercise legacy governance values without relying on endpoints
                # which did not exist in every historical baseline.
                legacy_governance = {"rateLimit": 7, "rateWindowSeconds": 90, "batchThreshold": 5}
                with closing(sqlite3.connect(database)) as db:
                    db.execute("INSERT OR REPLACE INTO sf_setting(key,value) VALUES('governance',?)",
                               (json.dumps(legacy_governance),))
                    db.commit()
                original = package_snapshot(database)
                report.update(baseline_packages=len(original), baseline_devices=len(devices))
                if args.export_fixture:
                    export_fixture(database, args.export_fixture, commit, toolchain, devices)
                # Never restart with demo: doing so would re-import/reseed and
                # conceal failures loading the stored historical state.
                with running([str(binary), "serve", "--config", str(config)], env,
                             evidence / "current.log", origin) as client:
                    client.login(ADMIN_PASSWORD)
                    settings = client.request("GET", "/api/v1/settings/guardrails")
                    ensure(settings["dispatchRateLimit"] == 300 and settings["dispatchRateWindowSeconds"] == 3600,
                           "Dispatch quota defaults were not applied to legacy governance settings")
                    ensure(all(settings[key] == value for key, value in legacy_governance.items()),
                           "Upgrade changed existing governance settings")
                    report["dispatch_quota_defaults"] = {key: settings[key] for key in ("dispatchRateLimit", "dispatchRateWindowSeconds")}
                    report["legacy_governance_preserved"] = True
                    if legacy:
                        detail = client.request("GET", f"/api/v1/packages/{legacy['id']}")
                        ensure(detail["name"] == legacy["name"] and detail["version"] == legacy["version"], "Legacy package identity changed")
                        ensure(detail["digest"] == legacy["digest"] and bool(detail["operations"]), "Legacy layered package cannot be decoded after upgrade")
                        report["legacy_layered_readable"] = True
                        report["legacy_operation_count"] = len(detail["operations"])
                    report.update(exercise_current(client, devices))
                    report["dispatch_tables"] = validate_dispatch_schema(database)
                    for path in ("/api/v1/dispatch-rules", "/api/v1/dispatch-records"):
                        page = client.request("GET", path)
                        ensure(page["items"] == [] and page["total"] == 0, "New dispatch metadata must be readable and empty")
                validate_preserved(original, package_snapshot(database))
                report.update(status="passed", original_packages_unchanged=True)
            with socket.socket() as check:
                ensure(check.connect_ex(("127.0.0.1", port)) != 0, "Owned server is still listening")
    except Exception as error:
        report["error"] = str(error)
        raise
    finally:
        (evidence / "result.json").write_text(json.dumps(report, indent=2) + "\n")
    print(f"PASS upgrade {args.baseline}: {report['baseline_devices']} devices, "
          f"{report['baseline_packages']} original packages preserved, {report['switched_devices']} version switches")


if __name__ == "__main__":
    main()
