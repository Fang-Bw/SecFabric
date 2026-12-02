"""Built-in reference signatures remain pinned and reproducible offline."""
import importlib.util
import json
from pathlib import Path
import unittest
import os

@unittest.skipUnless(os.environ.get("SF_FLOCKS_REFERENCE"),
                     "real reference regression: set SF_FLOCKS_REFERENCE to the pinned archive")
class BuiltinVectorTests(unittest.TestCase):
    def test_builtin_vectors(self):
        path = Path(__file__).with_name('generate_builtin.py')
        self.assertTrue(path.exists())
        spec = importlib.util.spec_from_file_location('builtin_vectors', path)
        module = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(module)
        result = module.generate()
        self.assertEqual(result, module.generate())
        self.assertEqual(result, json.loads((module.ROOT / 'testdata/flocks-builtin-auth-vectors.json').read_text()))
        self.assertEqual(6, len(result['sources']))
