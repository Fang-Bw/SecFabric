"""Exercise CLI Go-tool selection without starting a fleet or building a binary."""
import importlib.util
import json
import os
from pathlib import Path
import sys
import tempfile
import unittest
from unittest.mock import patch


SPEC = importlib.util.spec_from_file_location("performance", Path(__file__).with_name("performance.py"))
performance = importlib.util.module_from_spec(SPEC)
SPEC.loader.exec_module(performance)


class PerformanceToolSelectionTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="secfabric-perf-cli-")
        self.addCleanup(self.temp.cleanup)
        self.directory = Path(self.temp.name)
        self.binary = self.directory / "secfabric"
        self.binary.write_bytes(b"test-only-binary")

    def tool(self, name, label):
        path = self.directory / name
        path.write_text(f"#!{sys.executable}\nimport json, os, sys\n"
                        f"print(json.dumps({{'tool': {label!r}, 'args': sys.argv[1:], "
                        "'toolchain': os.environ.get('GOTOOLCHAIN')}))\n")
        path.chmod(0o755)
        return str(path)

    def inspect(self, argv, env):
        with patch.dict(os.environ, env, clear=True):
            args = performance.parse_args(["--binary", str(self.binary), *argv])
            result = json.loads(performance.read_build_info(args.go, args.binary, os.environ))
        self.assertEqual(["version", "-m", str(self.binary)], result["args"])
        self.assertEqual("local", result["toolchain"])
        return result["tool"]

    def test_explicit_flag_takes_precedence_over_go_environment(self):
        selected = self.tool("selected-go", "flag")
        other = self.tool("other-go", "environment")
        self.assertEqual("flag", self.inspect(["--go", selected], {"GO": other, "GOTOOLCHAIN": "auto"}))

    def test_go_environment_selects_the_executable(self):
        selected = self.tool("environment-go", "environment")
        self.assertEqual("environment", self.inspect([], {"GO": selected, "GOTOOLCHAIN": "auto"}))

    def test_path_go_is_used_when_no_override_exists(self):
        self.tool("go", "path")
        self.assertEqual("path", self.inspect([], {"PATH": str(self.directory), "GOTOOLCHAIN": "auto"}))


if __name__ == "__main__":
    unittest.main()
