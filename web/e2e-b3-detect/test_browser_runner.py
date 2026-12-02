"""Browser runner accepts the caller's existing temporary directory after merge."""

import importlib.util
import os
from pathlib import Path
import tempfile
import unittest
from unittest.mock import patch


class BrowserEnvironmentTest(unittest.TestCase):
    def test_accepts_existing_tmpdir_without_batch_prefix(self):
        spec = importlib.util.spec_from_file_location("b3_browser", Path(__file__).with_name("run.py"))
        runner = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(runner)
        with tempfile.TemporaryDirectory(prefix="merged-browser-") as directory:
            with patch.dict(os.environ, {"TMPDIR": directory}):
                environment, node = runner.checked_environment()
            self.assertEqual(directory, environment["TMPDIR"])
            self.assertTrue(Path(node).is_file())


if __name__ == "__main__":
    unittest.main()
