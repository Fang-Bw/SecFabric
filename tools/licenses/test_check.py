"""License policy tests use temporary manifests; the repository locks never change."""
import json
import os
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]


class LicensePolicyTests(unittest.TestCase):
    def setUp(self):
        self.temp = tempfile.TemporaryDirectory(prefix="secfabric-license-")
        self.addCleanup(self.temp.cleanup)
        self.root = Path(self.temp.name)
        shutil.copy(ROOT / "go.mod", self.root / "go.mod")
        (self.root / "web").mkdir()
        self.lock = json.loads((ROOT / "web/package-lock.json").read_text())

    def run_check(self):
        (self.root / "web/package-lock.json").write_text(json.dumps(self.lock))
        return subprocess.run(["make", "license-check", f"LICENSE_ROOT={self.root}"], cwd=ROOT,
                              text=True, capture_output=True, env=os.environ)

    def test_real_manifests_pass(self):
        result = self.run_check()
        self.assertEqual(0, result.returncode, result.stdout + result.stderr)

    def test_make_rejects_fictional_forbidden_dependencies_in_temporary_lock(self):
        for license_id in ["GPL-3.0-only", "AGPL-3.0-or-later", "LGPL-2.1", "SSPL-1.0", "BUSL-1.1", "(MIT OR GPL-2.0)"]:
            with self.subTest(license=license_id):
                self.lock["packages"]["node_modules/secfabric-fictional-fixture"] = {"version": "1.0.0", "license": license_id}
                result = self.run_check()
                self.assertNotEqual(0, result.returncode)
                self.assertIn("forbidden", result.stderr)

    def test_unknown_npm_and_go_dependencies_fail_closed(self):
        self.lock["packages"]["node_modules/secfabric-unknown-fixture"] = {"version": "1.0.0"}
        result = self.run_check()
        self.assertNotEqual(0, result.returncode)
        self.assertIn("unknown", result.stderr)
        self.lock["packages"].pop("node_modules/secfabric-unknown-fixture")
        with (self.root / "go.mod").open("a") as file:
            file.write("\nrequire example.invalid/secfabric-unreviewed v1.0.0\n")
        result = self.run_check()
        self.assertNotEqual(0, result.returncode)
        self.assertIn("unreviewed", result.stderr)

    def test_replacements_require_review(self):
        with (self.root / "go.mod").open("a") as file:
            file.write("\nreplace github.com/google/uuid => ./unknown\n")
        result = self.run_check()
        self.assertNotEqual(0, result.returncode)
        self.assertIn("replacement", result.stderr)

    def test_malformed_license_expressions_fail_closed(self):
        for expression in ["OR", "MIT OR", "MIT MIT", "(MIT", "MIT)"]:
            with self.subTest(expression=expression):
                self.lock["packages"]["node_modules/secfabric-expression-fixture"] = {"version": "1.0.0", "license": expression}
                result = self.run_check()
                self.assertNotEqual(0, result.returncode)
                self.assertIn("expression", result.stderr)


if __name__ == "__main__":
    unittest.main()
