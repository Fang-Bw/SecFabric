"""Batch-owned release guards; only value hashes from the historical audit remain."""
import hashlib
import json
from pathlib import Path
import re
import unittest
from package_history import assert_current

ROOT = Path(__file__).resolve().parents[2]


def strings(value, pointer=""):
    if isinstance(value, dict):
        for key, item in value.items():
            yield from strings(item, pointer + "/" + key)
    elif isinstance(value, list):
        for index, item in enumerate(value):
            yield from strings(item, pointer + "/" + str(index))
    elif isinstance(value, str):
        yield pointer, value


class S1QianxinEditorialTests(unittest.TestCase):
    def test_source_names_stay_in_provenance_fields(self):
        mappings = json.loads((ROOT / "docs/conversion/s1-qianxin-etc-mapping.json").read_text())["packages"]
        for name in {item["newPath"] for item in mappings}:
            for file in (ROOT / "packages" / name).rglob("*.yaml"):
                for pointer, value in strings(json.loads(file.read_text())):
                    if not re.search(r"flocks|octobus", value, re.I):
                        continue
                    # These enum fields are part of the existing evidence schema.
                    provenance = pointer.endswith(("/sourceRef", "/fieldSource", "/verification")) or "/sources/" in pointer
                    self.assertTrue(provenance, f"Source label in prose: {file.relative_to(ROOT)}:{pointer}")

    def test_readme_release_and_source_labels(self):
        mappings = json.loads((ROOT / "docs/conversion/s1-qianxin-etc-mapping.json").read_text())["packages"]
        for name in {item["newPath"] for item in mappings}:
            package = ROOT / "packages" / name
            metadata = json.loads((package / "package.yaml").read_text())["metadata"]
            readme = (package / "README.md").read_text()
            with self.subTest(package=name):
                self.assertIn("发布版本 `" + metadata["version"] + "`", readme)
                self.assertIn("release `" + metadata["version"] + "`", readme)
                prose, separator, sources = readme.partition("## sources")
                self.assertTrue(separator)
                self.assertTrue(sources.strip())
                self.assertNotRegex(prose, r"(?i)flocks|octobus")

    def test_all_residual_candidates_are_resolved(self):
        original = json.loads((ROOT / "docs/conversion/r15-residual-fields.json").read_text())
        mappings = json.loads((ROOT / "docs/conversion/s1-qianxin-etc-mapping.json").read_text())["packages"]
        wire = re.compile(r"/(request/(path|body/method)|mock/\d+/match/(path|bodyJSON/method))$")
        processed = 0
        for mapping in mappings:
            old = "packages/" + mapping["oldPath"] + "/"
            candidates = [entry for path, entries in original["files"].items()
                          if path.startswith(old) for entry in entries]
            hashes = {entry["sha256"] for entry in candidates}
            processed += len(candidates)
            current = ROOT / "packages" / mapping["newPath"]
            for file in current.rglob("*"):
                if file.suffix not in (".yaml", ".json") or file.name == "report.json":
                    continue
                for pointer, value in strings(json.loads(file.read_text())):
                    digest = hashlib.sha256(value.encode()).hexdigest()
                    if digest in hashes:
                        # Product identities are facts, and these exact labels are required by R16a.
                        identity = {"/catalog/product/title/zh": "天眼 SkyEye", "/catalog/product/title/en": "SkyEye"}
                        if mapping["newName"] == "qianxin-skyeye-v4-0-14-0-sp2" and file.name == "package.yaml" and identity.get(pointer) == value:
                            continue
                        if value == "overall_view" and pointer.endswith(("/input/properties/name/default", "/input/name", "/match/query/name")):
                            continue  # Dashboard selector transmitted on the wire, not prose.
                        self.assertRegex(pointer, wire, f"Unresolved prose candidate: {file.relative_to(ROOT)}:{pointer}")
        self.assertEqual(3483, processed)

    def test_renamed_packages_are_no_longer_installable_sources(self):
        mappings = json.loads((ROOT / "docs/conversion/s1-qianxin-etc-mapping.json").read_text())["packages"]
        # S1 mapping remains historical evidence; R16a adds metadata patch releases.
        releases = {'huorong-edr-v1-0': '1.0.9', 'qianxin-secgate3600-v3-6-6-0': '1.0.8', 'qianxin-secgate3600-web': '1.0.3', 'qihoo360-firewall-v5-5': '1.0.6', 'chaitin-muyun-v3': '1.0.6', 'qianxin-skyeye-v4-0-14-0-sp2': '1.0.6', 'qianxin-ngsoc-v4-15-1': '1.0.7', 'chaitin-dongjian-v2-8': '1.0.7', 'chaitin-safeline-v1-0-0': '1.0.9', 'huaweicloud-waf': '1.0.7', 'qihoo360-waf-v5-5': '1.0.6'}
        locked = {(row["name"], row["version"]) for row in
                  json.loads((ROOT / "packages/versions.lock").read_text())}
        for mapping in mappings:
            self.assertIn((mapping["newName"], mapping["newVersion"]), locked)
            if mapping["oldPath"] != mapping["newPath"]:
                self.assertFalse((ROOT / "packages" / mapping["oldPath"]).exists())
            manifest = json.loads((ROOT / "packages" / mapping["newPath"] / "package.yaml").read_text())
            self.assertEqual(mapping["newName"], manifest["metadata"]["name"])
            # Renames and their published digests remain exact; later locked
            # releases may extend this history without changing the mapping.
            assert_current(self, ROOT, mapping["newName"], manifest["metadata"]["version"],
                           releases.get(mapping["newName"], mapping["newVersion"]))


if __name__ == "__main__":
    unittest.main()
