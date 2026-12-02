"""Exercise the real historical acceptance suites after a future patch release.

All edits and catalog generation happen in a disposable repository copy. This
test deliberately runs Go and the two S1 Python suites, never itself recursively.
"""
import copy
import json
import os
import re
from pathlib import Path
import shutil
import subprocess
import tempfile
import unittest

ROOT = Path(__file__).resolve().parents[2]


def copy_repository(target):
    shutil.copytree(ROOT, target, ignore=shutil.ignore_patterns(
        ".git", ".cache", ".superpowers", "node_modules", "bin",
        "__pycache__", "*.pyc", "AGENTS.local.md", "test-results", "playwright-report"))


def patch_demo(root):
    package = root / "packages/demo/demo-firewall"
    manifest = package / "package.yaml"
    text = manifest.read_text()
    match = re.search(r"(?m)^  version: (\d+)\.(\d+)\.(\d+)$", text)
    assert match, "Expected the authored demo manifest's stable version"
    version = f"{match[1]}.{match[2]}.{int(match[3]) + 1}"
    manifest.write_text(text[:match.start()] + "  version: " + version + text[match.end():])
    readme = package / "README.md"
    readme.write_text(readme.read_text() + "\nAdditional demo patch regression.\n")


def write_json(path, value):
    path.write_text(json.dumps(value, ensure_ascii=False, indent=2) + "\n")


def patch_package(root, relative, add_case=True):
    package = root / "packages" / relative
    manifest = package / "package.yaml"
    document = json.loads(manifest.read_text())
    old = document["metadata"]["version"]
    major, minor, patch = map(int, old.split("."))
    new = f"{major}.{minor}.{patch + 1}"
    document["metadata"]["version"] = new
    write_json(manifest, document)
    readme = package / "README.md"
    readme.write_text(readme.read_text().replace(f"`{old}`", f"`{new}`") +
                      "\nAdditional independently authored patch coverage.\n")
    cases = sorted((package / "tests/cases").glob("*.yaml"))
    if cases and add_case:
        document = json.loads(cases[0].read_text())
        extra = copy.deepcopy(document["cases"][0])
        extra["name"] += " r16c0 patch regression"
        document["cases"].append(extra)
        write_json(cases[0], document)


def extend_sangfor_surface(root):
    """Add real executable coverage without changing any historical member."""
    package = root / "packages/ndr/sangfor-sip"
    operation_file = next((package / "operations").glob("*.yaml"))
    document = json.loads(operation_file.read_text())
    operation = copy.deepcopy(next(op for op in document["operations"] if op["kind"] == "readonly"))
    old_id = operation["id"]
    operation["id"] = "history_probe.read"
    operation["title"] = {"zh": "历史兼容性探针", "en": "Historical compatibility probe"}
    document["operations"].append(operation)
    write_json(operation_file, document)
    interface_file = package / "interfaces.yaml"
    interfaces = json.loads(interface_file.read_text())
    interfaces["interfaces"].append({"operation": operation["id"], "class": "raw",
                                     "status": "confirmed", "fieldSource": "octobus-impl",
                                     "note": "Authored regression alias."})
    write_json(interface_file, interfaces)
    for path in (package / "tests/cases").glob("*.yaml"):
        document = json.loads(path.read_text())
        matching = next((c for c in document["cases"] if c.get("operation") == old_id), None)
        if matching:
            extra = copy.deepcopy(matching)
            extra.update(name="history probe read", operation=operation["id"])
            document["cases"].append(extra)
            write_json(path, document)
            break
    else:
        raise AssertionError("Historical operation has no executable contract")
    extend_data_contract(package, "datasets.yaml", "datasets", "id", "dataset", "history-probe")
    extend_data_contract(package, "capabilities.yaml", "bindings", "capability", "capability",
                         "x-sangfor.history_probe.read")


