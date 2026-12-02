#!/usr/bin/env python3
"""Measure a disposable 100-device SQLite demo fleet using a previously built binary.

Run: python3 tools/acceptance/performance.py --binary bin/secfabric
The only listeners and HTTP requests use loopback. Evidence is saved inside the
repository; the child process and /tmp/secfabric-perf-* directory are cleaned up.
"""
import argparse
import hashlib
import http.cookiejar
import json
import math
import os
from pathlib import Path
import platform
import re
import resource
import socket
import statistics
import subprocess
import tempfile
import threading
import time
import urllib.error
import urllib.request

ROOT = Path(__file__).resolve().parents[2]
BAD_LOG = re.compile(r"SQLITE_BUSY|database is locked|lease (?:conflict|lost)|SF_(?:CHANGE|LEASE)_BUSY", re.I)


def ensure(condition, message):
    if not condition:
        raise AssertionError(message)


def latency_summary(samples):
    ensure(bool(samples), "At least one latency sample is required")
    ordered = sorted(samples)
    return {"repetitions": len(samples), "percentile_method": "nearest-rank",
            "p50_ms": ordered[math.ceil(len(samples) * .50) - 1],
            "p95_ms": ordered[math.ceil(len(samples) * .95) - 1],
            "mean_ms": statistics.mean(samples), "min_ms": ordered[0],
            "max_ms": ordered[-1], "samples_ms": samples}


def validate_targets(detail, device_ids, status):
    ensure(detail.get("status") == status, f"Expected change status {status}")
    targets = detail.get("targets", [])
    ensure(len(targets) == len(device_ids), "Incomplete change target count")
    ensure({target.get("deviceId") for target in targets} == set(device_ids),
           "Missing or duplicate change targets")
    ensure(all(target.get("status") == status and not target.get("errorCode")
               and not target.get("error") and not target.get("drift") for target in targets),
           "A change target failed, drifted, or returned an error")
    validate_log(json.dumps(detail))


def validate_log(text):
    matched = BAD_LOG.search(text)
    ensure(matched is None, "SQLite contention or lease error found: " + (matched.group() if matched else ""))


class Client:
    def __init__(self, origin, token=None):
        self.origin, self.token = origin, token
        self.client = urllib.request.build_opener(
            urllib.request.ProxyHandler({}),
            urllib.request.HTTPCookieProcessor(http.cookiejar.CookieJar()))

    def request(self, method, path, body=None):
        headers = {"Content-Type": "application/json"}
        if self.token:
            headers["Authorization"] = "Bearer " + self.token
        data = None if body is None else json.dumps(body).encode()
        request = urllib.request.Request(self.origin + path, method=method, data=data, headers=headers)
        try:
            response = self.client.open(request, timeout=180)
        except urllib.error.HTTPError as error:
            response = error
        with response:
            payload = json.load(response)
            ensure(response.status == 200, f"{method} {path}: HTTP {response.status}, {payload}")
            return payload

    def login(self, username, password, changed):
        result = self.request("POST", "/api/v1/auth/login", {"username": username, "password": password})
        ensure(result["user"]["mustChangePassword"], "Expected first-login password change")
        self.request("POST", "/api/v1/auth/change-password", {"currentPassword": password, "newPassword": changed})


def free_port():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        return listener.getsockname()[1]


def stop(process):
    if process.poll() is not None:
        return False
    process.terminate()
    try:
        process.wait(timeout=20)
        return False
    except subprocess.TimeoutExpired:
        process.kill()
        process.wait(timeout=5)
        return True


def ready(process, client):
    deadline = time.monotonic() + 120
    while time.monotonic() < deadline:
        ensure(process.poll() is None, "Demo exited before readiness; inspect server.log")
        try:
            client.request("GET", "/readyz")
            return
        except (urllib.error.URLError, TimeoutError, ConnectionError):
            time.sleep(.1)
    raise AssertionError("Demo did not become ready within 120 seconds")


class RSSSampler:
    def __init__(self, process):
        self.process, self.peak_kib = process, 0
        self.finished = threading.Event()
        self.worker = threading.Thread(target=self.sample, daemon=True)
        self.worker.start()

    def sample(self):
        while not self.finished.is_set():
            result = subprocess.run(["ps", "-o", "rss=", "-p", str(self.process.pid)],
                                    text=True, stdout=subprocess.PIPE, stderr=subprocess.DEVNULL)
            if result.returncode == 0 and result.stdout.strip().isdigit():
                self.peak_kib = max(self.peak_kib, int(result.stdout.strip()))
            self.finished.wait(.1)

    def close(self):
        self.finished.set()
        self.worker.join(timeout=5)


