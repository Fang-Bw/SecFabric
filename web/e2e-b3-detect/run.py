#!/usr/bin/env python3
"""Run the isolated B3 browser smoke test against an already built binary."""

import os
import re
import selectors
import shutil
import signal
import socket
import subprocess
import sys
import time
from pathlib import Path
from urllib.parse import urlparse

ROOT = Path(__file__).resolve().parents[2]
RESERVED_PORTS = {8080, 8081, 8082, 8083}


def checked_environment():
    env = os.environ.copy()
    temporary = env.get("TMPDIR")
    if not temporary or not Path(temporary).is_dir():
        raise RuntimeError("Set TMPDIR to an existing temporary directory")
    if env.get("GOTOOLCHAIN") != "local" or env.get("GOFLAGS") != "-p=2":
        raise RuntimeError("Set GOTOOLCHAIN=local and GOFLAGS=-p=2")
    binary_value = env.get("SF_E2E_BINARY")
    if not binary_value:
        raise RuntimeError("Set SF_E2E_BINARY to a freshly built secfabric binary")
    binary = Path(binary_value).expanduser()
    if not binary.is_absolute():
        binary = ROOT / binary
    binary = binary.resolve()
    if not binary.is_file() or not os.access(binary, os.X_OK):
        raise RuntimeError("SF_E2E_BINARY must be an executable file")
    node = shutil.which("node", path=env.get("PATH"))
    if not node:
        raise RuntimeError("Node 22 must be on PATH")
    version = subprocess.check_output([node, "--version"], text=True).strip()
    if not version.startswith("v22."):
        raise RuntimeError("This test requires Node 22 on PATH")
    env["SF_E2E_BINARY"] = str(binary)
    return env, node


def mock_readiness(process):
    captured = b""
    deadline = time.monotonic() + 20
    with selectors.DefaultSelector() as selector:
        selector.register(process.stdout, selectors.EVENT_READ)
        while time.monotonic() < deadline:
            if process.poll() is not None:
                raise RuntimeError("DAS mock exited before readiness")
            for key, _ in selector.select(timeout=1):
                captured += os.read(key.fileobj.fileno(), 4096)
            text = captured.decode(errors="replace")
            ready = re.search(r"Mock [^\n]+: (http://127\.0\.0\.1:\d+)\r?\n", text)
            credential = re.search(r"Credential \(shown once\): ([^\s]+)\r?\n", text)
            if ready and credential:
                return ready[1], credential[1]
    raise RuntimeError("DAS mock did not report readiness")


def random_port():
    with socket.socket() as listener:
        listener.bind(("127.0.0.1", 0))
        port = listener.getsockname()[1]
    if port in RESERVED_PORTS:
        raise RuntimeError("The random backend port is reserved")
    return port


def stop_owned(process, group=False):
    if process is None or process.poll() is not None:
        return
    if group:
        os.killpg(process.pid, signal.SIGTERM)
    else:
        process.terminate()
    try:
        process.wait(timeout=15)
    except subprocess.TimeoutExpired:
        if group:
            os.killpg(process.pid, signal.SIGKILL)
        else:
            process.kill()
        process.wait(timeout=5)


def interrupted(_signal, _frame):
    raise KeyboardInterrupt


def main():
    env, node = checked_environment()
    output = ROOT / ".cache/b3-detect"
    output.mkdir(parents=True, exist_ok=True)
    mock = browser = None
    try:
        mock = subprocess.Popen(
            [env["SF_E2E_BINARY"], "mock", "apt-sandbox/das-apt", "--listen", "127.0.0.1:0", "--seed", "42"],
            env=env, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE, stderr=subprocess.STDOUT,
        )
        url, credential = mock_readiness(mock)
        mock_port = urlparse(url).port
        if mock_port in RESERVED_PORTS:
            raise RuntimeError("The DAS mock selected a reserved port")
        port = random_port()
        env.update(SF_B3_MOCK_URL=url, SF_B3_MOCK_KEY=credential, SF_E2E_PORT=str(port))
        print(f"Isolated DAS mock on {mock_port}; backend on {port}", flush=True)
        browser = subprocess.Popen(
            [node, "node_modules/@playwright/test/cli.js", "test", "--config", "playwright.b3-detect.config.ts"],
            cwd=ROOT / "web", env=env, stdin=subprocess.DEVNULL,
            stdout=subprocess.PIPE, stderr=subprocess.STDOUT, start_new_session=True,
        )
        captured, _ = browser.communicate(timeout=720)
        safe = captured.decode(errors="replace").replace(credential, "[REDACTED]")
        (output / "chromium.log").write_text(safe)
        print(safe, end="", flush=True)
        print(f"Chromium exit: {browser.returncode}", flush=True)
        return browser.returncode
    finally:
        stop_owned(browser, group=True)
        stop_owned(mock)
        print("Owned Chromium runner and DAS mock stopped", flush=True)


if __name__ == "__main__":
    signal.signal(signal.SIGTERM, interrupted)
    try:
        sys.exit(main())
    except (RuntimeError, subprocess.SubprocessError) as error:
        print(f"B3 browser smoke: {error}", file=sys.stderr)
        sys.exit(1)
    except KeyboardInterrupt:
        sys.exit(130)