def extend_data_contract(package, filename, collection, identity, case_key, new_id):
    path = package / filename
    document = json.loads(path.read_text())
    covered = {c[case_key] for file in (package / "tests/cases").glob("*.yaml")
               for c in json.loads(file.read_text())["cases"] if case_key in c}
    item = copy.deepcopy(next(item for item in document[collection] if item[identity] in covered))
    old_id = item[identity]
    item[identity] = new_id
    document[collection].append(item)
    if collection == "bindings":
        definition = copy.deepcopy(next(d for d in document["definitions"] if d["id"] == old_id))
        definition["id"] = new_id
        document["definitions"].append(definition)
    write_json(path, document)
    for path in (package / "tests/cases").glob("*.yaml"):
        document = json.loads(path.read_text())
        matching = next((c for c in document["cases"] if c.get(case_key) == old_id), None)
        if matching:
            extra = copy.deepcopy(matching)
            extra.update(name="history probe " + case_key, **{case_key: new_id})
            document["cases"].append(extra)
            write_json(path, document)
            return
    raise AssertionError("Historical operation has no executable contract")


def extend_vendor_surfaces(root):
    # Reordering must not change which historical capability a test exercises.
    patch_package(root, "ndr/threatbook-tdp")
    path = root / "packages/ndr/threatbook-tdp/capabilities.yaml"
    document = json.loads(path.read_text())
    document["bindings"].reverse()
    write_json(path, document)

    patch_package(root, "waf/aliyun-waf3")
    path = root / "packages/waf/aliyun-waf3/capabilities.yaml"
    document = json.loads(path.read_text())
    binding = copy.deepcopy(document["bindings"][0])
    definition = copy.deepcopy(document["definitions"][0])
    binding["capability"] = definition["id"] = "x-aliyun.history_probe.read"
    binding["output"] = {"historyOnly": "${true}"}
    definition["output"] = {"type": "object", "properties": {"historyOnly": {"type": "boolean"}},
                            "required": ["historyOnly"], "additionalProperties": False}
    document["bindings"].insert(0, binding)
    document["definitions"].append(definition)
    write_json(path, document)

    # A newly documented read endpoint does not turn the original address-group
    # mutations into safe reads; their existing security assertions still apply.
    package = root / "packages/firewall/huawei-usg6000e"
    path = next((package / "operations").glob("*.yaml"))
    document = json.loads(path.read_text())
    operation = copy.deepcopy(document["operations"][0])
    operation.update(id="history_probe.read", kind="readonly", risk="L0", idempotent=True,
                     sourceRef="fixture:r16c0#Read", auth="none",
                     input={"type": "object", "properties": {}},
                     request={"method": "GET", "path": "/r16c0/read"},
                     response={"data": "resp.body"})
    document["operations"].append(operation)
    write_json(path, document)
    path = package / "interfaces.yaml"
    document = json.loads(path.read_text())
    interface = copy.deepcopy(document["interfaces"][0])
    interface["operation"] = operation["id"]
    document["interfaces"].append(interface)
    write_json(path, document)


def replace_member(value, previous, replacement):
    if isinstance(value, dict):
        return {key: replace_member(item, previous, replacement) for key, item in value.items()}
    if isinstance(value, list):
        return [replace_member(item, previous, replacement) for item in value]
    return replacement if value == previous else value


def assert_coverage_replacements_rejected(test, root, run, go):
    package = root / "packages/ndr/sangfor-sip"
    original = {path: path.read_bytes() for path in package.rglob("*") if path.is_file()}
    lock = root / "packages/versions.lock"
    locked = lock.read_bytes()
    case_file = sorted((package / "tests/cases").glob("*.yaml"))[0]
    operation_file = sorted((package / "operations").glob("*.yaml"))[0]
    replacements = [
        ("cases", case_file, "cases", "name", "replaced historical case"),
        ("operations", operation_file, "operations", "id", "history_replaced.read"),
        ("datasets", package / "datasets.yaml", "datasets", "id", "history-replaced"),
        ("bindings", package / "capabilities.yaml", "bindings", "capability", "x-sangfor.history_replaced.read"),
    ]
    for kind, file, collection, key, replacement in replacements:
        with test.subTest(replaced=kind):
            patch_package(root, "ndr/sangfor-sip", add_case=False)
            previous = json.loads(file.read_text())[collection][0][key]
            for path in package.rglob("*.yaml"):
                write_json(path, replace_member(json.loads(path.read_text()), previous, replacement))
            generated = run(go, "run", "./tools/catalogbundle")
            test.assertEqual(0, generated.returncode, generated.stdout)
            result = run(go, "test", "-count=1", "-run", "^TestR16c0CatalogHistory$", "./internal/pkgspec")
            test.assertNotEqual(0, result.returncode, result.stdout)
            test.assertIn("historical " + kind + " member missing", result.stdout)
            for path, data in original.items():
                path.write_bytes(data)
            lock.write_bytes(locked)