def validate_query(result, device_ids, target_ip=None, present=None):
    summary = result["summary"]
    ensure(summary["matched"] == len(device_ids) and summary["ok"] == len(device_ids), "Query missed devices")
    ensure(summary["failed"] == 0 and summary["timeout"] == 0 and summary["unsupported"] == 0,
           "Query returned a failed, timed-out or unsupported device")
    ensure(not result["partial"] and not result["truncated"], "Query result was partial or truncated")
    ensure({row["deviceId"] for row in result["results"]} == set(device_ids), "Query device set mismatch")
    if target_ip is not None:
        for row in result["results"]:
            found = any(item["target"] == target_ip for item in row["data"]["items"])
            ensure(found == present, "Read-back does not match expected mutation or rollback")


def exercise(origin, count, repetitions, evidence):
    admin = Client(origin)
    admin.login("admin", "fake-perf-bootstrap-password", "fake-perf-admin-changed")
    settings = admin.request("GET", "/api/v1/settings/guardrails")
    ensure(not settings["allowSelfApproval"], "Separation of duties must remain enabled")
    ensure(count > settings["batchThreshold"], "Fleet must exceed the default batch escalation threshold")
    created = admin.request("POST", "/api/v1/users", {"username": "perf.approver",
                            "displayName": "Performance independent approver", "password": "fake-perf-approver-password"})
    roles = admin.request("GET", "/api/v1/roles")["items"]
    role_id = next(role["id"] for role in roles if role["name"] == "approver")
    admin.request("POST", f"/api/v1/users/{created['user']['id']}/bindings", {"roleId": role_id})
    approver = Client(origin)
    approver.login("perf.approver", "fake-perf-approver-password", "fake-perf-approver-changed")
    token = admin.request("POST", "/api/v1/auth/tokens", {"name": "Performance smoke",
                          "scopes": ["device:read", "query:execute", "change:create", "change:read", "change:rollback"]})
    integration = Client(origin, token["secret"])
    page = integration.request("GET", "/oapi/v1/devices?page=1&pageSize=200")
    ensure(page["total"] == count and len(page["items"]) == count, "Demo fleet size differs from requested count")
    device_ids = [device["id"] for device in page["items"]]
    payload = {"capability": "blocklist.read", "selector": {"deviceIds": device_ids}}
    started = time.perf_counter()
    validate_query(integration.request("POST", "/oapi/v1/query/capability", payload), device_ids)
    warmup_ms = (time.perf_counter() - started) * 1000
    samples = []
    for _ in range(repetitions):
        started = time.perf_counter()
        result = integration.request("POST", "/oapi/v1/query/capability", payload)
        samples.append((time.perf_counter() - started) * 1000)
        validate_query(result, device_ids)
    capabilities = integration.request("GET", "/oapi/v1/capabilities")["items"]
    capability = next(item for item in capabilities if item["id"] == "network.block_ip")
    ensure(capability["risk"] == "L1", "Smoke must exercise a nominal L1 capability")
    target_ip = "192.0.2.189"
    started = time.perf_counter()
    pending = integration.request("POST", "/oapi/v1/changes", {
        "capability": "network.block_ip", "selector": {"deviceIds": device_ids},
        "input": {"ip": target_ip}, "reason": "100-device performance baseline", "ttl": "1h"})
    planned_ms = (time.perf_counter() - started) * 1000
    ensure(pending["risk"] == "L2" and pending["status"] == "pending_approval", "Batch must escalate to L2 approval")
    ensure(len(pending["plan"]) == count and all("batch_size" in item["riskReasons"] for item in pending["plan"]),
           "Expected batch-size escalation on every target")
    ensure(pending["requesterUserId"] != created["user"]["id"], "Approver must differ from requester")
    started = time.perf_counter()
    completed = approver.request("POST", f"/api/v1/changes/{pending['id']}/approve", {"comment": "Independent performance acceptance review"})
    apply_ms = (time.perf_counter() - started) * 1000
    validate_targets(completed, device_ids, "succeeded")
    ensure(all(target.get("verified") for target in completed["targets"]), "Every mutation must pass verification")
    validate_query(integration.request("POST", "/oapi/v1/query/capability", payload), device_ids, target_ip, True)
    started = time.perf_counter()
    rolled = integration.request("POST", f"/oapi/v1/changes/{pending['id']}/rollback", {"reason": "Restore performance baseline"})
    rollback_ms = (time.perf_counter() - started) * 1000
    validate_targets(rolled, device_ids, "rolled_back")
    validate_query(integration.request("POST", "/oapi/v1/query/capability", payload), device_ids, target_ip, False)
    audit = admin.request("GET", "/api/v1/audit/verify")
    ensure(audit["ok"], "Audit chain verification failed")
    for name, detail in [("pending", pending), ("succeeded", completed), ("rolled-back", rolled)]:
        (evidence / f"change-{name}.json").write_text(json.dumps(detail, indent=2) + "\n")
    return {"query": dict(latency_summary(samples), warmup_ms=warmup_ms),
            "change": {"id": pending["id"], "risk": "L2", "targets": count, "status": completed["status"],
                       "plan_ms": planned_ms, "approve_apply_verify_ms": apply_ms, "rollback_ms": rollback_ms,
                       "rollback_status": rolled["status"], "independent_approval": True},
            "audit_events_checked": audit["checked"], "guardrails": settings}, token["secret"]


