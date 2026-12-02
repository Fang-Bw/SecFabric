import hashlib
import importlib.util
import json
import re
from pathlib import Path
import tarfile
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]


class ReleaseTests(unittest.TestCase):
    def test_archive_has_runtime_and_redistribution_files_and_checksum(self):
        script = ROOT / "tools/release/build.py"
        self.assertTrue(script.exists(), "release packager is missing")
        spec = importlib.util.spec_from_file_location("release_build", script)
        build = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(build)
        with tempfile.TemporaryDirectory(prefix="secfabric-release-test-") as temp:
            directory = Path(temp)
            binary = directory / "secfabric"
            binary.write_bytes(b"test-only-binary")
            binary.chmod(0o755)
            archive = directory / "secfabric_0.1.0_linux_amd64.tar.gz"
            build.package(ROOT, binary, archive)
            with tarfile.open(archive) as tar:
                names = tar.getnames()
                for required in ["secfabric", "LICENSE", "NOTICE", "README.md", "secfabric.yaml",
                                 "packages/waf/chaitin-safeline-v1-0-0", "packages/demo/demo-firewall",
                                 "packages/cmdb/netbox-v4", "packages/itsm/servicenow-itsm", "packages/siem/wazuh-siem",
                                 "packages/catalog.json", "docs/catalog/packages.md", "licenses/go-inventory.json",
                                 "docs/guides/quickstart.md", "licenses/zxcvbn/LICENSE.txt", "licenses/zxcvbn/README.md"]:
                    self.assertIn(required, names)
                self.assertFalse(any("flocks" in name.lower() for name in names if name.startswith("licenses/")))
                self.assertFalse(any("/upstream/" in name or name.endswith(("/CONVERSION_REPORT.md", "/conversion-report.json", "/manual-diff.json")) for name in names if name.startswith("packages/")))
                coverage = (ROOT / "docs/conversion-coverage.md").read_text()
                for link in re.findall(r"\]\((conversion/[^)]+\.json)\)", coverage):
                    self.assertIn("docs/" + link, names, "coverage records must remain reachable in releases")
                self.assertNotIn("CONTRIBUTING.md", names)
                self.assertNotIn("packages/converted", names)
                allowed_docs = {"guides", "spec", "api", "deployment.md", "conversion-coverage.md", "conversion", "images", "licenses", "catalog"}
                for name in names:
                    if name.startswith("docs/"):
                        self.assertIn(name.split("/")[1], allowed_docs)
                    self.assertFalse(any(name == f"docs/{part}" or name.startswith(f"docs/{part}/") for part in ["rounds", "plans", "superpowers", "design"]), name)
                tar.extractall(directory / "unpacked", filter="data")
                for path in (directory / "unpacked").rglob("*"):
                    if not path.is_file():
                        continue
                    try:
                        content = path.read_text()
                    except UnicodeError:
                        continue
                    self.assertIsNone(build.local_path(content), str(path.relative_to(directory)))
                self.assertTrue(tar.getmember("secfabric").mode & 0o111)
                self.assertFalse(any("node_modules" in name or "__pycache__" in name for name in names))
            build.write_checksums([archive], directory / "checksums.txt")
            self.assertEqual(f"{hashlib.sha256(archive.read_bytes()).hexdigest()}  {archive.name}\n",
                             (directory / "checksums.txt").read_text())

    def test_archive_scanner_rejects_machine_paths_in_arbitrary_text_members(self):
        spec = importlib.util.spec_from_file_location("release_build", ROOT / "tools/release/build.py")
        build = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(build)
        with tempfile.TemporaryDirectory(prefix="secfabric-release-scan-") as temp:
            directory = Path(temp)
            for absolute in ["/Users/alice/work/source", "/home/bob/work/source"]:
                source = directory / "payload.txt"
                source.write_text("diagnostic: " + absolute)
                archive = directory / "unsafe.tar.gz"
                with tarfile.open(archive, "w:gz") as tar:
                    tar.add(source, arcname="nested/arbitrary.txt")
                with self.assertRaisesRegex(ValueError, "nested/arbitrary.txt"):
                    build.verify_archive(archive)

    def test_scanner_allows_reviewed_vendor_routes_only(self):
        spec = importlib.util.spec_from_file_location("release_build", ROOT / "tools/release/build.py")
        build = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(build)
        self.assertIsNone(build.local_path('"path": "/home/login/restLogin"'))
        self.assertEqual("/home/bob/", build.local_path("/home/login/ok then /home/bob/work"))
        self.assertEqual("/home/runner/", build.local_path("/home/runner/work/secfabric"))
        self.assertEqual("/Users/", build.local_path("/Users/alice/src"))

    def test_readmes_start_with_release_quickstart_and_explain_converted_packages(self):
        for name in ["README.md", "README.en.md"]:
            content = (ROOT / name).read_text()
            first_section = content.split("\n## ")[1]
            self.assertIn("./secfabric demo", first_section)
            self.assertIn("127.0.0.1:8080", first_section)
            self.assertNotIn("make build", first_section)
            self.assertIn("docs/catalog/packages.md", content)
            self.assertIn("docs/catalog/datasets.md", content)
            self.assertIn("pkg pack", content)
            self.assertIn("pkg import", content)
            self.assertIn("catalog", content)

    def test_docker_healthcheck_works_without_a_shell(self):
        path = ROOT / "deploy/docker/Dockerfile"
        self.assertTrue(path.exists(), "container recipe is missing")
        text = path.read_text()
        self.assertIn("node:22.17.1", text)
        self.assertIn("golang:1.24.4", text)
        self.assertIn("distroless/static-debian12:nonroot", text)
        self.assertIn("CGO_ENABLED=0", text)
        self.assertIn("EXPOSE 8080", text)
        healthcheck = next(line for line in text.splitlines() if line.startswith("HEALTHCHECK"))
        self.assertEqual(["/secfabric", "healthcheck"], json.loads(healthcheck.split(" CMD ", 1)[1]))


if __name__ == "__main__":
    unittest.main()