class PackageHistoryPatchTests(unittest.TestCase):
    def test_future_patch_preserves_history_and_rejects_corruption(self):
        with tempfile.TemporaryDirectory(prefix="secfabric-r16c0-history-") as temporary:
            root = Path(temporary) / "repo"
            copy_repository(root)
            # Three S1 families, R13e installation and an older vendor release.
            for relative in ["vuln/chaitin-dongjian-v2-8", "firewall/threatbook-onesig-v2-5-3-20260321",
                             "ndr/sangfor-sip", "firewall/dptech-fw-v4-6-10",
                             "firewall/huawei-usg6000e"]:
                patch_package(root, relative)
            extend_sangfor_surface(root)
            patch_demo(root)
            extend_vendor_surfaces(root)
            go = os.environ.get("GO", "go")
            env = dict(os.environ, GOTOOLCHAIN="local", GOFLAGS="-p=2")

            def run(*args):
                return subprocess.run(args, cwd=root, env=env, text=True,
                                      stdout=subprocess.PIPE, stderr=subprocess.STDOUT)

            generated = run(go, "run", "./tools/catalogbundle")
            self.assertEqual(0, generated.returncode, generated.stdout)
            generated = run(go, "run", "./tools/cataloggen")
            self.assertEqual(0, generated.returncode, generated.stdout)
            historical = run(go, "test", "-count=1", "./internal/catalog", "./internal/pkgspec",
                             "./internal/mock/...", "./internal/registry", "./packages",
                             "./internal/device", "./internal/demo", "./internal/query",
                             "./internal/change", "./internal/health", "./internal/app/restful")
            self.assertEqual(0, historical.returncode, historical.stdout)
            for module in ("test_s1_qianxin_etc.py", "s1_threatbook_test.py"):
                result = run("python3", str(root / "tools/acceptance" / module))
                self.assertEqual(0, result.returncode, result.stdout)

            lock_path = root / "packages/versions.lock"
            locked = lock_path.read_bytes()
            records = json.loads(locked)
            current_version = json.loads((root / "packages/vuln/chaitin-dongjian-v2-8/package.yaml").read_text())["metadata"]["version"]
            index = next(i for i, row in enumerate(records)
                         if row["name"] == "chaitin-dongjian-v2-8" and row["version"] == "1.0.7")
            for mutation in ("tamper", "delete", "duplicate", "unlocked", "rollback"):
                with self.subTest(mutation=mutation):
                    changed = copy.deepcopy(records)
                    if mutation == "tamper":
                        changed[index]["digest"] = "0" * 64
                    elif mutation == "delete":
                        changed.pop(index)
                    elif mutation == "duplicate":
                        changed.append(changed[index])
                    elif mutation == "unlocked":
                        changed = [row for row in changed if not (
                            row["name"] == "chaitin-dongjian-v2-8" and row["version"] == current_version)]
                    manifest = root / "packages/vuln/chaitin-dongjian-v2-8/package.yaml"
                    original = manifest.read_bytes()
                    if mutation == "rollback":
                        document = json.loads(original)
                        document["metadata"]["version"] = "1.0.6"
                        write_json(manifest, document)
                    write_json(lock_path, changed)
                    result = run(go, "test", "-count=1", "-run", "^TestR16c0CatalogHistory$", "./internal/pkgspec")
                    self.assertNotEqual(0, result.returncode, f"{mutation} accepted:\n{result.stdout}")
                    self.assertIn("--- FAIL: TestR16c0CatalogHistory", result.stdout)
                    manifest.write_bytes(original)
                    lock_path.write_bytes(locked)

            # Same-size replacements must fail after valid catalog generation;
            # retaining only counts would let every one of these losses through.
            assert_coverage_replacements_rejected(self, root, run, go)


if __name__ == "__main__":
    unittest.main()