def parse_args(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--go", default=os.environ.get("GO") or "go",
                        help="Go executable for build metadata (default: GO environment variable or go on PATH)")
    parser.add_argument("--binary", type=Path, default=ROOT / "bin/secfabric")
    parser.add_argument("--devices", type=int, default=100)
    parser.add_argument("--repetitions", type=int, default=20)
    parser.add_argument("--evidence", type=Path, default=ROOT / ".cache/r6/performance")
    return parser.parse_args(argv)


def read_build_info(go, binary, env):
    return subprocess.check_output([go, "version", "-m", binary],
                                   env=dict(env, GOTOOLCHAIN="local"), text=True)


def main():
    args = parse_args()
    ensure(21 <= args.devices <= 200, "Performance devices must be between 21 and 200")
    ensure(1 <= args.repetitions <= 100, "Repetitions must be between 1 and 100")
    binary, evidence = args.binary.resolve(), args.evidence.resolve()
    binary.relative_to(ROOT)
    evidence.relative_to(ROOT)
    ensure(binary.is_file(), "Build bin/secfabric before running the performance smoke")
    evidence.mkdir(parents=True, exist_ok=True)
    env = {key: value for key, value in os.environ.items() if not key.startswith("SF_")}
    env.update(GOTOOLCHAIN="local", SF_BOOTSTRAP_ADMIN_PASSWORD="fake-perf-bootstrap-password",
               SF_DEVICE_SECRET_DEMO_PASSWORD="fake-perf-device-password")
    version = subprocess.check_output([binary, "version"], env=env, text=True).strip()
    build = read_build_info(args.go, binary, env)
    (evidence / "build-info.txt").write_text(build)
    result = {"status": "failed", "version": version, "binary_sha256": hashlib.sha256(binary.read_bytes()).hexdigest(),
              "machine": {"platform": platform.platform(), "architecture": platform.machine(), "logical_cpus": os.cpu_count(),
                          "python": platform.python_version()}, "devices": args.devices, "database": "isolated SQLite",
              "started_at": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime())}
    started = time.perf_counter()
    try:
        with tempfile.TemporaryDirectory(prefix="secfabric-perf-", dir="/tmp") as directory:
            base, port = Path(directory), free_port()
            env["TMPDIR"] = directory
            config = base / "secfabric.yaml"
            config.write_text(f"Name: secfabric-performance\nHost: 127.0.0.1\nPort: {port}\nDataDir: {base}/data\n"
                              "Metadata:\n  Dialect: sqlite\nSecurity:\n  CookieSecure: false\n"
                              "DevServer:\n  Enabled: false\nLog:\n  Level: info\n")
            with (evidence / "server.log").open("w") as log:
                process = subprocess.Popen([binary, "demo", "--config", config, "--devices", str(args.devices), "--fault-device", "0"],
                                           cwd=ROOT, env=env, stdout=log, stderr=subprocess.STDOUT)
                sampler = RSSSampler(process)
                try:
                    origin = f"http://127.0.0.1:{port}"
                    ready(process, Client(origin))
                    result["startup_ms"] = (time.perf_counter() - started) * 1000
                    measurements, token = exercise(origin, args.devices, args.repetitions, evidence)
                    result.update(measurements)
                finally:
                    result["forced_kill"] = stop(process)
                    sampler.close()
                    result["server_exit_code"] = process.returncode
                    result["sampled_peak_rss_bytes"] = sampler.peak_kib * 1024
                    result["rss_sampling_interval_seconds"] = .1
            raw = (evidence / "server.log").read_text()
            validate_log(raw)
            ensure("fake-perf-" not in raw and token not in raw, "Credentials appeared in server logs")
            ensure(not result["forced_kill"], "Server needed forced termination")
            result["sqlite_busy_or_lease_errors"] = False
        result["status"] = "passed"
    except Exception as error:
        result["error"] = str(error)
        raise
    finally:
        result["elapsed_seconds"] = time.perf_counter() - started
        usage = resource.getrusage(resource.RUSAGE_CHILDREN)
        result["child_peak_rss_bytes"] = int(usage.ru_maxrss) * (1 if platform.system() == "Darwin" else 1024)
        result["child_peak_rss_note"] = "OS high-water mark for this script's children; includes server and small ps/version helpers"
        (evidence / "summary.json").write_text(json.dumps(result, indent=2) + "\n")
        print(json.dumps(result, indent=2), flush=True)
    print("PASS: temporary SQLite fleet removed; server and simulators stopped", flush=True)


if __name__ == "__main__":
    main()
