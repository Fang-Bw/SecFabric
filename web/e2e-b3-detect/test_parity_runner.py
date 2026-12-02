"""Evidence freshness regression; no Go, reference runtime or network is used."""

import importlib.util
import json
import os
from pathlib import Path
import signal
import subprocess
import sys
import tempfile
import time
import unittest
from unittest.mock import patch


class ParityEvidenceTest(unittest.TestCase):
    def load_runner(self):
        spec = importlib.util.spec_from_file_location("b3_parity", Path(__file__).with_name("parity.py"))
        runner = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(runner)
        return runner

    def test_early_tool_failure_cannot_reuse_previous_reports(self):
        runner = self.load_runner()
        with tempfile.TemporaryDirectory(prefix="secfabric-b3-detect-parity-test-") as directory:
            base = Path(directory)
            root, reference = base / "repo", base / "reference"
            source = reference / "services/topsec__edr/src/topsec-edr.js"
            source.parent.mkdir(parents=True)
            source.write_text("const AES_KEY = Buffer.from('fake0123456789012345678901234567');\n"
                              "const AES_IV = Buffer.from('fake012345678901');\n"
                              "const SIGN_SALT = 'fake-salt';\n")
            ids = ["edr/topsec-edr"] + [f"test/fake-{n}" for n in range(19)]
            registry = root / "internal/mock/registry_b3-detect.go"
            registry.parent.mkdir(parents=True)
            registry.write_text("\n".join(f'Register(Definition{{ID: "{ident}"' for ident in ids))
            stale = json.dumps({"referenceUnchanged": True, "status": "passed",
                                "verification": "octobus-request", "cases": []})
            for ident in ids:
                path = root / "packages" / ident / "tests/parity/report.json"
                path.parent.mkdir(parents=True)
                path.write_text(stale)
            env = {"TMPDIR": str(base), "OCTOBUS_REFERENCE": str(reference)}
            with patch.dict(os.environ, env), \
                    patch.object(runner, "__file__", str(root / "web/e2e-b3-detect/parity.py")), \
                    patch.object(runner.subprocess, "check_output", return_value="fe5f59b\n"), \
                    patch.object(runner, "run_tool", return_value=1):
                with self.assertRaisesRegex(SystemExit, "fresh report"):
                    runner.main()
            self.assertFalse((root / ".cache/b3-detect/finalize-2/parity-summary.json").exists())
            for ident in ids:
                self.assertEqual(stale, (root / "packages" / ident / "tests/parity/report.json").read_text())

    def test_timeout_stops_detached_descendant_group(self):
        runner = self.load_runner()
        with tempfile.TemporaryDirectory(prefix="secfabric-b3-detect-process-test-") as directory:
            root = Path(directory)
            pidfile = root / "child.pid"
            program = ("import pathlib, subprocess, sys, time\n"
                       "p = subprocess.Popen([sys.executable, '-c', 'import time; time.sleep(300)'], start_new_session=True)\n"
                       "pathlib.Path(sys.argv[1]).write_text(str(p.pid))\n"
                       "time.sleep(300)\n")
            child = None
            try:
                with (root / "process.log").open("w") as log:
                    with self.assertRaises(subprocess.TimeoutExpired):
                        runner.run_tool([sys.executable, "-c", program, str(pidfile)],
                                        root, os.environ.copy(), log, timeout=1)
                child = int(pidfile.read_text())
                for _ in range(50):
                    state = subprocess.run(["ps", "-p", str(child), "-o", "stat="],
                                           capture_output=True, text=True).stdout.strip()
                    if not state or state.startswith("Z"):
                        return
                    time.sleep(0.02)
                self.fail("Detached child is still alive after runner timeout")
            finally:
                if child is None and pidfile.exists():
                    child = int(pidfile.read_text())
                if child is not None:
                    try:
                        os.killpg(child, signal.SIGKILL)
                    except ProcessLookupError:
                        pass

    def test_sigterm_stops_all_owned_process_groups(self):
        with tempfile.TemporaryDirectory(prefix="secfabric-b3-detect-term-test-") as directory:
            root = Path(directory)
            pidfile = root / "owned.json"
            child_code = ("import json, os, pathlib, subprocess, sys, time\n"
                          "p = subprocess.Popen([sys.executable, '-c', 'import time; time.sleep(300)'], start_new_session=True)\n"
                          "pathlib.Path(sys.argv[1]).write_text(json.dumps([os.getpid(), p.pid]))\n"
                          "time.sleep(300)\n")
            wrapper_code = ("import importlib.util, os, pathlib, sys\n"
                            "s = importlib.util.spec_from_file_location('runner', sys.argv[1])\n"
                            "m = importlib.util.module_from_spec(s); s.loader.exec_module(m)\n"
                            "m.run_tool([sys.executable, '-c', sys.argv[2], sys.argv[3]], pathlib.Path.cwd(), os.environ.copy(), sys.stdout)\n")
            owned = []
            with (root / "term.log").open("w") as log:
                process = subprocess.Popen([sys.executable, "-c", wrapper_code,
                                            str(Path(__file__).with_name("parity.py").resolve()),
                                            child_code, str(pidfile)], stdout=log,
                                           stderr=subprocess.STDOUT, start_new_session=True)
                try:
                    for _ in range(100):
                        if pidfile.exists():
                            break
                        time.sleep(0.02)
                    owned = json.loads(pidfile.read_text())
                    process.terminate()
                    process.wait(timeout=15)
                    for _ in range(50):
                        states = [subprocess.run(["ps", "-p", str(pid), "-o", "stat="],
                                                 capture_output=True, text=True).stdout.strip()
                                  for pid in owned]
                        if all(not state or state.startswith("Z") for state in states):
                            return
                        time.sleep(0.02)
                    self.fail("SIGTERM left an owned process group alive")
                finally:
                    for group in [process.pid, *owned]:
                        try:
                            os.killpg(group, signal.SIGKILL)
                        except ProcessLookupError:
                            pass
                    process.wait(timeout=5)


if __name__ == "__main__":
    unittest.main()
