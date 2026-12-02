"""Development-only vector provenance/reproducibility tests (no device access)."""
import importlib.util
import json
import pathlib
import unittest
import os


ROOT = pathlib.Path(__file__).resolve().parents[2]


@unittest.skipUnless(os.environ.get("SF_FLOCKS_REFERENCE"),
                     "real reference regression: set SF_FLOCKS_REFERENCE to the pinned archive")
class VectorTests(unittest.TestCase):
    def load_generator(self):
        self.assertTrue((ROOT / "tools/vectors/generate.py").exists(), "upstream vector generator is not implemented")
        spec = importlib.util.spec_from_file_location("generate", ROOT / "tools/vectors/generate.py")
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        return module

    def test_upstream_vectors_are_reproducible(self):
        generator = self.load_generator()
        first = generator.generate()
        self.assertEqual(first, generator.generate())
        self.assertEqual(first, json.loads((ROOT / "testdata/flocks-auth-vectors.json").read_text()))
        self.assertTrue(any("/" in v["authorization"].split(":")[-1] for v in first["huorong"]))
        self.assertEqual(["sha1", "sha256"], [p["hash"] for p in first["rsa"]["parameters"]])

    def test_changed_source_is_rejected_before_execution(self):
        generator = self.load_generator()
        record = dict(generator.SOURCES[0], fileSHA256="0" * 64)
        with self.assertRaisesRegex(ValueError, "source hash mismatch"):
            generator.extract(record)

    def test_rsa_vectors_contain_only_parameters_and_source_references(self):
        result = self.load_generator().generate()
        self.assertEqual({"parameters", "sourceIds"}, set(result["rsa"]))
        self.assertEqual(["onesig", "onesigLegacy"], result["rsa"]["sourceIds"])
        self.assertEqual([
            {"hash": "sha1", "mgf1Hash": "sha1", "label": None},
            {"hash": "sha256", "mgf1Hash": "sha256", "label": None},
        ], result["rsa"]["parameters"])
        sources = {source["id"]: source for source in result["sources"]}
        for source_id in result["rsa"]["sourceIds"]:
            self.assertIn("fileSHA256", sources[source_id])
            self.assertTrue(any(f["name"] == "_rsa_oaep_encrypt" for f in sources[source_id]["functions"]))

    def test_rsa_reference_runs_use_fresh_runtime_keys(self):
        generator = self.load_generator()
        record = next(source for source in generator.SOURCES if source["id"] == "onesig")
        upstream = generator.extract(record)["_rsa_oaep_encrypt"]
        public_keys = []

        def encrypt(public_key, plaintext, algorithm):
            public_keys.append(public_key)
            return upstream(public_key, plaintext, algorithm)

        generator.rsa_inputs(encrypt)
        generator.rsa_inputs(encrypt)
        self.assertEqual(4, len(public_keys))
        self.assertTrue(public_keys[0] != public_keys[2], "RSA reference runs must use fresh runtime keys")

    def test_cookie_header_preserves_upstream_python_scalar_forms(self):
        result = self.load_generator().generate()
        self.assertTrue("waf360Cookies" in result, "upstream cookie vectors are not implemented")
        cookies = {entry["name"]: entry["cookie"] for entry in result["waf360Cookies"]}
        self.assertIn("fromrootvsys=True", cookies["boolean-platform"])
        self.assertIn("platform=True", cookies["boolean-platform"])
        self.assertNotIn("platform=", cookies["empty-platform"])


if __name__ == "__main__":
    unittest.main()

class ReferenceBoundaryTests(unittest.TestCase):
    def test_missing_reference_is_explicit(self):
        import os
        from unittest.mock import patch
        generator = VectorTests().load_generator()
        with patch.dict(os.environ, {"SF_FLOCKS_REFERENCE": ""}):
            with self.assertRaisesRegex(ValueError, "SF_FLOCKS_REFERENCE"):
                generator.extract(generator.SOURCES[0])
